package idaas_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/okta/terraform-provider-okta/okta/acctest"
	"github.com/okta/terraform-provider-okta/okta/resources"
)

// TestAccDataSourceOktaIamRolePermissions_read creates a custom role with one permission from the
// role itself and one, with conditions, from okta_iam_role_permission, then lists the role's
// permissions and checks both, including the conditions object.
func TestAccDataSourceOktaIamRolePermissions_read(t *testing.T) {
	mgr := newFixtureManager("data-sources", resources.OktaIDaaSIamRolePermissions, t.Name())
	config := mgr.GetFixtures("datasource.tf", t)
	dataSourceName := fmt.Sprintf("data.%s.test", resources.OktaIDaaSIamRolePermissions)
	roleName := fmt.Sprintf("%s.test", resources.OktaIDaaSIamRole)
	attr := "okta:ResourceAttribute/User/Profile"

	acctest.OktaResourceTest(t, resource.TestCase{
		PreCheck:                 acctest.AccPreCheck(t),
		ErrorCheck:               testAccErrorChecks(t),
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactoriesForTestAcc(t),
		CheckDestroy:             checkIamRolePermissionDestroy,
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceName, "id", "okta_iam_role_permissions_list"),
					resource.TestCheckResourceAttrPair(dataSourceName, "role_id_or_label", roleName, "id"),
					resource.TestCheckResourceAttr(dataSourceName, "items.#", "2"),
					// Items are sorted by id (the permission label).
					resource.TestCheckResourceAttr(dataSourceName, "items.0.id", "okta.users.read"),
					resource.TestCheckResourceAttr(dataSourceName, "items.0.label", "okta.users.read"),
					resource.TestCheckNoResourceAttr(dataSourceName, "items.0.conditions.include.%"),
					resource.TestCheckResourceAttr(dataSourceName, "items.1.id", "okta.users.userprofile.manage"),
					resource.TestCheckResourceAttr(dataSourceName, "items.1.conditions.include.%", "1"),
					resource.TestCheckResourceAttr(dataSourceName, "items.1.conditions.include."+attr+".#", "2"),
					resource.TestCheckResourceAttr(dataSourceName, "items.1.conditions.include."+attr+".0", "city"),
					resource.TestCheckResourceAttr(dataSourceName, "items.1.conditions.include."+attr+".1", "state"),
					resource.TestCheckNoResourceAttr(dataSourceName, "items.1.conditions.exclude.%"),
					resource.TestCheckResourceAttrSet(dataSourceName, "items.1.created"),
					resource.TestCheckResourceAttrSet(dataSourceName, "items.1.last_updated"),
				),
			},
		},
	})
}
