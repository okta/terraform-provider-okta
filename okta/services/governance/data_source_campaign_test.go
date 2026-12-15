package governance_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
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
// Recording needs an org with IGA_ACCESS_CERT_CAMPAIGN_STAGING enabled. The
// campaign must start one to seven days after the recording is made, so update
// start_date in datasource_staging.tf before re-recording. The date has to be a
// literal: the VCR matcher compares request bodies, so a date computed at run
// time would not replay.
//
// A new campaign is created as SCHEDULED, and Okta moves it to STAGING_ELIGIBLE
// asynchronously (about six minutes after creation in testing). Step 1 creates
// the campaign; step 2 waits for that transition when talking to a real org,
// then reads the campaign through the data source. On replay the wait is
// skipped and the step 2 reads return the recorded STAGING_* responses, because
// each cassette interaction replays once, in order.
func TestAccDataSourceOktaCampaign_stagingStatus(t *testing.T) {
	mgr := newFixtureManager("data-sources", resources.OktaGovernanceCampaign, t.Name())
	config := mgr.GetFixtures("datasource_staging.tf", t)
	configWithDataSource := config + `
data "okta_campaign" "test" {
  id = okta_campaign.test.id
}
`
	var campaignID string

	acctest.OktaResourceTest(t, resource.TestCase{
		PreCheck:                 acctest.AccPreCheck(t),
		ErrorCheck:               testAccErrorChecks(t),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactoriesForTestAcc(t),
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: func(s *terraform.State) error {
					rs, ok := s.RootModule().Resources["okta_campaign.test"]
					if !ok {
						return fmt.Errorf("okta_campaign.test not found in state")
					}
					campaignID = rs.Primary.ID
					return nil
				},
			},
			{
				PreConfig: func() { waitForCampaignStaging(t, campaignID) },
				Config:    configWithDataSource,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("data.okta_campaign.test", "id"),
					resource.TestCheckResourceAttr("data.okta_campaign.test", "name", "Monthly access review of sales team"),
					resource.TestMatchResourceAttr("data.okta_campaign.test", "status", regexp.MustCompile(`^STAGING_`)),
				),
			},
		},
	})
}

// waitForCampaignStaging polls the real org until the campaign leaves SCHEDULED
// for a STAGING_* status. It calls the API directly, outside the provider's VCR
// transport, so the polling is not recorded; in VCR playback it returns at once.
func waitForCampaignStaging(t *testing.T, campaignID string) {
	if os.Getenv("OKTA_VCR_TF_ACC") == "play" {
		return
	}
	url := fmt.Sprintf("https://%s.%s/governance/api/v1/campaigns/%s",
		os.Getenv("OKTA_ORG_NAME"), os.Getenv("OKTA_BASE_URL"), campaignID)
	err := retry.RetryContext(context.Background(), 15*time.Minute, func() *retry.RetryError {
		status, err := getCampaignStatus(url)
		if err != nil {
			return retry.RetryableError(fmt.Errorf("polling campaign %s: %w", campaignID, err))
		}
		if !strings.HasPrefix(status, "STAGING_") {
			return retry.RetryableError(fmt.Errorf("campaign %s is %s, waiting for a STAGING_* status", campaignID, status))
		}
		return nil
	})
	if err != nil {
		t.Fatalf("campaign %s did not reach a STAGING_* status: %v", campaignID, err)
	}
}

func getCampaignStatus(url string) (string, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "SSWS "+os.Getenv("OKTA_API_TOKEN"))
	req.Header.Set("Accept", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	var body struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return "", err
	}
	return body.Status, nil
}
