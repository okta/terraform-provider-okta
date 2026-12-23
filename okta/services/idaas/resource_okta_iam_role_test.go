package idaas_test

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/okta/terraform-provider-okta/okta/acctest"
	"github.com/okta/terraform-provider-okta/okta/resources"
)

func TestAccResourceOktaIamRole_basic(t *testing.T) {
	mgr := newFixtureManager("resources", resources.OktaIDaaSIamRole, t.Name())
	config := mgr.GetFixtures("basic.tf", t)
	updated := mgr.GetFixtures("updated.tf", t)
	resourceName := fmt.Sprintf("%s.test", resources.OktaIDaaSIamRole)
	label := acctest.BuildResourceName(mgr.Seed)

	acctest.OktaResourceTest(t, resource.TestCase{
		PreCheck:                 acctest.AccPreCheck(t),
		ErrorCheck:               testAccErrorChecks(t),
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactoriesForTestAcc(t),
		CheckDestroy:             checkIamRoleDestroy,
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceName, "id"),
					resource.TestCheckResourceAttr(resourceName, "label", label),
					resource.TestCheckResourceAttr(resourceName, "description", "terraform acceptance test"),
					resource.TestCheckResourceAttr(resourceName, "permissions.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "permissions.0", "okta.users.read"),
				),
			},
			{
				// description is updated in place through ReplaceRole.
				Config: updated,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "label", label),
					resource.TestCheckResourceAttr(resourceName, "description", "terraform acceptance test updated"),
				),
			},
			{
				Config:   updated,
				PlanOnly: true,
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				// permissions is create-only: the role API never returns it, so Read can't restore it.
				ImportStateVerifyIgnore: []string{"permissions"},
			},
		},
	})
}

func checkIamRoleDestroy(s *terraform.State) error {
	if os.Getenv("OKTA_VCR_TF_ACC") == "play" {
		return nil
	}
	client := iDaaSAPIClientForTestUtil.OktaSDKClientV9()
	for _, rs := range s.RootModule().Resources {
		if rs.Type != resources.OktaIDaaSIamRole {
			continue
		}
		_, resp, err := client.RoleECustomAPI.GetRole(context.Background(), rs.Primary.ID).Execute()
		if resp != nil && resp.StatusCode == http.StatusNotFound {
			continue
		}
		if err != nil {
			return fmt.Errorf("checking %s %s: %w", rs.Type, rs.Primary.ID, err)
		}
		return fmt.Errorf("%s %s still exists", rs.Type, rs.Primary.ID)
	}
	return nil
}
