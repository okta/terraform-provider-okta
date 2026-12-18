package idaas

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/hashicorp/go-hclog"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	fwdiag "github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	v5okta "github.com/okta/okta-sdk-golang/v5/okta"
	"github.com/okta/terraform-provider-okta/okta/api"
	"github.com/okta/terraform-provider-okta/okta/config"
	"github.com/okta/terraform-provider-okta/sdk"
	"github.com/stretchr/testify/require"
)

const droppedMessage = "connection reset by peer"

// droppingTransport fails the requests matching method and suffix before any
// HTTP response is received, and answers all the others successfully.
type droppingTransport struct {
	method string
	suffix string
}

func (t droppingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.Method == t.method && strings.HasSuffix(req.URL.Path, t.suffix) {
		return nil, errors.New(droppedMessage)
	}
	status, body := http.StatusOK, `{"id":"ra1"}`
	if strings.Contains(req.URL.Path, "/lifecycle/") {
		status, body = http.StatusNoContent, ""
	}
	return &http.Response{
		StatusCode: status,
		Status:     http.StatusText(status),
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(body)),
		Request:    req,
	}, nil
}

type droppingClient struct {
	api.OktaIDaaSClient
	v5         *v5okta.APIClient
	supplement *sdk.APISupplement
}

func (c droppingClient) OktaSDKClientV5() *v5okta.APIClient { return c.v5 }

func (c droppingClient) OktaSDKSupplementClient() *sdk.APISupplement { return c.supplement }

func newDroppingConfig(t *testing.T, transport droppingTransport) *config.Config {
	httpClient := &http.Client{Transport: transport}
	v5Config, err := v5okta.NewConfiguration(
		v5okta.WithOrgUrl("https://example.okta.com"),
		v5okta.WithToken("token"),
		v5okta.WithCache(false),
		v5okta.WithHttpClientPtr(httpClient),
	)
	require.NoError(t, err)
	_, v2Client, err := sdk.NewClient(context.Background(),
		sdk.WithOrgUrl("https://example.okta.com"),
		sdk.WithToken("token"),
		sdk.WithCache(false),
	)
	require.NoError(t, err)
	executor := v2Client.CloneRequestExecutor()
	executor.SetHTTPTransport(transport)
	return &config.Config{
		Logger: hclog.NewNullLogger(),
		OktaIDaaSClient: droppingClient{
			v5:         v5okta.NewAPIClient(v5Config),
			supplement: &sdk.APISupplement{RequestExecutor: executor},
		},
	}
}

func fwDiagText(diags fwdiag.Diagnostics) string {
	var b strings.Builder
	for _, d := range diags {
		b.WriteString(d.Summary() + " " + d.Detail() + "\n")
	}
	return b.String()
}

func behaviorData(t *testing.T, status string) *schema.ResourceData {
	d := schema.TestResourceDataRaw(t, resourceBehavior().Schema, map[string]interface{}{
		"name":     "example",
		"type":     behaviorVelocity,
		"velocity": 10,
		"status":   status,
	})
	d.SetId("b1")
	return d
}

func runRealmDataSource(ctx context.Context, t *testing.T, meta *config.Config, model realmModel) string {
	ds := &realmDataSource{config: meta}
	var s datasource.SchemaResponse
	ds.Schema(ctx, datasource.SchemaRequest{}, &s)
	null := tftypes.NewValue(s.Schema.Type().TerraformType(ctx), nil)
	state := tfsdk.State{Schema: s.Schema, Raw: null}
	require.False(t, state.Set(ctx, &model).HasError())
	resp := &datasource.ReadResponse{State: tfsdk.State{Schema: s.Schema, Raw: null}}
	ds.Read(ctx, datasource.ReadRequest{Config: tfsdk.Config{Schema: s.Schema, Raw: state.Raw}}, resp)
	return fwDiagText(resp.Diagnostics)
}

func runRealmAssignment(ctx context.Context, t *testing.T, meta *config.Config, operation string) string {
	r := &realmAssignmentResource{config: meta}
	var s resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &s)
	null := tftypes.NewValue(s.Schema.Type().TerraformType(ctx), nil)
	state := tfsdk.State{Schema: s.Schema, Raw: null}
	require.False(t, state.Set(ctx, &realmAssignmentModel{
		ID:     types.StringValue("ra1"),
		Name:   types.StringValue("example"),
		Status: types.StringValue(StatusActive),
	}).HasError())
	plan := tfsdk.Plan{Schema: s.Schema, Raw: state.Raw}
	empty := tfsdk.State{Schema: s.Schema, Raw: null}
	switch operation {
	case "create":
		resp := &resource.CreateResponse{State: empty}
		r.Create(ctx, resource.CreateRequest{Plan: plan}, resp)
		return fwDiagText(resp.Diagnostics)
	case "update":
		resp := &resource.UpdateResponse{State: empty}
		r.Update(ctx, resource.UpdateRequest{Plan: plan, State: state}, resp)
		return fwDiagText(resp.Diagnostics)
	default:
		resp := &resource.DeleteResponse{State: state}
		r.Delete(ctx, resource.DeleteRequest{State: state}, resp)
		return fwDiagText(resp.Diagnostics)
	}
}

func TestDroppedConnectionReturnsError(t *testing.T) {
	ctx := context.Background()
	assignment := func(operation string) func(*testing.T, *config.Config) string {
		return func(t *testing.T, meta *config.Config) string {
			return runRealmAssignment(ctx, t, meta, operation)
		}
	}
	cases := []struct {
		name   string
		method string
		suffix string
		run    func(*testing.T, *config.Config) string
	}{
		{"behavior create", http.MethodPost, "/behaviors", func(t *testing.T, meta *config.Config) string {
			return fmt.Sprint(resourceBehaviorCreate(ctx, behaviorData(t, StatusActive), meta))
		}},
		{"behavior read", http.MethodGet, "/b1", func(t *testing.T, meta *config.Config) string {
			return fmt.Sprint(resourceBehaviorRead(ctx, behaviorData(t, StatusActive), meta))
		}},
		{"behavior update", http.MethodPut, "/b1", func(t *testing.T, meta *config.Config) string {
			return fmt.Sprint(resourceBehaviorUpdate(ctx, behaviorData(t, StatusActive), meta))
		}},
		{"behavior activate", http.MethodPost, "/activate", func(t *testing.T, meta *config.Config) string {
			return fmt.Sprint(handleBehaviorLifecycle(ctx, behaviorData(t, StatusActive), meta))
		}},
		{"behavior deactivate", http.MethodPost, "/deactivate", func(t *testing.T, meta *config.Config) string {
			return fmt.Sprint(handleBehaviorLifecycle(ctx, behaviorData(t, "INACTIVE"), meta))
		}},
		{"behaviors list", http.MethodGet, "/behaviors", func(t *testing.T, meta *config.Config) string {
			_, err := getBehaviorRules(ctx, meta)
			return fmt.Sprint(err)
		}},
		{"totp factor delete", http.MethodDelete, "/ra1", func(t *testing.T, meta *config.Config) string {
			d := schema.TestResourceDataRaw(t, resourceFactorTOTP().Schema, map[string]interface{}{"name": "example"})
			d.SetId("ra1")
			return fmt.Sprint(resourceFactorTOTPDelete(ctx, d, meta))
		}},
		{"realm data source by id", http.MethodGet, "/ra1", func(t *testing.T, meta *config.Config) string {
			return runRealmDataSource(ctx, t, meta, realmModel{ID: types.StringValue("ra1")})
		}},
		{"realm assignment create", http.MethodPost, "/realm-assignments", assignment("create")},
		{"realm assignment create then activate", http.MethodPost, "/activate", assignment("create")},
		{"realm assignment update deactivate", http.MethodPost, "/deactivate", assignment("update")},
		{"realm assignment update replace", http.MethodPut, "/ra1", assignment("update")},
		{"realm assignment update then activate", http.MethodPost, "/activate", assignment("update")},
		{"realm assignment delete deactivate", http.MethodPost, "/deactivate", assignment("delete")},
		{"realm assignment delete", http.MethodDelete, "/ra1", assignment("delete")},
		// Last: this read runs in a retry goroutine, where a panic ends the process.
		{"realm data source by name", http.MethodGet, "/realms", func(t *testing.T, meta *config.Config) string {
			return runRealmDataSource(ctx, t, meta, realmModel{Name: types.StringValue("example")})
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("panic: %v", r)
				}
			}()
			meta := newDroppingConfig(t, droppingTransport{method: tc.method, suffix: tc.suffix})
			require.Contains(t, tc.run(t, meta), droppedMessage)
		})
	}
}
