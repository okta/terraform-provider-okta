package idaas

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/hashicorp/go-hclog"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/okta/terraform-provider-okta/okta/api"
	"github.com/okta/terraform-provider-okta/okta/config"
	"github.com/stretchr/testify/require"
)

// fakeGroupPushAPI serves the Groups and Group Push Mapping endpoints that okta_push_groups calls, for one app.
type fakeGroupPushAPI struct {
	mu       sync.Mutex
	appId    string
	groups   map[string]string // group ID => name
	mappings []*fakeGroupPushMapping
	nextId   int
	// deletes records the deleteTargetGroup query parameter of each deleted mapping, by source group ID.
	deletes map[string]string
	creates []string
	// failDeletes makes the DELETE of a group's mapping fail with this status code, by source group ID.
	failDeletes map[string]int
}

type fakeGroupPushMapping struct {
	Id              string `json:"id"`
	SourceGroupId   string `json:"sourceGroupId"`
	Status          string `json:"status"`
	TargetGroupId   string `json:"targetGroupId"`
	ErrorSummary    string `json:"errorSummary,omitempty"`
	targetGroupName string
}

const fakeGroupPushPageSize = 2

func newFakeGroupPushAPI(appId string, groups map[string]string) *fakeGroupPushAPI {
	return &fakeGroupPushAPI{appId: appId, groups: groups, deletes: map[string]string{}, failDeletes: map[string]int{}}
}

func (f *fakeGroupPushAPI) addMapping(sourceGroupId, status string) {
	f.nextId++
	f.mappings = append(f.mappings, &fakeGroupPushMapping{
		Id:            fmt.Sprintf("gpm%d", f.nextId),
		SourceGroupId: sourceGroupId,
		Status:        status,
		TargetGroupId: fmt.Sprintf("tg%d", f.nextId),
	})
}

func (f *fakeGroupPushAPI) mappingFor(sourceGroupId string) *fakeGroupPushMapping {
	for _, m := range f.mappings {
		if m.SourceGroupId == sourceGroupId {
			return m
		}
	}
	return nil
}

// removeMappingFor drops a mapping as Okta does when its source group is deleted.
func (f *fakeGroupPushAPI) removeMappingFor(sourceGroupId string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for i, m := range f.mappings {
		if m.SourceGroupId == sourceGroupId {
			f.mappings = append(f.mappings[:i], f.mappings[i+1:]...)
			return
		}
	}
}

func (f *fakeGroupPushAPI) pushedGroups() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	var ids []string
	for _, m := range f.mappings {
		ids = append(ids, m.SourceGroupId)
	}
	sort.Strings(ids)
	return ids
}

func (f *fakeGroupPushAPI) writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func (f *fakeGroupPushAPI) writeOktaError(w http.ResponseWriter, status int, summary string) {
	f.writeJSON(w, status, map[string]any{"errorCode": "E0000000", "errorSummary": summary, "errorCauses": []any{}})
}

func (f *fakeGroupPushAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()

	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	switch {
	case len(parts) == 4 && parts[2] == "groups" && r.Method == http.MethodGet:
		name, ok := f.groups[parts[3]]
		if !ok {
			f.writeOktaError(w, http.StatusNotFound, "Not found: Resource not found: "+parts[3]+" (UserGroup)")
			return
		}
		f.writeJSON(w, http.StatusOK, map[string]any{
			"id": parts[3], "type": "OKTA_GROUP", "objectClass": []string{"okta:user_group"},
			"profile": map[string]any{"name": name, "description": ""},
		})
	case len(parts) >= 6 && parts[2] == "apps" && parts[4] == "group-push" && parts[5] == "mappings":
		if parts[3] != f.appId {
			f.writeOktaError(w, http.StatusNotFound, "Not found: Resource not found: "+parts[3]+" (AppInstance)")
			return
		}
		if len(parts) == 6 {
			f.serveMappings(w, r)
		} else {
			f.serveMapping(w, r, parts[6])
		}
	default:
		f.writeOktaError(w, http.StatusNotFound, "unexpected request "+r.Method+" "+r.URL.Path)
	}
}

func (f *fakeGroupPushAPI) serveMappings(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		start := 0
		if after := r.URL.Query().Get("after"); after != "" {
			for i, m := range f.mappings {
				if m.Id == after {
					start = i + 1
				}
			}
		}
		end := min(start+fakeGroupPushPageSize, len(f.mappings))
		page := f.mappings[start:end]
		if end < len(f.mappings) {
			w.Header().Set("Link", fmt.Sprintf(`<http://%s%s?after=%s>; rel="next"`, r.Host, r.URL.Path, page[len(page)-1].Id))
		}
		f.writeJSON(w, http.StatusOK, page)
	case http.MethodPost:
		var body struct {
			SourceGroupId   string `json:"sourceGroupId"`
			Status          string `json:"status"`
			TargetGroupName string `json:"targetGroupName"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			f.writeOktaError(w, http.StatusBadRequest, err.Error())
			return
		}
		if f.mappingFor(body.SourceGroupId) != nil {
			f.writeOktaError(w, http.StatusBadRequest, "A mapping already exists for the source group")
			return
		}
		f.addMapping(body.SourceGroupId, body.Status)
		m := f.mappings[len(f.mappings)-1]
		m.targetGroupName = body.TargetGroupName
		f.creates = append(f.creates, body.SourceGroupId+"="+body.TargetGroupName)
		f.writeJSON(w, http.StatusOK, m)
	default:
		f.writeOktaError(w, http.StatusMethodNotAllowed, r.Method)
	}
}

func (f *fakeGroupPushAPI) serveMapping(w http.ResponseWriter, r *http.Request, mappingId string) {
	index := -1
	for i, m := range f.mappings {
		if m.Id == mappingId {
			index = i
		}
	}
	if index < 0 {
		f.writeOktaError(w, http.StatusNotFound, "Not found: Resource not found: "+mappingId)
		return
	}
	m := f.mappings[index]
	switch r.Method {
	case http.MethodPatch:
		var body struct {
			Status string `json:"status"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			f.writeOktaError(w, http.StatusBadRequest, err.Error())
			return
		}
		if m.Status == "ERROR" || (body.Status != "ACTIVE" && body.Status != "INACTIVE") {
			f.writeOktaError(w, http.StatusBadRequest, "Api validation failed: status")
			return
		}
		m.Status = body.Status
		f.writeJSON(w, http.StatusOK, m)
	case http.MethodDelete:
		if code, ok := f.failDeletes[m.SourceGroupId]; ok {
			f.writeOktaError(w, code, "Injected failure for "+m.SourceGroupId)
			return
		}
		if m.Status == "ACTIVE" {
			f.writeOktaError(w, http.StatusBadRequest, "Only an inactive mapping can be deleted")
			return
		}
		f.deletes[m.SourceGroupId] = r.URL.Query().Get("deleteTargetGroup")
		f.mappings = append(f.mappings[:index], f.mappings[index+1:]...)
		w.WriteHeader(http.StatusNoContent)
	default:
		f.writeOktaError(w, http.StatusMethodNotAllowed, r.Method)
	}
}

type pushGroupsHarness struct {
	t        *testing.T
	ctx      context.Context
	resource *pushGroupsResource
	schema   tfsdk.State
}

func newPushGroupsHarness(t *testing.T, fake *fakeGroupPushAPI) *pushGroupsHarness {
	srv := httptest.NewServer(fake)
	t.Cleanup(srv.Close)

	client, err := api.NewOktaIDaaSAPIClient(&api.OktaAPIConfig{
		ApiToken:   "token",
		HttpProxy:  srv.URL,
		Logger:     hclog.NewNullLogger(),
		OrgName:    "test",
		Domain:     "okta.test",
		MaxWait:    1,
		RetryCount: 0,
	})
	require.NoError(t, err)

	ctx := context.Background()
	r := &pushGroupsResource{config: &config.Config{OktaIDaaSClient: client}}
	var schemaResp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)
	empty := tfsdk.State{Schema: schemaResp.Schema, Raw: tftypes.NewValue(schemaResp.Schema.Type().TerraformType(ctx), nil)}
	return &pushGroupsHarness{t: t, ctx: ctx, resource: r, schema: empty}
}

func (h *pushGroupsHarness) model(id types.String, deleteTargetGroup bool, sourceGroupIds ...string) pushGroupsResourceModel {
	var values []attr.Value
	for _, sourceGroupId := range sourceGroupIds {
		values = append(values, types.StringValue(sourceGroupId))
	}
	return pushGroupsResourceModel{
		ID:                         id,
		AppId:                      types.StringValue("app1"),
		SourceGroupIds:             types.SetValueMust(types.StringType, values),
		DeleteTargetGroupOnDestroy: types.BoolValue(deleteTargetGroup),
	}
}

func (h *pushGroupsHarness) plan(m pushGroupsResourceModel) tfsdk.Plan {
	p := tfsdk.Plan{Schema: h.schema.Schema, Raw: h.schema.Raw.Copy()}
	require.False(h.t, p.Set(h.ctx, &m).HasError())
	return p
}

func (h *pushGroupsHarness) state(m pushGroupsResourceModel) tfsdk.State {
	s := tfsdk.State{Schema: h.schema.Schema, Raw: h.schema.Raw.Copy()}
	require.False(h.t, s.Set(h.ctx, &m).HasError())
	return s
}

func (h *pushGroupsHarness) sourceGroupIds(s tfsdk.State) []string {
	var m pushGroupsResourceModel
	require.False(h.t, s.Get(h.ctx, &m).HasError())
	var ids []string
	require.False(h.t, m.SourceGroupIds.ElementsAs(h.ctx, &ids, false).HasError())
	sort.Strings(ids)
	return ids
}

func (h *pushGroupsHarness) create(m pushGroupsResourceModel) resource.CreateResponse {
	resp := resource.CreateResponse{State: tfsdk.State{Schema: h.schema.Schema, Raw: h.schema.Raw.Copy()}}
	h.resource.Create(h.ctx, resource.CreateRequest{Plan: h.plan(m)}, &resp)
	return resp
}

func (h *pushGroupsHarness) read(s tfsdk.State) resource.ReadResponse {
	resp := resource.ReadResponse{State: s}
	h.resource.Read(h.ctx, resource.ReadRequest{State: s}, &resp)
	return resp
}

func (h *pushGroupsHarness) update(s tfsdk.State, m pushGroupsResourceModel) resource.UpdateResponse {
	resp := resource.UpdateResponse{State: s}
	h.resource.Update(h.ctx, resource.UpdateRequest{State: s, Plan: h.plan(m)}, &resp)
	return resp
}

func (h *pushGroupsHarness) delete(s tfsdk.State) resource.DeleteResponse {
	resp := resource.DeleteResponse{State: s}
	h.resource.Delete(h.ctx, resource.DeleteRequest{State: s}, &resp)
	return resp
}

func TestPushGroupsResource_lifecycle(t *testing.T) {
	fake := newFakeGroupPushAPI("app1", map[string]string{"g1": "one", "g2": "two", "g3": "three", "g4": "four", "g9": "nine"})
	// g1 is already pushed, for example by hand; g9 is pushed but not managed by the resource.
	fake.addMapping("g1", "ACTIVE")
	fake.addMapping("g9", "ACTIVE")
	h := newPushGroupsHarness(t, fake)

	// Create keeps the existing mapping of g1 instead of failing on a second one.
	created := h.create(h.model(types.StringUnknown(), true, "g1", "g2", "g3"))
	require.False(t, created.Diagnostics.HasError(), "%v", created.Diagnostics)
	require.Equal(t, []string{"g2=two", "g3=three"}, fake.creates)
	require.Equal(t, []string{"g1", "g2", "g3", "g9"}, fake.pushedGroups())
	require.Equal(t, []string{"g1", "g2", "g3"}, h.sourceGroupIds(created.State))
	require.Equal(t, "ACTIVE", fake.mappingFor("g2").Status)

	// Okta deletes the mapping of a deleted group; Read drops it instead of failing. The mappings span two pages.
	fake.removeMappingFor("g2")
	read := h.read(created.State)
	require.False(t, read.Diagnostics.HasError(), "%v", read.Diagnostics)
	require.Equal(t, []string{"g1", "g3"}, h.sourceGroupIds(read.State))

	// Update removes g1 and adds g4, and leaves g9 alone.
	updated := h.update(read.State, h.model(types.StringValue("app1"), false, "g3", "g4"))
	require.False(t, updated.Diagnostics.HasError(), "%v", updated.Diagnostics)
	require.Equal(t, []string{"g3", "g4", "g9"}, fake.pushedGroups())
	require.Equal(t, map[string]string{"g1": "false"}, fake.deletes)
	require.Equal(t, []string{"g3", "g4"}, h.sourceGroupIds(updated.State))

	// Delete removes only the managed mappings.
	deleted := h.delete(updated.State)
	require.False(t, deleted.Diagnostics.HasError(), "%v", deleted.Diagnostics)
	require.Equal(t, []string{"g9"}, fake.pushedGroups())
	require.Equal(t, map[string]string{"g1": "false", "g3": "false", "g4": "false"}, fake.deletes)
}

func TestPushGroupsResource_updateKeepsStateTrueOnFailure(t *testing.T) {
	fake := newFakeGroupPushAPI("app1", map[string]string{"g1": "one", "g2": "two"})
	fake.addMapping("g1", "ACTIVE")
	h := newPushGroupsHarness(t, fake)

	// The group gone does not exist in Okta, so pushing it fails; g2 is still pushed and the state says so.
	updated := h.update(h.state(h.model(types.StringValue("app1"), true, "g1")), h.model(types.StringValue("app1"), true, "g1", "g2", "gone"))
	require.True(t, updated.Diagnostics.HasError())
	// The detail carries Okta's errorSummary, not only the HTTP status line.
	require.Contains(t, updated.Diagnostics.Errors()[0].Detail(), "Resource not found: gone (UserGroup)")
	require.Equal(t, []string{"g1", "g2"}, fake.pushedGroups())
	require.Equal(t, []string{"g1", "g2"}, h.sourceGroupIds(updated.State))
}

func TestPushGroupsResource_updateRecreatesMappingDeletedSinceRefresh(t *testing.T) {
	fake := newFakeGroupPushAPI("app1", map[string]string{"g1": "one", "g2": "two"})
	fake.addMapping("g2", "ACTIVE")
	h := newPushGroupsHarness(t, fake)

	// The state still has g1, whose mapping was deleted after the last refresh, for example with -refresh=false.
	updated := h.update(h.state(h.model(types.StringValue("app1"), true, "g1")), h.model(types.StringValue("app1"), true, "g1", "g2"))
	require.False(t, updated.Diagnostics.HasError(), "%v", updated.Diagnostics)
	require.Equal(t, []string{"g1=one"}, fake.creates)
	require.Equal(t, []string{"g1", "g2"}, fake.pushedGroups())
	require.Equal(t, []string{"g1", "g2"}, h.sourceGroupIds(updated.State))
}

func TestPushGroupsResource_importTakesOverAllMappings(t *testing.T) {
	fake := newFakeGroupPushAPI("app1", map[string]string{})
	for _, sourceGroupId := range []string{"g1", "g2", "g3"} {
		fake.addMapping(sourceGroupId, "ACTIVE")
	}
	h := newPushGroupsHarness(t, fake)

	imported := resource.ImportStateResponse{State: tfsdk.State{Schema: h.schema.Schema, Raw: h.schema.Raw.Copy()}}
	h.resource.ImportState(h.ctx, resource.ImportStateRequest{ID: "app1"}, &imported)
	require.False(t, imported.Diagnostics.HasError(), "%v", imported.Diagnostics)

	read := h.read(imported.State)
	require.False(t, read.Diagnostics.HasError(), "%v", read.Diagnostics)
	require.Equal(t, []string{"g1", "g2", "g3"}, h.sourceGroupIds(read.State))
	var m pushGroupsResourceModel
	require.False(t, read.State.Get(h.ctx, &m).HasError())
	require.Equal(t, "app1", m.ID.ValueString())
	require.True(t, m.DeleteTargetGroupOnDestroy.ValueBool())
}

func TestPushGroupsResource_readRemovesResourceOfDeletedApp(t *testing.T) {
	fake := newFakeGroupPushAPI("other-app", map[string]string{})
	h := newPushGroupsHarness(t, fake)

	read := h.read(h.state(h.model(types.StringValue("app1"), true, "g1")))
	require.False(t, read.Diagnostics.HasError(), "%v", read.Diagnostics)
	require.True(t, read.State.Raw.IsNull())
}

func TestPushGroupsResource_createSavesNoStateOnFailure(t *testing.T) {
	fake := newFakeGroupPushAPI("app1", map[string]string{"g1": "one"})
	h := newPushGroupsHarness(t, fake)

	// Saving a partial state would taint the resource, and its replacement would delete every mapping.
	created := h.create(h.model(types.StringUnknown(), true, "g1", "gone"))
	require.True(t, created.Diagnostics.HasError())
	require.True(t, created.State.Raw.IsNull())
	require.Equal(t, []string{"g1"}, fake.pushedGroups())

	// The retry takes over the mapping pushed so far.
	fake.groups["gone"] = "back"
	retried := h.create(h.model(types.StringUnknown(), true, "g1", "gone"))
	require.False(t, retried.Diagnostics.HasError(), "%v", retried.Diagnostics)
	require.Equal(t, []string{"g1=one", "gone=back"}, fake.creates)
}

func TestPushGroupsResource_activatesInactiveMapping(t *testing.T) {
	fake := newFakeGroupPushAPI("app1", map[string]string{"g1": "one", "g2": "two"})
	fake.addMapping("g1", "INACTIVE")
	fake.addMapping("g2", "ACTIVE")
	h := newPushGroupsHarness(t, fake)

	created := h.create(h.model(types.StringUnknown(), true, "g1"))
	require.False(t, created.Diagnostics.HasError(), "%v", created.Diagnostics)
	require.Empty(t, fake.creates)
	require.Equal(t, "ACTIVE", fake.mappingFor("g1").Status)

	// A mapping deactivated outside of Terraform drops out of the state, so the plan pushes the group again.
	fake.mappingFor("g1").Status = "INACTIVE"
	read := h.read(h.state(h.model(types.StringValue("app1"), true, "g1", "g2")))
	require.False(t, read.Diagnostics.HasError(), "%v", read.Diagnostics)
	require.Equal(t, []string{"g2"}, h.sourceGroupIds(read.State))

	updated := h.update(read.State, h.model(types.StringValue("app1"), true, "g1", "g2"))
	require.False(t, updated.Diagnostics.HasError(), "%v", updated.Diagnostics)
	require.Equal(t, "ACTIVE", fake.mappingFor("g1").Status)
	require.Equal(t, []string{"g1", "g2"}, h.sourceGroupIds(updated.State))
}

func TestPushGroupsResource_readWarnsAboutFailedPush(t *testing.T) {
	fake := newFakeGroupPushAPI("app1", map[string]string{})
	fake.addMapping("g1", "ERROR")
	fake.mappingFor("g1").ErrorSummary = "A group with this name already exists"
	h := newPushGroupsHarness(t, fake)

	read := h.read(h.state(h.model(types.StringValue("app1"), true, "g1")))
	require.False(t, read.Diagnostics.HasError(), "%v", read.Diagnostics)
	require.Equal(t, []string{"g1"}, h.sourceGroupIds(read.State))
	require.Len(t, read.Diagnostics.Warnings(), 1)
	require.Contains(t, read.Diagnostics.Warnings()[0].Detail(), "A group with this name already exists")

	// A mapping in error is deleted without deactivating it first, which Okta does not allow for it.
	deleted := h.delete(read.State)
	require.False(t, deleted.Diagnostics.HasError(), "%v", deleted.Diagnostics)
	require.Empty(t, fake.pushedGroups())
}

func TestPushGroupsResource_updateKeepsGroupWhoseDeleteFailed(t *testing.T) {
	fake := newFakeGroupPushAPI("app1", map[string]string{"g1": "one", "g2": "two"})
	fake.addMapping("g1", "ACTIVE")
	fake.addMapping("g2", "ACTIVE")
	fake.failDeletes["g1"] = http.StatusInternalServerError
	h := newPushGroupsHarness(t, fake)

	updated := h.update(h.state(h.model(types.StringValue("app1"), true, "g1", "g2")), h.model(types.StringValue("app1"), true, "g2"))
	require.True(t, updated.Diagnostics.HasError())
	require.Contains(t, updated.Diagnostics.Errors()[0].Detail(), "Injected failure for g1")
	require.Equal(t, []string{"g1", "g2"}, h.sourceGroupIds(updated.State))

	// The mapping stays deactivated, so the next read drops it and the plan converges.
	read := h.read(updated.State)
	require.False(t, read.Diagnostics.HasError(), "%v", read.Diagnostics)
	require.Equal(t, []string{"g2"}, h.sourceGroupIds(read.State))
}

func TestPushGroupsResource_deleteContinuesAfterFailure(t *testing.T) {
	fake := newFakeGroupPushAPI("app1", map[string]string{})
	for _, sourceGroupId := range []string{"g1", "g2", "g3"} {
		fake.addMapping(sourceGroupId, "ACTIVE")
	}
	fake.failDeletes["g1"] = http.StatusInternalServerError
	// A mapping that is gone by the time it is deleted counts as deleted.
	fake.failDeletes["g2"] = http.StatusNotFound
	h := newPushGroupsHarness(t, fake)

	deleted := h.delete(h.state(h.model(types.StringValue("app1"), true, "g1", "g2", "g3")))
	require.Len(t, deleted.Diagnostics.Errors(), 1)
	require.Contains(t, deleted.Diagnostics.Errors()[0].Detail(), "g1")
	require.Equal(t, []string{"g1", "g2"}, fake.pushedGroups())
	require.Equal(t, map[string]string{"g3": "true"}, fake.deletes)
}

func TestPushGroupsResource_deleteOfDeletedApp(t *testing.T) {
	fake := newFakeGroupPushAPI("other-app", map[string]string{})
	h := newPushGroupsHarness(t, fake)

	deleted := h.delete(h.state(h.model(types.StringValue("app1"), true, "g1")))
	require.False(t, deleted.Diagnostics.HasError(), "%v", deleted.Diagnostics)
}

func TestPushGroupsResource_emptySetTakesOverNothing(t *testing.T) {
	fake := newFakeGroupPushAPI("app1", map[string]string{})
	fake.addMapping("g9", "ACTIVE")
	h := newPushGroupsHarness(t, fake)

	// An empty set must stay empty: a null one would make Read take over every mapping, like an import.
	created := h.create(h.model(types.StringUnknown(), true))
	require.False(t, created.Diagnostics.HasError(), "%v", created.Diagnostics)
	read := h.read(created.State)
	require.False(t, read.Diagnostics.HasError(), "%v", read.Diagnostics)
	var m pushGroupsResourceModel
	require.False(t, read.State.Get(h.ctx, &m).HasError())
	require.False(t, m.SourceGroupIds.IsNull())
	require.Empty(t, h.sourceGroupIds(read.State))
}
