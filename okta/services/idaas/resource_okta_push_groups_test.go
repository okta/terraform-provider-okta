package idaas_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/okta/terraform-provider-okta/okta/acctest"
	"github.com/okta/terraform-provider-okta/okta/resources"
)

func TestAccResourceOktaPushGroups_crud(t *testing.T) {
	resourceName := fmt.Sprintf("%s.test", resources.OktaIDaaSPushGroups)
	mgr := newFixtureManager("resources", resources.OktaIDaaSPushGroups, t.Name())
	config := mgr.GetFixtures("okta_push_groups.tf", t)
	updatedConfig := mgr.GetFixtures("okta_push_groups_updated.tf", t)

	acctest.OktaResourceTest(t, resource.TestCase{
		PreCheck:                 acctest.AccPreCheck(t),
		ErrorCheck:               testAccErrorChecks(t),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactoriesForTestAcc(t),
		CheckDestroy:             nil,
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(resourceName, "id", "okta_app_swa.test", "id"),
					resource.TestCheckResourceAttrPair(resourceName, "app_id", "okta_app_swa.test", "id"),
					resource.TestCheckResourceAttr(resourceName, "delete_target_group_on_destroy", "true"),
					resource.TestCheckResourceAttr(resourceName, "source_group_ids.#", "2"),
					resource.TestCheckTypeSetElemAttrPair(resourceName, "source_group_ids.*", "okta_group.one", "id"),
					resource.TestCheckTypeSetElemAttrPair(resourceName, "source_group_ids.*", "okta_group.two", "id"),
					resource.TestCheckResourceAttr("data.okta_push_groups.test", "mappings.#", "2"),
				),
			},
			{
				Config: updatedConfig,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "delete_target_group_on_destroy", "false"),
					resource.TestCheckResourceAttr(resourceName, "source_group_ids.#", "2"),
					resource.TestCheckTypeSetElemAttrPair(resourceName, "source_group_ids.*", "okta_group.two", "id"),
					resource.TestCheckTypeSetElemAttrPair(resourceName, "source_group_ids.*", "okta_group.three", "id"),
					resource.TestCheckResourceAttr("data.okta_push_groups.test", "mappings.#", "2"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				// The import takes the default, as the API has no such setting.
				ImportStateVerifyIgnore: []string{"delete_target_group_on_destroy"},
			},
		},
	})
}
