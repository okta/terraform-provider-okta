package governance_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/okta/okta-governance-sdk-golang/v2/governance"
)

// Campaign Staging added new campaign status values to the GA campaign APIs.
// The SDK rejects statuses it does not know, which used to fail every read of a
// campaign in a staging state (and with it the whole plan). This test checks
// that the SDK the provider is built against parses each of them.
func TestCampaignStatusParsesStagingValues(t *testing.T) {
	statuses := []string{
		"STAGING_ELIGIBLE",
		"STAGING_IN_PROGRESS",
		"STAGING_READY",
		"STAGING_FAILED",
		"STAGING_OUTDATED",
		"ACTIVE", // pre-existing value, guards against a broken fixture
	}

	for _, status := range statuses {
		t.Run(status, func(t *testing.T) {
			var campaign governance.CampaignFull
			if err := json.Unmarshal([]byte(campaignFullJSON(status)), &campaign); err != nil {
				t.Fatalf("unmarshal campaign with status %q: %v", status, err)
			}
			if got := string(campaign.GetStatus()); got != status {
				t.Fatalf("status = %q, want %q", got, status)
			}
		})
	}
}

func campaignFullJSON(status string) string {
	return fmt.Sprintf(`{
  "id": "icipk2m3ti9hdtXvo0g4",
  "name": "Staging campaign",
  "status": %q,
  "created": "2026-12-01T00:00:00.000Z",
  "createdBy": "00u1",
  "lastUpdated": "2026-12-01T00:00:00.000Z",
  "lastUpdatedBy": "00u1",
  "scheduleSettings": {"type": "ONE_OFF", "startDate": "2026-12-20T00:00:00.000Z", "durationInDays": 30, "timeZone": "UTC"},
  "resourceSettings": {"type": "GROUP", "targetResources": [{"resourceId": "00g1", "resourceType": "GROUP"}]},
  "reviewerSettings": {"type": "USER", "reviewerId": "00u1"},
  "remediationSettings": {"accessApproved": "NO_ACTION", "accessRevoked": "NO_ACTION", "noResponse": "NO_ACTION"},
  "_links": {"self": {"href": "https://example.okta.com/governance/api/v1/campaigns/icipk2m3ti9hdtXvo0g4"}, "reviews": {"href": "https://example.okta.com/governance/api/v1/reviews"}}
}`, status)
}
