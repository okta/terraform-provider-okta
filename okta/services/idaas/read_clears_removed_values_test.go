package idaas

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/hashicorp/go-hclog"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/okta/terraform-provider-okta/okta/api"
	"github.com/okta/terraform-provider-okta/okta/config"
	"github.com/stretchr/testify/require"
)

// staticTransport answers GET requests from a path → JSON body map.
type staticTransport struct {
	bodies map[string]string
}

func (s *staticTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	body, ok := s.bodies[r.URL.Path]
	if r.Method != http.MethodGet || !ok {
		return nil, fmt.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
	}
	header := make(http.Header)
	header.Set("Content-Type", "application/json")
	return &http.Response{StatusCode: 200, Status: "200 OK", Header: header, Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
}

func staticConfig(t *testing.T, s *staticTransport) *config.Config {
	t.Helper()
	// Explicit fake credentials; no environment-derived provider configuration.
	// The org is treated as OIE without querying /.well-known/okta-organization.
	c := &config.Config{Logger: hclog.NewNullLogger(), QueriedWellKnown: true}
	client, err := api.NewOktaIDaaSAPIClient(&api.OktaAPIConfig{OrgName: "example", Domain: "okta.com", ApiToken: "test-only", Logger: hclog.NewNullLogger(), AppReads: &c.AppReads})
	require.NoError(t, err)
	c.SetIdaasAPIClient(client)
	client.OktaSDKClientV2().GetConfig().HttpClient.Transport = s
	client.OktaSDKClientV6().GetConfig().HTTPClient.Transport = s
	return c
}

func TestAppSignOnPolicyRuleReadClearsRemovedCustomExpression(t *testing.T) {
	const path = "/api/v1/policies/pol1/rules/rule1"
	s := &staticTransport{bodies: map[string]string{
		path: `{"id":"rule1","name":"Example rule","type":"ACCESS_POLICY","status":"ACTIVE","priority":0,
			"conditions":{"network":{"connection":"ANYWHERE"},"elCondition":{"condition":"accessRequest.operation=='recover'"}},
			"actions":{"appSignOn":{"access":"ALLOW"}}}`,
	}}
	c := staticConfig(t, s)
	r := resourceAppSignOnPolicyRule()
	d := r.Data(&terraform.InstanceState{ID: "rule1", Attributes: map[string]string{"policy_id": "pol1"}})

	require.False(t, resourceAppSignOnPolicyRuleRead(t.Context(), d, c).HasError())
	require.Equal(t, "accessRequest.operation=='recover'", d.Get("custom_expression"))

	// The expression is removed in Okta: the rule comes back without elCondition.
	s.bodies[path] = `{"id":"rule1","name":"Example rule","type":"ACCESS_POLICY","status":"ACTIVE","priority":0,
		"conditions":{"network":{"connection":"ANYWHERE"}},
		"actions":{"appSignOn":{"access":"ALLOW"}}}`
	require.False(t, resourceAppSignOnPolicyRuleRead(t.Context(), d, c).HasError())
	require.Equal(t, "", d.Get("custom_expression"))
}

func TestPolicyPasswordReadClearsRemovedExcludedAttributes(t *testing.T) {
	const path = "/api/v1/policies/pwd1"
	policy := func(excluded string) string {
		return `{"id":"pwd1","name":"Default Policy","type":"PASSWORD","status":"ACTIVE","priority":1,"system":true,
			"settings":{"password":{"complexity":{"minLength":8,"excludeUsername":true,"excludeAttributes":[` + excluded + `]}}}}`
	}
	for name, read := range map[string]func(*testing.T, *config.Config, *terraform.InstanceState) map[string]interface{}{
		"okta_policy_password_default": func(t *testing.T, c *config.Config, st *terraform.InstanceState) map[string]interface{} {
			d := resourcePolicyPasswordDefault().Data(st)
			require.False(t, resourcePolicyPasswordDefaultRead(t.Context(), d, c).HasError())
			return map[string]interface{}{"first": d.Get("password_exclude_first_name"), "last": d.Get("password_exclude_last_name"), "state": d.State()}
		},
		"okta_policy_password": func(t *testing.T, c *config.Config, st *terraform.InstanceState) map[string]interface{} {
			d := resourcePolicyPassword().Data(st)
			require.False(t, resourcePolicyPasswordRead(t.Context(), d, c).HasError())
			return map[string]interface{}{"first": d.Get("password_exclude_first_name"), "last": d.Get("password_exclude_last_name"), "state": d.State()}
		},
	} {
		t.Run(name, func(t *testing.T) {
			s := &staticTransport{bodies: map[string]string{path: policy(`"firstName","lastName"`)}}
			c := staticConfig(t, s)

			got := read(t, c, &terraform.InstanceState{ID: "pwd1", Attributes: map[string]string{}})
			require.Equal(t, true, got["first"])
			require.Equal(t, true, got["last"])

			// Both exclusions are removed in Okta.
			s.bodies[path] = policy("")
			got = read(t, c, got["state"].(*terraform.InstanceState))
			require.Equal(t, false, got["first"])
			require.Equal(t, false, got["last"])
		})
	}
}
