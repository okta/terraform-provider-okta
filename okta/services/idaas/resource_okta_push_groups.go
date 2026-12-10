package idaas

import (
	"context"
	"fmt"
	"net/http"
	"sort"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	v9okta "github.com/okta/okta-sdk-golang/v9/okta"
	"github.com/okta/terraform-provider-okta/okta/config"
	"github.com/okta/terraform-provider-okta/okta/utils"
)

type pushGroupsResourceModel struct {
	ID                         types.String `tfsdk:"id"`
	AppId                      types.String `tfsdk:"app_id"`
	SourceGroupIds             types.Set    `tfsdk:"source_group_ids"`
	DeleteTargetGroupOnDestroy types.Bool   `tfsdk:"delete_target_group_on_destroy"`
}

type pushGroupsResource struct {
	config *config.Config
}

func newPushGroupsResource() resource.Resource {
	return &pushGroupsResource{}
}

func (r *pushGroupsResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_push_groups"
}

func (r *pushGroupsResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "The ID of the Okta Application.",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"app_id": schema.StringAttribute{
				Required:    true,
				Description: "The ID of the Okta Application.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"source_group_ids": schema.SetAttribute{
				Required:    true,
				ElementType: types.StringType,
				Description: "The IDs of the Okta groups to push to the application. Each group is pushed under its own name. A group that already has a push group mapping for the application is managed with its existing mapping.",
			},
			"delete_target_group_on_destroy": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Whether to delete the target group in the application when a group is removed from `source_group_ids` or the resource is destroyed. Default is true.",
				Default:     booldefault.StaticBool(true),
			},
		},
		Description: "Manages the push group mappings of an Application in Okta for a set of groups. Push group mappings of groups that are not in `source_group_ids` are left untouched.",
	}
}

func (r *pushGroupsResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.config = resourceConfiguration(req, resp)
}

func (r *pushGroupsResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan pushGroupsResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	appId := plan.AppId.ValueString()

	var sourceGroupIds []string
	resp.Diagnostics.Append(plan.SourceGroupIds.ElementsAs(ctx, &sourceGroupIds, false)...)
	if resp.Diagnostics.HasError() {
		return
	}

	mappings, _, err := r.listMappings(ctx, appId)
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("failed to list push group mappings of application %s", appId), err.Error())
		return
	}

	// No state is saved when a push fails: the next apply creates the resource again and keeps the mappings
	// pushed so far, because Create uses the existing mapping of a group.
	for _, sourceGroupId := range sourceGroupIds {
		if _, ok := mappings[sourceGroupId]; ok {
			continue
		}
		if err := r.createMapping(ctx, appId, sourceGroupId); err != nil {
			resp.Diagnostics.AddError(fmt.Sprintf("failed to push group %s to application %s", sourceGroupId, appId), err.Error())
		}
	}
	if resp.Diagnostics.HasError() {
		return
	}

	plan.ID = plan.AppId
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *pushGroupsResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state pushGroupsResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	appId := state.AppId.ValueString()

	mappings, apiResp, err := r.listMappings(ctx, appId)
	if err != nil {
		if apiResp != nil && apiResp.Response != nil && apiResp.StatusCode == http.StatusNotFound {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(fmt.Sprintf("failed to list push group mappings of application %s", appId), err.Error())
		return
	}

	// After an import, source_group_ids is null and the resource takes over every mapping of the application.
	// Otherwise it keeps the groups that still have a mapping, so that a group deleted in Okta, which also deletes
	// its mapping, drops out of the state instead of failing the read.
	var sourceGroupIds []string
	if state.SourceGroupIds.IsNull() {
		for sourceGroupId := range mappings {
			sourceGroupIds = append(sourceGroupIds, sourceGroupId)
		}
	} else {
		var stateIds []string
		resp.Diagnostics.Append(state.SourceGroupIds.ElementsAs(ctx, &stateIds, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
		for _, sourceGroupId := range stateIds {
			if _, ok := mappings[sourceGroupId]; ok {
				sourceGroupIds = append(sourceGroupIds, sourceGroupId)
			}
		}
	}

	resp.Diagnostics.Append(setPushGroupsSourceGroupIds(ctx, &state, sourceGroupIds)...)
	if resp.Diagnostics.HasError() {
		return
	}
	state.ID = state.AppId
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *pushGroupsResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state pushGroupsResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	appId := plan.AppId.ValueString()

	var planIds, stateIds []string
	resp.Diagnostics.Append(plan.SourceGroupIds.ElementsAs(ctx, &planIds, false)...)
	resp.Diagnostics.Append(state.SourceGroupIds.ElementsAs(ctx, &stateIds, false)...)
	if resp.Diagnostics.HasError() {
		return
	}

	mappings, _, err := r.listMappings(ctx, appId)
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("failed to list push group mappings of application %s", appId), err.Error())
		return
	}

	// pushed tracks the groups that have a mapping managed by this resource, so that the state stays true to Okta
	// when some of the calls below fail.
	pushed := map[string]bool{}
	inPlan := map[string]bool{}
	for _, sourceGroupId := range planIds {
		inPlan[sourceGroupId] = true
	}

	for _, sourceGroupId := range stateIds {
		mapping, ok := mappings[sourceGroupId]
		if !ok || inPlan[sourceGroupId] {
			continue
		}
		if err := r.deleteMapping(ctx, appId, mapping, plan.DeleteTargetGroupOnDestroy.ValueBool()); err != nil {
			resp.Diagnostics.AddError(fmt.Sprintf("failed to stop pushing group %s to application %s", sourceGroupId, appId), err.Error())
			pushed[sourceGroupId] = true
		}
	}

	// A group of the plan that has a mapping keeps it, also one that was pushed outside of Terraform.
	for _, sourceGroupId := range planIds {
		if _, ok := mappings[sourceGroupId]; !ok {
			if err := r.createMapping(ctx, appId, sourceGroupId); err != nil {
				resp.Diagnostics.AddError(fmt.Sprintf("failed to push group %s to application %s", sourceGroupId, appId), err.Error())
				continue
			}
		}
		pushed[sourceGroupId] = true
	}

	var sourceGroupIds []string
	for sourceGroupId := range pushed {
		sourceGroupIds = append(sourceGroupIds, sourceGroupId)
	}
	resp.Diagnostics.Append(setPushGroupsSourceGroupIds(ctx, &plan, sourceGroupIds)...)
	plan.ID = plan.AppId
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *pushGroupsResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state pushGroupsResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	appId := state.AppId.ValueString()

	var stateIds []string
	resp.Diagnostics.Append(state.SourceGroupIds.ElementsAs(ctx, &stateIds, false)...)
	if resp.Diagnostics.HasError() {
		return
	}

	mappings, apiResp, err := r.listMappings(ctx, appId)
	if err != nil {
		if apiResp != nil && apiResp.Response != nil && apiResp.StatusCode == http.StatusNotFound {
			return
		}
		resp.Diagnostics.AddError(fmt.Sprintf("failed to list push group mappings of application %s", appId), err.Error())
		return
	}

	for _, sourceGroupId := range stateIds {
		mapping, ok := mappings[sourceGroupId]
		if !ok {
			continue
		}
		if err := r.deleteMapping(ctx, appId, mapping, state.DeleteTargetGroupOnDestroy.ValueBool()); err != nil {
			resp.Diagnostics.AddError(fmt.Sprintf("failed to stop pushing group %s to application %s", sourceGroupId, appId), err.Error())
		}
	}
}

func (r *pushGroupsResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if req.ID == "" {
		resp.Diagnostics.AddError("Invalid import ID", "Import ID cannot be empty. Expected format: app_id")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("app_id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("delete_target_group_on_destroy"), true)...)
}

// listMappings returns the push group mappings of an application by source group ID.
func (r *pushGroupsResource) listMappings(ctx context.Context, appId string) (map[string]v9okta.GroupPushMapping, *v9okta.APIResponse, error) {
	page, apiResp, err := r.config.OktaIDaaSClient.OktaSDKClientV9().GroupPushMappingAPI.ListGroupPushMappings(ctx, appId).Execute()
	if err != nil {
		return nil, apiResp, err
	}
	mappings := map[string]v9okta.GroupPushMapping{}
	for {
		for _, mapping := range page {
			mappings[mapping.GetSourceGroupId()] = mapping
		}
		if !apiResp.HasNextPage() {
			return mappings, apiResp, nil
		}
		page = nil
		apiResp, err = apiResp.Next(&page)
		if err != nil {
			return nil, apiResp, err
		}
	}
}

// createMapping pushes a group to an application under the group's name.
func (r *pushGroupsResource) createMapping(ctx context.Context, appId, sourceGroupId string) error {
	client := r.config.OktaIDaaSClient.OktaSDKClientV9()
	group, apiResp, err := client.GroupAPI.GetGroup(ctx, sourceGroupId).Execute()
	if err != nil {
		return utils.ResponseErr_V9(apiResp, err)
	}

	var targetGroupName *string
	if group.Profile != nil && group.Profile.OktaActiveDirectoryGroupProfile != nil {
		targetGroupName = group.Profile.OktaActiveDirectoryGroupProfile.Name
	} else if group.Profile != nil && group.Profile.OktaUserGroupProfile != nil {
		targetGroupName = group.Profile.OktaUserGroupProfile.Name
	}
	if targetGroupName == nil {
		return fmt.Errorf("group %s has no name to use as the name of the target group", sourceGroupId)
	}

	_, apiResp, err = client.GroupPushMappingAPI.CreateGroupPushMapping(ctx, appId).Body(v9okta.CreateGroupPushMappingRequest{
		SourceGroupId:   sourceGroupId,
		Status:          utils.StringPtr("ACTIVE"),
		TargetGroupName: targetGroupName,
	}).Execute()
	return utils.ResponseErr_V9(apiResp, err)
}

// deleteMapping deletes a push group mapping, which Okta allows only for an inactive one. A mapping that is
// already gone counts as deleted.
func (r *pushGroupsResource) deleteMapping(ctx context.Context, appId string, mapping v9okta.GroupPushMapping, deleteTargetGroup bool) error {
	client := r.config.OktaIDaaSClient.OktaSDKClientV9()
	if mapping.GetStatus() == "ACTIVE" {
		_, apiResp, err := client.GroupPushMappingAPI.UpdateGroupPushMapping(ctx, appId, mapping.GetId()).Body(v9okta.UpdateGroupPushMappingRequest{
			Status: "INACTIVE",
		}).Execute()
		if err := utils.SuppressErrorOn404_V9(apiResp, err); err != nil {
			return err
		}
	}
	apiResp, err := client.GroupPushMappingAPI.DeleteGroupPushMapping(ctx, appId, mapping.GetId()).DeleteTargetGroup(deleteTargetGroup).Execute()
	return utils.SuppressErrorOn404_V9(apiResp, err)
}

func setPushGroupsSourceGroupIds(ctx context.Context, model *pushGroupsResourceModel, sourceGroupIds []string) diag.Diagnostics {
	sort.Strings(sourceGroupIds)
	if sourceGroupIds == nil {
		sourceGroupIds = []string{}
	}
	value, diags := types.SetValueFrom(ctx, types.StringType, sourceGroupIds)
	model.SourceGroupIds = value
	return diags
}
