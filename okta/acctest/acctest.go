package acctest

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-mux/tf5muxserver"
	"github.com/hashicorp/terraform-plugin-mux/tf5to6server"
	"github.com/hashicorp/terraform-plugin-mux/tf6muxserver"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	schema_sdk "github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	okta4AI "github.com/okta/okta-for-ai-agents-sdk-golang/okta4aa"
	"github.com/okta/okta-governance-sdk-golang/v2/governance"
	v4SdkOkta "github.com/okta/okta-sdk-golang/v4/okta"
	v5SdkOkta "github.com/okta/okta-sdk-golang/v5/okta"
	v6SdkOkta "github.com/okta/okta-sdk-golang/v6/okta"
	v7SdkOkta "github.com/okta/okta-sdk-golang/v7/okta"
	v8SdkOkta "github.com/okta/okta-sdk-golang/v8/okta"
	v9SdkOkta "github.com/okta/okta-sdk-golang/v9/okta"
	"github.com/okta/terraform-provider-okta/okta/api"
	"github.com/okta/terraform-provider-okta/okta/config"
	"github.com/okta/terraform-provider-okta/okta/fwprovider"
	okta_provider "github.com/okta/terraform-provider-okta/okta/provider"
	oktaSdk "github.com/okta/terraform-provider-okta/sdk"
	"gopkg.in/dnaeon/go-vcr.v4/pkg/cassette"
	"gopkg.in/dnaeon/go-vcr.v4/pkg/recorder"
)

const (
	ResourcePrefixForTest = "testAcc"
	TestDomainName        = "dne-okta.com"
)

var (
	// ResourceNamePrefixForTest common resource name/lable used for sweeper
	// clean up of resources
	ResourceNamePrefixForTest = "testAcc"

	// NOTE: Our VCR set up is inspired by terraform-provider-google

	providerConfigsLock = sync.RWMutex{}
	providerConfigs     map[string]*config.Config
	vcrMgrsLock         = sync.RWMutex{}
	vcrMgrs             map[string]*vcrManager
)

func init() {
	providerConfigs = make(map[string]*config.Config)
	vcrMgrs = make(map[string]*vcrManager)
}

// OktaResourceTest is the entry to overriding the Terraform SDKs Acceptance
// Test framework before the call to resource.Test
func OktaResourceTest(t *testing.T, c resource.TestCase) {
	t.Helper()

	// plug in the VCR
	mgr := currentVCRManager(t.Name())

	if !mgr.IsVcrEnabled() {
		// live ACC / non-VCR test
		resource.Test(t, c)
		return
	}

	if !mgr.ValidMode() {
		t.Fatalf("ENV variable OKTA_VCR_TF_ACC value should be %q or %q but was %q", "play", "record", mgr.VCRModeName)
		return
	}

	// sdk client clients are set up in provider factories for test
	if mgr.IsPlaying() {
		// Skip rather than pass when the test has no cassettes of its own;
		// otherwise the play loop below runs zero times and reports PASS.
		if len(mgr.Cassettes()) == 0 {
			t.Skipf("%q test is missing VCR cassette(s) at %q, skipping test. See .github/CONTRIBUTING.md#acceptance-tests-with-vcr for more information about playing/recording cassettes.", t.Name(), path.Dir(mgr.CassettePath()))
			return
		}

		// FIXME most of the skips we get are from the "classic-00" cassettes,
		// not the "oie-00" so reverse order the cassettes
		cassettes := mgr.Cassettes()
		// for _, cassette := range cassettes {
		for i := len(cassettes) - 1; i >= 0; i-- {
			cassette := cassettes[i]
			// need to artificially set expected OKTA env vars if VCR is playing
			// VCR re-writes the name [cassette].dne-okta.com
			os.Setenv("OKTA_ORG_NAME", cassette)
			os.Setenv("OKTA_BASE_URL", TestDomainName)
			os.Setenv("OKTA_API_TOKEN", "token")
			os.Setenv("TF_VAR_hostname", fmt.Sprintf("%s.%s", cassette, TestDomainName))
			mgr.SetCurrentCassette(cassette)

			// we disable check destroy when recording/playing vcr tests
			c.CheckDestroy = nil
			fmt.Printf("=== VCR PLAY CASSETTE %q for %s\n", cassette, t.Name())

			// FIXME: Once we get fully mux'd ACC tests recording with VCR
			// revisit if we can call ParallelTest when playing.

			// FIXME: if we get a skip from one cassette the next will not run.
			// Capturing the resource.Test result in a go routine does not give
			// a means of capturing and rerunning the test.
			resource.Test(t, c)

		}
		return
	}

	if mgr.IsRecording() {
		defer closeRecorder(t, mgr)
		if mgr.AttemptedWriteIsMissingCassetteName() {
			t.Fatalf("%q test is attempting to write cassette to %q, but OKTA_VCR_CASSETTE ENV var is missing. See .github/CONTRIBUTING.md#acceptance-tests-with-vcr for more information.", t.Name(), mgr.CassettePath())
			return
		}
		if mgr.AttemptedWriteOfExistingCassette() {
			t.Skipf("%q test is attempting to write %s.yaml cassette, delete it first before attempting new write, skipping test. See .github/CONTRIBUTING.md#acceptance-tests-with-vcr for more information.", t.Name(), mgr.CassettePath())
			return
		}
		// we disable check destroy when recording/playing vcr tests
		c.CheckDestroy = nil
		resource.Test(t, c)
		return
	}
}

type vcrManager struct {
	Name                    string
	IdaasFixturesHome       string
	IdaaSCassettesPath      string
	GovernanceFixturesHome  string
	GovernanceCassettesPath string
	Okta4aaFixturesHome     string
	Okta4aaCassettesPath    string
	CurrentCassette         string
	VCRModeName             string
}

// newVCRManager Returns a vcr manager
func newVCRManager(testName string) *vcrManager {
	dir, _ := os.Getwd()
	idaasVcrFixturesHome := path.Join(dir, "../../../test/fixtures/vcr/idaas")
	idaasCassettesPath := path.Join(idaasVcrFixturesHome, testName)
	governanceVcrFixturesHome := path.Join(dir, "../../../test/fixtures/vcr/governance")
	governanceCassettesPath := path.Join(governanceVcrFixturesHome, testName)
	okta4aaVcrFixturesHome := path.Join(dir, "../../../test/fixtures/vcr/okta4aa")
	okta4aaCassettesPath := path.Join(okta4aaVcrFixturesHome, testName)

	return &vcrManager{
		Name:                    testName,
		IdaasFixturesHome:       idaasVcrFixturesHome,
		IdaaSCassettesPath:      idaasCassettesPath,
		GovernanceFixturesHome:  governanceVcrFixturesHome,
		GovernanceCassettesPath: governanceCassettesPath,
		Okta4aaFixturesHome:     okta4aaVcrFixturesHome,
		Okta4aaCassettesPath:    okta4aaCassettesPath,
		CurrentCassette:         os.Getenv("OKTA_VCR_CASSETTE"),
		VCRModeName:             os.Getenv("OKTA_VCR_TF_ACC"),
	}
}

func providerConfig(mgr *vcrManager) (*config.Config, bool) {
	c, ok := providerConfigs[mgr.TestAndCassetteNameKey()]
	return c, ok
}

// vcrCachedConfig V2 We need to hijack the provider's ConfigureContextFunc as
// it is called many times during an operation which has the side effect of
// resetting config values such as the http client that okta-sdk-golang
// utilizes. Instead, we want to create one dedicated VCR http transport for
// each test. The dedicated transport holds the API calls made specific to that
// test.
func vcrCachedConfigV2(ctx context.Context, d *schema_sdk.ResourceData, configureFunc schema_sdk.ConfigureContextFunc, mgr *vcrManager) (*config.Config, diag.Diagnostics) {
	providerConfigsLock.RLock()
	v, ok := providerConfig(mgr)
	providerConfigsLock.RUnlock()
	if ok {
		// config is cached, proceed
		return v, nil
	}

	c, diags := configureFunc(ctx, d)
	if diags.HasError() {
		return nil, diags
	}

	cfg := c.(*config.Config)
	cfg.SetTimeOperations(config.NewTestTimeOperations())

	idaasTestClient := NewVcrIDaaSClient(d)
	cfg.SetIdaasAPIClient(idaasTestClient)

	// The IDaaS and governance clients share one recorder so that a test using
	// both (e.g. creating an okta_user for a governance resource) records every
	// interaction into the same cassette. Separate recorders writing to one
	// cassette path clobber each other, and only one of them gets stopped/saved.
	rec, err := newVCRRecorder(mgr, idaasTestClient.Transport())
	if err != nil {
		return nil, diag.FromErr(err)
	}
	rt := http.RoundTripper(rec)
	idaasTestClient.SetTransport(rt)

	governanceTestClient := NewVcrGovernanceClient(d)
	cfg.SetGovernanceAPIClient(governanceTestClient)
	governanceTestClient.SetTransport(rt)

	// okta4aa tests also call the Okta4AI SDK client, which has its own HTTP client: route it
	// through the same recorder, so its interactions land in the same cassette and are saved when
	// closeRecorder stops the (shared) recorder.
	if mgr.IsOkta4aa() {
		okta4aiTestClient := NewVcrOkta4AIClient(d)
		if okta4aiTestClient == nil {
			return nil, diag.Errorf("failed to create VCR Okta4AI client")
		}
		cfg.SetOkta4AI(okta4aiTestClient)
		okta4aiTestClient.SetTransport(rt)
	}

	providerConfigsLock.Lock()
	providerConfigs[mgr.TestAndCassetteNameKey()] = cfg
	providerConfigsLock.Unlock()
	return cfg, nil
}

func newVCRRecorder(mgr *vcrManager, transport http.RoundTripper) (rec *recorder.Recorder, err error) {
	// Defines how VCR will match requests to responses.

	vcrOpts := []recorder.Option{
		recorder.WithMatcher(vcrMatcher()),
		// Scrub org hostnames only when the cassette is written. As an
		// AfterCaptureHook the scrubbed response was also returned to the
		// provider while recording, so URLs the API returns (resource set
		// resources, binding members) no longer matched the real hostname in
		// the config and the post-apply plan was never empty.
		recorder.WithHook(vcrHook(mgr), recorder.BeforeSaveHook),
		recorder.WithHook(vcrRedactClientSecretsHook(), recorder.BeforeSaveHook),
		recorder.WithMode(mgr.VCRMode()),
		recorder.WithSkipRequestLatency(true),
		recorder.WithRealTransport(transport),
	}
	rec, err = recorder.New(mgr.CassettePath(), vcrOpts...)

	return
}

// closeRecorder closes the VCR recorder to save the cassette file
func closeRecorder(t *testing.T, vcr *vcrManager) {
	providerConfigsLock.RLock()
	config, ok := providerConfigs[vcr.TestAndCassetteNameKey()]
	providerConfigsLock.RUnlock()
	if ok {
		// don't record failing test runs (unless explicitly allowed for error response testing)
		if !t.Failed() || os.Getenv("OKTA_VCR_RECORD_FAILURES") == "true" {
			// If a test succeeds, write new seed/yaml to files. Both clients
			// share one recorder (see vcrCachedConfigV2), so stopping it once
			// saves every interaction.
			rt := config.OktaIDaaSClient.(HttpClientHelper).Transport()
			if err := rt.(*recorder.Recorder).Stop(); err != nil {
				t.Error(err)
			}
			fmt.Printf("=== VCR WROTE CASSETTE %s.yaml\n", vcr.CassettePath())
		}
		// Clean up test config
		providerConfigsLock.Lock()
		delete(providerConfigs, t.Name())
		providerConfigsLock.Unlock()
	}
}

func (m *vcrManager) SetCurrentCassette(name string) {
	m.CurrentCassette = name
}

// TestAndCassetteNameKey is intended to be used as the key for configs that
// utilized for each test cassette.
func (m *vcrManager) TestAndCassetteNameKey() string {
	return fmt.Sprintf("%s-%s", m.Name, m.CurrentCassette)
}

// IsVcrEnabled test is considered to be in VCR mode if ENV var OKTA_VCR_TF_ACC
// is not empty. Valid values are "record" for recording VCR cassettes (test
// runs), and "play" for playing all cassettes of a test.
func (m *vcrManager) IsVcrEnabled() bool {
	return m.IsPlaying() || m.IsRecording()
}

// ValidMode Is this a valid vcr mode given vcr is enabled?
func (m *vcrManager) ValidMode() bool {
	return m.VCRModeName == "play" || m.VCRModeName == "record"
}

// CassettePath the path to what would be the current cassette.
func (m *vcrManager) CassettePath() string {
	if m.isGovernanceTest() {
		return path.Join(m.GovernanceCassettesPath, m.CurrentCassette)
	}
	if m.IsOkta4aa() {
		return path.Join(m.Okta4aaCassettesPath, m.CurrentCassette)
	}
	return path.Join(m.IdaaSCassettesPath, m.CurrentCassette)
}

// IsOkta4aa the test is running from the okta4aa service package, whose
// cassettes live in test/fixtures/vcr/okta4aa.
func (m *vcrManager) IsOkta4aa() bool {
	wd, _ := os.Getwd()
	return strings.Contains(strings.ToLower(wd), "okta4aa")
}

// isGovernanceTest reports whether the test is running from the governance
// service package, whose cassettes are stored under the governance fixtures.
func (m *vcrManager) isGovernanceTest() bool {
	wd, _ := os.Getwd()
	return strings.Contains(strings.ToLower(wd), "governance")
}

// AttemptedWriteOfExistingCassette given a vcr mode of record the current
// cassette file exists.
func (m *vcrManager) AttemptedWriteOfExistingCassette() bool {
	_, err := os.Stat(fmt.Sprintf("%s.yaml", m.CassettePath()))
	return m.VCRModeName == "record" && err == nil
}

// AttemptedWriteIsMissingCassetteName Tests if cassette name is present for recording
func (m *vcrManager) AttemptedWriteIsMissingCassetteName() bool {
	return m.VCRModeName == "record" && os.Getenv("OKTA_VCR_CASSETTE") == ""
}

// VCRMode the recorder.Mode value based on OKTA_VCR_TF_ACC
func (m *vcrManager) VCRMode() recorder.Mode {
	if m.VCRModeName == "record" {
		return recorder.ModeRecordOnly
	}

	return recorder.ModeReplayOnly
}

// IsPlaying VCR mode is play
func (m *vcrManager) IsPlaying() bool {
	return m.VCRModeName == "play"
}

// IsRecording VCR mode is record
func (m *vcrManager) IsRecording() bool {
	return m.VCRModeName == "record"
}

// Cassettes Slice of all cassettes for the given test.
func (m *vcrManager) Cassettes() []string {
	if os.Getenv("OKTA_VCR_CASSETTE") != "" {
		return []string{os.Getenv("OKTA_VCR_CASSETTE")}
	}

	// Read only the directory CassettePath() will load from. A test's cassettes
	// live under exactly one of idaas/, governance/ or okta4aa/, so bailing out when
	// the idaas/ directory is missing silently skipped every governance test.
	dir := m.IdaaSCassettesPath
	if m.isGovernanceTest() {
		dir = m.GovernanceCassettesPath
	} else if m.IsOkta4aa() {
		dir = m.Okta4aaCassettesPath
	}
	files, err := os.ReadDir(dir)
	if err != nil {
		return []string{}
	}
	return m.getCassettes(files, []string{})
}

func (m *vcrManager) getCassettes(files []os.DirEntry, cassettes []string) []string {
	for _, file := range files {
		if strings.HasPrefix(file.Name(), ".") {
			continue
		}
		parts := strings.Split(file.Name(), ".")
		cassettes = append(cassettes, parts[0])
	}
	return cassettes
}

func firstHeaderValue(name string, headers http.Header) (string, bool) {
	if vals, ok := headers[name]; ok && len(vals) > 0 {
		return vals[0], true
	}
	return "", false
}

func replaceHeaderValues(currentValues []string, oldValue, newValue string) []string {
	result := []string{}
	for _, text := range currentValues {
		result = append(result, strings.ReplaceAll(text, oldValue, newValue))
	}
	return result
}

func vcrMatcher() func(*http.Request, cassette.Request) bool {
	return func(r *http.Request, i cassette.Request) bool {
		if r.Method != i.Method {
			return false
		}
		if r.URL.String() != i.URL {
			return false
		}
		// TODO: there might be header information we could inspect to make this more precise
		if r.Body == nil {
			return true
		}

		var b bytes.Buffer
		if _, err := b.ReadFrom(r.Body); err != nil {
			log.Printf("[DEBUG] Failed to read request body from cassette: %v", err)
			return false
		}
		r.Body = io.NopCloser(&b)
		reqBody := b.String()
		// If body matches identically, we are done
		if reqBody == i.Body {
			return true
		}

		// JSON might be the same, but reordered. Try parsing json and comparing
		contentType := r.Header.Get("Content-Type")
		if strings.Contains(contentType, "application/json") {
			var reqJson, cassetteJson interface{}
			if err := json.Unmarshal([]byte(reqBody), &reqJson); err != nil {
				log.Printf("[DEBUG] Failed to unmarshall request json: %v", err)
				return false
			}
			if err := json.Unmarshal([]byte(i.Body), &cassetteJson); err != nil {
				log.Printf("[DEBUG] Failed to unmarshall cassette json: %v", err)
				return false
			}
			if reflect.DeepEqual(reqJson, cassetteJson) {
				return true
			}
			// Terraform sends set attributes in an order that depends on the
			// hash of each element. Elements containing the org hostname (for
			// example resource set URLs) hash differently when recording
			// against a real org and when playing against
			// [cassette].dne-okta.com, so compare string arrays ignoring order.
			return reflect.DeepEqual(sortStringArrays(reqJson), sortStringArrays(cassetteJson))
		}

		return true
	}
}

func vcrHook(mgr *vcrManager) func(*cassette.Interaction) error {
	return func(i *cassette.Interaction) error {
		// need to scrub OKTA_ORG_NAME+OKTA_BASE_URL strings and rewrite as
		// [cassette-name].dne-okta.com so that HTTP requests that escape VCR
		// are bad.

		// test-admin.dne-okta.com
		vcrAdminHostname := fmt.Sprintf("%s-admin.%s", mgr.CurrentCassette, TestDomainName)
		// test.dne-okta.com
		vcrHostname := fmt.Sprintf("%s.%s", mgr.CurrentCassette, TestDomainName)
		// example-admin.okta.com
		orgAdminHostname := fmt.Sprintf("%s-admin.%s", os.Getenv("OKTA_ORG_NAME"), os.Getenv("OKTA_BASE_URL"))
		// example.okta.com
		orgHostname := fmt.Sprintf("%s.%s", os.Getenv("OKTA_ORG_NAME"), os.Getenv("OKTA_BASE_URL"))

		// test-admin
		vcrAdminOrgName := fmt.Sprintf("%s-admin", mgr.CurrentCassette)
		// test
		vcrOrgName := mgr.CurrentCassette
		// example-admin
		adminOrgName := fmt.Sprintf("%s-admin", os.Getenv("OKTA_ORG_NAME"))
		// example
		orgName := os.Getenv("OKTA_ORG_NAME")

		// re-write the Authorization header
		authHeader := "Authorization"
		if auth, ok := firstHeaderValue(authHeader, i.Request.Headers); ok {
			i.Request.Headers.Del(authHeader)
			parts := strings.Split(auth, " ")
			i.Request.Headers.Set("Authorization", fmt.Sprintf("%s REDACTED", parts[0]))
		}

		// save disk space, clean up what gets written to disk
		i.Request.Headers.Del("User-Agent")
		deleteResponseHeaders := []string{
			"Cache-Control",
			"Content-Security-Policy",
			"Content-Security-Policy-Report-Only",
			"duration",
			"Expect-Ct",
			"Expires",
			"P3p",
			"Pragma",
			"Public-Key-Pins-Report-Only",
			"Server",
			"Set-Cookie",
			"Strict-Transport-Security",
			"Vary",
		}
		for _, header := range deleteResponseHeaders {
			i.Response.Headers.Del(header)
		}
		for name := range i.Response.Headers {
			// delete all X-headers
			if strings.HasPrefix(name, "X-") {
				i.Response.Headers.Del(name)
				continue
			}
		}

		// scrub client assertions out of token requests
		m := regexp.MustCompile("client_assertion=[^&]+")
		i.Request.URL = m.ReplaceAllString(i.Request.URL, "client_assertion=abc123")

		// replace admin based hostname before regular variations
		// %s/example-admin.okta.com/test-admin.dne-okta.com/
		i.Request.Host = strings.ReplaceAll(i.Request.Host, orgAdminHostname, vcrAdminHostname)
		// %s/example.okta.com/test.dne-okta.com/
		i.Request.Host = strings.ReplaceAll(i.Request.Host, orgHostname, vcrHostname)

		// %s/example-admin.okta.com/test-admin.dne-okta.com/
		i.Request.URL = strings.ReplaceAll(i.Request.URL, orgAdminHostname, vcrAdminHostname)
		// %s/example.okta.com/test.dne-okta.com/
		i.Request.URL = strings.ReplaceAll(i.Request.URL, orgHostname, vcrHostname)

		// %s/example-admin.okta.com/test-admin.dne-okta.com/
		i.Request.Body = strings.ReplaceAll(i.Request.Body, orgAdminHostname, vcrAdminHostname)
		// %s/example.okta.com/test.dne-okta.com/
		i.Request.Body = strings.ReplaceAll(i.Request.Body, orgHostname, vcrHostname)

		// %s/example-admin/test-admin/
		i.Request.Body = strings.ReplaceAll(i.Request.Body, adminOrgName, vcrAdminOrgName)
		// %s/example/test/
		i.Request.Body = strings.ReplaceAll(i.Request.Body, orgName, vcrOrgName)

		// %s/example-admin.okta.com/test-admin.dne-okta.com/
		i.Response.Body = strings.ReplaceAll(i.Response.Body, orgAdminHostname, vcrAdminHostname)
		// %s/example.okta.com/test.dne-okta.com/
		i.Response.Body = strings.ReplaceAll(i.Response.Body, orgHostname, vcrHostname)

		// %s/example-admin/test-admin/
		i.Response.Body = strings.ReplaceAll(i.Response.Body, adminOrgName, vcrAdminOrgName)
		// %s/example/test/
		i.Response.Body = strings.ReplaceAll(i.Response.Body, orgName, vcrOrgName)

		// %s/example-admin.okta.com/test-admin.dne-okta.com/
		headerLinks := replaceHeaderValues(i.Response.Headers["Link"], orgAdminHostname, vcrAdminHostname)
		// %s/example.okta.com/test.dne-okta.com/
		headerLinks = replaceHeaderValues(headerLinks, orgHostname, vcrHostname)
		i.Response.Headers.Del("Link")
		for _, val := range headerLinks {
			i.Response.Headers.Add("Link", val)
		}

		// Location (e.g. the operation URL of an asynchronous 202 response) carries the org
		// hostname too; rewrite it like Link so the real org never reaches the cassette.
		if locations, ok := i.Response.Headers["Location"]; ok {
			locations = replaceHeaderValues(locations, orgAdminHostname, vcrAdminHostname)
			locations = replaceHeaderValues(locations, orgHostname, vcrHostname)
			i.Response.Headers.Del("Location")
			for _, val := range locations {
				i.Response.Headers.Add("Location", val)
			}
		}

		return nil
	}
}

var clientSecretRegexp = regexp.MustCompile(`(\\?"client_?[sS]ecret\\?"\s*:\s*\\?")([^"\\]+)`)

// vcrRedactClientSecretsHook replaces server generated client secrets with
// placeholders right before the cassette is written to disk so real secrets
// are not committed. It runs as a BeforeSaveHook rather than in vcrHook
// because the provider must see the real secret while recording, it echoes
// the secret back to the API on updates. Secrets first seen in a request body
// are supplied by the test config and are left as is so playback requests
// still match the cassette. The same secret maps to the same placeholder
// throughout the cassette.
func vcrRedactClientSecretsHook() func(*cassette.Interaction) error {
	redacted := map[string]string{}
	configSupplied := map[string]bool{}
	return func(i *cassette.Interaction) error {
		for _, m := range clientSecretRegexp.FindAllStringSubmatch(i.Request.Body, -1) {
			if _, ok := redacted[m[2]]; !ok {
				configSupplied[m[2]] = true
			}
		}
		for _, m := range clientSecretRegexp.FindAllStringSubmatch(i.Response.Body, -1) {
			if _, ok := redacted[m[2]]; !ok && !configSupplied[m[2]] {
				redacted[m[2]] = fmt.Sprintf("REDACTED_CLIENT_SECRET_%d", len(redacted)+1)
			}
		}
		replace := func(body string) string {
			return clientSecretRegexp.ReplaceAllStringFunc(body, func(s string) string {
				m := clientSecretRegexp.FindStringSubmatch(s)
				if placeholder, ok := redacted[m[2]]; ok {
					return m[1] + placeholder
				}
				return s
			})
		}
		i.Request.Body = replace(i.Request.Body)
		i.Response.Body = replace(i.Response.Body)
		return nil
	}
}

func AccPreCheck(t *testing.T) func() {
	return func() {
		err := accPreCheck()
		if err != nil {
			t.Fatalf("%v", err)
		}
	}
}

func accPreCheck() error {
	if v := os.Getenv("OKTA_ORG_NAME"); v == "" {
		return errors.New("OKTA_ORG_NAME must be set for acceptance tests")
	}
	token := os.Getenv("OKTA_API_TOKEN")
	clientID := os.Getenv("OKTA_API_CLIENT_ID")
	privateKey := os.Getenv("OKTA_API_PRIVATE_KEY")
	privateKeyID := os.Getenv("OKTA_API_PRIVATE_KEY_ID")
	scopes := os.Getenv("OKTA_API_SCOPES")
	if token == "" && (clientID == "" || scopes == "" || privateKey == "" || privateKeyID == "") {
		return errors.New("either OKTA_API_TOKEN or (OKTA_API_CLIENT_ID and OKTA_API_SCOPES and OKTA_API_PRIVATE_KEY and OKTA_API_PRIVATE_KEY_ID) must be set for acceptance tests")
	}
	return nil
}

func BuildResourceName(testID int) string {
	return ResourceNamePrefixForTest + "_" + strconv.Itoa(testID)
}

func BuildResourceNameWithPrefix(prefix string, testID int) string {
	return prefix + "_" + strconv.Itoa(testID)
}

func BuildResourceFQN(resourceType string, testID int) string {
	return resourceType + "." + BuildResourceName(testID)
}

// ProtoV5ProviderFactoriesForTestAcc is for ProtoV5ProviderFactories argument in acc tests
func ProtoV5ProviderFactoriesForTestAcc(t *testing.T) map[string]func() (tfprotov5.ProviderServer, error) {
	return map[string]func() (tfprotov5.ProviderServer, error){
		"okta": func() (tfprotov5.ProviderServer, error) {
			provider, err := ProvidersForTest(t.Name())
			return provider(), err
		},
	}
}

// ProtoV6ProviderFactoriesForTestAcc is for ProtoV6ProviderFactories argument in acc tests
// that require resources using SingleNestedAttribute / ListNestedAttribute (proto v6 only).
func ProtoV6ProviderFactoriesForTestAcc(t *testing.T) map[string]func() (tfprotov6.ProviderServer, error) {
	return map[string]func() (tfprotov6.ProviderServer, error){
		"okta": func() (tfprotov6.ProviderServer, error) {
			provider, err := ProvidersForTestV6(t.Name())
			return provider(), err
		},
	}
}

func ProvidersForTestV6(testName string) (func() tfprotov6.ProviderServer, error) {
	ctx := context.Background()

	pluginSDKProvider := GetPluginSDKProvider(testName)
	upgradedSDKProvider, err := tf5to6server.UpgradeServer(ctx, pluginSDKProvider.GRPCProvider)
	if err != nil {
		return nil, err
	}
	providers := []func() tfprotov6.ProviderServer{
		// SDKv2 provider upgraded to protocol v6
		func() tfprotov6.ProviderServer { return upgradedSDKProvider },
		// Framework provider at protocol v6
		providerserver.NewProtocol6(NewFrameworkTestProvider(testName, pluginSDKProvider)),
	}
	muxServer, err := tf6muxserver.NewMuxServer(ctx, providers...)
	if err != nil {
		return nil, err
	}

	return muxServer.ProviderServer, nil
}

func ProvidersForTest(testName string) (func() tfprotov5.ProviderServer, error) {
	ctx := context.Background()

	pluginSDKProvider := GetPluginSDKProvider(testName)
	providers := []func() tfprotov5.ProviderServer{
		// terraform-plugin-sdk/v2
		pluginSDKProvider.GRPCProvider,
		// terraform-plugin-framework/provider
		providerserver.NewProtocol5(NewFrameworkTestProvider(testName, pluginSDKProvider)),
	}
	muxServer, err := tf5muxserver.NewMuxServer(ctx, providers...)
	if err != nil {
		return nil, err
	}

	return muxServer.ProviderServer, nil
}

type frameworkTestProvider struct {
	fwprovider.FrameworkProvider
	TestName string
}

func NewFrameworkTestProvider(testName string, pluginSDKProvider *schema_sdk.Provider) *frameworkTestProvider {
	return &frameworkTestProvider{
		FrameworkProvider: fwprovider.FrameworkProvider{
			PluginSDKProvider: pluginSDKProvider,
			Version:           "test",
		},
		TestName: testName,
	}
}

func (p *frameworkTestProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	p.FrameworkProvider.Configure(ctx, req, resp)
}

func GetPluginSDKProvider(testName string) *schema_sdk.Provider {
	vcrMgr := currentVCRManager(testName)
	oktaProvider := okta_provider.Provider()
	if vcrMgr.IsVcrEnabled() {
		oldConfigureContextFunc := oktaProvider.ConfigureContextFunc
		oktaProvider.ConfigureContextFunc = func(ctx context.Context, d *schema_sdk.ResourceData) (interface{}, diag.Diagnostics) {
			return vcrCachedConfigV2(ctx, d, oldConfigureContextFunc, vcrMgr)
		}
	}
	return oktaProvider
}

func SkipVCRTest(t *testing.T) bool {
	skip := os.Getenv("OKTA_VCR_TF_ACC") != ""
	if skip {
		t.Skipf("test %q is not VCR compatible", t.Name())
	}
	return skip
}

// Ensure the implementation satisfies the expected interfaces.
var (
	_ api.OktaIDaaSClient      = &vcrIDaaSTestClient{}
	_ HttpClientHelper         = &vcrIDaaSTestClient{}
	_ api.OktaGovernanceClient = &vcrGovernanceTestClient{}
	_ HttpClientHelper         = &vcrGovernanceTestClient{}
	_ api.Okta4AIClient        = &vcrOkta4AITestClient{}
	_ HttpClientHelper         = &vcrOkta4AITestClient{}
)

type HttpClientHelper interface {
	Transport() http.RoundTripper
	SetTransport(http.RoundTripper)
}

type vcrIDaaSTestClient struct {
	sdkV9Client         *v9SdkOkta.APIClient
	sdkV8Client         *v8SdkOkta.APIClient
	sdkV7Client         *v7SdkOkta.APIClient
	sdkV6Client         *v6SdkOkta.APIClient
	sdkV5Client         *v5SdkOkta.APIClient
	sdkV3Client         *v4SdkOkta.APIClient
	sdkV2Client         *oktaSdk.Client
	sdkSupplementClient *oktaSdk.APISupplement
	transport           http.RoundTripper
}

type vcrGovernanceTestClient struct {
	oktaGovernanceSDKClient *governance.OktaGovernanceAPIClient
	transport               http.RoundTripper
}

func NewVcrIDaaSClient(d *schema_sdk.ResourceData) *vcrIDaaSTestClient {
	c := config.NewConfig(d)
	c.Backoff = false
	c.LoadAPIClient()

	// force all the API clients on a new config to use the same round tripper
	// for VCR recording/playback
	tripper := c.OktaIDaaSClient.OktaSDKClientV5().GetConfig().HTTPClient.Transport
	c.OktaIDaaSClient.OktaSDKClientV9().GetConfig().HTTPClient.Transport = tripper
	c.OktaIDaaSClient.OktaSDKClientV8().GetConfig().HTTPClient.Transport = tripper
	c.OktaIDaaSClient.OktaSDKClientV7().GetConfig().HTTPClient.Transport = tripper
	c.OktaIDaaSClient.OktaSDKClientV6().GetConfig().HTTPClient.Transport = tripper
	c.OktaIDaaSClient.OktaSDKClientV3().GetConfig().HTTPClient.Transport = tripper
	c.OktaIDaaSClient.OktaSDKClientV2().GetConfig().HttpClient.Transport = tripper
	re := c.OktaIDaaSClient.OktaSDKClientV2().CloneRequestExecutor()
	re.SetHTTPTransport(tripper)
	supClient := &oktaSdk.APISupplement{
		RequestExecutor: re,
	}

	client := &vcrIDaaSTestClient{
		sdkV9Client:         c.OktaIDaaSClient.OktaSDKClientV9(),
		sdkV8Client:         c.OktaIDaaSClient.OktaSDKClientV8(),
		sdkV7Client:         c.OktaIDaaSClient.OktaSDKClientV7(),
		sdkV6Client:         c.OktaIDaaSClient.OktaSDKClientV6(),
		sdkV5Client:         c.OktaIDaaSClient.OktaSDKClientV5(),
		sdkV3Client:         c.OktaIDaaSClient.OktaSDKClientV3(),
		sdkV2Client:         c.OktaIDaaSClient.OktaSDKClientV2(),
		sdkSupplementClient: supClient,
		transport:           tripper,
	}

	return client
}

// VCRIDaaSClientForTest returns the IDaaS client the provider is using for
// testName's current cassette so that out-of-band lookups made by test steps
// (e.g. ImportStateIdFunc) are recorded/played along with the provider's own
// API calls. Returns nil when VCR is not enabled or the provider has not been
// configured yet for the test.
func VCRIDaaSClientForTest(testName string) api.OktaIDaaSClient {
	mgr := currentVCRManager(testName)
	if !mgr.IsVcrEnabled() {
		return nil
	}
	providerConfigsLock.RLock()
	defer providerConfigsLock.RUnlock()
	if c, ok := providerConfig(mgr); ok {
		return c.OktaIDaaSClient
	}
	return nil
}

func NewVcrGovernanceClient(d *schema_sdk.ResourceData) *vcrGovernanceTestClient {
	c := config.NewConfig(d)
	c.Backoff = false
	err := c.LoadAPIClient()
	if err != nil {
		fmt.Printf("Error loading API client: %v", err)
		return nil
	}

	// force all the API clients on a new config to use the same round tripper
	// for VCR recording/playback
	tripper := c.OktaGovernanceClient.OktaGovernanceSDKClient().GetConfig().HTTPClient.Transport

	client := &vcrGovernanceTestClient{
		oktaGovernanceSDKClient: c.OktaGovernanceClient.OktaGovernanceSDKClient(),
		transport:               tripper,
	}

	return client
}

type vcrOkta4AITestClient struct {
	sdkClient *okta4AI.APIClient
	transport http.RoundTripper
}

func NewVcrOkta4AIClient(d *schema_sdk.ResourceData) *vcrOkta4AITestClient {
	c := config.NewConfig(d)
	c.Backoff = false
	if err := c.LoadAPIClient(); err != nil {
		fmt.Printf("Error loading API client: %v", err)
		return nil
	}

	sdkClient := c.Okta4AIClient.Okta4AISDKClient()
	return &vcrOkta4AITestClient{
		sdkClient: sdkClient,
		transport: sdkClient.GetConfig().HTTPClient.Transport,
	}
}

func (c *vcrOkta4AITestClient) Okta4AISDKClient() *okta4AI.APIClient {
	return c.sdkClient
}

func (c *vcrOkta4AITestClient) Transport() http.RoundTripper {
	return c.transport
}

func (c *vcrOkta4AITestClient) SetTransport(rt http.RoundTripper) {
	c.transport = rt
	c.sdkClient.GetConfig().HTTPClient.Transport = rt
}

func (c *vcrIDaaSTestClient) Transport() http.RoundTripper {
	return c.transport
}

func (c *vcrGovernanceTestClient) Transport() http.RoundTripper {
	return c.transport
}

func (c *vcrIDaaSTestClient) SetTransport(rt http.RoundTripper) {
	c.transport = rt

	c.sdkV9Client.GetConfig().HTTPClient.Transport = rt
	c.sdkV8Client.GetConfig().HTTPClient.Transport = rt
	c.sdkV7Client.GetConfig().HTTPClient.Transport = rt
	c.sdkV6Client.GetConfig().HTTPClient.Transport = rt
	c.sdkV5Client.GetConfig().HTTPClient.Transport = rt
	c.sdkV3Client.GetConfig().HTTPClient.Transport = rt
	c.sdkV2Client.GetConfig().HttpClient.Transport = rt
	re := c.sdkV2Client.CloneRequestExecutor()
	re.SetHTTPTransport(rt)
	c.sdkSupplementClient = &oktaSdk.APISupplement{
		RequestExecutor: re,
	}
}

func (c *vcrGovernanceTestClient) SetTransport(rt http.RoundTripper) {
	c.transport = rt
	c.oktaGovernanceSDKClient.GetConfig().HTTPClient.Transport = rt
}

func (c *vcrIDaaSTestClient) OktaSDKClientV9() *v9SdkOkta.APIClient {
	return c.sdkV9Client
}

func (c *vcrIDaaSTestClient) OktaSDKClientV8() *v8SdkOkta.APIClient {
	return c.sdkV8Client
}

func (c *vcrIDaaSTestClient) OktaSDKClientV7() *v7SdkOkta.APIClient {
	return c.sdkV7Client
}

func (c *vcrIDaaSTestClient) OktaSDKClientV6() *v6SdkOkta.APIClient {
	return c.sdkV6Client
}

func (c *vcrIDaaSTestClient) OktaSDKClientV5() *v5SdkOkta.APIClient {
	return c.sdkV5Client
}

func (c *vcrIDaaSTestClient) OktaSDKClientV3() *v4SdkOkta.APIClient {
	return c.sdkV3Client
}

func (c *vcrIDaaSTestClient) OktaSDKClientV2() *oktaSdk.Client {
	return c.sdkV2Client
}

func (c *vcrIDaaSTestClient) OktaSDKSupplementClient() *oktaSdk.APISupplement {
	return c.sdkSupplementClient
}

func (c *vcrIDaaSTestClient) HTTPClient() *http.Client {
	return &http.Client{Transport: c.transport}
}

func (c *vcrGovernanceTestClient) OktaGovernanceSDKClient() *governance.OktaGovernanceAPIClient {
	return c.oktaGovernanceSDKClient
}

func currentVCRManager(name string) *vcrManager {
	mgr, ok := vcrMgrs[name]
	if ok {
		return mgr
	}

	vcrMgrsLock.RLock()
	mgr = newVCRManager(name)
	vcrMgrs[name] = mgr
	vcrMgrsLock.RUnlock()

	return mgr
}

// sortStringArrays returns a copy of a decoded JSON value in which every array
// made up only of strings is sorted. Other arrays keep their order.
func sortStringArrays(v interface{}) interface{} {
	switch t := v.(type) {
	case map[string]interface{}:
		out := make(map[string]interface{}, len(t))
		for k, e := range t {
			out[k] = sortStringArrays(e)
		}
		return out
	case []interface{}:
		out := make([]interface{}, len(t))
		strs := make([]string, 0, len(t))
		for i, e := range t {
			out[i] = sortStringArrays(e)
			if s, ok := e.(string); ok {
				strs = append(strs, s)
			}
		}
		if len(strs) != len(t) {
			return out
		}
		sort.Strings(strs)
		for i, s := range strs {
			out[i] = s
		}
		return out
	default:
		return v
	}
}
