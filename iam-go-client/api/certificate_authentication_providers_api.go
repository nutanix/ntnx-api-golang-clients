package api

import (
	"context"
	"encoding/json"
	"github.com/nutanix/ntnx-api-golang-clients/iam-go-client/v4/client"
	import3 "github.com/nutanix/ntnx-api-golang-clients/iam-go-client/v4/models/common/v1/response"
	import4 "github.com/nutanix/ntnx-api-golang-clients/iam-go-client/v4/models/iam/v4/authn"
	import5 "github.com/nutanix/ntnx-api-golang-clients/iam-go-client/v4/models/iam/v4/request/certificateauthenticationproviders"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type CertificateAuthenticationProvidersApi struct {
	ApiClient     *client.ApiClient
	headersToSkip map[string]bool
	ServiceClient *CertificateAuthenticationProvidersServiceApi
}

type CertificateAuthenticationProvidersServiceApi struct {
	ApiClient     *client.ApiClient
	headersToSkip map[string]bool
}

func NewCertificateAuthenticationProvidersApi(apiClient *client.ApiClient) *CertificateAuthenticationProvidersApi {
	if apiClient == nil {
		apiClient = client.NewApiClient()
	}

	a := &CertificateAuthenticationProvidersApi{
		ApiClient: apiClient,
	}

	headers := []string{"authorization", "cookie", "host", "user-agent"}
	a.headersToSkip = make(map[string]bool)
	for _, header := range headers {
		a.headersToSkip[header] = true
	}

	a.ServiceClient = NewCertificateAuthenticationProvidersServiceApi(a.ApiClient)

	return a
}

func NewCertificateAuthenticationProvidersServiceApi(apiClient *client.ApiClient) *CertificateAuthenticationProvidersServiceApi {
	if apiClient == nil {
		apiClient = client.NewApiClient()
	}

	a := &CertificateAuthenticationProvidersServiceApi{
		ApiClient: apiClient,
	}

	headers := []string{"authorization", "cookie", "host", "user-agent"}
	a.headersToSkip = make(map[string]bool)
	for _, header := range headers {
		a.headersToSkip[header] = true
	}

	return a
}

// Creates a certificate-based authentication provider.
func (api *CertificateAuthenticationProvidersApi) CreateCertAuthProvider(clientCaChain *string, caCertFileName *string, isCertAuthEnabled *bool, name *string, isCacEnabled *bool, dirSvcExtID *string, certRevocationInfo *import4.CertRevocationInfo, createdBy *string, projectExtId *string, tenantId *string, createdTime *time.Time, links *[]import3.ApiLink, lastUpdatedTime *time.Time, extId *string, isSharedWithAllProjects *bool, args ...map[string]interface{}) (*import4.CreateCertAuthProviderApiResponse, error) {
	if api.ServiceClient == nil {
		api.ServiceClient = NewCertificateAuthenticationProvidersServiceApi(api.ApiClient)
	}
	return api.ServiceClient.CreateCertAuthProvider(context.Background(), &import5.CreateCertAuthProviderRequest{
		ClientCaChain:           clientCaChain,
		CaCertFileName:          caCertFileName,
		IsCertAuthEnabled:       isCertAuthEnabled,
		Name:                    name,
		IsCacEnabled:            isCacEnabled,
		DirSvcExtID:             dirSvcExtID,
		CertRevocationInfo:      certRevocationInfo,
		CreatedBy:               createdBy,
		ProjectExtId:            projectExtId,
		TenantId:                tenantId,
		CreatedTime:             createdTime,
		Links:                   links,
		LastUpdatedTime:         lastUpdatedTime,
		ExtId:                   extId,
		IsSharedWithAllProjects: isSharedWithAllProjects,
	}, args...)
}

// Creates a certificate-based authentication provider.
func (api *CertificateAuthenticationProvidersServiceApi) CreateCertAuthProvider(ctx context.Context, request *import5.CreateCertAuthProviderRequest, args ...map[string]interface{}) (*import4.CreateCertAuthProviderApiResponse, error) {
	argMap := make(map[string]interface{})
	if len(args) > 0 {
		argMap = args[0]
	}

	uri := "/api/iam/v4.1.b3/authn/cert-auth-providers"

	// verify the required parameter 'clientCaChain' is set
	if nil == request.ClientCaChain {
		return nil, client.ReportError("clientCaChain is required and must be specified")
	}
	// verify the required parameter 'caCertFileName' is set
	if nil == request.CaCertFileName {
		return nil, client.ReportError("caCertFileName is required and must be specified")
	}
	// verify the required parameter 'isCertAuthEnabled' is set
	if nil == request.IsCertAuthEnabled {
		return nil, client.ReportError("isCertAuthEnabled is required and must be specified")
	}
	// verify the required parameter 'name' is set
	if nil == request.Name {
		return nil, client.ReportError("name is required and must be specified")
	}
	// verify the required parameter 'isCacEnabled' is set
	if nil == request.IsCacEnabled {
		return nil, client.ReportError("isCacEnabled is required and must be specified")
	}

	headerParams := make(map[string]string)
	queryParams := url.Values{}
	formParams := url.Values{}

	// to determine the Content-Type header
	contentTypes := []string{"multipart/form-data"}

	// to determine the Accept header
	accepts := []string{"application/json"}

	// Headers provided explicitly on operation takes precedence
	for headerKey, value := range argMap {
		// Skip platform generated headers
		if !api.headersToSkip[strings.ToLower(headerKey)] {
			if value != nil {
				if headerValue, headerValueOk := value.(*string); headerValueOk {
					headerParams[headerKey] = *headerValue
				}
			}
		}
	}

	multipartTextFields := map[string]string{}
	multipartJsonFields := map[string]interface{}{}
	multipartFileFields := map[string]client.MultipartFile{}
	multipartTextFields["clientCaChain"] = client.ParameterToString(*request.ClientCaChain, "")
	if request.DirSvcExtID != nil {
		multipartTextFields["dirSvcExtID"] = client.ParameterToString(*request.DirSvcExtID, "")
	}
	if request.CertRevocationInfo != nil {
		multipartJsonFields["certRevocationInfo"] = *request.CertRevocationInfo
	}
	multipartTextFields["caCertFileName"] = client.ParameterToString(*request.CaCertFileName, "")
	multipartTextFields["isCertAuthEnabled"] = client.ParameterToString(*request.IsCertAuthEnabled, "")
	if request.CreatedBy != nil {
		multipartTextFields["createdBy"] = client.ParameterToString(*request.CreatedBy, "")
	}
	if request.ProjectExtId != nil {
		multipartTextFields["projectExtId"] = client.ParameterToString(*request.ProjectExtId, "")
	}
	if request.TenantId != nil {
		multipartTextFields["tenantId"] = client.ParameterToString(*request.TenantId, "")
	}
	multipartTextFields["name"] = client.ParameterToString(*request.Name, "")
	if request.CreatedTime != nil {
		multipartTextFields["createdTime"] = client.ParameterToString(*request.CreatedTime, "")
	}
	if request.Links != nil {
		multipartJsonFields["links"] = *request.Links
	}
	multipartTextFields["isCacEnabled"] = client.ParameterToString(*request.IsCacEnabled, "")
	if request.LastUpdatedTime != nil {
		multipartTextFields["lastUpdatedTime"] = client.ParameterToString(*request.LastUpdatedTime, "")
	}
	if request.ExtId != nil {
		multipartTextFields["extId"] = client.ParameterToString(*request.ExtId, "")
	}
	if request.IsSharedWithAllProjects != nil {
		multipartTextFields["isSharedWithAllProjects"] = client.ParameterToString(*request.IsSharedWithAllProjects, "")
	}
	multipartBody, multipartContentType, err := client.BuildMultipartBody(multipartTextFields, multipartJsonFields, multipartFileFields)
	if err != nil {
		return nil, err
	}
	headerParams["Content-Type"] = multipartContentType

	authNames := []string{"apiKeyAuthScheme", "basicAuthScheme"}

	apiClientResponse, err := api.ApiClient.CallApiWithContext(ctx, &uri, http.MethodPost, multipartBody, queryParams, headerParams, formParams, accepts, contentTypes, authNames)
	if nil != err || nil == apiClientResponse {
		return nil, err
	}
	if _, ok := apiClientResponse.(*client.EmptyResponse); ok {
		return nil, nil
	}

	// Response is already []byte (JSON content)
	unmarshalledResp := new(import4.CreateCertAuthProviderApiResponse)
	if err = json.Unmarshal(apiClientResponse.([]byte), &unmarshalledResp); err != nil {
		return nil, err
	}
	return unmarshalledResp, err
}

// Deletes a certificate-based authentication provider configuration for the given UUID.
func (api *CertificateAuthenticationProvidersApi) DeleteCertAuthProviderById(extId *string, args ...map[string]interface{}) (*import4.DeleteCertAuthProviderApiResponse, error) {
	if api.ServiceClient == nil {
		api.ServiceClient = NewCertificateAuthenticationProvidersServiceApi(api.ApiClient)
	}
	return api.ServiceClient.DeleteCertAuthProviderById(context.Background(), &import5.DeleteCertAuthProviderByIdRequest{
		ExtId: extId,
	}, args...)
}

// Deletes a certificate-based authentication provider configuration for the given UUID.
func (api *CertificateAuthenticationProvidersServiceApi) DeleteCertAuthProviderById(ctx context.Context, request *import5.DeleteCertAuthProviderByIdRequest, args ...map[string]interface{}) (*import4.DeleteCertAuthProviderApiResponse, error) {
	argMap := make(map[string]interface{})
	if len(args) > 0 {
		argMap = args[0]
	}

	uri := "/api/iam/v4.1.b3/authn/cert-auth-providers/{extId}"

	// verify the required parameter 'extId' is set
	if nil == request.ExtId {
		return nil, client.ReportError("extId is required and must be specified")
	}

	// Path Params
	uri = strings.Replace(uri, "{"+"extId"+"}", url.PathEscape(client.ParameterToString(*request.ExtId, "")), -1)
	headerParams := make(map[string]string)
	queryParams := url.Values{}
	formParams := url.Values{}

	// to determine the Content-Type header
	contentTypes := []string{}

	// to determine the Accept header
	accepts := []string{"application/json"}

	// Headers provided explicitly on operation takes precedence
	for headerKey, value := range argMap {
		// Skip platform generated headers
		if !api.headersToSkip[strings.ToLower(headerKey)] {
			if value != nil {
				if headerValue, headerValueOk := value.(*string); headerValueOk {
					headerParams[headerKey] = *headerValue
				}
			}
		}
	}

	authNames := []string{"apiKeyAuthScheme", "basicAuthScheme"}

	apiClientResponse, err := api.ApiClient.CallApiWithContext(ctx, &uri, http.MethodDelete, nil, queryParams, headerParams, formParams, accepts, contentTypes, authNames)
	if nil != err || nil == apiClientResponse {
		return nil, err
	}
	if _, ok := apiClientResponse.(*client.EmptyResponse); ok {
		return nil, nil
	}

	// Response is already []byte (JSON content)
	unmarshalledResp := new(import4.DeleteCertAuthProviderApiResponse)
	if err = json.Unmarshal(apiClientResponse.([]byte), &unmarshalledResp); err != nil {
		return nil, err
	}
	return unmarshalledResp, err
}

// Fetches a certificate-based authentication provider by its UUID.
func (api *CertificateAuthenticationProvidersApi) GetCertAuthProviderById(extId *string, args ...map[string]interface{}) (*import4.GetCertAuthProviderApiResponse, error) {
	if api.ServiceClient == nil {
		api.ServiceClient = NewCertificateAuthenticationProvidersServiceApi(api.ApiClient)
	}
	return api.ServiceClient.GetCertAuthProviderById(context.Background(), &import5.GetCertAuthProviderByIdRequest{
		ExtId: extId,
	}, args...)
}

// Fetches a certificate-based authentication provider by its UUID.
func (api *CertificateAuthenticationProvidersServiceApi) GetCertAuthProviderById(ctx context.Context, request *import5.GetCertAuthProviderByIdRequest, args ...map[string]interface{}) (*import4.GetCertAuthProviderApiResponse, error) {
	argMap := make(map[string]interface{})
	if len(args) > 0 {
		argMap = args[0]
	}

	uri := "/api/iam/v4.1.b3/authn/cert-auth-providers/{extId}"

	// verify the required parameter 'extId' is set
	if nil == request.ExtId {
		return nil, client.ReportError("extId is required and must be specified")
	}

	// Path Params
	uri = strings.Replace(uri, "{"+"extId"+"}", url.PathEscape(client.ParameterToString(*request.ExtId, "")), -1)
	headerParams := make(map[string]string)
	queryParams := url.Values{}
	formParams := url.Values{}

	// to determine the Content-Type header
	contentTypes := []string{}

	// to determine the Accept header
	accepts := []string{"application/json"}

	// Headers provided explicitly on operation takes precedence
	for headerKey, value := range argMap {
		// Skip platform generated headers
		if !api.headersToSkip[strings.ToLower(headerKey)] {
			if value != nil {
				if headerValue, headerValueOk := value.(*string); headerValueOk {
					headerParams[headerKey] = *headerValue
				}
			}
		}
	}

	authNames := []string{"apiKeyAuthScheme", "basicAuthScheme"}

	apiClientResponse, err := api.ApiClient.CallApiWithContext(ctx, &uri, http.MethodGet, nil, queryParams, headerParams, formParams, accepts, contentTypes, authNames)
	if nil != err || nil == apiClientResponse {
		return nil, err
	}
	if _, ok := apiClientResponse.(*client.EmptyResponse); ok {
		return nil, nil
	}

	// Response is already []byte (JSON content)
	unmarshalledResp := new(import4.GetCertAuthProviderApiResponse)
	if err = json.Unmarshal(apiClientResponse.([]byte), &unmarshalledResp); err != nil {
		return nil, err
	}
	return unmarshalledResp, err
}

// Lists all configured certificate-based authentication providers.
func (api *CertificateAuthenticationProvidersApi) ListCertAuthProviders(page_ *int, limit_ *int, args ...map[string]interface{}) (*import4.ListCertAuthProvidersApiResponse, error) {
	if api.ServiceClient == nil {
		api.ServiceClient = NewCertificateAuthenticationProvidersServiceApi(api.ApiClient)
	}
	return api.ServiceClient.ListCertAuthProviders(context.Background(), &import5.ListCertAuthProvidersRequest{
		Page_:  page_,
		Limit_: limit_,
	}, args...)
}

// Lists all configured certificate-based authentication providers.
func (api *CertificateAuthenticationProvidersServiceApi) ListCertAuthProviders(ctx context.Context, request *import5.ListCertAuthProvidersRequest, args ...map[string]interface{}) (*import4.ListCertAuthProvidersApiResponse, error) {
	argMap := make(map[string]interface{})
	if len(args) > 0 {
		argMap = args[0]
	}

	uri := "/api/iam/v4.1.b3/authn/cert-auth-providers"

	headerParams := make(map[string]string)
	queryParams := url.Values{}
	formParams := url.Values{}

	// to determine the Content-Type header
	contentTypes := []string{}

	// to determine the Accept header
	accepts := []string{"application/json"}

	// Query Params
	if request.Page_ != nil {
		queryParams.Add("$page", client.ParameterToString(*request.Page_, ""))
	}
	if request.Limit_ != nil {
		queryParams.Add("$limit", client.ParameterToString(*request.Limit_, ""))
	}
	// Headers provided explicitly on operation takes precedence
	for headerKey, value := range argMap {
		// Skip platform generated headers
		if !api.headersToSkip[strings.ToLower(headerKey)] {
			if value != nil {
				if headerValue, headerValueOk := value.(*string); headerValueOk {
					headerParams[headerKey] = *headerValue
				}
			}
		}
	}

	authNames := []string{"apiKeyAuthScheme", "basicAuthScheme"}

	apiClientResponse, err := api.ApiClient.CallApiWithContext(ctx, &uri, http.MethodGet, nil, queryParams, headerParams, formParams, accepts, contentTypes, authNames)
	if nil != err || nil == apiClientResponse {
		return nil, err
	}
	if _, ok := apiClientResponse.(*client.EmptyResponse); ok {
		return nil, nil
	}

	// Response is already []byte (JSON content)
	unmarshalledResp := new(import4.ListCertAuthProvidersApiResponse)
	if err = json.Unmarshal(apiClientResponse.([]byte), &unmarshalledResp); err != nil {
		return nil, err
	}
	return unmarshalledResp, err
}

// Updates a certificate-based authentication provider configuration.
func (api *CertificateAuthenticationProvidersApi) UpdateCertAuthProviderById(extId *string, clientCaChain *string, caCertFileName *string, isCertAuthEnabled *bool, name *string, isCacEnabled *bool, dirSvcExtID *string, certRevocationInfo *import4.CertRevocationInfo, createdBy *string, projectExtId *string, tenantId *string, createdTime *time.Time, links *[]import3.ApiLink, lastUpdatedTime *time.Time, extId2 *string, isSharedWithAllProjects *bool, args ...map[string]interface{}) (*import4.UpdateCertAuthProviderApiResponse, error) {
	if api.ServiceClient == nil {
		api.ServiceClient = NewCertificateAuthenticationProvidersServiceApi(api.ApiClient)
	}
	return api.ServiceClient.UpdateCertAuthProviderById(context.Background(), &import5.UpdateCertAuthProviderByIdRequest{
		ExtId:                   extId,
		ClientCaChain:           clientCaChain,
		CaCertFileName:          caCertFileName,
		IsCertAuthEnabled:       isCertAuthEnabled,
		Name:                    name,
		IsCacEnabled:            isCacEnabled,
		DirSvcExtID:             dirSvcExtID,
		CertRevocationInfo:      certRevocationInfo,
		CreatedBy:               createdBy,
		ProjectExtId:            projectExtId,
		TenantId:                tenantId,
		CreatedTime:             createdTime,
		Links:                   links,
		LastUpdatedTime:         lastUpdatedTime,
		ExtId2:                  extId2,
		IsSharedWithAllProjects: isSharedWithAllProjects,
	}, args...)
}

// Updates a certificate-based authentication provider configuration.
func (api *CertificateAuthenticationProvidersServiceApi) UpdateCertAuthProviderById(ctx context.Context, request *import5.UpdateCertAuthProviderByIdRequest, args ...map[string]interface{}) (*import4.UpdateCertAuthProviderApiResponse, error) {
	argMap := make(map[string]interface{})
	if len(args) > 0 {
		argMap = args[0]
	}

	uri := "/api/iam/v4.1.b3/authn/cert-auth-providers/{extId}"

	// verify the required parameter 'extId' is set
	if nil == request.ExtId {
		return nil, client.ReportError("extId is required and must be specified")
	}
	// verify the required parameter 'clientCaChain' is set
	if nil == request.ClientCaChain {
		return nil, client.ReportError("clientCaChain is required and must be specified")
	}
	// verify the required parameter 'caCertFileName' is set
	if nil == request.CaCertFileName {
		return nil, client.ReportError("caCertFileName is required and must be specified")
	}
	// verify the required parameter 'isCertAuthEnabled' is set
	if nil == request.IsCertAuthEnabled {
		return nil, client.ReportError("isCertAuthEnabled is required and must be specified")
	}
	// verify the required parameter 'name' is set
	if nil == request.Name {
		return nil, client.ReportError("name is required and must be specified")
	}
	// verify the required parameter 'isCacEnabled' is set
	if nil == request.IsCacEnabled {
		return nil, client.ReportError("isCacEnabled is required and must be specified")
	}

	// Path Params
	uri = strings.Replace(uri, "{"+"extId"+"}", url.PathEscape(client.ParameterToString(*request.ExtId, "")), -1)
	headerParams := make(map[string]string)
	queryParams := url.Values{}
	formParams := url.Values{}

	// to determine the Content-Type header
	contentTypes := []string{"multipart/form-data"}

	// to determine the Accept header
	accepts := []string{"application/json"}

	// Headers provided explicitly on operation takes precedence
	for headerKey, value := range argMap {
		// Skip platform generated headers
		if !api.headersToSkip[strings.ToLower(headerKey)] {
			if value != nil {
				if headerValue, headerValueOk := value.(*string); headerValueOk {
					headerParams[headerKey] = *headerValue
				}
			}
		}
	}

	multipartTextFields := map[string]string{}
	multipartJsonFields := map[string]interface{}{}
	multipartFileFields := map[string]client.MultipartFile{}
	multipartTextFields["clientCaChain"] = client.ParameterToString(*request.ClientCaChain, "")
	if request.DirSvcExtID != nil {
		multipartTextFields["dirSvcExtID"] = client.ParameterToString(*request.DirSvcExtID, "")
	}
	if request.CertRevocationInfo != nil {
		multipartJsonFields["certRevocationInfo"] = *request.CertRevocationInfo
	}
	multipartTextFields["caCertFileName"] = client.ParameterToString(*request.CaCertFileName, "")
	multipartTextFields["isCertAuthEnabled"] = client.ParameterToString(*request.IsCertAuthEnabled, "")
	if request.CreatedBy != nil {
		multipartTextFields["createdBy"] = client.ParameterToString(*request.CreatedBy, "")
	}
	if request.ProjectExtId != nil {
		multipartTextFields["projectExtId"] = client.ParameterToString(*request.ProjectExtId, "")
	}
	if request.TenantId != nil {
		multipartTextFields["tenantId"] = client.ParameterToString(*request.TenantId, "")
	}
	multipartTextFields["name"] = client.ParameterToString(*request.Name, "")
	if request.CreatedTime != nil {
		multipartTextFields["createdTime"] = client.ParameterToString(*request.CreatedTime, "")
	}
	if request.Links != nil {
		multipartJsonFields["links"] = *request.Links
	}
	multipartTextFields["isCacEnabled"] = client.ParameterToString(*request.IsCacEnabled, "")
	if request.LastUpdatedTime != nil {
		multipartTextFields["lastUpdatedTime"] = client.ParameterToString(*request.LastUpdatedTime, "")
	}
	if request.ExtId2 != nil {
		multipartTextFields["extId"] = client.ParameterToString(*request.ExtId2, "")
	}
	if request.IsSharedWithAllProjects != nil {
		multipartTextFields["isSharedWithAllProjects"] = client.ParameterToString(*request.IsSharedWithAllProjects, "")
	}
	multipartBody, multipartContentType, err := client.BuildMultipartBody(multipartTextFields, multipartJsonFields, multipartFileFields)
	if err != nil {
		return nil, err
	}
	headerParams["Content-Type"] = multipartContentType

	authNames := []string{"apiKeyAuthScheme", "basicAuthScheme"}

	apiClientResponse, err := api.ApiClient.CallApiWithContext(ctx, &uri, http.MethodPut, multipartBody, queryParams, headerParams, formParams, accepts, contentTypes, authNames)
	if nil != err || nil == apiClientResponse {
		return nil, err
	}
	if _, ok := apiClientResponse.(*client.EmptyResponse); ok {
		return nil, nil
	}

	// Response is already []byte (JSON content)
	unmarshalledResp := new(import4.UpdateCertAuthProviderApiResponse)
	if err = json.Unmarshal(apiClientResponse.([]byte), &unmarshalledResp); err != nil {
		return nil, err
	}
	return unmarshalledResp, err
}
