package governance_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/okta/terraform-provider-okta/okta/acctest"
	"github.com/okta/terraform-provider-okta/okta/resources"
)

func TestAccDataSourceOktaCampaign_read(t *testing.T) {
	mgr := newFixtureManager("data-sources", resources.OktaGovernanceCampaign, t.Name())
	config := mgr.GetFixtures("datasource.tf", t)

	acctest.OktaResourceTest(t, resource.TestCase{
		PreCheck:                 acctest.AccPreCheck(t),
		ErrorCheck:               testAccErrorChecks(t),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactoriesForTestAcc(t),
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("data.okta_campaign.test", "id"),
					resource.TestCheckResourceAttr("data.okta_campaign.test", "name", "Monthly access review of sales team"),
					resource.TestCheckResourceAttr("data.okta_campaign.test", "resource_settings.type", "APPLICATION"),
					resource.TestCheckResourceAttr("data.okta_campaign.test", "principal_scope_settings.type", "USERS"),
				),
			},
		},
	})
}

// TestAccDataSourceOktaCampaign_stagingStatus reads a campaign that Campaign
// Staging has moved into a STAGING_* status. Governance SDK versions before
// v2.0.2 rejected these statuses, which failed every read of the campaign (and
// with it the whole plan) for both the resource and the data source.
//
// The cassette is the TestAccDataSourceOktaCampaign_read recording with the
// campaign GET responses changed to STAGING_READY. To record it for real, use
// an org with the Campaign Staging feature enabled and a campaign start date
// one to seven days out, which puts the campaign in STAGING_ELIGIBLE.
func TestAccDataSourceOktaCampaign_stagingStatus(t *testing.T) {
	mgr := newFixtureManager("data-sources", resources.OktaGovernanceCampaign, t.Name())
	config := mgr.GetFixtures("datasource.tf", t)

	acctest.OktaResourceTest(t, resource.TestCase{
		PreCheck:                 acctest.AccPreCheck(t),
		ErrorCheck:               testAccErrorChecks(t),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactoriesForTestAcc(t),
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("data.okta_campaign.test", "id"),
					resource.TestCheckResourceAttr("data.okta_campaign.test", "name", "Monthly access review of sales team"),
					resource.TestCheckResourceAttr("data.okta_campaign.test", "status", "STAGING_READY"),
				),
			},
		},
	})
}
