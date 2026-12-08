package governance

import (
	"context"
	"net/url"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/okta/okta-governance-sdk-golang/v2/governance"

	"github.com/okta/terraform-provider-okta/okta/config"
)

// collectionsPageSize is the largest page ListCollectionsV2 accepts, which keeps the number of
// calls down when every collection is read.
const collectionsPageSize = 200

var (
	_ datasource.DataSource              = &collectionsDataSource{}
	_ datasource.DataSourceWithConfigure = &collectionsDataSource{}
)

func newCollectionsDataSource() datasource.DataSource {
	return &collectionsDataSource{}
}

type collectionsDataSource struct {
	Config *config.Config
}

type collectionsDataSourceModel struct {
	ID            types.String `tfsdk:"id"`
	Filter        types.String `tfsdk:"filter"`
	IncludeCounts types.Bool   `tfsdk:"include_counts"`
	Collections   types.List   `tfsdk:"collections"`
}

// collectionsItemModel is one collection. Nested fields are attributes rather than blocks so that
// the list can be used directly in for expressions.
type collectionsItemModel struct {
	ID                   types.String `tfsdk:"id"`
	Name                 types.String `tfsdk:"name"`
	Description          types.String `tfsdk:"description"`
	Orn                  types.String `tfsdk:"orn"`
	Created              types.String `tfsdk:"created"`
	CreatedBy            types.String `tfsdk:"created_by"`
	LastUpdated          types.String `tfsdk:"last_updated"`
	LastUpdatedBy        types.String `tfsdk:"last_updated_by"`
	Counts               types.Object `tfsdk:"counts"`
	ResourceRelationship types.Object `tfsdk:"resource_relationship"`
	PrincipalAssignment  types.Object `tfsdk:"principal_assignment"`
}

var (
	collectionsCountsAttrTypes = map[string]attr.Type{
		"resource_count":             types.Int64Type,
		"principal_assignment_count": types.Int64Type,
	}
	collectionsResourceRelationshipAttrTypes = map[string]attr.Type{
		"resource_orn":             types.StringType,
		"added_to_collection_date": types.StringType,
	}
	collectionsPrincipalAssignmentAttrTypes = map[string]attr.Type{
		"principal_orn":   types.StringType,
		"actor":           types.StringType,
		"assignment_type": types.StringType,
		"expiration_time": types.StringType,
	}
	collectionsItemAttrTypes = map[string]attr.Type{
		"id":                    types.StringType,
		"name":                  types.StringType,
		"description":           types.StringType,
		"orn":                   types.StringType,
		"created":               types.StringType,
		"created_by":            types.StringType,
		"last_updated":          types.StringType,
		"last_updated_by":       types.StringType,
		"counts":                types.ObjectType{AttrTypes: collectionsCountsAttrTypes},
		"resource_relationship": types.ObjectType{AttrTypes: collectionsResourceRelationshipAttrTypes},
		"principal_assignment":  types.ObjectType{AttrTypes: collectionsPrincipalAssignmentAttrTypes},
	}
)

func (d *collectionsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_collections"
}

func (d *collectionsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.Config = dataSourceConfiguration(req, resp)
}

func (d *collectionsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Lists resource collections, optionally narrowed by a filter.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "Always `okta_collections`.",
				Computed:            true,
			},
			"filter": schema.StringAttribute{
				MarkdownDescription: "A [filter](https://developer.okta.com/docs/api/#filter) expression passed to the API as is. " +
					"`sw` and `co` are supported for `name`, and `eq` for `id`, `resourceOrn` and `principalOrn`, " +
					"for example `name sw \"Sales\"`. Omit it to list every collection.",
				Optional: true,
			},
			"include_counts": schema.BoolAttribute{
				MarkdownDescription: "Return `counts` for each collection. Defaults to `false`.",
				Optional:            true,
			},
			// A list of plain objects rather than a ListNestedAttribute: the provider is served over
			// protocol v5 (tf6to5server), which rejects nested attributes. Objects still read like
			// attributes (data.okta_collections.x.collections[0].counts.resource_count) and work in
			// for expressions, which blocks would not.
			"collections": schema.ListAttribute{
				MarkdownDescription: "The collections, in the order the API returns them. Each element has `id`, `name`, " +
					"`description`, `orn`, `created`, `created_by`, `last_updated` and `last_updated_by`, plus `counts` " +
					"(`resource_count`, `principal_assignment_count`; set when `include_counts` is `true`), " +
					"`resource_relationship` (`resource_orn`, `added_to_collection_date`; set when `filter` uses `resourceOrn`) " +
					"and `principal_assignment` (`principal_orn`, `actor`, `assignment_type`, `expiration_time`; set when " +
					"`filter` uses `principalOrn`). Times are RFC 3339.",
				ElementType: types.ObjectType{AttrTypes: collectionsItemAttrTypes},
				Computed:    true,
			},
		},
	}
}

func (d *collectionsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var state collectionsDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	client := d.Config.OktaGovernanceClient.OktaGovernanceSDKClient()
	listReq := client.CollectionsV2API.ListCollectionsV2(ctx).Limit(collectionsPageSize)
	if !state.Filter.IsNull() && state.Filter.ValueString() != "" {
		listReq = listReq.Filter(state.Filter.ValueString())
	}
	if state.IncludeCounts.ValueBool() {
		listReq = listReq.Include([]string{"counts"})
	}

	items := []attr.Value{}
	// Follow _links.next.href until the last page; its `after` query param is the cursor.
	for {
		page, _, err := listReq.Execute()
		if err != nil {
			resp.Diagnostics.AddError("Error listing collections", err.Error())
			return
		}
		for _, c := range page.GetData() {
			obj, diags := collectionsItemValue(ctx, c)
			resp.Diagnostics.Append(diags...)
			if resp.Diagnostics.HasError() {
				return
			}
			items = append(items, obj)
		}
		after := collectionsNextCursor(page)
		if after == "" {
			break
		}
		listReq = listReq.After(after)
	}

	list, diags := types.ListValue(types.ObjectType{AttrTypes: collectionsItemAttrTypes}, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	state.ID = types.StringValue("okta_collections")
	state.Collections = list
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// collectionsNextCursor returns the `after` cursor of the next page, or "" on the last page.
func collectionsNextCursor(page *governance.CollectionsListV2) string {
	links, ok := page.GetLinksOk()
	if !ok || links == nil {
		return ""
	}
	next, ok := links.GetNextOk()
	if !ok || next == nil {
		return ""
	}
	u, err := url.Parse(next.GetHref())
	if err != nil {
		return ""
	}
	return u.Query().Get("after")
}

func collectionsItemValue(ctx context.Context, c governance.CollectionFullWithFilterContextV2) (attr.Value, diag.Diagnostics) {
	var diags diag.Diagnostics

	counts := types.ObjectNull(collectionsCountsAttrTypes)
	if v, ok := c.GetCountsOk(); ok && v != nil {
		obj, d := types.ObjectValue(collectionsCountsAttrTypes, map[string]attr.Value{
			"resource_count":             types.Int64Value(int64(v.GetResourceCount())),
			"principal_assignment_count": types.Int64Value(int64(v.GetPrincipalAssignmentCount())),
		})
		diags.Append(d...)
		counts = obj
	}

	resourceRel := types.ObjectNull(collectionsResourceRelationshipAttrTypes)
	if v, ok := c.GetResourceRelationshipOk(); ok && v != nil {
		obj, d := types.ObjectValue(collectionsResourceRelationshipAttrTypes, map[string]attr.Value{
			"resource_orn":             optionalStringPtr(v.ResourceOrn),
			"added_to_collection_date": optionalTime(v.AddedToCollectionDate),
		})
		diags.Append(d...)
		resourceRel = obj
	}

	principalAssign := types.ObjectNull(collectionsPrincipalAssignmentAttrTypes)
	if v, ok := c.GetPrincipalAssignmentOk(); ok && v != nil {
		obj, d := types.ObjectValue(collectionsPrincipalAssignmentAttrTypes, map[string]attr.Value{
			"principal_orn":   optionalStringPtr(v.PrincipalOrn),
			"actor":           optionalStringPtr(v.Actor),
			"assignment_type": optionalStringPtr(v.AssignmentType),
			"expiration_time": optionalTime(v.ExpirationTime.Get()),
		})
		diags.Append(d...)
		principalAssign = obj
	}

	obj, d := types.ObjectValueFrom(ctx, collectionsItemAttrTypes, collectionsItemModel{
		ID:                   types.StringValue(c.GetId()),
		Name:                 types.StringValue(c.GetName()),
		Description:          optionalStringPtr(c.Description),
		Orn:                  types.StringValue(c.GetOrn()),
		Created:              types.StringValue(c.GetCreated().Format(time.RFC3339)),
		CreatedBy:            types.StringValue(c.GetCreatedBy()),
		LastUpdated:          types.StringValue(c.GetLastUpdated().Format(time.RFC3339)),
		LastUpdatedBy:        types.StringValue(c.GetLastUpdatedBy()),
		Counts:               counts,
		ResourceRelationship: resourceRel,
		PrincipalAssignment:  principalAssign,
	})
	diags.Append(d...)
	return obj, diags
}

func optionalStringPtr(v *string) types.String {
	if v == nil {
		return types.StringNull()
	}
	return types.StringValue(*v)
}

func optionalTime(v *time.Time) types.String {
	if v == nil || v.IsZero() {
		return types.StringNull()
	}
	return types.StringValue(v.Format(time.RFC3339))
}
