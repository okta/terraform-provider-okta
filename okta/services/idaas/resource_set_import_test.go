package idaas

import (
	"testing"

	"github.com/okta/terraform-provider-okta/sdk"
)

func link(href string) interface{} {
	return map[string]interface{}{"self": map[string]interface{}{"href": href}}
}

func TestAllResourceSetResourcesHaveLinks(t *testing.T) {
	withLinks := []*sdk.ResourceSetResource{
		{Orn: "orn:okta:directory:00o1:groups:00g1", Links: link("https://example.okta.com/api/v1/groups/00g1")},
		{Orn: "orn:okta:directory:00o1:users", Links: link("https://example.okta.com/api/v1/users")},
	}
	if !allResourceSetResourcesHaveLinks(withLinks) {
		t.Error("expected true when every resource has a self link")
	}
	if !allResourceSetResourcesHaveLinks(nil) {
		t.Error("expected true for an empty resource set")
	}

	// A resource known only by its ORN: import must use resources_orn so it isn't dropped.
	withORNOnly := []*sdk.ResourceSetResource{
		withLinks[0],
		{Orn: "orn:okta:workflow:00o1:flows"},
	}
	if allResourceSetResourcesHaveLinks(withORNOnly) {
		t.Error("expected false when a resource has no self link")
	}
	emptyLinks := []*sdk.ResourceSetResource{{Orn: "orn:okta:idp:00o1:apps", Links: map[string]interface{}{}}}
	if allResourceSetResourcesHaveLinks(emptyLinks) {
		t.Error("expected false when a resource's links have no self href")
	}
}
