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
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/okta/terraform-provider-okta/okta/resources"
)

func upgradeV0(t *testing.T, r resource.Resource, rawJSON string) (trustedOriginModel, *resource.UpgradeStateResponse) {
	t.Helper()
	ctx := context.Background()
	upgrader, ok := r.(resource.ResourceWithUpgradeState).UpgradeState(ctx)[0]
	if !ok {
		t.Fatal("expected version 0 upgrader")
	}
	var cur resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &cur)

	req := resource.UpgradeStateRequest{RawState: &tfprotov6.RawState{JSON: []byte(rawJSON)}}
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
	const base = `"id":"tos1","name":"n","origin":"https://example.com"`
	nullStr := types.StringNull()

	for name, tc := range map[string]struct {
		json       string
		wantStatus string
		wantScopes []string
		wantApps   map[int][]string
		wantCreate types.String
	}{
		// v6.x (SDKv2) shape
		"v6 active":       {`{` + base + `,"active":true,"scopes":["CORS","REDIRECT"]}`, "ACTIVE", []string{"CORS", "REDIRECT"}, nil, nullStr},
		"v6 inactive":     {`{` + base + `,"active":false,"scopes":["CORS"]}`, "INACTIVE", []string{"CORS"}, nil, nullStr},
		"v6 null active":  {`{` + base + `,"active":null,"scopes":["REDIRECT"]}`, "ACTIVE", []string{"REDIRECT"}, nil, nullStr},
		"v6 empty scopes": {`{` + base + `,"active":true,"scopes":[]}`, "ACTIVE", []string{}, nil, nullStr},
		"v6 null scopes":  {`{` + base + `,"active":true,"scopes":null}`, "ACTIVE", []string{}, nil, nullStr},
		"v6 order kept":   {`{` + base + `,"active":true,"scopes":["REDIRECT","CORS"]}`, "ACTIVE", []string{"REDIRECT", "CORS"}, nil, nullStr},

		// v7.x/v8.x (framework) shape, also schema version 0
		"v7 active": {`{` + base + `,"status":"ACTIVE","created":"2026-01-01T00:00:00Z","created_by":"u1","last_updated":"2026-01-02T00:00:00Z","last_updated_by":"u2",` +
			`"scopes":[{"type":"CORS","allowed_okta_apps":null},{"type":"REDIRECT","allowed_okta_apps":null}]}`,
			"ACTIVE", []string{"CORS", "REDIRECT"}, nil, types.StringValue("2026-01-01T00:00:00Z")},
		"v7 inactive": {`{` + base + `,"status":"INACTIVE","created":"2026-01-01T00:00:00Z","scopes":[{"type":"CORS"}]}`,
			"INACTIVE", []string{"CORS"}, nil, types.StringValue("2026-01-01T00:00:00Z")},
		"v7 allowed apps kept": {`{` + base + `,"status":"ACTIVE","scopes":[{"type":"REDIRECT","allowed_okta_apps":["app1","app2"]}]}`,
			"ACTIVE", []string{"REDIRECT"}, map[int][]string{0: {"app1", "app2"}}, nullStr},
	} {
		t.Run(name, func(t *testing.T) {
			got, resp := upgradeV0(t, &trustedOriginResource{}, tc.json)
			if resp.Diagnostics.HasError() {
				t.Fatalf("diags: %v", resp.Diagnostics)
			}
			if got.ID.ValueString() != "tos1" || got.Name.ValueString() != "n" || got.Origin.ValueString() != "https://example.com" {
				t.Errorf("id/name/origin not carried over: %v %v %v", got.ID, got.Name, got.Origin)
			}
			if got.Status.ValueString() != tc.wantStatus {
				t.Errorf("status = %q, want %q", got.Status.ValueString(), tc.wantStatus)
			}
			if !got.Created.Equal(tc.wantCreate) {
				t.Errorf("created = %v, want %v", got.Created, tc.wantCreate)
			}
			if len(got.Scopes) != len(tc.wantScopes) {
				t.Fatalf("scopes = %+v, want %v", got.Scopes, tc.wantScopes)
			}
			for i, w := range tc.wantScopes {
				if got.Scopes[i].Type.ValueString() != w {
					t.Errorf("scopes[%d].type = %q, want %q", i, got.Scopes[i].Type.ValueString(), w)
				}
				if apps, ok := tc.wantApps[i]; ok {
					var have []string
					got.Scopes[i].AllowedOktaApps.ElementsAs(context.Background(), &have, false)
					if fmt.Sprint(have) != fmt.Sprint(apps) {
						t.Errorf("scopes[%d].allowed_okta_apps = %v, want %v", i, have, apps)
					}
				} else if !got.Scopes[i].AllowedOktaApps.IsNull() {
					t.Errorf("scopes[%d].allowed_okta_apps should be null", i)
				}
			}
		})
	}
}

func TestTrustedOriginUpgradeStateV0_invalid(t *testing.T) {
	for name, js := range map[string]string{
		"not json":   `not-json`,
		"bad scopes": `{"id":"tos1","scopes":[42]}`,
	} {
		t.Run(name, func(t *testing.T) {
			_, resp := upgradeV0(t, &trustedOriginResource{}, js)
			if !resp.Diagnostics.HasError() {
				t.Fatal("expected an error diagnostic")
			}
		})
	}
}
