package utils

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
)

// The CreateOnly* plan modifiers mark an attribute that is sent only when the resource is
// created: the API has no way to change it afterwards (it is managed elsewhere, e.g. a role's
// permissions by okta_iam_roles_permission). Terraform core rejects a plan that differs from a
// configured value, so a provider cannot ignore a later change itself. Instead the modifier warns
// at plan time that the change will not reach Okta and points at lifecycle ignore_changes.
// Generated code attaches these through the codegen `create_only` property override.

const createOnlySummary = "Change to create-only attribute is not applied"

func createOnlyWarn(p path.Path, state tfsdk.State, stateValue, planValue attr.Value, diags *diag.Diagnostics) {
	// Create (no prior state), destroy (no plan), or nothing known to compare yet.
	if state.Raw.IsNull() || planValue.IsUnknown() || planValue.IsNull() {
		return
	}
	if planValue.Equal(stateValue) {
		return
	}
	diags.AddAttributeWarning(p, createOnlySummary, fmt.Sprintf(
		"%s is only sent to Okta when the resource is created. This change updates Terraform state "+
			"only; it is not applied to the existing object. Manage the value with its dedicated "+
			"resource instead, and add %q to lifecycle { ignore_changes } to silence this warning.",
		p, p))
}

type createOnlyModifier struct{}

func (createOnlyModifier) Description(context.Context) string {
	return "Sent only on create; later changes are not applied and produce a plan warning."
}

func (m createOnlyModifier) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (createOnlyModifier) PlanModifyString(_ context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	createOnlyWarn(req.Path, req.State, req.StateValue, req.PlanValue, &resp.Diagnostics)
}

func (createOnlyModifier) PlanModifyBool(_ context.Context, req planmodifier.BoolRequest, resp *planmodifier.BoolResponse) {
	createOnlyWarn(req.Path, req.State, req.StateValue, req.PlanValue, &resp.Diagnostics)
}

func (createOnlyModifier) PlanModifyInt64(_ context.Context, req planmodifier.Int64Request, resp *planmodifier.Int64Response) {
	createOnlyWarn(req.Path, req.State, req.StateValue, req.PlanValue, &resp.Diagnostics)
}

func (createOnlyModifier) PlanModifyList(_ context.Context, req planmodifier.ListRequest, resp *planmodifier.ListResponse) {
	createOnlyWarn(req.Path, req.State, req.StateValue, req.PlanValue, &resp.Diagnostics)
}

func (createOnlyModifier) PlanModifySet(_ context.Context, req planmodifier.SetRequest, resp *planmodifier.SetResponse) {
	createOnlyWarn(req.Path, req.State, req.StateValue, req.PlanValue, &resp.Diagnostics)
}

func (createOnlyModifier) PlanModifyMap(_ context.Context, req planmodifier.MapRequest, resp *planmodifier.MapResponse) {
	createOnlyWarn(req.Path, req.State, req.StateValue, req.PlanValue, &resp.Diagnostics)
}

func CreateOnlyString() planmodifier.String { return createOnlyModifier{} }
func CreateOnlyBool() planmodifier.Bool     { return createOnlyModifier{} }
func CreateOnlyInt64() planmodifier.Int64   { return createOnlyModifier{} }
func CreateOnlyList() planmodifier.List     { return createOnlyModifier{} }
func CreateOnlySet() planmodifier.Set       { return createOnlyModifier{} }
func CreateOnlyMap() planmodifier.Map       { return createOnlyModifier{} }
