// Copyright 2025 - Present Okta, Inc.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package idaas

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/okta/terraform-provider-okta/okta/resources"
)

func upgradeV0(t *testing.T, r resource.Resource, fields map[string]tftypes.Value) (trustedOriginModel, *resource.UpgradeStateResponse) {
	t.Helper()
	ctx := context.Background()
	upgrader, ok := r.(resource.ResourceWithUpgradeState).UpgradeState(ctx)[0]
	if !ok || upgrader.PriorSchema == nil {
		t.Fatal("expected version 0 upgrader with PriorSchema")
	}
	var cur resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &cur)

	raw := tftypes.NewValue(upgrader.PriorSchema.Type().TerraformType(ctx), fields)
	req := resource.UpgradeStateRequest{State: &tfsdk.State{Raw: raw, Schema: *upgrader.PriorSchema}}
	resp := &resource.UpgradeStateResponse{State: tfsdk.State{
		Schema: cur.Schema,
		Raw:    tftypes.NewValue(cur.Schema.Type().TerraformType(ctx), nil),
	}}
	upgrader.StateUpgrader(ctx, req, resp)

	var got trustedOriginModel
	if !resp.Diagnostics.HasError() {
		if d := resp.State.Get(ctx, &got); d.HasError() {
			t.Fatalf("get upgraded state: %v", d)
		}
	}
	return got, resp
}

func strList(vals ...string) tftypes.Value {
	out := make([]tftypes.Value, 0, len(vals))
	for _, v := range vals {
		out = append(out, tftypes.NewValue(tftypes.String, v))
	}
	return tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, out)
}

func TestTrustedOriginSchemaVersion(t *testing.T) {
	var cur resource.SchemaResponse
	(&trustedOriginResource{}).Schema(context.Background(), resource.SchemaRequest{}, &cur)
	if cur.Schema.Version != 1 {
		t.Fatalf("schema version = %d, want 1 (v6.x state is version 0)", cur.Schema.Version)
	}
}

// The provider registers resources wrapped in SafeResource; the upgrader must survive that.
func TestTrustedOriginUpgradeStateThroughSafeResource(t *testing.T) {
	wrapped := resources.NewSafeResource(&trustedOriginResource{})
	ru, ok := wrapped.(resource.ResourceWithUpgradeState)
	if !ok {
		t.Fatal("SafeResource does not implement ResourceWithUpgradeState")
	}
	if _, ok := ru.UpgradeState(context.Background())[0]; !ok {
		t.Fatal("version 0 upgrader not forwarded through SafeResource")
	}
}

func TestTrustedOriginUpgradeStateV0(t *testing.T) {
	str := func(v string) tftypes.Value { return tftypes.NewValue(tftypes.String, v) }
	nullBool := tftypes.NewValue(tftypes.Bool, nil)
	nullList := tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, nil)

	for name, tc := range map[string]struct {
		active     tftypes.Value
		scopes     tftypes.Value
		wantStatus string
		wantScopes []string
	}{
		"active":           {tftypes.NewValue(tftypes.Bool, true), strList("CORS", "REDIRECT"), "ACTIVE", []string{"CORS", "REDIRECT"}},
		"inactive":         {tftypes.NewValue(tftypes.Bool, false), strList("CORS"), "INACTIVE", []string{"CORS"}},
		"null active":      {nullBool, strList("REDIRECT"), "ACTIVE", []string{"REDIRECT"}},
		"empty scopes":     {tftypes.NewValue(tftypes.Bool, true), strList(), "ACTIVE", []string{}},
		"null scopes":      {tftypes.NewValue(tftypes.Bool, true), nullList, "ACTIVE", []string{}},
		"scope order kept": {tftypes.NewValue(tftypes.Bool, true), strList("REDIRECT", "CORS"), "ACTIVE", []string{"REDIRECT", "CORS"}},
	} {
		t.Run(name, func(t *testing.T) {
			got, resp := upgradeV0(t, &trustedOriginResource{}, map[string]tftypes.Value{
				"id": str("tos1"), "active": tc.active, "name": str("n"),
				"origin": str("https://example.com"), "scopes": tc.scopes,
			})
			if resp.Diagnostics.HasError() {
				t.Fatalf("diags: %v", resp.Diagnostics)
			}
			if got.ID.ValueString() != "tos1" || got.Name.ValueString() != "n" || got.Origin.ValueString() != "https://example.com" {
				t.Errorf("id/name/origin not carried over: %v %v %v", got.ID, got.Name, got.Origin)
			}
			if got.Status.ValueString() != tc.wantStatus {
				t.Errorf("status = %q, want %q", got.Status.ValueString(), tc.wantStatus)
			}
			if len(got.Scopes) != len(tc.wantScopes) {
				t.Fatalf("scopes = %+v, want %v", got.Scopes, tc.wantScopes)
			}
			for i, w := range tc.wantScopes {
				if got.Scopes[i].Type.ValueString() != w {
					t.Errorf("scopes[%d].type = %q, want %q", i, got.Scopes[i].Type.ValueString(), w)
				}
				if !got.Scopes[i].AllowedOktaApps.Equal(types.ListNull(types.StringType)) {
					t.Errorf("scopes[%d].allowed_okta_apps should be null", i)
				}
			}
			for n, v := range map[string]types.String{"created": got.Created, "created_by": got.CreatedBy, "last_updated": got.LastUpdated, "last_updated_by": got.LastUpdatedBy} {
				if !v.IsNull() {
					t.Errorf("%s should be null after upgrade, got %v", n, v)
				}
			}
		})
	}
}
