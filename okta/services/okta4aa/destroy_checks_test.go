package okta4aa_test

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	schema_sdk "github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/okta/okta-for-ai-agents-sdk-golang/okta4aa"
	"github.com/okta/terraform-provider-okta/okta/config"
	"github.com/okta/terraform-provider-okta/okta/provider"
	"github.com/okta/terraform-provider-okta/okta/resources"
)

var (
	okta4aaTestClientOnce sync.Once
	okta4aaTestClient     *okta4aa.APIClient
	okta4aaTestClientErr  error
)

// okta4aaClientForTest returns an okta4aa client built from the same OKTA_* environment the
// acceptance tests use. It talks to the org directly (not through the VCR recorder), so it is only
// used by destroy checks, which skip in playback.
func okta4aaClientForTest() (*okta4aa.APIClient, error) {
	okta4aaTestClientOnce.Do(func() {
		p := provider.Provider()
		d := schema_sdk.TestResourceDataRaw(&testing.T{}, p.Schema, map[string]interface{}{})
		for k, env := range map[string]string{
			"org_name":       "OKTA_ORG_NAME",
			"base_url":       "OKTA_BASE_URL",
			"api_token":      "OKTA_API_TOKEN",
			"access_token":   "OKTA_ACCESS_TOKEN",
			"client_id":      "OKTA_API_CLIENT_ID",
			"private_key":    "OKTA_API_PRIVATE_KEY",
			"private_key_id": "OKTA_API_PRIVATE_KEY_ID",
			"http_proxy":     "OKTA_HTTP_PROXY",
		} {
			if v := os.Getenv(env); v != "" {
				// lintignore:R001
				_ = d.Set(k, v)
			}
		}
		if v := os.Getenv("OKTA_API_SCOPES"); v != "" {
			// lintignore:R001
			_ = d.Set("scopes", []interface{}{v})
		}
		cfg := config.NewConfig(d)
		if err := cfg.LoadAPIClient(); err != nil {
			okta4aaTestClientErr = err
			return
		}
		okta4aaTestClient = cfg.Okta4AIClient.Okta4AISDKClient()
	})
	return okta4aaTestClient, okta4aaTestClientErr
}

// okta4aaGetFunc reads one object of a resource type from Okta, given its state attributes.
type okta4aaGetFunc func(ctx context.Context, c *okta4aa.APIClient, attrs map[string]string) (*http.Response, error)

// checkOkta4aaDestroyed returns a CheckDestroy that fails if any resource of the given types is
// still readable after destroy. Every type is looked up with its own GET; a 404 means it is gone.
// It is skipped in VCR playback, where nothing goes over the wire.
func checkOkta4aaDestroyed(getters map[string]okta4aaGetFunc) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		if os.Getenv("OKTA_VCR_TF_ACC") == "play" {
			return nil
		}
		client, err := okta4aaClientForTest()
		if err != nil {
			return fmt.Errorf("building okta4aa test client: %w", err)
		}
		for _, rs := range s.RootModule().Resources {
			get, ok := getters[rs.Type]
			if !ok {
				continue
			}
			resp, err := get(context.Background(), client, rs.Primary.Attributes)
			if resp != nil && resp.StatusCode == http.StatusNotFound {
				continue
			}
			if err != nil {
				return fmt.Errorf("checking %s %s was destroyed: %w", rs.Type, rs.Primary.ID, err)
			}
			return fmt.Errorf("%s %s still exists", rs.Type, rs.Primary.ID)
		}
		return nil
	}
}

func getAIAgent(ctx context.Context, c *okta4aa.APIClient, a map[string]string) (*http.Response, error) {
	_, resp, err := c.AgentRegistrationV2API.GetAIAgentV2(ctx, a["id"]).Execute()
	return httpResponse(resp), err
}

func getAgentJwk(ctx context.Context, c *okta4aa.APIClient, a map[string]string) (*http.Response, error) {
	_, resp, err := c.AgentPublicKeyV2API.GetAgentJwkV2(ctx, a["agent_id"], a["id"]).Execute()
	return httpResponse(resp), err
}

func getAgentClientSecret(ctx context.Context, c *okta4aa.APIClient, a map[string]string) (*http.Response, error) {
	_, resp, err := c.AgentPublicKeyV2API.GetAgentClientSecretV2(ctx, a["agent_id"], a["id"]).Execute()
	return httpResponse(resp), err
}

func getAPIServer(ctx context.Context, c *okta4aa.APIClient, a map[string]string) (*http.Response, error) {
	_, resp, err := c.ApiServerRegistrationV2API.GetApiServerV2(ctx, a["id"]).Execute()
	return httpResponse(resp), err
}

func getAPIServerAuthorizationServer(ctx context.Context, c *okta4aa.APIClient, a map[string]string) (*http.Response, error) {
	_, resp, err := c.ApiServerRegistrationV2API.GetApiServerAuthorizationServerV2(ctx, a["api_server_id"], a["id"]).Execute()
	return httpResponse(resp), err
}

func getMCPServerAuthorizationServer(ctx context.Context, c *okta4aa.APIClient, a map[string]string) (*http.Response, error) {
	_, resp, err := c.MCPServerRegistrationV2API.GetMCPServerAuthorizationServerV2(ctx, a["mcp_server_id"], a["id"]).Execute()
	return httpResponse(resp), err
}

func getConnection(ctx context.Context, c *okta4aa.APIClient, a map[string]string) (*http.Response, error) {
	_, resp, err := c.ResourceConnectionsV2API.GetResourceConnectionV2(ctx, a["id"]).Execute()
	return httpResponse(resp), err
}

func httpResponse(resp *okta4aa.APIResponse) *http.Response {
	if resp == nil {
		return nil
	}
	return resp.Response
}

var (
	checkAIAgentsCredentialsJwkEcDestroy = checkOkta4aaDestroyed(map[string]okta4aaGetFunc{
		resources.OktaAIAgentsCredentialsJwkEc: getAgentJwk,
		resources.OktaAIAgent:                  getAIAgent,
	})
	checkAIAgentsCredentialsJwkRsaDestroy = checkOkta4aaDestroyed(map[string]okta4aaGetFunc{
		resources.OktaAIAgentsCredentialsJwkRsa: getAgentJwk,
		resources.OktaAIAgent:                   getAIAgent,
	})
	checkAIAgentsCredentialsSecretDestroy = checkOkta4aaDestroyed(map[string]okta4aaGetFunc{
		resources.OktaAIAgentsCredentialsSecret: getAgentClientSecret,
		resources.OktaAIAgent:                   getAIAgent,
	})
	// okta_ai_agents_credentials_jwks_uri is a setting of its agent with no delete endpoint;
	// destroying the test removes the agent it belongs to.
	checkAIAgentsCredentialsJwksUriDestroy = checkOkta4aaDestroyed(map[string]okta4aaGetFunc{
		resources.OktaAIAgent: getAIAgent,
	})
	checkAPIServerDestroy = checkOkta4aaDestroyed(map[string]okta4aaGetFunc{
		resources.OktaApiServer: getAPIServer,
	})
	checkAPIServersAuthorizationServerDestroy = checkOkta4aaDestroyed(map[string]okta4aaGetFunc{
		resources.OktaApiServersAuthorizationServer: getAPIServerAuthorizationServer,
		resources.OktaApiServer:                     getAPIServer,
	})
	checkMCPServersAuthorizationServerDestroy = checkOkta4aaDestroyed(map[string]okta4aaGetFunc{
		resources.OktaMcpServersAuthorizationServer: getMCPServerAuthorizationServer,
	})
	checkConnectionDestroy = checkOkta4aaDestroyed(map[string]okta4aaGetFunc{
		resources.OktaConnection: getConnection,
		resources.OktaAIAgent:    getAIAgent,
	})
)

// checkSettingNotDeleted is the CheckDestroy for settings that have no delete endpoint
// (okta_ai_agents_credentials_public_key_mode on a pre-existing agent, okta_ai_agents_schema_default).
// Destroy only removes them from state and the object stays in Okta by design, so there is nothing
// to verify.
func checkSettingNotDeleted(*terraform.State) error {
	return nil
}
