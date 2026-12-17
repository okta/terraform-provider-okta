package idaas

import (
	"context"
	"testing"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// TestValidateIdpOidcSLO covers OKTA-1333035: terraform validate panicked
// when participate_slo (or slo_url) was unknown, e.g. set from a variable.
// It runs every raw config validator registered on okta_idp_oidc.
func TestValidateIdpOidcSLO(t *testing.T) {
	tests := []struct {
		name           string
		participateSLO cty.Value
		sloURL         cty.Value
		wantErr        bool
	}{
		{"participate_slo omitted", cty.NullVal(cty.Bool), cty.NullVal(cty.String), false},
		{"participate_slo false without slo_url", cty.False, cty.NullVal(cty.String), false},
		{"participate_slo true with slo_url", cty.True, cty.StringVal("https://idp.example.com/logout"), false},
		{"participate_slo true without slo_url", cty.True, cty.NullVal(cty.String), true},
		{"participate_slo true with empty slo_url", cty.True, cty.StringVal(""), true},
		{"participate_slo unknown without slo_url", cty.UnknownVal(cty.Bool), cty.NullVal(cty.String), false},
		{"participate_slo unknown with slo_url", cty.UnknownVal(cty.Bool), cty.StringVal("https://idp.example.com/logout"), false},
		{"participate_slo true with unknown slo_url", cty.True, cty.UnknownVal(cty.String), false},
		{"participate_slo false with unknown slo_url", cty.False, cty.UnknownVal(cty.String), false},
		{"both unknown", cty.UnknownVal(cty.Bool), cty.UnknownVal(cty.String), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := schema.ValidateResourceConfigFuncRequest{
				RawConfig: cty.ObjectVal(map[string]cty.Value{
					"participate_slo":  tt.participateSLO,
					"slo_url":          tt.sloURL,
					"client_secret":    cty.StringVal("secret"),
					"client_secret_wo": cty.NullVal(cty.String),
				}),
			}
			resp := &schema.ValidateResourceConfigFuncResponse{}
			for _, f := range resourceIdpOidc().ValidateRawResourceConfigFuncs {
				f(context.Background(), req, resp)
			}
			if gotErr := resp.Diagnostics.HasError(); gotErr != tt.wantErr {
				t.Fatalf("HasError() = %v, want %v (diags: %v)", gotErr, tt.wantErr, resp.Diagnostics)
			}
		})
	}
}
