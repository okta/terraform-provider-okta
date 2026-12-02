package okta4aa

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	okta4aa "github.com/okta/okta-for-ai-agents-golang/okta4aa"

	"github.com/okta/terraform-provider-okta/okta/config"
)

// nullObject returns a tftypes object value of the given type with every attribute null.
func nullObject(typ tftypes.Object) map[string]tftypes.Value {
	attrs := map[string]tftypes.Value{}
	for name, t := range typ.AttributeTypes {
		attrs[name] = tftypes.NewValue(t, nil)
	}
	return attrs
}

// Create must send resource.app_instance.orn. It used to send an empty app instance
// ({"orn":""}), which the API needs to resolve SERVICE_ACCOUNT and API_SERVER resources.
func TestConnectionCreate_SendsAppInstanceOrn(t *testing.T) {
	const (
		connID      = "mcn1"
		agentID     = "wlp1"
		appOrn      = "orn:okta:idp:00o1:apps:oidc_client:0oa1"
		resourceOrn = "orn:okta:pam:00o1:apps:oidc_client:0oa1:service_accounts:sa-1"
	)
	connection := `{"id":"` + connID + `","orn":"orn:okta:idp:00o1:connections:` + connID + `","status":"ACTIVE",
		"actor":{"wlpId":"` + agentID + `","wlpType":"AI_AGENT","displayName":"agent"},
		"protocol":{"protocolType":"STS"},
		"resource":{"resourceType":"SERVICE_ACCOUNT","orn":"` + resourceOrn + `","displayName":"sa",
			"appInstance":{"orn":"` + appOrn + `","displayName":"app"}},
		"resourceIdentifier":"` + resourceOrn + `"}`

	var (
		mu         sync.Mutex
		createBody map[string]any
	)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/connections"):
			b, _ := io.ReadAll(r.Body)
			mu.Lock()
			_ = json.Unmarshal(b, &createBody)
			mu.Unlock()
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(connection))
		case strings.HasSuffix(r.URL.Path, "/lifecycle/activate"):
			w.WriteHeader(http.StatusNoContent)
		default:
			_, _ = w.Write([]byte(connection))
		}
	}))
	defer server.Close()

	sdkCfg, err := okta4aa.NewConfiguration(
		okta4aa.WithOrgUrl(server.URL),
		okta4aa.WithToken("test-token"),
		okta4aa.WithTestingDisableHttpsCheck(true),
		okta4aa.WithRateLimitMaxRetries(0),
	)
	if err != nil {
		t.Fatal(err)
	}
	sdkCfg.Host = strings.TrimPrefix(server.URL, "http://")
	sdkCfg.Scheme = "http"
	sdkCfg.Okta.Client.AuthorizationMode = "SSWS"
	cfg := &config.Config{}
	cfg.SetOkta4AI(stubOkta4AIClient{okta4aa.NewAPIClient(sdkCfg)})

	r := &connectionResource{Config: cfg}
	ctx := context.Background()
	var schemaResp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)
	sch := schemaResp.Schema
	objType := sch.Type().TerraformType(ctx).(tftypes.Object)

	unknown := func(typ tftypes.Type) tftypes.Value { return tftypes.NewValue(typ, tftypes.UnknownValue) }

	attrs := nullObject(objType)
	for _, name := range []string{"id", "orn", "status", "resource_identifier"} {
		attrs[name] = unknown(objType.AttributeTypes[name])
	}

	actorType := objType.AttributeTypes["actor"].(tftypes.Object)
	actor := nullObject(actorType)
	actor["wlp_id"] = tftypes.NewValue(tftypes.String, agentID)
	actor["display_name"] = unknown(tftypes.String)
	actor["wlp_type"] = unknown(tftypes.String)
	attrs["actor"] = tftypes.NewValue(actorType, actor)

	protocolType := objType.AttributeTypes["protocol"].(tftypes.Object)
	protocol := nullObject(protocolType)
	protocol["protocol_type"] = tftypes.NewValue(tftypes.String, "STS")
	attrs["protocol"] = tftypes.NewValue(protocolType, protocol)

	resourceType := objType.AttributeTypes["resource"].(tftypes.Object)
	res := nullObject(resourceType)
	res["resource_type"] = tftypes.NewValue(tftypes.String, "SERVICE_ACCOUNT")
	res["orn"] = tftypes.NewValue(tftypes.String, resourceOrn)
	for _, name := range []string{"description", "display_name", "location"} {
		res[name] = unknown(tftypes.String)
	}
	appType := resourceType.AttributeTypes["app_instance"].(tftypes.Object)
	app := nullObject(appType)
	app["orn"] = tftypes.NewValue(tftypes.String, appOrn)
	app["display_name"] = unknown(tftypes.String)
	app["logo"] = unknown(tftypes.String)
	res["app_instance"] = tftypes.NewValue(appType, app)
	attrs["resource"] = tftypes.NewValue(resourceType, res)

	plan := tfsdk.Plan{Schema: sch, Raw: tftypes.NewValue(objType, attrs)}
	resp := &resource.CreateResponse{State: tfsdk.State{Schema: sch, Raw: tftypes.NewValue(objType, nil)}}
	r.Create(ctx, resource.CreateRequest{Plan: plan}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("create failed: %v", resp.Diagnostics)
	}

	mu.Lock()
	defer mu.Unlock()
	if createBody == nil {
		t.Fatal("create request was not sent")
	}
	resBody, _ := createBody["resource"].(map[string]any)
	appBody, _ := resBody["appInstance"].(map[string]any)
	if got := appBody["orn"]; got != appOrn {
		t.Fatalf("create request resource.appInstance.orn = %#v, want %q (body: %v)", got, appOrn, createBody)
	}
	if got := resBody["orn"]; got != resourceOrn {
		t.Fatalf("create request resource.orn = %#v, want %q", got, resourceOrn)
	}
}
