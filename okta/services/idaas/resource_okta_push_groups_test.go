package idaas_test

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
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
		CheckDestroy:             checkPushGroupsDestroy,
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

// checkPushGroupsDestroy checks that none of the groups of a destroyed okta_push_groups is still pushed to its
// application. An application that is gone has no mappings left.
func checkPushGroupsDestroy(s *terraform.State) error {
	if os.Getenv("OKTA_VCR_TF_ACC") == "play" {
		return nil
	}
	client := iDaaSAPIClientForTestUtil.OktaSDKClientV9()
	for _, rs := range s.RootModule().Resources {
		if rs.Type != resources.OktaIDaaSPushGroups {
			continue
		}
		appId := rs.Primary.Attributes["app_id"]
		mappings, resp, err := client.GroupPushMappingAPI.ListGroupPushMappings(context.Background(), appId).Limit(1000).Execute()
		if resp != nil && resp.StatusCode == http.StatusNotFound {
			continue
		}
		if err != nil {
			return fmt.Errorf("error checking destroy of %s %s: %w", resources.OktaIDaaSPushGroups, appId, err)
		}
		managed := map[string]bool{}
		for key, value := range rs.Primary.Attributes {
			if strings.HasPrefix(key, "source_group_ids.") && key != "source_group_ids.#" {
				managed[value] = true
			}
		}
		for _, mapping := range mappings {
			if managed[mapping.GetSourceGroupId()] {
				return fmt.Errorf("group %s is still pushed to application %s", mapping.GetSourceGroupId(), appId)
			}
		}
	}
	return nil
}
