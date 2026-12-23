package utils

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestCreateOnlyList(t *testing.T) {
	objType := tftypes.Object{AttributeTypes: map[string]tftypes.Type{"permissions": tftypes.List{ElementType: tftypes.String}}}
	existing := tfsdk.State{Raw: tftypes.NewValue(objType, map[string]tftypes.Value{
		"permissions": tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, nil),
	})}
	creating := tfsdk.State{Raw: tftypes.NewValue(objType, nil)}
	list := func(v ...string) types.List {
		l, _ := types.ListValueFrom(context.Background(), types.StringType, v)
		return l
	}

	tests := []struct {
		name        string
		state       tfsdk.State
		stateValue  types.List
		planValue   types.List
		wantWarning bool
	}{
		{"create", creating, types.ListNull(types.StringType), list("a"), false},
		{"unchanged", existing, list("a"), list("a"), false},
		{"changed", existing, list("a"), list("a", "b"), true},
		{"after import (state null)", existing, types.ListNull(types.StringType), list("a"), true},
		{"unknown plan", existing, list("a"), types.ListUnknown(types.StringType), false},
		{"destroy", existing, list("a"), types.ListNull(types.StringType), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := planmodifier.ListRequest{Path: path.Root("permissions"), State: tt.state, StateValue: tt.stateValue, PlanValue: tt.planValue}
			resp := &planmodifier.ListResponse{PlanValue: tt.planValue}
			CreateOnlyList().PlanModifyList(context.Background(), req, resp)
			if got := resp.Diagnostics.WarningsCount() > 0; got != tt.wantWarning {
				t.Fatalf("warning = %v, want %v (%v)", got, tt.wantWarning, resp.Diagnostics)
			}
			if resp.Diagnostics.HasError() {
				t.Fatalf("unexpected error: %v", resp.Diagnostics)
			}
			if !resp.PlanValue.Equal(tt.planValue) {
				t.Fatalf("plan value changed: %v", resp.PlanValue)
			}
		})
	}
}
