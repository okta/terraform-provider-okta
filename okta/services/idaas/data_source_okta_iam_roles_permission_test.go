package idaas_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/okta/terraform-provider-okta/okta/acctest"
	"github.com/okta/terraform-provider-okta/okta/resources"
)

func TestAccDataSourceOktaIamRolesPermission_read(t *testing.T) {
	mgr := newFixtureManager("data-sources", resources.OktaIDaaSIamRolesPermission, t.Name())
	config := mgr.GetFixtures("datasource.tf", t)
	dataSourceName := fmt.Sprintf("data.%s.test", resources.OktaIDaaSIamRolesPermission)
	roleName := fmt.Sprintf("%s.test", resources.OktaIDaaSIamRole)

	acctest.OktaResourceTest(t, resource.TestCase{
		PreCheck:                 acctest.AccPreCheck(t),
		ErrorCheck:               testAccErrorChecks(t),
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactoriesForTestAcc(t),
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(dataSourceName, "role_id_or_label", roleName, "id"),
					resource.TestCheckResourceAttr(dataSourceName, "id", "okta.groups.read"),
					resource.TestCheckResourceAttr(dataSourceName, "label", "okta.groups.read"),
					resource.TestCheckResourceAttrSet(dataSourceName, "created"),
					resource.TestCheckResourceAttrSet(dataSourceName, "last_updated"),
				),
			},
		},
	})
}
