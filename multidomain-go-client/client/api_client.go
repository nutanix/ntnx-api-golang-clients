//The api client for multidomain's golang SDK
package client

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"github.com/hashicorp/go-retryablehttp"
	"github.com/sirupsen/logrus"
	"io"
	"mime"
	"mime/multipart"
	"net"
	"net/http"
	"net/http/httputil"
	"net/textproto"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const (
	basic      = "basic"
	eTag       = "ETag"
	ifMatch    = "If-Match"
	sdkVersion = "v4.4.b1"
)

var (
	jsonCheck               = regexp.MustCompile(`(?i:(?:application|text)/(?:vnd\.[^;]+\+)?json)`)
	xmlCheck                = regexp.MustCompile(`(?i:(?:application|text)/xml)`)
	uriCheck                = regexp.MustCompile(`/(?P<namespace>[-\w]+)/v\d+\.\d+(\.[a|b]\d+)?/(?P<suffix>.*)`)
	contentDispositionCheck = regexp.MustCompile("attachment;\\s*filename=\"(.*)\"")
	retryStatusList         = []int{408, 429, 503, 504}
	userAgent               = "Nutanix-multidomain/v4.4.3-beta.1"
)

/*
  API client to handle the client-server communication, and is invariant across implementations.

    Scheme (optional) : URI scheme for connecting to the cluster (HTTP or HTTPS using SSL/TLS) (default : https)
    Host (required) : Host IPV4, IPV6 or FQDN for all http request made by this client (default : localhost)
    Port (optional) : Port for the host to connect to make all http request (default : 9440)
    Username (required) : Username to connect to a cluster
    Password (required) : Password to connect to a cluster
    Debug (optional) : flag to enable debug logging (default : empty)
    VerifySSL (optional) : Verify SSL certificate of cluster (default: true)
    MaxRetryAttempts (optional) : Maximum number of retry attempts to be made at a time (default: 5)
    MaxRedirects (optional) : Maximum number of redirect attempts to be made at a time (default: 10)
    ReadTimeout (optional) : Read timeout for all operations (default: 30 sec)
    ConnectTimeout (optional) : Connection timeout for all operations (default: 30 sec)
    RetryInterval (optional) : Interval between successive retry attempts (default: 3 sec)
    DownloadDirectory (optional) : Directory location on local for files to download (default: Current Directory)
    DownloadChunkSize (optional) : Chunk size in bytes for files to download (default: 8*1024 bytes)
    LoggerFile (optional) : Log file to write activity logs. Has no effect while a custom logger is in use (set via SetLogger).
    AllowVersionNegotiation (optional) : Flag to enable version negotiation
*/
type ApiClient struct {
	Scheme                  string `json:"scheme,omitempty"`
	Host                    string `json:"host,omitempty"`
	Port                    int    `json:"port,omitempty"`
	Username                string `json:"username,omitempty"`
	Password                string `json:"password,omitempty"`
	Debug                   bool   `json:"debug,omitempty"`
	VerifySSL               bool
	Proxy                   *Proxy
	MaxRetryAttempts        int           `json:"maxRetryAttempts,omitempty"`
	MaxRedirects            int           `json:"maxRedirects,omitempty"`
	ReadTimeout             time.Duration `json:"readTimeout,omitempty"`
	ConnectTimeout          time.Duration `json:"connectTimeout,omitempty"`
	RetryInterval           time.Duration `json:"retryInterval,omitempty"`
	DownloadDirectory       string        `json:"downloadDirectory,omitempty"`
	DownloadChunkSize       int           `json:"downloadChunkSize,omitempty"`
	LoggerFile              string        `json:"loggerFile,omitempty"`
	AllowVersionNegotiation bool          `json:"allowVersionNegotiation,omitempty"`
	negotiatedVersion       string
	negotiationCompleted    bool
	defaultHeaders          map[string]string
	retryClient             *retryablehttp.Client
	httpClient              *http.Client
	dialer                  *net.Dialer
	authentication          map[string]interface{}
	cookie                  string
	refreshCookie           bool
	previousAuth            string
	basicAuth               *BasicAuth
	logger                  Logger
	customLoggerSet         bool

	// maxIdleConns controls the maximum number of idle (keep-alive)
	// connections across all hosts. Zero means no limit.
	maxIdleConns int

	// maxIdleConnsPerHost, if non-zero, controls the maximum idle
	// (keep-alive) connections to keep per-host. If zero,
	// DefaultMaxIdleConnsPerHost is used.
	maxIdleConnsPerHost int

	// maxConnsPerHost optionally limits the total number of
	// connections per host, including connections in the dialing,
	// active, and idle states. On limit violation, dials will block.
	// Zero means no limit.
	maxConnsPerHost int

	// idleConnTimeout is the maximum amount of time an idle
	// (keep-alive) connection will remain idle before closing itself.
	// Zero means no limit.
	idleConnTimeout time.Duration

	// Timeout for the time spent during TLS handshake
	tlsHandshakeTimeout time.Duration

	// additionalCAs holds PEM-encoded CA certificate(s) to trust
	additionalCAs         []byte
	isAdditionalCAChanged bool
}

// EmptyResponse represents a valid empty response (e.g., HTTP 204 No Content).
// It is used to distinguish between an expected empty response and an unexpected nil response.
type EmptyResponse struct{}

// Returns a newly generated ApiClient instance populated with default values
func NewApiClient() *ApiClient {

	basicAuth := new(BasicAuth)
	authentication := make(map[string]interface{})
	authentication["apiKeyAuthScheme"] = map[string]interface{}{
		"apiKey": new(APIKey),
		"in":     "header",
		"name":   "X-ntnx-api-key",
	}
	authentication["basicAuthScheme"] = basicAuth
	currentDirectory, _ := os.Getwd()

	a := &ApiClient{
		Scheme:                  "https",
		Host:                    "localhost",
		Port:                    9440,
		Debug:                   false,
		VerifySSL:               true,
		MaxRetryAttempts:        5,
		MaxRedirects:            10,
		ReadTimeout:             30 * time.Second,
		ConnectTimeout:          30 * time.Second,
		RetryInterval:           3 * time.Second,
		DownloadDirectory:       currentDirectory,
		DownloadChunkSize:       8 * 1024,
		maxIdleConns:            10,
		maxIdleConnsPerHost:     10,
		maxConnsPerHost:         100,
		idleConnTimeout:         90 * time.Second,
		tlsHandshakeTimeout:     10 * time.Second,
		defaultHeaders:          make(map[string]string),
		refreshCookie:           true,
		basicAuth:               basicAuth,
		authentication:          authentication,
		additionalCAs:           nil,
		isAdditionalCAChanged:   false,
		negotiatedVersion:       "",
		AllowVersionNegotiation: true,
		negotiationCompleted:    false,
	}

	a.setupClient()
	return a
}

// Adds a default header to current api client instance for all the HTTP calls.
func (a *ApiClient) AddDefaultHeader(headerName string, headerValue string) {
	if headerName == "Authorization" {
		a.cookie = ""
		a.refreshCookie = true
	}

	a.defaultHeaders[headerName] = headerValue
}

// CallApi makes the HTTP request with given options and returns the response body as a byte array.
//
// For multipart/form-data operations, the request body is pre-built and
// passed here as the body argument. In this case formParams is empty.
//
// For application/x-www-form-urlencoded operations, the body is nil and
// formParams holds the key/value pairs that this function URL-encodes.
//
// For application/json and other content types, the body is the raw
// request DTO and gets JSON-encoded internally.
func (a *ApiClient) CallApi(uri *string, httpMethod string, body interface{},
	queryParams url.Values, headerParams map[string]string, formParams url.Values,
	accepts []string, contentType []string, authNames []string) (interface{}, error) {
	return a.CallApiWithContext(context.Background(), uri, httpMethod, body, queryParams, headerParams,
		formParams, accepts, contentType, authNames)
}

// Makes the HTTP request with context and given options which returns response body as byte array.
func (a *ApiClient) CallApiWithContext(ctx context.Context, uri *string, httpMethod string, body interface{},
	queryParams url.Values, headerParams map[string]string, formParams url.Values,
	accepts []string, contentType []string, authNames []string) (interface{}, error) {
	if a.AllowVersionNegotiation && !a.negotiationCompleted {
		a.NegotiateVersion(authNames)
	}
	return a.callApiInternal(ctx, uri, httpMethod, body, queryParams, headerParams,
		formParams, accepts, contentType, authNames)
}

func (a *ApiClient) callApiInternal(ctx context.Context, uri *string, httpMethod string, body interface{},
	queryParams url.Values, headerParams map[string]string, formParams url.Values,
	accepts []string, contentType []string, authNames []string) (interface{}, error) {

	if a.negotiatedVersion != "" && a.negotiatedVersion != sdkVersion {
		if match, _ := regexp.MatchString(`v\d+\.\d+(\.[a|b]\d+)?`, a.negotiatedVersion); match {
			a.logger.Infof("Changing uri %s to negotiated version %s", *uri, a.negotiatedVersion)
			*uri = uriCheck.ReplaceAllString(*uri, fmt.Sprintf(`/${namespace}/%s/${suffix}`, a.negotiatedVersion))
		}
	}

	path := a.Scheme + "://" + a.Host + ":" + strconv.Itoa(a.Port) + *uri

	if headerParams["Authorization"] != "" {
		a.previousAuth = headerParams["Authorization"]
	}

	if a.defaultHeaders["Authorization"] != "" {
		a.previousAuth = a.defaultHeaders["Authorization"]
	}

	// set Content-Type header
	if headerParams["Content-Type"] == "" {
		httpContentType := a.selectHeaderContentType(contentType)
		if httpContentType != "" {
			headerParams["Content-Type"] = httpContentType
		}
	}

	// set Accept header
	if headerParams["Accept"] == "" {
		httpHeaderAccept := a.selectHeaderAccept(accepts)
		if httpHeaderAccept == "" {
			httpHeaderAccept = "application/json"
		}

		headerParams["Accept"] = httpHeaderAccept
	}

	// set NTNX-Request-Id header
	_, requestIdHeaderExists := headerParams["NTNX-Request-Id"]
	_, requestIdDefaultHeaderExists := a.defaultHeaders["NTNX-Request-Id"]
	if !requestIdHeaderExists && !requestIdDefaultHeaderExists {
		headerParams["NTNX-Request-Id"] = uuid.New().String()
	}

	bodyValue := reflect.ValueOf(body)
	if bodyValue.IsValid() && !bodyValue.IsNil() {
		addEtagReferenceToHeader(body, headerParams)
	}

	request, err := a.prepareRequest(ctx, path, httpMethod, body, headerParams, queryParams, formParams, authNames)
	if err != nil {
		a.logger.Error(err.Error())
		return nil, err
	}

	a.setupClient()

	if a.Debug {
		printBody := true
		if headerParams["Content-Type"] == "application/octet-stream" {
			printBody = false
		}
		dump, err := httputil.DumpRequestOut(request, printBody)
		if err != nil {
			a.logger.Debugf("Error while logging request details: %s", err.Error())
			return nil, err
		}
		a.logger.Debug(string(dump))
	} else {
		a.logger.Infof("%s %s", request.Method, request.URL.String())
	}

	response, err := a.httpClient.Do(request)

	// Retry one more time without the cookie but with basic auth header
	if response != nil && response.StatusCode == 401 && len(a.cookie) > 0 {
		a.logger.Debug("Retrying the request to refresh cookie...")
		request, _ = a.prepareRequest(ctx, path, httpMethod, body, headerParams, queryParams, formParams, authNames)
		a.refreshCookie = true
		if len(a.previousAuth) > 0 {
			request.Header["Authorization"] = []string{a.previousAuth}
		}
		delete(request.Header, "Cookie")

		dump, _ := httputil.DumpRequestOut(request, true)
		a.logger.Debug(string(dump))
		response, err = a.httpClient.Do(request)
	}

	// Retry one more time with X-Redirect-Token as cookie
	if response != nil && response.StatusCode == 302 {
		a.logger.Info("Retrying the request to follow the redirect...")
		if response.Header != nil && response.Header.Get("Location") != "" {
			location := response.Header.Get("Location")
			a.logger.Info("Redirecting to : " + location)
			request, _ = a.prepareRequest(ctx, location, httpMethod, body, headerParams, queryParams, formParams, authNames)
			if response.Header.Get("X-Redirect-Token") != "" {
				request.Header["Cookie"] = []string{response.Header.Get("X-Redirect-Token")}
			}
			response, err = a.httpClient.Do(request)
		}
	}

	if err != nil {
		a.logger.Error(err.Error())
		return nil, err
	}

	binaryMediaTypes := []string{"application/octet-stream", "application/pdf", "application/zip"}
	textMediaTypes := []string{"text/event-stream", "text/html", "text/xml", "text/csv", "text/javascript", "text/markdown", "text/vcard", "text/plain"}
	responseContentType, _, parseErr := mime.ParseMediaType(response.Header.Get("Content-Type"))
	if parseErr != nil {
		a.logger.Warnf("Failed to parse Content-Type header: %v", parseErr)
	}
	isBinaryResponse := response.Header != nil && a.Contains(binaryMediaTypes, responseContentType)
	isTextResponse := response.Header != nil && a.Contains(textMediaTypes, responseContentType)

	if a.Debug {
		printBody := true
		if isBinaryResponse {
			printBody = false
		}

		dump, err := httputil.DumpResponse(response, printBody)
		if err != nil {
			a.logger.Debugf("Error while logging response details: %s", err.Error())
			return nil, err
		}
		a.logger.Debug(string(dump))
	} else {
		a.logger.Infof("%s %s", response.Proto, response.Status)
	}

	if nil == response {
		msg := "Response is nil!"
		a.logger.Error(msg)
		return nil, ReportError(msg)
	}

	a.updateCookies(response)

	// Reset negotiation flags on 404 to allow future negotiation attempts
	if response.StatusCode == 404 {
		a.negotiationCompleted = false
		a.negotiatedVersion = ""
		a.logger.Errorf("Received 404 Not Found for request")
	}

	if response.StatusCode == 204 {
		response.Body.Close()
		return &EmptyResponse{}, nil
	}

	// Only hand back the raw *http.Response for binary/text content on successful
	// responses. Error responses (e.g. a 401 returned as text/plain by an upstream
	// proxy) must fall through to the status-code check below so they are surfaced
	// as a GenericOpenAPIError instead of being mistaken for a successful payload.
	if (isBinaryResponse || isTextResponse) && response.StatusCode >= 200 && response.StatusCode <= 209 {
		return response, nil
	}

	responseBody, err := io.ReadAll(response.Body)
	if err != nil {
		a.logger.Error(err.Error())
		return nil, err
	}
	response.Body.Close()
	response.Body = io.NopCloser(bytes.NewBuffer(responseBody))

	if !(200 <= response.StatusCode && response.StatusCode <= 209) {
		return nil, GenericOpenAPIError{
			Body:        responseBody,
			Status:      response.Status,
			ContentType: responseContentType,
		}
	} else {
		responseBody := addEtagReferenceToResponse(response.Header, responseBody)
		return responseBody, nil
	}
}

func (a *ApiClient) Contains(source []string, match string) bool {
	for _, item := range source {
		if item == match {
			return true
		}
	}
	return false
}

func (a *ApiClient) DownloadFile(response *http.Response) (*string, error) {
	var filePath string
	if len(response.Header.Get("Content-Disposition")) != 0 {
		filename := contentDispositionCheck.FindStringSubmatch(response.Header.Get("Content-Disposition"))
		if len(filename) == 2 {
			filePath = filepath.Join(a.DownloadDirectory, filename[1])
		}
	} else {
		filePath = filepath.Join(a.DownloadDirectory, strconv.FormatInt(time.Now().UnixNano(), 10))
	}

	ext := filepath.Ext(filePath)
	ts := time.Now().UTC().Format("2006-01-02T15:04:05.000")
	filePath = fmt.Sprintf("%s_%s%s", filePath[:len(filePath)-len(ext)], ts, ext)

	a.logger.Infof("Writing response content to file at %s", filePath)
	file, err := os.OpenFile(filePath, os.O_WRONLY|os.O_CREATE, 0755)
	defer file.Close()
	if err != nil {
		a.logger.Errorf("Could not create a file on local for downloading: %s", filePath)
		return nil, err
	}

	buf := make([]byte, a.DownloadChunkSize)
	written, err := io.CopyBuffer(file, response.Body, buf)

	if err != nil {
		a.logger.Errorf("Something went wrong while downloading the file at path %s: %s", filePath, err)
		return nil, err
	}

	a.logger.Infof("%d bytes written to file at %s", written, filePath)

	return &filePath, nil
}

// Get all authentications (key: authentication name, value: authentication)
func (a *ApiClient) GetAuthentications() map[string]interface{} {
	return a.authentication
}

// Get authentication for the given auth name (eg : basic, oauth, bearer, apiKey)
func (a *ApiClient) GetAuthentication(authName string) interface{} {
	return a.authentication[authName]
}

// Get fallback version negotiated with server
func (a *ApiClient) GetNegotiatedVersion() string {
	return a.negotiatedVersion
}

// Helper method to set username for the first HTTP basic authentication.
func (a *ApiClient) SetUserName(username string) {
	credsChanged := a.Username != username
	if credsChanged {
		a.Username = username
	}
	if a.basicAuth != nil && a.basicAuth.UserName != username {
		credsChanged = true
		a.basicAuth.UserName = username
	}
	if credsChanged {
		a.cookie = ""
		a.refreshCookie = true
		a.logger.Debug("Username changed, clearing existing cookie if any")
	}
}

// Helper method to set password for the first HTTP basic authentication
func (a *ApiClient) SetPassword(password string) {
	credsChanged := a.Password != password
	if credsChanged {
		a.Password = password
	}
	if a.basicAuth != nil && a.basicAuth.Password != password {
		credsChanged = true
		a.basicAuth.Password = password
	}
	if credsChanged {
		a.cookie = ""
		a.refreshCookie = true
		a.logger.Debug("Password changed, clearing existing cookie if any")
	}
}

// Helper method to set API key value for the first API key authentication
func (a *ApiClient) SetApiKey(key string) error {
	for _, value := range a.authentication {
		if auth, ok := value.(map[string]interface{}); ok {
			if apiKey, ok := auth["apiKey"].(*APIKey); ok {
				apiKey.Key = key
				return nil
			}
		}
	}

	return ReportError("No API key authentication is configured!")
}

// Helper method to set API key prefix for the first API key authentication
func (a *ApiClient) SetApiKeyPrefix(apiKeyPrefix string) error {
	for _, value := range a.authentication {
		if auth, ok := value.(map[string]interface{}); ok {
			if apiKey, ok := auth["apiKey"].(*APIKey); ok {
				apiKey.Prefix = apiKeyPrefix
				return nil
			}
		}
	}

	return ReportError("no API key authentication configured!")
}

// Helper method to set access token for the first OAuth2 authentication.
func (a *ApiClient) SetAccessToken(accessToken string) error {
	for _, value := range a.authentication {
		if auth, ok := value.(*OAuth); ok {
			auth.AccessToken = accessToken
			return nil
		}
	}
	return ReportError("no OAuth2 authentication configured!")
}

// SetLogger replaces the default logrus-based logger with any Logger-compatible implementation.
// Once called, LoggerFile and the Debug flag no longer control log output — the provided
// logger is fully in charge of its own destination, format, and level filtering.
// Use NopLogger{} to silence all SDK log output; passing nil is a no-op.
// SetLogger is not safe for concurrent use — call it before issuing requests.
func (a *ApiClient) SetLogger(logger Logger) {
	if logger == nil {
		return
	}
	a.logger = logger
	a.customLoggerSet = true
}

// ResetLogger removes the custom logger and restores the default logrus-based logger.
// LoggerFile and the Debug flag resume control of log output after this call.
// ResetLogger is not safe for concurrent use — call it before issuing requests.
func (a *ApiClient) ResetLogger() {
	a.customLoggerSet = false
	a.logger = nil
	configureLogger(a)
}

// Helper method to set maximum retry attempts.
// After the initial instantiation of ApiClient, maximum retry attempts must be modified only via this method
func (a *ApiClient) SetMaxRetryAttempts(maxRetryAttempts int) {
	a.MaxRetryAttempts = maxRetryAttempts
}

// Helper method to set maximum redirection attempts.
// After the initial instantiation of ApiClient, maximum redirection attempts must be modified only via this method
func (a *ApiClient) SetMaxRedirects(maxRedirects int) {
	a.MaxRedirects = maxRedirects
}

func getValidTimeout(dur time.Duration, apiClient *ApiClient) time.Duration {
	if dur <= 0 {
		dur = 30 * time.Second
	} else if dur > (180 * time.Minute) {
		dur = 180 * time.Minute
	}

	return dur
}

// Helper method to enable/disable SSL verification. By default, SSL verification is enabled.
//
// Please note that disabling SSL verification is not recommended and should only be done for test purposes.
func (a *ApiClient) SetVerifySSL(verifySSL bool) {
	a.VerifySSL = verifySSL
}

// Helper method to set retry back off period.
// After the initial instantiation of ApiClient, back off period must be modified only via this method
func (a *ApiClient) SetRetryIntervalInMilliSeconds(ms int) {
	a.RetryInterval = time.Duration(ms) * time.Millisecond
}

// SetHost sets the hostname for base URL and resets negotiation flags
func (a *ApiClient) SetHost(host string) {
	if a.Host == host {
		return
	}
	a.Host = host
	// Reset negotiation flags when host changes
	a.negotiationCompleted = false
	a.negotiatedVersion = ""
	// Clear cookie if hostname changed
	a.cookie = ""
	a.refreshCookie = true
	a.logger.Debug("Hostname changed, clearing existing cookie if any")
}

// SetAdditionalCACertificates sets CA certificate(s) from PEM-encoded bytes to be trusted
// in addition to the system certificate pool. Both single and multiple certificates in
// the PEM data are supported.
// Passing nil or empty bytes is equivalent to calling ClearAdditionalCertificates.
// Certificate validity is checked lazily during the next request; a warning is logged
// if the PEM data contains no valid certificates.
func (a *ApiClient) SetAdditionalCACertificates(certPEM []byte) error {
	if len(certPEM) == 0 {
		a.ClearAdditionalCertificates()
		a.logger.Warnf("SetAdditionalCACertificates: PEM-encoded certificates list is empty, hence CA certificates will be cleared from truststore")
		return nil
	}
	if bytes.Equal(a.additionalCAs, certPEM) {
		return nil
	}
	a.isAdditionalCAChanged = true
	a.additionalCAs = append([]byte(nil), certPEM...)
	return nil
}

// ClearAdditionalCertificates removes any previously set additional CA certificates.
// Safe to call when no additional certificates are configured.
func (a *ApiClient) ClearAdditionalCertificates() {
	if a.additionalCAs == nil {
		return
	}
	a.additionalCAs = nil
	a.isAdditionalCAChanged = true
}

func (a *ApiClient) setupClient() {
	var isRetryClientModified = false
	retryClientValue := reflect.ValueOf(a.retryClient)
	if !retryClientValue.IsValid() || retryClientValue.IsNil() {
		a.retryClient = retryablehttp.NewClient()
		isRetryClientModified = true
	}

	// Configure logger based on current configuration
	configureLogger(a)

	// Initialize/modify retryable http client's transport based on current configuration
	var transport = a.retryClient.HTTPClient.Transport.(*http.Transport)

	// Build TLS config with additional CAs if needed
	tlsConfig := &tls.Config{
		InsecureSkipVerify: !a.VerifySSL,
	}

	// Add additional CA certificates if any are configured
	if len(a.additionalCAs) > 0 {
		rootCAs, err := x509.SystemCertPool()
		if err != nil {
			rootCAs = x509.NewCertPool()
		}
		if ok := rootCAs.AppendCertsFromPEM(a.additionalCAs); !ok {
			a.logger.Errorf("SetAdditionalCACertificates: no valid PEM-encoded certificates found, additional CA certificates will not be applied")
		}
		tlsConfig.RootCAs = rootCAs
	}

	if isRetryClientModified || transport.TLSClientConfig == nil || transport.TLSClientConfig.InsecureSkipVerify != !a.VerifySSL ||
		a.isAdditionalCAChanged || a.dialer == nil || a.dialer.Timeout != a.ConnectTimeout {
		a.dialer = &net.Dialer{
			Timeout: getValidTimeout(a.ConnectTimeout, a),
		}
		transport := &http.Transport{
			DialContext:           a.dialer.DialContext,
			TLSClientConfig:       tlsConfig,
			MaxIdleConns:          a.maxIdleConns,
			MaxIdleConnsPerHost:   a.maxIdleConnsPerHost,
			MaxConnsPerHost:       a.maxConnsPerHost,
			IdleConnTimeout:       a.idleConnTimeout,
			TLSHandshakeTimeout:   a.tlsHandshakeTimeout,
			ExpectContinueTimeout: 1 * time.Second,
		}

		// Configure proxy settings
		if (a.Proxy != nil) && (*a.Proxy != Proxy{}) {
			path := a.Proxy.Host
			if a.Proxy.Port != 0 {
				path = path + ":" + strconv.Itoa(a.Proxy.Port)
			}
			transport.Proxy = http.ProxyURL(&url.URL{
				Scheme: a.Proxy.Scheme,
				User:   url.UserPassword(a.Proxy.Username, a.Proxy.Password),
				Host:   path,
			})
		}

		a.retryClient.HTTPClient.Transport = transport
		isRetryClientModified = true
		a.isAdditionalCAChanged = false
	}

	if a.retryClient.RetryMax != a.MaxRetryAttempts ||
		a.retryClient.RetryWaitMax != a.RetryInterval ||
		a.retryClient.CheckRetry == nil {
		isRetryClientModified = true
	}

	a.retryClient.RetryMax = a.MaxRetryAttempts
	a.retryClient.RetryWaitMax = a.RetryInterval
	a.retryClient.CheckRetry = retryPolicy

	if isRetryClientModified {
		// Create a standard http client from the retryablehttp client
		a.httpClient = a.retryClient.StandardClient()
	}

	// Set total timeout for the http client
	a.httpClient.Timeout = getValidTimeout(a.ConnectTimeout, a) + a.tlsHandshakeTimeout + getValidTimeout(a.ReadTimeout, a)

	// Set the check redirect function to avoid automatic redirection
	a.httpClient.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		return http.ErrUseLastResponse
	}

	// Set the variables within the nested retryable http client
	t, ok := a.httpClient.Transport.(*retryablehttp.RoundTripper)
	if ok {
		t.Client.HTTPClient.Timeout = a.httpClient.Timeout
		t.Client.HTTPClient.CheckRedirect = a.httpClient.CheckRedirect
	}
}

func configureLogger(a *ApiClient) {
	if a.retryClient != nil {
		if a.customLoggerSet {
			// Route retryablehttp retry/backoff messages through the custom logger.
			a.retryClient.Logger = &leveledAdapter{l: a.logger}
		} else {
			a.retryClient.Logger = nil
		}
	}

	if a.customLoggerSet {
		return
	}

	logLevel := logrus.InfoLevel
	if a.Debug {
		logLevel = logrus.DebugLevel
	}

	var output io.Writer
	if a.LoggerFile == "" {
		output = os.Stderr
	} else {
		f, _ := os.OpenFile(a.LoggerFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0777)
		output = io.MultiWriter(os.Stderr, f)
	}

	if a.logger == nil {
		a.logger = &logrus.Logger{
			Out:   output,
			Level: logLevel,
			Formatter: &myFormatter{
				logrus.TextFormatter{
					FullTimestamp:          true,
					TimestampFormat:        "2006-01-02 15:04:05.000Z",
					ForceColors:            true,
					DisableLevelTruncation: true,
				},
			},
		}
	} else {
		if l, ok := a.logger.(*logrus.Logger); ok {
			l.Out = output
			l.Level = logLevel
		}
	}
}

// Custom formatter for logrus
type myFormatter struct {
	logrus.TextFormatter
}

// Format function implementation for the Formatter interface of logrus
func (f *myFormatter) Format(entry *logrus.Entry) ([]byte, error) {
	// Modify the log entry time to UTC
	entry.Time = entry.Time.UTC()

	var b *bytes.Buffer

	if entry.Buffer != nil {
		b = entry.Buffer
	} else {
		b = &bytes.Buffer{}
	}

	b.WriteString(entry.Time.Format(f.TimestampFormat))
	b.WriteByte(' ')
	b.WriteString(strings.ToUpper(entry.Level.String()))

	if entry.Message != "" {
		b.WriteString(" - ")
		b.WriteString(entry.Message)
	}

	if len(entry.Data) > 0 {
		b.WriteString(" || ")
	}

	for key, value := range entry.Data {
		b.WriteString(key)
		b.WriteByte('=')
		fmt.Fprint(b, value)
		b.WriteString(", ")
	}

	b.WriteByte('\n')
	return b.Bytes(), nil
}

// Select a content type from the available list.
func (a *ApiClient) selectHeaderContentType(contentTypes []string) string {
	if len(contentTypes) == 0 {
		return ""
	}
	if contains(contentTypes, "application/json") {
		return "application/json"
	}
	return contentTypes[0] // use the first content type specified in 'consumes'
}

// Join all accept types and return
func (a *ApiClient) selectHeaderAccept(accepts []string) string {
	if len(accepts) == 0 {
		return ""
	}

	return strings.Join(accepts, ",")
}

// Build the request
func (a *ApiClient) prepareRequest(
	ctx context.Context,
	path string, method string,
	postBody interface{},
	headerParams map[string]string,
	queryParams url.Values,
	formParams url.Values,
	authNames []string) (localVarRequest *http.Request, err error) {

	var body *bytes.Buffer

	// Detect postBody type and post.
	postBodyValue := reflect.ValueOf(postBody)
	if postBodyValue.IsValid() && !postBodyValue.IsNil() {
		contentType := headerParams["Content-Type"]
		if contentType == "" {
			contentType = detectContentType(postBody)
			headerParams["Content-Type"] = contentType
		}

		if headerParams["Content-Type"] != "application/octet-stream" {
			body, err = setBody(postBody, contentType)
			if err != nil {
				return nil, err
			}
		}
	}

	if strings.HasPrefix(headerParams["Content-Type"], "application/x-www-form-urlencoded") && len(formParams) > 0 {
		if body != nil {
			return nil, errors.New("Cannot specify postBody and x-www-form-urlencoded form at the same time.")
		}
		// For application/x-www-form-urlencoded, complex form values are raw
		// JSON strings that get URL-encoded as-is.
		body = &bytes.Buffer{}
		body.WriteString(formParams.Encode())
		// Set Content-Length
		headerParams["Content-Length"] = fmt.Sprintf("%d", body.Len())
	}

	// Setup path and query parameters
	url, err := url.Parse(path)
	if err != nil {
		return nil, err
	}

	// Adding Query Param
	query := url.Query()
	for k, v := range queryParams {
		for _, iv := range v {
			query.Add(k, iv)
		}
	}

	// Encode the parameters.
	url.RawQuery = query.Encode()

	// Generate a new request
	if postBodyValue.IsValid() && !postBodyValue.IsNil() && headerParams["Content-Type"] == "application/octet-stream" {
		fileTypeBody, _ := postBody.(*os.File)
		localVarRequest, err = http.NewRequest(method, url.String(), fileTypeBody)
	} else if body != nil {
		localVarRequest, err = http.NewRequest(method, url.String(), body)
	} else {
		localVarRequest, err = http.NewRequest(method, url.String(), nil)
	}

	if err != nil {
		return nil, err
	}

	// add header parameters, if any
	if len(headerParams) > 0 {
		headers := http.Header{}
		for h, v := range headerParams {
			headers[h] = []string{v}
		}
		localVarRequest.Header = headers
	}

	// Add the user agent to the request.
	localVarRequest.Header["User-Agent"] = []string{userAgent}

	// Set the context to the request
	if ctx != nil {
		localVarRequest = localVarRequest.WithContext(ctx)
	} else {
		a.logger.Warnf("Context is nil. Using background context.")
	}

	// Authentication
	a.SetUserName(a.Username)
	a.SetPassword(a.Password)
	for _, authName := range authNames {
		// Basic HTTP authentication
		if auth, ok := a.authentication[authName].(*BasicAuth); ok {
			if auth.UserName != "" && auth.Password != "" {
				localVarRequest.SetBasicAuth(auth.UserName, auth.Password)
			}
			// API Key authentication
		} else if auth, ok := a.authentication[authName].(map[string]interface{}); ok {
			var key string
			if apiKey, ok := auth["apiKey"].(*APIKey); ok && apiKey.Prefix != "" {
				key = apiKey.Prefix + " " + apiKey.Key
			} else {
				key = apiKey.Key
			}

			if key != "" {
				if auth["in"] == "header" {
					localVarRequest.Header[auth["name"].(string)] = []string{key}
				}

				if auth["in"] == "query" {
					queries := localVarRequest.URL.Query()
					queries.Add(auth["name"].(string), key)
					localVarRequest.URL.RawQuery = queries.Encode()
				}
			}
			// OAuth or Bearer authentication
		} else if auth, ok := a.authentication[authName].(*OAuth); ok {
			localVarRequest.Header["Authorization"] = []string{"Bearer " + auth.AccessToken}
		} else {
			return nil, ReportError("unknown authentication type: %s", authName)
		}
	}

	for header, value := range a.defaultHeaders {
		localVarRequest.Header[header] = []string{value}
	}

	a.previousAuth = localVarRequest.Header.Get("Authorization")

	// Add the cookie to the request if it exists and refreshCookie is false.
	// Use username/password when cookie is not set or when we need to refresh cookie
	if len(a.cookie) > 0 && !a.refreshCookie {
		localVarRequest.Header["Cookie"] = []string{a.cookie}
		delete(localVarRequest.Header, "Authorization")
	}

	// Add content length to request
	if localVarRequest.Header.Get("Content-Length") != "" {
		contentLengthInt64, _ := strconv.ParseInt(localVarRequest.Header.Get("Content-Length"), 10, 64)
		localVarRequest.ContentLength = contentLengthInt64
	}

	return localVarRequest, nil
}

func (a *ApiClient) performNegotiationBetweenVersions(sdk string, server string) string {
	if len(sdk) == 0 || len(server) == 0 {
		return sdk
	}
	sdkProps := a.getVersionDetails(sdk)
	serverProps := a.getVersionDetails(server)
	// if major version is different, then do not negotiate
	// maintain sdk version
	if sdkProps["family"] != serverProps["family"] {
		a.logger.Info("\nCannot negotiate versions with different major versions\n")
		return sdk
	}
	// if sdk version is smaller than highest server version, then maintain sdk version
	if a.isSmallerMinorVersion(sdkProps, serverProps) {
		return sdk
	}
	// since sdk version is higher than highest server version, use server version
	return server
}

func (a *ApiClient) isSmallerMinorVersion(p1 map[string]string, p2 map[string]string) bool {
	// if revision different, then compare revision
	p1Revision, _ := strconv.Atoi(p1["revision"])
	p2Revision, _ := strconv.Atoi(p2["revision"])
	if p1Revision != p2Revision {
		return p1Revision < p2Revision
	}
	// revision is same, so compare version_type (release_type + release_type_revision)
	if p1["versionType"] == "released" {
		return false
	}
	p1ReleaseType := p1["versionType"][0:1]
	p2ReleaseType := p2["versionType"][0:1]
	p1ReleaseTypeRevision, _ := strconv.Atoi(p1["versionType"][1:])
	p2ReleaseTypeRevision, _ := strconv.Atoi(p2["versionType"][1:])
	if p2["versionType"] == "released" {
		p2ReleaseTypeRevision = 0
	}
	if p1ReleaseType == p2ReleaseType {
		// release type is same, so compare release type revision
		return p1ReleaseTypeRevision < p2ReleaseTypeRevision
	}
	// release type is different, so alpha must be smallest and released must be largest
	return p1ReleaseType == "a" || p2["versionType"] == "released"
}

func (a *ApiClient) getVersionDetails(version string) map[string]string {
	ret := make(map[string]string)
	if version == "unversioned" {
		ret["family"] = "unversioned"
		ret["versionType"] = "released"
	} else {
		versionParts := strings.Split(version, ".")
		if versionParts[0] == "unversioned" {
			ret["family"] = "unversioned"
			ret["versionType"] = versionParts[1]
		} else {
			ret["family"] = versionParts[0][1:]
			ret["revision"] = versionParts[1]
			if len(versionParts) == 2 {
				ret["versionType"] = "released"
			} else {
				ret["versionType"] = versionParts[2]
			}
		}
	}
	return ret
}

// Trigger OPTIONS API call and version negotiation manually
func (a *ApiClient) NegotiateVersion(authNames []string) {
	path := new(string)
	*path = "/api/multidomain/unversioned/info"
	response, err := a.callApiInternal(context.Background(), path, http.MethodOptions, nil, url.Values{}, make(map[string]string),
		url.Values{}, []string{}, []string{"application/json"}, authNames)
	if nil == err {
		if _, ok := response.(*EmptyResponse); ok {
			a.logger.Errorf("Could not fetch supported versions from server: received empty 204 response")
			a.negotiatedVersion = ""
			a.negotiationCompleted = false
			return
		}
		unmarshalledResp := make(map[string]interface{})
		err = json.Unmarshal(response.([]byte), &unmarshalledResp)
		if nil == err {
			if data, ok1 := unmarshalledResp["data"].(string); ok1 {
				minimumSupportedVersion := "v4.2"

				// Check if server version is below minimum supported version
				if a.isSmallerMinorVersion(a.getVersionDetails(data), a.getVersionDetails(minimumSupportedVersion)) {
					a.logger.Warnf("Server version %s is below minimum supported version %s. Version negotiation will not be performed.", data, minimumSupportedVersion)
					a.negotiatedVersion = ""
					a.negotiationCompleted = false
					return
				}

				a.negotiatedVersion = a.performNegotiationBetweenVersions(sdkVersion, data)
				a.logger.Infof("Negotiated Version with server : %s", a.negotiatedVersion)
				a.negotiationCompleted = true
				return
			} else {
				a.logger.Errorf("Could not fetch supported versions from server")
				a.negotiatedVersion = ""
				a.negotiationCompleted = false
			}
		} else {
			a.logger.Errorf("Could not unmarshal response from server")
			a.negotiatedVersion = ""
			a.negotiationCompleted = false
		}
	} else {
		a.logger.Errorf("Could not fetch supported versions from server with error : %s", err)
		a.negotiatedVersion = ""
		a.negotiationCompleted = false
	}
}

// RetryPolicy provides a callback for Client.CheckRetry, specifies retry on
// error codes mentioned in RetryStatusList
func retryPolicy(ctx context.Context, resp *http.Response, err error) (bool, error) {
	if err != nil {
		return false, err
	}
	for _, status := range retryStatusList {
		if resp.StatusCode == status {
			return true, nil
		}
	}
	return false, nil
}

// Case-insensitive match for finding an item in the list.
func contains(haystack []string, needle string) bool {
	for _, a := range haystack {
		if strings.ToLower(a) == strings.ToLower(needle) {
			return true
		}
	}
	return false
}

// Figure out `Request.Body` content type for request header
func detectContentType(body interface{}) string {
	contentType := "text/plain; charset=utf-8"
	kind := reflect.TypeOf(body).Kind()

	switch kind {
	case reflect.Struct, reflect.Map, reflect.Ptr:
		contentType = "application/json; charset=utf-8"
	case reflect.String:
		contentType = "text/plain; charset=utf-8"
	default:
		if b, ok := body.([]byte); ok {
			contentType = http.DetectContentType(b)
		} else if kind == reflect.Slice {
			contentType = "application/json; charset=utf-8"
		}
	}

	return contentType
}

// Read ETag and add it to If-Match header
func addEtagReferenceToHeader(body interface{}, headerParams map[string]string) {
	if reflect.ValueOf(body).Elem().Kind() == reflect.Struct {
		if reserved := reflect.ValueOf(body).Elem().FieldByName("Reserved_"); reserved.IsValid() {
			reservedMap := reserved.Interface().(map[string]interface{})
			if etag, etagOk := reservedMap[eTag].(string); etagOk {
				headerParams[ifMatch] = etag
			}
		}
	}
}

// Get ETag from an object if exists, otherwise returns empty string.
// The ETag is usually provided in the response of the GET API calls, which can further be used in other HTTP operations.
func (a *ApiClient) GetEtag(object interface{}) string {
	var reserved reflect.Value
	if reflect.TypeOf(object).Kind() == reflect.Struct {
		reserved = reflect.ValueOf(object).FieldByName("Reserved_")
	} else if reflect.TypeOf(object).Kind() == reflect.Interface || reflect.TypeOf(object).Kind() == reflect.Ptr {
		reserved = reflect.ValueOf(object).Elem().FieldByName("Reserved_")
	} else {
		a.logger.Warnf("Unrecognized input type %s for %s to retrieve etag!", reflect.TypeOf(object).Kind(), object)
		return ""
	}

	if reserved.IsValid() {
		etagKey := strings.ToLower(eTag)
		reservedMap := reserved.Interface().(map[string]interface{})
		for k, v := range reservedMap {
			if strings.ToLower(k) == etagKey {
				return v.(string)
			}
		}
	}

	return ""
}

// Read ETag and add it to response
func addEtagReferenceToResponse(headers http.Header, body []byte) []byte {
	etag := headers.Get(eTag)
	if etag == "" {
		etag = headers.Get("X-Ntnx-Etag")
	}
	if etag != "" {
		responseMap := map[string]interface{}{}
		json.Unmarshal(body, &responseMap)
		if r, ok := responseMap["$reserved"].(map[string]interface{}); ok {
			r[eTag] = etag
			if d, ok := responseMap["data"].(map[string]interface{}); ok {
				if r2, ok := d["$reserved"].(map[string]interface{}); ok {
					r2[eTag] = etag
					m, _ := json.Marshal(responseMap)
					return m
				}
			} else if dList, ok := responseMap["data"].([]interface{}); ok {
				for _, d := range dList {
					if d, ok := d.(map[string]interface{}); ok {
						if r3, ok := d["$reserved"].(map[string]interface{}); ok {
							r3[eTag] = etag
						}
					}
				}
				m, _ := json.Marshal(responseMap)
				return m
			}
		}
	}
	return body
}

// Set request body from an interface{}
func setBody(body interface{}, contentType string) (bodyBuf *bytes.Buffer, err error) {
	if nil == bodyBuf {
		bodyBuf = &bytes.Buffer{}
	}

	if reader, ok := body.(io.Reader); ok {
		_, err = bodyBuf.ReadFrom(reader)
	} else if fp, ok := body.(**os.File); ok {
		_, err = bodyBuf.ReadFrom(*fp)
	} else if b, ok := body.([]byte); ok {
		_, err = bodyBuf.Write(b)
	} else if s, ok := body.(string); ok {
		_, err = bodyBuf.WriteString(s)
	} else if s, ok := body.(*string); ok {
		_, err = bodyBuf.WriteString(*s)
	} else if jsonCheck.MatchString(contentType) {
		err = json.NewEncoder(bodyBuf).Encode(body)
	} else if xmlCheck.MatchString(contentType) {
		err = xml.NewEncoder(bodyBuf).Encode(body)
	}

	if err != nil {
		return nil, err
	}

	if bodyBuf.Len() == 0 {
		err = fmt.Errorf("Invalid body type %s\n", contentType)
		return nil, err
	}
	return bodyBuf, nil
}

// Set Cookie information to reuse in subsequent requests for a valid response
func (a *ApiClient) updateCookies(response *http.Response) {
	if a.refreshCookie {
		cookiesList := response.Header["Set-Cookie"]
		if len(cookiesList) > 0 {
			cookieFromResponse := ""
			for _, value := range cookiesList {
				finalCookie := strings.SplitN(value, ";", 2)[0]
				if strings.Contains(finalCookie, "=") {
					finalCookie = strings.TrimSpace(finalCookie)
				} else {
					finalCookie = ""
				}

				if finalCookie != "" {
					cookieFromResponse += finalCookie + ";"
				}
			}

			// Remove trailing ";"
			if cookieFromResponse != "" {
				cookieFromResponse = strings.TrimSuffix(cookieFromResponse, ";")
			}

			a.cookie = cookieFromResponse
			a.refreshCookie = false
		}
	}
}

// Provides basic http authentication to a request passed via context using ContextBasicAuth
type BasicAuth struct {
	UserName string `json:"userName,omitempty"`
	Password string `json:"password,omitempty"`
}

/*
  Configuration for the Proxy Server that requests are to be routed through.

    Scheme: URI Scheme for connecting to the proxy ("http", "https" or "socks5")
    Host: Host of the proxy to which the client will connect to
    Port: Port of the proxy to which the client will connect to
    Username: Username to connect to the proxy
    Password: Password to connect to the proxy
*/
type Proxy struct {
	Username string `json:"username,omitempty"`
	Password string `json:"password,omitempty"`
	Scheme   string `json:"scheme,omitempty"`
	Host     string `json:"host,omitempty"`
	Port     int    `json:"port,omitempty"`
}

// Provides API key based authentication to a request passed via context using ContextAPIKey
type APIKey struct {
	Key    string
	Prefix string
}

// Provides OAuth authentication
type OAuth struct {
	AccessToken string
}

// Provides access to the body (error), status, content type and model on returned errors.
type GenericOpenAPIError struct {
	Body        []byte
	Model       interface{}
	Status      string
	ContentType string
}

// Returns non-empty string if there was an error.
func (e GenericOpenAPIError) Error() string {
	return string(e.Body)
}

// Returns the response content type of the error body (e.g. "application/json",
// "text/plain", "text/html"). May be empty if the response had no parsable
// Content-Type header.
func (e GenericOpenAPIError) GetContentType() string {
	return e.ContentType
}

// Returns deserialized response body if compatible with GenericOpenAPIError.Model
func (e GenericOpenAPIError) DeserializedModel() interface{} {
	err := json.Unmarshal(e.Body, e.Model)
	if err != nil {
		return nil
	}
	return e.Model
}

// Convert interface{} parameters to string, using a delimiter if format is provided.
func ParameterToString(obj interface{}, collectionFormat string) string {
	var delimiter string

	switch collectionFormat {
	case "pipes":
		delimiter = "|"
	case "ssv":
		delimiter = " "
	case "tsv":
		delimiter = "\t"
	case "csv":
		delimiter = ","
	}

	if reflect.TypeOf(obj).Kind() == reflect.Slice {
		return strings.Trim(strings.Replace(fmt.Sprint(obj), " ", delimiter, -1), "[]")
	} else if isEnumType(obj) {
		return getEnumValue(obj)
	} else if t, ok := obj.(time.Time); ok {
		return t.Format(time.RFC3339)
	}

	return fmt.Sprintf("%v", obj)
}

// Helper function to get the value of an enum
func getEnumValue(v interface{}) string {
	value := reflect.ValueOf(v)
	if value.IsValid() {
		// Change method name if model mustache changes enum method
		method := value.MethodByName("GetName")
		if method.IsValid() {
			values := method.Call(nil)
			if values != nil && len(values) == 1 {
				return values[0].String()
			}
		}

	}

	return ""
}

// Helper function to check if this is an enum type
func isEnumType(v interface{}) bool {
	t := reflect.TypeOf(v)
	// Check if the type is an integer type
	if t != nil && (t.Kind() == reflect.Int || t.Kind() == reflect.Int8 || t.Kind() == reflect.Int16 || t.Kind() == reflect.Int32 || t.Kind() == reflect.Int64) {
		return t.Kind().String() != t.Name() && t.ConvertibleTo(reflect.TypeOf(t.Name()))
	}
	return false
}

// Helper for converting interface{} parameters to json strings.
func ParameterToJson(obj interface{}) (string, error) {
	jsonBuf, err := json.Marshal(obj)
	if err != nil {
		return "", err
	}
	return string(jsonBuf), err
}

// MultipartFile bundles the bytes and filename of a file form field
type MultipartFile struct {
	FileName string
	Content  []byte
}

// BuildMultipartBody assembles a multipart/form-data request body from three
// kinds of fields:
//   - textFields: plain text form fields (primitives, enums, etc.)
//   - jsonFields: complex values that are sent as JSON parts with
//     Content-Type: application/json
//   - fileFields: file uploads
//
// It returns the assembled body and the full Content-Type header value
// (including the boundary directive).
func BuildMultipartBody(
	textFields map[string]string,
	jsonFields map[string]interface{},
	fileFields map[string]MultipartFile,
) (*bytes.Buffer, string, error) {
	body := &bytes.Buffer{}
	w := multipart.NewWriter(body)

	for name, value := range textFields {
		if err := w.WriteField(name, value); err != nil {
			return nil, "", err
		}
	}

	for name, value := range jsonFields {
		jsonStr, err := ParameterToJson(value)
		if err != nil {
			return nil, "", err
		}
		h := make(textproto.MIMEHeader)
		h.Set("Content-Disposition", fmt.Sprintf(`form-data; name=%q`, name))
		h.Set("Content-Type", "application/json")
		pw, err := w.CreatePart(h)
		if err != nil {
			return nil, "", err
		}
		if _, err := pw.Write([]byte(jsonStr)); err != nil {
			return nil, "", err
		}
	}

	for name, file := range fileFields {
		pw, err := w.CreateFormFile(name, file.FileName)
		if err != nil {
			return nil, "", err
		}
		if _, err := pw.Write(file.Content); err != nil {
			return nil, "", err
		}
	}

	if err := w.Close(); err != nil {
		return nil, "", err
	}
	return body, w.FormDataContentType(), nil
}

// Prevent trying to import "fmt"
func ReportError(format string, b ...interface{}) error {
	return fmt.Errorf(format, b...)
}

// Logger is the interface for SDK log output. Any implementation that provides these
// eight methods is compatible. github.com/sirupsen/logrus (*logrus.Logger) satisfies
// this interface directly with no adapter required.
//
// For libraries that use a different API, write a thin adapter:
//
//	type myAdapter struct{ l *zap.SugaredLogger }
//	func (a *myAdapter) Debug(args ...interface{})                 { a.l.Debug(args...) }
//	func (a *myAdapter) Info(args ...interface{})                  { a.l.Info(args...) }
//	func (a *myAdapter) Warn(args ...interface{})                  { a.l.Warn(args...) }
//	func (a *myAdapter) Error(args ...interface{})                 { a.l.Error(args...) }
//	func (a *myAdapter) Debugf(f string, args ...interface{})      { a.l.Debugf(f, args...) }
//	func (a *myAdapter) Infof(f string, args ...interface{})       { a.l.Infof(f, args...) }
//	func (a *myAdapter) Warnf(f string, args ...interface{})       { a.l.Warnf(f, args...) }
//	func (a *myAdapter) Errorf(f string, args ...interface{})      { a.l.Errorf(f, args...) }
type Logger interface {
	Debug(args ...interface{})
	Info(args ...interface{})
	Warn(args ...interface{})
	Error(args ...interface{})
	Debugf(format string, args ...interface{})
	Infof(format string, args ...interface{})
	Warnf(format string, args ...interface{})
	Errorf(format string, args ...interface{})
}

// Compile-time assertion: *logrus.Logger must always satisfy Logger.
var _ Logger = (*logrus.Logger)(nil)

// NopLogger is a Logger implementation that silently discards all log output.
// Pass it to SetLogger to suppress all SDK logging.
type NopLogger struct{}

func (NopLogger) Debug(args ...interface{})                 {}
func (NopLogger) Info(args ...interface{})                  {}
func (NopLogger) Warn(args ...interface{})                  {}
func (NopLogger) Error(args ...interface{})                 {}
func (NopLogger) Debugf(format string, args ...interface{}) {}
func (NopLogger) Infof(format string, args ...interface{})  {}
func (NopLogger) Warnf(format string, args ...interface{})  {}
func (NopLogger) Errorf(format string, args ...interface{}) {}

// leveledAdapter bridges the Logger interface to retryablehttp's LeveledLogger so that
// retry and backoff messages flow through the custom logger when one is set.
type leveledAdapter struct{ l Logger }

func (a *leveledAdapter) Error(msg string, keysAndValues ...interface{}) {
	a.l.Error(append([]interface{}{msg}, keysAndValues...)...)
}
func (a *leveledAdapter) Info(msg string, keysAndValues ...interface{}) {
	a.l.Info(append([]interface{}{msg}, keysAndValues...)...)
}
func (a *leveledAdapter) Debug(msg string, keysAndValues ...interface{}) {
	a.l.Debug(append([]interface{}{msg}, keysAndValues...)...)
}
func (a *leveledAdapter) Warn(msg string, keysAndValues ...interface{}) {
	a.l.Warn(append([]interface{}{msg}, keysAndValues...)...)
}

// Compile-time assertions: This will check if leveledAdapter implements all required methods
//	for logger interfaces.
var _ retryablehttp.LeveledLogger = (*leveledAdapter)(nil)
