package idaas_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	v6okta "github.com/okta/okta-sdk-golang/v6/okta"
	"github.com/okta/terraform-provider-okta/okta/acctest"
	"github.com/okta/terraform-provider-okta/okta/resources"
	"github.com/okta/terraform-provider-okta/okta/services/idaas"
	"github.com/stretchr/testify/require"
)

// Tests a standard OAuth application with an updated type. This tests the ForceNew on type and tests creating an
// ACTIVE and INACTIVE application via the create action.
func TestAccResourceOktaAppOauth_basic(t *testing.T) {
	mgr := newFixtureManager("resources", resources.OktaIDaaSAppOAuth, t.Name())
	config := mgr.GetFixtures("basic.tf", t)
	updatedConfig := mgr.GetFixtures("updated.tf", t)
	resourceName := fmt.Sprintf("%s.test", resources.OktaIDaaSAppOAuth)

	acctest.OktaResourceTest(t, resource.TestCase{
		PreCheck:                 acctest.AccPreCheck(t),
		ErrorCheck:               testAccErrorChecks(t),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactoriesForTestAcc(t),
		CheckDestroy:             checkResourceDestroy(resources.OktaIDaaSAppOAuth, createDoesOAuthAppExist()),
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					ensureResourceExists(resourceName, createDoesOAuthAppExist()),
					resource.TestCheckResourceAttr(resourceName, "label", acctest.BuildResourceName(mgr.Seed)),
					resource.TestCheckResourceAttr(resourceName, "status", idaas.StatusActive),
					resource.TestCheckResourceAttr(resourceName, "type", "web"),
					resource.TestCheckResourceAttr(resourceName, "grant_types.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "hide_ios", "true"),
					resource.TestCheckResourceAttr(resourceName, "hide_web", "true"),
					resource.TestCheckResourceAttr(resourceName, "auto_submit_toolbar", "false"),
					resource.TestCheckResourceAttr(resourceName, "redirect_uris.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "response_types.#", "1"),
					resource.TestCheckResourceAttrSet(resourceName, "client_secret"),
					resource.TestCheckResourceAttrSet(resourceName, "client_id"),
					resource.TestCheckResourceAttr(resourceName, "wildcard_redirect", "DISABLED"),
					resource.TestCheckResourceAttr(resourceName, "participate_slo", "true"),
					resource.TestCheckResourceAttr(resourceName, "frontchannel_logout_uri", "https://example.com/logout"),
					resource.TestCheckResourceAttr(resourceName, "issuer_mode", "ORG_URL"),
					resource.TestCheckResourceAttr(resourceName, "groups_claim.0.type", "EXPRESSION"),
					resource.TestCheckResourceAttr(resourceName, "groups_claim.0.value", "aa"),
					resource.TestCheckResourceAttr(resourceName, "groups_claim.0.name", "bb"),
				),
			},
			{
				Config: updatedConfig,
				Check: resource.ComposeTestCheckFunc(
					ensureResourceExists(resourceName, createDoesOAuthAppExist()),
					resource.TestCheckResourceAttr(resourceName, "label", acctest.BuildResourceName(mgr.Seed)),
					resource.TestCheckResourceAttr(resourceName, "status", idaas.StatusInactive),
					resource.TestCheckResourceAttr(resourceName, "type", "browser"),
					resource.TestCheckResourceAttr(resourceName, "hide_ios", "true"),
					resource.TestCheckResourceAttr(resourceName, "hide_web", "true"),
					resource.TestCheckResourceAttr(resourceName, "auto_submit_toolbar", "false"),
					resource.TestCheckResourceAttr(resourceName, "grant_types.#", "1"),
					resource.TestCheckResourceAttrSet(resourceName, "client_secret"),
					resource.TestCheckResourceAttrSet(resourceName, "client_id"),
					resource.TestCheckResourceAttr(resourceName, "groups_claim.#", "0"),
					resource.TestCheckResourceAttr(resourceName, "wildcard_redirect", "SUBDOMAIN"),
					resource.TestCheckResourceAttr(resourceName, "participate_slo", "true"),
					resource.TestCheckResourceAttr(resourceName, "frontchannel_logout_uri", "https://*.example.com/logout"),
					resource.TestCheckResourceAttr(resourceName, "frontchannel_logout_session_required", "true"),
					resource.TestCheckResourceAttr(resourceName, "issuer_mode", "ORG_URL"),
				),
			},
			{
				ResourceName: resourceName,
				ImportState:  true,
				ImportStateCheck: func(s []*terraform.InstanceState) error {
					if len(s) != 1 {
						return errors.New("failed to import schema into state")
					}
					return nil
				},
			},
		},
	})
}

// TestAccResourceOktaAppOauth_clientBasicSecretWo tests the write-only client_basic_secret_wo attribute
func TestAccResourceOktaAppOauth_clientBasicSecretWo(t *testing.T) {
	mgr := newFixtureManager("resources", resources.OktaIDaaSAppOAuth, t.Name())
	config := mgr.GetFixtures("client_basic_secret_wo.tf", t)
	resourceName := fmt.Sprintf("%s.test", resources.OktaIDaaSAppOAuth)

	acctest.OktaResourceTest(t, resource.TestCase{
		PreCheck:                 acctest.AccPreCheck(t),
		ErrorCheck:               testAccErrorChecks(t),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactoriesForTestAcc(t),
		CheckDestroy:             checkResourceDestroy(resources.OktaIDaaSAppOAuth, createDoesOAuthAppExist()),
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					ensureResourceExists(resourceName, createDoesOAuthAppExist()),
					resource.TestCheckResourceAttr(resourceName, "label", acctest.BuildResourceName(mgr.Seed)),
					resource.TestCheckResourceAttr(resourceName, "status", idaas.StatusActive),
					resource.TestCheckResourceAttr(resourceName, "type", "web"),
					resource.TestCheckResourceAttrSet(resourceName, "client_id"),
					// client_basic_secret_wo should not be persisted in state
					resource.TestCheckNoResourceAttr(resourceName, "client_basic_secret_wo"),
					// Verify client_basic_secret is not set when using write-only attribute
					resource.TestCheckNoResourceAttr(resourceName, "client_basic_secret"),
				),
			},
		},
	})
}

// TestAccResourceOktaAppOauth_refreshToken enables refresh token for browser type oauth app
func TestAccResourceOktaAppOauth_refreshToken(t *testing.T) {
	// TODO: This is an "Early Access Feature" and needs to be enabled by Okta
	//       Skipping for now assuming that the okta account doesn't have this feature enabled.
	//       If this feature is enabled or Okta releases this to all this test should be enabled.
	//       SEE https://help.okta.com/en/prod/Content/Topics/Apps/apps-fbm-enable.htm
	t.Skip("This is an 'Early Access Feature' and needs to be enabled by Okta, skipping this test as it fails when this feature is not available")
	mgr := newFixtureManager("resources", resources.OktaIDaaSAppOAuth, t.Name())
	config := mgr.GetFixtures("refresh.tf", t)
	update := mgr.GetFixtures("refresh_update.tf", t)
	secondUpdate := mgr.GetFixtures("refresh_second_update.tf", t)
	resourceName := fmt.Sprintf("%s.test", resources.OktaIDaaSAppOAuth)

	acctest.OktaResourceTest(t, resource.TestCase{
		PreCheck:                 acctest.AccPreCheck(t),
		ErrorCheck:               testAccErrorChecks(t),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactoriesForTestAcc(t),
		CheckDestroy:             checkResourceDestroy(resources.OktaIDaaSAppOAuth, createDoesOAuthAppExist()),
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					ensureResourceExists(resourceName, createDoesOAuthAppExist()),
					resource.TestCheckResourceAttr(resourceName, "label", acctest.BuildResourceName(mgr.Seed)),
					resource.TestCheckResourceAttr(resourceName, "type", "browser"),
					resource.TestCheckResourceAttr(resourceName, "grant_types.#", "2"),
					resource.TestCheckResourceAttr(resourceName, "refresh_token_rotation", "STATIC"),
					resource.TestCheckResourceAttr(resourceName, "refresh_token_leeway", "0"),
				),
			},
			{
				Config: update,
				Check: resource.ComposeTestCheckFunc(
					ensureResourceExists(resourceName, createDoesOAuthAppExist()),
					resource.TestCheckResourceAttr(resourceName, "label", acctest.BuildResourceName(mgr.Seed)),
					resource.TestCheckResourceAttr(resourceName, "type", "browser"),
					resource.TestCheckResourceAttr(resourceName, "grant_types.#", "2"),
					resource.TestCheckResourceAttr(resourceName, "refresh_token_rotation", "ROTATE"),
					resource.TestCheckResourceAttr(resourceName, "refresh_token_leeway", "0"),
				),
			},
			{
				Config: secondUpdate,
				Check: resource.ComposeTestCheckFunc(
					ensureResourceExists(resourceName, createDoesOAuthAppExist()),
					resource.TestCheckResourceAttr(resourceName, "label", acctest.BuildResourceName(mgr.Seed)),
					resource.TestCheckResourceAttr(resourceName, "type", "browser"),
					resource.TestCheckResourceAttr(resourceName, "grant_types.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "refresh_token_rotation", "ROTATE"),
					resource.TestCheckResourceAttr(resourceName, "refresh_token_leeway", "30"),
				),
			},
		},
	})
}

// Tests creation of service app and updates it to native
func TestAccResourceOktaAppOauth_serviceNative(t *testing.T) {
	mgr := newFixtureManager("resources", resources.OktaIDaaSAppOAuth, t.Name())
	config := mgr.GetFixtures("service.tf", t)
	updatedConfig := mgr.GetFixtures("native.tf", t)
	resourceName := fmt.Sprintf("%s.test", resources.OktaIDaaSAppOAuth)

	acctest.OktaResourceTest(t, resource.TestCase{
		PreCheck:                 acctest.AccPreCheck(t),
		ErrorCheck:               testAccErrorChecks(t),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactoriesForTestAcc(t),
		CheckDestroy:             checkResourceDestroy(resources.OktaIDaaSAppOAuth, createDoesOAuthAppExist()),
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					ensureResourceExists(resourceName, createDoesOAuthAppExist()),
					resource.TestCheckResourceAttr(resourceName, "label", acctest.BuildResourceName(mgr.Seed)),
					resource.TestCheckResourceAttr(resourceName, "status", idaas.StatusActive),
					resource.TestCheckResourceAttr(resourceName, "type", "service"),
				),
			},
			{
				Config: updatedConfig,
				Check: resource.ComposeTestCheckFunc(
					ensureResourceExists(resourceName, createDoesOAuthAppExist()),
					resource.TestCheckResourceAttr(resourceName, "label", acctest.BuildResourceName(mgr.Seed)),
					resource.TestCheckResourceAttr(resourceName, "status", idaas.StatusActive),
					resource.TestCheckResourceAttr(resourceName, "type", "native"),
				),
			},
		},
	})
}

// Tests creation of service app and updates it to turn on federated broker
func TestAccResourceOktaAppOauth_federationBroker(t *testing.T) {
	// TODO: This is an "Early Access Feature" and needs to be enabled by Okta
	//       Skipping for now assuming that the okta account doesn't have this feature enabled.
	//       If this feature is enabled or Okta releases this to all this test should be enabled.
	//       SEE https://help.okta.com/en/prod/Content/Topics/Apps/apps-fbm-enable.htm
	t.Skip("This is an 'Early Access Feature' and needs to be enabled by Okta, skipping this test as it fails when this feature is not available")

	mgr := newFixtureManager("resources", resources.OktaIDaaSAppOAuth, t.Name())
	config := mgr.GetFixtures("federation_broker_off.tf", t)
	updatedConfig := mgr.GetFixtures("federation_broker_on.tf", t)
	resourceName := fmt.Sprintf("%s.test", resources.OktaIDaaSAppOAuth)

	acctest.OktaResourceTest(t, resource.TestCase{
		PreCheck:                 acctest.AccPreCheck(t),
		ErrorCheck:               testAccErrorChecks(t),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactoriesForTestAcc(t),
		CheckDestroy:             checkResourceDestroy(resources.OktaIDaaSAppOAuth, createDoesOAuthAppExist()),
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					ensureResourceExists(resourceName, createDoesOAuthAppExist()),
					resource.TestCheckResourceAttr(resourceName, "label", acctest.BuildResourceName(mgr.Seed)),
					resource.TestCheckResourceAttr(resourceName, "status", "ACTIVE"),
					resource.TestCheckResourceAttr(resourceName, "type", "web"),
					resource.TestCheckResourceAttr(resourceName, "implicit_assignment", "false"),
				),
			},
			{
				Config: updatedConfig,
				Check: resource.ComposeTestCheckFunc(
					ensureResourceExists(resourceName, createDoesOAuthAppExist()),
					resource.TestCheckResourceAttr(resourceName, "label", acctest.BuildResourceName(mgr.Seed)),
					resource.TestCheckResourceAttr(resourceName, "status", "ACTIVE"),
					resource.TestCheckResourceAttr(resourceName, "type", "web"),
					resource.TestCheckResourceAttr(resourceName, "implicit_assignment", "true"),
				),
			},
		},
	})
}

// Tests an OAuth application with profile attributes. This tests with a nested JSON object as well as an array.
func TestAccResourceOktaAppOauth_customProfileAttributes(t *testing.T) {
	mgr := newFixtureManager("resources", resources.OktaIDaaSAppOAuth, t.Name())
	configBlankCustomAttributes := mgr.GetFixtures("blank_custom_attributes.tf", t)
	configCustomAttributes := mgr.GetFixtures("custom_attributes.tf", t)
	groupWhitelistConfig := mgr.GetFixtures("group_for_groups_claim.tf", t)
	updatedConfig := mgr.GetFixtures("remove_custom_attributes.tf", t)
	resourceName := fmt.Sprintf("%s.test", resources.OktaIDaaSAppOAuth)

	acctest.OktaResourceTest(t, resource.TestCase{
		PreCheck:                 acctest.AccPreCheck(t),
		ErrorCheck:               testAccErrorChecks(t),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactoriesForTestAcc(t),
		CheckDestroy:             checkResourceDestroy(resources.OktaIDaaSAppOAuth, createDoesOAuthAppExist()),
		Steps: []resource.TestStep{
			{
				Config: configBlankCustomAttributes,
				Check: resource.ComposeTestCheckFunc(
					ensureResourceExists(resourceName, createDoesOAuthAppExist()),
					resource.TestCheckResourceAttr(resourceName, "label", acctest.BuildResourceName(mgr.Seed)),
					resource.TestCheckResourceAttr(resourceName, "status", idaas.StatusActive),
					resource.TestCheckResourceAttr(resourceName, "profile", ""),
				),
			},
			{
				Config: configCustomAttributes,
				Check: resource.ComposeTestCheckFunc(
					ensureResourceExists(resourceName, createDoesOAuthAppExist()),
					resource.TestCheckResourceAttr(resourceName, "label", acctest.BuildResourceName(mgr.Seed)),
					resource.TestCheckResourceAttr(resourceName, "status", idaas.StatusActive),
					resource.TestCheckResourceAttr(resourceName, "profile", "{\"customAttribute123\":\"testing-custom-attribute\"}"),
				),
			},
			{
				Config: groupWhitelistConfig,
				Check: resource.ComposeTestCheckFunc(
					ensureResourceExists(resourceName, createDoesOAuthAppExist()),
					resource.TestCheckResourceAttr(resourceName, "label", acctest.BuildResourceName(mgr.Seed)),
					resource.TestCheckResourceAttr(resourceName, "status", idaas.StatusActive),
					resource.TestCheckResourceAttr(resourceName, "profile", fmt.Sprintf("{\"groups\":{\"whitelist\":[\"%s_%d\"]}}", acctest.ResourcePrefixForTest, mgr.Seed)),
				),
			},
			{
				Config: updatedConfig,
				Check: resource.ComposeTestCheckFunc(
					ensureResourceExists(resourceName, createDoesOAuthAppExist()),
					resource.TestCheckResourceAttr(resourceName, "label", acctest.BuildResourceName(mgr.Seed)),
					resource.TestCheckResourceAttr(resourceName, "status", idaas.StatusActive),
					resource.TestCheckResourceAttr(resourceName, "profile", ""),
				),
			},
		},
	})
}

// TestAccResourceOktaAppOauth_serviceWithJWKS tests OAuth applications with inline
// JWKS. Keys keep their `use` (sig or enc) on create, update and import, and adding
// a key does not reset `use` on the existing keys (OKTA-1238778).
func TestAccResourceOktaAppOauth_serviceWithJWKS(t *testing.T) {
	mgr := newFixtureManager("resources", resources.OktaIDaaSAppOAuth, t.Name())
	config := mgr.GetFixtures("service_with_jwks.tf", t)
	// Add an EC signing key to the RSA app, after its encryption key.
	updatedConfig := strings.Replace(config, "  }\n}\n", `  }

  jwks {
    kty = "EC"
    kid = "SIGNING_KEY_EC"
    use = "sig"
    x   = "K37X78mXJHHldZYMzrwipjKR-YZUS2SMye0KindHp6I"
    y   = "8IfvsvXWzbFWOZoVOMwgF5p46mUj3kbOVf9Fk0vVVHo"
  }
}
`, 1)
	resourceName := fmt.Sprintf("%s.test", resources.OktaIDaaSAppOAuth)
	ecResourceName := fmt.Sprintf("%s.test_ec", resources.OktaIDaaSAppOAuth)

	acctest.OktaResourceTest(t, resource.TestCase{
		PreCheck:                 acctest.AccPreCheck(t),
		ErrorCheck:               testAccErrorChecks(t),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactoriesForTestAcc(t),
		CheckDestroy:             checkResourceDestroy(resources.OktaIDaaSAppOAuth, createDoesOAuthAppExist()),
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					ensureResourceExists(resourceName, createDoesOAuthAppExist()),
					resource.TestCheckResourceAttr(resourceName, "jwks.#", "2"),
					resource.TestCheckResourceAttr(resourceName, "jwks.0.kty", "RSA"),
					resource.TestCheckResourceAttr(resourceName, "jwks.0.kid", "SIGNING_KEY_RSA"),
					resource.TestCheckResourceAttr(resourceName, "jwks.0.use", "sig"),
					resource.TestCheckResourceAttr(resourceName, "jwks.0.e", "AQAB"),
					resource.TestCheckResourceAttr(resourceName, "jwks.0.n", "owfoXNHcAlAVpIO41840ZU2tZraLGw3yEr3xZvAti7oEZPUKCytk88IDgH7440JOuz8GC_D6vtduWOqnEt0j0_faJnhKHgfj7DTWBOCxzSdjrM-Uyj6-e_XLFvZXzYsQvt52PnBJUV15G1W9QTjlghT_pFrW0xrTtbO1c281u1HJdPd5BeIyPb0pGbciySlx53OqGyxrAxPAt5P5h-n36HJkVsSQtNvgptLyOwWYkX50lgnh2szbJ0_O581bqkNBy9uqlnVeK1RZDQUl4mk8roWYhsx_JOgjpC3YyeXA6hHsT5xWZos_gNx98AHivNaAjzIzvyVItX2-hP0Aoscfff"),
					resource.TestCheckResourceAttr(resourceName, "jwks.1.kty", "RSA"),
					resource.TestCheckResourceAttr(resourceName, "jwks.1.kid", "ENCRYPTION_KEY_RSA"),
					resource.TestCheckResourceAttr(resourceName, "jwks.1.use", "enc"),
					checkOAuthAppJwksUse(resourceName, map[string]string{
						"SIGNING_KEY_RSA":    "sig",
						"ENCRYPTION_KEY_RSA": "enc",
					}),
					ensureResourceExists(ecResourceName, createDoesOAuthAppExist()),
					resource.TestCheckResourceAttr(ecResourceName, "jwks.0.kty", "EC"),
					resource.TestCheckResourceAttr(ecResourceName, "jwks.0.kid", "SIGNING_KEY_EC"),
					resource.TestCheckResourceAttr(ecResourceName, "jwks.0.x", "K37X78mXJHHldZYMzrwipjKR-YZUS2SMye0KindHp6I"),
					resource.TestCheckResourceAttr(ecResourceName, "jwks.0.y", "8IfvsvXWzbFWOZoVOMwgF5p46mUj3kbOVf9Fk0vVVHo"),
					resource.TestCheckResourceAttr(ecResourceName, "jwks.0.use", "sig"),
					checkOAuthAppJwksUse(ecResourceName, map[string]string{"SIGNING_KEY_EC": "sig"}),
				),
			},
			{
				Config: updatedConfig,
				Check: resource.ComposeTestCheckFunc(
					ensureResourceExists(resourceName, createDoesOAuthAppExist()),
					resource.TestCheckResourceAttr(resourceName, "jwks.#", "3"),
					resource.TestCheckResourceAttr(resourceName, "jwks.0.kid", "SIGNING_KEY_RSA"),
					resource.TestCheckResourceAttr(resourceName, "jwks.0.use", "sig"),
					resource.TestCheckResourceAttr(resourceName, "jwks.1.kid", "ENCRYPTION_KEY_RSA"),
					resource.TestCheckResourceAttr(resourceName, "jwks.1.use", "enc"),
					resource.TestCheckResourceAttr(resourceName, "jwks.2.kid", "SIGNING_KEY_EC"),
					resource.TestCheckResourceAttr(resourceName, "jwks.2.use", "sig"),
					checkOAuthAppJwksUse(resourceName, map[string]string{
						"SIGNING_KEY_RSA":    "sig",
						"ENCRYPTION_KEY_RSA": "enc",
						"SIGNING_KEY_EC":     "sig",
					}),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				// client_secret is never readable after creation. Okta returns jwks sorted by kid
				// and import has no configured order to follow, so jwks is compared by kid in
				// ImportStateCheck instead.
				// skip_authentication_policy is provider-only and isn't set on import (see appOAuthImportDefaults).
				ImportStateVerifyIgnore: []string{"client_secret", "skip_authentication_policy", "jwks"},
				ImportStateCheck: checkImportedOAuthAppJwksUse(map[string]string{
					"SIGNING_KEY_RSA":    "sig",
					"ENCRYPTION_KEY_RSA": "enc",
					"SIGNING_KEY_EC":     "sig",
				}),
			},
		},
	})
}

func TestExpandOAuthAppJwks(t *testing.T) {
	tests := []struct {
		name     string
		jwks     []interface{}
		wantJSON string
		wantErr  string
	}{
		{
			name: "rsa signing key defaults use to sig",
			jwks: []interface{}{
				map[string]interface{}{"kty": "RSA", "kid": "rsa", "e": "AQAB", "n": "modulus"},
			},
			wantJSON: `{"keys":[{"e":"AQAB","kid":"rsa","kty":"RSA","n":"modulus","status":"ACTIVE","use":"sig"}]}`,
		},
		{
			name: "rsa signing key",
			jwks: []interface{}{
				map[string]interface{}{"kty": "RSA", "kid": "rsa", "e": "AQAB", "n": "modulus", "use": "sig"},
			},
			wantJSON: `{"keys":[{"e":"AQAB","kid":"rsa","kty":"RSA","n":"modulus","status":"ACTIVE","use":"sig"}]}`,
		},
		{
			name: "ec signing key",
			jwks: []interface{}{
				map[string]interface{}{"kty": "EC", "kid": "ec", "x": "x-coord", "y": "y-coord", "use": "sig"},
			},
			wantJSON: `{"keys":[{"kid":"ec","kty":"EC","status":"ACTIVE","use":"sig","x":"x-coord","y":"y-coord"}]}`,
		},
		{
			name: "rsa encryption key",
			jwks: []interface{}{
				map[string]interface{}{"kty": "RSA", "kid": "enc", "e": "AQAB", "n": "modulus", "use": "enc"},
			},
			wantJSON: `{"keys":[{"e":"AQAB","kid":"enc","kty":"RSA","n":"modulus","status":"ACTIVE","use":"enc"}]}`,
		},
		{
			name: "signing and encryption keys together",
			jwks: []interface{}{
				map[string]interface{}{"kty": "RSA", "kid": "sig", "e": "AQAB", "n": "m1"},
				map[string]interface{}{"kty": "RSA", "kid": "enc", "e": "AQAB", "n": "m2", "use": "enc"},
			},
			wantJSON: `{"keys":[` +
				`{"e":"AQAB","kid":"sig","kty":"RSA","n":"m1","status":"ACTIVE","use":"sig"},` +
				`{"e":"AQAB","kid":"enc","kty":"RSA","n":"m2","status":"ACTIVE","use":"enc"}]}`,
		},
		{
			name: "key without kid",
			jwks: []interface{}{
				map[string]interface{}{"kty": "RSA", "kid": "", "e": "AQAB", "n": "modulus"},
			},
			wantJSON: `{"keys":[{"e":"AQAB","kty":"RSA","n":"modulus","status":"ACTIVE","use":"sig"}]}`,
		},
		{
			name: "ec encryption key is rejected",
			jwks: []interface{}{
				map[string]interface{}{"kty": "EC", "kid": "ec", "x": "x", "y": "y", "use": "enc"},
			},
			wantErr: `jwks encryption keys (use = "enc") must have kty "RSA", got "EC"`,
		},
		{
			name: "unsupported signing key type is rejected",
			jwks: []interface{}{
				map[string]interface{}{"kty": "oct", "kid": "oct"},
			},
			wantErr: `jwks signing keys must have kty "RSA" or "EC", got "oct"`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			jwks, err := idaas.ExpandOAuthAppJwks(tt.jwks)
			if tt.wantErr != "" {
				require.EqualError(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			body, err := json.Marshal(jwks)
			require.NoError(t, err)
			require.JSONEq(t, tt.wantJSON, string(body))
		})
	}
}

func TestFlattenOAuthAppJwks(t *testing.T) {
	// Keys as Okta returns them: signing keys created without `use` come back as null.
	const apiKeys = `{"keys":[
		{"kty":"EC","kid":"ec","status":"ACTIVE","use":"sig","x":"x-coord","y":"y-coord"},
		{"kty":"RSA","kid":"enc","status":"ACTIVE","use":"enc","e":"AQAB","n":"m2"},
		{"kty":"RSA","kid":"rsa","status":"ACTIVE","use":null,"e":"AQAB","n":"m1"}
	]}`
	keys := unmarshalOAuthAppJwksForTest(t, apiKeys)

	ec := map[string]interface{}{"kty": "EC", "kid": "ec", "x": "x-coord", "y": "y-coord", "use": "sig"}
	enc := map[string]interface{}{"kty": "RSA", "kid": "enc", "e": "AQAB", "n": "m2", "use": "enc"}
	rsa := map[string]interface{}{"kty": "RSA", "kid": "rsa", "e": "AQAB", "n": "m1", "use": "sig"}

	t.Run("no prior keeps api order", func(t *testing.T) {
		require.Equal(t, []map[string]interface{}{ec, enc, rsa}, idaas.FlattenOAuthAppJwks(keys, nil))
	})

	t.Run("follows prior order", func(t *testing.T) {
		prior := []interface{}{
			map[string]interface{}{"kid": "rsa"},
			map[string]interface{}{"kid": "enc"},
			map[string]interface{}{"kid": "ec"},
		}
		require.Equal(t, []map[string]interface{}{rsa, enc, ec}, idaas.FlattenOAuthAppJwks(keys, prior))
	})

	t.Run("keys missing from prior are appended in api order", func(t *testing.T) {
		prior := []interface{}{
			map[string]interface{}{"kid": "rsa"},
			map[string]interface{}{"kid": "removed"},
		}
		require.Equal(t, []map[string]interface{}{rsa, ec, enc}, idaas.FlattenOAuthAppJwks(keys, prior))
	})

	t.Run("duplicate kid keeps api order", func(t *testing.T) {
		dupKeys := unmarshalOAuthAppJwksForTest(t, `{"keys":[
			{"kty":"EC","kid":"dup","use":"sig","x":"x","y":"y"},
			{"kty":"RSA","kid":"dup","use":"sig","e":"AQAB","n":"m"}
		]}`)
		prior := []interface{}{map[string]interface{}{"kid": "dup"}}
		got := idaas.FlattenOAuthAppJwks(dupKeys, prior)
		require.Len(t, got, 2)
		require.Equal(t, "EC", got[0]["kty"])
		require.Equal(t, "RSA", got[1]["kty"])
	})

	t.Run("key without kid keeps api order", func(t *testing.T) {
		noKid := unmarshalOAuthAppJwksForTest(t, `{"keys":[
			{"kty":"RSA","kid":"rsa","use":"sig","e":"AQAB","n":"m1"},
			{"kty":"RSA","use":"sig","e":"AQAB","n":"m2"}
		]}`)
		prior := []interface{}{
			map[string]interface{}{"kid": ""},
			map[string]interface{}{"kid": "rsa"},
		}
		got := idaas.FlattenOAuthAppJwks(noKid, prior)
		require.Len(t, got, 2)
		require.Equal(t, "rsa", got[0]["kid"])
		require.Equal(t, "", got[1]["kid"])
	})
}

func TestExpandFlattenOAuthAppJwksRoundTrip(t *testing.T) {
	in := []interface{}{
		map[string]interface{}{"kty": "RSA", "kid": "rsa", "e": "AQAB", "n": "m1", "use": "sig"},
		map[string]interface{}{"kty": "RSA", "kid": "enc", "e": "AQAB", "n": "m2", "use": "enc"},
		map[string]interface{}{"kty": "EC", "kid": "ec", "x": "x-coord", "y": "y-coord", "use": "sig"},
	}
	jwks, err := idaas.ExpandOAuthAppJwks(in)
	require.NoError(t, err)
	body, err := json.Marshal(jwks)
	require.NoError(t, err)

	got := idaas.FlattenOAuthAppJwks(unmarshalOAuthAppJwksForTest(t, string(body)), in)
	require.Len(t, got, len(in))
	for i := range in {
		require.Equal(t, in[i], got[i])
	}
}

func unmarshalOAuthAppJwksForTest(t *testing.T, body string) []v6okta.OpenIdConnectApplicationSettingsClientKeysKeysInner {
	t.Helper()
	var jwks v6okta.OpenIdConnectApplicationSettingsClientKeys
	require.NoError(t, json.Unmarshal([]byte(body), &jwks))
	return jwks.GetKeys()
}

// checkImportedOAuthAppJwksUse checks the `use` of each imported jwks key, keyed by kid.
func checkImportedOAuthAppJwksUse(want map[string]string) resource.ImportStateCheckFunc {
	return func(states []*terraform.InstanceState) error {
		if len(states) != 1 {
			return fmt.Errorf("expected 1 imported state, got %d", len(states))
		}
		attrs := states[0].Attributes
		got := make(map[string]string)
		for k, kid := range attrs {
			if strings.HasPrefix(k, "jwks.") && strings.HasSuffix(k, ".kid") {
				got[kid] = attrs[strings.TrimSuffix(k, "kid")+"use"]
			}
		}
		if !reflect.DeepEqual(want, got) {
			return fmt.Errorf("unexpected imported jwks key use: want %v, got %v", want, got)
		}
		return nil
	}
}

// checkOAuthAppJwksUse checks the `use` Okta stores on each inline JWKS key, keyed by kid.
func checkOAuthAppJwksUse(name string, want map[string]string) resource.TestCheckFunc {
	if os.Getenv("OKTA_VCR_TF_ACC") == "play" {
		return func(s *terraform.State) error {
			return nil
		}
	}
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[name]
		if !ok {
			return fmt.Errorf("resource not found: %s", name)
		}
		client := iDaaSAPIClientForTestUtil.OktaSDKClientV6()
		app, _, err := client.ApplicationAPI.GetApplication(context.Background(), rs.Primary.ID).Execute()
		if err != nil {
			return err
		}
		if app.OpenIdConnectApplication == nil {
			return fmt.Errorf("%s is not an OpenID Connect application", name)
		}
		settings := app.OpenIdConnectApplication.GetSettings()
		oauthClient := settings.GetOauthClient()
		jwks := oauthClient.GetJwks()
		got := make(map[string]string)
		for _, k := range jwks.GetKeys() {
			if enc := k.OAuth2ClientJsonEncryptionKeyResponse; enc != nil {
				got[enc.GetKid()] = enc.GetUse()
				continue
			}
			if sig := k.OAuth2ClientJsonSigningKeyResponse; sig != nil {
				var kid string
				var additional map[string]interface{}
				if sig.OAuth2ClientJsonWebKeyRsaResponse != nil {
					kid, additional = sig.OAuth2ClientJsonWebKeyRsaResponse.GetKid(), sig.OAuth2ClientJsonWebKeyRsaResponse.AdditionalProperties
				} else if sig.OAuth2ClientJsonWebKeyECResponse != nil {
					kid, additional = sig.OAuth2ClientJsonWebKeyECResponse.GetKid(), sig.OAuth2ClientJsonWebKeyECResponse.AdditionalProperties
				}
				use, _ := additional["use"].(string)
				got[kid] = use
			}
		}
		if !reflect.DeepEqual(want, got) {
			return fmt.Errorf("unexpected JWKS key use in Okta: want %v, got %v", want, got)
		}
		return nil
	}
}

// TestAccResourceOktaAppOauth_serviceWithJWKSNoKid_OKTA1243728 verifies that a
// JWKS key without a key ID can be created and imported.
func TestAccResourceOktaAppOauth_serviceWithJWKSNoKid_OKTA1243728(t *testing.T) {
	mgr := newFixtureManager("resources", resources.OktaIDaaSAppOAuth, t.Name())
	config := mgr.GetFixtures("service_with_jwks_no_kid.tf", t)
	resourceName := fmt.Sprintf("%s.test", resources.OktaIDaaSAppOAuth)

	acctest.OktaResourceTest(t, resource.TestCase{
		PreCheck:                 acctest.AccPreCheck(t),
		ErrorCheck:               testAccErrorChecks(t),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactoriesForTestAcc(t),
		CheckDestroy:             checkResourceDestroy(resources.OktaIDaaSAppOAuth, createDoesOAuthAppExist()),
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					ensureResourceExists(resourceName, createDoesOAuthAppExist()),
					resource.TestCheckResourceAttr(resourceName, "jwks.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "jwks.0.kty", "RSA"),
					resource.TestCheckResourceAttr(resourceName, "jwks.0.kid", ""),
					resource.TestCheckResourceAttr(resourceName, "jwks.0.e", "AQAB"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				// client_secret is never readable after creation. skip_authentication_policy is
				// provider-only and isn't set on import (see appOAuthImportDefaults).
				ImportStateVerifyIgnore: []string{"client_secret", "skip_authentication_policy"},
			},
		},
	})
}

// TestAccResourceOktaAppOauth_preconfiguredNoType_OKTA1243728 verifies that a
// catalog app with no application_type (Moveworks) can be created, read and
// imported without setting type, and that custom apps still require type.
func TestAccResourceOktaAppOauth_preconfiguredNoType_OKTA1243728(t *testing.T) {
	mgr := newFixtureManager("resources", resources.OktaIDaaSAppOAuth, t.Name())
	customConfig := mgr.GetFixtures("custom_no_type.tf", t)
	config := mgr.GetFixtures("preconfigured_no_type.tf", t)
	resourceName := fmt.Sprintf("%s.test", resources.OktaIDaaSAppOAuth)

	acctest.OktaResourceTest(t, resource.TestCase{
		PreCheck:                 acctest.AccPreCheck(t),
		ErrorCheck:               testAccErrorChecks(t),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactoriesForTestAcc(t),
		CheckDestroy:             checkResourceDestroy(resources.OktaIDaaSAppOAuth, createDoesOAuthAppExist()),
		Steps: []resource.TestStep{
			{
				Config:      customConfig,
				ExpectError: regexp.MustCompile(`'type' is required unless 'preconfigured_app' is set`),
			},
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					ensureResourceExists(resourceName, createDoesOAuthAppExist()),
					resource.TestCheckResourceAttr(resourceName, "preconfigured_app", "moveworks"),
					resource.TestCheckResourceAttr(resourceName, "name", "moveworks"),
					// Moveworks has no OAuth client settings, so type is never set.
					resource.TestCheckNoResourceAttr(resourceName, "type"),
				),
			},
			{
				// No diff, and in particular no replacement on type, on re-plan.
				Config:   config,
				PlanOnly: true,
			},
			{
				ResourceName: resourceName,
				ImportState:  true,
				ImportStateCheck: func(s []*terraform.InstanceState) error {
					if len(s) != 1 {
						return errors.New("failed to import okta_app_oauth into state")
					}
					if got := s[0].Attributes["type"]; got != "" {
						return fmt.Errorf("expected imported type to be empty, got %q", got)
					}
					if got := s[0].Attributes["name"]; got != "moveworks" {
						return fmt.Errorf("expected imported name to be moveworks, got %q", got)
					}
					return nil
				},
			},
		},
	})
}

func TestAccResourceOktaAppOauth_serviceWithJWKSURI(t *testing.T) {
	mgr := newFixtureManager("resources", resources.OktaIDaaSAppOAuth, t.Name())
	config := mgr.GetFixtures("service_with_jwks_uri.tf", t)
	resourceName := fmt.Sprintf("%s.test", resources.OktaIDaaSAppOAuth)

	acctest.OktaResourceTest(t, resource.TestCase{
		PreCheck:                 acctest.AccPreCheck(t),
		ErrorCheck:               testAccErrorChecks(t),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactoriesForTestAcc(t),
		CheckDestroy:             checkResourceDestroy(resources.OktaIDaaSAppOAuth, createDoesOAuthAppExist()),
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					ensureResourceExists(resourceName, createDoesOAuthAppExist()),
					resource.TestCheckResourceAttr(resourceName, "jwks_uri", "https://example.com"),
				),
			},
		},
	})
}

// createDoesAppExist is a compatibility wrapper for other test files
func createDoesAppExist(app interface{}) func(string) (bool, error) {
	// For OAuth apps, ignore the app parameter and use the v6 SDK helper
	return createDoesOAuthAppExist()
}

// createDoesOAuthAppExist checks if an OAuth application exists using v6 SDK
func createDoesOAuthAppExist() func(string) (bool, error) {
	return func(id string) (bool, error) {
		// Use v6 SDK for consistency with the resource implementation
		client := iDaaSAPIClientForTestUtil.OktaSDKClientV6()
		_, response, err := client.ApplicationAPI.GetApplication(context.Background(), id).Execute()

		// Check if it's a 404 error (app doesn't exist)
		if response != nil && response.StatusCode == 404 {
			return false, nil
		}

		if err != nil {
			return false, err
		}

		return true, nil
	}
}

// TestAccResourceOktaAppOauth_redirect_uris relates to issue 1170
//
//	Enable terraform to maintain order of redirect_uris
//
// https://github.com/okta/terraform-provider-okta/issues/1170
func TestAccResourceOktaAppOauth_redirect_uris(t *testing.T) {
	resourceName := fmt.Sprintf("%s.test", resources.OktaIDaaSAppOAuth)
	acctest.OktaResourceTest(t, resource.TestCase{
		PreCheck:                 acctest.AccPreCheck(t),
		ErrorCheck:               testAccErrorChecks(t),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactoriesForTestAcc(t),
		CheckDestroy:             checkResourceDestroy(resources.OktaIDaaSAppOAuth, createDoesOAuthAppExist()),
		Steps: []resource.TestStep{
			{
				Config: `
				resource "okta_app_oauth" "test" {
					label = "example"
					type = "web"
					grant_types = ["authorization_code"]
					wildcard_redirect = "SUBDOMAIN"
					redirect_uris = [
					  "https://one.example.com/",
					  "https://two.example.com/",
					  "https://*.example.com/"
					]
					response_types = ["code"]
				  }
				`,
				Check: resource.ComposeTestCheckFunc(
					ensureResourceExists(resourceName, createDoesOAuthAppExist()),
					resource.TestCheckResourceAttr(resourceName, "redirect_uris.#", "3"),
					resource.TestCheckResourceAttr(resourceName, "wildcard_redirect", "SUBDOMAIN"),
					resource.TestCheckResourceAttr(resourceName, "redirect_uris.0", "https://one.example.com/"),
					resource.TestCheckResourceAttr(resourceName, "redirect_uris.1", "https://two.example.com/"),
					resource.TestCheckResourceAttr(resourceName, "redirect_uris.2", "https://*.example.com/"),
				),
			},
		},
	})
}

func TestAccResourceOktaAppOauth_groups_claim(t *testing.T) {
	resourceName := fmt.Sprintf("%s.test", resources.OktaIDaaSAppOAuth)
	mgr := newFixtureManager("resources", resources.OktaIDaaSAppOAuth, t.Name())
	config := `
resource "okta_app_oauth" "test" {
    label                      = "testAcc_replace_with_uuid"
	type                      = "web"
	grant_types                = ["authorization_code"]
	redirect_uris              = ["https://example.com/"]
	response_types             = ["code"]
	issuer_mode                = "ORG_URL"
	groups_claim {
	  type        = "FILTER" # required
	  filter_type = "REGEX"
	  name        = "groups" # required
	  value       = ".*" # required
	}
  }
`

	acctest.OktaResourceTest(t, resource.TestCase{
		PreCheck:                 acctest.AccPreCheck(t),
		ErrorCheck:               testAccErrorChecks(t),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactoriesForTestAcc(t),
		CheckDestroy:             checkResourceDestroy(resources.OktaIDaaSAppOAuth, createDoesOAuthAppExist()),
		Steps: []resource.TestStep{
			{
				Config: mgr.ConfigReplace(config),
				Check: resource.ComposeTestCheckFunc(
					ensureResourceExists(resourceName, createDoesOAuthAppExist()),
					resource.TestCheckResourceAttr(resourceName, "label", acctest.BuildResourceName(mgr.Seed)),
					resource.TestCheckResourceAttr(resourceName, "status", idaas.StatusActive),
					resource.TestCheckResourceAttr(resourceName, "type", "web"),
					resource.TestCheckResourceAttr(resourceName, "issuer_mode", "ORG_URL"),
					resource.TestCheckResourceAttr(resourceName, "groups_claim.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "groups_claim.0.type", "FILTER"),
					resource.TestCheckResourceAttr(resourceName, "groups_claim.0.filter_type", "REGEX"),
					resource.TestCheckResourceAttr(resourceName, "groups_claim.0.value", ".*"),
					resource.TestCheckResourceAttr(resourceName, "groups_claim.0.name", "groups"),
					resource.TestCheckResourceAttr(resourceName, "groups_claim.0.issuer_mode", "ORG_URL"),
				),
			},
			{
				ResourceName: resourceName,
				ImportState:  true,
				ImportStateCheck: func(s []*terraform.InstanceState) error {
					if len(s) != 1 {
						return errors.New("failed to import schema into state")
					}
					// issue 1536 check if the groups_claim is imported
					rs := s[0]
					if expected, ok := rs.Attributes["groups_claim.#"]; !ok || expected != "1" {
						return errors.New("expected groups_claim to be imported")
					}
					if expected, ok := rs.Attributes["groups_claim.0.type"]; !ok || expected != "FILTER" {
						return errors.New("expected imported groups_claim to have correct type")
					}

					return nil
				},
			},
		},
	})
}

func TestAccResourceOktaAppOauth_timeouts(t *testing.T) {
	mgr := newFixtureManager("resources", resources.OktaIDaaSAppOAuth, t.Name())
	resourceName := fmt.Sprintf("%s.test", resources.OktaIDaaSAppOAuth)
	config := `
resource "okta_app_oauth" "test" {
  label                      = "testAcc_replace_with_uuid"
  type                       = "web"
  grant_types                = ["authorization_code"]
  redirect_uris              = ["http://d.com/"]
  response_types             = ["code"]
  timeouts {
    create = "60m"
    read = "2h"
    update = "30m"
  }
}
`
	acctest.OktaResourceTest(t, resource.TestCase{
		PreCheck:                 acctest.AccPreCheck(t),
		ErrorCheck:               testAccErrorChecks(t),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactoriesForTestAcc(t),
		CheckDestroy:             checkResourceDestroy(resources.OktaIDaaSAppOAuth, createDoesOAuthAppExist()),
		Steps: []resource.TestStep{
			{
				Config: mgr.ConfigReplace(config),
				Check: resource.ComposeTestCheckFunc(
					ensureResourceExists(resourceName, createDoesOAuthAppExist()),
					resource.TestCheckResourceAttr(resourceName, "timeouts.create", "60m"),
					resource.TestCheckResourceAttr(resourceName, "timeouts.read", "2h"),
					resource.TestCheckResourceAttr(resourceName, "timeouts.update", "30m"),
				),
			},
		},
	})
}

func TestAccResourceOktaAppOauth_pkce_required(t *testing.T) {
	mgr := newFixtureManager("resources", resources.OktaIDaaSAppOAuth, t.Name())
	resourceName := fmt.Sprintf("%s.test", resources.OktaIDaaSAppOAuth)
	config := `
resource "okta_app_oauth" "test" {
  label = "testAcc_replace_with_uuid"
  type  = "native"
  pkce_required  = true
  grant_types    = ["authorization_code"]
  redirect_uris  = ["http://d.com/"]
  response_types = ["code"]
}
`
	acctest.OktaResourceTest(t, resource.TestCase{
		PreCheck:                 acctest.AccPreCheck(t),
		ErrorCheck:               testAccErrorChecks(t),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactoriesForTestAcc(t),
		CheckDestroy:             checkResourceDestroy(resources.OktaIDaaSAppOAuth, createDoesOAuthAppExist()),
		Steps: []resource.TestStep{
			{
				Config: mgr.ConfigReplace(config),
				Check: resource.ComposeTestCheckFunc(
					ensureResourceExists(resourceName, createDoesOAuthAppExist()),
					resource.TestCheckResourceAttr(resourceName, "pkce_required", "true"),
				),
			},
		},
	})
}

// TestAccResourceOktaAppOauth_config_combinations
// W.R.T. https://github.com/okta/terraform-provider-okta/issues/1325
// Documentation of the the API behavior of pkce_required when the app type is
// "browser" or "native"
//
// https://developer.okta.com/docs/reference/api/apps/#username-template-object
func TestAccResourceOktaAppOauth_config_combinations(t *testing.T) {
	if acctest.SkipVCRTest(t) {
		// the way this is table tested is not friendly w/ VCR
		return
	}
	mgr := newFixtureManager("resources", resources.OktaIDaaSAppOAuth, t.Name())

	cases := []struct {
		name               string
		config             string
		attrPairs          [][]string
		expectErrorMessage string
	}{
		{
			name: "native-pkce-not-set",
			config: `resource "okta_app_oauth" "%s" {
  label          = "testAcc_replace_with_uuid"
  type           = "native"
  grant_types    = ["authorization_code"]
  redirect_uris  = ["http://example.com/"]
  response_types = ["code"]
}`,
			attrPairs: [][]string{
				{"type", "native"},
				{"pkce_required", "true"},
				{"auto_key_rotation", "true"},
				{"token_endpoint_auth_method", "client_secret_basic"},
			},
		},
		{
			name: "native-pkce-set-true",
			config: `resource "okta_app_oauth" "%s" {
  label          = "testAcc_replace_with_uuid"
  type           = "native"
  pkce_required  = true
  grant_types    = ["authorization_code"]
  redirect_uris  = ["http://example.com/"]
  response_types = ["code"]
}`,
			attrPairs: [][]string{
				{"type", "native"},
				{"pkce_required", "true"},
				{"auto_key_rotation", "true"},
				{"token_endpoint_auth_method", "client_secret_basic"},
			},
		},
		{
			name: "native-pkce-set-false",
			config: `resource "okta_app_oauth" "%s" {
  label          = "testAcc_replace_with_uuid"
  type           = "native"
  pkce_required  = false
  grant_types    = ["authorization_code"]
  redirect_uris  = ["http://example.com/"]
  response_types = ["code"]
}`,
			attrPairs: [][]string{
				{"type", "native"},
				{"pkce_required", "false"},
				{"auto_key_rotation", "true"},
				{"token_endpoint_auth_method", "client_secret_basic"},
			},
		},
		{
			name: "native-pkce-not-set-token-none",
			config: `resource "okta_app_oauth" "%s" {
  label          = "testAcc_replace_with_uuid"
  type           = "native"
  token_endpoint_auth_method = "none"
  grant_types    = ["authorization_code"]
  redirect_uris  = ["http://example.com/"]
  response_types = ["code"]
}`,
			attrPairs: [][]string{
				{"type", "native"},
				{"pkce_required", "true"},
				{"auto_key_rotation", "true"},
				{"token_endpoint_auth_method", "none"},
			},
		},
		{
			name: "native-pkce-set-true-token-none",
			config: `resource "okta_app_oauth" "%s" {
  label          = "testAcc_replace_with_uuid"
  type           = "native"
  pkce_required  = true
  token_endpoint_auth_method = "none"
  grant_types    = ["authorization_code"]
  redirect_uris  = ["http://example.com/"]
  response_types = ["code"]
}`,
			attrPairs: [][]string{
				{"type", "native"},
				{"pkce_required", "true"},
				{"auto_key_rotation", "true"},
				{"token_endpoint_auth_method", "none"},
			},
		},
		{
			name: "native-pkce-set-false-token-none",
			config: `resource "okta_app_oauth" "%s" {
  label          = "testAcc_replace_with_uuid"
  type           = "native"
  pkce_required  = false
  token_endpoint_auth_method = "none"
  grant_types    = ["authorization_code"]
  redirect_uris  = ["http://example.com/"]
  response_types = ["code"]
}`,
			expectErrorMessage: `''pkce_required'' must be set to true when ''token_endpoint_auth_method'' is ''none''`,
			attrPairs: [][]string{
				{"should-not", "get-here"},
			},
		},
		{
			name: "browser-pkce-not-set",
			config: `resource "okta_app_oauth" "%s" {
  label          = "testAcc_replace_with_uuid"
  type           = "browser"
  grant_types    = ["authorization_code"]
  redirect_uris  = ["http://example.com/"]
  response_types = ["code"]
}`,
			attrPairs: [][]string{
				{"type", "browser"},
				{"pkce_required", "true"},
				{"auto_key_rotation", "true"},
				{"token_endpoint_auth_method", "client_secret_basic"},
			},
		},
		{
			name: "browser-pkce-set-true",
			config: `resource "okta_app_oauth" "%s" {
  label          = "testAcc_replace_with_uuid"
  type           = "browser"
  pkce_required  = true
  grant_types    = ["authorization_code"]
  redirect_uris  = ["http://example.com/"]
  response_types = ["code"]
}`,
			attrPairs: [][]string{
				{"type", "browser"},
				{"pkce_required", "true"},
				{"auto_key_rotation", "true"},
				{"token_endpoint_auth_method", "client_secret_basic"},
			},
		},
		{
			name: "browser-pkce-set-false",
			config: `resource "okta_app_oauth" "%s" {
  label          = "testAcc_replace_with_uuid"
  type           = "browser"
  pkce_required  = false
  grant_types    = ["authorization_code"]
  redirect_uris  = ["http://example.com/"]
  response_types = ["code"]
}`,
			attrPairs: [][]string{
				{"type", "browser"},
				{"pkce_required", "false"},
				{"auto_key_rotation", "true"},
				{"token_endpoint_auth_method", "client_secret_basic"},
			},
		},
		{
			name: "browser-pkce-not-set-token-none",
			config: `resource "okta_app_oauth" "%s" {
  label          = "testAcc_replace_with_uuid"
  type           = "browser"
  token_endpoint_auth_method = "none"
  grant_types    = ["authorization_code"]
  redirect_uris  = ["http://example.com/"]
  response_types = ["code"]
}`,
			attrPairs: [][]string{
				{"type", "browser"},
				{"pkce_required", "true"},
				{"auto_key_rotation", "true"},
				{"token_endpoint_auth_method", "none"},
			},
		},
		{
			name: "browser-pkce-set-true-token-none",
			config: `resource "okta_app_oauth" "%s" {
  label          = "testAcc_replace_with_uuid"
  type           = "browser"
  pkce_required  = true
  token_endpoint_auth_method = "none"
  grant_types    = ["authorization_code"]
  redirect_uris  = ["http://example.com/"]
  response_types = ["code"]
}`,
			attrPairs: [][]string{
				{"type", "browser"},
				{"pkce_required", "true"},
				{"auto_key_rotation", "true"},
				{"token_endpoint_auth_method", "none"},
			},
		},
		{
			name: "browser-pkce-set-false-token-none",
			config: `resource "okta_app_oauth" "%s" {
  label          = "testAcc_replace_with_uuid"
  type           = "browser"
  pkce_required  = false
  token_endpoint_auth_method = "none"
  grant_types    = ["authorization_code"]
  redirect_uris  = ["http://example.com/"]
  response_types = ["code"]
}`,
			expectErrorMessage: `''pkce_required'' must be set to true when ''token_endpoint_auth_method'' is ''none''`,
			attrPairs: [][]string{
				{"should-not", "get-here"},
			},
		},
		{
			name: "web-pkce-not-set",
			config: `resource "okta_app_oauth" "%s" {
  label          = "testAcc_replace_with_uuid"
  type           = "web"
  grant_types    = ["authorization_code"]
  redirect_uris  = ["http://example.com/"]
  response_types = ["code"]
}`,
			attrPairs: [][]string{
				{"type", "web"},
				{"pkce_required", "false"},
				{"auto_key_rotation", "true"},
				{"token_endpoint_auth_method", "client_secret_basic"},
			},
		},
		{
			name: "web-pkce-set-true",
			config: `resource "okta_app_oauth" "%s" {
  label          = "testAcc_replace_with_uuid"
  type           = "web"
  pkce_required  = true
  grant_types    = ["authorization_code"]
  redirect_uris  = ["http://example.com/"]
  response_types = ["code"]
}`,
			attrPairs: [][]string{
				{"type", "web"},
				{"pkce_required", "true"},
				{"auto_key_rotation", "true"},
				{"token_endpoint_auth_method", "client_secret_basic"},
			},
		},
		{
			name: "web-pkce-set-false",
			config: `resource "okta_app_oauth" "%s" {
  label          = "testAcc_replace_with_uuid"
  type           = "web"
  pkce_required  = false
  grant_types    = ["authorization_code"]
  redirect_uris  = ["http://example.com/"]
  response_types = ["code"]
}`,
			attrPairs: [][]string{
				{"type", "web"},
				{"pkce_required", "false"},
				{"auto_key_rotation", "true"},
				{"token_endpoint_auth_method", "client_secret_basic"},
			},
		},
		{
			name: "web-pkce-not-set-token-none",
			config: `resource "okta_app_oauth" "%s" {
  label          = "testAcc_replace_with_uuid"
  type           = "web"
  token_endpoint_auth_method = "none"
  grant_types    = ["authorization_code"]
  redirect_uris  = ["http://example.com/"]
  response_types = ["code"]
}`,
			expectErrorMessage: `''pkce_required'' must be set to true when ''token_endpoint_auth_method'' is ''none''`,
			attrPairs: [][]string{
				{"should-not", "get-here"},
			},
		},
		{
			name: "web-pkce-set-true-token-none",
			config: `resource "okta_app_oauth" "%s" {
  label          = "testAcc_replace_with_uuid"
  type           = "web"
  pkce_required  = true
  token_endpoint_auth_method = "none"
  grant_types    = ["authorization_code"]
  redirect_uris  = ["http://example.com/"]
  response_types = ["code"]
}`,
			expectErrorMessage: `token_endpoint_auth_method: 'token_endpoint_auth_method' is invalid. Valid values: [client_secret_basic, client_secret_post, client_secret_jwt, private_key_jwt]`,
			attrPairs: [][]string{
				{"should-not", "get-here"},
			},
		},
		{
			name: "web-pkce-set-false-token-none",
			config: `resource "okta_app_oauth" "%s" {
  label          = "testAcc_replace_with_uuid"
  type           = "web"
  pkce_required  = false
  token_endpoint_auth_method = "none"
  grant_types    = ["authorization_code"]
  redirect_uris  = ["http://example.com/"]
  response_types = ["code"]
}`,
			expectErrorMessage: `''pkce_required'' must be set to true when ''token_endpoint_auth_method'' is ''none''`,
			attrPairs: [][]string{
				{"should-not", "get-here"},
			},
		},
	}
	for _, test := range cases {
		resourceName := fmt.Sprintf("%s.%s", resources.OktaIDaaSAppOAuth, test.name)
		config := fmt.Sprintf(test.config, test.name)
		testFuncs := []resource.TestCheckFunc{
			ensureResourceExists(resourceName, createDoesOAuthAppExist()),
		}
		for _, pair := range test.attrPairs {
			testFuncs = append(testFuncs, resource.TestCheckResourceAttr(resourceName, pair[0], pair[1]))
		}
		errorCheck := testAccErrorChecks(t)
		if test.expectErrorMessage != "" {
			errorCheck = func(err error) error {
				if err == nil {
					return errors.New("expected an error")
				}
				if !strings.Contains(err.Error(), test.expectErrorMessage) {
					return fmt.Errorf("expected error %q, got %q", test.expectErrorMessage, err.Error())
				}
				return nil
			}
		}

		acctest.OktaResourceTest(t, resource.TestCase{
			PreCheck:                 acctest.AccPreCheck(t),
			ErrorCheck:               errorCheck,
			ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactoriesForTestAcc(t),
			CheckDestroy:             checkResourceDestroy(resources.OktaIDaaSAppOAuth, createDoesOAuthAppExist()),
			Steps: []resource.TestStep{
				{
					Config: mgr.ConfigReplace(config),
					Check:  resource.ComposeTestCheckFunc(testFuncs...),
				},
			},
		})
	}
}

func TestAccResourceOktaAppOauth_omitSecretSafeEnable(t *testing.T) {
	mgr := newFixtureManager("resources", resources.OktaIDaaSAppOAuth, t.Name())
	omit_secret_off := mgr.GetFixtures("omit_secret_off.tf", t)
	omit_secret_on := mgr.GetFixtures("omit_secret_on.tf", t)
	resourceName := fmt.Sprintf("%s.test", resources.OktaIDaaSAppOAuth)

	acctest.OktaResourceTest(t, resource.TestCase{
		PreCheck:                 acctest.AccPreCheck(t),
		ErrorCheck:               testAccErrorChecks(t),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactoriesForTestAcc(t),
		CheckDestroy:             checkResourceDestroy(resources.OktaIDaaSAppOAuth, createDoesOAuthAppExist()),
		Steps: []resource.TestStep{
			{
				Config: omit_secret_off,
				Check: resource.ComposeTestCheckFunc(
					ensureResourceExists(resourceName, createDoesOAuthAppExist()),
					resource.TestCheckResourceAttrSet(resourceName, "client_id"),
					resource.TestCheckResourceAttrSet(resourceName, "client_secret"),
				),
			},
			{
				Config: omit_secret_on,
				Check: resource.ComposeTestCheckFunc(
					ensureResourceExists(resourceName, createDoesOAuthAppExist()),
					resource.TestCheckResourceAttrSet(resourceName, "client_id"),
					resource.TestCheckResourceAttr(resourceName, "client_secret", ""),
				),
			},
		},
	})
}

// TestAccResourceOktaAppOauth_2659 covers auto_key_rotation: explicit true/false and default (omit).
// See https://github.com/okta/terraform-provider-okta/issues/2659
func TestAccResourceOktaAppOauth_2659(t *testing.T) {
	mgr := newFixtureManager("resources", resources.OktaIDaaSAppOAuth, t.Name())
	resourceName := fmt.Sprintf("%s.test", resources.OktaIDaaSAppOAuth)

	// Minimal config: no groups_claim to keep VCR cassette small. Label uses replace_with_uuid for VCR seed.
	createTrue := `
resource "okta_app_oauth" "test" {
  label          = "testAcc_replace_with_uuid"
  type           = "web"
  auto_key_rotation = true
  grant_types    = ["authorization_code"]
  redirect_uris = ["https://example.com/callback"]
  response_types = ["code"]
}
`
	explicitFalse := `
resource "okta_app_oauth" "test" {
  label          = "testAcc_replace_with_uuid"
  type           = "web"
  auto_key_rotation = false
  grant_types    = ["authorization_code"]
  redirect_uris = ["https://example.com/callback"]
  response_types = ["code"]
}
`
	omitDefault := `
resource "okta_app_oauth" "test" {
  label          = "testAcc_replace_with_uuid"
  type           = "web"
  grant_types    = ["authorization_code"]
  redirect_uris = ["https://example.com/callback"]
  response_types = ["code"]
}
`

	acctest.OktaResourceTest(t, resource.TestCase{
		PreCheck:                 acctest.AccPreCheck(t),
		ErrorCheck:               testAccErrorChecks(t),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactoriesForTestAcc(t),
		CheckDestroy:             checkResourceDestroy(resources.OktaIDaaSAppOAuth, createDoesOAuthAppExist()),
		Steps: []resource.TestStep{
			// Create with explicit true; API returns true.
			{
				Config: mgr.ConfigReplace(createTrue),
				Check: resource.ComposeTestCheckFunc(
					ensureResourceExists(resourceName, createDoesOAuthAppExist()),
					resource.TestCheckResourceAttr(resourceName, "auto_key_rotation", "true"),
				),
			},
			// Case 1: explicit true when existing is true -> no change
			{
				Config: mgr.ConfigReplace(createTrue),
				Check:  resource.TestCheckResourceAttr(resourceName, "auto_key_rotation", "true"),
			},
			// Case 2: explicit false when existing is true -> update to false
			{
				Config: mgr.ConfigReplace(explicitFalse),
				Check:  resource.TestCheckResourceAttr(resourceName, "auto_key_rotation", "false"),
			},
			// Case 4: explicit true when existing is false -> update to true
			{
				Config: mgr.ConfigReplace(createTrue),
				Check:  resource.TestCheckResourceAttr(resourceName, "auto_key_rotation", "true"),
			},
			// Case 3: omit (default) when existing is true -> no change
			{
				Config: mgr.ConfigReplace(omitDefault),
				Check:  resource.TestCheckResourceAttr(resourceName, "auto_key_rotation", "true"),
			},
			// Apply false so next step has existing false
			{
				Config: mgr.ConfigReplace(explicitFalse),
				Check:  resource.TestCheckResourceAttr(resourceName, "auto_key_rotation", "false"),
			},
			// Case 5: explicit false when existing is false -> no change
			{
				Config: mgr.ConfigReplace(explicitFalse),
				Check:  resource.TestCheckResourceAttr(resourceName, "auto_key_rotation", "false"),
			},
			// Case 6: omit (default) when existing is false -> update to true
			{
				Config: mgr.ConfigReplace(omitDefault),
				Check:  resource.TestCheckResourceAttr(resourceName, "auto_key_rotation", "true"),
			},
		},
	})
}

func TestAccResourceOktaAppOauth_1952(t *testing.T) {
	mgr := newFixtureManager("resources", resources.OktaIDaaSAppOAuth, t.Name())
	resourceName := fmt.Sprintf("%s.test", resources.OktaIDaaSAppOAuth)
	config := `
resource "okta_app_oauth" "test" {
	label         = "MyApp"
	type          = "web"
	redirect_uris = ["http://d.com/"]
	hide_ios      = true
	hide_web      = true
	omit_secret   = true
	}
`
	acctest.OktaResourceTest(t, resource.TestCase{
		PreCheck:                 acctest.AccPreCheck(t),
		ErrorCheck:               testAccErrorChecks(t),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactoriesForTestAcc(t),
		CheckDestroy:             checkResourceDestroy(resources.OktaIDaaSAppOAuth, createDoesOAuthAppExist()),
		Steps: []resource.TestStep{
			{
				Config: mgr.ConfigReplace(config),
				Check: resource.ComposeTestCheckFunc(
					ensureResourceExists(resourceName, createDoesOAuthAppExist()),
					resource.TestCheckResourceAttr(resourceName, "grant_types.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "grant_types.0", "authorization_code"),
				),
			},
		},
	})
}

// TestAccResourceOktaAppOauth_preconfigured tests creating and updating OAuth applications
// using preconfigured apps from the Okta Integration Network (test1-test3), as well as
// custom OAuth apps (test4-test5). groups_claim is not supported for preconfigured apps
// and should be skipped without error.
func TestAccResourceOktaAppOauth_preconfigured(t *testing.T) {
	mgr := newFixtureManager("resources", resources.OktaIDaaSAppOAuth, t.Name())
	config := mgr.GetFixtures("basic_preconfigured_apps.tf", t)
	updatedConfig := mgr.GetFixtures("basic_preconfigured_apps_updated.tf", t)

	acctest.OktaResourceTest(t, resource.TestCase{
		PreCheck:                 acctest.AccPreCheck(t),
		ErrorCheck:               testAccErrorChecks(t),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactoriesForTestAcc(t),
		CheckDestroy:             checkResourceDestroy(resources.OktaIDaaSAppOAuth, createDoesOAuthAppExist()),
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					// test1: strongdm preconfigured app
					ensureResourceExists(fmt.Sprintf("%s.test1", resources.OktaIDaaSAppOAuth), createDoesOAuthAppExist()),
					resource.TestCheckResourceAttr(fmt.Sprintf("%s.test1", resources.OktaIDaaSAppOAuth), "preconfigured_app", "strongdm"),
					resource.TestCheckResourceAttr(fmt.Sprintf("%s.test1", resources.OktaIDaaSAppOAuth), "label", "StrongDM"),
					resource.TestCheckResourceAttr(fmt.Sprintf("%s.test1", resources.OktaIDaaSAppOAuth), "status", idaas.StatusActive),
					resource.TestCheckResourceAttr(fmt.Sprintf("%s.test1", resources.OktaIDaaSAppOAuth), "type", "web"),
					resource.TestCheckResourceAttr(fmt.Sprintf("%s.test1", resources.OktaIDaaSAppOAuth), "name", "strongdm"),
					// test2: Applauz preconfigured app
					ensureResourceExists(fmt.Sprintf("%s.test2", resources.OktaIDaaSAppOAuth), createDoesOAuthAppExist()),
					resource.TestCheckResourceAttr(fmt.Sprintf("%s.test2", resources.OktaIDaaSAppOAuth), "preconfigured_app", "Applauz"),
					resource.TestCheckResourceAttr(fmt.Sprintf("%s.test2", resources.OktaIDaaSAppOAuth), "label", "Applauz"),
					resource.TestCheckResourceAttr(fmt.Sprintf("%s.test2", resources.OktaIDaaSAppOAuth), "status", idaas.StatusActive),
					resource.TestCheckResourceAttr(fmt.Sprintf("%s.test2", resources.OktaIDaaSAppOAuth), "type", "web"),
					resource.TestCheckResourceAttr(fmt.Sprintf("%s.test2", resources.OktaIDaaSAppOAuth), "name", "applauz"),
					// test3: Deel preconfigured app
					ensureResourceExists(fmt.Sprintf("%s.test3", resources.OktaIDaaSAppOAuth), createDoesOAuthAppExist()),
					resource.TestCheckResourceAttr(fmt.Sprintf("%s.test3", resources.OktaIDaaSAppOAuth), "preconfigured_app", "Deel"),
					resource.TestCheckResourceAttr(fmt.Sprintf("%s.test3", resources.OktaIDaaSAppOAuth), "label", "Deel"),
					resource.TestCheckResourceAttr(fmt.Sprintf("%s.test3", resources.OktaIDaaSAppOAuth), "status", idaas.StatusActive),
					resource.TestCheckResourceAttr(fmt.Sprintf("%s.test3", resources.OktaIDaaSAppOAuth), "type", "web"),
					resource.TestCheckResourceAttr(fmt.Sprintf("%s.test3", resources.OktaIDaaSAppOAuth), "name", "deel"),
					// test4: custom app (no preconfigured_app)
					ensureResourceExists(fmt.Sprintf("%s.test4", resources.OktaIDaaSAppOAuth), createDoesOAuthAppExist()),
					resource.TestCheckResourceAttr(fmt.Sprintf("%s.test4", resources.OktaIDaaSAppOAuth), "label", "StrongDM_CUSTOM"),
					resource.TestCheckResourceAttr(fmt.Sprintf("%s.test4", resources.OktaIDaaSAppOAuth), "status", idaas.StatusActive),
					resource.TestCheckResourceAttr(fmt.Sprintf("%s.test4", resources.OktaIDaaSAppOAuth), "type", "web"),
					resource.TestCheckResourceAttr(fmt.Sprintf("%s.test4", resources.OktaIDaaSAppOAuth), "redirect_uris.#", "1"),
					resource.TestCheckResourceAttr(fmt.Sprintf("%s.test4", resources.OktaIDaaSAppOAuth), "redirect_uris.0", "http://redirect-uri-2.com/"),
					// test5: custom app with grant types and issuer_mode
					ensureResourceExists(fmt.Sprintf("%s.test5", resources.OktaIDaaSAppOAuth), createDoesOAuthAppExist()),
					resource.TestCheckResourceAttr(fmt.Sprintf("%s.test5", resources.OktaIDaaSAppOAuth), "label", "CustomApp001"),
					resource.TestCheckResourceAttr(fmt.Sprintf("%s.test5", resources.OktaIDaaSAppOAuth), "status", idaas.StatusActive),
					resource.TestCheckResourceAttr(fmt.Sprintf("%s.test5", resources.OktaIDaaSAppOAuth), "type", "web"),
					resource.TestCheckResourceAttr(fmt.Sprintf("%s.test5", resources.OktaIDaaSAppOAuth), "grant_types.#", "2"),
					resource.TestCheckResourceAttr(fmt.Sprintf("%s.test5", resources.OktaIDaaSAppOAuth), "redirect_uris.#", "1"),
					resource.TestCheckResourceAttr(fmt.Sprintf("%s.test5", resources.OktaIDaaSAppOAuth), "redirect_uris.0", "http://redirect-uri.com/"),
					resource.TestCheckResourceAttr(fmt.Sprintf("%s.test5", resources.OktaIDaaSAppOAuth), "issuer_mode", "ORG_URL"),
				),
			},
			{
				Config: updatedConfig,
				Check: resource.ComposeTestCheckFunc(
					// test1: updated label + redirect URI added
					ensureResourceExists(fmt.Sprintf("%s.test1", resources.OktaIDaaSAppOAuth), createDoesOAuthAppExist()),
					resource.TestCheckResourceAttr(fmt.Sprintf("%s.test1", resources.OktaIDaaSAppOAuth), "preconfigured_app", "strongdm"),
					resource.TestCheckResourceAttr(fmt.Sprintf("%s.test1", resources.OktaIDaaSAppOAuth), "label", "StrongDM_Updated"),
					resource.TestCheckResourceAttr(fmt.Sprintf("%s.test1", resources.OktaIDaaSAppOAuth), "name", "strongdm"),
					resource.TestCheckResourceAttr(fmt.Sprintf("%s.test1", resources.OktaIDaaSAppOAuth), "redirect_uris.#", "1"),
					resource.TestCheckResourceAttr(fmt.Sprintf("%s.test1", resources.OktaIDaaSAppOAuth), "redirect_uris.0", "https://strongdm.example.com/callback"),
					// test2: updated label + redirect URI added
					ensureResourceExists(fmt.Sprintf("%s.test2", resources.OktaIDaaSAppOAuth), createDoesOAuthAppExist()),
					resource.TestCheckResourceAttr(fmt.Sprintf("%s.test2", resources.OktaIDaaSAppOAuth), "preconfigured_app", "Applauz"),
					resource.TestCheckResourceAttr(fmt.Sprintf("%s.test2", resources.OktaIDaaSAppOAuth), "label", "Applauz_Updated"),
					resource.TestCheckResourceAttr(fmt.Sprintf("%s.test2", resources.OktaIDaaSAppOAuth), "name", "applauz"),
					resource.TestCheckResourceAttr(fmt.Sprintf("%s.test2", resources.OktaIDaaSAppOAuth), "redirect_uris.#", "1"),
					resource.TestCheckResourceAttr(fmt.Sprintf("%s.test2", resources.OktaIDaaSAppOAuth), "redirect_uris.0", "https://applauz.example.com/callback"),
					// test3: updated label + redirect URI added
					ensureResourceExists(fmt.Sprintf("%s.test3", resources.OktaIDaaSAppOAuth), createDoesOAuthAppExist()),
					resource.TestCheckResourceAttr(fmt.Sprintf("%s.test3", resources.OktaIDaaSAppOAuth), "preconfigured_app", "Deel"),
					resource.TestCheckResourceAttr(fmt.Sprintf("%s.test3", resources.OktaIDaaSAppOAuth), "label", "Deel_Updated"),
					resource.TestCheckResourceAttr(fmt.Sprintf("%s.test3", resources.OktaIDaaSAppOAuth), "redirect_uris.#", "1"),
					resource.TestCheckResourceAttr(fmt.Sprintf("%s.test3", resources.OktaIDaaSAppOAuth), "redirect_uris.0", "https://deel.example.com/callback"),
					// test4: updated label + updated redirect URI
					ensureResourceExists(fmt.Sprintf("%s.test4", resources.OktaIDaaSAppOAuth), createDoesOAuthAppExist()),
					resource.TestCheckResourceAttr(fmt.Sprintf("%s.test4", resources.OktaIDaaSAppOAuth), "label", "StrongDM_CUSTOM_Updated"),
					resource.TestCheckResourceAttr(fmt.Sprintf("%s.test4", resources.OktaIDaaSAppOAuth), "redirect_uris.#", "1"),
					resource.TestCheckResourceAttr(fmt.Sprintf("%s.test4", resources.OktaIDaaSAppOAuth), "redirect_uris.0", "http://redirect-uri-2-updated.com/"),
					// test5: updated label + updated redirect URI
					ensureResourceExists(fmt.Sprintf("%s.test5", resources.OktaIDaaSAppOAuth), createDoesOAuthAppExist()),
					resource.TestCheckResourceAttr(fmt.Sprintf("%s.test5", resources.OktaIDaaSAppOAuth), "label", "CustomApp001_Updated"),
					resource.TestCheckResourceAttr(fmt.Sprintf("%s.test5", resources.OktaIDaaSAppOAuth), "redirect_uris.#", "1"),
					resource.TestCheckResourceAttr(fmt.Sprintf("%s.test5", resources.OktaIDaaSAppOAuth), "redirect_uris.0", "http://redirect-uri-updated.com/"),
					resource.TestCheckResourceAttr(fmt.Sprintf("%s.test5", resources.OktaIDaaSAppOAuth), "issuer_mode", "ORG_URL"),
				),
			},
		},
	})
}

func TestAccResourceOktaAppOauth_skipAuthenticationPolicy(t *testing.T) {
	mgr := newFixtureManager("resources", resources.OktaIDaaSAppOAuth, t.Name())
	resourceName := fmt.Sprintf("%s.test", resources.OktaIDaaSAppOAuth)
	config := `
resource "okta_app_oauth" "test" {
	label                     = "testAcc_replace_with_uuid"
	type                      = "web"
	grant_types               = ["authorization_code"]
	redirect_uris             = ["http://d.com/"]
	response_types            = ["code"]
	skip_authentication_policy = true
}`
	acctest.OktaResourceTest(t, resource.TestCase{
		PreCheck:                 acctest.AccPreCheck(t),
		ErrorCheck:               testAccErrorChecks(t),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactoriesForTestAcc(t),
		CheckDestroy:             checkResourceDestroy(resources.OktaIDaaSAppOAuth, createDoesOAuthAppExist()),
		Steps: []resource.TestStep{
			{
				Config: mgr.ConfigReplace(config),
				Check: resource.ComposeTestCheckFunc(
					ensureResourceExists(resourceName, createDoesOAuthAppExist()),
					resource.TestCheckResourceAttr(resourceName, "label", acctest.BuildResourceName(mgr.Seed)),
					resource.TestCheckResourceAttr(resourceName, "status", idaas.StatusActive),
					resource.TestCheckResourceAttr(resourceName, "type", "web"),
					resource.TestCheckResourceAttr(resourceName, "skip_authentication_policy", "true"),
					resource.TestCheckResourceAttrSet(resourceName, "client_id"),
					resource.TestCheckResourceAttrSet(resourceName, "client_secret"),
				),
			},
		},
	})
}

func TestAccResourceOktaAppOauth_skipAuthenticationPolicyUpdate(t *testing.T) {
	mgr := newFixtureManager("resources", resources.OktaIDaaSAppOAuth, t.Name())
	resourceName := fmt.Sprintf("%s.test", resources.OktaIDaaSAppOAuth)
	config := `
resource "okta_app_oauth" "test" {
	label                     = "testAcc_replace_with_uuid"
	type                      = "web"
	grant_types               = ["authorization_code"]
	redirect_uris             = ["http://d.com/"]
	response_types            = ["code"]
	skip_authentication_policy = false
}`
	updatedConfig := `
resource "okta_app_oauth" "test" {
	label                     = "testAcc_replace_with_uuid"
	type                      = "web"
	grant_types               = ["authorization_code"]
	redirect_uris             = ["http://d.com/"]
	response_types            = ["code"]
	skip_authentication_policy = true
}`
	acctest.OktaResourceTest(t, resource.TestCase{
		PreCheck:                 acctest.AccPreCheck(t),
		ErrorCheck:               testAccErrorChecks(t),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactoriesForTestAcc(t),
		CheckDestroy:             checkResourceDestroy(resources.OktaIDaaSAppOAuth, createDoesOAuthAppExist()),
		Steps: []resource.TestStep{
			{
				Config: mgr.ConfigReplace(config),
				Check: resource.ComposeTestCheckFunc(
					ensureResourceExists(resourceName, createDoesOAuthAppExist()),
					resource.TestCheckResourceAttr(resourceName, "label", acctest.BuildResourceName(mgr.Seed)),
					resource.TestCheckResourceAttr(resourceName, "status", idaas.StatusActive),
					resource.TestCheckResourceAttr(resourceName, "skip_authentication_policy", "false"),
				),
			},
			{
				Config: mgr.ConfigReplace(updatedConfig),
				Check: resource.ComposeTestCheckFunc(
					ensureResourceExists(resourceName, createDoesOAuthAppExist()),
					resource.TestCheckResourceAttr(resourceName, "label", acctest.BuildResourceName(mgr.Seed)),
					resource.TestCheckResourceAttr(resourceName, "status", idaas.StatusActive),
					resource.TestCheckResourceAttr(resourceName, "skip_authentication_policy", "true"),
				),
			},
		},
	})
}

func TestAccResourceOktaAppOauth_skipAuthenticationPolicyServiceType(t *testing.T) {
	mgr := newFixtureManager("resources", resources.OktaIDaaSAppOAuth, t.Name())
	resourceName := fmt.Sprintf("%s.test", resources.OktaIDaaSAppOAuth)
	config := `
resource "okta_app_oauth" "test" {
	label                     = "testAcc_replace_with_uuid"
	type                      = "service"
	grant_types               = ["client_credentials"]
	skip_authentication_policy = true
}`
	acctest.OktaResourceTest(t, resource.TestCase{
		PreCheck:                 acctest.AccPreCheck(t),
		ErrorCheck:               testAccErrorChecks(t),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactoriesForTestAcc(t),
		CheckDestroy:             checkResourceDestroy(resources.OktaIDaaSAppOAuth, createDoesOAuthAppExist()),
		Steps: []resource.TestStep{
			{
				Config: mgr.ConfigReplace(config),
				Check: resource.ComposeTestCheckFunc(
					ensureResourceExists(resourceName, createDoesOAuthAppExist()),
					resource.TestCheckResourceAttr(resourceName, "label", acctest.BuildResourceName(mgr.Seed)),
					resource.TestCheckResourceAttr(resourceName, "status", idaas.StatusActive),
					resource.TestCheckResourceAttr(resourceName, "type", "service"),
					resource.TestCheckResourceAttr(resourceName, "skip_authentication_policy", "true"),
					resource.TestCheckResourceAttrSet(resourceName, "client_id"),
					resource.TestCheckResourceAttrSet(resourceName, "client_secret"),
				),
			},
		},
	})
}

// TestAccResourceOktaAppOauth_backchannelCustomAuthenticatorId_GH2408 covers GH-2408:
// the okta_app_oauth resource exposes backchannel_custom_authenticator_id so a CIBA
// (urn:openid:params:grant-type:ciba) client can bind to a custom authenticator.
// The test creates a custom_app authenticator, wires its id into the OAuth app, and
// verifies the value round-trips through state on create and on import.
func TestAccResourceOktaAppOauth_backchannelCustomAuthenticatorId_GH2408(t *testing.T) {
	mgr := newFixtureManager("resources", resources.OktaIDaaSAppOAuth, t.Name())
	appResourceName := fmt.Sprintf("%s.test", resources.OktaIDaaSAppOAuth)
	config := mgr.GetFixtures("basic-ciba.tf", t)

	acctest.OktaResourceTest(t, resource.TestCase{
		PreCheck:                 acctest.AccPreCheck(t),
		ErrorCheck:               testAccErrorChecks(t),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactoriesForTestAcc(t),
		CheckDestroy:             checkResourceDestroy(resources.OktaIDaaSAppOAuth, createDoesOAuthAppExist()),
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					ensureResourceExists(appResourceName, createDoesOAuthAppExist()),
					resource.TestCheckResourceAttr(appResourceName, "label", "GH2408_CIBA"),
					resource.TestCheckResourceAttr(appResourceName, "status", idaas.StatusActive),
					resource.TestCheckResourceAttr(appResourceName, "type", "web"),
					resource.TestCheckResourceAttr(appResourceName, "grant_types.#", "3"),
					resource.TestCheckTypeSetElemAttr(appResourceName, "grant_types.*", "urn:openid:params:grant-type:ciba"),
					resource.TestCheckResourceAttrSet(appResourceName, "backchannel_custom_authenticator_id"),
				),
			},
			{
				ResourceName: appResourceName,
				ImportState:  true,
				ImportStateCheck: func(s []*terraform.InstanceState) error {
					if len(s) != 1 {
						return errors.New("failed to import okta_app_oauth into state")
					}
					attrs := s[0].Attributes
					got, ok := attrs["backchannel_custom_authenticator_id"]
					if !ok || got == "" {
						return errors.New("expected backchannel_custom_authenticator_id to be populated on import")
					}
					return nil
				},
			},
		},
	})
}

// TestAccResourceOktaAppOauth_dpopBoundAccessTokens_OKTA1223484 covers OKTA-1223484:
// okta_app_oauth exposes dpop_bound_access_tokens so DPoP (Demonstrating Proof-of-Possession)
// can be managed as code instead of by hand in the admin console.
//
// The middle step is the regression guard. Before the fix the v6 SDK settings constructor seeded
// dpop_bound_access_tokens with false, so an apply that never mentioned the attribute still wrote
// false and turned DPoP off. That step omits the attribute entirely and changes enduser_note to
// force a real update call, then asserts DPoP is still enabled.
func TestAccResourceOktaAppOauth_dpopBoundAccessTokens_OKTA1223484(t *testing.T) {
	mgr := newFixtureManager("resources", resources.OktaIDaaSAppOAuth, t.Name())
	enabled := mgr.GetFixtures("dpop_bound_access_tokens.tf", t)
	omitted := mgr.GetFixtures("dpop_bound_access_tokens_omitted.tf", t)
	disabled := mgr.GetFixtures("dpop_bound_access_tokens_disabled.tf", t)
	resourceName := fmt.Sprintf("%s.test", resources.OktaIDaaSAppOAuth)

	acctest.OktaResourceTest(t, resource.TestCase{
		PreCheck:                 acctest.AccPreCheck(t),
		ErrorCheck:               testAccErrorChecks(t),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactoriesForTestAcc(t),
		CheckDestroy:             checkResourceDestroy(resources.OktaIDaaSAppOAuth, createDoesOAuthAppExist()),
		Steps: []resource.TestStep{
			{
				Config: enabled,
				Check: resource.ComposeTestCheckFunc(
					ensureResourceExists(resourceName, createDoesOAuthAppExist()),
					resource.TestCheckResourceAttr(resourceName, "label", acctest.BuildResourceName(mgr.Seed)),
					resource.TestCheckResourceAttr(resourceName, "type", "web"),
					resource.TestCheckResourceAttr(resourceName, "dpop_bound_access_tokens", "true"),
				),
			},
			{
				Config: omitted,
				Check: resource.ComposeTestCheckFunc(
					ensureResourceExists(resourceName, createDoesOAuthAppExist()),
					resource.TestCheckResourceAttr(resourceName, "enduser_note", "dpop omitted update"),
					// Omitting the attribute must leave the enabled value alone, not reset it to false.
					resource.TestCheckResourceAttr(resourceName, "dpop_bound_access_tokens", "true"),
				),
			},
			{
				Config: disabled,
				Check: resource.ComposeTestCheckFunc(
					ensureResourceExists(resourceName, createDoesOAuthAppExist()),
					resource.TestCheckResourceAttr(resourceName, "dpop_bound_access_tokens", "false"),
				),
			},
			{
				ResourceName: resourceName,
				ImportState:  true,
				ImportStateCheck: func(s []*terraform.InstanceState) error {
					if len(s) != 1 {
						return errors.New("failed to import okta_app_oauth into state")
					}
					if got := s[0].Attributes["dpop_bound_access_tokens"]; got != "false" {
						return fmt.Errorf("expected dpop_bound_access_tokens to be \"false\" on import, got %q", got)
					}
					return nil
				},
			},
		},
	})
}

// TestAppOAuthImporterSetsDefaults covers GH-2290: Read never sets these
// arguments from the API, so without the importer writing their defaults the
// first plan after `terraform import` shows a change from null to the default.
func TestAppOAuthImporterSetsDefaults(t *testing.T) {
	r := idaas.ProviderResources()[resources.OktaIDaaSAppOAuth]

	// The generic app importer also accepts "<id>/<bool argument>"; that must
	// keep working.
	for importID, wantSkipAuthPolicy := range map[string]string{
		"0oa1":                            "",
		"0oa1/skip_authentication_policy": "true",
	} {
		// Data from a bare instance state has no config diff, so only values the
		// importer sets show up in State().Attributes.
		d := r.Data(&terraform.InstanceState{ID: importID})
		got, err := r.Importer.StateContext(context.Background(), d, nil)
		require.NoError(t, err, importID)
		require.Len(t, got, 1, importID)

		attrs := got[0].State().Attributes
		require.Equal(t, "0oa1", got[0].Id(), importID)
		require.Equal(t, "false", attrs["omit_secret"], importID)
		require.Equal(t, "STATIC", attrs["refresh_token_rotation"], importID)
		require.Equal(t, "0", attrs["refresh_token_leeway"], importID)
		// Not defaulted: it ConflictsWith authentication_policy in generated config.
		require.Equal(t, wantSkipAuthPolicy, attrs["skip_authentication_policy"], importID)
	}
}
