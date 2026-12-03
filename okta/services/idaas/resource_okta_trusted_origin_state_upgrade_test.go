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

package idaas_test

import (
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/okta/terraform-provider-okta/okta/acctest"
	"github.com/okta/terraform-provider-okta/okta/resources"
)

// TestAccResourceOktaTrustedOrigin_stateUpgradeFromV6 verifies that state written by
// provider v6.x (SDKv2 schema, version 0) is upgraded by the current provider and
// produces an empty plan.
//
// It is live-only: step 1 runs the released v6.x binary as an external provider,
// which VCR cannot record or replay (it only intercepts the in-process provider).
func TestAccResourceOktaTrustedOrigin_stateUpgradeFromV6(t *testing.T) {
	testAccTrustedOriginStateUpgradeFromV6(t)
}

func testAccTrustedOriginStateUpgradeFromV6(t *testing.T) {
	if os.Getenv("OKTA_VCR_TF_ACC") != "" {
		t.Skip("state upgrade test uses an external v6.x provider binary and cannot run under VCR; run it live")
	}

	mgr := newFixtureManager("resources", resources.OktaIDaaSTrustedOrigin, t.Name())
	name := fmt.Sprintf("testAcc_%d", mgr.Seed)
	resourceName := fmt.Sprintf("%s.%s", resources.OktaIDaaSTrustedOrigin, name)
	origin := fmt.Sprintf("https://upgrade-%d.example.com", mgr.Seed)

	// v6.x schema: scopes is a list of strings, active is a bool.
	v6Config := fmt.Sprintf(`
resource "okta_trusted_origin" "%s" {
  name   = "testAcc-%d"
  origin = "%s"
  active = true
  scopes = ["CORS", "REDIRECT"]
}
`, name, mgr.Seed, origin)

	// current schema: scopes is a nested block, active is replaced by status.
	currentConfig := fmt.Sprintf(`
resource "okta_trusted_origin" "%s" {
  name   = "testAcc-%d"
  origin = "%s"
  scopes {
    type = "CORS"
  }
  scopes {
    type = "REDIRECT"
  }
}
`, name, mgr.Seed, origin)

	acctest.OktaResourceTest(t, resource.TestCase{
		PreCheck:   acctest.AccPreCheck(t),
		ErrorCheck: testAccErrorChecks(t),
		Steps: []resource.TestStep{
			{
				// Create with the released v6.x provider.
				ExternalProviders: map[string]resource.ExternalProvider{
					"okta": {Source: "okta/okta", VersionConstraint: "~> 6.0"},
				},
				Config: v6Config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "active", "true"),
					resource.TestCheckResourceAttr(resourceName, "scopes.#", "2"),
				),
			},
			{
				// Same state, refreshed and upgraded by the local build.
				ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactoriesForTestAcc(t),
				Config:                   currentConfig,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "status", "ACTIVE"),
					resource.TestCheckResourceAttr(resourceName, "scopes.#", "2"),
					resource.TestCheckResourceAttr(resourceName, "scopes.0.type", "CORS"),
					resource.TestCheckResourceAttr(resourceName, "scopes.1.type", "REDIRECT"),
					resource.TestCheckResourceAttrSet(resourceName, "created"),
					resource.TestCheckResourceAttrSet(resourceName, "last_updated"),
				),
			},
			{
				// No drift after the upgrade.
				ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactoriesForTestAcc(t),
				Config:                   currentConfig,
				PlanOnly:                 true,
			},
		},
	})
}

// TestAccResourceOktaTrustedOrigin_stateUpgradeFromV7 verifies that state written by
// v7.x/v8.x (framework schema that never set a schema version, so also version 0)
// is accepted by the version 0 upgrader and produces an empty plan.
//
// Live-only for the same reason as the v6.x test.
func TestAccResourceOktaTrustedOrigin_stateUpgradeFromV7(t *testing.T) {
	if os.Getenv("OKTA_VCR_TF_ACC") != "" {
		t.Skip("state upgrade test uses an external v7.x provider binary and cannot run under VCR; run it live")
	}

	mgr := newFixtureManager("resources", resources.OktaIDaaSTrustedOrigin, t.Name())
	name := fmt.Sprintf("testAcc_%d", mgr.Seed)
	resourceName := fmt.Sprintf("%s.%s", resources.OktaIDaaSTrustedOrigin, name)

	config := fmt.Sprintf(`
resource "okta_trusted_origin" "%s" {
  name   = "testAcc-%d"
  origin = "https://upgrade7-%d.example.com"
  scopes {
    type = "CORS"
  }
  scopes {
    type = "REDIRECT"
  }
}
`, name, mgr.Seed, mgr.Seed)

	acctest.OktaResourceTest(t, resource.TestCase{
		PreCheck:   acctest.AccPreCheck(t),
		ErrorCheck: testAccErrorChecks(t),
		Steps: []resource.TestStep{
			{
				ExternalProviders: map[string]resource.ExternalProvider{
					"okta": {Source: "okta/okta", VersionConstraint: "~> 7.0"},
				},
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "status", "ACTIVE"),
					resource.TestCheckResourceAttr(resourceName, "scopes.#", "2"),
				),
			},
			{
				ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactoriesForTestAcc(t),
				Config:                   config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "status", "ACTIVE"),
					resource.TestCheckResourceAttr(resourceName, "scopes.0.type", "CORS"),
					resource.TestCheckResourceAttr(resourceName, "scopes.1.type", "REDIRECT"),
					resource.TestCheckResourceAttrSet(resourceName, "created"),
				),
			},
			{
				ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactoriesForTestAcc(t),
				Config:                   config,
				PlanOnly:                 true,
			},
		},
	})
}
