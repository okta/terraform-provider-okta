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
	v9okta "github.com/okta/okta-sdk-golang/v9/okta"
	"github.com/okta/terraform-provider-okta/okta/acctest"
	"github.com/okta/terraform-provider-okta/okta/resources"
)

func TestAccResourceOktaIamRolePermission_basic(t *testing.T) {
	mgr := newFixtureManager("resources", resources.OktaIDaaSIamRolePermission, t.Name())
	config := mgr.GetFixtures("basic.tf", t)
	resourceName := fmt.Sprintf("%s.test", resources.OktaIDaaSIamRolePermission)
	roleName := fmt.Sprintf("%s.test", resources.OktaIDaaSIamRole)

	acctest.OktaResourceTest(t, resource.TestCase{
		PreCheck:                 acctest.AccPreCheck(t),
		ErrorCheck:               testAccErrorChecks(t),
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactoriesForTestAcc(t),
		CheckDestroy:             checkIamRolePermissionDestroy,
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(resourceName, "role_id_or_label", roleName, "id"),
					resource.TestCheckResourceAttr(resourceName, "permission_type", "okta.groups.read"),
					resource.TestCheckResourceAttr(resourceName, "label", "okta.groups.read"),
					resource.TestCheckResourceAttrSet(resourceName, "id"),
				),
			},
			{
				Config:   config,
				PlanOnly: true,
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: func(s *terraform.State) (string, error) {
					rs, ok := s.RootModule().Resources[resourceName]
					if !ok {
						return "", fmt.Errorf("%s not found in state", resourceName)
					}
					return rs.Primary.Attributes["role_id_or_label"] + "/" + rs.Primary.Attributes["permission_type"], nil
				},
			},
		},
	})
}

func TestAccResourceOktaIamRolePermission_conditions(t *testing.T) {
	mgr := newFixtureManager("resources", resources.OktaIDaaSIamRolePermission, t.Name())
	config := mgr.GetFixtures("conditions.tf", t)
	updated := mgr.GetFixtures("conditions_updated.tf", t)
	resourceName := fmt.Sprintf("%s.test", resources.OktaIDaaSIamRolePermission)
	attr := "okta:ResourceAttribute/User/Profile"
	var permissionID string // role_id_or_label/permission_type, captured for the out-of-band step

	acctest.OktaResourceTest(t, resource.TestCase{
		PreCheck:                 acctest.AccPreCheck(t),
		ErrorCheck:               testAccErrorChecks(t),
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactoriesForTestAcc(t),
		CheckDestroy:             checkIamRolePermissionDestroy,
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "permission_type", "okta.users.userprofile.manage"),
					resource.TestCheckResourceAttr(resourceName, "conditions.include.%", "1"),
					resource.TestCheckResourceAttr(resourceName, "conditions.include."+attr+".#", "2"),
					resource.TestCheckResourceAttr(resourceName, "conditions.include."+attr+".0", "city"),
					resource.TestCheckResourceAttr(resourceName, "conditions.include."+attr+".1", "state"),
					resource.TestCheckNoResourceAttr(resourceName, "conditions.exclude.%"),
					checkIamRolePermissionConditionsInOkta(resourceName, "include", []string{"city", "state"}),
				),
			},
			{
				Config:   config,
				PlanOnly: true,
			},
			{
				Config: updated,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "conditions.exclude."+attr+".#", "1"),
					resource.TestCheckResourceAttr(resourceName, "conditions.exclude."+attr+".0", "zipCode"),
					resource.TestCheckNoResourceAttr(resourceName, "conditions.include.%"),
					checkIamRolePermissionConditionsInOkta(resourceName, "exclude", []string{"zipCode"}),
					captureIamRolePermissionID(resourceName, &permissionID),
				),
			},
			{
				Config:   updated,
				PlanOnly: true,
			},
			{
				// Conditions removed outside Terraform: refresh must pick that up and plan to
				// re-add them, rather than keep the stale conditions in state.
				PreConfig:          removeIamRolePermissionConditionsInOkta(t, resourceName, &permissionID),
				Config:             updated,
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			{
				Config: updated,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "conditions.exclude."+attr+".0", "zipCode"),
					checkIamRolePermissionConditionsInOkta(resourceName, "exclude", []string{"zipCode"}),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: func(s *terraform.State) (string, error) {
					rs, ok := s.RootModule().Resources[resourceName]
					if !ok {
						return "", fmt.Errorf("%s not found in state", resourceName)
					}
					return rs.Primary.Attributes["role_id_or_label"] + "/" + rs.Primary.Attributes["permission_type"], nil
				},
			},
		},
	})
}

// checkIamRolePermissionConditionsInOkta reads the permission straight from the API, so the test
// fails if the provider stores conditions in state without sending them. Skipped in playback,
// where the recorded response already backs the state checks.
func checkIamRolePermissionConditionsInOkta(resourceName, kind string, want []string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		if os.Getenv("OKTA_VCR_TF_ACC") == "play" {
			return nil
		}
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("%s not found in state", resourceName)
		}
		p, _, err := iDaaSAPIClientForTestUtil.OktaSDKClientV9().RoleECustomPermissionAPI.GetRolePermission(
			context.Background(), rs.Primary.Attributes["role_id_or_label"], rs.Primary.Attributes["permission_type"]).Execute()
		if err != nil {
			return err
		}
		c := p.GetConditions()
		got := c.GetInclude()
		if kind == "exclude" {
			got = c.GetExclude()
		}
		vals := got["okta:ResourceAttribute/User/Profile"]
		if strings.Join(vals, ",") != strings.Join(want, ",") {
			return fmt.Errorf("Okta has conditions.%s = %v, want %v", kind, got, want)
		}
		return nil
	}
}

// captureIamRolePermissionID stores the permission's ID so a later PreConfig, which has no access to
// state, can act on it.
func captureIamRolePermissionID(resourceName string, id *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("%s not found in state", resourceName)
		}
		*id = rs.Primary.ID
		return nil
	}
}

// removeIamRolePermissionConditionsInOkta clears the permission's conditions directly through the
// API, simulating a change made outside Terraform. Skipped in playback: the recorded GET that
// follows already returns the permission without conditions.
func removeIamRolePermissionConditionsInOkta(t *testing.T, resourceName string, id *string) func() {
	return func() {
		if os.Getenv("OKTA_VCR_TF_ACC") == "play" {
			return
		}
		parts := strings.SplitN(*id, "/", 2)
		if len(parts) != 2 {
			t.Fatalf("unexpected %s id %q", resourceName, *id)
		}
		body := v9okta.NewCreateUpdateIamRolePermissionRequest()
		body.SetConditions(*v9okta.NewPermissionConditions())
		p, _, err := iDaaSAPIClientForTestUtil.OktaSDKClientV9().RoleECustomPermissionAPI.
			ReplaceRolePermission(context.Background(), parts[0], parts[1]).Instance(*body).Execute()
		if err != nil {
			t.Fatalf("removing conditions from %s: %v", *id, err)
		}
		if c, ok := p.GetConditionsOk(); ok && c != nil && (len(c.GetInclude()) > 0 || len(c.GetExclude()) > 0) {
			t.Fatalf("Okta still has conditions on %s after removing them: %+v", *id, c)
		}
	}
}

// The role is destroyed with the permission, so a 404 for either the role or the permission
// means the permission is gone.
func checkIamRolePermissionDestroy(s *terraform.State) error {
	if os.Getenv("OKTA_VCR_TF_ACC") == "play" {
		return nil
	}
	client := iDaaSAPIClientForTestUtil.OktaSDKClientV9()
	for _, rs := range s.RootModule().Resources {
		if rs.Type != resources.OktaIDaaSIamRolePermission {
			continue
		}
		parts := strings.SplitN(rs.Primary.ID, "/", 2)
		if len(parts) != 2 {
			return fmt.Errorf("unexpected %s id %q", rs.Type, rs.Primary.ID)
		}
		_, resp, err := client.RoleECustomPermissionAPI.GetRolePermission(context.Background(), parts[0], parts[1]).Execute()
		if resp != nil && resp.StatusCode == http.StatusNotFound {
			continue
		}
		if err != nil {
			return fmt.Errorf("checking %s %s: %w", rs.Type, rs.Primary.ID, err)
		}
		return fmt.Errorf("%s %s still exists", rs.Type, rs.Primary.ID)
	}
	return checkIamRoleDestroy(s)
}
