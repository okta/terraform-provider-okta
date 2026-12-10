package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/hashicorp/go-cleanhttp"
	"github.com/hashicorp/go-retryablehttp"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/logging"
	okta4AI "github.com/okta/okta-for-ai-agents-sdk-golang/okta4aa"
	v5okta "github.com/okta/okta-sdk-golang/v5/okta"
	v6okta "github.com/okta/okta-sdk-golang/v6/okta"
	v7okta "github.com/okta/okta-sdk-golang/v7/okta"
	v8okta "github.com/okta/okta-sdk-golang/v8/okta"
	v9okta "github.com/okta/okta-sdk-golang/v9/okta"
	"github.com/okta/terraform-provider-okta/okta/internal/apimutex"
	"github.com/okta/terraform-provider-okta/okta/internal/apprefresh"
	"github.com/okta/terraform-provider-okta/okta/internal/transport"
	"github.com/okta/terraform-provider-okta/okta/utils"
	"github.com/okta/terraform-provider-okta/okta/version"
	"github.com/okta/terraform-provider-okta/sdk"
)

func getV9ClientConfig(c *OktaAPIConfig) (*v9okta.Configuration, *v9okta.APIClient, error) {
	var httpClient *http.Client
	logLevel := strings.ToLower(os.Getenv("TF_LOG"))
	debugHTTPRequests := (logLevel == "1" || logLevel == "debug" || logLevel == "trace")
	if c.Backoff {
		retryableClient := retryablehttp.NewClient()
		retryableClient.RetryWaitMin = time.Second * time.Duration(c.MinWait)
		retryableClient.RetryWaitMax = time.Second * time.Duration(c.MaxWait)
		retryableClient.RetryMax = c.RetryCount
		retryableClient.Logger = c.Logger
		if debugHTTPRequests {
			// Needed for pretty printing http protocol in a local developer environment, ignore deprecation warnings.
			//lint:ignore SA1019 used in developer mode only
			retryableClient.HTTPClient.Transport = logging.NewTransport("Okta", retryableClient.HTTPClient.Transport)
		} else {
			retryableClient.HTTPClient.Transport = logging.NewSubsystemLoggingHTTPTransport("Okta", retryableClient.HTTPClient.Transport)
		}
		setRetryPolicy(retryableClient, c)
		httpClient = retryableClient.StandardClient()
		c.Logger.Info(fmt.Sprintf("v8 running with backoff http client, wait min %d, wait max %d, retry max %d", retryableClient.RetryWaitMin, retryableClient.RetryWaitMax, retryableClient.RetryMax))
	} else {
		httpClient = cleanhttp.DefaultClient()
		if debugHTTPRequests {
			// Needed for pretty printing http protocol in a local developer environment, ignore deprecation warnings.
			//lint:ignore SA1019 used in developer mode onlyhttpClienthttpClient
			httpClient.Transport = logging.NewTransport("Okta", httpClient.Transport)
		} else {
			httpClient.Transport = logging.NewSubsystemLoggingHTTPTransport("Okta", httpClient.Transport)
		}
		c.Logger.Info("v8 running with default http client")
	}

	// adds transport governor to retryable or default client
	if c.MaxAPICapacity > 0 && c.MaxAPICapacity < 100 {
		c.Logger.Info(fmt.Sprintf("v8 running with experimental max_api_capacity configuration at %d%%", c.MaxAPICapacity))
		apiMutex, err := apimutex.NewAPIMutex(c.MaxAPICapacity)
		if err != nil {
			return nil, nil, err
		}
		httpClient.Transport = transport.NewGovernedTransport(httpClient.Transport, apiMutex, c.Logger)
	}
	var orgURL string
	var disableHTTPS bool
	if c.HttpProxy != "" {
		orgURL = strings.TrimSuffix(c.HttpProxy, "/")
		disableHTTPS = strings.HasPrefix(orgURL, "http://")
	} else {
		orgURL = fmt.Sprintf("https://%v.%v", c.OrgName, c.Domain)
	}
	_, err := url.Parse(orgURL)
	if err != nil {
		return nil, nil, fmt.Errorf("malformed Okta API URL (org_name+base_url value, or http_proxy value): %+v", err)
	}

	setters := []v9okta.ConfigSetter{
		v9okta.WithOrgUrl(orgURL),
		v9okta.WithCache(false),
		v9okta.WithHttpClientPtr(httpClient),
		v9okta.WithRateLimitMaxBackOff(int64(c.MaxWait)),
		v9okta.WithRequestTimeout(int64(c.RequestTimeout)),
		v9okta.WithRateLimitMaxRetries(int32(c.RetryCount)),
		v9okta.WithUserAgentExtra(version.OktaTerraformProviderUserAgent),
	}
	// v6 client also needs http proxy explicitly set
	if c.HttpProxy != "" {
		_url, err := url.Parse(c.HttpProxy)
		if err != nil {
			return nil, nil, err
		}
		host := v9okta.WithProxyHost(_url.Hostname())
		setters = append(setters, host)

		sPort := _url.Port()
		if sPort == "" {
			sPort = "80"
		}
		iPort, err := strconv.Atoi(sPort)
		if err != nil {
			return nil, nil, err
		}
		port := v9okta.WithProxyPort(int32(iPort))
		setters = append(setters, port)
	}

	switch {
	case c.AccessToken != "":
		setters = append(
			setters,
			v9okta.WithToken(c.AccessToken), v9okta.WithAuthorizationMode("Bearer"),
		)

	case c.ApiToken != "":
		setters = append(
			setters,
			v9okta.WithToken(c.ApiToken), v9okta.WithAuthorizationMode("SSWS"),
		)

	case c.PrivateKey != "":
		setters = append(
			setters,
			v9okta.WithPrivateKey(c.PrivateKey), v9okta.WithPrivateKeyId(c.PrivateKeyId), v9okta.WithScopes(c.Scopes), v9okta.WithClientId(c.ClientID), v9okta.WithAuthorizationMode("PrivateKey"),
		)
	}

	if disableHTTPS {
		setters = append(setters, v9okta.WithTestingDisableHttpsCheck(true))
	}

	config, err := v9okta.NewConfiguration(setters...)
	if err != nil {
		return nil, nil, err
	}
	return config, nil, nil
}

func getO4AIClientConfig(c *OktaAPIConfig) (*okta4AI.Configuration, *okta4AI.APIClient, error) {
	var httpClient *http.Client
	logLevel := strings.ToLower(os.Getenv("TF_LOG"))
	debugHTTPRequests := (logLevel == "1" || logLevel == "debug" || logLevel == "trace")
	if c.Backoff {
		retryableClient := retryablehttp.NewClient()
		retryableClient.RetryWaitMin = time.Second * time.Duration(c.MinWait)
		retryableClient.RetryWaitMax = time.Second * time.Duration(c.MaxWait)
		retryableClient.RetryMax = c.RetryCount
		retryableClient.Logger = c.Logger
		if debugHTTPRequests {
			// Needed for pretty printing http protocol in a local developer environment, ignore deprecation warnings.
			//lint:ignore SA1019 used in developer mode only
			retryableClient.HTTPClient.Transport = logging.NewTransport("Okta", retryableClient.HTTPClient.Transport)
		} else {
			retryableClient.HTTPClient.Transport = logging.NewSubsystemLoggingHTTPTransport("Okta", retryableClient.HTTPClient.Transport)
		}
		setRetryPolicy(retryableClient, c)
		httpClient = retryableClient.StandardClient()
		c.Logger.Info(fmt.Sprintf("okta4ai running with backoff http client, wait min %d, wait max %d, retry max %d", retryableClient.RetryWaitMin, retryableClient.RetryWaitMax, retryableClient.RetryMax))
	} else {
		httpClient = cleanhttp.DefaultClient()
		if debugHTTPRequests {
			// Needed for pretty printing http protocol in a local developer environment, ignore deprecation warnings.
			//lint:ignore SA1019 used in developer mode onlyhttpClienthttpClient
			httpClient.Transport = logging.NewTransport("Okta", httpClient.Transport)
		} else {
			httpClient.Transport = logging.NewSubsystemLoggingHTTPTransport("Okta", httpClient.Transport)
		}
		c.Logger.Info("okta4ai running with default http client")
	}

	// adds transport governor to retryable or default client
	if c.MaxAPICapacity > 0 && c.MaxAPICapacity < 100 {
		c.Logger.Info(fmt.Sprintf("okta4ai running with experimental max_api_capacity configuration at %d%%", c.MaxAPICapacity))
		apiMutex, err := apimutex.NewAPIMutex(c.MaxAPICapacity)
		if err != nil {
			return nil, nil, err
		}
		httpClient.Transport = transport.NewGovernedTransport(httpClient.Transport, apiMutex, c.Logger)
	}
	var orgURL string
	var disableHTTPS bool
	if c.HttpProxy != "" {
		orgURL = strings.TrimSuffix(c.HttpProxy, "/")
		disableHTTPS = strings.HasPrefix(orgURL, "http://")
	} else {
		orgURL = fmt.Sprintf("https://%v.%v", c.OrgName, c.Domain)
	}
	_, err := url.Parse(orgURL)
	if err != nil {
		return nil, nil, fmt.Errorf("malformed Okta API URL (org_name+base_url value, or http_proxy value): %+v", err)
	}

	setters := []okta4AI.ConfigSetter{
		okta4AI.WithOrgUrl(orgURL),
		okta4AI.WithCache(false),
		okta4AI.WithHttpClientPtr(httpClient),
		okta4AI.WithRateLimitMaxBackOff(int64(c.MaxWait)),
		okta4AI.WithRequestTimeout(int64(c.RequestTimeout)),
		okta4AI.WithRateLimitMaxRetries(int32(c.RetryCount)),
		okta4AI.WithUserAgentExtra(version.OktaTerraformProviderUserAgent),
	}
	// the okta4ai client also needs http proxy explicitly set
	if c.HttpProxy != "" {
		_url, err := url.Parse(c.HttpProxy)
		if err != nil {
			return nil, nil, err
		}
		host := okta4AI.WithProxyHost(_url.Hostname())
		setters = append(setters, host)

		sPort := _url.Port()
		if sPort == "" {
			sPort = "80"
		}
		iPort, err := strconv.Atoi(sPort)
		if err != nil {
			return nil, nil, err
		}
		port := okta4AI.WithProxyPort(int32(iPort))
		setters = append(setters, port)
	}

	switch {
	case c.AccessToken != "":
		setters = append(
			setters,
			okta4AI.WithToken(c.AccessToken), okta4AI.WithAuthorizationMode("Bearer"),
		)

	case c.ApiToken != "":
		setters = append(
			setters,
			okta4AI.WithToken(c.ApiToken), okta4AI.WithAuthorizationMode("SSWS"),
		)

	case c.PrivateKey != "":
		setters = append(
			setters,
			okta4AI.WithPrivateKey(c.PrivateKey), okta4AI.WithPrivateKeyId(c.PrivateKeyId), okta4AI.WithScopes(c.Scopes), okta4AI.WithClientId(c.ClientID), okta4AI.WithAuthorizationMode("PrivateKey"),
		)
	}

	if disableHTTPS {
		setters = append(setters, okta4AI.WithTestingDisableHttpsCheck(true))
	}

	config, err := okta4AI.NewConfiguration(setters...)
	if err != nil {
		return nil, nil, err
	}
	return config, nil, nil
}

func getV8ClientConfig(c *OktaAPIConfig) (*v8okta.Configuration, *v8okta.APIClient, error) {
	var httpClient *http.Client
	logLevel := strings.ToLower(os.Getenv("TF_LOG"))
	debugHTTPRequests := (logLevel == "1" || logLevel == "debug" || logLevel == "trace")
	if c.Backoff {
		retryableClient := retryablehttp.NewClient()
		retryableClient.RetryWaitMin = time.Second * time.Duration(c.MinWait)
		retryableClient.RetryWaitMax = time.Second * time.Duration(c.MaxWait)
		retryableClient.RetryMax = c.RetryCount
		retryableClient.Logger = c.Logger
		if debugHTTPRequests {
			// Needed for pretty printing http protocol in a local developer environment, ignore deprecation warnings.
			//lint:ignore SA1019 used in developer mode only
			retryableClient.HTTPClient.Transport = logging.NewTransport("Okta", retryableClient.HTTPClient.Transport)
		} else {
			retryableClient.HTTPClient.Transport = logging.NewSubsystemLoggingHTTPTransport("Okta", retryableClient.HTTPClient.Transport)
		}
		setRetryPolicy(retryableClient, c)
		httpClient = retryableClient.StandardClient()
		c.Logger.Info(fmt.Sprintf("v8 running with backoff http client, wait min %d, wait max %d, retry max %d", retryableClient.RetryWaitMin, retryableClient.RetryWaitMax, retryableClient.RetryMax))
	} else {
		httpClient = cleanhttp.DefaultClient()
		if debugHTTPRequests {
			// Needed for pretty printing http protocol in a local developer environment, ignore deprecation warnings.
			//lint:ignore SA1019 used in developer mode onlyhttpClienthttpClient
			httpClient.Transport = logging.NewTransport("Okta", httpClient.Transport)
		} else {
			httpClient.Transport = logging.NewSubsystemLoggingHTTPTransport("Okta", httpClient.Transport)
		}
		c.Logger.Info("v8 running with default http client")
	}

	// adds transport governor to retryable or default client
	if c.MaxAPICapacity > 0 && c.MaxAPICapacity < 100 {
		c.Logger.Info(fmt.Sprintf("v8 running with experimental max_api_capacity configuration at %d%%", c.MaxAPICapacity))
		apiMutex, err := apimutex.NewAPIMutex(c.MaxAPICapacity)
		if err != nil {
			return nil, nil, err
		}
		httpClient.Transport = transport.NewGovernedTransport(httpClient.Transport, apiMutex, c.Logger)
	}
	var orgURL string
	var disableHTTPS bool
	if c.HttpProxy != "" {
		orgURL = strings.TrimSuffix(c.HttpProxy, "/")
		disableHTTPS = strings.HasPrefix(orgURL, "http://")
	} else {
		orgURL = fmt.Sprintf("https://%v.%v", c.OrgName, c.Domain)
	}
	_, err := url.Parse(orgURL)
	if err != nil {
		return nil, nil, fmt.Errorf("malformed Okta API URL (org_name+base_url value, or http_proxy value): %+v", err)
	}

	httpClient.Transport = apprefresh.InvalidateWrites(httpClient.Transport, c.AppReads)
	setters := []v8okta.ConfigSetter{
		v8okta.WithOrgUrl(orgURL),
		v8okta.WithCache(false),
		v8okta.WithHttpClientPtr(httpClient),
		v8okta.WithRateLimitMaxBackOff(int64(c.MaxWait)),
		v8okta.WithRequestTimeout(int64(c.RequestTimeout)),
		v8okta.WithRateLimitMaxRetries(int32(c.RetryCount)),
		v8okta.WithUserAgentExtra(version.OktaTerraformProviderUserAgent),
	}
	// v6 client also needs http proxy explicitly set
	if c.HttpProxy != "" {
		_url, err := url.Parse(c.HttpProxy)
		if err != nil {
			return nil, nil, err
		}
		host := v8okta.WithProxyHost(_url.Hostname())
		setters = append(setters, host)

		sPort := _url.Port()
		if sPort == "" {
			sPort = "80"
		}
		iPort, err := strconv.Atoi(sPort)
		if err != nil {
			return nil, nil, err
		}
		port := v8okta.WithProxyPort(int32(iPort))
		setters = append(setters, port)
	}

	switch {
	case c.AccessToken != "":
		setters = append(
			setters,
			v8okta.WithToken(c.AccessToken), v8okta.WithAuthorizationMode("Bearer"),
		)

	case c.ApiToken != "":
		setters = append(
			setters,
			v8okta.WithToken(c.ApiToken), v8okta.WithAuthorizationMode("SSWS"),
		)

	case c.PrivateKey != "":
		setters = append(
			setters,
			v8okta.WithPrivateKey(c.PrivateKey), v8okta.WithPrivateKeyId(c.PrivateKeyId), v8okta.WithScopes(c.Scopes), v8okta.WithClientId(c.ClientID), v8okta.WithAuthorizationMode("PrivateKey"),
		)
	}

	if disableHTTPS {
		setters = append(setters, v8okta.WithTestingDisableHttpsCheck(true))
	}

	config, err := v8okta.NewConfiguration(setters...)
	if err != nil {
		return nil, nil, err
	}
	return config, nil, nil
}

func getV7ClientConfig(c *OktaAPIConfig) (*v7okta.Configuration, *v7okta.APIClient, error) {
	var httpClient *http.Client
	logLevel := strings.ToLower(os.Getenv("TF_LOG"))
	debugHTTPRequests := (logLevel == "1" || logLevel == "debug" || logLevel == "trace")
	if c.Backoff {
		retryableClient := retryablehttp.NewClient()
		retryableClient.RetryWaitMin = time.Second * time.Duration(c.MinWait)
		retryableClient.RetryWaitMax = time.Second * time.Duration(c.MaxWait)
		retryableClient.RetryMax = c.RetryCount
		retryableClient.Logger = c.Logger
		if debugHTTPRequests {
			// Needed for pretty printing http protocol in a local developer environment, ignore deprecation warnings.
			//lint:ignore SA1019 used in developer mode only
			retryableClient.HTTPClient.Transport = logging.NewTransport("Okta", retryableClient.HTTPClient.Transport)
		} else {
			retryableClient.HTTPClient.Transport = logging.NewSubsystemLoggingHTTPTransport("Okta", retryableClient.HTTPClient.Transport)
		}
		setRetryPolicy(retryableClient, c)
		httpClient = retryableClient.StandardClient()
		c.Logger.Info(fmt.Sprintf("v7 running with backoff http client, wait min %d, wait max %d, retry max %d", retryableClient.RetryWaitMin, retryableClient.RetryWaitMax, retryableClient.RetryMax))
	} else {
		httpClient = cleanhttp.DefaultClient()
		if debugHTTPRequests {
			// Needed for pretty printing http protocol in a local developer environment, ignore deprecation warnings.
			//lint:ignore SA1019 used in developer mode onlyhttpClienthttpClient
			httpClient.Transport = logging.NewTransport("Okta", httpClient.Transport)
		} else {
			httpClient.Transport = logging.NewSubsystemLoggingHTTPTransport("Okta", httpClient.Transport)
		}
		c.Logger.Info("v7 running with default http client")
	}

	// adds transport governor to retryable or default client
	if c.MaxAPICapacity > 0 && c.MaxAPICapacity < 100 {
		c.Logger.Info(fmt.Sprintf("v7 running with experimental max_api_capacity configuration at %d%%", c.MaxAPICapacity))
		apiMutex, err := apimutex.NewAPIMutex(c.MaxAPICapacity)
		if err != nil {
			return nil, nil, err
		}
		httpClient.Transport = transport.NewGovernedTransport(httpClient.Transport, apiMutex, c.Logger)
	}
	var orgURL string
	var disableHTTPS bool
	if c.HttpProxy != "" {
		orgURL = strings.TrimSuffix(c.HttpProxy, "/")
		disableHTTPS = strings.HasPrefix(orgURL, "http://")
	} else {
		orgURL = fmt.Sprintf("https://%v.%v", c.OrgName, c.Domain)
	}
	_, err := url.Parse(orgURL)
	if err != nil {
		return nil, nil, fmt.Errorf("malformed Okta API URL (org_name+base_url value, or http_proxy value): %+v", err)
	}

	httpClient.Transport = apprefresh.InvalidateWrites(httpClient.Transport, c.AppReads)
	setters := []v7okta.ConfigSetter{
		v7okta.WithOrgUrl(orgURL),
		v7okta.WithCache(false),
		v7okta.WithHttpClientPtr(httpClient),
		v7okta.WithRateLimitMaxBackOff(int64(c.MaxWait)),
		v7okta.WithRequestTimeout(int64(c.RequestTimeout)),
		v7okta.WithRateLimitMaxRetries(int32(c.RetryCount)),
		v7okta.WithUserAgentExtra(version.OktaTerraformProviderUserAgent),
	}
	// v6 client also needs http proxy explicitly set
	if c.HttpProxy != "" {
		_url, err := url.Parse(c.HttpProxy)
		if err != nil {
			return nil, nil, err
		}
		host := v7okta.WithProxyHost(_url.Hostname())
		setters = append(setters, host)

		sPort := _url.Port()
		if sPort == "" {
			sPort = "80"
		}
		iPort, err := strconv.Atoi(sPort)
		if err != nil {
			return nil, nil, err
		}
		port := v7okta.WithProxyPort(int32(iPort))
		setters = append(setters, port)
	}

	switch {
	case c.AccessToken != "":
		setters = append(
			setters,
			v7okta.WithToken(c.AccessToken), v7okta.WithAuthorizationMode("Bearer"),
		)

	case c.ApiToken != "":
		setters = append(
			setters,
			v7okta.WithToken(c.ApiToken), v7okta.WithAuthorizationMode("SSWS"),
		)

	case c.PrivateKey != "":
		setters = append(
			setters,
			v7okta.WithPrivateKey(c.PrivateKey), v7okta.WithPrivateKeyId(c.PrivateKeyId), v7okta.WithScopes(c.Scopes), v7okta.WithClientId(c.ClientID), v7okta.WithAuthorizationMode("PrivateKey"),
		)
	}

	if disableHTTPS {
		setters = append(setters, v7okta.WithTestingDisableHttpsCheck(true))
	}

	config, err := v7okta.NewConfiguration(setters...)
	if err != nil {
		return nil, nil, err
	}
	return config, nil, nil
}

func getV6ClientConfig(c *OktaAPIConfig) (*v6okta.Configuration, *v6okta.APIClient, error) {
	var httpClient *http.Client
	logLevel := strings.ToLower(os.Getenv("TF_LOG"))
	debugHTTPRequests := (logLevel == "1" || logLevel == "debug" || logLevel == "trace")
	if c.Backoff {
		retryableClient := retryablehttp.NewClient()
		retryableClient.RetryWaitMin = time.Second * time.Duration(c.MinWait)
		retryableClient.RetryWaitMax = time.Second * time.Duration(c.MaxWait)
		retryableClient.RetryMax = c.RetryCount
		retryableClient.Logger = c.Logger
		if debugHTTPRequests {
			// Needed for pretty printing http protocol in a local developer environment, ignore deprecation warnings.
			//lint:ignore SA1019 used in developer mode only
			retryableClient.HTTPClient.Transport = logging.NewTransport("Okta", retryableClient.HTTPClient.Transport)
		} else {
			retryableClient.HTTPClient.Transport = logging.NewSubsystemLoggingHTTPTransport("Okta", retryableClient.HTTPClient.Transport)
		}
		setRetryPolicy(retryableClient, c)
		httpClient = retryableClient.StandardClient()
		c.Logger.Info(fmt.Sprintf("v6 running with backoff http client, wait min %d, wait max %d, retry max %d", retryableClient.RetryWaitMin, retryableClient.RetryWaitMax, retryableClient.RetryMax))
	} else {
		httpClient = cleanhttp.DefaultClient()
		if debugHTTPRequests {
			// Needed for pretty printing http protocol in a local developer environment, ignore deprecation warnings.
			//lint:ignore SA1019 used in developer mode onlyhttpClienthttpClient
			httpClient.Transport = logging.NewTransport("Okta", httpClient.Transport)
		} else {
			httpClient.Transport = logging.NewSubsystemLoggingHTTPTransport("Okta", httpClient.Transport)
		}
		c.Logger.Info("v6 running with default http client")
	}

	// adds transport governor to retryable or default client
	if c.MaxAPICapacity > 0 && c.MaxAPICapacity < 100 {
		c.Logger.Info(fmt.Sprintf("v6 running with experimental max_api_capacity configuration at %d%%", c.MaxAPICapacity))
		apiMutex, err := apimutex.NewAPIMutex(c.MaxAPICapacity)
		if err != nil {
			return nil, nil, err
		}
		httpClient.Transport = transport.NewGovernedTransport(httpClient.Transport, apiMutex, c.Logger)
	}
	var orgURL string
	var disableHTTPS bool
	if c.HttpProxy != "" {
		orgURL = strings.TrimSuffix(c.HttpProxy, "/")
		disableHTTPS = strings.HasPrefix(orgURL, "http://")
	} else {
		orgURL = fmt.Sprintf("https://%v.%v", c.OrgName, c.Domain)
	}
	_, err := url.Parse(orgURL)
	if err != nil {
		return nil, nil, fmt.Errorf("malformed Okta API URL (org_name+base_url value, or http_proxy value): %+v", err)
	}

	httpClient.Transport = apprefresh.InvalidateWrites(httpClient.Transport, c.AppReads)
	setters := []v6okta.ConfigSetter{
		v6okta.WithOrgUrl(orgURL),
		v6okta.WithCache(false),
		v6okta.WithHttpClientPtr(httpClient),
		v6okta.WithRateLimitMaxBackOff(int64(c.MaxWait)),
		v6okta.WithRequestTimeout(int64(c.RequestTimeout)),
		v6okta.WithRateLimitMaxRetries(int32(c.RetryCount)),
		v6okta.WithUserAgentExtra(version.OktaTerraformProviderUserAgent),
	}
	// v6 client also needs http proxy explicitly set
	if c.HttpProxy != "" {
		_url, err := url.Parse(c.HttpProxy)
		if err != nil {
			return nil, nil, err
		}
		host := v6okta.WithProxyHost(_url.Hostname())
		setters = append(setters, host)

		sPort := _url.Port()
		if sPort == "" {
			sPort = "80"
		}
		iPort, err := strconv.Atoi(sPort)
		if err != nil {
			return nil, nil, err
		}
		port := v6okta.WithProxyPort(int32(iPort))
		setters = append(setters, port)
	}

	switch {
	case c.AccessToken != "":
		setters = append(
			setters,
			v6okta.WithToken(c.AccessToken), v6okta.WithAuthorizationMode("Bearer"),
		)

	case c.ApiToken != "":
		setters = append(
			setters,
			v6okta.WithToken(c.ApiToken), v6okta.WithAuthorizationMode("SSWS"),
		)

	case c.PrivateKey != "":
		setters = append(
			setters,
			v6okta.WithPrivateKey(c.PrivateKey), v6okta.WithPrivateKeyId(c.PrivateKeyId), v6okta.WithScopes(c.Scopes), v6okta.WithClientId(c.ClientID), v6okta.WithAuthorizationMode("PrivateKey"),
		)
	}

	if disableHTTPS {
		setters = append(setters, v6okta.WithTestingDisableHttpsCheck(true))
	}

	config, err := v6okta.NewConfiguration(setters...)
	if err != nil {
		return nil, nil, err
	}
	return config, nil, nil
}

func getV5ClientConfig(c *OktaAPIConfig) (*v5okta.Configuration, *v5okta.APIClient, error) {
	var httpClient *http.Client
	logLevel := strings.ToLower(os.Getenv("TF_LOG"))
	debugHttpRequests := (logLevel == "1" || logLevel == "debug" || logLevel == "trace")
	if c.Backoff {
		retryableClient := retryablehttp.NewClient()
		retryableClient.RetryWaitMin = time.Second * time.Duration(c.MinWait)
		retryableClient.RetryWaitMax = time.Second * time.Duration(c.MaxWait)
		retryableClient.RetryMax = c.RetryCount
		retryableClient.Logger = c.Logger
		if debugHttpRequests {
			// Needed for pretty printing http protocol in a local developer environment, ignore deprecation warnings.
			//lint:ignore SA1019 used in developer mode only
			retryableClient.HTTPClient.Transport = logging.NewTransport("Okta", retryableClient.HTTPClient.Transport)
		} else {
			retryableClient.HTTPClient.Transport = logging.NewSubsystemLoggingHTTPTransport("Okta", retryableClient.HTTPClient.Transport)
		}
		setRetryPolicy(retryableClient, c)
		httpClient = retryableClient.StandardClient()
		c.Logger.Info(fmt.Sprintf("v5 running with backoff http client, wait min %d, wait max %d, retry max %d", retryableClient.RetryWaitMin, retryableClient.RetryWaitMax, retryableClient.RetryMax))
	} else {
		httpClient = cleanhttp.DefaultClient()
		if debugHttpRequests {
			// Needed for pretty printing http protocol in a local developer environment, ignore deprecation warnings.
			//lint:ignore SA1019 used in developer mode only
			httpClient.Transport = logging.NewTransport("Okta", httpClient.Transport)
		} else {
			httpClient.Transport = logging.NewSubsystemLoggingHTTPTransport("Okta", httpClient.Transport)
		}
		c.Logger.Info("running with default http client")
	}

	// adds transport governor to retryable or default client
	if c.MaxAPICapacity > 0 && c.MaxAPICapacity < 100 {
		c.Logger.Info(fmt.Sprintf("running with experimental max_api_capacity configuration at %d%%", c.MaxAPICapacity))
		apiMutex, err := apimutex.NewAPIMutex(c.MaxAPICapacity)
		if err != nil {
			return nil, nil, err
		}
		httpClient.Transport = transport.NewGovernedTransport(httpClient.Transport, apiMutex, c.Logger)
	}
	var orgUrl string
	var disableHTTPS bool
	if c.HttpProxy != "" {
		orgUrl = strings.TrimSuffix(c.HttpProxy, "/")
		disableHTTPS = strings.HasPrefix(orgUrl, "http://")
	} else {
		orgUrl = fmt.Sprintf("https://%v.%v", c.OrgName, c.Domain)
	}
	_, err := url.Parse(orgUrl)
	if err != nil {
		return nil, nil, fmt.Errorf("malformed Okta API URL (org_name+base_url value, or http_proxy value): %+v", err)
	}

	httpClient.Transport = apprefresh.InvalidateWrites(httpClient.Transport, c.AppReads)
	setters := []v5okta.ConfigSetter{
		v5okta.WithOrgUrl(orgUrl),
		v5okta.WithCache(false),
		v5okta.WithHttpClientPtr(httpClient),
		v5okta.WithRateLimitMaxBackOff(int64(c.MaxWait)),
		v5okta.WithRequestTimeout(int64(c.RequestTimeout)),
		v5okta.WithRateLimitMaxRetries(int32(c.RetryCount)),
		v5okta.WithUserAgentExtra(version.OktaTerraformProviderUserAgent),
	}
	// v3 client also needs http proxy explicitly set
	if c.HttpProxy != "" {
		_url, err := url.Parse(c.HttpProxy)
		if err != nil {
			return nil, nil, err
		}
		host := v5okta.WithProxyHost(_url.Hostname())
		setters = append(setters, host)

		sPort := _url.Port()
		if sPort == "" {
			sPort = "80"
		}
		iPort, err := strconv.Atoi(sPort)
		if err != nil {
			return nil, nil, err
		}
		port := v5okta.WithProxyPort(int32(iPort))
		setters = append(setters, port)
	}

	switch {
	case c.AccessToken != "":
		setters = append(
			setters,
			v5okta.WithToken(c.AccessToken), v5okta.WithAuthorizationMode("Bearer"),
		)

	case c.ApiToken != "":
		setters = append(
			setters,
			v5okta.WithToken(c.ApiToken), v5okta.WithAuthorizationMode("SSWS"),
		)

	case c.PrivateKey != "":
		setters = append(
			setters,
			v5okta.WithPrivateKey(c.PrivateKey), v5okta.WithPrivateKeyId(c.PrivateKeyId), v5okta.WithScopes(c.Scopes), v5okta.WithClientId(c.ClientID), v5okta.WithAuthorizationMode("PrivateKey"),
		)
	}

	if disableHTTPS {
		setters = append(setters, v5okta.WithTestingDisableHttpsCheck(true))
	}

	config, err := v5okta.NewConfiguration(setters...)
	if err != nil {
		return nil, nil, err
	}
	return config, nil, nil
}

func errHandler(resp *http.Response, err error, numTries int) (*http.Response, error) {
	if err != nil {
		return resp, err
	}
	defer resp.Body.Close()
	err = sdk.CheckResponseForError(resp)
	if err != nil {
		var oErr *sdk.Error
		if errors.As(err, &oErr) {
			oErr.ErrorSummary = fmt.Sprintf("%s, giving up after %d attempt(s)", oErr.ErrorSummary, numTries)
			return resp, oErr
		}
		return resp, fmt.Errorf("%v: giving up after %d attempt(s)", err, numTries)
	}
	return resp, nil
}

// setRetryPolicy configures how the retryable http client shared by the SDK
// clients decides to retry. For PrivateKey auth requests can carry a DPoP proof
// JWT, which Okta only accepts once, so those requests are never re-sent by the
// http client; the SDKs retry them with a new proof instead.
func setRetryPolicy(retryableClient *retryablehttp.Client, c *OktaAPIConfig) {
	if c.PrivateKey != "" {
		retryableClient.HTTPClient.Transport = &dpopErrorTransport{base: retryableClient.HTTPClient.Transport}
		retryableClient.CheckRetry = checkRetryDeferDPoP
		retryableClient.ErrorHandler = errHandlerPassThroughDPoP
	} else {
		retryableClient.ErrorHandler = errHandler
		retryableClient.CheckRetry = checkRetry
	}
}

// dpopRequestError marks a transport error for a request that carried a DPoP
// proof. CheckRetry only receives the error, not the request, so this is how it
// recognises connection errors on DPoP requests.
type dpopRequestError struct {
	err error
}

func (e *dpopRequestError) Error() string { return e.err.Error() }

func (e *dpopRequestError) Unwrap() error { return e.err }

// dpopErrorTransport wraps errors for requests that carry a DPoP proof in
// dpopRequestError.
type dpopErrorTransport struct {
	base http.RoundTripper
}

func (t *dpopErrorTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	resp, err := t.base.RoundTrip(req)
	if err != nil && hasDPoPProof(req) {
		return resp, &dpopRequestError{err: err}
	}
	return resp, err
}

// isDPoPRequest reports whether the request that produced resp carried a DPoP proof.
// PrivateKey auth only emits the Dpop header when the token endpoint returned a
// DPoP-bound access token, so this distinguishes orgs that enforce DPoP from ones
// that don't.
func isDPoPRequest(resp *http.Response) bool {
	return resp != nil && resp.Request != nil && hasDPoPProof(resp.Request)
}

func hasDPoPProof(req *http.Request) bool {
	return req != nil && req.Header.Get("Dpop") != ""
}

// checkRetryDeferDPoP never retries a request that carried a DPoP proof, whether
// it got a response or a connection error, so retryablehttp surfaces the result
// to the SDK, whose retry path regenerates the DPoP proof JWT with a fresh `jti`
// per RFC 9449. Re-sending the same proof fails with "The DPoP proof JWT has
// already been used". Non-DPoP requests flow through the standard checkRetry.
func checkRetryDeferDPoP(ctx context.Context, resp *http.Response, err error) (bool, error) {
	var dpopErr *dpopRequestError
	if isDPoPRequest(resp) || errors.As(err, &dpopErr) {
		return false, ctx.Err()
	}
	return checkRetry(ctx, resp, err)
}

// errHandlerPassThroughDPoP returns the raw response to a DPoP-bound request
// (body open) so the SDK can read it and decide whether to retry. Non-DPoP
// terminal cases delegate to errHandler for the usual SDK-error wrapping.
func errHandlerPassThroughDPoP(resp *http.Response, err error, numTries int) (*http.Response, error) {
	if err == nil && isDPoPRequest(resp) {
		return resp, nil
	}
	return errHandler(resp, err, numTries)
}

// Used to make http client retry on provided list of response status codes
//
// To enable this check, inject `retryOnStatusCodes` key into the context with list of status codes you want to retry on
//
//	ctx = context.WithValue(ctx, retryOnStatusCodes, []int{404, 409})
func checkRetry(ctx context.Context, resp *http.Response, err error) (bool, error) {
	// do not retry on context.Canceled or context.DeadlineExceeded
	if ctx.Err() != nil {
		return false, ctx.Err()
	}
	retryCodes, ok := ctx.Value(RetryOnStatusCodes).([]int)
	if ok && resp != nil && utils.ContainsInt(retryCodes, resp.StatusCode) {
		return true, nil
	}
	// don't retry on internal server errors
	if resp != nil && resp.StatusCode == http.StatusInternalServerError {
		return false, nil
	}
	return retryablehttp.DefaultRetryPolicy(ctx, resp, err)
}
