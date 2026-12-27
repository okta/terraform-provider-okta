package idaas

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestBuildDefaultProvisioningConnectionsOAuth(t *testing.T) {
	data := AppConnectionsModel{
		ID:      types.StringValue("0oa1"),
		BaseURL: types.StringValue("https://example.okta.com"),
		Profile: &ProfileModel{
			AuthScheme: types.StringValue("OAUTH2"),
			ClientID:   types.StringValue("0oaclient"),
			Signing:    &SigningModel{RotationMode: types.StringValue("AUTO")},
			Settings: &SettingsModel{
				AdminUsername: types.StringValue("admin"),
				AdminPassword: types.StringValue("secret"),
			},
		},
	}

	req := buildDefaultProvisioningConnections(data)
	if req.ProvisioningConnectionOauthRequest == nil {
		t.Fatal("expected an OAuth request")
	}
	profile := req.ProvisioningConnectionOauthRequest.Profile
	if profile.Signing == nil || profile.Signing.RotationMode != "AUTO" {
		t.Fatalf("expected signing.rotationMode AUTO, got %+v", profile.Signing)
	}
	if profile.Settings == nil || profile.Settings.AdminUsername != "admin" || profile.Settings.AdminPassword != "secret" {
		t.Fatalf("expected settings to be set, got %+v", profile.Settings)
	}

	body, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), `"signing":{"rotationMode":"AUTO"}`) {
		t.Fatalf("signing missing from request body: %s", body)
	}
}

func TestBuildDefaultProvisioningConnectionsOAuthWithoutSigning(t *testing.T) {
	data := AppConnectionsModel{
		ID: types.StringValue("0oa1"),
		Profile: &ProfileModel{
			AuthScheme: types.StringValue("OAUTH2"),
			ClientID:   types.StringValue("0oaclient"),
			Signing:    &SigningModel{RotationMode: types.StringNull()},
		},
	}

	profile := buildDefaultProvisioningConnections(data).ProvisioningConnectionOauthRequest.Profile
	if profile.Signing != nil {
		t.Fatalf("expected no signing when rotation_mode is unset, got %+v", profile.Signing)
	}
	if profile.Settings != nil {
		t.Fatalf("expected no settings when the block is absent, got %+v", profile.Settings)
	}
}
