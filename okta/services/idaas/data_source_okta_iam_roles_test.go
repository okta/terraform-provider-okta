package idaas_test

import (
	"fmt"
	"strconv"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/okta/terraform-provider-okta/okta/acctest"
	"github.com/okta/terraform-provider-okta/okta/resources"
)

// TestAccDataSourceOktaIamRoles_read creates a custom role, lists the org's roles (which include the
// built-in admin roles) and checks that the created role is among them with its fields.
func TestAccDataSourceOktaIamRoles_read(t *testing.T) {
	mgr := newFixtureManager("data-sources", resources.OktaIDaaSIamRoles, t.Name())
	config := mgr.GetFixtures("datasource.tf", t)
	dataSourceName := fmt.Sprintf("data.%s.test", resources.OktaIDaaSIamRoles)
	roleName := fmt.Sprintf("%s.test", resources.OktaIDaaSIamRole)

	acctest.OktaResourceTest(t, resource.TestCase{
		PreCheck:                 acctest.AccPreCheck(t),
		ErrorCheck:               testAccErrorChecks(t),
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactoriesForTestAcc(t),
		CheckDestroy:             checkIamRoleDestroy,
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceName, "id", "okta_iam_roles_list"),
					resource.TestCheckTypeSetElemAttrPair(dataSourceName, "items.*.id", roleName, "id"),
					resource.TestCheckTypeSetElemNestedAttrs(dataSourceName, "items.*", map[string]string{
						"label":       "testAcc_" + mgr.SeedStr(),
						"description": "terraform acceptance test",
					}),
					// Built-in roles in the list have no timestamps, so check the created role's item.
					checkIamRolesItemTimestamps(dataSourceName, roleName),
				),
			},
		},
	})
}

// checkIamRolesItemTimestamps checks that the okta_iam_roles item for roleName has created and
// last_updated set.
func checkIamRolesItemTimestamps(dataSourceName, roleName string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		role, ok := s.RootModule().Resources[roleName]
		if !ok {
			return fmt.Errorf("%s not found in state", roleName)
		}
		ds, ok := s.RootModule().Resources[dataSourceName]
		if !ok {
			return fmt.Errorf("%s not found in state", dataSourceName)
		}
		a := ds.Primary.Attributes
		n, _ := strconv.Atoi(a["items.#"])
		for i := 0; i < n; i++ {
			p := fmt.Sprintf("items.%d.", i)
			if a[p+"id"] != role.Primary.ID {
				continue
			}
			if a[p+"created"] == "" || a[p+"last_updated"] == "" {
				return fmt.Errorf("item for %s has created=%q last_updated=%q, want both set", role.Primary.ID, a[p+"created"], a[p+"last_updated"])
			}
			return nil
		}
		return fmt.Errorf("role %s not found in %s items", role.Primary.ID, dataSourceName)
	}
}
