/*
 * Generated file models/licensing/v4/config/config_model.go.
 *
 * Product version: 4.4.3
 *
 * Part of the Nutanix Licensing APIs
 *
 * (c) 2026 Nutanix Inc.  All rights reserved
 *
 */

/*
  Configure licenses.Report allowances and violations
*/
package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	import2 "github.com/nutanix/ntnx-api-golang-clients/licensing-go-client/v4/models/common/v1/response"
	import1 "github.com/nutanix/ntnx-api-golang-clients/licensing-go-client/v4/models/licensing/v4/error"
	import3 "github.com/nutanix/ntnx-api-golang-clients/licensing-go-client/v4/models/prism/v4/config"
	"time"
)

/*
REST response for all response codes in API path /licensing/v4.4/config/license-keys Post operation
*/
type AddLicenseKeyApiResponse struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	/*

	 */DataItemDiscriminator_ *string                            `json:"$dataItemDiscriminator,omitempty"`
	Data                      *OneOfAddLicenseKeyApiResponseData `json:"data,omitempty"`
	Metadata                  *import2.ApiResponseMetadata       `json:"metadata,omitempty"`
}

func (p *AddLicenseKeyApiResponse) MarshalJSON() ([]byte, error) {
	// Create Alias to avoid infinite recursion
	type Alias AddLicenseKeyApiResponse

	// Step 1: Marshal the known fields
	known, err := json.Marshal(Alias(*p))
	if err != nil {
		return nil, err
	}

	// Step 2: Convert known to map for merging
	var knownMap map[string]interface{}
	if err := json.Unmarshal(known, &knownMap); err != nil {
		return nil, err
	}
	delete(knownMap, "$unknownFields")

	// Step 3: Merge unknown fields
	for k, v := range p.UnknownFields_ {
		knownMap[k] = v
	}

	// Step 4: Marshal final merged map
	return json.Marshal(knownMap)
}

func (p *AddLicenseKeyApiResponse) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias AddLicenseKeyApiResponse
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewAddLicenseKeyApiResponse()

	if known.ObjectType_ != nil {
		p.ObjectType_ = known.ObjectType_
	}
	if known.Reserved_ != nil {
		p.Reserved_ = known.Reserved_
	}
	if known.UnknownFields_ != nil {
		p.UnknownFields_ = known.UnknownFields_
	}
	if known.DataItemDiscriminator_ != nil {
		p.DataItemDiscriminator_ = known.DataItemDiscriminator_
	}
	if known.Data != nil {
		p.Data = known.Data
	}
	if known.Metadata != nil {
		p.Metadata = known.Metadata
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "$dataItemDiscriminator")
	delete(allFields, "data")
	delete(allFields, "metadata")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewAddLicenseKeyApiResponse() *AddLicenseKeyApiResponse {
	p := new(AddLicenseKeyApiResponse)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "licensing.v4.config.AddLicenseKeyApiResponse"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

func (p *AddLicenseKeyApiResponse) GetData() interface{} {
	if nil == p.Data {
		return nil
	}
	return p.Data.GetValue()
}

func (p *AddLicenseKeyApiResponse) SetData(v interface{}) error {
	if nil == p.Data {
		p.Data = NewOneOfAddLicenseKeyApiResponseData()
	}
	e := p.Data.SetValue(v)
	if nil == e {
		if nil == p.DataItemDiscriminator_ {
			p.DataItemDiscriminator_ = new(string)
		}
		*p.DataItemDiscriminator_ = *p.Data.Discriminator
	}
	return e
}

type AddLicenseKeyDryRunApiResponse struct {
	ObjectType_      *string                 `json:"$objectType,omitempty"`
	Reserved_        map[string]interface{}  `json:"$reserved,omitempty"`
	UnknownFields_   map[string]interface{}  `json:"$unknownFields,omitempty"`
	Status           *DryRunStatus           `json:"status,omitempty"`
	Summary          *LicenseKey             `json:"summary,omitempty"`
	ValidationResult *DryRunValidationResult `json:"validationResult,omitempty"`
}

func (p *AddLicenseKeyDryRunApiResponse) MarshalJSON() ([]byte, error) {
	// Create Alias to avoid infinite recursion
	type Alias AddLicenseKeyDryRunApiResponse

	// Step 1: Marshal the known fields
	known, err := json.Marshal(Alias(*p))
	if err != nil {
		return nil, err
	}

	// Step 2: Convert known to map for merging
	var knownMap map[string]interface{}
	if err := json.Unmarshal(known, &knownMap); err != nil {
		return nil, err
	}
	delete(knownMap, "$unknownFields")

	// Step 3: Merge unknown fields
	for k, v := range p.UnknownFields_ {
		knownMap[k] = v
	}

	// Step 4: Marshal final merged map
	return json.Marshal(knownMap)
}

func (p *AddLicenseKeyDryRunApiResponse) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias AddLicenseKeyDryRunApiResponse
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewAddLicenseKeyDryRunApiResponse()

	if known.ObjectType_ != nil {
		p.ObjectType_ = known.ObjectType_
	}
	if known.Reserved_ != nil {
		p.Reserved_ = known.Reserved_
	}
	if known.UnknownFields_ != nil {
		p.UnknownFields_ = known.UnknownFields_
	}
	if known.Status != nil {
		p.Status = known.Status
	}
	if known.Summary != nil {
		p.Summary = known.Summary
	}
	if known.ValidationResult != nil {
		p.ValidationResult = known.ValidationResult
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "status")
	delete(allFields, "summary")
	delete(allFields, "validationResult")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewAddLicenseKeyDryRunApiResponse() *AddLicenseKeyDryRunApiResponse {
	p := new(AddLicenseKeyDryRunApiResponse)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "licensing.v4.config.AddLicenseKeyDryRunApiResponse"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

/*
Model representing allowance details.
*/
type Allowance struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	/*
	  Attribute for capturing a collection of allowance details
	*/Details []AllowanceDetail `json:"details,omitempty"`
	/*
	  A globally unique identifier of an instance that is suitable for external consumption.
	*/ExtId *string `json:"extId,omitempty"`
	/*
	  True value indicates cluster UUID represents Prism Central otherwise Prism Element.
	*/IsMulticluster *bool `json:"isMulticluster,omitempty"`
	/*
	  A HATEOAS style link for the response.  Each link contains a user-friendly name identifying the link and an address for retrieving the particular resource.
	*/Links []import2.ApiLink `json:"links,omitempty"`
	/*
	  Indicates feature name like Application Monitoring.
	*/Name *string `json:"name,omitempty"`
	/*
	  A globally unique identifier that represents the tenant that owns this entity. The system automatically assigns it, and it and is immutable from an API consumer perspective (some use cases may cause this ID to change - For instance, a use case may require the transfer of ownership of the entity, but these cases are handled automatically on the server).
	*/TenantId *string      `json:"tenantId,omitempty"`
	Type       *ClusterType `json:"type,omitempty"`
}

func (p *Allowance) MarshalJSON() ([]byte, error) {
	// Create Alias to avoid infinite recursion
	type Alias Allowance

	// Step 1: Marshal the known fields
	known, err := json.Marshal(Alias(*p))
	if err != nil {
		return nil, err
	}

	// Step 2: Convert known to map for merging
	var knownMap map[string]interface{}
	if err := json.Unmarshal(known, &knownMap); err != nil {
		return nil, err
	}
	delete(knownMap, "$unknownFields")

	// Step 3: Merge unknown fields
	for k, v := range p.UnknownFields_ {
		knownMap[k] = v
	}

	// Step 4: Marshal final merged map
	return json.Marshal(knownMap)
}

func (p *Allowance) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias Allowance
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewAllowance()

	if known.ObjectType_ != nil {
		p.ObjectType_ = known.ObjectType_
	}
	if known.Reserved_ != nil {
		p.Reserved_ = known.Reserved_
	}
	if known.UnknownFields_ != nil {
		p.UnknownFields_ = known.UnknownFields_
	}
	if known.Details != nil {
		p.Details = known.Details
	}
	if known.ExtId != nil {
		p.ExtId = known.ExtId
	}
	if known.IsMulticluster != nil {
		p.IsMulticluster = known.IsMulticluster
	}
	if known.Links != nil {
		p.Links = known.Links
	}
	if known.Name != nil {
		p.Name = known.Name
	}
	if known.TenantId != nil {
		p.TenantId = known.TenantId
	}
	if known.Type != nil {
		p.Type = known.Type
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "details")
	delete(allFields, "extId")
	delete(allFields, "isMulticluster")
	delete(allFields, "links")
	delete(allFields, "name")
	delete(allFields, "tenantId")
	delete(allFields, "type")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewAllowance() *Allowance {
	p := new(Allowance)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "licensing.v4.config.Allowance"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

/*
Model representing allowance details.
*/
type AllowanceDetail struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	/*
	  Indicates feature ID like MAX_NODES, APP_MONITORING.
	*/FeatureId *string `json:"featureId,omitempty"`
	Scope       *Scope  `json:"scope,omitempty"`
	/*
	  Attribute for feature value. For boolean, it will be true/false.For integer it will be any numeric value. True value indicates the feature is available to use.
	*/Value   *string    `json:"value,omitempty"`
	ValueType *ValueType `json:"valueType,omitempty"`
}

func (p *AllowanceDetail) MarshalJSON() ([]byte, error) {
	// Create Alias to avoid infinite recursion
	type Alias AllowanceDetail

	// Step 1: Marshal the known fields
	known, err := json.Marshal(Alias(*p))
	if err != nil {
		return nil, err
	}

	// Step 2: Convert known to map for merging
	var knownMap map[string]interface{}
	if err := json.Unmarshal(known, &knownMap); err != nil {
		return nil, err
	}
	delete(knownMap, "$unknownFields")

	// Step 3: Merge unknown fields
	for k, v := range p.UnknownFields_ {
		knownMap[k] = v
	}

	// Step 4: Marshal final merged map
	return json.Marshal(knownMap)
}

func (p *AllowanceDetail) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias AllowanceDetail
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewAllowanceDetail()

	if known.ObjectType_ != nil {
		p.ObjectType_ = known.ObjectType_
	}
	if known.Reserved_ != nil {
		p.Reserved_ = known.Reserved_
	}
	if known.UnknownFields_ != nil {
		p.UnknownFields_ = known.UnknownFields_
	}
	if known.FeatureId != nil {
		p.FeatureId = known.FeatureId
	}
	if known.Scope != nil {
		p.Scope = known.Scope
	}
	if known.Value != nil {
		p.Value = known.Value
	}
	if known.ValueType != nil {
		p.ValueType = known.ValueType
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "featureId")
	delete(allFields, "scope")
	delete(allFields, "value")
	delete(allFields, "valueType")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewAllowanceDetail() *AllowanceDetail {
	p := new(AllowanceDetail)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "licensing.v4.config.AllowanceDetail"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

type AllowanceDetailProjection struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	/*
	  Indicates feature ID like MAX_NODES, APP_MONITORING.
	*/FeatureId *string `json:"featureId,omitempty"`
	Scope       *Scope  `json:"scope,omitempty"`
	/*
	  Attribute for feature value. For boolean, it will be true/false.For integer it will be any numeric value. True value indicates the feature is available to use.
	*/Value   *string    `json:"value,omitempty"`
	ValueType *ValueType `json:"valueType,omitempty"`
}

func (p *AllowanceDetailProjection) MarshalJSON() ([]byte, error) {
	// Create Alias to avoid infinite recursion
	type Alias AllowanceDetailProjection

	// Step 1: Marshal the known fields
	known, err := json.Marshal(Alias(*p))
	if err != nil {
		return nil, err
	}

	// Step 2: Convert known to map for merging
	var knownMap map[string]interface{}
	if err := json.Unmarshal(known, &knownMap); err != nil {
		return nil, err
	}
	delete(knownMap, "$unknownFields")

	// Step 3: Merge unknown fields
	for k, v := range p.UnknownFields_ {
		knownMap[k] = v
	}

	// Step 4: Marshal final merged map
	return json.Marshal(knownMap)
}

func (p *AllowanceDetailProjection) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias AllowanceDetailProjection
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewAllowanceDetailProjection()

	if known.ObjectType_ != nil {
		p.ObjectType_ = known.ObjectType_
	}
	if known.Reserved_ != nil {
		p.Reserved_ = known.Reserved_
	}
	if known.UnknownFields_ != nil {
		p.UnknownFields_ = known.UnknownFields_
	}
	if known.FeatureId != nil {
		p.FeatureId = known.FeatureId
	}
	if known.Scope != nil {
		p.Scope = known.Scope
	}
	if known.Value != nil {
		p.Value = known.Value
	}
	if known.ValueType != nil {
		p.ValueType = known.ValueType
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "featureId")
	delete(allFields, "scope")
	delete(allFields, "value")
	delete(allFields, "valueType")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewAllowanceDetailProjection() *AllowanceDetailProjection {
	p := new(AllowanceDetailProjection)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "licensing.v4.config.AllowanceDetailProjection"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

type AllowanceProjection struct {
	ObjectType_               *string                     `json:"$objectType,omitempty"`
	Reserved_                 map[string]interface{}      `json:"$reserved,omitempty"`
	UnknownFields_            map[string]interface{}      `json:"$unknownFields,omitempty"`
	AllowanceDetailProjection []AllowanceDetailProjection `json:"allowanceDetailProjection,omitempty"`
	/*
	  Attribute for capturing a collection of allowance details
	*/Details []AllowanceDetail `json:"details,omitempty"`
	/*
	  A globally unique identifier of an instance that is suitable for external consumption.
	*/ExtId *string `json:"extId,omitempty"`
	/*
	  True value indicates cluster UUID represents Prism Central otherwise Prism Element.
	*/IsMulticluster *bool `json:"isMulticluster,omitempty"`
	/*
	  A HATEOAS style link for the response.  Each link contains a user-friendly name identifying the link and an address for retrieving the particular resource.
	*/Links []import2.ApiLink `json:"links,omitempty"`
	/*
	  Indicates feature name like Application Monitoring.
	*/Name *string `json:"name,omitempty"`
	/*
	  A globally unique identifier that represents the tenant that owns this entity. The system automatically assigns it, and it and is immutable from an API consumer perspective (some use cases may cause this ID to change - For instance, a use case may require the transfer of ownership of the entity, but these cases are handled automatically on the server).
	*/TenantId *string      `json:"tenantId,omitempty"`
	Type       *ClusterType `json:"type,omitempty"`
}

func (p *AllowanceProjection) MarshalJSON() ([]byte, error) {
	// Create Alias to avoid infinite recursion
	type Alias AllowanceProjection

	// Step 1: Marshal the known fields
	known, err := json.Marshal(Alias(*p))
	if err != nil {
		return nil, err
	}

	// Step 2: Convert known to map for merging
	var knownMap map[string]interface{}
	if err := json.Unmarshal(known, &knownMap); err != nil {
		return nil, err
	}
	delete(knownMap, "$unknownFields")

	// Step 3: Merge unknown fields
	for k, v := range p.UnknownFields_ {
		knownMap[k] = v
	}

	// Step 4: Marshal final merged map
	return json.Marshal(knownMap)
}

func (p *AllowanceProjection) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias AllowanceProjection
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewAllowanceProjection()

	if known.ObjectType_ != nil {
		p.ObjectType_ = known.ObjectType_
	}
	if known.Reserved_ != nil {
		p.Reserved_ = known.Reserved_
	}
	if known.UnknownFields_ != nil {
		p.UnknownFields_ = known.UnknownFields_
	}
	if known.AllowanceDetailProjection != nil {
		p.AllowanceDetailProjection = known.AllowanceDetailProjection
	}
	if known.Details != nil {
		p.Details = known.Details
	}
	if known.ExtId != nil {
		p.ExtId = known.ExtId
	}
	if known.IsMulticluster != nil {
		p.IsMulticluster = known.IsMulticluster
	}
	if known.Links != nil {
		p.Links = known.Links
	}
	if known.Name != nil {
		p.Name = known.Name
	}
	if known.TenantId != nil {
		p.TenantId = known.TenantId
	}
	if known.Type != nil {
		p.Type = known.Type
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "allowanceDetailProjection")
	delete(allFields, "details")
	delete(allFields, "extId")
	delete(allFields, "isMulticluster")
	delete(allFields, "links")
	delete(allFields, "name")
	delete(allFields, "tenantId")
	delete(allFields, "type")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewAllowanceProjection() *AllowanceProjection {
	p := new(AllowanceProjection)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "licensing.v4.config.AllowanceProjection"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

/*
REST response for all response codes in API path /licensing/v4.4/config/$actions/assign-license-keys Post operation
*/
type AssignLicenseKeysApiResponse struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	/*

	 */DataItemDiscriminator_ *string                                `json:"$dataItemDiscriminator,omitempty"`
	Data                      *OneOfAssignLicenseKeysApiResponseData `json:"data,omitempty"`
	Metadata                  *import2.ApiResponseMetadata           `json:"metadata,omitempty"`
}

func (p *AssignLicenseKeysApiResponse) MarshalJSON() ([]byte, error) {
	// Create Alias to avoid infinite recursion
	type Alias AssignLicenseKeysApiResponse

	// Step 1: Marshal the known fields
	known, err := json.Marshal(Alias(*p))
	if err != nil {
		return nil, err
	}

	// Step 2: Convert known to map for merging
	var knownMap map[string]interface{}
	if err := json.Unmarshal(known, &knownMap); err != nil {
		return nil, err
	}
	delete(knownMap, "$unknownFields")

	// Step 3: Merge unknown fields
	for k, v := range p.UnknownFields_ {
		knownMap[k] = v
	}

	// Step 4: Marshal final merged map
	return json.Marshal(knownMap)
}

func (p *AssignLicenseKeysApiResponse) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias AssignLicenseKeysApiResponse
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewAssignLicenseKeysApiResponse()

	if known.ObjectType_ != nil {
		p.ObjectType_ = known.ObjectType_
	}
	if known.Reserved_ != nil {
		p.Reserved_ = known.Reserved_
	}
	if known.UnknownFields_ != nil {
		p.UnknownFields_ = known.UnknownFields_
	}
	if known.DataItemDiscriminator_ != nil {
		p.DataItemDiscriminator_ = known.DataItemDiscriminator_
	}
	if known.Data != nil {
		p.Data = known.Data
	}
	if known.Metadata != nil {
		p.Metadata = known.Metadata
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "$dataItemDiscriminator")
	delete(allFields, "data")
	delete(allFields, "metadata")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewAssignLicenseKeysApiResponse() *AssignLicenseKeysApiResponse {
	p := new(AssignLicenseKeysApiResponse)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "licensing.v4.config.AssignLicenseKeysApiResponse"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

func (p *AssignLicenseKeysApiResponse) GetData() interface{} {
	if nil == p.Data {
		return nil
	}
	return p.Data.GetValue()
}

func (p *AssignLicenseKeysApiResponse) SetData(v interface{}) error {
	if nil == p.Data {
		p.Data = NewOneOfAssignLicenseKeysApiResponseData()
	}
	e := p.Data.SetValue(v)
	if nil == e {
		if nil == p.DataItemDiscriminator_ {
			p.DataItemDiscriminator_ = new(string)
		}
		*p.DataItemDiscriminator_ = *p.Data.Discriminator
	}
	return e
}

/*
Payload containing array of key association for associate license key operation.
*/
type AssociateLicenseKeySpec struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	/*
	  Model containing parent key, associated key, association and reclaim rules. (Required)
	*/KeyAssociations []LicenseKeyAssociation `json:"keyAssociations"`
}

func (p *AssociateLicenseKeySpec) MarshalJSON() ([]byte, error) {
	type AssociateLicenseKeySpecProxy AssociateLicenseKeySpec

	// Step 1: Marshal known fields via proxy to enforce required fields
	baseStruct := struct {
		*AssociateLicenseKeySpecProxy
		KeyAssociations []LicenseKeyAssociation `json:"keyAssociations,omitempty"`
	}{
		AssociateLicenseKeySpecProxy: (*AssociateLicenseKeySpecProxy)(p),
		KeyAssociations:              p.KeyAssociations,
	}

	known, err := json.Marshal(baseStruct)
	if err != nil {
		return nil, err
	}

	// Step 2: Convert known to map for merging
	var knownMap map[string]interface{}
	if err := json.Unmarshal(known, &knownMap); err != nil {
		return nil, err
	}
	delete(knownMap, "$unknownFields")

	// Step 3: Merge unknown fields
	for k, v := range p.UnknownFields_ {
		knownMap[k] = v
	}

	// Step 4: Marshal final merged map
	return json.Marshal(knownMap)
}

func (p *AssociateLicenseKeySpec) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias AssociateLicenseKeySpec
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewAssociateLicenseKeySpec()

	if known.ObjectType_ != nil {
		p.ObjectType_ = known.ObjectType_
	}
	if known.Reserved_ != nil {
		p.Reserved_ = known.Reserved_
	}
	if known.UnknownFields_ != nil {
		p.UnknownFields_ = known.UnknownFields_
	}
	if known.KeyAssociations != nil {
		p.KeyAssociations = known.KeyAssociations
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "keyAssociations")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewAssociateLicenseKeySpec() *AssociateLicenseKeySpec {
	p := new(AssociateLicenseKeySpec)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "licensing.v4.config.AssociateLicenseKeySpec"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

/*
REST response for all response codes in API path /licensing/v4.4/config/license-keys/{extId}/$actions/associate-license-keys Post operation
*/
type AssociateLicenseKeysApiResponse struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	/*

	 */DataItemDiscriminator_ *string                                   `json:"$dataItemDiscriminator,omitempty"`
	Data                      *OneOfAssociateLicenseKeysApiResponseData `json:"data,omitempty"`
	Metadata                  *import2.ApiResponseMetadata              `json:"metadata,omitempty"`
}

func (p *AssociateLicenseKeysApiResponse) MarshalJSON() ([]byte, error) {
	// Create Alias to avoid infinite recursion
	type Alias AssociateLicenseKeysApiResponse

	// Step 1: Marshal the known fields
	known, err := json.Marshal(Alias(*p))
	if err != nil {
		return nil, err
	}

	// Step 2: Convert known to map for merging
	var knownMap map[string]interface{}
	if err := json.Unmarshal(known, &knownMap); err != nil {
		return nil, err
	}
	delete(knownMap, "$unknownFields")

	// Step 3: Merge unknown fields
	for k, v := range p.UnknownFields_ {
		knownMap[k] = v
	}

	// Step 4: Marshal final merged map
	return json.Marshal(knownMap)
}

func (p *AssociateLicenseKeysApiResponse) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias AssociateLicenseKeysApiResponse
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewAssociateLicenseKeysApiResponse()

	if known.ObjectType_ != nil {
		p.ObjectType_ = known.ObjectType_
	}
	if known.Reserved_ != nil {
		p.Reserved_ = known.Reserved_
	}
	if known.UnknownFields_ != nil {
		p.UnknownFields_ = known.UnknownFields_
	}
	if known.DataItemDiscriminator_ != nil {
		p.DataItemDiscriminator_ = known.DataItemDiscriminator_
	}
	if known.Data != nil {
		p.Data = known.Data
	}
	if known.Metadata != nil {
		p.Metadata = known.Metadata
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "$dataItemDiscriminator")
	delete(allFields, "data")
	delete(allFields, "metadata")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewAssociateLicenseKeysApiResponse() *AssociateLicenseKeysApiResponse {
	p := new(AssociateLicenseKeysApiResponse)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "licensing.v4.config.AssociateLicenseKeysApiResponse"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

func (p *AssociateLicenseKeysApiResponse) GetData() interface{} {
	if nil == p.Data {
		return nil
	}
	return p.Data.GetValue()
}

func (p *AssociateLicenseKeysApiResponse) SetData(v interface{}) error {
	if nil == p.Data {
		p.Data = NewOneOfAssociateLicenseKeysApiResponseData()
	}
	e := p.Data.SetValue(v)
	if nil == e {
		if nil == p.DataItemDiscriminator_ {
			p.DataItemDiscriminator_ = new(string)
		}
		*p.DataItemDiscriminator_ = *p.Data.Discriminator
	}
	return e
}

/*
Defines the type of association with the base license key.
*/
type AssociationType int

const (
	ASSOCIATIONTYPE_UNKNOWN    AssociationType = 0
	ASSOCIATIONTYPE_REDACTED   AssociationType = 1
	ASSOCIATIONTYPE_FREE_KEYS  AssociationType = 2
	ASSOCIATIONTYPE_CHILD_KEYS AssociationType = 3
)

// Returns the name of the enum given an ordinal number
//
// Deprecated: Please use GetName instead of name
func (e *AssociationType) name(index int) string {
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"FREE_KEYS",
		"CHILD_KEYS",
	}
	if index < 0 || index >= len(names) {
		return "$UNKNOWN"
	}
	return names[index]
}

// Returns the name of the enum
func (e AssociationType) GetName() string {
	index := int(e)
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"FREE_KEYS",
		"CHILD_KEYS",
	}
	if index < 0 || index >= len(names) {
		return "$UNKNOWN"
	}
	return names[index]
}

// Returns the enum type given a string value
func (e *AssociationType) index(name string) AssociationType {
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"FREE_KEYS",
		"CHILD_KEYS",
	}
	for idx := range names {
		if names[idx] == name {
			return AssociationType(idx)
		}
	}
	return ASSOCIATIONTYPE_UNKNOWN
}

func (e *AssociationType) UnmarshalJSON(b []byte) error {
	var enumStr string
	if err := json.Unmarshal(b, &enumStr); err != nil {
		return errors.New(fmt.Sprintf("Unable to unmarshal for AssociationType:%s", err))
	}
	*e = e.index(enumStr)
	return nil
}

func (e *AssociationType) MarshalJSON() ([]byte, error) {
	b := bytes.NewBufferString(`"`)
	b.WriteString(e.name(int(*e)))
	b.WriteString(`"`)
	return b.Bytes(), nil
}

func (e AssociationType) Ref() *AssociationType {
	return &e
}

/*
Model containing cluster identifier and a boolean attribute representing whether it is a PC or PE.
*/
type BaseClusterInfo struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	/*
	  A globally unique identifier of an instance that is suitable for external consumption.
	*/ExtId *string `json:"extId,omitempty"`
	/*
	  True value indicates cluster UUID represents Prism Central otherwise Prism Element.
	*/IsMulticluster *bool `json:"isMulticluster,omitempty"`
	/*
	  A HATEOAS style link for the response.  Each link contains a user-friendly name identifying the link and an address for retrieving the particular resource.
	*/Links []import2.ApiLink `json:"links,omitempty"`
	/*
	  A globally unique identifier that represents the tenant that owns this entity. The system automatically assigns it, and it and is immutable from an API consumer perspective (some use cases may cause this ID to change - For instance, a use case may require the transfer of ownership of the entity, but these cases are handled automatically on the server).
	*/TenantId *string `json:"tenantId,omitempty"`
}

func (p *BaseClusterInfo) MarshalJSON() ([]byte, error) {
	// Create Alias to avoid infinite recursion
	type Alias BaseClusterInfo

	// Step 1: Marshal the known fields
	known, err := json.Marshal(Alias(*p))
	if err != nil {
		return nil, err
	}

	// Step 2: Convert known to map for merging
	var knownMap map[string]interface{}
	if err := json.Unmarshal(known, &knownMap); err != nil {
		return nil, err
	}
	delete(knownMap, "$unknownFields")

	// Step 3: Merge unknown fields
	for k, v := range p.UnknownFields_ {
		knownMap[k] = v
	}

	// Step 4: Marshal final merged map
	return json.Marshal(knownMap)
}

func (p *BaseClusterInfo) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias BaseClusterInfo
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewBaseClusterInfo()

	if known.ObjectType_ != nil {
		p.ObjectType_ = known.ObjectType_
	}
	if known.Reserved_ != nil {
		p.Reserved_ = known.Reserved_
	}
	if known.UnknownFields_ != nil {
		p.UnknownFields_ = known.UnknownFields_
	}
	if known.ExtId != nil {
		p.ExtId = known.ExtId
	}
	if known.IsMulticluster != nil {
		p.IsMulticluster = known.IsMulticluster
	}
	if known.Links != nil {
		p.Links = known.Links
	}
	if known.TenantId != nil {
		p.TenantId = known.TenantId
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "extId")
	delete(allFields, "isMulticluster")
	delete(allFields, "links")
	delete(allFields, "tenantId")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewBaseClusterInfo() *BaseClusterInfo {
	p := new(BaseClusterInfo)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "licensing.v4.config.BaseClusterInfo"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

/*
Model containing base licensing attributes like name, type, category and others.
*/
type BaseLicenseInfo struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	Category       *LicenseCategory       `json:"category,omitempty"`
	/*
	  Indicates the expiration date of the license.
	*/ExpiryDate *time.Time `json:"expiryDate,omitempty"`
	/*
	  A globally unique identifier of an instance that is suitable for external consumption.
	*/ExtId *string `json:"extId,omitempty"`
	/*
	  A HATEOAS style link for the response.  Each link contains a user-friendly name identifying the link and an address for retrieving the particular resource.
	*/Links []import2.ApiLink `json:"links,omitempty"`
	/*
	  Indicates name of the license. Possible values could be NCI Pro, NCM Ultimate.
	*/Name      *string      `json:"name,omitempty"`
	SubCategory *SubCategory `json:"subCategory,omitempty"`
	/*
	  A globally unique identifier that represents the tenant that owns this entity. The system automatically assigns it, and it and is immutable from an API consumer perspective (some use cases may cause this ID to change - For instance, a use case may require the transfer of ownership of the entity, but these cases are handled automatically on the server).
	*/TenantId *string      `json:"tenantId,omitempty"`
	Type       *LicenseType `json:"type,omitempty"`
}

func (p *BaseLicenseInfo) MarshalJSON() ([]byte, error) {
	type BaseLicenseInfoProxy BaseLicenseInfo

	// Step 1: Marshal known fields via proxy to accommodate fields with date format
	baseStruct := struct {
		*BaseLicenseInfoProxy
		ExpiryDate string `json:"expiryDate,omitempty"`
	}{
		BaseLicenseInfoProxy: (*BaseLicenseInfoProxy)(p),
		ExpiryDate: func() string {
			if p.ExpiryDate != nil {
				return p.ExpiryDate.Format("2006-01-02")
			} else {
				return ""
			}
		}(),
	}

	known, err := json.Marshal(baseStruct)
	if err != nil {
		return nil, err
	}

	// Step 2: Convert known to map for merging
	var knownMap map[string]interface{}
	if err := json.Unmarshal(known, &knownMap); err != nil {
		return nil, err
	}
	delete(knownMap, "$unknownFields")

	// Step 3: Merge unknown fields
	for k, v := range p.UnknownFields_ {
		knownMap[k] = v
	}

	// Step 4: Marshal final merged map
	return json.Marshal(knownMap)
}

func (p *BaseLicenseInfo) UnmarshalJSON(b []byte) error {

	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields and custom parsing
	type CustomBaseLicenseInfo struct {
		ObjectType_    *string                `json:"$objectType,omitempty"`
		Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
		UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
		Category       *LicenseCategory       `json:"category,omitempty"`
		ExpiryDate     string                 `json:"expiryDate,omitempty"`
		ExtId          *string                `json:"extId,omitempty"`
		Links          []import2.ApiLink      `json:"links,omitempty"`
		Name           *string                `json:"name,omitempty"`
		SubCategory    *SubCategory           `json:"subCategory,omitempty"`
		TenantId       *string                `json:"tenantId,omitempty"`
		Type           *LicenseType           `json:"type,omitempty"`
	}

	var knownFields CustomBaseLicenseInfo
	if err := json.Unmarshal(b, &knownFields); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewBaseLicenseInfo()

	// Handle custom date parsing

	if knownFields.ObjectType_ != nil {
		p.ObjectType_ = knownFields.ObjectType_
	}
	// Handle custom date parsing

	if knownFields.Reserved_ != nil {
		p.Reserved_ = knownFields.Reserved_
	}
	// Handle custom date parsing

	if knownFields.UnknownFields_ != nil {
		p.UnknownFields_ = knownFields.UnknownFields_
	}
	// Handle custom date parsing

	if knownFields.Category != nil {
		p.Category = knownFields.Category
	}
	// Handle custom date parsing

	// Custom date parsing logic for Date field
	if knownFields.ExpiryDate != "" {
		parsedExpiryDate, err := time.Parse("2006-01-02", knownFields.ExpiryDate)
		if err != nil {
			return errors.New(fmt.Sprintf("Unable to unmarshal field ExpiryDate in struct BaseLicenseInfo: %s", err))
		}
		p.ExpiryDate = &parsedExpiryDate
	}
	// Handle custom date parsing

	if knownFields.ExtId != nil {
		p.ExtId = knownFields.ExtId
	}
	// Handle custom date parsing

	if knownFields.Links != nil {
		p.Links = knownFields.Links
	}
	// Handle custom date parsing

	if knownFields.Name != nil {
		p.Name = knownFields.Name
	}
	// Handle custom date parsing

	if knownFields.SubCategory != nil {
		p.SubCategory = knownFields.SubCategory
	}
	// Handle custom date parsing

	if knownFields.TenantId != nil {
		p.TenantId = knownFields.TenantId
	}
	// Handle custom date parsing

	if knownFields.Type != nil {
		p.Type = knownFields.Type
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "category")
	delete(allFields, "expiryDate")
	delete(allFields, "extId")
	delete(allFields, "links")
	delete(allFields, "name")
	delete(allFields, "subCategory")
	delete(allFields, "tenantId")
	delete(allFields, "type")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewBaseLicenseInfo() *BaseLicenseInfo {
	p := new(BaseLicenseInfo)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "licensing.v4.config.BaseLicenseInfo"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

/*
Possible values are PAY_AS_YOU_GO and others.
*/
type BillingPlan int

const (
	BILLINGPLAN_UNKNOWN       BillingPlan = 0
	BILLINGPLAN_REDACTED      BillingPlan = 1
	BILLINGPLAN_FREE_TRIAL    BillingPlan = 2
	BILLINGPLAN_PAY_AS_YOU_GO BillingPlan = 3
	BILLINGPLAN_CLOUD_COMMIT  BillingPlan = 4
)

// Returns the name of the enum given an ordinal number
//
// Deprecated: Please use GetName instead of name
func (e *BillingPlan) name(index int) string {
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"FREE_TRIAL",
		"PAY_AS_YOU_GO",
		"CLOUD_COMMIT",
	}
	if index < 0 || index >= len(names) {
		return "$UNKNOWN"
	}
	return names[index]
}

// Returns the name of the enum
func (e BillingPlan) GetName() string {
	index := int(e)
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"FREE_TRIAL",
		"PAY_AS_YOU_GO",
		"CLOUD_COMMIT",
	}
	if index < 0 || index >= len(names) {
		return "$UNKNOWN"
	}
	return names[index]
}

// Returns the enum type given a string value
func (e *BillingPlan) index(name string) BillingPlan {
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"FREE_TRIAL",
		"PAY_AS_YOU_GO",
		"CLOUD_COMMIT",
	}
	for idx := range names {
		if names[idx] == name {
			return BillingPlan(idx)
		}
	}
	return BILLINGPLAN_UNKNOWN
}

func (e *BillingPlan) UnmarshalJSON(b []byte) error {
	var enumStr string
	if err := json.Unmarshal(b, &enumStr); err != nil {
		return errors.New(fmt.Sprintf("Unable to unmarshal for BillingPlan:%s", err))
	}
	*e = e.index(enumStr)
	return nil
}

func (e *BillingPlan) MarshalJSON() ([]byte, error) {
	b := bytes.NewBufferString(`"`)
	b.WriteString(e.name(int(*e)))
	b.WriteString(`"`)
	return b.Bytes(), nil
}

func (e BillingPlan) Ref() *BillingPlan {
	return &e
}

/*
Model for capturing capacity violation. Capacity violations are thrown when a user has not applied licenses to extended capacity.
*/
type CapacityViolation struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	Category       *LicenseCategory       `json:"category,omitempty"`
	Meter          *Meter                 `json:"meter,omitempty"`
	/*
	  Indicates the insufficient quantity of a license. License of given quantity should be applied for a cluster to function properly
	*/Shortfall *float64     `json:"shortfall,omitempty"`
	Type        *LicenseType `json:"type,omitempty"`
}

func (p *CapacityViolation) MarshalJSON() ([]byte, error) {
	// Create Alias to avoid infinite recursion
	type Alias CapacityViolation

	// Step 1: Marshal the known fields
	known, err := json.Marshal(Alias(*p))
	if err != nil {
		return nil, err
	}

	// Step 2: Convert known to map for merging
	var knownMap map[string]interface{}
	if err := json.Unmarshal(known, &knownMap); err != nil {
		return nil, err
	}
	delete(knownMap, "$unknownFields")

	// Step 3: Merge unknown fields
	for k, v := range p.UnknownFields_ {
		knownMap[k] = v
	}

	// Step 4: Marshal final merged map
	return json.Marshal(knownMap)
}

func (p *CapacityViolation) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias CapacityViolation
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewCapacityViolation()

	if known.ObjectType_ != nil {
		p.ObjectType_ = known.ObjectType_
	}
	if known.Reserved_ != nil {
		p.Reserved_ = known.Reserved_
	}
	if known.UnknownFields_ != nil {
		p.UnknownFields_ = known.UnknownFields_
	}
	if known.Category != nil {
		p.Category = known.Category
	}
	if known.Meter != nil {
		p.Meter = known.Meter
	}
	if known.Shortfall != nil {
		p.Shortfall = known.Shortfall
	}
	if known.Type != nil {
		p.Type = known.Type
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "category")
	delete(allFields, "meter")
	delete(allFields, "shortfall")
	delete(allFields, "type")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewCapacityViolation() *CapacityViolation {
	p := new(CapacityViolation)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "licensing.v4.config.CapacityViolation"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

/*
Model for capturing clusters to which license key has been applied.
*/
type ClusterLicenseKeyMapping struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	/*
	  Attribute for cluster UUID.
	*/ClusterExtId *string `json:"clusterExtId,omitempty"`
	/*
	  Attribute for capturing the license key.
	*/Key *string `json:"key,omitempty"`
	/*
	  Attribute for capturing quantity used.
	*/QuantityUsed *float64 `json:"quantityUsed,omitempty"`
}

func (p *ClusterLicenseKeyMapping) MarshalJSON() ([]byte, error) {
	// Create Alias to avoid infinite recursion
	type Alias ClusterLicenseKeyMapping

	// Step 1: Marshal the known fields
	known, err := json.Marshal(Alias(*p))
	if err != nil {
		return nil, err
	}

	// Step 2: Convert known to map for merging
	var knownMap map[string]interface{}
	if err := json.Unmarshal(known, &knownMap); err != nil {
		return nil, err
	}
	delete(knownMap, "$unknownFields")

	// Step 3: Merge unknown fields
	for k, v := range p.UnknownFields_ {
		knownMap[k] = v
	}

	// Step 4: Marshal final merged map
	return json.Marshal(knownMap)
}

func (p *ClusterLicenseKeyMapping) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias ClusterLicenseKeyMapping
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewClusterLicenseKeyMapping()

	if known.ObjectType_ != nil {
		p.ObjectType_ = known.ObjectType_
	}
	if known.Reserved_ != nil {
		p.Reserved_ = known.Reserved_
	}
	if known.UnknownFields_ != nil {
		p.UnknownFields_ = known.UnknownFields_
	}
	if known.ClusterExtId != nil {
		p.ClusterExtId = known.ClusterExtId
	}
	if known.Key != nil {
		p.Key = known.Key
	}
	if known.QuantityUsed != nil {
		p.QuantityUsed = known.QuantityUsed
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "clusterExtId")
	delete(allFields, "key")
	delete(allFields, "quantityUsed")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewClusterLicenseKeyMapping() *ClusterLicenseKeyMapping {
	p := new(ClusterLicenseKeyMapping)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "licensing.v4.config.ClusterLicenseKeyMapping"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

type ClusterLicenseKeyMappingProjection struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	/*
	  Attribute for cluster UUID.
	*/ClusterExtId *string `json:"clusterExtId,omitempty"`
	/*
	  Attribute for capturing the license key.
	*/Key *string `json:"key,omitempty"`
	/*
	  Attribute for capturing quantity used.
	*/QuantityUsed *float64 `json:"quantityUsed,omitempty"`
}

func (p *ClusterLicenseKeyMappingProjection) MarshalJSON() ([]byte, error) {
	// Create Alias to avoid infinite recursion
	type Alias ClusterLicenseKeyMappingProjection

	// Step 1: Marshal the known fields
	known, err := json.Marshal(Alias(*p))
	if err != nil {
		return nil, err
	}

	// Step 2: Convert known to map for merging
	var knownMap map[string]interface{}
	if err := json.Unmarshal(known, &knownMap); err != nil {
		return nil, err
	}
	delete(knownMap, "$unknownFields")

	// Step 3: Merge unknown fields
	for k, v := range p.UnknownFields_ {
		knownMap[k] = v
	}

	// Step 4: Marshal final merged map
	return json.Marshal(knownMap)
}

func (p *ClusterLicenseKeyMappingProjection) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias ClusterLicenseKeyMappingProjection
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewClusterLicenseKeyMappingProjection()

	if known.ObjectType_ != nil {
		p.ObjectType_ = known.ObjectType_
	}
	if known.Reserved_ != nil {
		p.Reserved_ = known.Reserved_
	}
	if known.UnknownFields_ != nil {
		p.UnknownFields_ = known.UnknownFields_
	}
	if known.ClusterExtId != nil {
		p.ClusterExtId = known.ClusterExtId
	}
	if known.Key != nil {
		p.Key = known.Key
	}
	if known.QuantityUsed != nil {
		p.QuantityUsed = known.QuantityUsed
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "clusterExtId")
	delete(allFields, "key")
	delete(allFields, "quantityUsed")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewClusterLicenseKeyMappingProjection() *ClusterLicenseKeyMappingProjection {
	p := new(ClusterLicenseKeyMappingProjection)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "licensing.v4.config.ClusterLicenseKeyMappingProjection"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

/*
Possible values are NUTANIX, NON_NUTANIX and others.
*/
type ClusterType int

const (
	CLUSTERTYPE_UNKNOWN           ClusterType = 0
	CLUSTERTYPE_REDACTED          ClusterType = 1
	CLUSTERTYPE_NUTANIX           ClusterType = 2
	CLUSTERTYPE_VMWARE            ClusterType = 3
	CLUSTERTYPE_REMOTE_NTNX       ClusterType = 4
	CLUSTERTYPE_OTHER_NON_NUTANIX ClusterType = 5
)

// Returns the name of the enum given an ordinal number
//
// Deprecated: Please use GetName instead of name
func (e *ClusterType) name(index int) string {
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"NUTANIX",
		"VMWARE",
		"REMOTE_NTNX",
		"OTHER_NON_NUTANIX",
	}
	if index < 0 || index >= len(names) {
		return "$UNKNOWN"
	}
	return names[index]
}

// Returns the name of the enum
func (e ClusterType) GetName() string {
	index := int(e)
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"NUTANIX",
		"VMWARE",
		"REMOTE_NTNX",
		"OTHER_NON_NUTANIX",
	}
	if index < 0 || index >= len(names) {
		return "$UNKNOWN"
	}
	return names[index]
}

// Returns the enum type given a string value
func (e *ClusterType) index(name string) ClusterType {
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"NUTANIX",
		"VMWARE",
		"REMOTE_NTNX",
		"OTHER_NON_NUTANIX",
	}
	for idx := range names {
		if names[idx] == name {
			return ClusterType(idx)
		}
	}
	return CLUSTERTYPE_UNKNOWN
}

func (e *ClusterType) UnmarshalJSON(b []byte) error {
	var enumStr string
	if err := json.Unmarshal(b, &enumStr); err != nil {
		return errors.New(fmt.Sprintf("Unable to unmarshal for ClusterType:%s", err))
	}
	*e = e.index(enumStr)
	return nil
}

func (e *ClusterType) MarshalJSON() ([]byte, error) {
	b := bytes.NewBufferString(`"`)
	b.WriteString(e.name(int(*e)))
	b.WriteString(`"`)
	return b.Bytes(), nil
}

func (e ClusterType) Ref() *ClusterType {
	return &e
}

/*
Response object containing cluster and associated compliance details.
*/
type Compliance struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	/*
	  Attribute for capturing cluster uuid.
	*/ClusterExtId *string `json:"clusterExtId,omitempty"`
	/*
	  A globally unique identifier of an instance that is suitable for external consumption.
	*/ExtId *string `json:"extId,omitempty"`
	/*
	  True value indicates cluster UUID represents Prism Central otherwise Prism Element.
	*/IsMulticluster *bool `json:"isMulticluster,omitempty"`
	/*
	  A HATEOAS style link for the response.  Each link contains a user-friendly name identifying the link and an address for retrieving the particular resource.
	*/Links []import2.ApiLink `json:"links,omitempty"`
	/*
	  Attribute for capturing a collection of service details.
	*/Services []Service `json:"services,omitempty"`
	/*
	  A globally unique identifier that represents the tenant that owns this entity. The system automatically assigns it, and it and is immutable from an API consumer perspective (some use cases may cause this ID to change - For instance, a use case may require the transfer of ownership of the entity, but these cases are handled automatically on the server).
	*/TenantId *string      `json:"tenantId,omitempty"`
	Type       *ClusterType `json:"type,omitempty"`
}

func (p *Compliance) MarshalJSON() ([]byte, error) {
	// Create Alias to avoid infinite recursion
	type Alias Compliance

	// Step 1: Marshal the known fields
	known, err := json.Marshal(Alias(*p))
	if err != nil {
		return nil, err
	}

	// Step 2: Convert known to map for merging
	var knownMap map[string]interface{}
	if err := json.Unmarshal(known, &knownMap); err != nil {
		return nil, err
	}
	delete(knownMap, "$unknownFields")

	// Step 3: Merge unknown fields
	for k, v := range p.UnknownFields_ {
		knownMap[k] = v
	}

	// Step 4: Marshal final merged map
	return json.Marshal(knownMap)
}

func (p *Compliance) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias Compliance
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewCompliance()

	if known.ObjectType_ != nil {
		p.ObjectType_ = known.ObjectType_
	}
	if known.Reserved_ != nil {
		p.Reserved_ = known.Reserved_
	}
	if known.UnknownFields_ != nil {
		p.UnknownFields_ = known.UnknownFields_
	}
	if known.ClusterExtId != nil {
		p.ClusterExtId = known.ClusterExtId
	}
	if known.ExtId != nil {
		p.ExtId = known.ExtId
	}
	if known.IsMulticluster != nil {
		p.IsMulticluster = known.IsMulticluster
	}
	if known.Links != nil {
		p.Links = known.Links
	}
	if known.Services != nil {
		p.Services = known.Services
	}
	if known.TenantId != nil {
		p.TenantId = known.TenantId
	}
	if known.Type != nil {
		p.Type = known.Type
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "clusterExtId")
	delete(allFields, "extId")
	delete(allFields, "isMulticluster")
	delete(allFields, "links")
	delete(allFields, "services")
	delete(allFields, "tenantId")
	delete(allFields, "type")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewCompliance() *Compliance {
	p := new(Compliance)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "licensing.v4.config.Compliance"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

type ComplianceProjection struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	/*
	  Attribute for capturing cluster uuid.
	*/ClusterExtId *string `json:"clusterExtId,omitempty"`
	/*
	  A globally unique identifier of an instance that is suitable for external consumption.
	*/ExtId *string `json:"extId,omitempty"`
	/*
	  True value indicates cluster UUID represents Prism Central otherwise Prism Element.
	*/IsMulticluster *bool `json:"isMulticluster,omitempty"`
	/*
	  A HATEOAS style link for the response.  Each link contains a user-friendly name identifying the link and an address for retrieving the particular resource.
	*/Links           []import2.ApiLink   `json:"links,omitempty"`
	ServiceProjection []ServiceProjection `json:"serviceProjection,omitempty"`
	/*
	  Attribute for capturing a collection of service details.
	*/Services []Service `json:"services,omitempty"`
	/*
	  A globally unique identifier that represents the tenant that owns this entity. The system automatically assigns it, and it and is immutable from an API consumer perspective (some use cases may cause this ID to change - For instance, a use case may require the transfer of ownership of the entity, but these cases are handled automatically on the server).
	*/TenantId *string      `json:"tenantId,omitempty"`
	Type       *ClusterType `json:"type,omitempty"`
}

func (p *ComplianceProjection) MarshalJSON() ([]byte, error) {
	// Create Alias to avoid infinite recursion
	type Alias ComplianceProjection

	// Step 1: Marshal the known fields
	known, err := json.Marshal(Alias(*p))
	if err != nil {
		return nil, err
	}

	// Step 2: Convert known to map for merging
	var knownMap map[string]interface{}
	if err := json.Unmarshal(known, &knownMap); err != nil {
		return nil, err
	}
	delete(knownMap, "$unknownFields")

	// Step 3: Merge unknown fields
	for k, v := range p.UnknownFields_ {
		knownMap[k] = v
	}

	// Step 4: Marshal final merged map
	return json.Marshal(knownMap)
}

func (p *ComplianceProjection) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias ComplianceProjection
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewComplianceProjection()

	if known.ObjectType_ != nil {
		p.ObjectType_ = known.ObjectType_
	}
	if known.Reserved_ != nil {
		p.Reserved_ = known.Reserved_
	}
	if known.UnknownFields_ != nil {
		p.UnknownFields_ = known.UnknownFields_
	}
	if known.ClusterExtId != nil {
		p.ClusterExtId = known.ClusterExtId
	}
	if known.ExtId != nil {
		p.ExtId = known.ExtId
	}
	if known.IsMulticluster != nil {
		p.IsMulticluster = known.IsMulticluster
	}
	if known.Links != nil {
		p.Links = known.Links
	}
	if known.ServiceProjection != nil {
		p.ServiceProjection = known.ServiceProjection
	}
	if known.Services != nil {
		p.Services = known.Services
	}
	if known.TenantId != nil {
		p.TenantId = known.TenantId
	}
	if known.Type != nil {
		p.Type = known.Type
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "clusterExtId")
	delete(allFields, "extId")
	delete(allFields, "isMulticluster")
	delete(allFields, "links")
	delete(allFields, "serviceProjection")
	delete(allFields, "services")
	delete(allFields, "tenantId")
	delete(allFields, "type")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewComplianceProjection() *ComplianceProjection {
	p := new(ComplianceProjection)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "licensing.v4.config.ComplianceProjection"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

/*
Model containing license consumption details like cluster id and quantity used in that cluster.
*/
type Consumption struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	/*
	  Cluster UUID which is consuming the license.
	*/ClusterExtId *string `json:"clusterExtId,omitempty"`
	/*
	  Indicates quantity of licenses consumed by the cluster.
	*/QuantityUsed *float64 `json:"quantityUsed,omitempty"`
}

func (p *Consumption) MarshalJSON() ([]byte, error) {
	// Create Alias to avoid infinite recursion
	type Alias Consumption

	// Step 1: Marshal the known fields
	known, err := json.Marshal(Alias(*p))
	if err != nil {
		return nil, err
	}

	// Step 2: Convert known to map for merging
	var knownMap map[string]interface{}
	if err := json.Unmarshal(known, &knownMap); err != nil {
		return nil, err
	}
	delete(knownMap, "$unknownFields")

	// Step 3: Merge unknown fields
	for k, v := range p.UnknownFields_ {
		knownMap[k] = v
	}

	// Step 4: Marshal final merged map
	return json.Marshal(knownMap)
}

func (p *Consumption) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias Consumption
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewConsumption()

	if known.ObjectType_ != nil {
		p.ObjectType_ = known.ObjectType_
	}
	if known.Reserved_ != nil {
		p.Reserved_ = known.Reserved_
	}
	if known.UnknownFields_ != nil {
		p.UnknownFields_ = known.UnknownFields_
	}
	if known.ClusterExtId != nil {
		p.ClusterExtId = known.ClusterExtId
	}
	if known.QuantityUsed != nil {
		p.QuantityUsed = known.QuantityUsed
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "clusterExtId")
	delete(allFields, "quantityUsed")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewConsumption() *Consumption {
	p := new(Consumption)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "licensing.v4.config.Consumption"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

type ConsumptionProjection struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	/*
	  Cluster UUID which is consuming the license.
	*/ClusterExtId *string `json:"clusterExtId,omitempty"`
	/*
	  Indicates quantity of licenses consumed by the cluster.
	*/QuantityUsed *float64 `json:"quantityUsed,omitempty"`
}

func (p *ConsumptionProjection) MarshalJSON() ([]byte, error) {
	// Create Alias to avoid infinite recursion
	type Alias ConsumptionProjection

	// Step 1: Marshal the known fields
	known, err := json.Marshal(Alias(*p))
	if err != nil {
		return nil, err
	}

	// Step 2: Convert known to map for merging
	var knownMap map[string]interface{}
	if err := json.Unmarshal(known, &knownMap); err != nil {
		return nil, err
	}
	delete(knownMap, "$unknownFields")

	// Step 3: Merge unknown fields
	for k, v := range p.UnknownFields_ {
		knownMap[k] = v
	}

	// Step 4: Marshal final merged map
	return json.Marshal(knownMap)
}

func (p *ConsumptionProjection) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias ConsumptionProjection
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewConsumptionProjection()

	if known.ObjectType_ != nil {
		p.ObjectType_ = known.ObjectType_
	}
	if known.Reserved_ != nil {
		p.Reserved_ = known.Reserved_
	}
	if known.UnknownFields_ != nil {
		p.UnknownFields_ = known.UnknownFields_
	}
	if known.ClusterExtId != nil {
		p.ClusterExtId = known.ClusterExtId
	}
	if known.QuantityUsed != nil {
		p.QuantityUsed = known.QuantityUsed
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "clusterExtId")
	delete(allFields, "quantityUsed")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewConsumptionProjection() *ConsumptionProjection {
	p := new(ConsumptionProjection)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "licensing.v4.config.ConsumptionProjection"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

/*
Possible values are HYBRID and others
*/
type ConsumptionType int

const (
	CONSUMPTIONTYPE_UNKNOWN  ConsumptionType = 0
	CONSUMPTIONTYPE_REDACTED ConsumptionType = 1
	CONSUMPTIONTYPE_HYBRID   ConsumptionType = 2
	CONSUMPTIONTYPE_UTILITY  ConsumptionType = 3
)

// Returns the name of the enum given an ordinal number
//
// Deprecated: Please use GetName instead of name
func (e *ConsumptionType) name(index int) string {
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"HYBRID",
		"UTILITY",
	}
	if index < 0 || index >= len(names) {
		return "$UNKNOWN"
	}
	return names[index]
}

// Returns the name of the enum
func (e ConsumptionType) GetName() string {
	index := int(e)
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"HYBRID",
		"UTILITY",
	}
	if index < 0 || index >= len(names) {
		return "$UNKNOWN"
	}
	return names[index]
}

// Returns the enum type given a string value
func (e *ConsumptionType) index(name string) ConsumptionType {
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"HYBRID",
		"UTILITY",
	}
	for idx := range names {
		if names[idx] == name {
			return ConsumptionType(idx)
		}
	}
	return CONSUMPTIONTYPE_UNKNOWN
}

func (e *ConsumptionType) UnmarshalJSON(b []byte) error {
	var enumStr string
	if err := json.Unmarshal(b, &enumStr); err != nil {
		return errors.New(fmt.Sprintf("Unable to unmarshal for ConsumptionType:%s", err))
	}
	*e = e.index(enumStr)
	return nil
}

func (e *ConsumptionType) MarshalJSON() ([]byte, error) {
	b := bytes.NewBufferString(`"`)
	b.WriteString(e.name(int(*e)))
	b.WriteString(`"`)
	return b.Bytes(), nil
}

func (e ConsumptionType) Ref() *ConsumptionType {
	return &e
}

/*
REST response for all response codes in API path /licensing/v4.4/config/license-keys/{extId} Delete operation
*/
type DeleteLicenseKeyApiResponse struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	/*

	 */DataItemDiscriminator_ *string                               `json:"$dataItemDiscriminator,omitempty"`
	Data                      *OneOfDeleteLicenseKeyApiResponseData `json:"data,omitempty"`
	Metadata                  *import2.ApiResponseMetadata          `json:"metadata,omitempty"`
}

func (p *DeleteLicenseKeyApiResponse) MarshalJSON() ([]byte, error) {
	// Create Alias to avoid infinite recursion
	type Alias DeleteLicenseKeyApiResponse

	// Step 1: Marshal the known fields
	known, err := json.Marshal(Alias(*p))
	if err != nil {
		return nil, err
	}

	// Step 2: Convert known to map for merging
	var knownMap map[string]interface{}
	if err := json.Unmarshal(known, &knownMap); err != nil {
		return nil, err
	}
	delete(knownMap, "$unknownFields")

	// Step 3: Merge unknown fields
	for k, v := range p.UnknownFields_ {
		knownMap[k] = v
	}

	// Step 4: Marshal final merged map
	return json.Marshal(knownMap)
}

func (p *DeleteLicenseKeyApiResponse) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias DeleteLicenseKeyApiResponse
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewDeleteLicenseKeyApiResponse()

	if known.ObjectType_ != nil {
		p.ObjectType_ = known.ObjectType_
	}
	if known.Reserved_ != nil {
		p.Reserved_ = known.Reserved_
	}
	if known.UnknownFields_ != nil {
		p.UnknownFields_ = known.UnknownFields_
	}
	if known.DataItemDiscriminator_ != nil {
		p.DataItemDiscriminator_ = known.DataItemDiscriminator_
	}
	if known.Data != nil {
		p.Data = known.Data
	}
	if known.Metadata != nil {
		p.Metadata = known.Metadata
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "$dataItemDiscriminator")
	delete(allFields, "data")
	delete(allFields, "metadata")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewDeleteLicenseKeyApiResponse() *DeleteLicenseKeyApiResponse {
	p := new(DeleteLicenseKeyApiResponse)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "licensing.v4.config.DeleteLicenseKeyApiResponse"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

func (p *DeleteLicenseKeyApiResponse) GetData() interface{} {
	if nil == p.Data {
		return nil
	}
	return p.Data.GetValue()
}

func (p *DeleteLicenseKeyApiResponse) SetData(v interface{}) error {
	if nil == p.Data {
		p.Data = NewOneOfDeleteLicenseKeyApiResponseData()
	}
	e := p.Data.SetValue(v)
	if nil == e {
		if nil == p.DataItemDiscriminator_ {
			p.DataItemDiscriminator_ = new(string)
		}
		*p.DataItemDiscriminator_ = *p.Data.Discriminator
	}
	return e
}

/*
REST response for all response codes in API path /licensing/v4.4/config/cluster-summary-file Get operation
*/
type DownloadClusterSummaryFileApiResponse struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	/*

	 */DataItemDiscriminator_ *string                                         `json:"$dataItemDiscriminator,omitempty"`
	Data                      *OneOfDownloadClusterSummaryFileApiResponseData `json:"data,omitempty"`
	Metadata                  *import2.ApiResponseMetadata                    `json:"metadata,omitempty"`
}

func (p *DownloadClusterSummaryFileApiResponse) MarshalJSON() ([]byte, error) {
	// Create Alias to avoid infinite recursion
	type Alias DownloadClusterSummaryFileApiResponse

	// Step 1: Marshal the known fields
	known, err := json.Marshal(Alias(*p))
	if err != nil {
		return nil, err
	}

	// Step 2: Convert known to map for merging
	var knownMap map[string]interface{}
	if err := json.Unmarshal(known, &knownMap); err != nil {
		return nil, err
	}
	delete(knownMap, "$unknownFields")

	// Step 3: Merge unknown fields
	for k, v := range p.UnknownFields_ {
		knownMap[k] = v
	}

	// Step 4: Marshal final merged map
	return json.Marshal(knownMap)
}

func (p *DownloadClusterSummaryFileApiResponse) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias DownloadClusterSummaryFileApiResponse
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewDownloadClusterSummaryFileApiResponse()

	if known.ObjectType_ != nil {
		p.ObjectType_ = known.ObjectType_
	}
	if known.Reserved_ != nil {
		p.Reserved_ = known.Reserved_
	}
	if known.UnknownFields_ != nil {
		p.UnknownFields_ = known.UnknownFields_
	}
	if known.DataItemDiscriminator_ != nil {
		p.DataItemDiscriminator_ = known.DataItemDiscriminator_
	}
	if known.Data != nil {
		p.Data = known.Data
	}
	if known.Metadata != nil {
		p.Metadata = known.Metadata
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "$dataItemDiscriminator")
	delete(allFields, "data")
	delete(allFields, "metadata")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewDownloadClusterSummaryFileApiResponse() *DownloadClusterSummaryFileApiResponse {
	p := new(DownloadClusterSummaryFileApiResponse)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "licensing.v4.config.DownloadClusterSummaryFileApiResponse"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

func (p *DownloadClusterSummaryFileApiResponse) GetData() interface{} {
	if nil == p.Data {
		return nil
	}
	return p.Data.GetValue()
}

func (p *DownloadClusterSummaryFileApiResponse) SetData(v interface{}) error {
	if nil == p.Data {
		p.Data = NewOneOfDownloadClusterSummaryFileApiResponseData()
	}
	e := p.Data.SetValue(v)
	if nil == e {
		if nil == p.DataItemDiscriminator_ {
			p.DataItemDiscriminator_ = new(string)
		}
		*p.DataItemDiscriminator_ = *p.Data.Discriminator
	}
	return e
}

/*
Dry run validation check object.
*/
type DryRunCheck struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	Name           *string                `json:"name,omitempty"`
	Result         *import1.AppMessage    `json:"result,omitempty"`
}

func (p *DryRunCheck) MarshalJSON() ([]byte, error) {
	// Create Alias to avoid infinite recursion
	type Alias DryRunCheck

	// Step 1: Marshal the known fields
	known, err := json.Marshal(Alias(*p))
	if err != nil {
		return nil, err
	}

	// Step 2: Convert known to map for merging
	var knownMap map[string]interface{}
	if err := json.Unmarshal(known, &knownMap); err != nil {
		return nil, err
	}
	delete(knownMap, "$unknownFields")

	// Step 3: Merge unknown fields
	for k, v := range p.UnknownFields_ {
		knownMap[k] = v
	}

	// Step 4: Marshal final merged map
	return json.Marshal(knownMap)
}

func (p *DryRunCheck) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias DryRunCheck
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewDryRunCheck()

	if known.ObjectType_ != nil {
		p.ObjectType_ = known.ObjectType_
	}
	if known.Reserved_ != nil {
		p.Reserved_ = known.Reserved_
	}
	if known.UnknownFields_ != nil {
		p.UnknownFields_ = known.UnknownFields_
	}
	if known.Name != nil {
		p.Name = known.Name
	}
	if known.Result != nil {
		p.Result = known.Result
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "name")
	delete(allFields, "result")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewDryRunCheck() *DryRunCheck {
	p := new(DryRunCheck)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "licensing.v4.config.DryRunCheck"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

/*
The overall status of dry run.
*/
type DryRunStatus int

const (
	DRYRUNSTATUS_UNKNOWN  DryRunStatus = 0
	DRYRUNSTATUS_REDACTED DryRunStatus = 1
	DRYRUNSTATUS_SUCCESS  DryRunStatus = 2
	DRYRUNSTATUS_FAILURE  DryRunStatus = 3
)

// Returns the name of the enum given an ordinal number
//
// Deprecated: Please use GetName instead of name
func (e *DryRunStatus) name(index int) string {
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"SUCCESS",
		"FAILURE",
	}
	if index < 0 || index >= len(names) {
		return "$UNKNOWN"
	}
	return names[index]
}

// Returns the name of the enum
func (e DryRunStatus) GetName() string {
	index := int(e)
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"SUCCESS",
		"FAILURE",
	}
	if index < 0 || index >= len(names) {
		return "$UNKNOWN"
	}
	return names[index]
}

// Returns the enum type given a string value
func (e *DryRunStatus) index(name string) DryRunStatus {
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"SUCCESS",
		"FAILURE",
	}
	for idx := range names {
		if names[idx] == name {
			return DryRunStatus(idx)
		}
	}
	return DRYRUNSTATUS_UNKNOWN
}

func (e *DryRunStatus) UnmarshalJSON(b []byte) error {
	var enumStr string
	if err := json.Unmarshal(b, &enumStr); err != nil {
		return errors.New(fmt.Sprintf("Unable to unmarshal for DryRunStatus:%s", err))
	}
	*e = e.index(enumStr)
	return nil
}

func (e *DryRunStatus) MarshalJSON() ([]byte, error) {
	b := bytes.NewBufferString(`"`)
	b.WriteString(e.name(int(*e)))
	b.WriteString(`"`)
	return b.Bytes(), nil
}

func (e DryRunStatus) Ref() *DryRunStatus {
	return &e
}

/*
Dry run validation result object.
*/
type DryRunValidationResult struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	Checks         []DryRunCheck          `json:"checks,omitempty"`
}

func (p *DryRunValidationResult) MarshalJSON() ([]byte, error) {
	// Create Alias to avoid infinite recursion
	type Alias DryRunValidationResult

	// Step 1: Marshal the known fields
	known, err := json.Marshal(Alias(*p))
	if err != nil {
		return nil, err
	}

	// Step 2: Convert known to map for merging
	var knownMap map[string]interface{}
	if err := json.Unmarshal(known, &knownMap); err != nil {
		return nil, err
	}
	delete(knownMap, "$unknownFields")

	// Step 3: Merge unknown fields
	for k, v := range p.UnknownFields_ {
		knownMap[k] = v
	}

	// Step 4: Marshal final merged map
	return json.Marshal(knownMap)
}

func (p *DryRunValidationResult) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias DryRunValidationResult
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewDryRunValidationResult()

	if known.ObjectType_ != nil {
		p.ObjectType_ = known.ObjectType_
	}
	if known.Reserved_ != nil {
		p.Reserved_ = known.Reserved_
	}
	if known.UnknownFields_ != nil {
		p.UnknownFields_ = known.UnknownFields_
	}
	if known.Checks != nil {
		p.Checks = known.Checks
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "checks")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewDryRunValidationResult() *DryRunValidationResult {
	p := new(DryRunValidationResult)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "licensing.v4.config.DryRunValidationResult"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

/*
Possible values are NO_NODE_ADDITION, NO_SUPPORT and others.
*/
type EnforcementActions int

const (
	ENFORCEMENTACTIONS_UNKNOWN               EnforcementActions = 0
	ENFORCEMENTACTIONS_REDACTED              EnforcementActions = 1
	ENFORCEMENTACTIONS_NO_NODE_ADDITION      EnforcementActions = 2
	ENFORCEMENTACTIONS_NO_ADVERTISE_CAPACITY EnforcementActions = 3
	ENFORCEMENTACTIONS_NO_SUPPORT            EnforcementActions = 4
	ENFORCEMENTACTIONS_NO_CONTAINER_UPDATE   EnforcementActions = 5
	ENFORCEMENTACTIONS_NO_LOGIN              EnforcementActions = 6
	ENFORCEMENTACTIONS_NO_CLUSTER_PAGE       EnforcementActions = 7
	ENFORCEMENTACTIONS_NO_UPGRADES           EnforcementActions = 8
	ENFORCEMENTACTIONS_NO_SECURITY_PATCH     EnforcementActions = 9
	ENFORCEMENTACTIONS_SHOW_NAGWARE          EnforcementActions = 10
	ENFORCEMENTACTIONS_NO_APP_LAUNCH         EnforcementActions = 11
	ENFORCEMENTACTIONS_NO_RUNBOOK            EnforcementActions = 12
)

// Returns the name of the enum given an ordinal number
//
// Deprecated: Please use GetName instead of name
func (e *EnforcementActions) name(index int) string {
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"NO_NODE_ADDITION",
		"NO_ADVERTISE_CAPACITY",
		"NO_SUPPORT",
		"NO_CONTAINER_UPDATE",
		"NO_LOGIN",
		"NO_CLUSTER_PAGE",
		"NO_UPGRADES",
		"NO_SECURITY_PATCH",
		"SHOW_NAGWARE",
		"NO_APP_LAUNCH",
		"NO_RUNBOOK",
	}
	if index < 0 || index >= len(names) {
		return "$UNKNOWN"
	}
	return names[index]
}

// Returns the name of the enum
func (e EnforcementActions) GetName() string {
	index := int(e)
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"NO_NODE_ADDITION",
		"NO_ADVERTISE_CAPACITY",
		"NO_SUPPORT",
		"NO_CONTAINER_UPDATE",
		"NO_LOGIN",
		"NO_CLUSTER_PAGE",
		"NO_UPGRADES",
		"NO_SECURITY_PATCH",
		"SHOW_NAGWARE",
		"NO_APP_LAUNCH",
		"NO_RUNBOOK",
	}
	if index < 0 || index >= len(names) {
		return "$UNKNOWN"
	}
	return names[index]
}

// Returns the enum type given a string value
func (e *EnforcementActions) index(name string) EnforcementActions {
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"NO_NODE_ADDITION",
		"NO_ADVERTISE_CAPACITY",
		"NO_SUPPORT",
		"NO_CONTAINER_UPDATE",
		"NO_LOGIN",
		"NO_CLUSTER_PAGE",
		"NO_UPGRADES",
		"NO_SECURITY_PATCH",
		"SHOW_NAGWARE",
		"NO_APP_LAUNCH",
		"NO_RUNBOOK",
	}
	for idx := range names {
		if names[idx] == name {
			return EnforcementActions(idx)
		}
	}
	return ENFORCEMENTACTIONS_UNKNOWN
}

func (e *EnforcementActions) UnmarshalJSON(b []byte) error {
	var enumStr string
	if err := json.Unmarshal(b, &enumStr); err != nil {
		return errors.New(fmt.Sprintf("Unable to unmarshal for EnforcementActions:%s", err))
	}
	*e = e.index(enumStr)
	return nil
}

func (e *EnforcementActions) MarshalJSON() ([]byte, error) {
	b := bytes.NewBufferString(`"`)
	b.WriteString(e.name(int(*e)))
	b.WriteString(`"`)
	return b.Bytes(), nil
}

func (e EnforcementActions) Ref() *EnforcementActions {
	return &e
}

/*
Possible values are LEVEL_10 and LEVEL_20.
*/
type EnforcementLevel int

const (
	ENFORCEMENTLEVEL_UNKNOWN  EnforcementLevel = 0
	ENFORCEMENTLEVEL_REDACTED EnforcementLevel = 1
	ENFORCEMENTLEVEL_LEVEL_10 EnforcementLevel = 2
	ENFORCEMENTLEVEL_LEVEL_20 EnforcementLevel = 3
)

// Returns the name of the enum given an ordinal number
//
// Deprecated: Please use GetName instead of name
func (e *EnforcementLevel) name(index int) string {
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"LEVEL_10",
		"LEVEL_20",
	}
	if index < 0 || index >= len(names) {
		return "$UNKNOWN"
	}
	return names[index]
}

// Returns the name of the enum
func (e EnforcementLevel) GetName() string {
	index := int(e)
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"LEVEL_10",
		"LEVEL_20",
	}
	if index < 0 || index >= len(names) {
		return "$UNKNOWN"
	}
	return names[index]
}

// Returns the enum type given a string value
func (e *EnforcementLevel) index(name string) EnforcementLevel {
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"LEVEL_10",
		"LEVEL_20",
	}
	for idx := range names {
		if names[idx] == name {
			return EnforcementLevel(idx)
		}
	}
	return ENFORCEMENTLEVEL_UNKNOWN
}

func (e *EnforcementLevel) UnmarshalJSON(b []byte) error {
	var enumStr string
	if err := json.Unmarshal(b, &enumStr); err != nil {
		return errors.New(fmt.Sprintf("Unable to unmarshal for EnforcementLevel:%s", err))
	}
	*e = e.index(enumStr)
	return nil
}

func (e *EnforcementLevel) MarshalJSON() ([]byte, error) {
	b := bytes.NewBufferString(`"`)
	b.WriteString(e.name(int(*e)))
	b.WriteString(`"`)
	return b.Bytes(), nil
}

func (e EnforcementLevel) Ref() *EnforcementLevel {
	return &e
}

/*
Possible values are All or None.
*/
type EnforcementPolicy int

const (
	ENFORCEMENTPOLICY_UNKNOWN  EnforcementPolicy = 0
	ENFORCEMENTPOLICY_REDACTED EnforcementPolicy = 1
	ENFORCEMENTPOLICY_ALL      EnforcementPolicy = 2
	ENFORCEMENTPOLICY_NONE     EnforcementPolicy = 3
)

// Returns the name of the enum given an ordinal number
//
// Deprecated: Please use GetName instead of name
func (e *EnforcementPolicy) name(index int) string {
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"ALL",
		"NONE",
	}
	if index < 0 || index >= len(names) {
		return "$UNKNOWN"
	}
	return names[index]
}

// Returns the name of the enum
func (e EnforcementPolicy) GetName() string {
	index := int(e)
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"ALL",
		"NONE",
	}
	if index < 0 || index >= len(names) {
		return "$UNKNOWN"
	}
	return names[index]
}

// Returns the enum type given a string value
func (e *EnforcementPolicy) index(name string) EnforcementPolicy {
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"ALL",
		"NONE",
	}
	for idx := range names {
		if names[idx] == name {
			return EnforcementPolicy(idx)
		}
	}
	return ENFORCEMENTPOLICY_UNKNOWN
}

func (e *EnforcementPolicy) UnmarshalJSON(b []byte) error {
	var enumStr string
	if err := json.Unmarshal(b, &enumStr); err != nil {
		return errors.New(fmt.Sprintf("Unable to unmarshal for EnforcementPolicy:%s", err))
	}
	*e = e.index(enumStr)
	return nil
}

func (e *EnforcementPolicy) MarshalJSON() ([]byte, error) {
	b := bytes.NewBufferString(`"`)
	b.WriteString(e.name(int(*e)))
	b.WriteString(`"`)
	return b.Bytes(), nil
}

func (e EnforcementPolicy) Ref() *EnforcementPolicy {
	return &e
}

/*
Model capturing entitlement details.
*/
type Entitlement struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	/*
	  Attribute for capturing cluster UUID for entitlement.
	*/ClusterExtId *string `json:"clusterExtId,omitempty"`
	/*
	  Attribute for capturing a collection of entitlement details.
	*/Details []EntitlementDetail `json:"details,omitempty"`
	/*
	  A globally unique identifier of an instance that is suitable for external consumption.
	*/ExtId *string `json:"extId,omitempty"`
	/*
	  True value indicates cluster UUID represents Prism Central otherwise Prism Element.
	*/IsMulticluster *bool `json:"isMulticluster,omitempty"`
	/*
	  Indicates whether cluster is registered with PC or not.
	*/IsRegistered *bool `json:"isRegistered,omitempty"`
	/*
	  A HATEOAS style link for the response.  Each link contains a user-friendly name identifying the link and an address for retrieving the particular resource.
	*/Links []import2.ApiLink `json:"links,omitempty"`
	/*
	  Indicates the name of the license. Possible values could be NCI Pro, NCM Ultimate.
	*/Name *string `json:"name,omitempty"`
	/*
	  A globally unique identifier that represents the tenant that owns this entity. The system automatically assigns it, and it and is immutable from an API consumer perspective (some use cases may cause this ID to change - For instance, a use case may require the transfer of ownership of the entity, but these cases are handled automatically on the server).
	*/TenantId *string      `json:"tenantId,omitempty"`
	Type       *ClusterType `json:"type,omitempty"`
}

func (p *Entitlement) MarshalJSON() ([]byte, error) {
	// Create Alias to avoid infinite recursion
	type Alias Entitlement

	// Step 1: Marshal the known fields
	known, err := json.Marshal(Alias(*p))
	if err != nil {
		return nil, err
	}

	// Step 2: Convert known to map for merging
	var knownMap map[string]interface{}
	if err := json.Unmarshal(known, &knownMap); err != nil {
		return nil, err
	}
	delete(knownMap, "$unknownFields")

	// Step 3: Merge unknown fields
	for k, v := range p.UnknownFields_ {
		knownMap[k] = v
	}

	// Step 4: Marshal final merged map
	return json.Marshal(knownMap)
}

func (p *Entitlement) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias Entitlement
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewEntitlement()

	if known.ObjectType_ != nil {
		p.ObjectType_ = known.ObjectType_
	}
	if known.Reserved_ != nil {
		p.Reserved_ = known.Reserved_
	}
	if known.UnknownFields_ != nil {
		p.UnknownFields_ = known.UnknownFields_
	}
	if known.ClusterExtId != nil {
		p.ClusterExtId = known.ClusterExtId
	}
	if known.Details != nil {
		p.Details = known.Details
	}
	if known.ExtId != nil {
		p.ExtId = known.ExtId
	}
	if known.IsMulticluster != nil {
		p.IsMulticluster = known.IsMulticluster
	}
	if known.IsRegistered != nil {
		p.IsRegistered = known.IsRegistered
	}
	if known.Links != nil {
		p.Links = known.Links
	}
	if known.Name != nil {
		p.Name = known.Name
	}
	if known.TenantId != nil {
		p.TenantId = known.TenantId
	}
	if known.Type != nil {
		p.Type = known.Type
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "clusterExtId")
	delete(allFields, "details")
	delete(allFields, "extId")
	delete(allFields, "isMulticluster")
	delete(allFields, "isRegistered")
	delete(allFields, "links")
	delete(allFields, "name")
	delete(allFields, "tenantId")
	delete(allFields, "type")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewEntitlement() *Entitlement {
	p := new(Entitlement)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "licensing.v4.config.Entitlement"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

/*
Model capturing entitlement details.
*/
type EntitlementDetail struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	Category       *LicenseCategory       `json:"category,omitempty"`
	/*
	  Attribute for capturing earliest expiry date across entitlements.
	*/EarliestExpiryDate *time.Time `json:"earliestExpiryDate,omitempty"`
	Meter                *Meter     `json:"meter,omitempty"`
	/*
	  Indicates the name of the license. Possible values could be NCI Pro, NCM Ultimate.
	*/Name *string `json:"name,omitempty"`
	/*
	  Attribute for capturing quantity for entitlement.
	*/Quantity  *float64     `json:"quantity,omitempty"`
	Scope       *Scope       `json:"scope,omitempty"`
	SubCategory *SubCategory `json:"subCategory,omitempty"`
	Type        *LicenseType `json:"type,omitempty"`
}

func (p *EntitlementDetail) MarshalJSON() ([]byte, error) {
	type EntitlementDetailProxy EntitlementDetail

	// Step 1: Marshal known fields via proxy to accommodate fields with date format
	baseStruct := struct {
		*EntitlementDetailProxy
		EarliestExpiryDate string `json:"earliestExpiryDate,omitempty"`
	}{
		EntitlementDetailProxy: (*EntitlementDetailProxy)(p),
		EarliestExpiryDate: func() string {
			if p.EarliestExpiryDate != nil {
				return p.EarliestExpiryDate.Format("2006-01-02")
			} else {
				return ""
			}
		}(),
	}

	known, err := json.Marshal(baseStruct)
	if err != nil {
		return nil, err
	}

	// Step 2: Convert known to map for merging
	var knownMap map[string]interface{}
	if err := json.Unmarshal(known, &knownMap); err != nil {
		return nil, err
	}
	delete(knownMap, "$unknownFields")

	// Step 3: Merge unknown fields
	for k, v := range p.UnknownFields_ {
		knownMap[k] = v
	}

	// Step 4: Marshal final merged map
	return json.Marshal(knownMap)
}

func (p *EntitlementDetail) UnmarshalJSON(b []byte) error {

	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields and custom parsing
	type CustomEntitlementDetail struct {
		ObjectType_        *string                `json:"$objectType,omitempty"`
		Reserved_          map[string]interface{} `json:"$reserved,omitempty"`
		UnknownFields_     map[string]interface{} `json:"$unknownFields,omitempty"`
		Category           *LicenseCategory       `json:"category,omitempty"`
		EarliestExpiryDate string                 `json:"earliestExpiryDate,omitempty"`
		Meter              *Meter                 `json:"meter,omitempty"`
		Name               *string                `json:"name,omitempty"`
		Quantity           *float64               `json:"quantity,omitempty"`
		Scope              *Scope                 `json:"scope,omitempty"`
		SubCategory        *SubCategory           `json:"subCategory,omitempty"`
		Type               *LicenseType           `json:"type,omitempty"`
	}

	var knownFields CustomEntitlementDetail
	if err := json.Unmarshal(b, &knownFields); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewEntitlementDetail()

	// Handle custom date parsing

	if knownFields.ObjectType_ != nil {
		p.ObjectType_ = knownFields.ObjectType_
	}
	// Handle custom date parsing

	if knownFields.Reserved_ != nil {
		p.Reserved_ = knownFields.Reserved_
	}
	// Handle custom date parsing

	if knownFields.UnknownFields_ != nil {
		p.UnknownFields_ = knownFields.UnknownFields_
	}
	// Handle custom date parsing

	if knownFields.Category != nil {
		p.Category = knownFields.Category
	}
	// Handle custom date parsing

	// Custom date parsing logic for Date field
	if knownFields.EarliestExpiryDate != "" {
		parsedEarliestExpiryDate, err := time.Parse("2006-01-02", knownFields.EarliestExpiryDate)
		if err != nil {
			return errors.New(fmt.Sprintf("Unable to unmarshal field EarliestExpiryDate in struct EntitlementDetail: %s", err))
		}
		p.EarliestExpiryDate = &parsedEarliestExpiryDate
	}
	// Handle custom date parsing

	if knownFields.Meter != nil {
		p.Meter = knownFields.Meter
	}
	// Handle custom date parsing

	if knownFields.Name != nil {
		p.Name = knownFields.Name
	}
	// Handle custom date parsing

	if knownFields.Quantity != nil {
		p.Quantity = knownFields.Quantity
	}
	// Handle custom date parsing

	if knownFields.Scope != nil {
		p.Scope = knownFields.Scope
	}
	// Handle custom date parsing

	if knownFields.SubCategory != nil {
		p.SubCategory = knownFields.SubCategory
	}
	// Handle custom date parsing

	if knownFields.Type != nil {
		p.Type = knownFields.Type
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "category")
	delete(allFields, "earliestExpiryDate")
	delete(allFields, "meter")
	delete(allFields, "name")
	delete(allFields, "quantity")
	delete(allFields, "scope")
	delete(allFields, "subCategory")
	delete(allFields, "type")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewEntitlementDetail() *EntitlementDetail {
	p := new(EntitlementDetail)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "licensing.v4.config.EntitlementDetail"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

type EntitlementDetailProjection struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	Category       *LicenseCategory       `json:"category,omitempty"`
	/*
	  Attribute for capturing earliest expiry date across entitlements.
	*/EarliestExpiryDate *time.Time `json:"earliestExpiryDate,omitempty"`
	Meter                *Meter     `json:"meter,omitempty"`
	/*
	  Indicates the name of the license. Possible values could be NCI Pro, NCM Ultimate.
	*/Name *string `json:"name,omitempty"`
	/*
	  Attribute for capturing quantity for entitlement.
	*/Quantity  *float64     `json:"quantity,omitempty"`
	Scope       *Scope       `json:"scope,omitempty"`
	SubCategory *SubCategory `json:"subCategory,omitempty"`
	Type        *LicenseType `json:"type,omitempty"`
}

func (p *EntitlementDetailProjection) MarshalJSON() ([]byte, error) {
	type EntitlementDetailProjectionProxy EntitlementDetailProjection

	// Step 1: Marshal known fields via proxy to accommodate fields with date format
	baseStruct := struct {
		*EntitlementDetailProjectionProxy
		EarliestExpiryDate string `json:"earliestExpiryDate,omitempty"`
	}{
		EntitlementDetailProjectionProxy: (*EntitlementDetailProjectionProxy)(p),
		EarliestExpiryDate: func() string {
			if p.EarliestExpiryDate != nil {
				return p.EarliestExpiryDate.Format("2006-01-02")
			} else {
				return ""
			}
		}(),
	}

	known, err := json.Marshal(baseStruct)
	if err != nil {
		return nil, err
	}

	// Step 2: Convert known to map for merging
	var knownMap map[string]interface{}
	if err := json.Unmarshal(known, &knownMap); err != nil {
		return nil, err
	}
	delete(knownMap, "$unknownFields")

	// Step 3: Merge unknown fields
	for k, v := range p.UnknownFields_ {
		knownMap[k] = v
	}

	// Step 4: Marshal final merged map
	return json.Marshal(knownMap)
}

func (p *EntitlementDetailProjection) UnmarshalJSON(b []byte) error {

	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields and custom parsing
	type CustomEntitlementDetailProjection struct {
		ObjectType_        *string                `json:"$objectType,omitempty"`
		Reserved_          map[string]interface{} `json:"$reserved,omitempty"`
		UnknownFields_     map[string]interface{} `json:"$unknownFields,omitempty"`
		Category           *LicenseCategory       `json:"category,omitempty"`
		EarliestExpiryDate string                 `json:"earliestExpiryDate,omitempty"`
		Meter              *Meter                 `json:"meter,omitempty"`
		Name               *string                `json:"name,omitempty"`
		Quantity           *float64               `json:"quantity,omitempty"`
		Scope              *Scope                 `json:"scope,omitempty"`
		SubCategory        *SubCategory           `json:"subCategory,omitempty"`
		Type               *LicenseType           `json:"type,omitempty"`
	}

	var knownFields CustomEntitlementDetailProjection
	if err := json.Unmarshal(b, &knownFields); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewEntitlementDetailProjection()

	// Handle custom date parsing

	if knownFields.ObjectType_ != nil {
		p.ObjectType_ = knownFields.ObjectType_
	}
	// Handle custom date parsing

	if knownFields.Reserved_ != nil {
		p.Reserved_ = knownFields.Reserved_
	}
	// Handle custom date parsing

	if knownFields.UnknownFields_ != nil {
		p.UnknownFields_ = knownFields.UnknownFields_
	}
	// Handle custom date parsing

	if knownFields.Category != nil {
		p.Category = knownFields.Category
	}
	// Handle custom date parsing

	// Custom date parsing logic for Date field
	if knownFields.EarliestExpiryDate != "" {
		parsedEarliestExpiryDate, err := time.Parse("2006-01-02", knownFields.EarliestExpiryDate)
		if err != nil {
			return errors.New(fmt.Sprintf("Unable to unmarshal field EarliestExpiryDate in struct EntitlementDetailProjection: %s", err))
		}
		p.EarliestExpiryDate = &parsedEarliestExpiryDate
	}
	// Handle custom date parsing

	if knownFields.Meter != nil {
		p.Meter = knownFields.Meter
	}
	// Handle custom date parsing

	if knownFields.Name != nil {
		p.Name = knownFields.Name
	}
	// Handle custom date parsing

	if knownFields.Quantity != nil {
		p.Quantity = knownFields.Quantity
	}
	// Handle custom date parsing

	if knownFields.Scope != nil {
		p.Scope = knownFields.Scope
	}
	// Handle custom date parsing

	if knownFields.SubCategory != nil {
		p.SubCategory = knownFields.SubCategory
	}
	// Handle custom date parsing

	if knownFields.Type != nil {
		p.Type = knownFields.Type
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "category")
	delete(allFields, "earliestExpiryDate")
	delete(allFields, "meter")
	delete(allFields, "name")
	delete(allFields, "quantity")
	delete(allFields, "scope")
	delete(allFields, "subCategory")
	delete(allFields, "type")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewEntitlementDetailProjection() *EntitlementDetailProjection {
	p := new(EntitlementDetailProjection)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "licensing.v4.config.EntitlementDetailProjection"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

type EntitlementProjection struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	/*
	  Attribute for capturing cluster UUID for entitlement.
	*/ClusterExtId *string `json:"clusterExtId,omitempty"`
	/*
	  Attribute for capturing a collection of entitlement details.
	*/Details                   []EntitlementDetail           `json:"details,omitempty"`
	EntitlementDetailProjection []EntitlementDetailProjection `json:"entitlementDetailProjection,omitempty"`
	/*
	  A globally unique identifier of an instance that is suitable for external consumption.
	*/ExtId *string `json:"extId,omitempty"`
	/*
	  True value indicates cluster UUID represents Prism Central otherwise Prism Element.
	*/IsMulticluster *bool `json:"isMulticluster,omitempty"`
	/*
	  Indicates whether cluster is registered with PC or not.
	*/IsRegistered *bool `json:"isRegistered,omitempty"`
	/*
	  A HATEOAS style link for the response.  Each link contains a user-friendly name identifying the link and an address for retrieving the particular resource.
	*/Links []import2.ApiLink `json:"links,omitempty"`
	/*
	  Indicates the name of the license. Possible values could be NCI Pro, NCM Ultimate.
	*/Name *string `json:"name,omitempty"`
	/*
	  A globally unique identifier that represents the tenant that owns this entity. The system automatically assigns it, and it and is immutable from an API consumer perspective (some use cases may cause this ID to change - For instance, a use case may require the transfer of ownership of the entity, but these cases are handled automatically on the server).
	*/TenantId *string      `json:"tenantId,omitempty"`
	Type       *ClusterType `json:"type,omitempty"`
}

func (p *EntitlementProjection) MarshalJSON() ([]byte, error) {
	// Create Alias to avoid infinite recursion
	type Alias EntitlementProjection

	// Step 1: Marshal the known fields
	known, err := json.Marshal(Alias(*p))
	if err != nil {
		return nil, err
	}

	// Step 2: Convert known to map for merging
	var knownMap map[string]interface{}
	if err := json.Unmarshal(known, &knownMap); err != nil {
		return nil, err
	}
	delete(knownMap, "$unknownFields")

	// Step 3: Merge unknown fields
	for k, v := range p.UnknownFields_ {
		knownMap[k] = v
	}

	// Step 4: Marshal final merged map
	return json.Marshal(knownMap)
}

func (p *EntitlementProjection) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias EntitlementProjection
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewEntitlementProjection()

	if known.ObjectType_ != nil {
		p.ObjectType_ = known.ObjectType_
	}
	if known.Reserved_ != nil {
		p.Reserved_ = known.Reserved_
	}
	if known.UnknownFields_ != nil {
		p.UnknownFields_ = known.UnknownFields_
	}
	if known.ClusterExtId != nil {
		p.ClusterExtId = known.ClusterExtId
	}
	if known.Details != nil {
		p.Details = known.Details
	}
	if known.EntitlementDetailProjection != nil {
		p.EntitlementDetailProjection = known.EntitlementDetailProjection
	}
	if known.ExtId != nil {
		p.ExtId = known.ExtId
	}
	if known.IsMulticluster != nil {
		p.IsMulticluster = known.IsMulticluster
	}
	if known.IsRegistered != nil {
		p.IsRegistered = known.IsRegistered
	}
	if known.Links != nil {
		p.Links = known.Links
	}
	if known.Name != nil {
		p.Name = known.Name
	}
	if known.TenantId != nil {
		p.TenantId = known.TenantId
	}
	if known.Type != nil {
		p.Type = known.Type
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "clusterExtId")
	delete(allFields, "details")
	delete(allFields, "entitlementDetailProjection")
	delete(allFields, "extId")
	delete(allFields, "isMulticluster")
	delete(allFields, "isRegistered")
	delete(allFields, "links")
	delete(allFields, "name")
	delete(allFields, "tenantId")
	delete(allFields, "type")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewEntitlementProjection() *EntitlementProjection {
	p := new(EntitlementProjection)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "licensing.v4.config.EntitlementProjection"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

/*
License details of expired license.
*/
type ExpiredLicense struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	Category       *LicenseCategory       `json:"category,omitempty"`
	/*
	  Indicates the expiration date of the license.
	*/ExpiryDate *time.Time `json:"expiryDate,omitempty"`
	/*
	  A globally unique identifier of an instance that is suitable for external consumption.
	*/ExtId *string `json:"extId,omitempty"`
	/*
	  License ID of expired license.
	*/LicenseId *string `json:"licenseId,omitempty"`
	/*
	  A HATEOAS style link for the response.  Each link contains a user-friendly name identifying the link and an address for retrieving the particular resource.
	*/Links []import2.ApiLink `json:"links,omitempty"`
	Meter   *Meter            `json:"meter,omitempty"`
	/*
	  Indicates name of the license. Possible values could be NCI Pro, NCM Ultimate.
	*/Name      *string      `json:"name,omitempty"`
	SubCategory *SubCategory `json:"subCategory,omitempty"`
	/*
	  A globally unique identifier that represents the tenant that owns this entity. The system automatically assigns it, and it and is immutable from an API consumer perspective (some use cases may cause this ID to change - For instance, a use case may require the transfer of ownership of the entity, but these cases are handled automatically on the server).
	*/TenantId *string      `json:"tenantId,omitempty"`
	Type       *LicenseType `json:"type,omitempty"`
	/*
	  Indicates the expired quantity of the license.
	*/UsedQuantity *float64 `json:"usedQuantity,omitempty"`
}

func (p *ExpiredLicense) MarshalJSON() ([]byte, error) {
	type ExpiredLicenseProxy ExpiredLicense

	// Step 1: Marshal known fields via proxy to accommodate fields with date format
	baseStruct := struct {
		*ExpiredLicenseProxy
		ExpiryDate string `json:"expiryDate,omitempty"`
	}{
		ExpiredLicenseProxy: (*ExpiredLicenseProxy)(p),
		ExpiryDate: func() string {
			if p.ExpiryDate != nil {
				return p.ExpiryDate.Format("2006-01-02")
			} else {
				return ""
			}
		}(),
	}

	known, err := json.Marshal(baseStruct)
	if err != nil {
		return nil, err
	}

	// Step 2: Convert known to map for merging
	var knownMap map[string]interface{}
	if err := json.Unmarshal(known, &knownMap); err != nil {
		return nil, err
	}
	delete(knownMap, "$unknownFields")

	// Step 3: Merge unknown fields
	for k, v := range p.UnknownFields_ {
		knownMap[k] = v
	}

	// Step 4: Marshal final merged map
	return json.Marshal(knownMap)
}

func (p *ExpiredLicense) UnmarshalJSON(b []byte) error {

	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields and custom parsing
	type CustomExpiredLicense struct {
		ObjectType_    *string                `json:"$objectType,omitempty"`
		Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
		UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
		Category       *LicenseCategory       `json:"category,omitempty"`
		ExpiryDate     string                 `json:"expiryDate,omitempty"`
		ExtId          *string                `json:"extId,omitempty"`
		LicenseId      *string                `json:"licenseId,omitempty"`
		Links          []import2.ApiLink      `json:"links,omitempty"`
		Meter          *Meter                 `json:"meter,omitempty"`
		Name           *string                `json:"name,omitempty"`
		SubCategory    *SubCategory           `json:"subCategory,omitempty"`
		TenantId       *string                `json:"tenantId,omitempty"`
		Type           *LicenseType           `json:"type,omitempty"`
		UsedQuantity   *float64               `json:"usedQuantity,omitempty"`
	}

	var knownFields CustomExpiredLicense
	if err := json.Unmarshal(b, &knownFields); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewExpiredLicense()

	// Handle custom date parsing

	if knownFields.ObjectType_ != nil {
		p.ObjectType_ = knownFields.ObjectType_
	}
	// Handle custom date parsing

	if knownFields.Reserved_ != nil {
		p.Reserved_ = knownFields.Reserved_
	}
	// Handle custom date parsing

	if knownFields.UnknownFields_ != nil {
		p.UnknownFields_ = knownFields.UnknownFields_
	}
	// Handle custom date parsing

	if knownFields.Category != nil {
		p.Category = knownFields.Category
	}
	// Handle custom date parsing

	// Custom date parsing logic for Date field
	if knownFields.ExpiryDate != "" {
		parsedExpiryDate, err := time.Parse("2006-01-02", knownFields.ExpiryDate)
		if err != nil {
			return errors.New(fmt.Sprintf("Unable to unmarshal field ExpiryDate in struct ExpiredLicense: %s", err))
		}
		p.ExpiryDate = &parsedExpiryDate
	}
	// Handle custom date parsing

	if knownFields.ExtId != nil {
		p.ExtId = knownFields.ExtId
	}
	// Handle custom date parsing

	if knownFields.LicenseId != nil {
		p.LicenseId = knownFields.LicenseId
	}
	// Handle custom date parsing

	if knownFields.Links != nil {
		p.Links = knownFields.Links
	}
	// Handle custom date parsing

	if knownFields.Meter != nil {
		p.Meter = knownFields.Meter
	}
	// Handle custom date parsing

	if knownFields.Name != nil {
		p.Name = knownFields.Name
	}
	// Handle custom date parsing

	if knownFields.SubCategory != nil {
		p.SubCategory = knownFields.SubCategory
	}
	// Handle custom date parsing

	if knownFields.TenantId != nil {
		p.TenantId = knownFields.TenantId
	}
	// Handle custom date parsing

	if knownFields.Type != nil {
		p.Type = knownFields.Type
	}
	// Handle custom date parsing

	if knownFields.UsedQuantity != nil {
		p.UsedQuantity = knownFields.UsedQuantity
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "category")
	delete(allFields, "expiryDate")
	delete(allFields, "extId")
	delete(allFields, "licenseId")
	delete(allFields, "links")
	delete(allFields, "meter")
	delete(allFields, "name")
	delete(allFields, "subCategory")
	delete(allFields, "tenantId")
	delete(allFields, "type")
	delete(allFields, "usedQuantity")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewExpiredLicense() *ExpiredLicense {
	p := new(ExpiredLicense)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "licensing.v4.config.ExpiredLicense"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

/*
Response object containing feature details like name, description, license type and category mapping and others.
*/
type Feature struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	/*
	  A globally unique identifier of an instance that is suitable for external consumption.
	*/ExtId            *string          `json:"extId,omitempty"`
	LicenseCategory    *LicenseCategory `json:"licenseCategory,omitempty"`
	LicenseSubCategory *SubCategory     `json:"licenseSubCategory,omitempty"`
	LicenseType        *LicenseType     `json:"licenseType,omitempty"`
	/*
	  A HATEOAS style link for the response.  Each link contains a user-friendly name identifying the link and an address for retrieving the particular resource.
	*/Links []import2.ApiLink `json:"links,omitempty"`
	/*
	  Name of feature like dp_recovery, dp_backup_tiering.
	*/Name *string `json:"name,omitempty"`
	Scope  *Scope  `json:"scope,omitempty"`
	/*
	  A globally unique identifier that represents the tenant that owns this entity. The system automatically assigns it, and it and is immutable from an API consumer perspective (some use cases may cause this ID to change - For instance, a use case may require the transfer of ownership of the entity, but these cases are handled automatically on the server).
	*/TenantId *string `json:"tenantId,omitempty"`
	/*

	 */ValueItemDiscriminator_ *string `json:"$valueItemDiscriminator,omitempty"`
	/*
	  Value of feature, it could be true, false or integer.
	*/Value   *OneOfFeatureValue `json:"value,omitempty"`
	ValueType *ValueType         `json:"valueType,omitempty"`
}

func (p *Feature) MarshalJSON() ([]byte, error) {
	// Create Alias to avoid infinite recursion
	type Alias Feature

	// Step 1: Marshal the known fields
	known, err := json.Marshal(Alias(*p))
	if err != nil {
		return nil, err
	}

	// Step 2: Convert known to map for merging
	var knownMap map[string]interface{}
	if err := json.Unmarshal(known, &knownMap); err != nil {
		return nil, err
	}
	delete(knownMap, "$unknownFields")

	// Step 3: Merge unknown fields
	for k, v := range p.UnknownFields_ {
		knownMap[k] = v
	}

	// Step 4: Marshal final merged map
	return json.Marshal(knownMap)
}

func (p *Feature) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias Feature
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewFeature()

	if known.ObjectType_ != nil {
		p.ObjectType_ = known.ObjectType_
	}
	if known.Reserved_ != nil {
		p.Reserved_ = known.Reserved_
	}
	if known.UnknownFields_ != nil {
		p.UnknownFields_ = known.UnknownFields_
	}
	if known.ExtId != nil {
		p.ExtId = known.ExtId
	}
	if known.LicenseCategory != nil {
		p.LicenseCategory = known.LicenseCategory
	}
	if known.LicenseSubCategory != nil {
		p.LicenseSubCategory = known.LicenseSubCategory
	}
	if known.LicenseType != nil {
		p.LicenseType = known.LicenseType
	}
	if known.Links != nil {
		p.Links = known.Links
	}
	if known.Name != nil {
		p.Name = known.Name
	}
	if known.Scope != nil {
		p.Scope = known.Scope
	}
	if known.TenantId != nil {
		p.TenantId = known.TenantId
	}
	if known.ValueItemDiscriminator_ != nil {
		p.ValueItemDiscriminator_ = known.ValueItemDiscriminator_
	}
	if known.Value != nil {
		p.Value = known.Value
	}
	if known.ValueType != nil {
		p.ValueType = known.ValueType
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "extId")
	delete(allFields, "licenseCategory")
	delete(allFields, "licenseSubCategory")
	delete(allFields, "licenseType")
	delete(allFields, "links")
	delete(allFields, "name")
	delete(allFields, "scope")
	delete(allFields, "tenantId")
	delete(allFields, "$valueItemDiscriminator")
	delete(allFields, "value")
	delete(allFields, "valueType")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewFeature() *Feature {
	p := new(Feature)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "licensing.v4.config.Feature"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

func (p *Feature) GetValue() interface{} {
	if nil == p.Value {
		return nil
	}
	return p.Value.GetValue()
}

func (p *Feature) SetValue(v interface{}) error {
	if nil == p.Value {
		p.Value = NewOneOfFeatureValue()
	}
	e := p.Value.SetValue(v)
	if nil == e {
		if nil == p.ValueItemDiscriminator_ {
			p.ValueItemDiscriminator_ = new(string)
		}
		*p.ValueItemDiscriminator_ = *p.Value.Discriminator
	}
	return e
}

/*
Model for capturing feature details.
*/
type FeatureDetail struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	/*
	  Attribute for feature description.
	*/Description *string `json:"description,omitempty"`
	/*
	  Attribute for capturing feature id like VULCAN, APP_MONITORING.
	*/FeatureId *string `json:"featureId,omitempty"`
	/*
	  Attribute for capturing feature name like Application Monitoring.
	*/Name *string `json:"name,omitempty"`
}

func (p *FeatureDetail) MarshalJSON() ([]byte, error) {
	// Create Alias to avoid infinite recursion
	type Alias FeatureDetail

	// Step 1: Marshal the known fields
	known, err := json.Marshal(Alias(*p))
	if err != nil {
		return nil, err
	}

	// Step 2: Convert known to map for merging
	var knownMap map[string]interface{}
	if err := json.Unmarshal(known, &knownMap); err != nil {
		return nil, err
	}
	delete(knownMap, "$unknownFields")

	// Step 3: Merge unknown fields
	for k, v := range p.UnknownFields_ {
		knownMap[k] = v
	}

	// Step 4: Marshal final merged map
	return json.Marshal(knownMap)
}

func (p *FeatureDetail) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias FeatureDetail
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewFeatureDetail()

	if known.ObjectType_ != nil {
		p.ObjectType_ = known.ObjectType_
	}
	if known.Reserved_ != nil {
		p.Reserved_ = known.Reserved_
	}
	if known.UnknownFields_ != nil {
		p.UnknownFields_ = known.UnknownFields_
	}
	if known.Description != nil {
		p.Description = known.Description
	}
	if known.FeatureId != nil {
		p.FeatureId = known.FeatureId
	}
	if known.Name != nil {
		p.Name = known.Name
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "description")
	delete(allFields, "featureId")
	delete(allFields, "name")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewFeatureDetail() *FeatureDetail {
	p := new(FeatureDetail)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "licensing.v4.config.FeatureDetail"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

type FeatureProjection struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	/*
	  A globally unique identifier of an instance that is suitable for external consumption.
	*/ExtId            *string          `json:"extId,omitempty"`
	LicenseCategory    *LicenseCategory `json:"licenseCategory,omitempty"`
	LicenseSubCategory *SubCategory     `json:"licenseSubCategory,omitempty"`
	LicenseType        *LicenseType     `json:"licenseType,omitempty"`
	/*
	  A HATEOAS style link for the response.  Each link contains a user-friendly name identifying the link and an address for retrieving the particular resource.
	*/Links []import2.ApiLink `json:"links,omitempty"`
	/*
	  Name of feature like dp_recovery, dp_backup_tiering.
	*/Name *string `json:"name,omitempty"`
	Scope  *Scope  `json:"scope,omitempty"`
	/*
	  A globally unique identifier that represents the tenant that owns this entity. The system automatically assigns it, and it and is immutable from an API consumer perspective (some use cases may cause this ID to change - For instance, a use case may require the transfer of ownership of the entity, but these cases are handled automatically on the server).
	*/TenantId              *string `json:"tenantId,omitempty"`
	ValueItemDiscriminator_ *string `json:"$valueItemDiscriminator,omitempty"`
	/*
	  Value of feature, it could be true, false or integer.
	*/Value   *OneOfFeatureProjectionValue `json:"value,omitempty"`
	ValueType *ValueType                   `json:"valueType,omitempty"`
}

func (p *FeatureProjection) MarshalJSON() ([]byte, error) {
	// Create Alias to avoid infinite recursion
	type Alias FeatureProjection

	// Step 1: Marshal the known fields
	known, err := json.Marshal(Alias(*p))
	if err != nil {
		return nil, err
	}

	// Step 2: Convert known to map for merging
	var knownMap map[string]interface{}
	if err := json.Unmarshal(known, &knownMap); err != nil {
		return nil, err
	}
	delete(knownMap, "$unknownFields")

	// Step 3: Merge unknown fields
	for k, v := range p.UnknownFields_ {
		knownMap[k] = v
	}

	// Step 4: Marshal final merged map
	return json.Marshal(knownMap)
}

func (p *FeatureProjection) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias FeatureProjection
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewFeatureProjection()

	if known.ObjectType_ != nil {
		p.ObjectType_ = known.ObjectType_
	}
	if known.Reserved_ != nil {
		p.Reserved_ = known.Reserved_
	}
	if known.UnknownFields_ != nil {
		p.UnknownFields_ = known.UnknownFields_
	}
	if known.ExtId != nil {
		p.ExtId = known.ExtId
	}
	if known.LicenseCategory != nil {
		p.LicenseCategory = known.LicenseCategory
	}
	if known.LicenseSubCategory != nil {
		p.LicenseSubCategory = known.LicenseSubCategory
	}
	if known.LicenseType != nil {
		p.LicenseType = known.LicenseType
	}
	if known.Links != nil {
		p.Links = known.Links
	}
	if known.Name != nil {
		p.Name = known.Name
	}
	if known.Scope != nil {
		p.Scope = known.Scope
	}
	if known.TenantId != nil {
		p.TenantId = known.TenantId
	}
	if known.ValueItemDiscriminator_ != nil {
		p.ValueItemDiscriminator_ = known.ValueItemDiscriminator_
	}
	if known.Value != nil {
		p.Value = known.Value
	}
	if known.ValueType != nil {
		p.ValueType = known.ValueType
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "extId")
	delete(allFields, "licenseCategory")
	delete(allFields, "licenseSubCategory")
	delete(allFields, "licenseType")
	delete(allFields, "links")
	delete(allFields, "name")
	delete(allFields, "scope")
	delete(allFields, "tenantId")
	delete(allFields, "$valueItemDiscriminator")
	delete(allFields, "value")
	delete(allFields, "valueType")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewFeatureProjection() *FeatureProjection {
	p := new(FeatureProjection)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "licensing.v4.config.FeatureProjection"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

/*
Model capturing feature info and associated clusters.
*/
type FeatureViolation struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	/*
	  Description of entity for which feature violation is thrown.
	Examples: 1) Vm with uuid 000604af-3aa4-9cfe-1c6a-ac1f6b357fb7.
	          2) Storage Container bucket-data-prod
	          3) Protection Domain pd_prod with Application consistency group prod.
	*/AffectedEntity *string `json:"affectedEntity,omitempty"`
	/*
	  Attribute for feature description.
	*/Description *string `json:"description,omitempty"`
	/*
	  Attribute for capturing feature id like VULCAN, APP_MONITORING.
	*/FeatureId *string `json:"featureId,omitempty"`
	/*
	  Attribute for capturing feature name like Application Monitoring.
	*/Name *string `json:"name,omitempty"`
}

func (p *FeatureViolation) MarshalJSON() ([]byte, error) {
	// Create Alias to avoid infinite recursion
	type Alias FeatureViolation

	// Step 1: Marshal the known fields
	known, err := json.Marshal(Alias(*p))
	if err != nil {
		return nil, err
	}

	// Step 2: Convert known to map for merging
	var knownMap map[string]interface{}
	if err := json.Unmarshal(known, &knownMap); err != nil {
		return nil, err
	}
	delete(knownMap, "$unknownFields")

	// Step 3: Merge unknown fields
	for k, v := range p.UnknownFields_ {
		knownMap[k] = v
	}

	// Step 4: Marshal final merged map
	return json.Marshal(knownMap)
}

func (p *FeatureViolation) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias FeatureViolation
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewFeatureViolation()

	if known.ObjectType_ != nil {
		p.ObjectType_ = known.ObjectType_
	}
	if known.Reserved_ != nil {
		p.Reserved_ = known.Reserved_
	}
	if known.UnknownFields_ != nil {
		p.UnknownFields_ = known.UnknownFields_
	}
	if known.AffectedEntity != nil {
		p.AffectedEntity = known.AffectedEntity
	}
	if known.Description != nil {
		p.Description = known.Description
	}
	if known.FeatureId != nil {
		p.FeatureId = known.FeatureId
	}
	if known.Name != nil {
		p.Name = known.Name
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "affectedEntity")
	delete(allFields, "description")
	delete(allFields, "featureId")
	delete(allFields, "name")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewFeatureViolation() *FeatureViolation {
	p := new(FeatureViolation)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "licensing.v4.config.FeatureViolation"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

/*
REST response for all response codes in API path /licensing/v4.4/config/license-keys/{extId} Get operation
*/
type GetLicenseKeyApiResponse struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	/*

	 */DataItemDiscriminator_ *string                            `json:"$dataItemDiscriminator,omitempty"`
	Data                      *OneOfGetLicenseKeyApiResponseData `json:"data,omitempty"`
	Metadata                  *import2.ApiResponseMetadata       `json:"metadata,omitempty"`
}

func (p *GetLicenseKeyApiResponse) MarshalJSON() ([]byte, error) {
	// Create Alias to avoid infinite recursion
	type Alias GetLicenseKeyApiResponse

	// Step 1: Marshal the known fields
	known, err := json.Marshal(Alias(*p))
	if err != nil {
		return nil, err
	}

	// Step 2: Convert known to map for merging
	var knownMap map[string]interface{}
	if err := json.Unmarshal(known, &knownMap); err != nil {
		return nil, err
	}
	delete(knownMap, "$unknownFields")

	// Step 3: Merge unknown fields
	for k, v := range p.UnknownFields_ {
		knownMap[k] = v
	}

	// Step 4: Marshal final merged map
	return json.Marshal(knownMap)
}

func (p *GetLicenseKeyApiResponse) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias GetLicenseKeyApiResponse
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewGetLicenseKeyApiResponse()

	if known.ObjectType_ != nil {
		p.ObjectType_ = known.ObjectType_
	}
	if known.Reserved_ != nil {
		p.Reserved_ = known.Reserved_
	}
	if known.UnknownFields_ != nil {
		p.UnknownFields_ = known.UnknownFields_
	}
	if known.DataItemDiscriminator_ != nil {
		p.DataItemDiscriminator_ = known.DataItemDiscriminator_
	}
	if known.Data != nil {
		p.Data = known.Data
	}
	if known.Metadata != nil {
		p.Metadata = known.Metadata
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "$dataItemDiscriminator")
	delete(allFields, "data")
	delete(allFields, "metadata")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewGetLicenseKeyApiResponse() *GetLicenseKeyApiResponse {
	p := new(GetLicenseKeyApiResponse)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "licensing.v4.config.GetLicenseKeyApiResponse"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

func (p *GetLicenseKeyApiResponse) GetData() interface{} {
	if nil == p.Data {
		return nil
	}
	return p.Data.GetValue()
}

func (p *GetLicenseKeyApiResponse) SetData(v interface{}) error {
	if nil == p.Data {
		p.Data = NewOneOfGetLicenseKeyApiResponseData()
	}
	e := p.Data.SetValue(v)
	if nil == e {
		if nil == p.DataItemDiscriminator_ {
			p.DataItemDiscriminator_ = new(string)
		}
		*p.DataItemDiscriminator_ = *p.Data.Discriminator
	}
	return e
}

/*
REST response for all response codes in API path /licensing/v4.4/config/settings/{extId} Get operation
*/
type GetSettingApiResponse struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	/*

	 */DataItemDiscriminator_ *string                         `json:"$dataItemDiscriminator,omitempty"`
	Data                      *OneOfGetSettingApiResponseData `json:"data,omitempty"`
	Metadata                  *import2.ApiResponseMetadata    `json:"metadata,omitempty"`
}

func (p *GetSettingApiResponse) MarshalJSON() ([]byte, error) {
	// Create Alias to avoid infinite recursion
	type Alias GetSettingApiResponse

	// Step 1: Marshal the known fields
	known, err := json.Marshal(Alias(*p))
	if err != nil {
		return nil, err
	}

	// Step 2: Convert known to map for merging
	var knownMap map[string]interface{}
	if err := json.Unmarshal(known, &knownMap); err != nil {
		return nil, err
	}
	delete(knownMap, "$unknownFields")

	// Step 3: Merge unknown fields
	for k, v := range p.UnknownFields_ {
		knownMap[k] = v
	}

	// Step 4: Marshal final merged map
	return json.Marshal(knownMap)
}

func (p *GetSettingApiResponse) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias GetSettingApiResponse
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewGetSettingApiResponse()

	if known.ObjectType_ != nil {
		p.ObjectType_ = known.ObjectType_
	}
	if known.Reserved_ != nil {
		p.Reserved_ = known.Reserved_
	}
	if known.UnknownFields_ != nil {
		p.UnknownFields_ = known.UnknownFields_
	}
	if known.DataItemDiscriminator_ != nil {
		p.DataItemDiscriminator_ = known.DataItemDiscriminator_
	}
	if known.Data != nil {
		p.Data = known.Data
	}
	if known.Metadata != nil {
		p.Metadata = known.Metadata
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "$dataItemDiscriminator")
	delete(allFields, "data")
	delete(allFields, "metadata")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewGetSettingApiResponse() *GetSettingApiResponse {
	p := new(GetSettingApiResponse)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "licensing.v4.config.GetSettingApiResponse"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

func (p *GetSettingApiResponse) GetData() interface{} {
	if nil == p.Data {
		return nil
	}
	return p.Data.GetValue()
}

func (p *GetSettingApiResponse) SetData(v interface{}) error {
	if nil == p.Data {
		p.Data = NewOneOfGetSettingApiResponseData()
	}
	e := p.Data.SetValue(v)
	if nil == e {
		if nil == p.DataItemDiscriminator_ {
			p.DataItemDiscriminator_ = new(string)
		}
		*p.DataItemDiscriminator_ = *p.Data.Discriminator
	}
	return e
}

/*
Model containing license details like id, type, category, sub-category, scope and others.
*/
type License struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	Category       *LicenseCategory       `json:"category,omitempty"`
	/*
	  Array containing information about the clusters where these licenses are used.
	*/ConsumptionDetails []Consumption `json:"consumptionDetails,omitempty"`
	/*
	  Indicates the expiration date of the license.
	*/ExpiryDate *time.Time `json:"expiryDate,omitempty"`
	/*
	  A globally unique identifier of an instance that is suitable for external consumption.
	*/ExtId *string `json:"extId,omitempty"`
	/*
	  A HATEOAS style link for the response.  Each link contains a user-friendly name identifying the link and an address for retrieving the particular resource.
	*/Links []import2.ApiLink `json:"links,omitempty"`
	Meter   *Meter            `json:"meter,omitempty"`
	/*
	  Indicates name of the license. Possible values could be NCI Pro, NCM Ultimate.
	*/Name *string `json:"name,omitempty"`
	/*
	  Total quantity of license consumed.
	*/Quantity *float64 `json:"quantity,omitempty"`
	/*
	  Attribute for capturing salesforce generated license identifier e.g. LIC-XXX.
	*/SalesforceLicenseId *string      `json:"salesforceLicenseId,omitempty"`
	Scope                 *Scope       `json:"scope,omitempty"`
	SubCategory           *SubCategory `json:"subCategory,omitempty"`
	/*
	  A globally unique identifier that represents the tenant that owns this entity. The system automatically assigns it, and it and is immutable from an API consumer perspective (some use cases may cause this ID to change - For instance, a use case may require the transfer of ownership of the entity, but these cases are handled automatically on the server).
	*/TenantId *string      `json:"tenantId,omitempty"`
	Type       *LicenseType `json:"type,omitempty"`
}

func (p *License) MarshalJSON() ([]byte, error) {
	type LicenseProxy License

	// Step 1: Marshal known fields via proxy to accommodate fields with date format
	baseStruct := struct {
		*LicenseProxy
		ExpiryDate string `json:"expiryDate,omitempty"`
	}{
		LicenseProxy: (*LicenseProxy)(p),
		ExpiryDate: func() string {
			if p.ExpiryDate != nil {
				return p.ExpiryDate.Format("2006-01-02")
			} else {
				return ""
			}
		}(),
	}

	known, err := json.Marshal(baseStruct)
	if err != nil {
		return nil, err
	}

	// Step 2: Convert known to map for merging
	var knownMap map[string]interface{}
	if err := json.Unmarshal(known, &knownMap); err != nil {
		return nil, err
	}
	delete(knownMap, "$unknownFields")

	// Step 3: Merge unknown fields
	for k, v := range p.UnknownFields_ {
		knownMap[k] = v
	}

	// Step 4: Marshal final merged map
	return json.Marshal(knownMap)
}

func (p *License) UnmarshalJSON(b []byte) error {

	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields and custom parsing
	type CustomLicense struct {
		ObjectType_         *string                `json:"$objectType,omitempty"`
		Reserved_           map[string]interface{} `json:"$reserved,omitempty"`
		UnknownFields_      map[string]interface{} `json:"$unknownFields,omitempty"`
		Category            *LicenseCategory       `json:"category,omitempty"`
		ConsumptionDetails  []Consumption          `json:"consumptionDetails,omitempty"`
		ExpiryDate          string                 `json:"expiryDate,omitempty"`
		ExtId               *string                `json:"extId,omitempty"`
		Links               []import2.ApiLink      `json:"links,omitempty"`
		Meter               *Meter                 `json:"meter,omitempty"`
		Name                *string                `json:"name,omitempty"`
		Quantity            *float64               `json:"quantity,omitempty"`
		SalesforceLicenseId *string                `json:"salesforceLicenseId,omitempty"`
		Scope               *Scope                 `json:"scope,omitempty"`
		SubCategory         *SubCategory           `json:"subCategory,omitempty"`
		TenantId            *string                `json:"tenantId,omitempty"`
		Type                *LicenseType           `json:"type,omitempty"`
	}

	var knownFields CustomLicense
	if err := json.Unmarshal(b, &knownFields); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewLicense()

	// Handle custom date parsing

	if knownFields.ObjectType_ != nil {
		p.ObjectType_ = knownFields.ObjectType_
	}
	// Handle custom date parsing

	if knownFields.Reserved_ != nil {
		p.Reserved_ = knownFields.Reserved_
	}
	// Handle custom date parsing

	if knownFields.UnknownFields_ != nil {
		p.UnknownFields_ = knownFields.UnknownFields_
	}
	// Handle custom date parsing

	if knownFields.Category != nil {
		p.Category = knownFields.Category
	}
	// Handle custom date parsing

	if knownFields.ConsumptionDetails != nil {
		p.ConsumptionDetails = knownFields.ConsumptionDetails
	}
	// Handle custom date parsing

	// Custom date parsing logic for Date field
	if knownFields.ExpiryDate != "" {
		parsedExpiryDate, err := time.Parse("2006-01-02", knownFields.ExpiryDate)
		if err != nil {
			return errors.New(fmt.Sprintf("Unable to unmarshal field ExpiryDate in struct License: %s", err))
		}
		p.ExpiryDate = &parsedExpiryDate
	}
	// Handle custom date parsing

	if knownFields.ExtId != nil {
		p.ExtId = knownFields.ExtId
	}
	// Handle custom date parsing

	if knownFields.Links != nil {
		p.Links = knownFields.Links
	}
	// Handle custom date parsing

	if knownFields.Meter != nil {
		p.Meter = knownFields.Meter
	}
	// Handle custom date parsing

	if knownFields.Name != nil {
		p.Name = knownFields.Name
	}
	// Handle custom date parsing

	if knownFields.Quantity != nil {
		p.Quantity = knownFields.Quantity
	}
	// Handle custom date parsing

	if knownFields.SalesforceLicenseId != nil {
		p.SalesforceLicenseId = knownFields.SalesforceLicenseId
	}
	// Handle custom date parsing

	if knownFields.Scope != nil {
		p.Scope = knownFields.Scope
	}
	// Handle custom date parsing

	if knownFields.SubCategory != nil {
		p.SubCategory = knownFields.SubCategory
	}
	// Handle custom date parsing

	if knownFields.TenantId != nil {
		p.TenantId = knownFields.TenantId
	}
	// Handle custom date parsing

	if knownFields.Type != nil {
		p.Type = knownFields.Type
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "category")
	delete(allFields, "consumptionDetails")
	delete(allFields, "expiryDate")
	delete(allFields, "extId")
	delete(allFields, "links")
	delete(allFields, "meter")
	delete(allFields, "name")
	delete(allFields, "quantity")
	delete(allFields, "salesforceLicenseId")
	delete(allFields, "scope")
	delete(allFields, "subCategory")
	delete(allFields, "tenantId")
	delete(allFields, "type")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewLicense() *License {
	p := new(License)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "licensing.v4.config.License"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

/*
Indicates the different categories of license with possible values of Starter, Pro, Ultimate, and others.
*/
type LicenseCategory int

const (
	LICENSECATEGORY_UNKNOWN              LicenseCategory = 0
	LICENSECATEGORY_REDACTED             LicenseCategory = 1
	LICENSECATEGORY_STARTER              LicenseCategory = 2
	LICENSECATEGORY_PRO                  LicenseCategory = 3
	LICENSECATEGORY_ULTIMATE             LicenseCategory = 4
	LICENSECATEGORY_CALM                 LicenseCategory = 5
	LICENSECATEGORY_STANDARD             LicenseCategory = 6
	LICENSECATEGORY_AOS_MINE             LicenseCategory = 7
	LICENSECATEGORY_SOFTWARE_ENCRYPTION  LicenseCategory = 8
	LICENSECATEGORY_ADV_REPLICATION      LicenseCategory = 9
	LICENSECATEGORY_OBJECT               LicenseCategory = 10
	LICENSECATEGORY_ULTIMATE_TRIAL       LicenseCategory = 11
	LICENSECATEGORY_PRISM_STARTER        LicenseCategory = 12
	LICENSECATEGORY_PRO_SPECIAL          LicenseCategory = 13
	LICENSECATEGORY_ADR                  LicenseCategory = 14
	LICENSECATEGORY_SECURITY             LicenseCategory = 15
	LICENSECATEGORY_NKS                  LicenseCategory = 16
	LICENSECATEGORY_APPAUTOMATION        LicenseCategory = 17
	LICENSECATEGORY_NDA                  LicenseCategory = 18
	LICENSECATEGORY_UST                  LicenseCategory = 19
	LICENSECATEGORY_ANALYTICS            LicenseCategory = 20
	LICENSECATEGORY_STANDALONE           LicenseCategory = 21
	LICENSECATEGORY_DRASS                LicenseCategory = 22
	LICENSECATEGORY_CLOUD_NATIVE         LicenseCategory = 23
	LICENSECATEGORY_DATA_ENCRYPTION      LicenseCategory = 24
	LICENSECATEGORY_NDS                  LicenseCategory = 25
	LICENSECATEGORY_NDB                  LicenseCategory = 26
	LICENSECATEGORY_NO_LICENSE           LicenseCategory = 27
	LICENSECATEGORY_NUS_ENCRYPTION       LicenseCategory = 28
	LICENSECATEGORY_NUS_REPLICATION      LicenseCategory = 29
	LICENSECATEGORY_CLOUD_PRO            LicenseCategory = 30
	LICENSECATEGORY_CLOUD_ULTIMATE       LicenseCategory = 31
	LICENSECATEGORY_CLOUD                LicenseCategory = 32
	LICENSECATEGORY_PUBLIC_CLOUD         LicenseCategory = 33
	LICENSECATEGORY_ADVANCED_REPLICATION LicenseCategory = 34
	LICENSECATEGORY_NDK                  LicenseCategory = 35
	LICENSECATEGORY_RET_1Y               LicenseCategory = 36
	LICENSECATEGORY_RET_3Y               LicenseCategory = 37
	LICENSECATEGORY_RET_5Y               LicenseCategory = 38
	LICENSECATEGORY_RET_7Y               LicenseCategory = 39
)

// Returns the name of the enum given an ordinal number
//
// Deprecated: Please use GetName instead of name
func (e *LicenseCategory) name(index int) string {
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"STARTER",
		"PRO",
		"ULTIMATE",
		"CALM",
		"STANDARD",
		"AOS_MINE",
		"SOFTWARE_ENCRYPTION",
		"ADV_REPLICATION",
		"OBJECT",
		"ULTIMATE_TRIAL",
		"PRISM_STARTER",
		"PRO_SPECIAL",
		"ADR",
		"SECURITY",
		"NKS",
		"APPAUTOMATION",
		"NDA",
		"UST",
		"ANALYTICS",
		"STANDALONE",
		"DRASS",
		"CLOUD_NATIVE",
		"DATA_ENCRYPTION",
		"NDS",
		"NDB",
		"NO_LICENSE",
		"NUS_ENCRYPTION",
		"NUS_REPLICATION",
		"CLOUD_PRO",
		"CLOUD_ULTIMATE",
		"CLOUD",
		"PUBLIC_CLOUD",
		"ADVANCED_REPLICATION",
		"NDK",
		"RET_1Y",
		"RET_3Y",
		"RET_5Y",
		"RET_7Y",
	}
	if index < 0 || index >= len(names) {
		return "$UNKNOWN"
	}
	return names[index]
}

// Returns the name of the enum
func (e LicenseCategory) GetName() string {
	index := int(e)
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"STARTER",
		"PRO",
		"ULTIMATE",
		"CALM",
		"STANDARD",
		"AOS_MINE",
		"SOFTWARE_ENCRYPTION",
		"ADV_REPLICATION",
		"OBJECT",
		"ULTIMATE_TRIAL",
		"PRISM_STARTER",
		"PRO_SPECIAL",
		"ADR",
		"SECURITY",
		"NKS",
		"APPAUTOMATION",
		"NDA",
		"UST",
		"ANALYTICS",
		"STANDALONE",
		"DRASS",
		"CLOUD_NATIVE",
		"DATA_ENCRYPTION",
		"NDS",
		"NDB",
		"NO_LICENSE",
		"NUS_ENCRYPTION",
		"NUS_REPLICATION",
		"CLOUD_PRO",
		"CLOUD_ULTIMATE",
		"CLOUD",
		"PUBLIC_CLOUD",
		"ADVANCED_REPLICATION",
		"NDK",
		"RET_1Y",
		"RET_3Y",
		"RET_5Y",
		"RET_7Y",
	}
	if index < 0 || index >= len(names) {
		return "$UNKNOWN"
	}
	return names[index]
}

// Returns the enum type given a string value
func (e *LicenseCategory) index(name string) LicenseCategory {
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"STARTER",
		"PRO",
		"ULTIMATE",
		"CALM",
		"STANDARD",
		"AOS_MINE",
		"SOFTWARE_ENCRYPTION",
		"ADV_REPLICATION",
		"OBJECT",
		"ULTIMATE_TRIAL",
		"PRISM_STARTER",
		"PRO_SPECIAL",
		"ADR",
		"SECURITY",
		"NKS",
		"APPAUTOMATION",
		"NDA",
		"UST",
		"ANALYTICS",
		"STANDALONE",
		"DRASS",
		"CLOUD_NATIVE",
		"DATA_ENCRYPTION",
		"NDS",
		"NDB",
		"NO_LICENSE",
		"NUS_ENCRYPTION",
		"NUS_REPLICATION",
		"CLOUD_PRO",
		"CLOUD_ULTIMATE",
		"CLOUD",
		"PUBLIC_CLOUD",
		"ADVANCED_REPLICATION",
		"NDK",
		"RET_1Y",
		"RET_3Y",
		"RET_5Y",
		"RET_7Y",
	}
	for idx := range names {
		if names[idx] == name {
			return LicenseCategory(idx)
		}
	}
	return LICENSECATEGORY_UNKNOWN
}

func (e *LicenseCategory) UnmarshalJSON(b []byte) error {
	var enumStr string
	if err := json.Unmarshal(b, &enumStr); err != nil {
		return errors.New(fmt.Sprintf("Unable to unmarshal for LicenseCategory:%s", err))
	}
	*e = e.index(enumStr)
	return nil
}

func (e *LicenseCategory) MarshalJSON() ([]byte, error) {
	b := bytes.NewBufferString(`"`)
	b.WriteString(e.name(int(*e)))
	b.WriteString(`"`)
	return b.Bytes(), nil
}

func (e LicenseCategory) Ref() *LicenseCategory {
	return &e
}

/*
Possible values are APPLIANCE, SOFTWARE_ONLY and others.
*/
type LicenseClass int

const (
	LICENSECLASS_UNKNOWN       LicenseClass = 0
	LICENSECLASS_REDACTED      LicenseClass = 1
	LICENSECLASS_PRISM_CENTRAL LicenseClass = 2
	LICENSECLASS_APPLIANCE     LicenseClass = 3
	LICENSECLASS_SOFTWARE_ONLY LicenseClass = 4
)

// Returns the name of the enum given an ordinal number
//
// Deprecated: Please use GetName instead of name
func (e *LicenseClass) name(index int) string {
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"PRISM_CENTRAL",
		"APPLIANCE",
		"SOFTWARE_ONLY",
	}
	if index < 0 || index >= len(names) {
		return "$UNKNOWN"
	}
	return names[index]
}

// Returns the name of the enum
func (e LicenseClass) GetName() string {
	index := int(e)
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"PRISM_CENTRAL",
		"APPLIANCE",
		"SOFTWARE_ONLY",
	}
	if index < 0 || index >= len(names) {
		return "$UNKNOWN"
	}
	return names[index]
}

// Returns the enum type given a string value
func (e *LicenseClass) index(name string) LicenseClass {
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"PRISM_CENTRAL",
		"APPLIANCE",
		"SOFTWARE_ONLY",
	}
	for idx := range names {
		if names[idx] == name {
			return LicenseClass(idx)
		}
	}
	return LICENSECLASS_UNKNOWN
}

func (e *LicenseClass) UnmarshalJSON(b []byte) error {
	var enumStr string
	if err := json.Unmarshal(b, &enumStr); err != nil {
		return errors.New(fmt.Sprintf("Unable to unmarshal for LicenseClass:%s", err))
	}
	*e = e.index(enumStr)
	return nil
}

func (e *LicenseClass) MarshalJSON() ([]byte, error) {
	b := bytes.NewBufferString(`"`)
	b.WriteString(e.name(int(*e)))
	b.WriteString(`"`)
	return b.Bytes(), nil
}

func (e LicenseClass) Ref() *LicenseClass {
	return &e
}

/*
Model for capturing license key detail attributes.
*/
type LicenseKey struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	/*
	  Expansion attribute used for fetching the license key assignment details.
	*/AssignmentDetails []ClusterLicenseKeyMapping `json:"assignmentDetails,omitempty"`
	/*
	  Expansion attribute capturing list of associated keys with details.
	*/AssociationDetails []LicenseKeyAssociation `json:"associationDetails,omitempty"`
	Category             *LicenseCategory        `json:"category,omitempty"`
	EnforcementPolicy    *EnforcementPolicy      `json:"enforcementPolicy,omitempty"`
	/*
	  Attribute for capturing expiry date of the entitlement encoded in license key.
	*/EntitlementExpiryDate *time.Time `json:"entitlementExpiryDate,omitempty"`
	/*
	  A globally unique identifier of an instance that is suitable for external consumption.
	*/ExtId *string `json:"extId,omitempty"`
	/*
	  Attribute for capturing groupId associated with this license key.
	*/GroupId *string `json:"groupId,omitempty"`
	/*
	  Attribute for capturing license key.
	*/Key *string `json:"key,omitempty"`
	/*
	  A HATEOAS style link for the response.  Each link contains a user-friendly name identifying the link and an address for retrieving the particular resource.
	*/Links []import2.ApiLink `json:"links,omitempty"`
	Meter   *Meter            `json:"meter,omitempty"`
	/*
	  Attribute for capturing license key quantity.
	*/Quantity  *float64               `json:"quantity,omitempty"`
	SubCategory *LicenseKeySubCategory `json:"subCategory,omitempty"`
	/*
	  A globally unique identifier that represents the tenant that owns this entity. The system automatically assigns it, and it and is immutable from an API consumer perspective (some use cases may cause this ID to change - For instance, a use case may require the transfer of ownership of the entity, but these cases are handled automatically on the server).
	*/TenantId *string      `json:"tenantId,omitempty"`
	Type       *LicenseType `json:"type,omitempty"`
	/*
	  Attribute for capturing validation data.
	*/ValidationDetail *string `json:"validationDetail,omitempty"`
}

func (p *LicenseKey) MarshalJSON() ([]byte, error) {
	type LicenseKeyProxy LicenseKey

	// Step 1: Marshal known fields via proxy to accommodate fields with date format
	baseStruct := struct {
		*LicenseKeyProxy
		EntitlementExpiryDate string `json:"entitlementExpiryDate,omitempty"`
	}{
		LicenseKeyProxy: (*LicenseKeyProxy)(p),
		EntitlementExpiryDate: func() string {
			if p.EntitlementExpiryDate != nil {
				return p.EntitlementExpiryDate.Format("2006-01-02")
			} else {
				return ""
			}
		}(),
	}

	known, err := json.Marshal(baseStruct)
	if err != nil {
		return nil, err
	}

	// Step 2: Convert known to map for merging
	var knownMap map[string]interface{}
	if err := json.Unmarshal(known, &knownMap); err != nil {
		return nil, err
	}
	delete(knownMap, "$unknownFields")

	// Step 3: Merge unknown fields
	for k, v := range p.UnknownFields_ {
		knownMap[k] = v
	}

	// Step 4: Marshal final merged map
	return json.Marshal(knownMap)
}

func (p *LicenseKey) UnmarshalJSON(b []byte) error {

	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields and custom parsing
	type CustomLicenseKey struct {
		ObjectType_           *string                    `json:"$objectType,omitempty"`
		Reserved_             map[string]interface{}     `json:"$reserved,omitempty"`
		UnknownFields_        map[string]interface{}     `json:"$unknownFields,omitempty"`
		AssignmentDetails     []ClusterLicenseKeyMapping `json:"assignmentDetails,omitempty"`
		AssociationDetails    []LicenseKeyAssociation    `json:"associationDetails,omitempty"`
		Category              *LicenseCategory           `json:"category,omitempty"`
		EnforcementPolicy     *EnforcementPolicy         `json:"enforcementPolicy,omitempty"`
		EntitlementExpiryDate string                     `json:"entitlementExpiryDate,omitempty"`
		ExtId                 *string                    `json:"extId,omitempty"`
		GroupId               *string                    `json:"groupId,omitempty"`
		Key                   *string                    `json:"key,omitempty"`
		Links                 []import2.ApiLink          `json:"links,omitempty"`
		Meter                 *Meter                     `json:"meter,omitempty"`
		Quantity              *float64                   `json:"quantity,omitempty"`
		SubCategory           *LicenseKeySubCategory     `json:"subCategory,omitempty"`
		TenantId              *string                    `json:"tenantId,omitempty"`
		Type                  *LicenseType               `json:"type,omitempty"`
		ValidationDetail      *string                    `json:"validationDetail,omitempty"`
	}

	var knownFields CustomLicenseKey
	if err := json.Unmarshal(b, &knownFields); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewLicenseKey()

	// Handle custom date parsing

	if knownFields.ObjectType_ != nil {
		p.ObjectType_ = knownFields.ObjectType_
	}
	// Handle custom date parsing

	if knownFields.Reserved_ != nil {
		p.Reserved_ = knownFields.Reserved_
	}
	// Handle custom date parsing

	if knownFields.UnknownFields_ != nil {
		p.UnknownFields_ = knownFields.UnknownFields_
	}
	// Handle custom date parsing

	if knownFields.AssignmentDetails != nil {
		p.AssignmentDetails = knownFields.AssignmentDetails
	}
	// Handle custom date parsing

	if knownFields.AssociationDetails != nil {
		p.AssociationDetails = knownFields.AssociationDetails
	}
	// Handle custom date parsing

	if knownFields.Category != nil {
		p.Category = knownFields.Category
	}
	// Handle custom date parsing

	if knownFields.EnforcementPolicy != nil {
		p.EnforcementPolicy = knownFields.EnforcementPolicy
	}
	// Handle custom date parsing

	// Custom date parsing logic for Date field
	if knownFields.EntitlementExpiryDate != "" {
		parsedEntitlementExpiryDate, err := time.Parse("2006-01-02", knownFields.EntitlementExpiryDate)
		if err != nil {
			return errors.New(fmt.Sprintf("Unable to unmarshal field EntitlementExpiryDate in struct LicenseKey: %s", err))
		}
		p.EntitlementExpiryDate = &parsedEntitlementExpiryDate
	}
	// Handle custom date parsing

	if knownFields.ExtId != nil {
		p.ExtId = knownFields.ExtId
	}
	// Handle custom date parsing

	if knownFields.GroupId != nil {
		p.GroupId = knownFields.GroupId
	}
	// Handle custom date parsing

	if knownFields.Key != nil {
		p.Key = knownFields.Key
	}
	// Handle custom date parsing

	if knownFields.Links != nil {
		p.Links = knownFields.Links
	}
	// Handle custom date parsing

	if knownFields.Meter != nil {
		p.Meter = knownFields.Meter
	}
	// Handle custom date parsing

	if knownFields.Quantity != nil {
		p.Quantity = knownFields.Quantity
	}
	// Handle custom date parsing

	if knownFields.SubCategory != nil {
		p.SubCategory = knownFields.SubCategory
	}
	// Handle custom date parsing

	if knownFields.TenantId != nil {
		p.TenantId = knownFields.TenantId
	}
	// Handle custom date parsing

	if knownFields.Type != nil {
		p.Type = knownFields.Type
	}
	// Handle custom date parsing

	if knownFields.ValidationDetail != nil {
		p.ValidationDetail = knownFields.ValidationDetail
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "assignmentDetails")
	delete(allFields, "associationDetails")
	delete(allFields, "category")
	delete(allFields, "enforcementPolicy")
	delete(allFields, "entitlementExpiryDate")
	delete(allFields, "extId")
	delete(allFields, "groupId")
	delete(allFields, "key")
	delete(allFields, "links")
	delete(allFields, "meter")
	delete(allFields, "quantity")
	delete(allFields, "subCategory")
	delete(allFields, "tenantId")
	delete(allFields, "type")
	delete(allFields, "validationDetail")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewLicenseKey() *LicenseKey {
	p := new(LicenseKey)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "licensing.v4.config.LicenseKey"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

/*
Model for capturing license key cluster mapping.
*/
type LicenseKeyAssignment struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	/*
	  Attribute for capturing the cluster external identifier.
	*/ClusterExtId *string `json:"clusterExtId,omitempty"`
	/*
	  Attribute for capturing array of license key mappings.
	*/LicenseKeyMappings []LicenseKeyMapping `json:"licenseKeyMappings,omitempty"`
}

func (p *LicenseKeyAssignment) MarshalJSON() ([]byte, error) {
	// Create Alias to avoid infinite recursion
	type Alias LicenseKeyAssignment

	// Step 1: Marshal the known fields
	known, err := json.Marshal(Alias(*p))
	if err != nil {
		return nil, err
	}

	// Step 2: Convert known to map for merging
	var knownMap map[string]interface{}
	if err := json.Unmarshal(known, &knownMap); err != nil {
		return nil, err
	}
	delete(knownMap, "$unknownFields")

	// Step 3: Merge unknown fields
	for k, v := range p.UnknownFields_ {
		knownMap[k] = v
	}

	// Step 4: Marshal final merged map
	return json.Marshal(knownMap)
}

func (p *LicenseKeyAssignment) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias LicenseKeyAssignment
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewLicenseKeyAssignment()

	if known.ObjectType_ != nil {
		p.ObjectType_ = known.ObjectType_
	}
	if known.Reserved_ != nil {
		p.Reserved_ = known.Reserved_
	}
	if known.UnknownFields_ != nil {
		p.UnknownFields_ = known.UnknownFields_
	}
	if known.ClusterExtId != nil {
		p.ClusterExtId = known.ClusterExtId
	}
	if known.LicenseKeyMappings != nil {
		p.LicenseKeyMappings = known.LicenseKeyMappings
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "clusterExtId")
	delete(allFields, "licenseKeyMappings")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewLicenseKeyAssignment() *LicenseKeyAssignment {
	p := new(LicenseKeyAssignment)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "licensing.v4.config.LicenseKeyAssignment"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

/*
Payload containing array of key association with clusters for assign license key operation.
*/
type LicenseKeyAssignmentSpec struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	/*
	  Model containing cluster identifier, key identifier and associated quantity. (Required)
	*/LicenseKeyAssignments []LicenseKeyAssignment `json:"licenseKeyAssignments"`
}

func (p *LicenseKeyAssignmentSpec) MarshalJSON() ([]byte, error) {
	type LicenseKeyAssignmentSpecProxy LicenseKeyAssignmentSpec

	// Step 1: Marshal known fields via proxy to enforce required fields
	baseStruct := struct {
		*LicenseKeyAssignmentSpecProxy
		LicenseKeyAssignments []LicenseKeyAssignment `json:"licenseKeyAssignments,omitempty"`
	}{
		LicenseKeyAssignmentSpecProxy: (*LicenseKeyAssignmentSpecProxy)(p),
		LicenseKeyAssignments:         p.LicenseKeyAssignments,
	}

	known, err := json.Marshal(baseStruct)
	if err != nil {
		return nil, err
	}

	// Step 2: Convert known to map for merging
	var knownMap map[string]interface{}
	if err := json.Unmarshal(known, &knownMap); err != nil {
		return nil, err
	}
	delete(knownMap, "$unknownFields")

	// Step 3: Merge unknown fields
	for k, v := range p.UnknownFields_ {
		knownMap[k] = v
	}

	// Step 4: Marshal final merged map
	return json.Marshal(knownMap)
}

func (p *LicenseKeyAssignmentSpec) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias LicenseKeyAssignmentSpec
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewLicenseKeyAssignmentSpec()

	if known.ObjectType_ != nil {
		p.ObjectType_ = known.ObjectType_
	}
	if known.Reserved_ != nil {
		p.Reserved_ = known.Reserved_
	}
	if known.UnknownFields_ != nil {
		p.UnknownFields_ = known.UnknownFields_
	}
	if known.LicenseKeyAssignments != nil {
		p.LicenseKeyAssignments = known.LicenseKeyAssignments
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "licenseKeyAssignments")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewLicenseKeyAssignmentSpec() *LicenseKeyAssignmentSpec {
	p := new(LicenseKeyAssignmentSpec)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "licensing.v4.config.LicenseKeyAssignmentSpec"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

/*
Model for capturing license keys association details.
*/
type LicenseKeyAssociation struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	/*
	  Attribute for capturing linked license key in the association. (Required)
	*/AssociatedKey *string `json:"associatedKey"`
	// (Required)
	AssociationType *AssociationType `json:"associationType"`
	/*
	  Attribute for capturing primary license key in the association.
	*/BaseKey *string `json:"baseKey,omitempty"`
	// (Required)
	ReclaimType *ReclaimType `json:"reclaimType"`
}

func (p *LicenseKeyAssociation) MarshalJSON() ([]byte, error) {
	type LicenseKeyAssociationProxy LicenseKeyAssociation

	// Step 1: Marshal known fields via proxy to enforce required fields
	baseStruct := struct {
		*LicenseKeyAssociationProxy
		AssociatedKey   *string          `json:"associatedKey,omitempty"`
		AssociationType *AssociationType `json:"associationType,omitempty"`
		ReclaimType     *ReclaimType     `json:"reclaimType,omitempty"`
	}{
		LicenseKeyAssociationProxy: (*LicenseKeyAssociationProxy)(p),
		AssociatedKey:              p.AssociatedKey,
		AssociationType:            p.AssociationType,
		ReclaimType:                p.ReclaimType,
	}

	known, err := json.Marshal(baseStruct)
	if err != nil {
		return nil, err
	}

	// Step 2: Convert known to map for merging
	var knownMap map[string]interface{}
	if err := json.Unmarshal(known, &knownMap); err != nil {
		return nil, err
	}
	delete(knownMap, "$unknownFields")

	// Step 3: Merge unknown fields
	for k, v := range p.UnknownFields_ {
		knownMap[k] = v
	}

	// Step 4: Marshal final merged map
	return json.Marshal(knownMap)
}

func (p *LicenseKeyAssociation) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias LicenseKeyAssociation
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewLicenseKeyAssociation()

	if known.ObjectType_ != nil {
		p.ObjectType_ = known.ObjectType_
	}
	if known.Reserved_ != nil {
		p.Reserved_ = known.Reserved_
	}
	if known.UnknownFields_ != nil {
		p.UnknownFields_ = known.UnknownFields_
	}
	if known.AssociatedKey != nil {
		p.AssociatedKey = known.AssociatedKey
	}
	if known.AssociationType != nil {
		p.AssociationType = known.AssociationType
	}
	if known.BaseKey != nil {
		p.BaseKey = known.BaseKey
	}
	if known.ReclaimType != nil {
		p.ReclaimType = known.ReclaimType
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "associatedKey")
	delete(allFields, "associationType")
	delete(allFields, "baseKey")
	delete(allFields, "reclaimType")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewLicenseKeyAssociation() *LicenseKeyAssociation {
	p := new(LicenseKeyAssociation)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "licensing.v4.config.LicenseKeyAssociation"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

type LicenseKeyAssociationProjection struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	/*
	  Attribute for capturing linked license key in the association. (Required)
	*/AssociatedKey *string `json:"associatedKey"`
	// (Required)
	AssociationType *AssociationType `json:"associationType"`
	/*
	  Attribute for capturing primary license key in the association.
	*/BaseKey *string `json:"baseKey,omitempty"`
	// (Required)
	ReclaimType *ReclaimType `json:"reclaimType"`
}

func (p *LicenseKeyAssociationProjection) MarshalJSON() ([]byte, error) {
	type LicenseKeyAssociationProjectionProxy LicenseKeyAssociationProjection

	// Step 1: Marshal known fields via proxy to enforce required fields
	baseStruct := struct {
		*LicenseKeyAssociationProjectionProxy
		AssociatedKey   *string          `json:"associatedKey,omitempty"`
		AssociationType *AssociationType `json:"associationType,omitempty"`
		ReclaimType     *ReclaimType     `json:"reclaimType,omitempty"`
	}{
		LicenseKeyAssociationProjectionProxy: (*LicenseKeyAssociationProjectionProxy)(p),
		AssociatedKey:                        p.AssociatedKey,
		AssociationType:                      p.AssociationType,
		ReclaimType:                          p.ReclaimType,
	}

	known, err := json.Marshal(baseStruct)
	if err != nil {
		return nil, err
	}

	// Step 2: Convert known to map for merging
	var knownMap map[string]interface{}
	if err := json.Unmarshal(known, &knownMap); err != nil {
		return nil, err
	}
	delete(knownMap, "$unknownFields")

	// Step 3: Merge unknown fields
	for k, v := range p.UnknownFields_ {
		knownMap[k] = v
	}

	// Step 4: Marshal final merged map
	return json.Marshal(knownMap)
}

func (p *LicenseKeyAssociationProjection) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias LicenseKeyAssociationProjection
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewLicenseKeyAssociationProjection()

	if known.ObjectType_ != nil {
		p.ObjectType_ = known.ObjectType_
	}
	if known.Reserved_ != nil {
		p.Reserved_ = known.Reserved_
	}
	if known.UnknownFields_ != nil {
		p.UnknownFields_ = known.UnknownFields_
	}
	if known.AssociatedKey != nil {
		p.AssociatedKey = known.AssociatedKey
	}
	if known.AssociationType != nil {
		p.AssociationType = known.AssociationType
	}
	if known.BaseKey != nil {
		p.BaseKey = known.BaseKey
	}
	if known.ReclaimType != nil {
		p.ReclaimType = known.ReclaimType
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "associatedKey")
	delete(allFields, "associationType")
	delete(allFields, "baseKey")
	delete(allFields, "reclaimType")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewLicenseKeyAssociationProjection() *LicenseKeyAssociationProjection {
	p := new(LicenseKeyAssociationProjection)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "licensing.v4.config.LicenseKeyAssociationProjection"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

/*
Model for capturing license key and quantity mapping.
*/
type LicenseKeyMapping struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	/*
	  Attribute for capturing the license key.
	*/Key *string `json:"key,omitempty"`
	/*
	  Attribute for capturing quantity used.
	*/QuantityUsed *float64 `json:"quantityUsed,omitempty"`
}

func (p *LicenseKeyMapping) MarshalJSON() ([]byte, error) {
	// Create Alias to avoid infinite recursion
	type Alias LicenseKeyMapping

	// Step 1: Marshal the known fields
	known, err := json.Marshal(Alias(*p))
	if err != nil {
		return nil, err
	}

	// Step 2: Convert known to map for merging
	var knownMap map[string]interface{}
	if err := json.Unmarshal(known, &knownMap); err != nil {
		return nil, err
	}
	delete(knownMap, "$unknownFields")

	// Step 3: Merge unknown fields
	for k, v := range p.UnknownFields_ {
		knownMap[k] = v
	}

	// Step 4: Marshal final merged map
	return json.Marshal(knownMap)
}

func (p *LicenseKeyMapping) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias LicenseKeyMapping
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewLicenseKeyMapping()

	if known.ObjectType_ != nil {
		p.ObjectType_ = known.ObjectType_
	}
	if known.Reserved_ != nil {
		p.Reserved_ = known.Reserved_
	}
	if known.UnknownFields_ != nil {
		p.UnknownFields_ = known.UnknownFields_
	}
	if known.Key != nil {
		p.Key = known.Key
	}
	if known.QuantityUsed != nil {
		p.QuantityUsed = known.QuantityUsed
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "key")
	delete(allFields, "quantityUsed")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewLicenseKeyMapping() *LicenseKeyMapping {
	p := new(LicenseKeyMapping)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "licensing.v4.config.LicenseKeyMapping"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

type LicenseKeyProjection struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	/*
	  Expansion attribute used for fetching the license key assignment details.
	*/AssignmentDetails []ClusterLicenseKeyMapping `json:"assignmentDetails,omitempty"`
	/*
	  Expansion attribute capturing list of associated keys with details.
	*/AssociationDetails               []LicenseKeyAssociation              `json:"associationDetails,omitempty"`
	Category                           *LicenseCategory                     `json:"category,omitempty"`
	ClusterLicenseKeyMappingProjection []ClusterLicenseKeyMappingProjection `json:"clusterLicenseKeyMappingProjection,omitempty"`
	EnforcementPolicy                  *EnforcementPolicy                   `json:"enforcementPolicy,omitempty"`
	/*
	  Attribute for capturing expiry date of the entitlement encoded in license key.
	*/EntitlementExpiryDate *time.Time `json:"entitlementExpiryDate,omitempty"`
	/*
	  A globally unique identifier of an instance that is suitable for external consumption.
	*/ExtId *string `json:"extId,omitempty"`
	/*
	  Attribute for capturing groupId associated with this license key.
	*/GroupId *string `json:"groupId,omitempty"`
	/*
	  Attribute for capturing license key.
	*/Key                           *string                           `json:"key,omitempty"`
	LicenseKeyAssociationProjection []LicenseKeyAssociationProjection `json:"licenseKeyAssociationProjection,omitempty"`
	/*
	  A HATEOAS style link for the response.  Each link contains a user-friendly name identifying the link and an address for retrieving the particular resource.
	*/Links []import2.ApiLink `json:"links,omitempty"`
	Meter   *Meter            `json:"meter,omitempty"`
	/*
	  Attribute for capturing license key quantity.
	*/Quantity  *float64               `json:"quantity,omitempty"`
	SubCategory *LicenseKeySubCategory `json:"subCategory,omitempty"`
	/*
	  A globally unique identifier that represents the tenant that owns this entity. The system automatically assigns it, and it and is immutable from an API consumer perspective (some use cases may cause this ID to change - For instance, a use case may require the transfer of ownership of the entity, but these cases are handled automatically on the server).
	*/TenantId *string      `json:"tenantId,omitempty"`
	Type       *LicenseType `json:"type,omitempty"`
	/*
	  Attribute for capturing validation data.
	*/ValidationDetail *string `json:"validationDetail,omitempty"`
}

func (p *LicenseKeyProjection) MarshalJSON() ([]byte, error) {
	type LicenseKeyProjectionProxy LicenseKeyProjection

	// Step 1: Marshal known fields via proxy to accommodate fields with date format
	baseStruct := struct {
		*LicenseKeyProjectionProxy
		EntitlementExpiryDate string `json:"entitlementExpiryDate,omitempty"`
	}{
		LicenseKeyProjectionProxy: (*LicenseKeyProjectionProxy)(p),
		EntitlementExpiryDate: func() string {
			if p.EntitlementExpiryDate != nil {
				return p.EntitlementExpiryDate.Format("2006-01-02")
			} else {
				return ""
			}
		}(),
	}

	known, err := json.Marshal(baseStruct)
	if err != nil {
		return nil, err
	}

	// Step 2: Convert known to map for merging
	var knownMap map[string]interface{}
	if err := json.Unmarshal(known, &knownMap); err != nil {
		return nil, err
	}
	delete(knownMap, "$unknownFields")

	// Step 3: Merge unknown fields
	for k, v := range p.UnknownFields_ {
		knownMap[k] = v
	}

	// Step 4: Marshal final merged map
	return json.Marshal(knownMap)
}

func (p *LicenseKeyProjection) UnmarshalJSON(b []byte) error {

	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields and custom parsing
	type CustomLicenseKeyProjection struct {
		ObjectType_                        *string                              `json:"$objectType,omitempty"`
		Reserved_                          map[string]interface{}               `json:"$reserved,omitempty"`
		UnknownFields_                     map[string]interface{}               `json:"$unknownFields,omitempty"`
		AssignmentDetails                  []ClusterLicenseKeyMapping           `json:"assignmentDetails,omitempty"`
		AssociationDetails                 []LicenseKeyAssociation              `json:"associationDetails,omitempty"`
		Category                           *LicenseCategory                     `json:"category,omitempty"`
		ClusterLicenseKeyMappingProjection []ClusterLicenseKeyMappingProjection `json:"clusterLicenseKeyMappingProjection,omitempty"`
		EnforcementPolicy                  *EnforcementPolicy                   `json:"enforcementPolicy,omitempty"`
		EntitlementExpiryDate              string                               `json:"entitlementExpiryDate,omitempty"`
		ExtId                              *string                              `json:"extId,omitempty"`
		GroupId                            *string                              `json:"groupId,omitempty"`
		Key                                *string                              `json:"key,omitempty"`
		LicenseKeyAssociationProjection    []LicenseKeyAssociationProjection    `json:"licenseKeyAssociationProjection,omitempty"`
		Links                              []import2.ApiLink                    `json:"links,omitempty"`
		Meter                              *Meter                               `json:"meter,omitempty"`
		Quantity                           *float64                             `json:"quantity,omitempty"`
		SubCategory                        *LicenseKeySubCategory               `json:"subCategory,omitempty"`
		TenantId                           *string                              `json:"tenantId,omitempty"`
		Type                               *LicenseType                         `json:"type,omitempty"`
		ValidationDetail                   *string                              `json:"validationDetail,omitempty"`
	}

	var knownFields CustomLicenseKeyProjection
	if err := json.Unmarshal(b, &knownFields); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewLicenseKeyProjection()

	// Handle custom date parsing

	if knownFields.ObjectType_ != nil {
		p.ObjectType_ = knownFields.ObjectType_
	}
	// Handle custom date parsing

	if knownFields.Reserved_ != nil {
		p.Reserved_ = knownFields.Reserved_
	}
	// Handle custom date parsing

	if knownFields.UnknownFields_ != nil {
		p.UnknownFields_ = knownFields.UnknownFields_
	}
	// Handle custom date parsing

	if knownFields.AssignmentDetails != nil {
		p.AssignmentDetails = knownFields.AssignmentDetails
	}
	// Handle custom date parsing

	if knownFields.AssociationDetails != nil {
		p.AssociationDetails = knownFields.AssociationDetails
	}
	// Handle custom date parsing

	if knownFields.Category != nil {
		p.Category = knownFields.Category
	}
	// Handle custom date parsing

	if knownFields.ClusterLicenseKeyMappingProjection != nil {
		p.ClusterLicenseKeyMappingProjection = knownFields.ClusterLicenseKeyMappingProjection
	}
	// Handle custom date parsing

	if knownFields.EnforcementPolicy != nil {
		p.EnforcementPolicy = knownFields.EnforcementPolicy
	}
	// Handle custom date parsing

	// Custom date parsing logic for Date field
	if knownFields.EntitlementExpiryDate != "" {
		parsedEntitlementExpiryDate, err := time.Parse("2006-01-02", knownFields.EntitlementExpiryDate)
		if err != nil {
			return errors.New(fmt.Sprintf("Unable to unmarshal field EntitlementExpiryDate in struct LicenseKeyProjection: %s", err))
		}
		p.EntitlementExpiryDate = &parsedEntitlementExpiryDate
	}
	// Handle custom date parsing

	if knownFields.ExtId != nil {
		p.ExtId = knownFields.ExtId
	}
	// Handle custom date parsing

	if knownFields.GroupId != nil {
		p.GroupId = knownFields.GroupId
	}
	// Handle custom date parsing

	if knownFields.Key != nil {
		p.Key = knownFields.Key
	}
	// Handle custom date parsing

	if knownFields.LicenseKeyAssociationProjection != nil {
		p.LicenseKeyAssociationProjection = knownFields.LicenseKeyAssociationProjection
	}
	// Handle custom date parsing

	if knownFields.Links != nil {
		p.Links = knownFields.Links
	}
	// Handle custom date parsing

	if knownFields.Meter != nil {
		p.Meter = knownFields.Meter
	}
	// Handle custom date parsing

	if knownFields.Quantity != nil {
		p.Quantity = knownFields.Quantity
	}
	// Handle custom date parsing

	if knownFields.SubCategory != nil {
		p.SubCategory = knownFields.SubCategory
	}
	// Handle custom date parsing

	if knownFields.TenantId != nil {
		p.TenantId = knownFields.TenantId
	}
	// Handle custom date parsing

	if knownFields.Type != nil {
		p.Type = knownFields.Type
	}
	// Handle custom date parsing

	if knownFields.ValidationDetail != nil {
		p.ValidationDetail = knownFields.ValidationDetail
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "assignmentDetails")
	delete(allFields, "associationDetails")
	delete(allFields, "category")
	delete(allFields, "clusterLicenseKeyMappingProjection")
	delete(allFields, "enforcementPolicy")
	delete(allFields, "entitlementExpiryDate")
	delete(allFields, "extId")
	delete(allFields, "groupId")
	delete(allFields, "key")
	delete(allFields, "licenseKeyAssociationProjection")
	delete(allFields, "links")
	delete(allFields, "meter")
	delete(allFields, "quantity")
	delete(allFields, "subCategory")
	delete(allFields, "tenantId")
	delete(allFields, "type")
	delete(allFields, "validationDetail")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewLicenseKeyProjection() *LicenseKeyProjection {
	p := new(LicenseKeyProjection)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "licensing.v4.config.LicenseKeyProjection"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

/*
Possible values are PRIMARY, ADDON.
*/
type LicenseKeySubCategory int

const (
	LICENSEKEYSUBCATEGORY_UNKNOWN  LicenseKeySubCategory = 0
	LICENSEKEYSUBCATEGORY_REDACTED LicenseKeySubCategory = 1
	LICENSEKEYSUBCATEGORY_PRIMARY  LicenseKeySubCategory = 2
	LICENSEKEYSUBCATEGORY_ADDON    LicenseKeySubCategory = 3
)

// Returns the name of the enum given an ordinal number
//
// Deprecated: Please use GetName instead of name
func (e *LicenseKeySubCategory) name(index int) string {
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"PRIMARY",
		"ADDON",
	}
	if index < 0 || index >= len(names) {
		return "$UNKNOWN"
	}
	return names[index]
}

// Returns the name of the enum
func (e LicenseKeySubCategory) GetName() string {
	index := int(e)
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"PRIMARY",
		"ADDON",
	}
	if index < 0 || index >= len(names) {
		return "$UNKNOWN"
	}
	return names[index]
}

// Returns the enum type given a string value
func (e *LicenseKeySubCategory) index(name string) LicenseKeySubCategory {
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"PRIMARY",
		"ADDON",
	}
	for idx := range names {
		if names[idx] == name {
			return LicenseKeySubCategory(idx)
		}
	}
	return LICENSEKEYSUBCATEGORY_UNKNOWN
}

func (e *LicenseKeySubCategory) UnmarshalJSON(b []byte) error {
	var enumStr string
	if err := json.Unmarshal(b, &enumStr); err != nil {
		return errors.New(fmt.Sprintf("Unable to unmarshal for LicenseKeySubCategory:%s", err))
	}
	*e = e.index(enumStr)
	return nil
}

func (e *LicenseKeySubCategory) MarshalJSON() ([]byte, error) {
	b := bytes.NewBufferString(`"`)
	b.WriteString(e.name(int(*e)))
	b.WriteString(`"`)
	return b.Bytes(), nil
}

func (e LicenseKeySubCategory) Ref() *LicenseKeySubCategory {
	return &e
}

type LicenseProjection struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	Category       *LicenseCategory       `json:"category,omitempty"`
	/*
	  Array containing information about the clusters where these licenses are used.
	*/ConsumptionDetails  []Consumption           `json:"consumptionDetails,omitempty"`
	ConsumptionProjection []ConsumptionProjection `json:"consumptionProjection,omitempty"`
	/*
	  Indicates the expiration date of the license.
	*/ExpiryDate *time.Time `json:"expiryDate,omitempty"`
	/*
	  A globally unique identifier of an instance that is suitable for external consumption.
	*/ExtId *string `json:"extId,omitempty"`
	/*
	  A HATEOAS style link for the response.  Each link contains a user-friendly name identifying the link and an address for retrieving the particular resource.
	*/Links []import2.ApiLink `json:"links,omitempty"`
	Meter   *Meter            `json:"meter,omitempty"`
	/*
	  Indicates name of the license. Possible values could be NCI Pro, NCM Ultimate.
	*/Name *string `json:"name,omitempty"`
	/*
	  Total quantity of license consumed.
	*/Quantity *float64 `json:"quantity,omitempty"`
	/*
	  Attribute for capturing salesforce generated license identifier e.g. LIC-XXX.
	*/SalesforceLicenseId *string      `json:"salesforceLicenseId,omitempty"`
	Scope                 *Scope       `json:"scope,omitempty"`
	SubCategory           *SubCategory `json:"subCategory,omitempty"`
	/*
	  A globally unique identifier that represents the tenant that owns this entity. The system automatically assigns it, and it and is immutable from an API consumer perspective (some use cases may cause this ID to change - For instance, a use case may require the transfer of ownership of the entity, but these cases are handled automatically on the server).
	*/TenantId *string      `json:"tenantId,omitempty"`
	Type       *LicenseType `json:"type,omitempty"`
}

func (p *LicenseProjection) MarshalJSON() ([]byte, error) {
	type LicenseProjectionProxy LicenseProjection

	// Step 1: Marshal known fields via proxy to accommodate fields with date format
	baseStruct := struct {
		*LicenseProjectionProxy
		ExpiryDate string `json:"expiryDate,omitempty"`
	}{
		LicenseProjectionProxy: (*LicenseProjectionProxy)(p),
		ExpiryDate: func() string {
			if p.ExpiryDate != nil {
				return p.ExpiryDate.Format("2006-01-02")
			} else {
				return ""
			}
		}(),
	}

	known, err := json.Marshal(baseStruct)
	if err != nil {
		return nil, err
	}

	// Step 2: Convert known to map for merging
	var knownMap map[string]interface{}
	if err := json.Unmarshal(known, &knownMap); err != nil {
		return nil, err
	}
	delete(knownMap, "$unknownFields")

	// Step 3: Merge unknown fields
	for k, v := range p.UnknownFields_ {
		knownMap[k] = v
	}

	// Step 4: Marshal final merged map
	return json.Marshal(knownMap)
}

func (p *LicenseProjection) UnmarshalJSON(b []byte) error {

	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields and custom parsing
	type CustomLicenseProjection struct {
		ObjectType_           *string                 `json:"$objectType,omitempty"`
		Reserved_             map[string]interface{}  `json:"$reserved,omitempty"`
		UnknownFields_        map[string]interface{}  `json:"$unknownFields,omitempty"`
		Category              *LicenseCategory        `json:"category,omitempty"`
		ConsumptionDetails    []Consumption           `json:"consumptionDetails,omitempty"`
		ConsumptionProjection []ConsumptionProjection `json:"consumptionProjection,omitempty"`
		ExpiryDate            string                  `json:"expiryDate,omitempty"`
		ExtId                 *string                 `json:"extId,omitempty"`
		Links                 []import2.ApiLink       `json:"links,omitempty"`
		Meter                 *Meter                  `json:"meter,omitempty"`
		Name                  *string                 `json:"name,omitempty"`
		Quantity              *float64                `json:"quantity,omitempty"`
		SalesforceLicenseId   *string                 `json:"salesforceLicenseId,omitempty"`
		Scope                 *Scope                  `json:"scope,omitempty"`
		SubCategory           *SubCategory            `json:"subCategory,omitempty"`
		TenantId              *string                 `json:"tenantId,omitempty"`
		Type                  *LicenseType            `json:"type,omitempty"`
	}

	var knownFields CustomLicenseProjection
	if err := json.Unmarshal(b, &knownFields); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewLicenseProjection()

	// Handle custom date parsing

	if knownFields.ObjectType_ != nil {
		p.ObjectType_ = knownFields.ObjectType_
	}
	// Handle custom date parsing

	if knownFields.Reserved_ != nil {
		p.Reserved_ = knownFields.Reserved_
	}
	// Handle custom date parsing

	if knownFields.UnknownFields_ != nil {
		p.UnknownFields_ = knownFields.UnknownFields_
	}
	// Handle custom date parsing

	if knownFields.Category != nil {
		p.Category = knownFields.Category
	}
	// Handle custom date parsing

	if knownFields.ConsumptionDetails != nil {
		p.ConsumptionDetails = knownFields.ConsumptionDetails
	}
	// Handle custom date parsing

	if knownFields.ConsumptionProjection != nil {
		p.ConsumptionProjection = knownFields.ConsumptionProjection
	}
	// Handle custom date parsing

	// Custom date parsing logic for Date field
	if knownFields.ExpiryDate != "" {
		parsedExpiryDate, err := time.Parse("2006-01-02", knownFields.ExpiryDate)
		if err != nil {
			return errors.New(fmt.Sprintf("Unable to unmarshal field ExpiryDate in struct LicenseProjection: %s", err))
		}
		p.ExpiryDate = &parsedExpiryDate
	}
	// Handle custom date parsing

	if knownFields.ExtId != nil {
		p.ExtId = knownFields.ExtId
	}
	// Handle custom date parsing

	if knownFields.Links != nil {
		p.Links = knownFields.Links
	}
	// Handle custom date parsing

	if knownFields.Meter != nil {
		p.Meter = knownFields.Meter
	}
	// Handle custom date parsing

	if knownFields.Name != nil {
		p.Name = knownFields.Name
	}
	// Handle custom date parsing

	if knownFields.Quantity != nil {
		p.Quantity = knownFields.Quantity
	}
	// Handle custom date parsing

	if knownFields.SalesforceLicenseId != nil {
		p.SalesforceLicenseId = knownFields.SalesforceLicenseId
	}
	// Handle custom date parsing

	if knownFields.Scope != nil {
		p.Scope = knownFields.Scope
	}
	// Handle custom date parsing

	if knownFields.SubCategory != nil {
		p.SubCategory = knownFields.SubCategory
	}
	// Handle custom date parsing

	if knownFields.TenantId != nil {
		p.TenantId = knownFields.TenantId
	}
	// Handle custom date parsing

	if knownFields.Type != nil {
		p.Type = knownFields.Type
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "category")
	delete(allFields, "consumptionDetails")
	delete(allFields, "consumptionProjection")
	delete(allFields, "expiryDate")
	delete(allFields, "extId")
	delete(allFields, "links")
	delete(allFields, "meter")
	delete(allFields, "name")
	delete(allFields, "quantity")
	delete(allFields, "salesforceLicenseId")
	delete(allFields, "scope")
	delete(allFields, "subCategory")
	delete(allFields, "tenantId")
	delete(allFields, "type")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewLicenseProjection() *LicenseProjection {
	p := new(LicenseProjection)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "licensing.v4.config.LicenseProjection"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

/*
Model for capturing seamless licensing action attributes.
*/
type LicenseStateSyncSpec struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	/*
	  Attribute for capturing affected cluster IDs.
	*/ClusterExtIds []string `json:"clusterExtIds,omitempty"`
	/*
	  Attribute for capturing the entitlement names like NCM_PRO, AOS_PRO and others.
	*/EntitlementNames []string           `json:"entitlementNames,omitempty"`
	Operation          *SyncOperationType `json:"operation,omitempty"`
}

func (p *LicenseStateSyncSpec) MarshalJSON() ([]byte, error) {
	// Create Alias to avoid infinite recursion
	type Alias LicenseStateSyncSpec

	// Step 1: Marshal the known fields
	known, err := json.Marshal(Alias(*p))
	if err != nil {
		return nil, err
	}

	// Step 2: Convert known to map for merging
	var knownMap map[string]interface{}
	if err := json.Unmarshal(known, &knownMap); err != nil {
		return nil, err
	}
	delete(knownMap, "$unknownFields")

	// Step 3: Merge unknown fields
	for k, v := range p.UnknownFields_ {
		knownMap[k] = v
	}

	// Step 4: Marshal final merged map
	return json.Marshal(knownMap)
}

func (p *LicenseStateSyncSpec) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias LicenseStateSyncSpec
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewLicenseStateSyncSpec()

	if known.ObjectType_ != nil {
		p.ObjectType_ = known.ObjectType_
	}
	if known.Reserved_ != nil {
		p.Reserved_ = known.Reserved_
	}
	if known.UnknownFields_ != nil {
		p.UnknownFields_ = known.UnknownFields_
	}
	if known.ClusterExtIds != nil {
		p.ClusterExtIds = known.ClusterExtIds
	}
	if known.EntitlementNames != nil {
		p.EntitlementNames = known.EntitlementNames
	}
	if known.Operation != nil {
		p.Operation = known.Operation
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "clusterExtIds")
	delete(allFields, "entitlementNames")
	delete(allFields, "operation")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewLicenseStateSyncSpec() *LicenseStateSyncSpec {
	p := new(LicenseStateSyncSpec)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "licensing.v4.config.LicenseStateSyncSpec"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

/*
Indicates the different license types with possible values of Prism, AOS, Calm, and others.
*/
type LicenseType int

const (
	LICENSETYPE_UNKNOWN         LicenseType = 0
	LICENSETYPE_REDACTED        LicenseType = 1
	LICENSETYPE_PRISM           LicenseType = 2
	LICENSETYPE_CALM            LicenseType = 3
	LICENSETYPE_FLOW            LicenseType = 4
	LICENSETYPE_OBJECT          LicenseType = 5
	LICENSETYPE_AOS             LicenseType = 6
	LICENSETYPE_FILE            LicenseType = 7
	LICENSETYPE_VDI             LicenseType = 8
	LICENSETYPE_ROBO            LicenseType = 9
	LICENSETYPE_MINE            LicenseType = 10
	LICENSETYPE_NCI             LicenseType = 11
	LICENSETYPE_NCM             LicenseType = 12
	LICENSETYPE_NCI_D           LicenseType = 13
	LICENSETYPE_NDA_PLATFORM    LicenseType = 14
	LICENSETYPE_UNIFIED_STORAGE LicenseType = 15
	LICENSETYPE_EUC             LicenseType = 16
	LICENSETYPE_OBJECTS         LicenseType = 17
	LICENSETYPE_ERA             LicenseType = 18
	LICENSETYPE_DRS             LicenseType = 19
	LICENSETYPE_NDS             LicenseType = 20
	LICENSETYPE_NDA             LicenseType = 21
	LICENSETYPE_NDS_PLATFORM    LicenseType = 22
	LICENSETYPE_NDB_PLATFORM    LicenseType = 23
	LICENSETYPE_NUS             LicenseType = 24
	LICENSETYPE_NDB             LicenseType = 25
	LICENSETYPE_NCM_CLOUD       LicenseType = 26
	LICENSETYPE_EDGE            LicenseType = 27
	LICENSETYPE_NO_LICENSE      LicenseType = 28
	LICENSETYPE_NCM_EDGE        LicenseType = 29
	LICENSETYPE_NCM_EUC         LicenseType = 30
	LICENSETYPE_NCI_C           LicenseType = 31
	LICENSETYPE_NKP             LicenseType = 32
	LICENSETYPE_NKPFS           LicenseType = 33
	LICENSETYPE_NAI             LicenseType = 34
	LICENSETYPE_NAI_GPT         LicenseType = 35
	LICENSETYPE_NDL             LicenseType = 36
)

// Returns the name of the enum given an ordinal number
//
// Deprecated: Please use GetName instead of name
func (e *LicenseType) name(index int) string {
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"PRISM",
		"CALM",
		"FLOW",
		"OBJECT",
		"AOS",
		"FILE",
		"VDI",
		"ROBO",
		"MINE",
		"NCI",
		"NCM",
		"NCI_D",
		"NDA_PLATFORM",
		"UNIFIED_STORAGE",
		"EUC",
		"OBJECTS",
		"ERA",
		"DRS",
		"NDS",
		"NDA",
		"NDS_PLATFORM",
		"NDB_PLATFORM",
		"NUS",
		"NDB",
		"NCM_CLOUD",
		"EDGE",
		"NO_LICENSE",
		"NCM_EDGE",
		"NCM_EUC",
		"NCI_C",
		"NKP",
		"NKPFS",
		"NAI",
		"NAI_GPT",
		"NDL",
	}
	if index < 0 || index >= len(names) {
		return "$UNKNOWN"
	}
	return names[index]
}

// Returns the name of the enum
func (e LicenseType) GetName() string {
	index := int(e)
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"PRISM",
		"CALM",
		"FLOW",
		"OBJECT",
		"AOS",
		"FILE",
		"VDI",
		"ROBO",
		"MINE",
		"NCI",
		"NCM",
		"NCI_D",
		"NDA_PLATFORM",
		"UNIFIED_STORAGE",
		"EUC",
		"OBJECTS",
		"ERA",
		"DRS",
		"NDS",
		"NDA",
		"NDS_PLATFORM",
		"NDB_PLATFORM",
		"NUS",
		"NDB",
		"NCM_CLOUD",
		"EDGE",
		"NO_LICENSE",
		"NCM_EDGE",
		"NCM_EUC",
		"NCI_C",
		"NKP",
		"NKPFS",
		"NAI",
		"NAI_GPT",
		"NDL",
	}
	if index < 0 || index >= len(names) {
		return "$UNKNOWN"
	}
	return names[index]
}

// Returns the enum type given a string value
func (e *LicenseType) index(name string) LicenseType {
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"PRISM",
		"CALM",
		"FLOW",
		"OBJECT",
		"AOS",
		"FILE",
		"VDI",
		"ROBO",
		"MINE",
		"NCI",
		"NCM",
		"NCI_D",
		"NDA_PLATFORM",
		"UNIFIED_STORAGE",
		"EUC",
		"OBJECTS",
		"ERA",
		"DRS",
		"NDS",
		"NDA",
		"NDS_PLATFORM",
		"NDB_PLATFORM",
		"NUS",
		"NDB",
		"NCM_CLOUD",
		"EDGE",
		"NO_LICENSE",
		"NCM_EDGE",
		"NCM_EUC",
		"NCI_C",
		"NKP",
		"NKPFS",
		"NAI",
		"NAI_GPT",
		"NDL",
	}
	for idx := range names {
		if names[idx] == name {
			return LicenseType(idx)
		}
	}
	return LICENSETYPE_UNKNOWN
}

func (e *LicenseType) UnmarshalJSON(b []byte) error {
	var enumStr string
	if err := json.Unmarshal(b, &enumStr); err != nil {
		return errors.New(fmt.Sprintf("Unable to unmarshal for LicenseType:%s", err))
	}
	*e = e.index(enumStr)
	return nil
}

func (e *LicenseType) MarshalJSON() ([]byte, error) {
	b := bytes.NewBufferString(`"`)
	b.WriteString(e.name(int(*e)))
	b.WriteString(`"`)
	return b.Bytes(), nil
}

func (e LicenseType) Ref() *LicenseType {
	return &e
}

/*
REST response for all response codes in API path /licensing/v4.4/config/allowances Get operation
*/
type ListAllowancesApiResponse struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	/*

	 */DataItemDiscriminator_ *string                             `json:"$dataItemDiscriminator,omitempty"`
	Data                      *OneOfListAllowancesApiResponseData `json:"data,omitempty"`
	Metadata                  *import2.ApiResponseMetadata        `json:"metadata,omitempty"`
}

func (p *ListAllowancesApiResponse) MarshalJSON() ([]byte, error) {
	// Create Alias to avoid infinite recursion
	type Alias ListAllowancesApiResponse

	// Step 1: Marshal the known fields
	known, err := json.Marshal(Alias(*p))
	if err != nil {
		return nil, err
	}

	// Step 2: Convert known to map for merging
	var knownMap map[string]interface{}
	if err := json.Unmarshal(known, &knownMap); err != nil {
		return nil, err
	}
	delete(knownMap, "$unknownFields")

	// Step 3: Merge unknown fields
	for k, v := range p.UnknownFields_ {
		knownMap[k] = v
	}

	// Step 4: Marshal final merged map
	return json.Marshal(knownMap)
}

func (p *ListAllowancesApiResponse) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias ListAllowancesApiResponse
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewListAllowancesApiResponse()

	if known.ObjectType_ != nil {
		p.ObjectType_ = known.ObjectType_
	}
	if known.Reserved_ != nil {
		p.Reserved_ = known.Reserved_
	}
	if known.UnknownFields_ != nil {
		p.UnknownFields_ = known.UnknownFields_
	}
	if known.DataItemDiscriminator_ != nil {
		p.DataItemDiscriminator_ = known.DataItemDiscriminator_
	}
	if known.Data != nil {
		p.Data = known.Data
	}
	if known.Metadata != nil {
		p.Metadata = known.Metadata
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "$dataItemDiscriminator")
	delete(allFields, "data")
	delete(allFields, "metadata")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewListAllowancesApiResponse() *ListAllowancesApiResponse {
	p := new(ListAllowancesApiResponse)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "licensing.v4.config.ListAllowancesApiResponse"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

func (p *ListAllowancesApiResponse) GetData() interface{} {
	if nil == p.Data {
		return nil
	}
	return p.Data.GetValue()
}

func (p *ListAllowancesApiResponse) SetData(v interface{}) error {
	if nil == p.Data {
		p.Data = NewOneOfListAllowancesApiResponseData()
	}
	e := p.Data.SetValue(v)
	if nil == e {
		if nil == p.DataItemDiscriminator_ {
			p.DataItemDiscriminator_ = new(string)
		}
		*p.DataItemDiscriminator_ = *p.Data.Discriminator
	}
	return e
}

/*
REST response for all response codes in API path /licensing/v4.4/config/compliances Get operation
*/
type ListCompliancesApiResponse struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	/*

	 */DataItemDiscriminator_ *string                              `json:"$dataItemDiscriminator,omitempty"`
	Data                      *OneOfListCompliancesApiResponseData `json:"data,omitempty"`
	Metadata                  *import2.ApiResponseMetadata         `json:"metadata,omitempty"`
}

func (p *ListCompliancesApiResponse) MarshalJSON() ([]byte, error) {
	// Create Alias to avoid infinite recursion
	type Alias ListCompliancesApiResponse

	// Step 1: Marshal the known fields
	known, err := json.Marshal(Alias(*p))
	if err != nil {
		return nil, err
	}

	// Step 2: Convert known to map for merging
	var knownMap map[string]interface{}
	if err := json.Unmarshal(known, &knownMap); err != nil {
		return nil, err
	}
	delete(knownMap, "$unknownFields")

	// Step 3: Merge unknown fields
	for k, v := range p.UnknownFields_ {
		knownMap[k] = v
	}

	// Step 4: Marshal final merged map
	return json.Marshal(knownMap)
}

func (p *ListCompliancesApiResponse) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias ListCompliancesApiResponse
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewListCompliancesApiResponse()

	if known.ObjectType_ != nil {
		p.ObjectType_ = known.ObjectType_
	}
	if known.Reserved_ != nil {
		p.Reserved_ = known.Reserved_
	}
	if known.UnknownFields_ != nil {
		p.UnknownFields_ = known.UnknownFields_
	}
	if known.DataItemDiscriminator_ != nil {
		p.DataItemDiscriminator_ = known.DataItemDiscriminator_
	}
	if known.Data != nil {
		p.Data = known.Data
	}
	if known.Metadata != nil {
		p.Metadata = known.Metadata
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "$dataItemDiscriminator")
	delete(allFields, "data")
	delete(allFields, "metadata")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewListCompliancesApiResponse() *ListCompliancesApiResponse {
	p := new(ListCompliancesApiResponse)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "licensing.v4.config.ListCompliancesApiResponse"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

func (p *ListCompliancesApiResponse) GetData() interface{} {
	if nil == p.Data {
		return nil
	}
	return p.Data.GetValue()
}

func (p *ListCompliancesApiResponse) SetData(v interface{}) error {
	if nil == p.Data {
		p.Data = NewOneOfListCompliancesApiResponseData()
	}
	e := p.Data.SetValue(v)
	if nil == e {
		if nil == p.DataItemDiscriminator_ {
			p.DataItemDiscriminator_ = new(string)
		}
		*p.DataItemDiscriminator_ = *p.Data.Discriminator
	}
	return e
}

/*
REST response for all response codes in API path /licensing/v4.4/config/entitlements Get operation
*/
type ListEntitlementsApiResponse struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	/*

	 */DataItemDiscriminator_ *string                               `json:"$dataItemDiscriminator,omitempty"`
	Data                      *OneOfListEntitlementsApiResponseData `json:"data,omitempty"`
	Metadata                  *import2.ApiResponseMetadata          `json:"metadata,omitempty"`
}

func (p *ListEntitlementsApiResponse) MarshalJSON() ([]byte, error) {
	// Create Alias to avoid infinite recursion
	type Alias ListEntitlementsApiResponse

	// Step 1: Marshal the known fields
	known, err := json.Marshal(Alias(*p))
	if err != nil {
		return nil, err
	}

	// Step 2: Convert known to map for merging
	var knownMap map[string]interface{}
	if err := json.Unmarshal(known, &knownMap); err != nil {
		return nil, err
	}
	delete(knownMap, "$unknownFields")

	// Step 3: Merge unknown fields
	for k, v := range p.UnknownFields_ {
		knownMap[k] = v
	}

	// Step 4: Marshal final merged map
	return json.Marshal(knownMap)
}

func (p *ListEntitlementsApiResponse) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias ListEntitlementsApiResponse
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewListEntitlementsApiResponse()

	if known.ObjectType_ != nil {
		p.ObjectType_ = known.ObjectType_
	}
	if known.Reserved_ != nil {
		p.Reserved_ = known.Reserved_
	}
	if known.UnknownFields_ != nil {
		p.UnknownFields_ = known.UnknownFields_
	}
	if known.DataItemDiscriminator_ != nil {
		p.DataItemDiscriminator_ = known.DataItemDiscriminator_
	}
	if known.Data != nil {
		p.Data = known.Data
	}
	if known.Metadata != nil {
		p.Metadata = known.Metadata
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "$dataItemDiscriminator")
	delete(allFields, "data")
	delete(allFields, "metadata")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewListEntitlementsApiResponse() *ListEntitlementsApiResponse {
	p := new(ListEntitlementsApiResponse)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "licensing.v4.config.ListEntitlementsApiResponse"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

func (p *ListEntitlementsApiResponse) GetData() interface{} {
	if nil == p.Data {
		return nil
	}
	return p.Data.GetValue()
}

func (p *ListEntitlementsApiResponse) SetData(v interface{}) error {
	if nil == p.Data {
		p.Data = NewOneOfListEntitlementsApiResponseData()
	}
	e := p.Data.SetValue(v)
	if nil == e {
		if nil == p.DataItemDiscriminator_ {
			p.DataItemDiscriminator_ = new(string)
		}
		*p.DataItemDiscriminator_ = *p.Data.Discriminator
	}
	return e
}

/*
REST response for all response codes in API path /licensing/v4.4/config/features Get operation
*/
type ListFeaturesApiResponse struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	/*

	 */DataItemDiscriminator_ *string                           `json:"$dataItemDiscriminator,omitempty"`
	Data                      *OneOfListFeaturesApiResponseData `json:"data,omitempty"`
	Metadata                  *import2.ApiResponseMetadata      `json:"metadata,omitempty"`
}

func (p *ListFeaturesApiResponse) MarshalJSON() ([]byte, error) {
	// Create Alias to avoid infinite recursion
	type Alias ListFeaturesApiResponse

	// Step 1: Marshal the known fields
	known, err := json.Marshal(Alias(*p))
	if err != nil {
		return nil, err
	}

	// Step 2: Convert known to map for merging
	var knownMap map[string]interface{}
	if err := json.Unmarshal(known, &knownMap); err != nil {
		return nil, err
	}
	delete(knownMap, "$unknownFields")

	// Step 3: Merge unknown fields
	for k, v := range p.UnknownFields_ {
		knownMap[k] = v
	}

	// Step 4: Marshal final merged map
	return json.Marshal(knownMap)
}

func (p *ListFeaturesApiResponse) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias ListFeaturesApiResponse
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewListFeaturesApiResponse()

	if known.ObjectType_ != nil {
		p.ObjectType_ = known.ObjectType_
	}
	if known.Reserved_ != nil {
		p.Reserved_ = known.Reserved_
	}
	if known.UnknownFields_ != nil {
		p.UnknownFields_ = known.UnknownFields_
	}
	if known.DataItemDiscriminator_ != nil {
		p.DataItemDiscriminator_ = known.DataItemDiscriminator_
	}
	if known.Data != nil {
		p.Data = known.Data
	}
	if known.Metadata != nil {
		p.Metadata = known.Metadata
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "$dataItemDiscriminator")
	delete(allFields, "data")
	delete(allFields, "metadata")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewListFeaturesApiResponse() *ListFeaturesApiResponse {
	p := new(ListFeaturesApiResponse)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "licensing.v4.config.ListFeaturesApiResponse"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

func (p *ListFeaturesApiResponse) GetData() interface{} {
	if nil == p.Data {
		return nil
	}
	return p.Data.GetValue()
}

func (p *ListFeaturesApiResponse) SetData(v interface{}) error {
	if nil == p.Data {
		p.Data = NewOneOfListFeaturesApiResponseData()
	}
	e := p.Data.SetValue(v)
	if nil == e {
		if nil == p.DataItemDiscriminator_ {
			p.DataItemDiscriminator_ = new(string)
		}
		*p.DataItemDiscriminator_ = *p.Data.Discriminator
	}
	return e
}

/*
REST response for all response codes in API path /licensing/v4.4/config/license-keys Get operation
*/
type ListLicenseKeysApiResponse struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	/*

	 */DataItemDiscriminator_ *string                              `json:"$dataItemDiscriminator,omitempty"`
	Data                      *OneOfListLicenseKeysApiResponseData `json:"data,omitempty"`
	Metadata                  *import2.ApiResponseMetadata         `json:"metadata,omitempty"`
}

func (p *ListLicenseKeysApiResponse) MarshalJSON() ([]byte, error) {
	// Create Alias to avoid infinite recursion
	type Alias ListLicenseKeysApiResponse

	// Step 1: Marshal the known fields
	known, err := json.Marshal(Alias(*p))
	if err != nil {
		return nil, err
	}

	// Step 2: Convert known to map for merging
	var knownMap map[string]interface{}
	if err := json.Unmarshal(known, &knownMap); err != nil {
		return nil, err
	}
	delete(knownMap, "$unknownFields")

	// Step 3: Merge unknown fields
	for k, v := range p.UnknownFields_ {
		knownMap[k] = v
	}

	// Step 4: Marshal final merged map
	return json.Marshal(knownMap)
}

func (p *ListLicenseKeysApiResponse) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias ListLicenseKeysApiResponse
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewListLicenseKeysApiResponse()

	if known.ObjectType_ != nil {
		p.ObjectType_ = known.ObjectType_
	}
	if known.Reserved_ != nil {
		p.Reserved_ = known.Reserved_
	}
	if known.UnknownFields_ != nil {
		p.UnknownFields_ = known.UnknownFields_
	}
	if known.DataItemDiscriminator_ != nil {
		p.DataItemDiscriminator_ = known.DataItemDiscriminator_
	}
	if known.Data != nil {
		p.Data = known.Data
	}
	if known.Metadata != nil {
		p.Metadata = known.Metadata
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "$dataItemDiscriminator")
	delete(allFields, "data")
	delete(allFields, "metadata")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewListLicenseKeysApiResponse() *ListLicenseKeysApiResponse {
	p := new(ListLicenseKeysApiResponse)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "licensing.v4.config.ListLicenseKeysApiResponse"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

func (p *ListLicenseKeysApiResponse) GetData() interface{} {
	if nil == p.Data {
		return nil
	}
	return p.Data.GetValue()
}

func (p *ListLicenseKeysApiResponse) SetData(v interface{}) error {
	if nil == p.Data {
		p.Data = NewOneOfListLicenseKeysApiResponseData()
	}
	e := p.Data.SetValue(v)
	if nil == e {
		if nil == p.DataItemDiscriminator_ {
			p.DataItemDiscriminator_ = new(string)
		}
		*p.DataItemDiscriminator_ = *p.Data.Discriminator
	}
	return e
}

/*
REST response for all response codes in API path /licensing/v4.4/config/licenses Get operation
*/
type ListLicensesApiResponse struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	/*

	 */DataItemDiscriminator_ *string                           `json:"$dataItemDiscriminator,omitempty"`
	Data                      *OneOfListLicensesApiResponseData `json:"data,omitempty"`
	Metadata                  *import2.ApiResponseMetadata      `json:"metadata,omitempty"`
}

func (p *ListLicensesApiResponse) MarshalJSON() ([]byte, error) {
	// Create Alias to avoid infinite recursion
	type Alias ListLicensesApiResponse

	// Step 1: Marshal the known fields
	known, err := json.Marshal(Alias(*p))
	if err != nil {
		return nil, err
	}

	// Step 2: Convert known to map for merging
	var knownMap map[string]interface{}
	if err := json.Unmarshal(known, &knownMap); err != nil {
		return nil, err
	}
	delete(knownMap, "$unknownFields")

	// Step 3: Merge unknown fields
	for k, v := range p.UnknownFields_ {
		knownMap[k] = v
	}

	// Step 4: Marshal final merged map
	return json.Marshal(knownMap)
}

func (p *ListLicensesApiResponse) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias ListLicensesApiResponse
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewListLicensesApiResponse()

	if known.ObjectType_ != nil {
		p.ObjectType_ = known.ObjectType_
	}
	if known.Reserved_ != nil {
		p.Reserved_ = known.Reserved_
	}
	if known.UnknownFields_ != nil {
		p.UnknownFields_ = known.UnknownFields_
	}
	if known.DataItemDiscriminator_ != nil {
		p.DataItemDiscriminator_ = known.DataItemDiscriminator_
	}
	if known.Data != nil {
		p.Data = known.Data
	}
	if known.Metadata != nil {
		p.Metadata = known.Metadata
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "$dataItemDiscriminator")
	delete(allFields, "data")
	delete(allFields, "metadata")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewListLicensesApiResponse() *ListLicensesApiResponse {
	p := new(ListLicensesApiResponse)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "licensing.v4.config.ListLicensesApiResponse"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

func (p *ListLicensesApiResponse) GetData() interface{} {
	if nil == p.Data {
		return nil
	}
	return p.Data.GetValue()
}

func (p *ListLicensesApiResponse) SetData(v interface{}) error {
	if nil == p.Data {
		p.Data = NewOneOfListLicensesApiResponseData()
	}
	e := p.Data.SetValue(v)
	if nil == e {
		if nil == p.DataItemDiscriminator_ {
			p.DataItemDiscriminator_ = new(string)
		}
		*p.DataItemDiscriminator_ = *p.Data.Discriminator
	}
	return e
}

/*
REST response for all response codes in API path /licensing/v4.4/config/reclaim-license-tokens Get operation
*/
type ListReclaimLicenseTokensApiResponse struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	/*

	 */DataItemDiscriminator_ *string                                       `json:"$dataItemDiscriminator,omitempty"`
	Data                      *OneOfListReclaimLicenseTokensApiResponseData `json:"data,omitempty"`
	Metadata                  *import2.ApiResponseMetadata                  `json:"metadata,omitempty"`
}

func (p *ListReclaimLicenseTokensApiResponse) MarshalJSON() ([]byte, error) {
	// Create Alias to avoid infinite recursion
	type Alias ListReclaimLicenseTokensApiResponse

	// Step 1: Marshal the known fields
	known, err := json.Marshal(Alias(*p))
	if err != nil {
		return nil, err
	}

	// Step 2: Convert known to map for merging
	var knownMap map[string]interface{}
	if err := json.Unmarshal(known, &knownMap); err != nil {
		return nil, err
	}
	delete(knownMap, "$unknownFields")

	// Step 3: Merge unknown fields
	for k, v := range p.UnknownFields_ {
		knownMap[k] = v
	}

	// Step 4: Marshal final merged map
	return json.Marshal(knownMap)
}

func (p *ListReclaimLicenseTokensApiResponse) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias ListReclaimLicenseTokensApiResponse
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewListReclaimLicenseTokensApiResponse()

	if known.ObjectType_ != nil {
		p.ObjectType_ = known.ObjectType_
	}
	if known.Reserved_ != nil {
		p.Reserved_ = known.Reserved_
	}
	if known.UnknownFields_ != nil {
		p.UnknownFields_ = known.UnknownFields_
	}
	if known.DataItemDiscriminator_ != nil {
		p.DataItemDiscriminator_ = known.DataItemDiscriminator_
	}
	if known.Data != nil {
		p.Data = known.Data
	}
	if known.Metadata != nil {
		p.Metadata = known.Metadata
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "$dataItemDiscriminator")
	delete(allFields, "data")
	delete(allFields, "metadata")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewListReclaimLicenseTokensApiResponse() *ListReclaimLicenseTokensApiResponse {
	p := new(ListReclaimLicenseTokensApiResponse)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "licensing.v4.config.ListReclaimLicenseTokensApiResponse"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

func (p *ListReclaimLicenseTokensApiResponse) GetData() interface{} {
	if nil == p.Data {
		return nil
	}
	return p.Data.GetValue()
}

func (p *ListReclaimLicenseTokensApiResponse) SetData(v interface{}) error {
	if nil == p.Data {
		p.Data = NewOneOfListReclaimLicenseTokensApiResponseData()
	}
	e := p.Data.SetValue(v)
	if nil == e {
		if nil == p.DataItemDiscriminator_ {
			p.DataItemDiscriminator_ = new(string)
		}
		*p.DataItemDiscriminator_ = *p.Data.Discriminator
	}
	return e
}

/*
REST response for all response codes in API path /licensing/v4.4/config/recommendations Get operation
*/
type ListRecommendationsApiResponse struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	/*

	 */DataItemDiscriminator_ *string                                  `json:"$dataItemDiscriminator,omitempty"`
	Data                      *OneOfListRecommendationsApiResponseData `json:"data,omitempty"`
	Metadata                  *import2.ApiResponseMetadata             `json:"metadata,omitempty"`
}

func (p *ListRecommendationsApiResponse) MarshalJSON() ([]byte, error) {
	// Create Alias to avoid infinite recursion
	type Alias ListRecommendationsApiResponse

	// Step 1: Marshal the known fields
	known, err := json.Marshal(Alias(*p))
	if err != nil {
		return nil, err
	}

	// Step 2: Convert known to map for merging
	var knownMap map[string]interface{}
	if err := json.Unmarshal(known, &knownMap); err != nil {
		return nil, err
	}
	delete(knownMap, "$unknownFields")

	// Step 3: Merge unknown fields
	for k, v := range p.UnknownFields_ {
		knownMap[k] = v
	}

	// Step 4: Marshal final merged map
	return json.Marshal(knownMap)
}

func (p *ListRecommendationsApiResponse) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias ListRecommendationsApiResponse
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewListRecommendationsApiResponse()

	if known.ObjectType_ != nil {
		p.ObjectType_ = known.ObjectType_
	}
	if known.Reserved_ != nil {
		p.Reserved_ = known.Reserved_
	}
	if known.UnknownFields_ != nil {
		p.UnknownFields_ = known.UnknownFields_
	}
	if known.DataItemDiscriminator_ != nil {
		p.DataItemDiscriminator_ = known.DataItemDiscriminator_
	}
	if known.Data != nil {
		p.Data = known.Data
	}
	if known.Metadata != nil {
		p.Metadata = known.Metadata
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "$dataItemDiscriminator")
	delete(allFields, "data")
	delete(allFields, "metadata")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewListRecommendationsApiResponse() *ListRecommendationsApiResponse {
	p := new(ListRecommendationsApiResponse)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "licensing.v4.config.ListRecommendationsApiResponse"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

func (p *ListRecommendationsApiResponse) GetData() interface{} {
	if nil == p.Data {
		return nil
	}
	return p.Data.GetValue()
}

func (p *ListRecommendationsApiResponse) SetData(v interface{}) error {
	if nil == p.Data {
		p.Data = NewOneOfListRecommendationsApiResponseData()
	}
	e := p.Data.SetValue(v)
	if nil == e {
		if nil == p.DataItemDiscriminator_ {
			p.DataItemDiscriminator_ = new(string)
		}
		*p.DataItemDiscriminator_ = *p.Data.Discriminator
	}
	return e
}

/*
REST response for all response codes in API path /licensing/v4.4/config/settings Get operation
*/
type ListSettingsApiResponse struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	/*

	 */DataItemDiscriminator_ *string                           `json:"$dataItemDiscriminator,omitempty"`
	Data                      *OneOfListSettingsApiResponseData `json:"data,omitempty"`
	Metadata                  *import2.ApiResponseMetadata      `json:"metadata,omitempty"`
}

func (p *ListSettingsApiResponse) MarshalJSON() ([]byte, error) {
	// Create Alias to avoid infinite recursion
	type Alias ListSettingsApiResponse

	// Step 1: Marshal the known fields
	known, err := json.Marshal(Alias(*p))
	if err != nil {
		return nil, err
	}

	// Step 2: Convert known to map for merging
	var knownMap map[string]interface{}
	if err := json.Unmarshal(known, &knownMap); err != nil {
		return nil, err
	}
	delete(knownMap, "$unknownFields")

	// Step 3: Merge unknown fields
	for k, v := range p.UnknownFields_ {
		knownMap[k] = v
	}

	// Step 4: Marshal final merged map
	return json.Marshal(knownMap)
}

func (p *ListSettingsApiResponse) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias ListSettingsApiResponse
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewListSettingsApiResponse()

	if known.ObjectType_ != nil {
		p.ObjectType_ = known.ObjectType_
	}
	if known.Reserved_ != nil {
		p.Reserved_ = known.Reserved_
	}
	if known.UnknownFields_ != nil {
		p.UnknownFields_ = known.UnknownFields_
	}
	if known.DataItemDiscriminator_ != nil {
		p.DataItemDiscriminator_ = known.DataItemDiscriminator_
	}
	if known.Data != nil {
		p.Data = known.Data
	}
	if known.Metadata != nil {
		p.Metadata = known.Metadata
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "$dataItemDiscriminator")
	delete(allFields, "data")
	delete(allFields, "metadata")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewListSettingsApiResponse() *ListSettingsApiResponse {
	p := new(ListSettingsApiResponse)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "licensing.v4.config.ListSettingsApiResponse"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

func (p *ListSettingsApiResponse) GetData() interface{} {
	if nil == p.Data {
		return nil
	}
	return p.Data.GetValue()
}

func (p *ListSettingsApiResponse) SetData(v interface{}) error {
	if nil == p.Data {
		p.Data = NewOneOfListSettingsApiResponseData()
	}
	e := p.Data.SetValue(v)
	if nil == e {
		if nil == p.DataItemDiscriminator_ {
			p.DataItemDiscriminator_ = new(string)
		}
		*p.DataItemDiscriminator_ = *p.Data.Discriminator
	}
	return e
}

/*
REST response for all response codes in API path /licensing/v4.4/config/violations Get operation
*/
type ListViolationsApiResponse struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	/*

	 */DataItemDiscriminator_ *string                             `json:"$dataItemDiscriminator,omitempty"`
	Data                      *OneOfListViolationsApiResponseData `json:"data,omitempty"`
	Metadata                  *import2.ApiResponseMetadata        `json:"metadata,omitempty"`
}

func (p *ListViolationsApiResponse) MarshalJSON() ([]byte, error) {
	// Create Alias to avoid infinite recursion
	type Alias ListViolationsApiResponse

	// Step 1: Marshal the known fields
	known, err := json.Marshal(Alias(*p))
	if err != nil {
		return nil, err
	}

	// Step 2: Convert known to map for merging
	var knownMap map[string]interface{}
	if err := json.Unmarshal(known, &knownMap); err != nil {
		return nil, err
	}
	delete(knownMap, "$unknownFields")

	// Step 3: Merge unknown fields
	for k, v := range p.UnknownFields_ {
		knownMap[k] = v
	}

	// Step 4: Marshal final merged map
	return json.Marshal(knownMap)
}

func (p *ListViolationsApiResponse) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias ListViolationsApiResponse
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewListViolationsApiResponse()

	if known.ObjectType_ != nil {
		p.ObjectType_ = known.ObjectType_
	}
	if known.Reserved_ != nil {
		p.Reserved_ = known.Reserved_
	}
	if known.UnknownFields_ != nil {
		p.UnknownFields_ = known.UnknownFields_
	}
	if known.DataItemDiscriminator_ != nil {
		p.DataItemDiscriminator_ = known.DataItemDiscriminator_
	}
	if known.Data != nil {
		p.Data = known.Data
	}
	if known.Metadata != nil {
		p.Metadata = known.Metadata
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "$dataItemDiscriminator")
	delete(allFields, "data")
	delete(allFields, "metadata")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewListViolationsApiResponse() *ListViolationsApiResponse {
	p := new(ListViolationsApiResponse)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "licensing.v4.config.ListViolationsApiResponse"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

func (p *ListViolationsApiResponse) GetData() interface{} {
	if nil == p.Data {
		return nil
	}
	return p.Data.GetValue()
}

func (p *ListViolationsApiResponse) SetData(v interface{}) error {
	if nil == p.Data {
		p.Data = NewOneOfListViolationsApiResponseData()
	}
	e := p.Data.SetValue(v)
	if nil == e {
		if nil == p.DataItemDiscriminator_ {
			p.DataItemDiscriminator_ = new(string)
		}
		*p.DataItemDiscriminator_ = *p.Data.Discriminator
	}
	return e
}

/*
Model representing license and cluster logical versions.
*/
type LogicalVersion struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	/*
	  Indicates cluster logical version. This is used to keep cluster and license portal in sync.
	*/ClusterVersion *int `json:"clusterVersion,omitempty"`
	/*
	  Indicates license logical version. This is also used to keep cluster and license portal in sync.
	*/LicenseVersion *int `json:"licenseVersion,omitempty"`
}

func (p *LogicalVersion) MarshalJSON() ([]byte, error) {
	// Create Alias to avoid infinite recursion
	type Alias LogicalVersion

	// Step 1: Marshal the known fields
	known, err := json.Marshal(Alias(*p))
	if err != nil {
		return nil, err
	}

	// Step 2: Convert known to map for merging
	var knownMap map[string]interface{}
	if err := json.Unmarshal(known, &knownMap); err != nil {
		return nil, err
	}
	delete(knownMap, "$unknownFields")

	// Step 3: Merge unknown fields
	for k, v := range p.UnknownFields_ {
		knownMap[k] = v
	}

	// Step 4: Marshal final merged map
	return json.Marshal(knownMap)
}

func (p *LogicalVersion) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias LogicalVersion
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewLogicalVersion()

	if known.ObjectType_ != nil {
		p.ObjectType_ = known.ObjectType_
	}
	if known.Reserved_ != nil {
		p.Reserved_ = known.Reserved_
	}
	if known.UnknownFields_ != nil {
		p.UnknownFields_ = known.UnknownFields_
	}
	if known.ClusterVersion != nil {
		p.ClusterVersion = known.ClusterVersion
	}
	if known.LicenseVersion != nil {
		p.LicenseVersion = known.LicenseVersion
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "clusterVersion")
	delete(allFields, "licenseVersion")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewLogicalVersion() *LogicalVersion {
	p := new(LogicalVersion)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "licensing.v4.config.LogicalVersion"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

/*
Possible values of meter are CORES, NODE, TIB, FLASH, USERS, VI, VM_PACKS and VM.
*/
type Meter int

const (
	METER_UNKNOWN  Meter = 0
	METER_REDACTED Meter = 1
	METER_CORES    Meter = 2
	METER_NODE     Meter = 3
	METER_TIB      Meter = 4
	METER_FLASH    Meter = 5
	METER_USERS    Meter = 6
	METER_VI       Meter = 7
	METER_VM_PACKS Meter = 8
	METER_VM       Meter = 9
	METER_VCPU     Meter = 10
)

// Returns the name of the enum given an ordinal number
//
// Deprecated: Please use GetName instead of name
func (e *Meter) name(index int) string {
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"CORES",
		"NODE",
		"TIB",
		"FLASH",
		"USERS",
		"VI",
		"VM_PACKS",
		"VM",
		"VCPU",
	}
	if index < 0 || index >= len(names) {
		return "$UNKNOWN"
	}
	return names[index]
}

// Returns the name of the enum
func (e Meter) GetName() string {
	index := int(e)
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"CORES",
		"NODE",
		"TIB",
		"FLASH",
		"USERS",
		"VI",
		"VM_PACKS",
		"VM",
		"VCPU",
	}
	if index < 0 || index >= len(names) {
		return "$UNKNOWN"
	}
	return names[index]
}

// Returns the enum type given a string value
func (e *Meter) index(name string) Meter {
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"CORES",
		"NODE",
		"TIB",
		"FLASH",
		"USERS",
		"VI",
		"VM_PACKS",
		"VM",
		"VCPU",
	}
	for idx := range names {
		if names[idx] == name {
			return Meter(idx)
		}
	}
	return METER_UNKNOWN
}

func (e *Meter) UnmarshalJSON(b []byte) error {
	var enumStr string
	if err := json.Unmarshal(b, &enumStr); err != nil {
		return errors.New(fmt.Sprintf("Unable to unmarshal for Meter:%s", err))
	}
	*e = e.index(enumStr)
	return nil
}

func (e *Meter) MarshalJSON() ([]byte, error) {
	b := bytes.NewBufferString(`"`)
	b.WriteString(e.name(int(*e)))
	b.WriteString(`"`)
	return b.Bytes(), nil
}

func (e Meter) Ref() *Meter {
	return &e
}

/*
Possible values are UPGRADE, RENEW, REBALANCE and RECLAIM.
*/
type OperationType int

const (
	OPERATIONTYPE_UNKNOWN   OperationType = 0
	OPERATIONTYPE_REDACTED  OperationType = 1
	OPERATIONTYPE_UPGRADE   OperationType = 2
	OPERATIONTYPE_REBALANCE OperationType = 3
	OPERATIONTYPE_RECLAIM   OperationType = 4
	OPERATIONTYPE_RENEW     OperationType = 5
)

// Returns the name of the enum given an ordinal number
//
// Deprecated: Please use GetName instead of name
func (e *OperationType) name(index int) string {
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"UPGRADE",
		"REBALANCE",
		"RECLAIM",
		"RENEW",
	}
	if index < 0 || index >= len(names) {
		return "$UNKNOWN"
	}
	return names[index]
}

// Returns the name of the enum
func (e OperationType) GetName() string {
	index := int(e)
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"UPGRADE",
		"REBALANCE",
		"RECLAIM",
		"RENEW",
	}
	if index < 0 || index >= len(names) {
		return "$UNKNOWN"
	}
	return names[index]
}

// Returns the enum type given a string value
func (e *OperationType) index(name string) OperationType {
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"UPGRADE",
		"REBALANCE",
		"RECLAIM",
		"RENEW",
	}
	for idx := range names {
		if names[idx] == name {
			return OperationType(idx)
		}
	}
	return OPERATIONTYPE_UNKNOWN
}

func (e *OperationType) UnmarshalJSON(b []byte) error {
	var enumStr string
	if err := json.Unmarshal(b, &enumStr); err != nil {
		return errors.New(fmt.Sprintf("Unable to unmarshal for OperationType:%s", err))
	}
	*e = e.index(enumStr)
	return nil
}

func (e *OperationType) MarshalJSON() ([]byte, error) {
	b := bytes.NewBufferString(`"`)
	b.WriteString(e.name(int(*e)))
	b.WriteString(`"`)
	return b.Bytes(), nil
}

func (e OperationType) Ref() *OperationType {
	return &e
}

/*
Response object containing portal setting attributes.
*/
type PortalSetting struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	/*
	  Authentication token attribute that is used to fetch keyId and apiKey.
	*/AuthToken *string `json:"authToken,omitempty"`
	/*
	  Attribute for capturing the endpoint URL. This URL is used for creation of the API Key.
	*/EndpointUrl *string `json:"endpointUrl,omitempty"`
	/*
	  Attribute stating whether portal setting is active or not. (Required)
	*/IsEnabled *bool `json:"isEnabled"`
}

func (p *PortalSetting) MarshalJSON() ([]byte, error) {
	type PortalSettingProxy PortalSetting

	// Step 1: Marshal known fields via proxy to enforce required fields
	baseStruct := struct {
		*PortalSettingProxy
		IsEnabled *bool `json:"isEnabled,omitempty"`
	}{
		PortalSettingProxy: (*PortalSettingProxy)(p),
		IsEnabled:          p.IsEnabled,
	}

	known, err := json.Marshal(baseStruct)
	if err != nil {
		return nil, err
	}

	// Step 2: Convert known to map for merging
	var knownMap map[string]interface{}
	if err := json.Unmarshal(known, &knownMap); err != nil {
		return nil, err
	}
	delete(knownMap, "$unknownFields")

	// Step 3: Merge unknown fields
	for k, v := range p.UnknownFields_ {
		knownMap[k] = v
	}

	// Step 4: Marshal final merged map
	return json.Marshal(knownMap)
}

func (p *PortalSetting) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias PortalSetting
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewPortalSetting()

	if known.ObjectType_ != nil {
		p.ObjectType_ = known.ObjectType_
	}
	if known.Reserved_ != nil {
		p.Reserved_ = known.Reserved_
	}
	if known.UnknownFields_ != nil {
		p.UnknownFields_ = known.UnknownFields_
	}
	if known.AuthToken != nil {
		p.AuthToken = known.AuthToken
	}
	if known.EndpointUrl != nil {
		p.EndpointUrl = known.EndpointUrl
	}
	if known.IsEnabled != nil {
		p.IsEnabled = known.IsEnabled
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "authToken")
	delete(allFields, "endpointUrl")
	delete(allFields, "isEnabled")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewPortalSetting() *PortalSetting {
	p := new(PortalSetting)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "licensing.v4.config.PortalSetting"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

/*
Possible values are MSP and others.
*/
type PostPaidCategory int

const (
	POSTPAIDCATEGORY_UNKNOWN  PostPaidCategory = 0
	POSTPAIDCATEGORY_REDACTED PostPaidCategory = 1
	POSTPAIDCATEGORY_MSP      PostPaidCategory = 2
	POSTPAIDCATEGORY_NC2      PostPaidCategory = 3
)

// Returns the name of the enum given an ordinal number
//
// Deprecated: Please use GetName instead of name
func (e *PostPaidCategory) name(index int) string {
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"MSP",
		"NC2",
	}
	if index < 0 || index >= len(names) {
		return "$UNKNOWN"
	}
	return names[index]
}

// Returns the name of the enum
func (e PostPaidCategory) GetName() string {
	index := int(e)
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"MSP",
		"NC2",
	}
	if index < 0 || index >= len(names) {
		return "$UNKNOWN"
	}
	return names[index]
}

// Returns the enum type given a string value
func (e *PostPaidCategory) index(name string) PostPaidCategory {
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"MSP",
		"NC2",
	}
	for idx := range names {
		if names[idx] == name {
			return PostPaidCategory(idx)
		}
	}
	return POSTPAIDCATEGORY_UNKNOWN
}

func (e *PostPaidCategory) UnmarshalJSON(b []byte) error {
	var enumStr string
	if err := json.Unmarshal(b, &enumStr); err != nil {
		return errors.New(fmt.Sprintf("Unable to unmarshal for PostPaidCategory:%s", err))
	}
	*e = e.index(enumStr)
	return nil
}

func (e *PostPaidCategory) MarshalJSON() ([]byte, error) {
	b := bytes.NewBufferString(`"`)
	b.WriteString(e.name(int(*e)))
	b.WriteString(`"`)
	return b.Bytes(), nil
}

func (e PostPaidCategory) Ref() *PostPaidCategory {
	return &e
}

/*
Model for capturing postpaid configuration.
*/
type PostPaidConfig struct {
	ObjectType_     *string                `json:"$objectType,omitempty"`
	Reserved_       map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_  map[string]interface{} `json:"$unknownFields,omitempty"`
	BillingPlan     *BillingPlan           `json:"billingPlan,omitempty"`
	Category        *PostPaidCategory      `json:"category,omitempty"`
	ConsumptionType *ConsumptionType       `json:"consumptionType,omitempty"`
	/*
	  Attribute for postpaid configuration identifier.
	*/Id *string `json:"id,omitempty"`
	/*
	  Indicates whether pulse data collection is required.
	*/IsPulseRequired *bool `json:"isPulseRequired,omitempty"`
}

func (p *PostPaidConfig) MarshalJSON() ([]byte, error) {
	// Create Alias to avoid infinite recursion
	type Alias PostPaidConfig

	// Step 1: Marshal the known fields
	known, err := json.Marshal(Alias(*p))
	if err != nil {
		return nil, err
	}

	// Step 2: Convert known to map for merging
	var knownMap map[string]interface{}
	if err := json.Unmarshal(known, &knownMap); err != nil {
		return nil, err
	}
	delete(knownMap, "$unknownFields")

	// Step 3: Merge unknown fields
	for k, v := range p.UnknownFields_ {
		knownMap[k] = v
	}

	// Step 4: Marshal final merged map
	return json.Marshal(knownMap)
}

func (p *PostPaidConfig) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias PostPaidConfig
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewPostPaidConfig()

	if known.ObjectType_ != nil {
		p.ObjectType_ = known.ObjectType_
	}
	if known.Reserved_ != nil {
		p.Reserved_ = known.Reserved_
	}
	if known.UnknownFields_ != nil {
		p.UnknownFields_ = known.UnknownFields_
	}
	if known.BillingPlan != nil {
		p.BillingPlan = known.BillingPlan
	}
	if known.Category != nil {
		p.Category = known.Category
	}
	if known.ConsumptionType != nil {
		p.ConsumptionType = known.ConsumptionType
	}
	if known.Id != nil {
		p.Id = known.Id
	}
	if known.IsPulseRequired != nil {
		p.IsPulseRequired = known.IsPulseRequired
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "billingPlan")
	delete(allFields, "category")
	delete(allFields, "consumptionType")
	delete(allFields, "id")
	delete(allFields, "isPulseRequired")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewPostPaidConfig() *PostPaidConfig {
	p := new(PostPaidConfig)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "licensing.v4.config.PostPaidConfig"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

/*
Possible values are PRISM, CALM, AOS and others.
*/
type ProductName int

const (
	PRODUCTNAME_UNKNOWN      ProductName = 0
	PRODUCTNAME_REDACTED     ProductName = 1
	PRODUCTNAME_PRISM        ProductName = 2
	PRODUCTNAME_CALM         ProductName = 3
	PRODUCTNAME_FLOW         ProductName = 4
	PRODUCTNAME_OBJECT       ProductName = 5
	PRODUCTNAME_AOS          ProductName = 6
	PRODUCTNAME_FILE         ProductName = 7
	PRODUCTNAME_VOLUME_GROUP ProductName = 8
	PRODUCTNAME_NDL          ProductName = 9
)

// Returns the name of the enum given an ordinal number
//
// Deprecated: Please use GetName instead of name
func (e *ProductName) name(index int) string {
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"PRISM",
		"CALM",
		"FLOW",
		"OBJECT",
		"AOS",
		"FILE",
		"VOLUME_GROUP",
		"NDL",
	}
	if index < 0 || index >= len(names) {
		return "$UNKNOWN"
	}
	return names[index]
}

// Returns the name of the enum
func (e ProductName) GetName() string {
	index := int(e)
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"PRISM",
		"CALM",
		"FLOW",
		"OBJECT",
		"AOS",
		"FILE",
		"VOLUME_GROUP",
		"NDL",
	}
	if index < 0 || index >= len(names) {
		return "$UNKNOWN"
	}
	return names[index]
}

// Returns the enum type given a string value
func (e *ProductName) index(name string) ProductName {
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"PRISM",
		"CALM",
		"FLOW",
		"OBJECT",
		"AOS",
		"FILE",
		"VOLUME_GROUP",
		"NDL",
	}
	for idx := range names {
		if names[idx] == name {
			return ProductName(idx)
		}
	}
	return PRODUCTNAME_UNKNOWN
}

func (e *ProductName) UnmarshalJSON(b []byte) error {
	var enumStr string
	if err := json.Unmarshal(b, &enumStr); err != nil {
		return errors.New(fmt.Sprintf("Unable to unmarshal for ProductName:%s", err))
	}
	*e = e.index(enumStr)
	return nil
}

func (e *ProductName) MarshalJSON() ([]byte, error) {
	b := bytes.NewBufferString(`"`)
	b.WriteString(e.name(int(*e)))
	b.WriteString(`"`)
	return b.Bytes(), nil
}

func (e ProductName) Ref() *ProductName {
	return &e
}

/*
REST response for all response codes in API path /licensing/v4.4/config/license-keys/{extId}/$actions/reclaim Post operation
*/
type ReclaimLicenseKeyApiResponse struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	/*

	 */DataItemDiscriminator_ *string                                `json:"$dataItemDiscriminator,omitempty"`
	Data                      *OneOfReclaimLicenseKeyApiResponseData `json:"data,omitempty"`
	Metadata                  *import2.ApiResponseMetadata           `json:"metadata,omitempty"`
}

func (p *ReclaimLicenseKeyApiResponse) MarshalJSON() ([]byte, error) {
	// Create Alias to avoid infinite recursion
	type Alias ReclaimLicenseKeyApiResponse

	// Step 1: Marshal the known fields
	known, err := json.Marshal(Alias(*p))
	if err != nil {
		return nil, err
	}

	// Step 2: Convert known to map for merging
	var knownMap map[string]interface{}
	if err := json.Unmarshal(known, &knownMap); err != nil {
		return nil, err
	}
	delete(knownMap, "$unknownFields")

	// Step 3: Merge unknown fields
	for k, v := range p.UnknownFields_ {
		knownMap[k] = v
	}

	// Step 4: Marshal final merged map
	return json.Marshal(knownMap)
}

func (p *ReclaimLicenseKeyApiResponse) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias ReclaimLicenseKeyApiResponse
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewReclaimLicenseKeyApiResponse()

	if known.ObjectType_ != nil {
		p.ObjectType_ = known.ObjectType_
	}
	if known.Reserved_ != nil {
		p.Reserved_ = known.Reserved_
	}
	if known.UnknownFields_ != nil {
		p.UnknownFields_ = known.UnknownFields_
	}
	if known.DataItemDiscriminator_ != nil {
		p.DataItemDiscriminator_ = known.DataItemDiscriminator_
	}
	if known.Data != nil {
		p.Data = known.Data
	}
	if known.Metadata != nil {
		p.Metadata = known.Metadata
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "$dataItemDiscriminator")
	delete(allFields, "data")
	delete(allFields, "metadata")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewReclaimLicenseKeyApiResponse() *ReclaimLicenseKeyApiResponse {
	p := new(ReclaimLicenseKeyApiResponse)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "licensing.v4.config.ReclaimLicenseKeyApiResponse"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

func (p *ReclaimLicenseKeyApiResponse) GetData() interface{} {
	if nil == p.Data {
		return nil
	}
	return p.Data.GetValue()
}

func (p *ReclaimLicenseKeyApiResponse) SetData(v interface{}) error {
	if nil == p.Data {
		p.Data = NewOneOfReclaimLicenseKeyApiResponseData()
	}
	e := p.Data.SetValue(v)
	if nil == e {
		if nil == p.DataItemDiscriminator_ {
			p.DataItemDiscriminator_ = new(string)
		}
		*p.DataItemDiscriminator_ = *p.Data.Discriminator
	}
	return e
}

/*
Model for capturing attributes required for reclaim.
*/
type ReclaimLicenseKeySpec struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	/*
	  Attribute for capturing license key quantity for reclaim. (Required)
	*/Quantity *int `json:"quantity"`
}

func (p *ReclaimLicenseKeySpec) MarshalJSON() ([]byte, error) {
	type ReclaimLicenseKeySpecProxy ReclaimLicenseKeySpec

	// Step 1: Marshal known fields via proxy to enforce required fields
	baseStruct := struct {
		*ReclaimLicenseKeySpecProxy
		Quantity *int `json:"quantity,omitempty"`
	}{
		ReclaimLicenseKeySpecProxy: (*ReclaimLicenseKeySpecProxy)(p),
		Quantity:                   p.Quantity,
	}

	known, err := json.Marshal(baseStruct)
	if err != nil {
		return nil, err
	}

	// Step 2: Convert known to map for merging
	var knownMap map[string]interface{}
	if err := json.Unmarshal(known, &knownMap); err != nil {
		return nil, err
	}
	delete(knownMap, "$unknownFields")

	// Step 3: Merge unknown fields
	for k, v := range p.UnknownFields_ {
		knownMap[k] = v
	}

	// Step 4: Marshal final merged map
	return json.Marshal(knownMap)
}

func (p *ReclaimLicenseKeySpec) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias ReclaimLicenseKeySpec
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewReclaimLicenseKeySpec()

	if known.ObjectType_ != nil {
		p.ObjectType_ = known.ObjectType_
	}
	if known.Reserved_ != nil {
		p.Reserved_ = known.Reserved_
	}
	if known.UnknownFields_ != nil {
		p.UnknownFields_ = known.UnknownFields_
	}
	if known.Quantity != nil {
		p.Quantity = known.Quantity
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "quantity")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewReclaimLicenseKeySpec() *ReclaimLicenseKeySpec {
	p := new(ReclaimLicenseKeySpec)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "licensing.v4.config.ReclaimLicenseKeySpec"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

/*
Model for reclaim license token.
*/
type ReclaimLicenseToken struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	/*
	  A globally unique identifier of an instance that is suitable for external consumption.
	*/ExtId *string `json:"extId,omitempty"`
	/*
	  Attribute for license key being reclaimed.
	*/Key *string `json:"key,omitempty"`
	/*
	  A HATEOAS style link for the response.  Each link contains a user-friendly name identifying the link and an address for retrieving the particular resource.
	*/Links []import2.ApiLink `json:"links,omitempty"`
	/*
	  Attribute for capturing reclaimed quantity.
	*/Quantity *int `json:"quantity,omitempty"`
	/*
	  Attribute for capturing reclaim token creation date.
	*/ReclaimDate *time.Time `json:"reclaimDate,omitempty"`
	/*
	  Attribute capturing reclaim token generated.
	*/ReclaimToken *string `json:"reclaimToken,omitempty"`
	/*
	  A globally unique identifier that represents the tenant that owns this entity. The system automatically assigns it, and it and is immutable from an API consumer perspective (some use cases may cause this ID to change - For instance, a use case may require the transfer of ownership of the entity, but these cases are handled automatically on the server).
	*/TenantId *string `json:"tenantId,omitempty"`
}

func (p *ReclaimLicenseToken) MarshalJSON() ([]byte, error) {
	type ReclaimLicenseTokenProxy ReclaimLicenseToken

	// Step 1: Marshal known fields via proxy to accommodate fields with date format
	baseStruct := struct {
		*ReclaimLicenseTokenProxy
		ReclaimDate string `json:"reclaimDate,omitempty"`
	}{
		ReclaimLicenseTokenProxy: (*ReclaimLicenseTokenProxy)(p),
		ReclaimDate: func() string {
			if p.ReclaimDate != nil {
				return p.ReclaimDate.Format("2006-01-02")
			} else {
				return ""
			}
		}(),
	}

	known, err := json.Marshal(baseStruct)
	if err != nil {
		return nil, err
	}

	// Step 2: Convert known to map for merging
	var knownMap map[string]interface{}
	if err := json.Unmarshal(known, &knownMap); err != nil {
		return nil, err
	}
	delete(knownMap, "$unknownFields")

	// Step 3: Merge unknown fields
	for k, v := range p.UnknownFields_ {
		knownMap[k] = v
	}

	// Step 4: Marshal final merged map
	return json.Marshal(knownMap)
}

func (p *ReclaimLicenseToken) UnmarshalJSON(b []byte) error {

	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields and custom parsing
	type CustomReclaimLicenseToken struct {
		ObjectType_    *string                `json:"$objectType,omitempty"`
		Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
		UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
		ExtId          *string                `json:"extId,omitempty"`
		Key            *string                `json:"key,omitempty"`
		Links          []import2.ApiLink      `json:"links,omitempty"`
		Quantity       *int                   `json:"quantity,omitempty"`
		ReclaimDate    string                 `json:"reclaimDate,omitempty"`
		ReclaimToken   *string                `json:"reclaimToken,omitempty"`
		TenantId       *string                `json:"tenantId,omitempty"`
	}

	var knownFields CustomReclaimLicenseToken
	if err := json.Unmarshal(b, &knownFields); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewReclaimLicenseToken()

	// Handle custom date parsing

	if knownFields.ObjectType_ != nil {
		p.ObjectType_ = knownFields.ObjectType_
	}
	// Handle custom date parsing

	if knownFields.Reserved_ != nil {
		p.Reserved_ = knownFields.Reserved_
	}
	// Handle custom date parsing

	if knownFields.UnknownFields_ != nil {
		p.UnknownFields_ = knownFields.UnknownFields_
	}
	// Handle custom date parsing

	if knownFields.ExtId != nil {
		p.ExtId = knownFields.ExtId
	}
	// Handle custom date parsing

	if knownFields.Key != nil {
		p.Key = knownFields.Key
	}
	// Handle custom date parsing

	if knownFields.Links != nil {
		p.Links = knownFields.Links
	}
	// Handle custom date parsing

	if knownFields.Quantity != nil {
		p.Quantity = knownFields.Quantity
	}
	// Handle custom date parsing

	// Custom date parsing logic for Date field
	if knownFields.ReclaimDate != "" {
		parsedReclaimDate, err := time.Parse("2006-01-02", knownFields.ReclaimDate)
		if err != nil {
			return errors.New(fmt.Sprintf("Unable to unmarshal field ReclaimDate in struct ReclaimLicenseToken: %s", err))
		}
		p.ReclaimDate = &parsedReclaimDate
	}
	// Handle custom date parsing

	if knownFields.ReclaimToken != nil {
		p.ReclaimToken = knownFields.ReclaimToken
	}
	// Handle custom date parsing

	if knownFields.TenantId != nil {
		p.TenantId = knownFields.TenantId
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "extId")
	delete(allFields, "key")
	delete(allFields, "links")
	delete(allFields, "quantity")
	delete(allFields, "reclaimDate")
	delete(allFields, "reclaimToken")
	delete(allFields, "tenantId")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewReclaimLicenseToken() *ReclaimLicenseToken {
	p := new(ReclaimLicenseToken)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "licensing.v4.config.ReclaimLicenseToken"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

type ReclaimLicenseTokenProjection struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	/*
	  A globally unique identifier of an instance that is suitable for external consumption.
	*/ExtId *string `json:"extId,omitempty"`
	/*
	  Attribute for license key being reclaimed.
	*/Key *string `json:"key,omitempty"`
	/*
	  A HATEOAS style link for the response.  Each link contains a user-friendly name identifying the link and an address for retrieving the particular resource.
	*/Links []import2.ApiLink `json:"links,omitempty"`
	/*
	  Attribute for capturing reclaimed quantity.
	*/Quantity *int `json:"quantity,omitempty"`
	/*
	  Attribute for capturing reclaim token creation date.
	*/ReclaimDate *time.Time `json:"reclaimDate,omitempty"`
	/*
	  Attribute capturing reclaim token generated.
	*/ReclaimToken *string `json:"reclaimToken,omitempty"`
	/*
	  A globally unique identifier that represents the tenant that owns this entity. The system automatically assigns it, and it and is immutable from an API consumer perspective (some use cases may cause this ID to change - For instance, a use case may require the transfer of ownership of the entity, but these cases are handled automatically on the server).
	*/TenantId *string `json:"tenantId,omitempty"`
}

func (p *ReclaimLicenseTokenProjection) MarshalJSON() ([]byte, error) {
	type ReclaimLicenseTokenProjectionProxy ReclaimLicenseTokenProjection

	// Step 1: Marshal known fields via proxy to accommodate fields with date format
	baseStruct := struct {
		*ReclaimLicenseTokenProjectionProxy
		ReclaimDate string `json:"reclaimDate,omitempty"`
	}{
		ReclaimLicenseTokenProjectionProxy: (*ReclaimLicenseTokenProjectionProxy)(p),
		ReclaimDate: func() string {
			if p.ReclaimDate != nil {
				return p.ReclaimDate.Format("2006-01-02")
			} else {
				return ""
			}
		}(),
	}

	known, err := json.Marshal(baseStruct)
	if err != nil {
		return nil, err
	}

	// Step 2: Convert known to map for merging
	var knownMap map[string]interface{}
	if err := json.Unmarshal(known, &knownMap); err != nil {
		return nil, err
	}
	delete(knownMap, "$unknownFields")

	// Step 3: Merge unknown fields
	for k, v := range p.UnknownFields_ {
		knownMap[k] = v
	}

	// Step 4: Marshal final merged map
	return json.Marshal(knownMap)
}

func (p *ReclaimLicenseTokenProjection) UnmarshalJSON(b []byte) error {

	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields and custom parsing
	type CustomReclaimLicenseTokenProjection struct {
		ObjectType_    *string                `json:"$objectType,omitempty"`
		Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
		UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
		ExtId          *string                `json:"extId,omitempty"`
		Key            *string                `json:"key,omitempty"`
		Links          []import2.ApiLink      `json:"links,omitempty"`
		Quantity       *int                   `json:"quantity,omitempty"`
		ReclaimDate    string                 `json:"reclaimDate,omitempty"`
		ReclaimToken   *string                `json:"reclaimToken,omitempty"`
		TenantId       *string                `json:"tenantId,omitempty"`
	}

	var knownFields CustomReclaimLicenseTokenProjection
	if err := json.Unmarshal(b, &knownFields); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewReclaimLicenseTokenProjection()

	// Handle custom date parsing

	if knownFields.ObjectType_ != nil {
		p.ObjectType_ = knownFields.ObjectType_
	}
	// Handle custom date parsing

	if knownFields.Reserved_ != nil {
		p.Reserved_ = knownFields.Reserved_
	}
	// Handle custom date parsing

	if knownFields.UnknownFields_ != nil {
		p.UnknownFields_ = knownFields.UnknownFields_
	}
	// Handle custom date parsing

	if knownFields.ExtId != nil {
		p.ExtId = knownFields.ExtId
	}
	// Handle custom date parsing

	if knownFields.Key != nil {
		p.Key = knownFields.Key
	}
	// Handle custom date parsing

	if knownFields.Links != nil {
		p.Links = knownFields.Links
	}
	// Handle custom date parsing

	if knownFields.Quantity != nil {
		p.Quantity = knownFields.Quantity
	}
	// Handle custom date parsing

	// Custom date parsing logic for Date field
	if knownFields.ReclaimDate != "" {
		parsedReclaimDate, err := time.Parse("2006-01-02", knownFields.ReclaimDate)
		if err != nil {
			return errors.New(fmt.Sprintf("Unable to unmarshal field ReclaimDate in struct ReclaimLicenseTokenProjection: %s", err))
		}
		p.ReclaimDate = &parsedReclaimDate
	}
	// Handle custom date parsing

	if knownFields.ReclaimToken != nil {
		p.ReclaimToken = knownFields.ReclaimToken
	}
	// Handle custom date parsing

	if knownFields.TenantId != nil {
		p.TenantId = knownFields.TenantId
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "extId")
	delete(allFields, "key")
	delete(allFields, "links")
	delete(allFields, "quantity")
	delete(allFields, "reclaimDate")
	delete(allFields, "reclaimToken")
	delete(allFields, "tenantId")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewReclaimLicenseTokenProjection() *ReclaimLicenseTokenProjection {
	p := new(ReclaimLicenseTokenProjection)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "licensing.v4.config.ReclaimLicenseTokenProjection"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

/*
Defines the type of reclaim for the license key.
*/
type ReclaimType int

const (
	RECLAIMTYPE_UNKNOWN          ReclaimType = 0
	RECLAIMTYPE_REDACTED         ReclaimType = 1
	RECLAIMTYPE_FULL_QUANTITY    ReclaimType = 2
	RECLAIMTYPE_PARTIAL_QUANTITY ReclaimType = 3
)

// Returns the name of the enum given an ordinal number
//
// Deprecated: Please use GetName instead of name
func (e *ReclaimType) name(index int) string {
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"FULL_QUANTITY",
		"PARTIAL_QUANTITY",
	}
	if index < 0 || index >= len(names) {
		return "$UNKNOWN"
	}
	return names[index]
}

// Returns the name of the enum
func (e ReclaimType) GetName() string {
	index := int(e)
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"FULL_QUANTITY",
		"PARTIAL_QUANTITY",
	}
	if index < 0 || index >= len(names) {
		return "$UNKNOWN"
	}
	return names[index]
}

// Returns the enum type given a string value
func (e *ReclaimType) index(name string) ReclaimType {
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"FULL_QUANTITY",
		"PARTIAL_QUANTITY",
	}
	for idx := range names {
		if names[idx] == name {
			return ReclaimType(idx)
		}
	}
	return RECLAIMTYPE_UNKNOWN
}

func (e *ReclaimType) UnmarshalJSON(b []byte) error {
	var enumStr string
	if err := json.Unmarshal(b, &enumStr); err != nil {
		return errors.New(fmt.Sprintf("Unable to unmarshal for ReclaimType:%s", err))
	}
	*e = e.index(enumStr)
	return nil
}

func (e *ReclaimType) MarshalJSON() ([]byte, error) {
	b := bytes.NewBufferString(`"`)
	b.WriteString(e.name(int(*e)))
	b.WriteString(`"`)
	return b.Bytes(), nil
}

func (e ReclaimType) Ref() *ReclaimType {
	return &e
}

/*
Model for capturing recommendation response.
*/
type Recommendation struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	/*
	  Array containing recommendations for the cluster and its associated licenses.
	*/Details []RecommendationDetail `json:"details,omitempty"`
	/*
	  A globally unique identifier of an instance that is suitable for external consumption.
	*/ExtId *string `json:"extId,omitempty"`
	/*
	  A HATEOAS style link for the response.  Each link contains a user-friendly name identifying the link and an address for retrieving the particular resource.
	*/Links []import2.ApiLink `json:"links,omitempty"`
	/*
	  A globally unique identifier that represents the tenant that owns this entity. The system automatically assigns it, and it and is immutable from an API consumer perspective (some use cases may cause this ID to change - For instance, a use case may require the transfer of ownership of the entity, but these cases are handled automatically on the server).
	*/TenantId *string `json:"tenantId,omitempty"`
}

func (p *Recommendation) MarshalJSON() ([]byte, error) {
	// Create Alias to avoid infinite recursion
	type Alias Recommendation

	// Step 1: Marshal the known fields
	known, err := json.Marshal(Alias(*p))
	if err != nil {
		return nil, err
	}

	// Step 2: Convert known to map for merging
	var knownMap map[string]interface{}
	if err := json.Unmarshal(known, &knownMap); err != nil {
		return nil, err
	}
	delete(knownMap, "$unknownFields")

	// Step 3: Merge unknown fields
	for k, v := range p.UnknownFields_ {
		knownMap[k] = v
	}

	// Step 4: Marshal final merged map
	return json.Marshal(knownMap)
}

func (p *Recommendation) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias Recommendation
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewRecommendation()

	if known.ObjectType_ != nil {
		p.ObjectType_ = known.ObjectType_
	}
	if known.Reserved_ != nil {
		p.Reserved_ = known.Reserved_
	}
	if known.UnknownFields_ != nil {
		p.UnknownFields_ = known.UnknownFields_
	}
	if known.Details != nil {
		p.Details = known.Details
	}
	if known.ExtId != nil {
		p.ExtId = known.ExtId
	}
	if known.Links != nil {
		p.Links = known.Links
	}
	if known.TenantId != nil {
		p.TenantId = known.TenantId
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "details")
	delete(allFields, "extId")
	delete(allFields, "links")
	delete(allFields, "tenantId")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewRecommendation() *Recommendation {
	p := new(Recommendation)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "licensing.v4.config.Recommendation"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

/*
Model for capturing recommendation details for the cluster and its corresponding licenses.
*/
type RecommendationDetail struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	/*
	  Attribute for capturing comments regarding the recommendation like cluster over licensed and others.
	*/Comment *string `json:"comment,omitempty"`
	/*
	  Attribute for capturing the license expiration date.
	*/LicenseExpiryDate *time.Time `json:"licenseExpiryDate,omitempty"`
	/*
	  Attribute for capturing the license ID.
	*/LicenseId *string              `json:"licenseId,omitempty"`
	Operation   *OperationType       `json:"operation,omitempty"`
	Scope       *RecommendationScope `json:"scope,omitempty"`
}

func (p *RecommendationDetail) MarshalJSON() ([]byte, error) {
	type RecommendationDetailProxy RecommendationDetail

	// Step 1: Marshal known fields via proxy to accommodate fields with date format
	baseStruct := struct {
		*RecommendationDetailProxy
		LicenseExpiryDate string `json:"licenseExpiryDate,omitempty"`
	}{
		RecommendationDetailProxy: (*RecommendationDetailProxy)(p),
		LicenseExpiryDate: func() string {
			if p.LicenseExpiryDate != nil {
				return p.LicenseExpiryDate.Format("2006-01-02")
			} else {
				return ""
			}
		}(),
	}

	known, err := json.Marshal(baseStruct)
	if err != nil {
		return nil, err
	}

	// Step 2: Convert known to map for merging
	var knownMap map[string]interface{}
	if err := json.Unmarshal(known, &knownMap); err != nil {
		return nil, err
	}
	delete(knownMap, "$unknownFields")

	// Step 3: Merge unknown fields
	for k, v := range p.UnknownFields_ {
		knownMap[k] = v
	}

	// Step 4: Marshal final merged map
	return json.Marshal(knownMap)
}

func (p *RecommendationDetail) UnmarshalJSON(b []byte) error {

	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields and custom parsing
	type CustomRecommendationDetail struct {
		ObjectType_       *string                `json:"$objectType,omitempty"`
		Reserved_         map[string]interface{} `json:"$reserved,omitempty"`
		UnknownFields_    map[string]interface{} `json:"$unknownFields,omitempty"`
		Comment           *string                `json:"comment,omitempty"`
		LicenseExpiryDate string                 `json:"licenseExpiryDate,omitempty"`
		LicenseId         *string                `json:"licenseId,omitempty"`
		Operation         *OperationType         `json:"operation,omitempty"`
		Scope             *RecommendationScope   `json:"scope,omitempty"`
	}

	var knownFields CustomRecommendationDetail
	if err := json.Unmarshal(b, &knownFields); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewRecommendationDetail()

	// Handle custom date parsing

	if knownFields.ObjectType_ != nil {
		p.ObjectType_ = knownFields.ObjectType_
	}
	// Handle custom date parsing

	if knownFields.Reserved_ != nil {
		p.Reserved_ = knownFields.Reserved_
	}
	// Handle custom date parsing

	if knownFields.UnknownFields_ != nil {
		p.UnknownFields_ = knownFields.UnknownFields_
	}
	// Handle custom date parsing

	if knownFields.Comment != nil {
		p.Comment = knownFields.Comment
	}
	// Handle custom date parsing

	// Custom date parsing logic for Date field
	if knownFields.LicenseExpiryDate != "" {
		parsedLicenseExpiryDate, err := time.Parse("2006-01-02", knownFields.LicenseExpiryDate)
		if err != nil {
			return errors.New(fmt.Sprintf("Unable to unmarshal field LicenseExpiryDate in struct RecommendationDetail: %s", err))
		}
		p.LicenseExpiryDate = &parsedLicenseExpiryDate
	}
	// Handle custom date parsing

	if knownFields.LicenseId != nil {
		p.LicenseId = knownFields.LicenseId
	}
	// Handle custom date parsing

	if knownFields.Operation != nil {
		p.Operation = knownFields.Operation
	}
	// Handle custom date parsing

	if knownFields.Scope != nil {
		p.Scope = knownFields.Scope
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "comment")
	delete(allFields, "licenseExpiryDate")
	delete(allFields, "licenseId")
	delete(allFields, "operation")
	delete(allFields, "scope")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewRecommendationDetail() *RecommendationDetail {
	p := new(RecommendationDetail)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "licensing.v4.config.RecommendationDetail"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

/*
Possible values are LICENSE and CLUSTER.
*/
type RecommendationScope int

const (
	RECOMMENDATIONSCOPE_UNKNOWN  RecommendationScope = 0
	RECOMMENDATIONSCOPE_REDACTED RecommendationScope = 1
	RECOMMENDATIONSCOPE_LICENSE  RecommendationScope = 2
	RECOMMENDATIONSCOPE_CLUSTER  RecommendationScope = 3
)

// Returns the name of the enum given an ordinal number
//
// Deprecated: Please use GetName instead of name
func (e *RecommendationScope) name(index int) string {
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"LICENSE",
		"CLUSTER",
	}
	if index < 0 || index >= len(names) {
		return "$UNKNOWN"
	}
	return names[index]
}

// Returns the name of the enum
func (e RecommendationScope) GetName() string {
	index := int(e)
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"LICENSE",
		"CLUSTER",
	}
	if index < 0 || index >= len(names) {
		return "$UNKNOWN"
	}
	return names[index]
}

// Returns the enum type given a string value
func (e *RecommendationScope) index(name string) RecommendationScope {
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"LICENSE",
		"CLUSTER",
	}
	for idx := range names {
		if names[idx] == name {
			return RecommendationScope(idx)
		}
	}
	return RECOMMENDATIONSCOPE_UNKNOWN
}

func (e *RecommendationScope) UnmarshalJSON(b []byte) error {
	var enumStr string
	if err := json.Unmarshal(b, &enumStr); err != nil {
		return errors.New(fmt.Sprintf("Unable to unmarshal for RecommendationScope:%s", err))
	}
	*e = e.index(enumStr)
	return nil
}

func (e *RecommendationScope) MarshalJSON() ([]byte, error) {
	b := bytes.NewBufferString(`"`)
	b.WriteString(e.name(int(*e)))
	b.WriteString(`"`)
	return b.Bytes(), nil
}

func (e RecommendationScope) Ref() *RecommendationScope {
	return &e
}

/*
Possible values are PC and ALL.
*/
type ResetScope int

const (
	RESETSCOPE_UNKNOWN  ResetScope = 0
	RESETSCOPE_REDACTED ResetScope = 1
	RESETSCOPE_PC       ResetScope = 2
	RESETSCOPE_ALL      ResetScope = 3
)

// Returns the name of the enum given an ordinal number
//
// Deprecated: Please use GetName instead of name
func (e *ResetScope) name(index int) string {
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"PC",
		"ALL",
	}
	if index < 0 || index >= len(names) {
		return "$UNKNOWN"
	}
	return names[index]
}

// Returns the name of the enum
func (e ResetScope) GetName() string {
	index := int(e)
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"PC",
		"ALL",
	}
	if index < 0 || index >= len(names) {
		return "$UNKNOWN"
	}
	return names[index]
}

// Returns the enum type given a string value
func (e *ResetScope) index(name string) ResetScope {
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"PC",
		"ALL",
	}
	for idx := range names {
		if names[idx] == name {
			return ResetScope(idx)
		}
	}
	return RESETSCOPE_UNKNOWN
}

func (e *ResetScope) UnmarshalJSON(b []byte) error {
	var enumStr string
	if err := json.Unmarshal(b, &enumStr); err != nil {
		return errors.New(fmt.Sprintf("Unable to unmarshal for ResetScope:%s", err))
	}
	*e = e.index(enumStr)
	return nil
}

func (e *ResetScope) MarshalJSON() ([]byte, error) {
	b := bytes.NewBufferString(`"`)
	b.WriteString(e.name(int(*e)))
	b.WriteString(`"`)
	return b.Bytes(), nil
}

func (e ResetScope) Ref() *ResetScope {
	return &e
}

/*
Possible values of scope are PC, PE & PC_PE.
*/
type Scope int

const (
	SCOPE_UNKNOWN  Scope = 0
	SCOPE_REDACTED Scope = 1
	SCOPE_PC       Scope = 2
	SCOPE_PE       Scope = 3
	SCOPE_PC_PE    Scope = 4
)

// Returns the name of the enum given an ordinal number
//
// Deprecated: Please use GetName instead of name
func (e *Scope) name(index int) string {
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"PC",
		"PE",
		"PC_PE",
	}
	if index < 0 || index >= len(names) {
		return "$UNKNOWN"
	}
	return names[index]
}

// Returns the name of the enum
func (e Scope) GetName() string {
	index := int(e)
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"PC",
		"PE",
		"PC_PE",
	}
	if index < 0 || index >= len(names) {
		return "$UNKNOWN"
	}
	return names[index]
}

// Returns the enum type given a string value
func (e *Scope) index(name string) Scope {
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"PC",
		"PE",
		"PC_PE",
	}
	for idx := range names {
		if names[idx] == name {
			return Scope(idx)
		}
	}
	return SCOPE_UNKNOWN
}

func (e *Scope) UnmarshalJSON(b []byte) error {
	var enumStr string
	if err := json.Unmarshal(b, &enumStr); err != nil {
		return errors.New(fmt.Sprintf("Unable to unmarshal for Scope:%s", err))
	}
	*e = e.index(enumStr)
	return nil
}

func (e *Scope) MarshalJSON() ([]byte, error) {
	b := bytes.NewBufferString(`"`)
	b.WriteString(e.name(int(*e)))
	b.WriteString(`"`)
	return b.Bytes(), nil
}

func (e Scope) Ref() *Scope {
	return &e
}

/*
Model for capturing Service details.
*/
type Service struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	/*
	  Attribute for capturing the list of enforcement actions corresponding to this service.
	*/EnforcementActions []EnforcementActions `json:"enforcementActions,omitempty"`
	EnforcementLevel     *EnforcementLevel    `json:"enforcementLevel,omitempty"`
	/*
	  Attribute for capturing the whether the service is compliant.
	*/IsCompliant *bool        `json:"isCompliant,omitempty"`
	LicenseType   *LicenseType `json:"licenseType,omitempty"`
	Name          *ProductName `json:"name,omitempty"`
	/*
	  Attribute for capturing the list of violations corresponding to this service.
	*/Violations []ServiceViolation `json:"violations,omitempty"`
}

func (p *Service) MarshalJSON() ([]byte, error) {
	// Create Alias to avoid infinite recursion
	type Alias Service

	// Step 1: Marshal the known fields
	known, err := json.Marshal(Alias(*p))
	if err != nil {
		return nil, err
	}

	// Step 2: Convert known to map for merging
	var knownMap map[string]interface{}
	if err := json.Unmarshal(known, &knownMap); err != nil {
		return nil, err
	}
	delete(knownMap, "$unknownFields")

	// Step 3: Merge unknown fields
	for k, v := range p.UnknownFields_ {
		knownMap[k] = v
	}

	// Step 4: Marshal final merged map
	return json.Marshal(knownMap)
}

func (p *Service) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias Service
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewService()

	if known.ObjectType_ != nil {
		p.ObjectType_ = known.ObjectType_
	}
	if known.Reserved_ != nil {
		p.Reserved_ = known.Reserved_
	}
	if known.UnknownFields_ != nil {
		p.UnknownFields_ = known.UnknownFields_
	}
	if known.EnforcementActions != nil {
		p.EnforcementActions = known.EnforcementActions
	}
	if known.EnforcementLevel != nil {
		p.EnforcementLevel = known.EnforcementLevel
	}
	if known.IsCompliant != nil {
		p.IsCompliant = known.IsCompliant
	}
	if known.LicenseType != nil {
		p.LicenseType = known.LicenseType
	}
	if known.Name != nil {
		p.Name = known.Name
	}
	if known.Violations != nil {
		p.Violations = known.Violations
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "enforcementActions")
	delete(allFields, "enforcementLevel")
	delete(allFields, "isCompliant")
	delete(allFields, "licenseType")
	delete(allFields, "name")
	delete(allFields, "violations")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewService() *Service {
	p := new(Service)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "licensing.v4.config.Service"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

type ServiceProjection struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	/*
	  Attribute for capturing the list of enforcement actions corresponding to this service.
	*/EnforcementActions []EnforcementActions `json:"enforcementActions,omitempty"`
	EnforcementLevel     *EnforcementLevel    `json:"enforcementLevel,omitempty"`
	/*
	  Attribute for capturing the whether the service is compliant.
	*/IsCompliant *bool        `json:"isCompliant,omitempty"`
	LicenseType   *LicenseType `json:"licenseType,omitempty"`
	Name          *ProductName `json:"name,omitempty"`
	/*
	  Attribute for capturing the list of violations corresponding to this service.
	*/Violations []ServiceViolation `json:"violations,omitempty"`
}

func (p *ServiceProjection) MarshalJSON() ([]byte, error) {
	// Create Alias to avoid infinite recursion
	type Alias ServiceProjection

	// Step 1: Marshal the known fields
	known, err := json.Marshal(Alias(*p))
	if err != nil {
		return nil, err
	}

	// Step 2: Convert known to map for merging
	var knownMap map[string]interface{}
	if err := json.Unmarshal(known, &knownMap); err != nil {
		return nil, err
	}
	delete(knownMap, "$unknownFields")

	// Step 3: Merge unknown fields
	for k, v := range p.UnknownFields_ {
		knownMap[k] = v
	}

	// Step 4: Marshal final merged map
	return json.Marshal(knownMap)
}

func (p *ServiceProjection) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias ServiceProjection
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewServiceProjection()

	if known.ObjectType_ != nil {
		p.ObjectType_ = known.ObjectType_
	}
	if known.Reserved_ != nil {
		p.Reserved_ = known.Reserved_
	}
	if known.UnknownFields_ != nil {
		p.UnknownFields_ = known.UnknownFields_
	}
	if known.EnforcementActions != nil {
		p.EnforcementActions = known.EnforcementActions
	}
	if known.EnforcementLevel != nil {
		p.EnforcementLevel = known.EnforcementLevel
	}
	if known.IsCompliant != nil {
		p.IsCompliant = known.IsCompliant
	}
	if known.LicenseType != nil {
		p.LicenseType = known.LicenseType
	}
	if known.Name != nil {
		p.Name = known.Name
	}
	if known.Violations != nil {
		p.Violations = known.Violations
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "enforcementActions")
	delete(allFields, "enforcementLevel")
	delete(allFields, "isCompliant")
	delete(allFields, "licenseType")
	delete(allFields, "name")
	delete(allFields, "violations")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewServiceProjection() *ServiceProjection {
	p := new(ServiceProjection)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "licensing.v4.config.ServiceProjection"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

/*
Model for capturing Violation details for compliance.
*/
type ServiceViolation struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	/*
	  Attribute for capturing the start date of violation.
	*/StartDate *time.Time            `json:"startDate,omitempty"`
	Type        *ServiceViolationType `json:"type,omitempty"`
}

func (p *ServiceViolation) MarshalJSON() ([]byte, error) {
	type ServiceViolationProxy ServiceViolation

	// Step 1: Marshal known fields via proxy to accommodate fields with date format
	baseStruct := struct {
		*ServiceViolationProxy
		StartDate string `json:"startDate,omitempty"`
	}{
		ServiceViolationProxy: (*ServiceViolationProxy)(p),
		StartDate: func() string {
			if p.StartDate != nil {
				return p.StartDate.Format("2006-01-02")
			} else {
				return ""
			}
		}(),
	}

	known, err := json.Marshal(baseStruct)
	if err != nil {
		return nil, err
	}

	// Step 2: Convert known to map for merging
	var knownMap map[string]interface{}
	if err := json.Unmarshal(known, &knownMap); err != nil {
		return nil, err
	}
	delete(knownMap, "$unknownFields")

	// Step 3: Merge unknown fields
	for k, v := range p.UnknownFields_ {
		knownMap[k] = v
	}

	// Step 4: Marshal final merged map
	return json.Marshal(knownMap)
}

func (p *ServiceViolation) UnmarshalJSON(b []byte) error {

	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields and custom parsing
	type CustomServiceViolation struct {
		ObjectType_    *string                `json:"$objectType,omitempty"`
		Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
		UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
		StartDate      string                 `json:"startDate,omitempty"`
		Type           *ServiceViolationType  `json:"type,omitempty"`
	}

	var knownFields CustomServiceViolation
	if err := json.Unmarshal(b, &knownFields); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewServiceViolation()

	// Handle custom date parsing

	if knownFields.ObjectType_ != nil {
		p.ObjectType_ = knownFields.ObjectType_
	}
	// Handle custom date parsing

	if knownFields.Reserved_ != nil {
		p.Reserved_ = knownFields.Reserved_
	}
	// Handle custom date parsing

	if knownFields.UnknownFields_ != nil {
		p.UnknownFields_ = knownFields.UnknownFields_
	}
	// Handle custom date parsing

	// Custom date parsing logic for Date field
	if knownFields.StartDate != "" {
		parsedStartDate, err := time.Parse("2006-01-02", knownFields.StartDate)
		if err != nil {
			return errors.New(fmt.Sprintf("Unable to unmarshal field StartDate in struct ServiceViolation: %s", err))
		}
		p.StartDate = &parsedStartDate
	}
	// Handle custom date parsing

	if knownFields.Type != nil {
		p.Type = knownFields.Type
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "startDate")
	delete(allFields, "type")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewServiceViolation() *ServiceViolation {
	p := new(ServiceViolation)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "licensing.v4.config.ServiceViolation"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

/*
Possible values are LICENSE-EXPIRED, FEATURE-VIOLATION, CAPACITY-VIOLATION, and UNLICENSED-CLUSTER.
*/
type ServiceViolationType int

const (
	SERVICEVIOLATIONTYPE_UNKNOWN            ServiceViolationType = 0
	SERVICEVIOLATIONTYPE_REDACTED           ServiceViolationType = 1
	SERVICEVIOLATIONTYPE_LICENSE_EXPIRED    ServiceViolationType = 2
	SERVICEVIOLATIONTYPE_FEATURE_VIOLATION  ServiceViolationType = 3
	SERVICEVIOLATIONTYPE_CAPACITY_VIOLATION ServiceViolationType = 4
	SERVICEVIOLATIONTYPE_UNLICENSED_CLUSTER ServiceViolationType = 5
)

// Returns the name of the enum given an ordinal number
//
// Deprecated: Please use GetName instead of name
func (e *ServiceViolationType) name(index int) string {
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"LICENSE_EXPIRED",
		"FEATURE_VIOLATION",
		"CAPACITY_VIOLATION",
		"UNLICENSED_CLUSTER",
	}
	if index < 0 || index >= len(names) {
		return "$UNKNOWN"
	}
	return names[index]
}

// Returns the name of the enum
func (e ServiceViolationType) GetName() string {
	index := int(e)
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"LICENSE_EXPIRED",
		"FEATURE_VIOLATION",
		"CAPACITY_VIOLATION",
		"UNLICENSED_CLUSTER",
	}
	if index < 0 || index >= len(names) {
		return "$UNKNOWN"
	}
	return names[index]
}

// Returns the enum type given a string value
func (e *ServiceViolationType) index(name string) ServiceViolationType {
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"LICENSE_EXPIRED",
		"FEATURE_VIOLATION",
		"CAPACITY_VIOLATION",
		"UNLICENSED_CLUSTER",
	}
	for idx := range names {
		if names[idx] == name {
			return ServiceViolationType(idx)
		}
	}
	return SERVICEVIOLATIONTYPE_UNKNOWN
}

func (e *ServiceViolationType) UnmarshalJSON(b []byte) error {
	var enumStr string
	if err := json.Unmarshal(b, &enumStr); err != nil {
		return errors.New(fmt.Sprintf("Unable to unmarshal for ServiceViolationType:%s", err))
	}
	*e = e.index(enumStr)
	return nil
}

func (e *ServiceViolationType) MarshalJSON() ([]byte, error) {
	b := bytes.NewBufferString(`"`)
	b.WriteString(e.name(int(*e)))
	b.WriteString(`"`)
	return b.Bytes(), nil
}

func (e ServiceViolationType) Ref() *ServiceViolationType {
	return &e
}

/*
Response object containing setting details.
*/
type Setting struct {
	ObjectType_       *string                `json:"$objectType,omitempty"`
	Reserved_         map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_    map[string]interface{} `json:"$unknownFields,omitempty"`
	EnforcementPolicy *EnforcementPolicy     `json:"enforcementPolicy,omitempty"`
	/*
	  A globally unique identifier of an instance that is suitable for external consumption.
	*/ExtId *string `json:"extId,omitempty"`
	/*
	  True value indicates that user is allowed to use non compliant features.
	*/HasNonCompliantFeatures *bool `json:"hasNonCompliantFeatures,omitempty"`
	/*
	  Indicates whether ultimate trial is active or not.
	*/HasUltimateTrialEnded *bool `json:"hasUltimateTrialEnded,omitempty"`
	/*
	  Used to enable and disable NCC license checks.
	*/IsLicenseCheckDisabled *bool `json:"isLicenseCheckDisabled,omitempty"`
	/*
	  True value indicates cluster UUID represents Prism Central otherwise Prism Element.
	*/IsMulticluster *bool `json:"isMulticluster,omitempty"`
	/*
	  True value indicates that cluster summary file is downloaded but license summary file is not uplaoded.
	*/IsStandby  *bool         `json:"isStandby,omitempty"`
	LicenseClass *LicenseClass `json:"licenseClass,omitempty"`
	/*
	  License key applied to dark site clusters.
	*/LicenseKey *string `json:"licenseKey,omitempty"`
	/*
	  A HATEOAS style link for the response.  Each link contains a user-friendly name identifying the link and an address for retrieving the particular resource.
	*/Links        []import2.ApiLink `json:"links,omitempty"`
	LogicalVersion *LogicalVersion   `json:"logicalVersion,omitempty"`
	PostPaidConfig *PostPaidConfig   `json:"postPaidConfig,omitempty"`
	/*
	  A globally unique identifier that represents the tenant that owns this entity. The system automatically assigns it, and it and is immutable from an API consumer perspective (some use cases may cause this ID to change - For instance, a use case may require the transfer of ownership of the entity, but these cases are handled automatically on the server).
	*/TenantId *string `json:"tenantId,omitempty"`
}

func (p *Setting) MarshalJSON() ([]byte, error) {
	// Create Alias to avoid infinite recursion
	type Alias Setting

	// Step 1: Marshal the known fields
	known, err := json.Marshal(Alias(*p))
	if err != nil {
		return nil, err
	}

	// Step 2: Convert known to map for merging
	var knownMap map[string]interface{}
	if err := json.Unmarshal(known, &knownMap); err != nil {
		return nil, err
	}
	delete(knownMap, "$unknownFields")

	// Step 3: Merge unknown fields
	for k, v := range p.UnknownFields_ {
		knownMap[k] = v
	}

	// Step 4: Marshal final merged map
	return json.Marshal(knownMap)
}

func (p *Setting) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias Setting
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewSetting()

	if known.ObjectType_ != nil {
		p.ObjectType_ = known.ObjectType_
	}
	if known.Reserved_ != nil {
		p.Reserved_ = known.Reserved_
	}
	if known.UnknownFields_ != nil {
		p.UnknownFields_ = known.UnknownFields_
	}
	if known.EnforcementPolicy != nil {
		p.EnforcementPolicy = known.EnforcementPolicy
	}
	if known.ExtId != nil {
		p.ExtId = known.ExtId
	}
	if known.HasNonCompliantFeatures != nil {
		p.HasNonCompliantFeatures = known.HasNonCompliantFeatures
	}
	if known.HasUltimateTrialEnded != nil {
		p.HasUltimateTrialEnded = known.HasUltimateTrialEnded
	}
	if known.IsLicenseCheckDisabled != nil {
		p.IsLicenseCheckDisabled = known.IsLicenseCheckDisabled
	}
	if known.IsMulticluster != nil {
		p.IsMulticluster = known.IsMulticluster
	}
	if known.IsStandby != nil {
		p.IsStandby = known.IsStandby
	}
	if known.LicenseClass != nil {
		p.LicenseClass = known.LicenseClass
	}
	if known.LicenseKey != nil {
		p.LicenseKey = known.LicenseKey
	}
	if known.Links != nil {
		p.Links = known.Links
	}
	if known.LogicalVersion != nil {
		p.LogicalVersion = known.LogicalVersion
	}
	if known.PostPaidConfig != nil {
		p.PostPaidConfig = known.PostPaidConfig
	}
	if known.TenantId != nil {
		p.TenantId = known.TenantId
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "enforcementPolicy")
	delete(allFields, "extId")
	delete(allFields, "hasNonCompliantFeatures")
	delete(allFields, "hasUltimateTrialEnded")
	delete(allFields, "isLicenseCheckDisabled")
	delete(allFields, "isMulticluster")
	delete(allFields, "isStandby")
	delete(allFields, "licenseClass")
	delete(allFields, "licenseKey")
	delete(allFields, "links")
	delete(allFields, "logicalVersion")
	delete(allFields, "postPaidConfig")
	delete(allFields, "tenantId")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewSetting() *Setting {
	p := new(Setting)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "licensing.v4.config.Setting"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	p.HasNonCompliantFeatures = new(bool)
	*p.HasNonCompliantFeatures = false
	p.IsLicenseCheckDisabled = new(bool)
	*p.IsLicenseCheckDisabled = false

	return p
}

/*
Possible values are REGISTERED and UNREGISTERED.
*/
type Status int

const (
	STATUS_UNKNOWN      Status = 0
	STATUS_REDACTED     Status = 1
	STATUS_REGISTERED   Status = 2
	STATUS_UNREGISTERED Status = 3
)

// Returns the name of the enum given an ordinal number
//
// Deprecated: Please use GetName instead of name
func (e *Status) name(index int) string {
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"REGISTERED",
		"UNREGISTERED",
	}
	if index < 0 || index >= len(names) {
		return "$UNKNOWN"
	}
	return names[index]
}

// Returns the name of the enum
func (e Status) GetName() string {
	index := int(e)
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"REGISTERED",
		"UNREGISTERED",
	}
	if index < 0 || index >= len(names) {
		return "$UNKNOWN"
	}
	return names[index]
}

// Returns the enum type given a string value
func (e *Status) index(name string) Status {
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"REGISTERED",
		"UNREGISTERED",
	}
	for idx := range names {
		if names[idx] == name {
			return Status(idx)
		}
	}
	return STATUS_UNKNOWN
}

func (e *Status) UnmarshalJSON(b []byte) error {
	var enumStr string
	if err := json.Unmarshal(b, &enumStr); err != nil {
		return errors.New(fmt.Sprintf("Unable to unmarshal for Status:%s", err))
	}
	*e = e.index(enumStr)
	return nil
}

func (e *Status) MarshalJSON() ([]byte, error) {
	b := bytes.NewBufferString(`"`)
	b.WriteString(e.name(int(*e)))
	b.WriteString(`"`)
	return b.Bytes(), nil
}

func (e Status) Ref() *Status {
	return &e
}

/*
Possible values are ADDON, UNLIMITED_CAPACITY.
*/
type SubCategory int

const (
	SUBCATEGORY_UNKNOWN            SubCategory = 0
	SUBCATEGORY_REDACTED           SubCategory = 1
	SUBCATEGORY_ADDON              SubCategory = 2
	SUBCATEGORY_UNLIMITED_CAPACITY SubCategory = 3
)

// Returns the name of the enum given an ordinal number
//
// Deprecated: Please use GetName instead of name
func (e *SubCategory) name(index int) string {
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"ADDON",
		"UNLIMITED_CAPACITY",
	}
	if index < 0 || index >= len(names) {
		return "$UNKNOWN"
	}
	return names[index]
}

// Returns the name of the enum
func (e SubCategory) GetName() string {
	index := int(e)
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"ADDON",
		"UNLIMITED_CAPACITY",
	}
	if index < 0 || index >= len(names) {
		return "$UNKNOWN"
	}
	return names[index]
}

// Returns the enum type given a string value
func (e *SubCategory) index(name string) SubCategory {
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"ADDON",
		"UNLIMITED_CAPACITY",
	}
	for idx := range names {
		if names[idx] == name {
			return SubCategory(idx)
		}
	}
	return SUBCATEGORY_UNKNOWN
}

func (e *SubCategory) UnmarshalJSON(b []byte) error {
	var enumStr string
	if err := json.Unmarshal(b, &enumStr); err != nil {
		return errors.New(fmt.Sprintf("Unable to unmarshal for SubCategory:%s", err))
	}
	*e = e.index(enumStr)
	return nil
}

func (e *SubCategory) MarshalJSON() ([]byte, error) {
	b := bytes.NewBufferString(`"`)
	b.WriteString(e.name(int(*e)))
	b.WriteString(`"`)
	return b.Bytes(), nil
}

func (e SubCategory) Ref() *SubCategory {
	return &e
}

/*
REST response for all response codes in API path /licensing/v4.4/config/$actions/sync-license-state Post operation
*/
type SyncLicenseStateApiResponse struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	/*

	 */DataItemDiscriminator_ *string                               `json:"$dataItemDiscriminator,omitempty"`
	Data                      *OneOfSyncLicenseStateApiResponseData `json:"data,omitempty"`
	Metadata                  *import2.ApiResponseMetadata          `json:"metadata,omitempty"`
}

func (p *SyncLicenseStateApiResponse) MarshalJSON() ([]byte, error) {
	// Create Alias to avoid infinite recursion
	type Alias SyncLicenseStateApiResponse

	// Step 1: Marshal the known fields
	known, err := json.Marshal(Alias(*p))
	if err != nil {
		return nil, err
	}

	// Step 2: Convert known to map for merging
	var knownMap map[string]interface{}
	if err := json.Unmarshal(known, &knownMap); err != nil {
		return nil, err
	}
	delete(knownMap, "$unknownFields")

	// Step 3: Merge unknown fields
	for k, v := range p.UnknownFields_ {
		knownMap[k] = v
	}

	// Step 4: Marshal final merged map
	return json.Marshal(knownMap)
}

func (p *SyncLicenseStateApiResponse) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias SyncLicenseStateApiResponse
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewSyncLicenseStateApiResponse()

	if known.ObjectType_ != nil {
		p.ObjectType_ = known.ObjectType_
	}
	if known.Reserved_ != nil {
		p.Reserved_ = known.Reserved_
	}
	if known.UnknownFields_ != nil {
		p.UnknownFields_ = known.UnknownFields_
	}
	if known.DataItemDiscriminator_ != nil {
		p.DataItemDiscriminator_ = known.DataItemDiscriminator_
	}
	if known.Data != nil {
		p.Data = known.Data
	}
	if known.Metadata != nil {
		p.Metadata = known.Metadata
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "$dataItemDiscriminator")
	delete(allFields, "data")
	delete(allFields, "metadata")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewSyncLicenseStateApiResponse() *SyncLicenseStateApiResponse {
	p := new(SyncLicenseStateApiResponse)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "licensing.v4.config.SyncLicenseStateApiResponse"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

func (p *SyncLicenseStateApiResponse) GetData() interface{} {
	if nil == p.Data {
		return nil
	}
	return p.Data.GetValue()
}

func (p *SyncLicenseStateApiResponse) SetData(v interface{}) error {
	if nil == p.Data {
		p.Data = NewOneOfSyncLicenseStateApiResponseData()
	}
	e := p.Data.SetValue(v)
	if nil == e {
		if nil == p.DataItemDiscriminator_ {
			p.DataItemDiscriminator_ = new(string)
		}
		*p.DataItemDiscriminator_ = *p.Data.Discriminator
	}
	return e
}

/*
Possible values are UPLOAD_CLUSTER_SUMMARY, APPLY_LICENSE_SUMMARY, REBALANCE, RECLAIM and others.
*/
type SyncOperationType int

const (
	SYNCOPERATIONTYPE_UNKNOWN                             SyncOperationType = 0
	SYNCOPERATIONTYPE_REDACTED                            SyncOperationType = 1
	SYNCOPERATIONTYPE_UPLOAD_CLUSTER_SUMMARY              SyncOperationType = 2
	SYNCOPERATIONTYPE_APPLY_LICENSE_SUMMARY               SyncOperationType = 3
	SYNCOPERATIONTYPE_RECLAIM                             SyncOperationType = 4
	SYNCOPERATIONTYPE_RENEW                               SyncOperationType = 5
	SYNCOPERATIONTYPE_REBALANCE                           SyncOperationType = 6
	SYNCOPERATIONTYPE_UPDATE_METADATA                     SyncOperationType = 7
	SYNCOPERATIONTYPE_RECLAIM_FOR_DESTROYED_CLUSTER       SyncOperationType = 8
	SYNCOPERATIONTYPE_APPLY_LICENSE_SUMMARY_WITH_METADATA SyncOperationType = 9
)

// Returns the name of the enum given an ordinal number
//
// Deprecated: Please use GetName instead of name
func (e *SyncOperationType) name(index int) string {
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"UPLOAD_CLUSTER_SUMMARY",
		"APPLY_LICENSE_SUMMARY",
		"RECLAIM",
		"RENEW",
		"REBALANCE",
		"UPDATE_METADATA",
		"RECLAIM_FOR_DESTROYED_CLUSTER",
		"APPLY_LICENSE_SUMMARY_WITH_METADATA",
	}
	if index < 0 || index >= len(names) {
		return "$UNKNOWN"
	}
	return names[index]
}

// Returns the name of the enum
func (e SyncOperationType) GetName() string {
	index := int(e)
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"UPLOAD_CLUSTER_SUMMARY",
		"APPLY_LICENSE_SUMMARY",
		"RECLAIM",
		"RENEW",
		"REBALANCE",
		"UPDATE_METADATA",
		"RECLAIM_FOR_DESTROYED_CLUSTER",
		"APPLY_LICENSE_SUMMARY_WITH_METADATA",
	}
	if index < 0 || index >= len(names) {
		return "$UNKNOWN"
	}
	return names[index]
}

// Returns the enum type given a string value
func (e *SyncOperationType) index(name string) SyncOperationType {
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"UPLOAD_CLUSTER_SUMMARY",
		"APPLY_LICENSE_SUMMARY",
		"RECLAIM",
		"RENEW",
		"REBALANCE",
		"UPDATE_METADATA",
		"RECLAIM_FOR_DESTROYED_CLUSTER",
		"APPLY_LICENSE_SUMMARY_WITH_METADATA",
	}
	for idx := range names {
		if names[idx] == name {
			return SyncOperationType(idx)
		}
	}
	return SYNCOPERATIONTYPE_UNKNOWN
}

func (e *SyncOperationType) UnmarshalJSON(b []byte) error {
	var enumStr string
	if err := json.Unmarshal(b, &enumStr); err != nil {
		return errors.New(fmt.Sprintf("Unable to unmarshal for SyncOperationType:%s", err))
	}
	*e = e.index(enumStr)
	return nil
}

func (e *SyncOperationType) MarshalJSON() ([]byte, error) {
	b := bytes.NewBufferString(`"`)
	b.WriteString(e.name(int(*e)))
	b.WriteString(`"`)
	return b.Bytes(), nil
}

func (e SyncOperationType) Ref() *SyncOperationType {
	return &e
}

/*
Model containing trial information
*/
type Trial struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	Category       *TrialCategory         `json:"category,omitempty"`
	/*
	  End date of the trial.
	*/EndDate *time.Time `json:"endDate,omitempty"`
	/*
	  A globally unique identifier of an instance that is suitable for external consumption.
	*/ExtId *string `json:"extId,omitempty"`
	/*
	  A HATEOAS style link for the response.  Each link contains a user-friendly name identifying the link and an address for retrieving the particular resource.
	*/Links []import2.ApiLink `json:"links,omitempty"`
	/*
	  Start date of the trial.
	*/StartDate *time.Time   `json:"startDate,omitempty"`
	Status      *TrialStatus `json:"status,omitempty"`
	/*
	  A globally unique identifier that represents the tenant that owns this entity. The system automatically assigns it, and it and is immutable from an API consumer perspective (some use cases may cause this ID to change - For instance, a use case may require the transfer of ownership of the entity, but these cases are handled automatically on the server).
	*/TenantId *string `json:"tenantId,omitempty"`
	// (Required)
	Type *TrialType `json:"type"`
}

func (p *Trial) MarshalJSON() ([]byte, error) {
	type TrialProxy Trial

	// Step 1: Marshal known fields via proxy to enforce required fields
	baseStruct := struct {
		*TrialProxy
		Type      *TrialType `json:"type,omitempty"`
		EndDate   string     `json:"endDate,omitempty"`
		StartDate string     `json:"startDate,omitempty"`
	}{
		TrialProxy: (*TrialProxy)(p),
		Type:       p.Type,
		EndDate: func() string {
			if p.EndDate != nil {
				return p.EndDate.Format("2006-01-02")
			} else {
				return ""
			}
		}(),
		StartDate: func() string {
			if p.StartDate != nil {
				return p.StartDate.Format("2006-01-02")
			} else {
				return ""
			}
		}(),
	}

	known, err := json.Marshal(baseStruct)
	if err != nil {
		return nil, err
	}

	// Step 2: Convert known to map for merging
	var knownMap map[string]interface{}
	if err := json.Unmarshal(known, &knownMap); err != nil {
		return nil, err
	}
	delete(knownMap, "$unknownFields")

	// Step 3: Merge unknown fields
	for k, v := range p.UnknownFields_ {
		knownMap[k] = v
	}

	// Step 4: Marshal final merged map
	return json.Marshal(knownMap)
}

func (p *Trial) UnmarshalJSON(b []byte) error {

	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields and custom parsing
	type CustomTrial struct {
		ObjectType_    *string                `json:"$objectType,omitempty"`
		Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
		UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
		Category       *TrialCategory         `json:"category,omitempty"`
		EndDate        string                 `json:"endDate,omitempty"`
		ExtId          *string                `json:"extId,omitempty"`
		Links          []import2.ApiLink      `json:"links,omitempty"`
		StartDate      string                 `json:"startDate,omitempty"`
		Status         *TrialStatus           `json:"status,omitempty"`
		TenantId       *string                `json:"tenantId,omitempty"`
		Type           *TrialType             `json:"type"`
	}

	var knownFields CustomTrial
	if err := json.Unmarshal(b, &knownFields); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewTrial()

	// Handle custom date parsing

	if knownFields.ObjectType_ != nil {
		p.ObjectType_ = knownFields.ObjectType_
	}
	// Handle custom date parsing

	if knownFields.Reserved_ != nil {
		p.Reserved_ = knownFields.Reserved_
	}
	// Handle custom date parsing

	if knownFields.UnknownFields_ != nil {
		p.UnknownFields_ = knownFields.UnknownFields_
	}
	// Handle custom date parsing

	if knownFields.Category != nil {
		p.Category = knownFields.Category
	}
	// Handle custom date parsing

	// Custom date parsing logic for Date field
	if knownFields.EndDate != "" {
		parsedEndDate, err := time.Parse("2006-01-02", knownFields.EndDate)
		if err != nil {
			return errors.New(fmt.Sprintf("Unable to unmarshal field EndDate in struct Trial: %s", err))
		}
		p.EndDate = &parsedEndDate
	}
	// Handle custom date parsing

	if knownFields.ExtId != nil {
		p.ExtId = knownFields.ExtId
	}
	// Handle custom date parsing

	if knownFields.Links != nil {
		p.Links = knownFields.Links
	}
	// Handle custom date parsing

	// Custom date parsing logic for Date field
	if knownFields.StartDate != "" {
		parsedStartDate, err := time.Parse("2006-01-02", knownFields.StartDate)
		if err != nil {
			return errors.New(fmt.Sprintf("Unable to unmarshal field StartDate in struct Trial: %s", err))
		}
		p.StartDate = &parsedStartDate
	}
	// Handle custom date parsing

	if knownFields.Status != nil {
		p.Status = knownFields.Status
	}
	// Handle custom date parsing

	if knownFields.TenantId != nil {
		p.TenantId = knownFields.TenantId
	}
	// Handle custom date parsing

	if knownFields.Type != nil {
		p.Type = knownFields.Type
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "category")
	delete(allFields, "endDate")
	delete(allFields, "extId")
	delete(allFields, "links")
	delete(allFields, "startDate")
	delete(allFields, "status")
	delete(allFields, "tenantId")
	delete(allFields, "type")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewTrial() *Trial {
	p := new(Trial)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "licensing.v4.config.Trial"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

/*
Defines the category of a trial, such as ultimate.
*/
type TrialCategory int

const (
	TRIALCATEGORY_UNKNOWN  TrialCategory = 0
	TRIALCATEGORY_REDACTED TrialCategory = 1
	TRIALCATEGORY_ULTIMATE TrialCategory = 2
)

// Returns the name of the enum given an ordinal number
//
// Deprecated: Please use GetName instead of name
func (e *TrialCategory) name(index int) string {
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"ULTIMATE",
	}
	if index < 0 || index >= len(names) {
		return "$UNKNOWN"
	}
	return names[index]
}

// Returns the name of the enum
func (e TrialCategory) GetName() string {
	index := int(e)
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"ULTIMATE",
	}
	if index < 0 || index >= len(names) {
		return "$UNKNOWN"
	}
	return names[index]
}

// Returns the enum type given a string value
func (e *TrialCategory) index(name string) TrialCategory {
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"ULTIMATE",
	}
	for idx := range names {
		if names[idx] == name {
			return TrialCategory(idx)
		}
	}
	return TRIALCATEGORY_UNKNOWN
}

func (e *TrialCategory) UnmarshalJSON(b []byte) error {
	var enumStr string
	if err := json.Unmarshal(b, &enumStr); err != nil {
		return errors.New(fmt.Sprintf("Unable to unmarshal for TrialCategory:%s", err))
	}
	*e = e.index(enumStr)
	return nil
}

func (e *TrialCategory) MarshalJSON() ([]byte, error) {
	b := bytes.NewBufferString(`"`)
	b.WriteString(e.name(int(*e)))
	b.WriteString(`"`)
	return b.Bytes(), nil
}

func (e TrialCategory) Ref() *TrialCategory {
	return &e
}

type TrialProjection struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	Category       *TrialCategory         `json:"category,omitempty"`
	/*
	  End date of the trial.
	*/EndDate *time.Time `json:"endDate,omitempty"`
	/*
	  A globally unique identifier of an instance that is suitable for external consumption.
	*/ExtId *string `json:"extId,omitempty"`
	/*
	  A HATEOAS style link for the response.  Each link contains a user-friendly name identifying the link and an address for retrieving the particular resource.
	*/Links []import2.ApiLink `json:"links,omitempty"`
	/*
	  Start date of the trial.
	*/StartDate *time.Time   `json:"startDate,omitempty"`
	Status      *TrialStatus `json:"status,omitempty"`
	/*
	  A globally unique identifier that represents the tenant that owns this entity. The system automatically assigns it, and it and is immutable from an API consumer perspective (some use cases may cause this ID to change - For instance, a use case may require the transfer of ownership of the entity, but these cases are handled automatically on the server).
	*/TenantId *string `json:"tenantId,omitempty"`
	// (Required)
	Type *TrialType `json:"type"`
}

func (p *TrialProjection) MarshalJSON() ([]byte, error) {
	type TrialProjectionProxy TrialProjection

	// Step 1: Marshal known fields via proxy to enforce required fields
	baseStruct := struct {
		*TrialProjectionProxy
		Type      *TrialType `json:"type,omitempty"`
		EndDate   string     `json:"endDate,omitempty"`
		StartDate string     `json:"startDate,omitempty"`
	}{
		TrialProjectionProxy: (*TrialProjectionProxy)(p),
		Type:                 p.Type,
		EndDate: func() string {
			if p.EndDate != nil {
				return p.EndDate.Format("2006-01-02")
			} else {
				return ""
			}
		}(),
		StartDate: func() string {
			if p.StartDate != nil {
				return p.StartDate.Format("2006-01-02")
			} else {
				return ""
			}
		}(),
	}

	known, err := json.Marshal(baseStruct)
	if err != nil {
		return nil, err
	}

	// Step 2: Convert known to map for merging
	var knownMap map[string]interface{}
	if err := json.Unmarshal(known, &knownMap); err != nil {
		return nil, err
	}
	delete(knownMap, "$unknownFields")

	// Step 3: Merge unknown fields
	for k, v := range p.UnknownFields_ {
		knownMap[k] = v
	}

	// Step 4: Marshal final merged map
	return json.Marshal(knownMap)
}

func (p *TrialProjection) UnmarshalJSON(b []byte) error {

	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields and custom parsing
	type CustomTrialProjection struct {
		ObjectType_    *string                `json:"$objectType,omitempty"`
		Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
		UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
		Category       *TrialCategory         `json:"category,omitempty"`
		EndDate        string                 `json:"endDate,omitempty"`
		ExtId          *string                `json:"extId,omitempty"`
		Links          []import2.ApiLink      `json:"links,omitempty"`
		StartDate      string                 `json:"startDate,omitempty"`
		Status         *TrialStatus           `json:"status,omitempty"`
		TenantId       *string                `json:"tenantId,omitempty"`
		Type           *TrialType             `json:"type"`
	}

	var knownFields CustomTrialProjection
	if err := json.Unmarshal(b, &knownFields); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewTrialProjection()

	// Handle custom date parsing

	if knownFields.ObjectType_ != nil {
		p.ObjectType_ = knownFields.ObjectType_
	}
	// Handle custom date parsing

	if knownFields.Reserved_ != nil {
		p.Reserved_ = knownFields.Reserved_
	}
	// Handle custom date parsing

	if knownFields.UnknownFields_ != nil {
		p.UnknownFields_ = knownFields.UnknownFields_
	}
	// Handle custom date parsing

	if knownFields.Category != nil {
		p.Category = knownFields.Category
	}
	// Handle custom date parsing

	// Custom date parsing logic for Date field
	if knownFields.EndDate != "" {
		parsedEndDate, err := time.Parse("2006-01-02", knownFields.EndDate)
		if err != nil {
			return errors.New(fmt.Sprintf("Unable to unmarshal field EndDate in struct TrialProjection: %s", err))
		}
		p.EndDate = &parsedEndDate
	}
	// Handle custom date parsing

	if knownFields.ExtId != nil {
		p.ExtId = knownFields.ExtId
	}
	// Handle custom date parsing

	if knownFields.Links != nil {
		p.Links = knownFields.Links
	}
	// Handle custom date parsing

	// Custom date parsing logic for Date field
	if knownFields.StartDate != "" {
		parsedStartDate, err := time.Parse("2006-01-02", knownFields.StartDate)
		if err != nil {
			return errors.New(fmt.Sprintf("Unable to unmarshal field StartDate in struct TrialProjection: %s", err))
		}
		p.StartDate = &parsedStartDate
	}
	// Handle custom date parsing

	if knownFields.Status != nil {
		p.Status = knownFields.Status
	}
	// Handle custom date parsing

	if knownFields.TenantId != nil {
		p.TenantId = knownFields.TenantId
	}
	// Handle custom date parsing

	if knownFields.Type != nil {
		p.Type = knownFields.Type
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "category")
	delete(allFields, "endDate")
	delete(allFields, "extId")
	delete(allFields, "links")
	delete(allFields, "startDate")
	delete(allFields, "status")
	delete(allFields, "tenantId")
	delete(allFields, "type")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewTrialProjection() *TrialProjection {
	p := new(TrialProjection)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "licensing.v4.config.TrialProjection"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

/*
Defines the current state of the trial.
*/
type TrialStatus int

const (
	TRIALSTATUS_UNKNOWN  TrialStatus = 0
	TRIALSTATUS_REDACTED TrialStatus = 1
	TRIALSTATUS_ACTIVE   TrialStatus = 2
	TRIALSTATUS_INACTIVE TrialStatus = 3
)

// Returns the name of the enum given an ordinal number
//
// Deprecated: Please use GetName instead of name
func (e *TrialStatus) name(index int) string {
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"ACTIVE",
		"INACTIVE",
	}
	if index < 0 || index >= len(names) {
		return "$UNKNOWN"
	}
	return names[index]
}

// Returns the name of the enum
func (e TrialStatus) GetName() string {
	index := int(e)
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"ACTIVE",
		"INACTIVE",
	}
	if index < 0 || index >= len(names) {
		return "$UNKNOWN"
	}
	return names[index]
}

// Returns the enum type given a string value
func (e *TrialStatus) index(name string) TrialStatus {
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"ACTIVE",
		"INACTIVE",
	}
	for idx := range names {
		if names[idx] == name {
			return TrialStatus(idx)
		}
	}
	return TRIALSTATUS_UNKNOWN
}

func (e *TrialStatus) UnmarshalJSON(b []byte) error {
	var enumStr string
	if err := json.Unmarshal(b, &enumStr); err != nil {
		return errors.New(fmt.Sprintf("Unable to unmarshal for TrialStatus:%s", err))
	}
	*e = e.index(enumStr)
	return nil
}

func (e *TrialStatus) MarshalJSON() ([]byte, error) {
	b := bytes.NewBufferString(`"`)
	b.WriteString(e.name(int(*e)))
	b.WriteString(`"`)
	return b.Bytes(), nil
}

func (e TrialStatus) Ref() *TrialStatus {
	return &e
}

/*
Defines the type of trial for Nutanix products like NCM.
*/
type TrialType int

const (
	TRIALTYPE_UNKNOWN  TrialType = 0
	TRIALTYPE_REDACTED TrialType = 1
	TRIALTYPE_NCM      TrialType = 2
)

// Returns the name of the enum given an ordinal number
//
// Deprecated: Please use GetName instead of name
func (e *TrialType) name(index int) string {
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"NCM",
	}
	if index < 0 || index >= len(names) {
		return "$UNKNOWN"
	}
	return names[index]
}

// Returns the name of the enum
func (e TrialType) GetName() string {
	index := int(e)
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"NCM",
	}
	if index < 0 || index >= len(names) {
		return "$UNKNOWN"
	}
	return names[index]
}

// Returns the enum type given a string value
func (e *TrialType) index(name string) TrialType {
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"NCM",
	}
	for idx := range names {
		if names[idx] == name {
			return TrialType(idx)
		}
	}
	return TRIALTYPE_UNKNOWN
}

func (e *TrialType) UnmarshalJSON(b []byte) error {
	var enumStr string
	if err := json.Unmarshal(b, &enumStr); err != nil {
		return errors.New(fmt.Sprintf("Unable to unmarshal for TrialType:%s", err))
	}
	*e = e.index(enumStr)
	return nil
}

func (e *TrialType) MarshalJSON() ([]byte, error) {
	b := bytes.NewBufferString(`"`)
	b.WriteString(e.name(int(*e)))
	b.WriteString(`"`)
	return b.Bytes(), nil
}

func (e TrialType) Ref() *TrialType {
	return &e
}

/*
REST response for all response codes in API path /licensing/v4.4/config/$actions/upload-license-summary-file Post operation
*/
type UploadLicenseSummaryFileApiResponse struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	/*

	 */DataItemDiscriminator_ *string                                       `json:"$dataItemDiscriminator,omitempty"`
	Data                      *OneOfUploadLicenseSummaryFileApiResponseData `json:"data,omitempty"`
	Metadata                  *import2.ApiResponseMetadata                  `json:"metadata,omitempty"`
}

func (p *UploadLicenseSummaryFileApiResponse) MarshalJSON() ([]byte, error) {
	// Create Alias to avoid infinite recursion
	type Alias UploadLicenseSummaryFileApiResponse

	// Step 1: Marshal the known fields
	known, err := json.Marshal(Alias(*p))
	if err != nil {
		return nil, err
	}

	// Step 2: Convert known to map for merging
	var knownMap map[string]interface{}
	if err := json.Unmarshal(known, &knownMap); err != nil {
		return nil, err
	}
	delete(knownMap, "$unknownFields")

	// Step 3: Merge unknown fields
	for k, v := range p.UnknownFields_ {
		knownMap[k] = v
	}

	// Step 4: Marshal final merged map
	return json.Marshal(knownMap)
}

func (p *UploadLicenseSummaryFileApiResponse) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias UploadLicenseSummaryFileApiResponse
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewUploadLicenseSummaryFileApiResponse()

	if known.ObjectType_ != nil {
		p.ObjectType_ = known.ObjectType_
	}
	if known.Reserved_ != nil {
		p.Reserved_ = known.Reserved_
	}
	if known.UnknownFields_ != nil {
		p.UnknownFields_ = known.UnknownFields_
	}
	if known.DataItemDiscriminator_ != nil {
		p.DataItemDiscriminator_ = known.DataItemDiscriminator_
	}
	if known.Data != nil {
		p.Data = known.Data
	}
	if known.Metadata != nil {
		p.Metadata = known.Metadata
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "$dataItemDiscriminator")
	delete(allFields, "data")
	delete(allFields, "metadata")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewUploadLicenseSummaryFileApiResponse() *UploadLicenseSummaryFileApiResponse {
	p := new(UploadLicenseSummaryFileApiResponse)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "licensing.v4.config.UploadLicenseSummaryFileApiResponse"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

func (p *UploadLicenseSummaryFileApiResponse) GetData() interface{} {
	if nil == p.Data {
		return nil
	}
	return p.Data.GetValue()
}

func (p *UploadLicenseSummaryFileApiResponse) SetData(v interface{}) error {
	if nil == p.Data {
		p.Data = NewOneOfUploadLicenseSummaryFileApiResponseData()
	}
	e := p.Data.SetValue(v)
	if nil == e {
		if nil == p.DataItemDiscriminator_ {
			p.DataItemDiscriminator_ = new(string)
		}
		*p.DataItemDiscriminator_ = *p.Data.Discriminator
	}
	return e
}

/*
Possible values of type are BOOLEAN & INTEGER.
*/
type ValueType int

const (
	VALUETYPE_UNKNOWN  ValueType = 0
	VALUETYPE_REDACTED ValueType = 1
	VALUETYPE_BOOLEAN  ValueType = 2
	VALUETYPE_INTEGER  ValueType = 3
)

// Returns the name of the enum given an ordinal number
//
// Deprecated: Please use GetName instead of name
func (e *ValueType) name(index int) string {
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"BOOLEAN",
		"INTEGER",
	}
	if index < 0 || index >= len(names) {
		return "$UNKNOWN"
	}
	return names[index]
}

// Returns the name of the enum
func (e ValueType) GetName() string {
	index := int(e)
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"BOOLEAN",
		"INTEGER",
	}
	if index < 0 || index >= len(names) {
		return "$UNKNOWN"
	}
	return names[index]
}

// Returns the enum type given a string value
func (e *ValueType) index(name string) ValueType {
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"BOOLEAN",
		"INTEGER",
	}
	for idx := range names {
		if names[idx] == name {
			return ValueType(idx)
		}
	}
	return VALUETYPE_UNKNOWN
}

func (e *ValueType) UnmarshalJSON(b []byte) error {
	var enumStr string
	if err := json.Unmarshal(b, &enumStr); err != nil {
		return errors.New(fmt.Sprintf("Unable to unmarshal for ValueType:%s", err))
	}
	*e = e.index(enumStr)
	return nil
}

func (e *ValueType) MarshalJSON() ([]byte, error) {
	b := bytes.NewBufferString(`"`)
	b.WriteString(e.name(int(*e)))
	b.WriteString(`"`)
	return b.Bytes(), nil
}

func (e ValueType) Ref() *ValueType {
	return &e
}

/*
Response object containing cluster and associated features violations.
*/
type Violation struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	/*
	  List of capacity violations. Capacity violations are thrown when user has not applied licenses to extended capacity. Example: Cluster is expanded to have new nodes which are not licensed.
	*/CapacityViolations []CapacityViolation `json:"capacityViolations,omitempty"`
	/*
	  List of expired licenses for a cluster. Such licenses need to be replaced in order for the cluster to function properly.
	*/ExpiredLicenses []ExpiredLicense `json:"expiredLicenses,omitempty"`
	/*
	  A globally unique identifier of an instance that is suitable for external consumption.
	*/ExtId *string `json:"extId,omitempty"`
	/*
	  List of features which are being used by cluster without applying necessary licenses. Feature violations can be resolved by applying necessary licenses.
	*/FeatureViolations []FeatureViolation `json:"featureViolations,omitempty"`
	/*
	  True value indicates cluster UUID represents Prism Central otherwise Prism Element.
	*/IsMulticluster *bool `json:"isMulticluster,omitempty"`
	/*
	  A HATEOAS style link for the response.  Each link contains a user-friendly name identifying the link and an address for retrieving the particular resource.
	*/Links []import2.ApiLink `json:"links,omitempty"`
	/*
	  A globally unique identifier that represents the tenant that owns this entity. The system automatically assigns it, and it and is immutable from an API consumer perspective (some use cases may cause this ID to change - For instance, a use case may require the transfer of ownership of the entity, but these cases are handled automatically on the server).
	*/TenantId *string `json:"tenantId,omitempty"`
}

func (p *Violation) MarshalJSON() ([]byte, error) {
	// Create Alias to avoid infinite recursion
	type Alias Violation

	// Step 1: Marshal the known fields
	known, err := json.Marshal(Alias(*p))
	if err != nil {
		return nil, err
	}

	// Step 2: Convert known to map for merging
	var knownMap map[string]interface{}
	if err := json.Unmarshal(known, &knownMap); err != nil {
		return nil, err
	}
	delete(knownMap, "$unknownFields")

	// Step 3: Merge unknown fields
	for k, v := range p.UnknownFields_ {
		knownMap[k] = v
	}

	// Step 4: Marshal final merged map
	return json.Marshal(knownMap)
}

func (p *Violation) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias Violation
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewViolation()

	if known.ObjectType_ != nil {
		p.ObjectType_ = known.ObjectType_
	}
	if known.Reserved_ != nil {
		p.Reserved_ = known.Reserved_
	}
	if known.UnknownFields_ != nil {
		p.UnknownFields_ = known.UnknownFields_
	}
	if known.CapacityViolations != nil {
		p.CapacityViolations = known.CapacityViolations
	}
	if known.ExpiredLicenses != nil {
		p.ExpiredLicenses = known.ExpiredLicenses
	}
	if known.ExtId != nil {
		p.ExtId = known.ExtId
	}
	if known.FeatureViolations != nil {
		p.FeatureViolations = known.FeatureViolations
	}
	if known.IsMulticluster != nil {
		p.IsMulticluster = known.IsMulticluster
	}
	if known.Links != nil {
		p.Links = known.Links
	}
	if known.TenantId != nil {
		p.TenantId = known.TenantId
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "capacityViolations")
	delete(allFields, "expiredLicenses")
	delete(allFields, "extId")
	delete(allFields, "featureViolations")
	delete(allFields, "isMulticluster")
	delete(allFields, "links")
	delete(allFields, "tenantId")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewViolation() *Violation {
	p := new(Violation)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "licensing.v4.config.Violation"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

type OneOfListCompliancesApiResponseData struct {
	Discriminator  *string                `json:"-"`
	ObjectType_    *string                `json:"-"`
	oneOfType401   []ComplianceProjection `json:"-"`
	oneOfType400   *import1.ErrorResponse `json:"-"`
	oneOfType21015 []Compliance           `json:"-"`
	// Holds data with unknown oneOf types
	UnknownValue_ interface{} `json:"-"`
}

func NewOneOfListCompliancesApiResponseData() *OneOfListCompliancesApiResponseData {
	p := new(OneOfListCompliancesApiResponseData)
	p.Discriminator = new(string)
	p.ObjectType_ = new(string)
	return p
}

func (p *OneOfListCompliancesApiResponseData) SetValue(v interface{}) error {
	if nil == p {
		return errors.New(fmt.Sprintf("OneOfListCompliancesApiResponseData is nil"))
	}
	switch v.(type) {
	case []ComplianceProjection:
		p.oneOfType401 = v.([]ComplianceProjection)
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		*p.Discriminator = "List<licensing.v4.config.ComplianceProjection>"
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = "List<licensing.v4.config.ComplianceProjection>"
	case import1.ErrorResponse:
		if nil == p.oneOfType400 {
			p.oneOfType400 = new(import1.ErrorResponse)
		}
		*p.oneOfType400 = v.(import1.ErrorResponse)
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		*p.Discriminator = *p.oneOfType400.ObjectType_
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = *p.oneOfType400.ObjectType_
	case []Compliance:
		p.oneOfType21015 = v.([]Compliance)
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		*p.Discriminator = "List<licensing.v4.config.Compliance>"
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = "List<licensing.v4.config.Compliance>"
	default:
		return errors.New(fmt.Sprintf("%T(%v) is not expected type", v, v))
	}
	return nil
}

func (p *OneOfListCompliancesApiResponseData) GetValue() interface{} {
	if p.UnknownValue_ != nil {
		return p.UnknownValue_
	}
	if "List<licensing.v4.config.ComplianceProjection>" == *p.Discriminator {
		return p.oneOfType401
	}
	if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
		return *p.oneOfType400
	}
	if "List<licensing.v4.config.Compliance>" == *p.Discriminator {
		return p.oneOfType21015
	}
	return nil
}

func (p *OneOfListCompliancesApiResponseData) UnmarshalJSON(b []byte) error {
	p.UnknownValue_ = nil
	// Try to handle nested structure like {"": {"value": {...}}}
	// This recursively unwraps {"field": {"value": {...}}} patterns for nested oneOf fields
	var rawMap map[string]interface{}
	if err := json.Unmarshal(b, &rawMap); err == nil {
		// Check if this field name exists in the map (handles nested structure)
		if nestedMap, ok := rawMap["List<licensing.v4.config.ComplianceProjection>"].(map[string]interface{}); ok {
			// Check for "value" wrapper
			if valueData, ok := nestedMap["value"]; ok {
				valueJSON, marshalErr := json.Marshal(valueData)
				if marshalErr == nil {
					vOneOfType401 := new([]ComplianceProjection)
					var unmarshalErr error
					// Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
					unmarshalErr = json.Unmarshal(valueJSON, vOneOfType401)
					if unmarshalErr == nil {
						// For arrays, verify the array item ObjectType matches
						if vOneOfType401 == nil || len(*vOneOfType401) == 0 || ((*vOneOfType401)[0].ObjectType_ != nil && "licensing.v4.config.ComplianceProjection" == *((*vOneOfType401)[0].ObjectType_)) {
							p.oneOfType401 = *vOneOfType401
							if nil == p.Discriminator {
								p.Discriminator = new(string)
							}
							*p.Discriminator = "List<licensing.v4.config.ComplianceProjection>"
							if nil == p.ObjectType_ {
								p.ObjectType_ = new(string)
							}
							*p.ObjectType_ = "List<licensing.v4.config.ComplianceProjection>"
							return nil
						}
					}
				}
			}
		}
		// Check if this field name exists in the map (handles nested structure)
		if nestedMap, ok := rawMap["ObjectType_"].(map[string]interface{}); ok {
			// Check for "value" wrapper
			if valueData, ok := nestedMap["value"]; ok {
				valueJSON, marshalErr := json.Marshal(valueData)
				if marshalErr == nil {
					vOneOfType400 := new(import1.ErrorResponse)
					var unmarshalErr error
					// Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
					unmarshalErr = json.Unmarshal(valueJSON, vOneOfType400)
					if unmarshalErr == nil {
						// For struct items, verify the ObjectType matches
						if vOneOfType400.ObjectType_ != nil && "licensing.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
							if nil == p.oneOfType400 {
								p.oneOfType400 = new(import1.ErrorResponse)
							}
							*p.oneOfType400 = *vOneOfType400
							if nil == p.Discriminator {
								p.Discriminator = new(string)
							}
							*p.Discriminator = *p.oneOfType400.ObjectType_
							if nil == p.ObjectType_ {
								p.ObjectType_ = new(string)
							}
							*p.ObjectType_ = *p.oneOfType400.ObjectType_
							return nil
						}
					}
				}
			}
		}
		// Check if this field name exists in the map (handles nested structure)
		if nestedMap, ok := rawMap["List<licensing.v4.config.Compliance>"].(map[string]interface{}); ok {
			// Check for "value" wrapper
			if valueData, ok := nestedMap["value"]; ok {
				valueJSON, marshalErr := json.Marshal(valueData)
				if marshalErr == nil {
					vOneOfType21015 := new([]Compliance)
					var unmarshalErr error
					// Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
					unmarshalErr = json.Unmarshal(valueJSON, vOneOfType21015)
					if unmarshalErr == nil {
						// For arrays, verify the array item ObjectType matches
						if vOneOfType21015 == nil || len(*vOneOfType21015) == 0 || ((*vOneOfType21015)[0].ObjectType_ != nil && "licensing.v4.config.Compliance" == *((*vOneOfType21015)[0].ObjectType_)) {
							p.oneOfType21015 = *vOneOfType21015
							if nil == p.Discriminator {
								p.Discriminator = new(string)
							}
							*p.Discriminator = "List<licensing.v4.config.Compliance>"
							if nil == p.ObjectType_ {
								p.ObjectType_ = new(string)
							}
							*p.ObjectType_ = "List<licensing.v4.config.Compliance>"
							return nil
						}
					}
				}
			}
		}
	}

	// Fallback: try direct unmarshalling (for non-nested structures)
	vOneOfType401 := new([]ComplianceProjection)
	if err := json.Unmarshal(b, vOneOfType401); err == nil {
		if len(*vOneOfType401) == 0 || (vOneOfType401 != nil && (*vOneOfType401)[0].ObjectType_ != nil && "licensing.v4.config.ComplianceProjection" == *((*vOneOfType401)[0].ObjectType_)) {
			p.oneOfType401 = *vOneOfType401
			if nil == p.Discriminator {
				p.Discriminator = new(string)
			}
			*p.Discriminator = "List<licensing.v4.config.ComplianceProjection>"
			if nil == p.ObjectType_ {
				p.ObjectType_ = new(string)
			}
			*p.ObjectType_ = "List<licensing.v4.config.ComplianceProjection>"
			return nil
		}
	}
	vOneOfType400 := new(import1.ErrorResponse)
	if err := json.Unmarshal(b, vOneOfType400); err == nil {
		if vOneOfType400.ObjectType_ != nil && "licensing.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
			if nil == p.oneOfType400 {
				p.oneOfType400 = new(import1.ErrorResponse)
			}
			*p.oneOfType400 = *vOneOfType400
			if nil == p.Discriminator {
				p.Discriminator = new(string)
			}
			*p.Discriminator = *p.oneOfType400.ObjectType_
			if nil == p.ObjectType_ {
				p.ObjectType_ = new(string)
			}
			*p.ObjectType_ = *p.oneOfType400.ObjectType_
			return nil
		}
	}
	vOneOfType21015 := new([]Compliance)
	if err := json.Unmarshal(b, vOneOfType21015); err == nil {
		if len(*vOneOfType21015) == 0 || (vOneOfType21015 != nil && (*vOneOfType21015)[0].ObjectType_ != nil && "licensing.v4.config.Compliance" == *((*vOneOfType21015)[0].ObjectType_)) {
			p.oneOfType21015 = *vOneOfType21015
			if nil == p.Discriminator {
				p.Discriminator = new(string)
			}
			*p.Discriminator = "List<licensing.v4.config.Compliance>"
			if nil == p.ObjectType_ {
				p.ObjectType_ = new(string)
			}
			*p.ObjectType_ = "List<licensing.v4.config.Compliance>"
			return nil
		}
	}
	// Store raw when no known variant matched
	var unknownRaw map[string]interface{}
	if err := json.Unmarshal(b, &unknownRaw); err == nil {
		p.UnknownValue_ = unknownRaw
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		if ot, ok := unknownRaw["$objectType"].(string); ok && ot != "" {
			*p.Discriminator = ot
		} else {
			*p.Discriminator = "UNKNOWN"
		}
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = *p.Discriminator
		return nil
	}
	return errors.New(fmt.Sprintf("Unable to unmarshal for OneOfListCompliancesApiResponseData"))
}

func (p *OneOfListCompliancesApiResponseData) MarshalJSON() ([]byte, error) {
	if p.UnknownValue_ != nil {
		return json.Marshal(p.UnknownValue_)
	}
	if "List<licensing.v4.config.ComplianceProjection>" == *p.Discriminator {
		return json.Marshal(p.oneOfType401)
	}
	if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
		return json.Marshal(p.oneOfType400)
	}
	if "List<licensing.v4.config.Compliance>" == *p.Discriminator {
		return json.Marshal(p.oneOfType21015)
	}
	return nil, errors.New("No value to marshal for OneOfListCompliancesApiResponseData")
}

type OneOfListLicenseKeysApiResponseData struct {
	Discriminator  *string                `json:"-"`
	ObjectType_    *string                `json:"-"`
	oneOfType401   []LicenseKeyProjection `json:"-"`
	oneOfType31007 []LicenseKey           `json:"-"`
	oneOfType400   *import1.ErrorResponse `json:"-"`
	// Holds data with unknown oneOf types
	UnknownValue_ interface{} `json:"-"`
}

func NewOneOfListLicenseKeysApiResponseData() *OneOfListLicenseKeysApiResponseData {
	p := new(OneOfListLicenseKeysApiResponseData)
	p.Discriminator = new(string)
	p.ObjectType_ = new(string)
	return p
}

func (p *OneOfListLicenseKeysApiResponseData) SetValue(v interface{}) error {
	if nil == p {
		return errors.New(fmt.Sprintf("OneOfListLicenseKeysApiResponseData is nil"))
	}
	switch v.(type) {
	case []LicenseKeyProjection:
		p.oneOfType401 = v.([]LicenseKeyProjection)
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		*p.Discriminator = "List<licensing.v4.config.LicenseKeyProjection>"
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = "List<licensing.v4.config.LicenseKeyProjection>"
	case []LicenseKey:
		p.oneOfType31007 = v.([]LicenseKey)
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		*p.Discriminator = "List<licensing.v4.config.LicenseKey>"
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = "List<licensing.v4.config.LicenseKey>"
	case import1.ErrorResponse:
		if nil == p.oneOfType400 {
			p.oneOfType400 = new(import1.ErrorResponse)
		}
		*p.oneOfType400 = v.(import1.ErrorResponse)
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		*p.Discriminator = *p.oneOfType400.ObjectType_
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = *p.oneOfType400.ObjectType_
	default:
		return errors.New(fmt.Sprintf("%T(%v) is not expected type", v, v))
	}
	return nil
}

func (p *OneOfListLicenseKeysApiResponseData) GetValue() interface{} {
	if p.UnknownValue_ != nil {
		return p.UnknownValue_
	}
	if "List<licensing.v4.config.LicenseKeyProjection>" == *p.Discriminator {
		return p.oneOfType401
	}
	if "List<licensing.v4.config.LicenseKey>" == *p.Discriminator {
		return p.oneOfType31007
	}
	if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
		return *p.oneOfType400
	}
	return nil
}

func (p *OneOfListLicenseKeysApiResponseData) UnmarshalJSON(b []byte) error {
	p.UnknownValue_ = nil
	// Try to handle nested structure like {"": {"value": {...}}}
	// This recursively unwraps {"field": {"value": {...}}} patterns for nested oneOf fields
	var rawMap map[string]interface{}
	if err := json.Unmarshal(b, &rawMap); err == nil {
		// Check if this field name exists in the map (handles nested structure)
		if nestedMap, ok := rawMap["List<licensing.v4.config.LicenseKeyProjection>"].(map[string]interface{}); ok {
			// Check for "value" wrapper
			if valueData, ok := nestedMap["value"]; ok {
				valueJSON, marshalErr := json.Marshal(valueData)
				if marshalErr == nil {
					vOneOfType401 := new([]LicenseKeyProjection)
					var unmarshalErr error
					// Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
					unmarshalErr = json.Unmarshal(valueJSON, vOneOfType401)
					if unmarshalErr == nil {
						// For arrays, verify the array item ObjectType matches
						if vOneOfType401 == nil || len(*vOneOfType401) == 0 || ((*vOneOfType401)[0].ObjectType_ != nil && "licensing.v4.config.LicenseKeyProjection" == *((*vOneOfType401)[0].ObjectType_)) {
							p.oneOfType401 = *vOneOfType401
							if nil == p.Discriminator {
								p.Discriminator = new(string)
							}
							*p.Discriminator = "List<licensing.v4.config.LicenseKeyProjection>"
							if nil == p.ObjectType_ {
								p.ObjectType_ = new(string)
							}
							*p.ObjectType_ = "List<licensing.v4.config.LicenseKeyProjection>"
							return nil
						}
					}
				}
			}
		}
		// Check if this field name exists in the map (handles nested structure)
		if nestedMap, ok := rawMap["List<licensing.v4.config.LicenseKey>"].(map[string]interface{}); ok {
			// Check for "value" wrapper
			if valueData, ok := nestedMap["value"]; ok {
				valueJSON, marshalErr := json.Marshal(valueData)
				if marshalErr == nil {
					vOneOfType31007 := new([]LicenseKey)
					var unmarshalErr error
					// Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
					unmarshalErr = json.Unmarshal(valueJSON, vOneOfType31007)
					if unmarshalErr == nil {
						// For arrays, verify the array item ObjectType matches
						if vOneOfType31007 == nil || len(*vOneOfType31007) == 0 || ((*vOneOfType31007)[0].ObjectType_ != nil && "licensing.v4.config.LicenseKey" == *((*vOneOfType31007)[0].ObjectType_)) {
							p.oneOfType31007 = *vOneOfType31007
							if nil == p.Discriminator {
								p.Discriminator = new(string)
							}
							*p.Discriminator = "List<licensing.v4.config.LicenseKey>"
							if nil == p.ObjectType_ {
								p.ObjectType_ = new(string)
							}
							*p.ObjectType_ = "List<licensing.v4.config.LicenseKey>"
							return nil
						}
					}
				}
			}
		}
		// Check if this field name exists in the map (handles nested structure)
		if nestedMap, ok := rawMap["ObjectType_"].(map[string]interface{}); ok {
			// Check for "value" wrapper
			if valueData, ok := nestedMap["value"]; ok {
				valueJSON, marshalErr := json.Marshal(valueData)
				if marshalErr == nil {
					vOneOfType400 := new(import1.ErrorResponse)
					var unmarshalErr error
					// Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
					unmarshalErr = json.Unmarshal(valueJSON, vOneOfType400)
					if unmarshalErr == nil {
						// For struct items, verify the ObjectType matches
						if vOneOfType400.ObjectType_ != nil && "licensing.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
							if nil == p.oneOfType400 {
								p.oneOfType400 = new(import1.ErrorResponse)
							}
							*p.oneOfType400 = *vOneOfType400
							if nil == p.Discriminator {
								p.Discriminator = new(string)
							}
							*p.Discriminator = *p.oneOfType400.ObjectType_
							if nil == p.ObjectType_ {
								p.ObjectType_ = new(string)
							}
							*p.ObjectType_ = *p.oneOfType400.ObjectType_
							return nil
						}
					}
				}
			}
		}
	}

	// Fallback: try direct unmarshalling (for non-nested structures)
	vOneOfType401 := new([]LicenseKeyProjection)
	if err := json.Unmarshal(b, vOneOfType401); err == nil {
		if len(*vOneOfType401) == 0 || (vOneOfType401 != nil && (*vOneOfType401)[0].ObjectType_ != nil && "licensing.v4.config.LicenseKeyProjection" == *((*vOneOfType401)[0].ObjectType_)) {
			p.oneOfType401 = *vOneOfType401
			if nil == p.Discriminator {
				p.Discriminator = new(string)
			}
			*p.Discriminator = "List<licensing.v4.config.LicenseKeyProjection>"
			if nil == p.ObjectType_ {
				p.ObjectType_ = new(string)
			}
			*p.ObjectType_ = "List<licensing.v4.config.LicenseKeyProjection>"
			return nil
		}
	}
	vOneOfType31007 := new([]LicenseKey)
	if err := json.Unmarshal(b, vOneOfType31007); err == nil {
		if len(*vOneOfType31007) == 0 || (vOneOfType31007 != nil && (*vOneOfType31007)[0].ObjectType_ != nil && "licensing.v4.config.LicenseKey" == *((*vOneOfType31007)[0].ObjectType_)) {
			p.oneOfType31007 = *vOneOfType31007
			if nil == p.Discriminator {
				p.Discriminator = new(string)
			}
			*p.Discriminator = "List<licensing.v4.config.LicenseKey>"
			if nil == p.ObjectType_ {
				p.ObjectType_ = new(string)
			}
			*p.ObjectType_ = "List<licensing.v4.config.LicenseKey>"
			return nil
		}
	}
	vOneOfType400 := new(import1.ErrorResponse)
	if err := json.Unmarshal(b, vOneOfType400); err == nil {
		if vOneOfType400.ObjectType_ != nil && "licensing.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
			if nil == p.oneOfType400 {
				p.oneOfType400 = new(import1.ErrorResponse)
			}
			*p.oneOfType400 = *vOneOfType400
			if nil == p.Discriminator {
				p.Discriminator = new(string)
			}
			*p.Discriminator = *p.oneOfType400.ObjectType_
			if nil == p.ObjectType_ {
				p.ObjectType_ = new(string)
			}
			*p.ObjectType_ = *p.oneOfType400.ObjectType_
			return nil
		}
	}
	// Store raw when no known variant matched
	var unknownRaw map[string]interface{}
	if err := json.Unmarshal(b, &unknownRaw); err == nil {
		p.UnknownValue_ = unknownRaw
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		if ot, ok := unknownRaw["$objectType"].(string); ok && ot != "" {
			*p.Discriminator = ot
		} else {
			*p.Discriminator = "UNKNOWN"
		}
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = *p.Discriminator
		return nil
	}
	return errors.New(fmt.Sprintf("Unable to unmarshal for OneOfListLicenseKeysApiResponseData"))
}

func (p *OneOfListLicenseKeysApiResponseData) MarshalJSON() ([]byte, error) {
	if p.UnknownValue_ != nil {
		return json.Marshal(p.UnknownValue_)
	}
	if "List<licensing.v4.config.LicenseKeyProjection>" == *p.Discriminator {
		return json.Marshal(p.oneOfType401)
	}
	if "List<licensing.v4.config.LicenseKey>" == *p.Discriminator {
		return json.Marshal(p.oneOfType31007)
	}
	if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
		return json.Marshal(p.oneOfType400)
	}
	return nil, errors.New("No value to marshal for OneOfListLicenseKeysApiResponseData")
}

type OneOfAddLicenseKeyApiResponseData struct {
	Discriminator  *string                         `json:"-"`
	ObjectType_    *string                         `json:"-"`
	oneOfType401   *LicenseKeyProjection           `json:"-"`
	oneOfType31003 *LicenseKey                     `json:"-"`
	oneOfType400   *import1.ErrorResponse          `json:"-"`
	oneOfType403   *AddLicenseKeyDryRunApiResponse `json:"-"`
	// Holds data with unknown oneOf types
	UnknownValue_ interface{} `json:"-"`
}

func NewOneOfAddLicenseKeyApiResponseData() *OneOfAddLicenseKeyApiResponseData {
	p := new(OneOfAddLicenseKeyApiResponseData)
	p.Discriminator = new(string)
	p.ObjectType_ = new(string)
	return p
}

func (p *OneOfAddLicenseKeyApiResponseData) SetValue(v interface{}) error {
	if nil == p {
		return errors.New(fmt.Sprintf("OneOfAddLicenseKeyApiResponseData is nil"))
	}
	switch v.(type) {
	case LicenseKeyProjection:
		if nil == p.oneOfType401 {
			p.oneOfType401 = new(LicenseKeyProjection)
		}
		*p.oneOfType401 = v.(LicenseKeyProjection)
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		*p.Discriminator = *p.oneOfType401.ObjectType_
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = *p.oneOfType401.ObjectType_
	case LicenseKey:
		if nil == p.oneOfType31003 {
			p.oneOfType31003 = new(LicenseKey)
		}
		*p.oneOfType31003 = v.(LicenseKey)
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		*p.Discriminator = *p.oneOfType31003.ObjectType_
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = *p.oneOfType31003.ObjectType_
	case import1.ErrorResponse:
		if nil == p.oneOfType400 {
			p.oneOfType400 = new(import1.ErrorResponse)
		}
		*p.oneOfType400 = v.(import1.ErrorResponse)
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		*p.Discriminator = *p.oneOfType400.ObjectType_
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = *p.oneOfType400.ObjectType_
	case AddLicenseKeyDryRunApiResponse:
		if nil == p.oneOfType403 {
			p.oneOfType403 = new(AddLicenseKeyDryRunApiResponse)
		}
		*p.oneOfType403 = v.(AddLicenseKeyDryRunApiResponse)
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		*p.Discriminator = *p.oneOfType403.ObjectType_
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = *p.oneOfType403.ObjectType_
	default:
		return errors.New(fmt.Sprintf("%T(%v) is not expected type", v, v))
	}
	return nil
}

func (p *OneOfAddLicenseKeyApiResponseData) GetValue() interface{} {
	if p.UnknownValue_ != nil {
		return p.UnknownValue_
	}
	if p.oneOfType401 != nil && *p.oneOfType401.ObjectType_ == *p.Discriminator {
		return *p.oneOfType401
	}
	if p.oneOfType31003 != nil && *p.oneOfType31003.ObjectType_ == *p.Discriminator {
		return *p.oneOfType31003
	}
	if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
		return *p.oneOfType400
	}
	if p.oneOfType403 != nil && *p.oneOfType403.ObjectType_ == *p.Discriminator {
		return *p.oneOfType403
	}
	return nil
}

func (p *OneOfAddLicenseKeyApiResponseData) UnmarshalJSON(b []byte) error {
	p.UnknownValue_ = nil
	// Try to handle nested structure like {"": {"value": {...}}}
	// This recursively unwraps {"field": {"value": {...}}} patterns for nested oneOf fields
	var rawMap map[string]interface{}
	if err := json.Unmarshal(b, &rawMap); err == nil {
		// Check if this field name exists in the map (handles nested structure)
		if nestedMap, ok := rawMap["ObjectType_"].(map[string]interface{}); ok {
			// Check for "value" wrapper
			if valueData, ok := nestedMap["value"]; ok {
				valueJSON, marshalErr := json.Marshal(valueData)
				if marshalErr == nil {
					vOneOfType401 := new(LicenseKeyProjection)
					var unmarshalErr error
					// Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
					unmarshalErr = json.Unmarshal(valueJSON, vOneOfType401)
					if unmarshalErr == nil {
						// For struct items, verify the ObjectType matches
						if vOneOfType401.ObjectType_ != nil && "licensing.v4.config.LicenseKeyProjection" == *vOneOfType401.ObjectType_ {
							if nil == p.oneOfType401 {
								p.oneOfType401 = new(LicenseKeyProjection)
							}
							*p.oneOfType401 = *vOneOfType401
							if nil == p.Discriminator {
								p.Discriminator = new(string)
							}
							*p.Discriminator = *p.oneOfType401.ObjectType_
							if nil == p.ObjectType_ {
								p.ObjectType_ = new(string)
							}
							*p.ObjectType_ = *p.oneOfType401.ObjectType_
							return nil
						}
					}
				}
			}
		}
		// Check if this field name exists in the map (handles nested structure)
		if nestedMap, ok := rawMap["ObjectType_"].(map[string]interface{}); ok {
			// Check for "value" wrapper
			if valueData, ok := nestedMap["value"]; ok {
				valueJSON, marshalErr := json.Marshal(valueData)
				if marshalErr == nil {
					vOneOfType31003 := new(LicenseKey)
					var unmarshalErr error
					// Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
					unmarshalErr = json.Unmarshal(valueJSON, vOneOfType31003)
					if unmarshalErr == nil {
						// For struct items, verify the ObjectType matches
						if vOneOfType31003.ObjectType_ != nil && "licensing.v4.config.LicenseKey" == *vOneOfType31003.ObjectType_ {
							if nil == p.oneOfType31003 {
								p.oneOfType31003 = new(LicenseKey)
							}
							*p.oneOfType31003 = *vOneOfType31003
							if nil == p.Discriminator {
								p.Discriminator = new(string)
							}
							*p.Discriminator = *p.oneOfType31003.ObjectType_
							if nil == p.ObjectType_ {
								p.ObjectType_ = new(string)
							}
							*p.ObjectType_ = *p.oneOfType31003.ObjectType_
							return nil
						}
					}
				}
			}
		}
		// Check if this field name exists in the map (handles nested structure)
		if nestedMap, ok := rawMap["ObjectType_"].(map[string]interface{}); ok {
			// Check for "value" wrapper
			if valueData, ok := nestedMap["value"]; ok {
				valueJSON, marshalErr := json.Marshal(valueData)
				if marshalErr == nil {
					vOneOfType400 := new(import1.ErrorResponse)
					var unmarshalErr error
					// Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
					unmarshalErr = json.Unmarshal(valueJSON, vOneOfType400)
					if unmarshalErr == nil {
						// For struct items, verify the ObjectType matches
						if vOneOfType400.ObjectType_ != nil && "licensing.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
							if nil == p.oneOfType400 {
								p.oneOfType400 = new(import1.ErrorResponse)
							}
							*p.oneOfType400 = *vOneOfType400
							if nil == p.Discriminator {
								p.Discriminator = new(string)
							}
							*p.Discriminator = *p.oneOfType400.ObjectType_
							if nil == p.ObjectType_ {
								p.ObjectType_ = new(string)
							}
							*p.ObjectType_ = *p.oneOfType400.ObjectType_
							return nil
						}
					}
				}
			}
		}
		// Check if this field name exists in the map (handles nested structure)
		if nestedMap, ok := rawMap["ObjectType_"].(map[string]interface{}); ok {
			// Check for "value" wrapper
			if valueData, ok := nestedMap["value"]; ok {
				valueJSON, marshalErr := json.Marshal(valueData)
				if marshalErr == nil {
					vOneOfType403 := new(AddLicenseKeyDryRunApiResponse)
					var unmarshalErr error
					// Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
					unmarshalErr = json.Unmarshal(valueJSON, vOneOfType403)
					if unmarshalErr == nil {
						// For struct items, verify the ObjectType matches
						if vOneOfType403.ObjectType_ != nil && "licensing.v4.config.AddLicenseKeyDryRunApiResponse" == *vOneOfType403.ObjectType_ {
							if nil == p.oneOfType403 {
								p.oneOfType403 = new(AddLicenseKeyDryRunApiResponse)
							}
							*p.oneOfType403 = *vOneOfType403
							if nil == p.Discriminator {
								p.Discriminator = new(string)
							}
							*p.Discriminator = *p.oneOfType403.ObjectType_
							if nil == p.ObjectType_ {
								p.ObjectType_ = new(string)
							}
							*p.ObjectType_ = *p.oneOfType403.ObjectType_
							return nil
						}
					}
				}
			}
		}
	}

	// Fallback: try direct unmarshalling (for non-nested structures)
	vOneOfType401 := new(LicenseKeyProjection)
	if err := json.Unmarshal(b, vOneOfType401); err == nil {
		if vOneOfType401.ObjectType_ != nil && "licensing.v4.config.LicenseKeyProjection" == *vOneOfType401.ObjectType_ {
			if nil == p.oneOfType401 {
				p.oneOfType401 = new(LicenseKeyProjection)
			}
			*p.oneOfType401 = *vOneOfType401
			if nil == p.Discriminator {
				p.Discriminator = new(string)
			}
			*p.Discriminator = *p.oneOfType401.ObjectType_
			if nil == p.ObjectType_ {
				p.ObjectType_ = new(string)
			}
			*p.ObjectType_ = *p.oneOfType401.ObjectType_
			return nil
		}
	}
	vOneOfType31003 := new(LicenseKey)
	if err := json.Unmarshal(b, vOneOfType31003); err == nil {
		if vOneOfType31003.ObjectType_ != nil && "licensing.v4.config.LicenseKey" == *vOneOfType31003.ObjectType_ {
			if nil == p.oneOfType31003 {
				p.oneOfType31003 = new(LicenseKey)
			}
			*p.oneOfType31003 = *vOneOfType31003
			if nil == p.Discriminator {
				p.Discriminator = new(string)
			}
			*p.Discriminator = *p.oneOfType31003.ObjectType_
			if nil == p.ObjectType_ {
				p.ObjectType_ = new(string)
			}
			*p.ObjectType_ = *p.oneOfType31003.ObjectType_
			return nil
		}
	}
	vOneOfType400 := new(import1.ErrorResponse)
	if err := json.Unmarshal(b, vOneOfType400); err == nil {
		if vOneOfType400.ObjectType_ != nil && "licensing.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
			if nil == p.oneOfType400 {
				p.oneOfType400 = new(import1.ErrorResponse)
			}
			*p.oneOfType400 = *vOneOfType400
			if nil == p.Discriminator {
				p.Discriminator = new(string)
			}
			*p.Discriminator = *p.oneOfType400.ObjectType_
			if nil == p.ObjectType_ {
				p.ObjectType_ = new(string)
			}
			*p.ObjectType_ = *p.oneOfType400.ObjectType_
			return nil
		}
	}
	vOneOfType403 := new(AddLicenseKeyDryRunApiResponse)
	if err := json.Unmarshal(b, vOneOfType403); err == nil {
		if vOneOfType403.ObjectType_ != nil && "licensing.v4.config.AddLicenseKeyDryRunApiResponse" == *vOneOfType403.ObjectType_ {
			if nil == p.oneOfType403 {
				p.oneOfType403 = new(AddLicenseKeyDryRunApiResponse)
			}
			*p.oneOfType403 = *vOneOfType403
			if nil == p.Discriminator {
				p.Discriminator = new(string)
			}
			*p.Discriminator = *p.oneOfType403.ObjectType_
			if nil == p.ObjectType_ {
				p.ObjectType_ = new(string)
			}
			*p.ObjectType_ = *p.oneOfType403.ObjectType_
			return nil
		}
	}
	// Store raw when no known variant matched
	var unknownRaw map[string]interface{}
	if err := json.Unmarshal(b, &unknownRaw); err == nil {
		p.UnknownValue_ = unknownRaw
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		if ot, ok := unknownRaw["$objectType"].(string); ok && ot != "" {
			*p.Discriminator = ot
		} else {
			*p.Discriminator = "UNKNOWN"
		}
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = *p.Discriminator
		return nil
	}
	return errors.New(fmt.Sprintf("Unable to unmarshal for OneOfAddLicenseKeyApiResponseData"))
}

func (p *OneOfAddLicenseKeyApiResponseData) MarshalJSON() ([]byte, error) {
	if p.UnknownValue_ != nil {
		return json.Marshal(p.UnknownValue_)
	}
	if p.oneOfType401 != nil && *p.oneOfType401.ObjectType_ == *p.Discriminator {
		return json.Marshal(p.oneOfType401)
	}
	if p.oneOfType31003 != nil && *p.oneOfType31003.ObjectType_ == *p.Discriminator {
		return json.Marshal(p.oneOfType31003)
	}
	if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
		return json.Marshal(p.oneOfType400)
	}
	if p.oneOfType403 != nil && *p.oneOfType403.ObjectType_ == *p.Discriminator {
		return json.Marshal(p.oneOfType403)
	}
	return nil, errors.New("No value to marshal for OneOfAddLicenseKeyApiResponseData")
}

type OneOfListViolationsApiResponseData struct {
	Discriminator  *string                `json:"-"`
	ObjectType_    *string                `json:"-"`
	oneOfType21008 []Violation            `json:"-"`
	oneOfType400   *import1.ErrorResponse `json:"-"`
	// Holds data with unknown oneOf types
	UnknownValue_ interface{} `json:"-"`
}

func NewOneOfListViolationsApiResponseData() *OneOfListViolationsApiResponseData {
	p := new(OneOfListViolationsApiResponseData)
	p.Discriminator = new(string)
	p.ObjectType_ = new(string)
	return p
}

func (p *OneOfListViolationsApiResponseData) SetValue(v interface{}) error {
	if nil == p {
		return errors.New(fmt.Sprintf("OneOfListViolationsApiResponseData is nil"))
	}
	switch v.(type) {
	case []Violation:
		p.oneOfType21008 = v.([]Violation)
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		*p.Discriminator = "List<licensing.v4.config.Violation>"
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = "List<licensing.v4.config.Violation>"
	case import1.ErrorResponse:
		if nil == p.oneOfType400 {
			p.oneOfType400 = new(import1.ErrorResponse)
		}
		*p.oneOfType400 = v.(import1.ErrorResponse)
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		*p.Discriminator = *p.oneOfType400.ObjectType_
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = *p.oneOfType400.ObjectType_
	default:
		return errors.New(fmt.Sprintf("%T(%v) is not expected type", v, v))
	}
	return nil
}

func (p *OneOfListViolationsApiResponseData) GetValue() interface{} {
	if p.UnknownValue_ != nil {
		return p.UnknownValue_
	}
	if "List<licensing.v4.config.Violation>" == *p.Discriminator {
		return p.oneOfType21008
	}
	if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
		return *p.oneOfType400
	}
	return nil
}

func (p *OneOfListViolationsApiResponseData) UnmarshalJSON(b []byte) error {
	p.UnknownValue_ = nil
	// Try to handle nested structure like {"": {"value": {...}}}
	// This recursively unwraps {"field": {"value": {...}}} patterns for nested oneOf fields
	var rawMap map[string]interface{}
	if err := json.Unmarshal(b, &rawMap); err == nil {
		// Check if this field name exists in the map (handles nested structure)
		if nestedMap, ok := rawMap["List<licensing.v4.config.Violation>"].(map[string]interface{}); ok {
			// Check for "value" wrapper
			if valueData, ok := nestedMap["value"]; ok {
				valueJSON, marshalErr := json.Marshal(valueData)
				if marshalErr == nil {
					vOneOfType21008 := new([]Violation)
					var unmarshalErr error
					// Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
					unmarshalErr = json.Unmarshal(valueJSON, vOneOfType21008)
					if unmarshalErr == nil {
						// For arrays, verify the array item ObjectType matches
						if vOneOfType21008 == nil || len(*vOneOfType21008) == 0 || ((*vOneOfType21008)[0].ObjectType_ != nil && "licensing.v4.config.Violation" == *((*vOneOfType21008)[0].ObjectType_)) {
							p.oneOfType21008 = *vOneOfType21008
							if nil == p.Discriminator {
								p.Discriminator = new(string)
							}
							*p.Discriminator = "List<licensing.v4.config.Violation>"
							if nil == p.ObjectType_ {
								p.ObjectType_ = new(string)
							}
							*p.ObjectType_ = "List<licensing.v4.config.Violation>"
							return nil
						}
					}
				}
			}
		}
		// Check if this field name exists in the map (handles nested structure)
		if nestedMap, ok := rawMap["ObjectType_"].(map[string]interface{}); ok {
			// Check for "value" wrapper
			if valueData, ok := nestedMap["value"]; ok {
				valueJSON, marshalErr := json.Marshal(valueData)
				if marshalErr == nil {
					vOneOfType400 := new(import1.ErrorResponse)
					var unmarshalErr error
					// Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
					unmarshalErr = json.Unmarshal(valueJSON, vOneOfType400)
					if unmarshalErr == nil {
						// For struct items, verify the ObjectType matches
						if vOneOfType400.ObjectType_ != nil && "licensing.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
							if nil == p.oneOfType400 {
								p.oneOfType400 = new(import1.ErrorResponse)
							}
							*p.oneOfType400 = *vOneOfType400
							if nil == p.Discriminator {
								p.Discriminator = new(string)
							}
							*p.Discriminator = *p.oneOfType400.ObjectType_
							if nil == p.ObjectType_ {
								p.ObjectType_ = new(string)
							}
							*p.ObjectType_ = *p.oneOfType400.ObjectType_
							return nil
						}
					}
				}
			}
		}
	}

	// Fallback: try direct unmarshalling (for non-nested structures)
	vOneOfType21008 := new([]Violation)
	if err := json.Unmarshal(b, vOneOfType21008); err == nil {
		if len(*vOneOfType21008) == 0 || (vOneOfType21008 != nil && (*vOneOfType21008)[0].ObjectType_ != nil && "licensing.v4.config.Violation" == *((*vOneOfType21008)[0].ObjectType_)) {
			p.oneOfType21008 = *vOneOfType21008
			if nil == p.Discriminator {
				p.Discriminator = new(string)
			}
			*p.Discriminator = "List<licensing.v4.config.Violation>"
			if nil == p.ObjectType_ {
				p.ObjectType_ = new(string)
			}
			*p.ObjectType_ = "List<licensing.v4.config.Violation>"
			return nil
		}
	}
	vOneOfType400 := new(import1.ErrorResponse)
	if err := json.Unmarshal(b, vOneOfType400); err == nil {
		if vOneOfType400.ObjectType_ != nil && "licensing.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
			if nil == p.oneOfType400 {
				p.oneOfType400 = new(import1.ErrorResponse)
			}
			*p.oneOfType400 = *vOneOfType400
			if nil == p.Discriminator {
				p.Discriminator = new(string)
			}
			*p.Discriminator = *p.oneOfType400.ObjectType_
			if nil == p.ObjectType_ {
				p.ObjectType_ = new(string)
			}
			*p.ObjectType_ = *p.oneOfType400.ObjectType_
			return nil
		}
	}
	// Store raw when no known variant matched
	var unknownRaw map[string]interface{}
	if err := json.Unmarshal(b, &unknownRaw); err == nil {
		p.UnknownValue_ = unknownRaw
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		if ot, ok := unknownRaw["$objectType"].(string); ok && ot != "" {
			*p.Discriminator = ot
		} else {
			*p.Discriminator = "UNKNOWN"
		}
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = *p.Discriminator
		return nil
	}
	return errors.New(fmt.Sprintf("Unable to unmarshal for OneOfListViolationsApiResponseData"))
}

func (p *OneOfListViolationsApiResponseData) MarshalJSON() ([]byte, error) {
	if p.UnknownValue_ != nil {
		return json.Marshal(p.UnknownValue_)
	}
	if "List<licensing.v4.config.Violation>" == *p.Discriminator {
		return json.Marshal(p.oneOfType21008)
	}
	if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
		return json.Marshal(p.oneOfType400)
	}
	return nil, errors.New("No value to marshal for OneOfListViolationsApiResponseData")
}

type OneOfFeatureProjectionValue struct {
	Discriminator  *string `json:"-"`
	ObjectType_    *string `json:"-"`
	oneOfType10032 *int    `json:"-"`
	oneOfType10022 *bool   `json:"-"`
	// Holds data with unknown oneOf types
	UnknownValue_ interface{} `json:"-"`
}

func NewOneOfFeatureProjectionValue() *OneOfFeatureProjectionValue {
	p := new(OneOfFeatureProjectionValue)
	p.Discriminator = new(string)
	p.ObjectType_ = new(string)
	return p
}

func (p *OneOfFeatureProjectionValue) SetValue(v interface{}) error {
	if nil == p {
		return errors.New(fmt.Sprintf("OneOfFeatureProjectionValue is nil"))
	}
	switch v.(type) {
	case int:
		if nil == p.oneOfType10032 {
			p.oneOfType10032 = new(int)
		}
		*p.oneOfType10032 = v.(int)
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		*p.Discriminator = "Integer"
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = "Integer"
	case bool:
		if nil == p.oneOfType10022 {
			p.oneOfType10022 = new(bool)
		}
		*p.oneOfType10022 = v.(bool)
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		*p.Discriminator = "Boolean"
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = "Boolean"
	default:
		return errors.New(fmt.Sprintf("%T(%v) is not expected type", v, v))
	}
	return nil
}

func (p *OneOfFeatureProjectionValue) GetValue() interface{} {
	if p.UnknownValue_ != nil {
		return p.UnknownValue_
	}
	if "Integer" == *p.Discriminator {
		return *p.oneOfType10032
	}
	if "Boolean" == *p.Discriminator {
		return *p.oneOfType10022
	}
	return nil
}

func (p *OneOfFeatureProjectionValue) UnmarshalJSON(b []byte) error {
	p.UnknownValue_ = nil
	// Try to handle nested structure like {"": {"value": {...}}}
	// This recursively unwraps {"field": {"value": {...}}} patterns for nested oneOf fields
	var rawMap map[string]interface{}
	if err := json.Unmarshal(b, &rawMap); err == nil {
		// Check if this field name exists in the map (handles nested structure)
		if nestedMap, ok := rawMap["Integer"].(map[string]interface{}); ok {
			// Check for "value" wrapper
			if valueData, ok := nestedMap["value"]; ok {
				valueJSON, marshalErr := json.Marshal(valueData)
				if marshalErr == nil {
					vOneOfType10032 := new(int)
					var unmarshalErr error
					// Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
					unmarshalErr = json.Unmarshal(valueJSON, vOneOfType10032)
					if unmarshalErr == nil {
						if nil == p.oneOfType10032 {
							p.oneOfType10032 = new(int)
						}
						*p.oneOfType10032 = *vOneOfType10032
						if nil == p.Discriminator {
							p.Discriminator = new(string)
						}
						*p.Discriminator = "Integer"
						if nil == p.ObjectType_ {
							p.ObjectType_ = new(string)
						}
						*p.ObjectType_ = "Integer"
						return nil
					}
				}
			}
		}
		// Check if this field name exists in the map (handles nested structure)
		if nestedMap, ok := rawMap["Boolean"].(map[string]interface{}); ok {
			// Check for "value" wrapper
			if valueData, ok := nestedMap["value"]; ok {
				valueJSON, marshalErr := json.Marshal(valueData)
				if marshalErr == nil {
					vOneOfType10022 := new(bool)
					var unmarshalErr error
					// Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
					unmarshalErr = json.Unmarshal(valueJSON, vOneOfType10022)
					if unmarshalErr == nil {
						if nil == p.oneOfType10022 {
							p.oneOfType10022 = new(bool)
						}
						*p.oneOfType10022 = *vOneOfType10022
						if nil == p.Discriminator {
							p.Discriminator = new(string)
						}
						*p.Discriminator = "Boolean"
						if nil == p.ObjectType_ {
							p.ObjectType_ = new(string)
						}
						*p.ObjectType_ = "Boolean"
						return nil
					}
				}
			}
		}
	}

	// Fallback: try direct unmarshalling (for non-nested structures)
	vOneOfType10032 := new(int)
	if err := json.Unmarshal(b, vOneOfType10032); err == nil {
		if nil == p.oneOfType10032 {
			p.oneOfType10032 = new(int)
		}
		*p.oneOfType10032 = *vOneOfType10032
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		*p.Discriminator = "Integer"
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = "Integer"
		return nil
	}
	vOneOfType10022 := new(bool)
	if err := json.Unmarshal(b, vOneOfType10022); err == nil {
		if nil == p.oneOfType10022 {
			p.oneOfType10022 = new(bool)
		}
		*p.oneOfType10022 = *vOneOfType10022
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		*p.Discriminator = "Boolean"
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = "Boolean"
		return nil
	}
	// Store raw when no known variant matched
	var unknownRaw map[string]interface{}
	if err := json.Unmarshal(b, &unknownRaw); err == nil {
		p.UnknownValue_ = unknownRaw
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		if ot, ok := unknownRaw["$objectType"].(string); ok && ot != "" {
			*p.Discriminator = ot
		} else {
			*p.Discriminator = "UNKNOWN"
		}
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = *p.Discriminator
		return nil
	}
	return errors.New(fmt.Sprintf("Unable to unmarshal for OneOfFeatureProjectionValue"))
}

func (p *OneOfFeatureProjectionValue) MarshalJSON() ([]byte, error) {
	if p.UnknownValue_ != nil {
		return json.Marshal(p.UnknownValue_)
	}
	if "Integer" == *p.Discriminator {
		return json.Marshal(p.oneOfType10032)
	}
	if "Boolean" == *p.Discriminator {
		return json.Marshal(p.oneOfType10022)
	}
	return nil, errors.New("No value to marshal for OneOfFeatureProjectionValue")
}

type OneOfGetLicenseKeyApiResponseData struct {
	Discriminator  *string                `json:"-"`
	ObjectType_    *string                `json:"-"`
	oneOfType401   *LicenseKeyProjection  `json:"-"`
	oneOfType400   *import1.ErrorResponse `json:"-"`
	oneOfType31013 *LicenseKey            `json:"-"`
	// Holds data with unknown oneOf types
	UnknownValue_ interface{} `json:"-"`
}

func NewOneOfGetLicenseKeyApiResponseData() *OneOfGetLicenseKeyApiResponseData {
	p := new(OneOfGetLicenseKeyApiResponseData)
	p.Discriminator = new(string)
	p.ObjectType_ = new(string)
	return p
}

func (p *OneOfGetLicenseKeyApiResponseData) SetValue(v interface{}) error {
	if nil == p {
		return errors.New(fmt.Sprintf("OneOfGetLicenseKeyApiResponseData is nil"))
	}
	switch v.(type) {
	case LicenseKeyProjection:
		if nil == p.oneOfType401 {
			p.oneOfType401 = new(LicenseKeyProjection)
		}
		*p.oneOfType401 = v.(LicenseKeyProjection)
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		*p.Discriminator = *p.oneOfType401.ObjectType_
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = *p.oneOfType401.ObjectType_
	case import1.ErrorResponse:
		if nil == p.oneOfType400 {
			p.oneOfType400 = new(import1.ErrorResponse)
		}
		*p.oneOfType400 = v.(import1.ErrorResponse)
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		*p.Discriminator = *p.oneOfType400.ObjectType_
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = *p.oneOfType400.ObjectType_
	case LicenseKey:
		if nil == p.oneOfType31013 {
			p.oneOfType31013 = new(LicenseKey)
		}
		*p.oneOfType31013 = v.(LicenseKey)
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		*p.Discriminator = *p.oneOfType31013.ObjectType_
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = *p.oneOfType31013.ObjectType_
	default:
		return errors.New(fmt.Sprintf("%T(%v) is not expected type", v, v))
	}
	return nil
}

func (p *OneOfGetLicenseKeyApiResponseData) GetValue() interface{} {
	if p.UnknownValue_ != nil {
		return p.UnknownValue_
	}
	if p.oneOfType401 != nil && *p.oneOfType401.ObjectType_ == *p.Discriminator {
		return *p.oneOfType401
	}
	if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
		return *p.oneOfType400
	}
	if p.oneOfType31013 != nil && *p.oneOfType31013.ObjectType_ == *p.Discriminator {
		return *p.oneOfType31013
	}
	return nil
}

func (p *OneOfGetLicenseKeyApiResponseData) UnmarshalJSON(b []byte) error {
	p.UnknownValue_ = nil
	// Try to handle nested structure like {"": {"value": {...}}}
	// This recursively unwraps {"field": {"value": {...}}} patterns for nested oneOf fields
	var rawMap map[string]interface{}
	if err := json.Unmarshal(b, &rawMap); err == nil {
		// Check if this field name exists in the map (handles nested structure)
		if nestedMap, ok := rawMap["ObjectType_"].(map[string]interface{}); ok {
			// Check for "value" wrapper
			if valueData, ok := nestedMap["value"]; ok {
				valueJSON, marshalErr := json.Marshal(valueData)
				if marshalErr == nil {
					vOneOfType401 := new(LicenseKeyProjection)
					var unmarshalErr error
					// Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
					unmarshalErr = json.Unmarshal(valueJSON, vOneOfType401)
					if unmarshalErr == nil {
						// For struct items, verify the ObjectType matches
						if vOneOfType401.ObjectType_ != nil && "licensing.v4.config.LicenseKeyProjection" == *vOneOfType401.ObjectType_ {
							if nil == p.oneOfType401 {
								p.oneOfType401 = new(LicenseKeyProjection)
							}
							*p.oneOfType401 = *vOneOfType401
							if nil == p.Discriminator {
								p.Discriminator = new(string)
							}
							*p.Discriminator = *p.oneOfType401.ObjectType_
							if nil == p.ObjectType_ {
								p.ObjectType_ = new(string)
							}
							*p.ObjectType_ = *p.oneOfType401.ObjectType_
							return nil
						}
					}
				}
			}
		}
		// Check if this field name exists in the map (handles nested structure)
		if nestedMap, ok := rawMap["ObjectType_"].(map[string]interface{}); ok {
			// Check for "value" wrapper
			if valueData, ok := nestedMap["value"]; ok {
				valueJSON, marshalErr := json.Marshal(valueData)
				if marshalErr == nil {
					vOneOfType400 := new(import1.ErrorResponse)
					var unmarshalErr error
					// Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
					unmarshalErr = json.Unmarshal(valueJSON, vOneOfType400)
					if unmarshalErr == nil {
						// For struct items, verify the ObjectType matches
						if vOneOfType400.ObjectType_ != nil && "licensing.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
							if nil == p.oneOfType400 {
								p.oneOfType400 = new(import1.ErrorResponse)
							}
							*p.oneOfType400 = *vOneOfType400
							if nil == p.Discriminator {
								p.Discriminator = new(string)
							}
							*p.Discriminator = *p.oneOfType400.ObjectType_
							if nil == p.ObjectType_ {
								p.ObjectType_ = new(string)
							}
							*p.ObjectType_ = *p.oneOfType400.ObjectType_
							return nil
						}
					}
				}
			}
		}
		// Check if this field name exists in the map (handles nested structure)
		if nestedMap, ok := rawMap["ObjectType_"].(map[string]interface{}); ok {
			// Check for "value" wrapper
			if valueData, ok := nestedMap["value"]; ok {
				valueJSON, marshalErr := json.Marshal(valueData)
				if marshalErr == nil {
					vOneOfType31013 := new(LicenseKey)
					var unmarshalErr error
					// Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
					unmarshalErr = json.Unmarshal(valueJSON, vOneOfType31013)
					if unmarshalErr == nil {
						// For struct items, verify the ObjectType matches
						if vOneOfType31013.ObjectType_ != nil && "licensing.v4.config.LicenseKey" == *vOneOfType31013.ObjectType_ {
							if nil == p.oneOfType31013 {
								p.oneOfType31013 = new(LicenseKey)
							}
							*p.oneOfType31013 = *vOneOfType31013
							if nil == p.Discriminator {
								p.Discriminator = new(string)
							}
							*p.Discriminator = *p.oneOfType31013.ObjectType_
							if nil == p.ObjectType_ {
								p.ObjectType_ = new(string)
							}
							*p.ObjectType_ = *p.oneOfType31013.ObjectType_
							return nil
						}
					}
				}
			}
		}
	}

	// Fallback: try direct unmarshalling (for non-nested structures)
	vOneOfType401 := new(LicenseKeyProjection)
	if err := json.Unmarshal(b, vOneOfType401); err == nil {
		if vOneOfType401.ObjectType_ != nil && "licensing.v4.config.LicenseKeyProjection" == *vOneOfType401.ObjectType_ {
			if nil == p.oneOfType401 {
				p.oneOfType401 = new(LicenseKeyProjection)
			}
			*p.oneOfType401 = *vOneOfType401
			if nil == p.Discriminator {
				p.Discriminator = new(string)
			}
			*p.Discriminator = *p.oneOfType401.ObjectType_
			if nil == p.ObjectType_ {
				p.ObjectType_ = new(string)
			}
			*p.ObjectType_ = *p.oneOfType401.ObjectType_
			return nil
		}
	}
	vOneOfType400 := new(import1.ErrorResponse)
	if err := json.Unmarshal(b, vOneOfType400); err == nil {
		if vOneOfType400.ObjectType_ != nil && "licensing.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
			if nil == p.oneOfType400 {
				p.oneOfType400 = new(import1.ErrorResponse)
			}
			*p.oneOfType400 = *vOneOfType400
			if nil == p.Discriminator {
				p.Discriminator = new(string)
			}
			*p.Discriminator = *p.oneOfType400.ObjectType_
			if nil == p.ObjectType_ {
				p.ObjectType_ = new(string)
			}
			*p.ObjectType_ = *p.oneOfType400.ObjectType_
			return nil
		}
	}
	vOneOfType31013 := new(LicenseKey)
	if err := json.Unmarshal(b, vOneOfType31013); err == nil {
		if vOneOfType31013.ObjectType_ != nil && "licensing.v4.config.LicenseKey" == *vOneOfType31013.ObjectType_ {
			if nil == p.oneOfType31013 {
				p.oneOfType31013 = new(LicenseKey)
			}
			*p.oneOfType31013 = *vOneOfType31013
			if nil == p.Discriminator {
				p.Discriminator = new(string)
			}
			*p.Discriminator = *p.oneOfType31013.ObjectType_
			if nil == p.ObjectType_ {
				p.ObjectType_ = new(string)
			}
			*p.ObjectType_ = *p.oneOfType31013.ObjectType_
			return nil
		}
	}
	// Store raw when no known variant matched
	var unknownRaw map[string]interface{}
	if err := json.Unmarshal(b, &unknownRaw); err == nil {
		p.UnknownValue_ = unknownRaw
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		if ot, ok := unknownRaw["$objectType"].(string); ok && ot != "" {
			*p.Discriminator = ot
		} else {
			*p.Discriminator = "UNKNOWN"
		}
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = *p.Discriminator
		return nil
	}
	return errors.New(fmt.Sprintf("Unable to unmarshal for OneOfGetLicenseKeyApiResponseData"))
}

func (p *OneOfGetLicenseKeyApiResponseData) MarshalJSON() ([]byte, error) {
	if p.UnknownValue_ != nil {
		return json.Marshal(p.UnknownValue_)
	}
	if p.oneOfType401 != nil && *p.oneOfType401.ObjectType_ == *p.Discriminator {
		return json.Marshal(p.oneOfType401)
	}
	if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
		return json.Marshal(p.oneOfType400)
	}
	if p.oneOfType31013 != nil && *p.oneOfType31013.ObjectType_ == *p.Discriminator {
		return json.Marshal(p.oneOfType31013)
	}
	return nil, errors.New("No value to marshal for OneOfGetLicenseKeyApiResponseData")
}

type OneOfListAllowancesApiResponseData struct {
	Discriminator  *string                `json:"-"`
	ObjectType_    *string                `json:"-"`
	oneOfType400   *import1.ErrorResponse `json:"-"`
	oneOfType401   []AllowanceProjection  `json:"-"`
	oneOfType21012 []Allowance            `json:"-"`
	// Holds data with unknown oneOf types
	UnknownValue_ interface{} `json:"-"`
}

func NewOneOfListAllowancesApiResponseData() *OneOfListAllowancesApiResponseData {
	p := new(OneOfListAllowancesApiResponseData)
	p.Discriminator = new(string)
	p.ObjectType_ = new(string)
	return p
}

func (p *OneOfListAllowancesApiResponseData) SetValue(v interface{}) error {
	if nil == p {
		return errors.New(fmt.Sprintf("OneOfListAllowancesApiResponseData is nil"))
	}
	switch v.(type) {
	case import1.ErrorResponse:
		if nil == p.oneOfType400 {
			p.oneOfType400 = new(import1.ErrorResponse)
		}
		*p.oneOfType400 = v.(import1.ErrorResponse)
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		*p.Discriminator = *p.oneOfType400.ObjectType_
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = *p.oneOfType400.ObjectType_
	case []AllowanceProjection:
		p.oneOfType401 = v.([]AllowanceProjection)
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		*p.Discriminator = "List<licensing.v4.config.AllowanceProjection>"
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = "List<licensing.v4.config.AllowanceProjection>"
	case []Allowance:
		p.oneOfType21012 = v.([]Allowance)
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		*p.Discriminator = "List<licensing.v4.config.Allowance>"
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = "List<licensing.v4.config.Allowance>"
	default:
		return errors.New(fmt.Sprintf("%T(%v) is not expected type", v, v))
	}
	return nil
}

func (p *OneOfListAllowancesApiResponseData) GetValue() interface{} {
	if p.UnknownValue_ != nil {
		return p.UnknownValue_
	}
	if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
		return *p.oneOfType400
	}
	if "List<licensing.v4.config.AllowanceProjection>" == *p.Discriminator {
		return p.oneOfType401
	}
	if "List<licensing.v4.config.Allowance>" == *p.Discriminator {
		return p.oneOfType21012
	}
	return nil
}

func (p *OneOfListAllowancesApiResponseData) UnmarshalJSON(b []byte) error {
	p.UnknownValue_ = nil
	// Try to handle nested structure like {"": {"value": {...}}}
	// This recursively unwraps {"field": {"value": {...}}} patterns for nested oneOf fields
	var rawMap map[string]interface{}
	if err := json.Unmarshal(b, &rawMap); err == nil {
		// Check if this field name exists in the map (handles nested structure)
		if nestedMap, ok := rawMap["ObjectType_"].(map[string]interface{}); ok {
			// Check for "value" wrapper
			if valueData, ok := nestedMap["value"]; ok {
				valueJSON, marshalErr := json.Marshal(valueData)
				if marshalErr == nil {
					vOneOfType400 := new(import1.ErrorResponse)
					var unmarshalErr error
					// Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
					unmarshalErr = json.Unmarshal(valueJSON, vOneOfType400)
					if unmarshalErr == nil {
						// For struct items, verify the ObjectType matches
						if vOneOfType400.ObjectType_ != nil && "licensing.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
							if nil == p.oneOfType400 {
								p.oneOfType400 = new(import1.ErrorResponse)
							}
							*p.oneOfType400 = *vOneOfType400
							if nil == p.Discriminator {
								p.Discriminator = new(string)
							}
							*p.Discriminator = *p.oneOfType400.ObjectType_
							if nil == p.ObjectType_ {
								p.ObjectType_ = new(string)
							}
							*p.ObjectType_ = *p.oneOfType400.ObjectType_
							return nil
						}
					}
				}
			}
		}
		// Check if this field name exists in the map (handles nested structure)
		if nestedMap, ok := rawMap["List<licensing.v4.config.AllowanceProjection>"].(map[string]interface{}); ok {
			// Check for "value" wrapper
			if valueData, ok := nestedMap["value"]; ok {
				valueJSON, marshalErr := json.Marshal(valueData)
				if marshalErr == nil {
					vOneOfType401 := new([]AllowanceProjection)
					var unmarshalErr error
					// Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
					unmarshalErr = json.Unmarshal(valueJSON, vOneOfType401)
					if unmarshalErr == nil {
						// For arrays, verify the array item ObjectType matches
						if vOneOfType401 == nil || len(*vOneOfType401) == 0 || ((*vOneOfType401)[0].ObjectType_ != nil && "licensing.v4.config.AllowanceProjection" == *((*vOneOfType401)[0].ObjectType_)) {
							p.oneOfType401 = *vOneOfType401
							if nil == p.Discriminator {
								p.Discriminator = new(string)
							}
							*p.Discriminator = "List<licensing.v4.config.AllowanceProjection>"
							if nil == p.ObjectType_ {
								p.ObjectType_ = new(string)
							}
							*p.ObjectType_ = "List<licensing.v4.config.AllowanceProjection>"
							return nil
						}
					}
				}
			}
		}
		// Check if this field name exists in the map (handles nested structure)
		if nestedMap, ok := rawMap["List<licensing.v4.config.Allowance>"].(map[string]interface{}); ok {
			// Check for "value" wrapper
			if valueData, ok := nestedMap["value"]; ok {
				valueJSON, marshalErr := json.Marshal(valueData)
				if marshalErr == nil {
					vOneOfType21012 := new([]Allowance)
					var unmarshalErr error
					// Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
					unmarshalErr = json.Unmarshal(valueJSON, vOneOfType21012)
					if unmarshalErr == nil {
						// For arrays, verify the array item ObjectType matches
						if vOneOfType21012 == nil || len(*vOneOfType21012) == 0 || ((*vOneOfType21012)[0].ObjectType_ != nil && "licensing.v4.config.Allowance" == *((*vOneOfType21012)[0].ObjectType_)) {
							p.oneOfType21012 = *vOneOfType21012
							if nil == p.Discriminator {
								p.Discriminator = new(string)
							}
							*p.Discriminator = "List<licensing.v4.config.Allowance>"
							if nil == p.ObjectType_ {
								p.ObjectType_ = new(string)
							}
							*p.ObjectType_ = "List<licensing.v4.config.Allowance>"
							return nil
						}
					}
				}
			}
		}
	}

	// Fallback: try direct unmarshalling (for non-nested structures)
	vOneOfType400 := new(import1.ErrorResponse)
	if err := json.Unmarshal(b, vOneOfType400); err == nil {
		if vOneOfType400.ObjectType_ != nil && "licensing.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
			if nil == p.oneOfType400 {
				p.oneOfType400 = new(import1.ErrorResponse)
			}
			*p.oneOfType400 = *vOneOfType400
			if nil == p.Discriminator {
				p.Discriminator = new(string)
			}
			*p.Discriminator = *p.oneOfType400.ObjectType_
			if nil == p.ObjectType_ {
				p.ObjectType_ = new(string)
			}
			*p.ObjectType_ = *p.oneOfType400.ObjectType_
			return nil
		}
	}
	vOneOfType401 := new([]AllowanceProjection)
	if err := json.Unmarshal(b, vOneOfType401); err == nil {
		if len(*vOneOfType401) == 0 || (vOneOfType401 != nil && (*vOneOfType401)[0].ObjectType_ != nil && "licensing.v4.config.AllowanceProjection" == *((*vOneOfType401)[0].ObjectType_)) {
			p.oneOfType401 = *vOneOfType401
			if nil == p.Discriminator {
				p.Discriminator = new(string)
			}
			*p.Discriminator = "List<licensing.v4.config.AllowanceProjection>"
			if nil == p.ObjectType_ {
				p.ObjectType_ = new(string)
			}
			*p.ObjectType_ = "List<licensing.v4.config.AllowanceProjection>"
			return nil
		}
	}
	vOneOfType21012 := new([]Allowance)
	if err := json.Unmarshal(b, vOneOfType21012); err == nil {
		if len(*vOneOfType21012) == 0 || (vOneOfType21012 != nil && (*vOneOfType21012)[0].ObjectType_ != nil && "licensing.v4.config.Allowance" == *((*vOneOfType21012)[0].ObjectType_)) {
			p.oneOfType21012 = *vOneOfType21012
			if nil == p.Discriminator {
				p.Discriminator = new(string)
			}
			*p.Discriminator = "List<licensing.v4.config.Allowance>"
			if nil == p.ObjectType_ {
				p.ObjectType_ = new(string)
			}
			*p.ObjectType_ = "List<licensing.v4.config.Allowance>"
			return nil
		}
	}
	// Store raw when no known variant matched
	var unknownRaw map[string]interface{}
	if err := json.Unmarshal(b, &unknownRaw); err == nil {
		p.UnknownValue_ = unknownRaw
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		if ot, ok := unknownRaw["$objectType"].(string); ok && ot != "" {
			*p.Discriminator = ot
		} else {
			*p.Discriminator = "UNKNOWN"
		}
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = *p.Discriminator
		return nil
	}
	return errors.New(fmt.Sprintf("Unable to unmarshal for OneOfListAllowancesApiResponseData"))
}

func (p *OneOfListAllowancesApiResponseData) MarshalJSON() ([]byte, error) {
	if p.UnknownValue_ != nil {
		return json.Marshal(p.UnknownValue_)
	}
	if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
		return json.Marshal(p.oneOfType400)
	}
	if "List<licensing.v4.config.AllowanceProjection>" == *p.Discriminator {
		return json.Marshal(p.oneOfType401)
	}
	if "List<licensing.v4.config.Allowance>" == *p.Discriminator {
		return json.Marshal(p.oneOfType21012)
	}
	return nil, errors.New("No value to marshal for OneOfListAllowancesApiResponseData")
}

type OneOfSyncLicenseStateApiResponseData struct {
	Discriminator  *string                `json:"-"`
	ObjectType_    *string                `json:"-"`
	oneOfType21017 *import3.TaskReference `json:"-"`
	oneOfType400   *import1.ErrorResponse `json:"-"`
	// Holds data with unknown oneOf types
	UnknownValue_ interface{} `json:"-"`
}

func NewOneOfSyncLicenseStateApiResponseData() *OneOfSyncLicenseStateApiResponseData {
	p := new(OneOfSyncLicenseStateApiResponseData)
	p.Discriminator = new(string)
	p.ObjectType_ = new(string)
	return p
}

func (p *OneOfSyncLicenseStateApiResponseData) SetValue(v interface{}) error {
	if nil == p {
		return errors.New(fmt.Sprintf("OneOfSyncLicenseStateApiResponseData is nil"))
	}
	switch v.(type) {
	case import3.TaskReference:
		if nil == p.oneOfType21017 {
			p.oneOfType21017 = new(import3.TaskReference)
		}
		*p.oneOfType21017 = v.(import3.TaskReference)
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		*p.Discriminator = *p.oneOfType21017.ObjectType_
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = *p.oneOfType21017.ObjectType_
	case import1.ErrorResponse:
		if nil == p.oneOfType400 {
			p.oneOfType400 = new(import1.ErrorResponse)
		}
		*p.oneOfType400 = v.(import1.ErrorResponse)
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		*p.Discriminator = *p.oneOfType400.ObjectType_
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = *p.oneOfType400.ObjectType_
	default:
		return errors.New(fmt.Sprintf("%T(%v) is not expected type", v, v))
	}
	return nil
}

func (p *OneOfSyncLicenseStateApiResponseData) GetValue() interface{} {
	if p.UnknownValue_ != nil {
		return p.UnknownValue_
	}
	if p.oneOfType21017 != nil && *p.oneOfType21017.ObjectType_ == *p.Discriminator {
		return *p.oneOfType21017
	}
	if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
		return *p.oneOfType400
	}
	return nil
}

func (p *OneOfSyncLicenseStateApiResponseData) UnmarshalJSON(b []byte) error {
	p.UnknownValue_ = nil
	// Try to handle nested structure like {"": {"value": {...}}}
	// This recursively unwraps {"field": {"value": {...}}} patterns for nested oneOf fields
	var rawMap map[string]interface{}
	if err := json.Unmarshal(b, &rawMap); err == nil {
		// Check if this field name exists in the map (handles nested structure)
		if nestedMap, ok := rawMap["ObjectType_"].(map[string]interface{}); ok {
			// Check for "value" wrapper
			if valueData, ok := nestedMap["value"]; ok {
				valueJSON, marshalErr := json.Marshal(valueData)
				if marshalErr == nil {
					vOneOfType21017 := new(import3.TaskReference)
					var unmarshalErr error
					// Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
					unmarshalErr = json.Unmarshal(valueJSON, vOneOfType21017)
					if unmarshalErr == nil {
						// For struct items, verify the ObjectType matches
						if vOneOfType21017.ObjectType_ != nil && "prism.v4.config.TaskReference" == *vOneOfType21017.ObjectType_ {
							if nil == p.oneOfType21017 {
								p.oneOfType21017 = new(import3.TaskReference)
							}
							*p.oneOfType21017 = *vOneOfType21017
							if nil == p.Discriminator {
								p.Discriminator = new(string)
							}
							*p.Discriminator = *p.oneOfType21017.ObjectType_
							if nil == p.ObjectType_ {
								p.ObjectType_ = new(string)
							}
							*p.ObjectType_ = *p.oneOfType21017.ObjectType_
							return nil
						}
					}
				}
			}
		}
		// Check if this field name exists in the map (handles nested structure)
		if nestedMap, ok := rawMap["ObjectType_"].(map[string]interface{}); ok {
			// Check for "value" wrapper
			if valueData, ok := nestedMap["value"]; ok {
				valueJSON, marshalErr := json.Marshal(valueData)
				if marshalErr == nil {
					vOneOfType400 := new(import1.ErrorResponse)
					var unmarshalErr error
					// Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
					unmarshalErr = json.Unmarshal(valueJSON, vOneOfType400)
					if unmarshalErr == nil {
						// For struct items, verify the ObjectType matches
						if vOneOfType400.ObjectType_ != nil && "licensing.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
							if nil == p.oneOfType400 {
								p.oneOfType400 = new(import1.ErrorResponse)
							}
							*p.oneOfType400 = *vOneOfType400
							if nil == p.Discriminator {
								p.Discriminator = new(string)
							}
							*p.Discriminator = *p.oneOfType400.ObjectType_
							if nil == p.ObjectType_ {
								p.ObjectType_ = new(string)
							}
							*p.ObjectType_ = *p.oneOfType400.ObjectType_
							return nil
						}
					}
				}
			}
		}
	}

	// Fallback: try direct unmarshalling (for non-nested structures)
	vOneOfType21017 := new(import3.TaskReference)
	if err := json.Unmarshal(b, vOneOfType21017); err == nil {
		if vOneOfType21017.ObjectType_ != nil && "prism.v4.config.TaskReference" == *vOneOfType21017.ObjectType_ {
			if nil == p.oneOfType21017 {
				p.oneOfType21017 = new(import3.TaskReference)
			}
			*p.oneOfType21017 = *vOneOfType21017
			if nil == p.Discriminator {
				p.Discriminator = new(string)
			}
			*p.Discriminator = *p.oneOfType21017.ObjectType_
			if nil == p.ObjectType_ {
				p.ObjectType_ = new(string)
			}
			*p.ObjectType_ = *p.oneOfType21017.ObjectType_
			return nil
		}
	}
	vOneOfType400 := new(import1.ErrorResponse)
	if err := json.Unmarshal(b, vOneOfType400); err == nil {
		if vOneOfType400.ObjectType_ != nil && "licensing.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
			if nil == p.oneOfType400 {
				p.oneOfType400 = new(import1.ErrorResponse)
			}
			*p.oneOfType400 = *vOneOfType400
			if nil == p.Discriminator {
				p.Discriminator = new(string)
			}
			*p.Discriminator = *p.oneOfType400.ObjectType_
			if nil == p.ObjectType_ {
				p.ObjectType_ = new(string)
			}
			*p.ObjectType_ = *p.oneOfType400.ObjectType_
			return nil
		}
	}
	// Store raw when no known variant matched
	var unknownRaw map[string]interface{}
	if err := json.Unmarshal(b, &unknownRaw); err == nil {
		p.UnknownValue_ = unknownRaw
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		if ot, ok := unknownRaw["$objectType"].(string); ok && ot != "" {
			*p.Discriminator = ot
		} else {
			*p.Discriminator = "UNKNOWN"
		}
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = *p.Discriminator
		return nil
	}
	return errors.New(fmt.Sprintf("Unable to unmarshal for OneOfSyncLicenseStateApiResponseData"))
}

func (p *OneOfSyncLicenseStateApiResponseData) MarshalJSON() ([]byte, error) {
	if p.UnknownValue_ != nil {
		return json.Marshal(p.UnknownValue_)
	}
	if p.oneOfType21017 != nil && *p.oneOfType21017.ObjectType_ == *p.Discriminator {
		return json.Marshal(p.oneOfType21017)
	}
	if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
		return json.Marshal(p.oneOfType400)
	}
	return nil, errors.New("No value to marshal for OneOfSyncLicenseStateApiResponseData")
}

type OneOfDeleteLicenseKeyApiResponseData struct {
	Discriminator  *string                `json:"-"`
	ObjectType_    *string                `json:"-"`
	oneOfType400   *import1.ErrorResponse `json:"-"`
	oneOfType31011 *interface{}           `json:"-"`
	// Holds data with unknown oneOf types
	UnknownValue_ interface{} `json:"-"`
}

func NewOneOfDeleteLicenseKeyApiResponseData() *OneOfDeleteLicenseKeyApiResponseData {
	p := new(OneOfDeleteLicenseKeyApiResponseData)
	p.Discriminator = new(string)
	p.ObjectType_ = new(string)
	return p
}

func (p *OneOfDeleteLicenseKeyApiResponseData) SetValue(v interface{}) error {
	if nil == p {
		return errors.New(fmt.Sprintf("OneOfDeleteLicenseKeyApiResponseData is nil"))
	}
	if nil == v {
		if nil == p.oneOfType31011 {
			p.oneOfType31011 = new(interface{})
		}
		*p.oneOfType31011 = nil
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		*p.Discriminator = "EMPTY"
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = "EMPTY"
		return nil
	}
	switch v.(type) {
	case import1.ErrorResponse:
		if nil == p.oneOfType400 {
			p.oneOfType400 = new(import1.ErrorResponse)
		}
		*p.oneOfType400 = v.(import1.ErrorResponse)
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		*p.Discriminator = *p.oneOfType400.ObjectType_
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = *p.oneOfType400.ObjectType_
	default:
		return errors.New(fmt.Sprintf("%T(%v) is not expected type", v, v))
	}
	return nil
}

func (p *OneOfDeleteLicenseKeyApiResponseData) GetValue() interface{} {
	if p.UnknownValue_ != nil {
		return p.UnknownValue_
	}
	if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
		return *p.oneOfType400
	}
	if "EMPTY" == *p.Discriminator {
		return *p.oneOfType31011
	}
	return nil
}

func (p *OneOfDeleteLicenseKeyApiResponseData) UnmarshalJSON(b []byte) error {
	vOneOfType31011 := new(interface{})
	if err := json.Unmarshal(b, vOneOfType31011); err == nil {
		if nil == *vOneOfType31011 {
			if nil == p.oneOfType31011 {
				p.oneOfType31011 = new(interface{})
			}
			*p.oneOfType31011 = nil
			if nil == p.Discriminator {
				p.Discriminator = new(string)
			}
			*p.Discriminator = "EMPTY"
			if nil == p.ObjectType_ {
				p.ObjectType_ = new(string)
			}
			*p.ObjectType_ = "EMPTY"
			return nil
		}
	}
	p.UnknownValue_ = nil
	// Try to handle nested structure like {"": {"value": {...}}}
	// This recursively unwraps {"field": {"value": {...}}} patterns for nested oneOf fields
	var rawMap map[string]interface{}
	if err := json.Unmarshal(b, &rawMap); err == nil {
		// Check if this field name exists in the map (handles nested structure)
		if nestedMap, ok := rawMap["ObjectType_"].(map[string]interface{}); ok {
			// Check for "value" wrapper
			if valueData, ok := nestedMap["value"]; ok {
				valueJSON, marshalErr := json.Marshal(valueData)
				if marshalErr == nil {
					vOneOfType400 := new(import1.ErrorResponse)
					var unmarshalErr error
					// Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
					unmarshalErr = json.Unmarshal(valueJSON, vOneOfType400)
					if unmarshalErr == nil {
						// For struct items, verify the ObjectType matches
						if vOneOfType400.ObjectType_ != nil && "licensing.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
							if nil == p.oneOfType400 {
								p.oneOfType400 = new(import1.ErrorResponse)
							}
							*p.oneOfType400 = *vOneOfType400
							if nil == p.Discriminator {
								p.Discriminator = new(string)
							}
							*p.Discriminator = *p.oneOfType400.ObjectType_
							if nil == p.ObjectType_ {
								p.ObjectType_ = new(string)
							}
							*p.ObjectType_ = *p.oneOfType400.ObjectType_
							return nil
						}
					}
				}
			}
		}
	}

	// Fallback: try direct unmarshalling (for non-nested structures)
	vOneOfType400 := new(import1.ErrorResponse)
	if err := json.Unmarshal(b, vOneOfType400); err == nil {
		if vOneOfType400.ObjectType_ != nil && "licensing.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
			if nil == p.oneOfType400 {
				p.oneOfType400 = new(import1.ErrorResponse)
			}
			*p.oneOfType400 = *vOneOfType400
			if nil == p.Discriminator {
				p.Discriminator = new(string)
			}
			*p.Discriminator = *p.oneOfType400.ObjectType_
			if nil == p.ObjectType_ {
				p.ObjectType_ = new(string)
			}
			*p.ObjectType_ = *p.oneOfType400.ObjectType_
			return nil
		}
	}
	// Store raw when no known variant matched
	var unknownRaw map[string]interface{}
	if err := json.Unmarshal(b, &unknownRaw); err == nil {
		p.UnknownValue_ = unknownRaw
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		if ot, ok := unknownRaw["$objectType"].(string); ok && ot != "" {
			*p.Discriminator = ot
		} else {
			*p.Discriminator = "UNKNOWN"
		}
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = *p.Discriminator
		return nil
	}
	return errors.New(fmt.Sprintf("Unable to unmarshal for OneOfDeleteLicenseKeyApiResponseData"))
}

func (p *OneOfDeleteLicenseKeyApiResponseData) MarshalJSON() ([]byte, error) {
	if p.UnknownValue_ != nil {
		return json.Marshal(p.UnknownValue_)
	}
	if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
		return json.Marshal(p.oneOfType400)
	}
	if "EMPTY" == *p.Discriminator {
		return json.Marshal(p.oneOfType31011)
	}
	return nil, errors.New("No value to marshal for OneOfDeleteLicenseKeyApiResponseData")
}

type OneOfListSettingsApiResponseData struct {
	Discriminator  *string                `json:"-"`
	ObjectType_    *string                `json:"-"`
	oneOfType21005 []Setting              `json:"-"`
	oneOfType400   *import1.ErrorResponse `json:"-"`
	// Holds data with unknown oneOf types
	UnknownValue_ interface{} `json:"-"`
}

func NewOneOfListSettingsApiResponseData() *OneOfListSettingsApiResponseData {
	p := new(OneOfListSettingsApiResponseData)
	p.Discriminator = new(string)
	p.ObjectType_ = new(string)
	return p
}

func (p *OneOfListSettingsApiResponseData) SetValue(v interface{}) error {
	if nil == p {
		return errors.New(fmt.Sprintf("OneOfListSettingsApiResponseData is nil"))
	}
	switch v.(type) {
	case []Setting:
		p.oneOfType21005 = v.([]Setting)
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		*p.Discriminator = "List<licensing.v4.config.Setting>"
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = "List<licensing.v4.config.Setting>"
	case import1.ErrorResponse:
		if nil == p.oneOfType400 {
			p.oneOfType400 = new(import1.ErrorResponse)
		}
		*p.oneOfType400 = v.(import1.ErrorResponse)
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		*p.Discriminator = *p.oneOfType400.ObjectType_
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = *p.oneOfType400.ObjectType_
	default:
		return errors.New(fmt.Sprintf("%T(%v) is not expected type", v, v))
	}
	return nil
}

func (p *OneOfListSettingsApiResponseData) GetValue() interface{} {
	if p.UnknownValue_ != nil {
		return p.UnknownValue_
	}
	if "List<licensing.v4.config.Setting>" == *p.Discriminator {
		return p.oneOfType21005
	}
	if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
		return *p.oneOfType400
	}
	return nil
}

func (p *OneOfListSettingsApiResponseData) UnmarshalJSON(b []byte) error {
	p.UnknownValue_ = nil
	// Try to handle nested structure like {"": {"value": {...}}}
	// This recursively unwraps {"field": {"value": {...}}} patterns for nested oneOf fields
	var rawMap map[string]interface{}
	if err := json.Unmarshal(b, &rawMap); err == nil {
		// Check if this field name exists in the map (handles nested structure)
		if nestedMap, ok := rawMap["List<licensing.v4.config.Setting>"].(map[string]interface{}); ok {
			// Check for "value" wrapper
			if valueData, ok := nestedMap["value"]; ok {
				valueJSON, marshalErr := json.Marshal(valueData)
				if marshalErr == nil {
					vOneOfType21005 := new([]Setting)
					var unmarshalErr error
					// Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
					unmarshalErr = json.Unmarshal(valueJSON, vOneOfType21005)
					if unmarshalErr == nil {
						// For arrays, verify the array item ObjectType matches
						if vOneOfType21005 == nil || len(*vOneOfType21005) == 0 || ((*vOneOfType21005)[0].ObjectType_ != nil && "licensing.v4.config.Setting" == *((*vOneOfType21005)[0].ObjectType_)) {
							p.oneOfType21005 = *vOneOfType21005
							if nil == p.Discriminator {
								p.Discriminator = new(string)
							}
							*p.Discriminator = "List<licensing.v4.config.Setting>"
							if nil == p.ObjectType_ {
								p.ObjectType_ = new(string)
							}
							*p.ObjectType_ = "List<licensing.v4.config.Setting>"
							return nil
						}
					}
				}
			}
		}
		// Check if this field name exists in the map (handles nested structure)
		if nestedMap, ok := rawMap["ObjectType_"].(map[string]interface{}); ok {
			// Check for "value" wrapper
			if valueData, ok := nestedMap["value"]; ok {
				valueJSON, marshalErr := json.Marshal(valueData)
				if marshalErr == nil {
					vOneOfType400 := new(import1.ErrorResponse)
					var unmarshalErr error
					// Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
					unmarshalErr = json.Unmarshal(valueJSON, vOneOfType400)
					if unmarshalErr == nil {
						// For struct items, verify the ObjectType matches
						if vOneOfType400.ObjectType_ != nil && "licensing.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
							if nil == p.oneOfType400 {
								p.oneOfType400 = new(import1.ErrorResponse)
							}
							*p.oneOfType400 = *vOneOfType400
							if nil == p.Discriminator {
								p.Discriminator = new(string)
							}
							*p.Discriminator = *p.oneOfType400.ObjectType_
							if nil == p.ObjectType_ {
								p.ObjectType_ = new(string)
							}
							*p.ObjectType_ = *p.oneOfType400.ObjectType_
							return nil
						}
					}
				}
			}
		}
	}

	// Fallback: try direct unmarshalling (for non-nested structures)
	vOneOfType21005 := new([]Setting)
	if err := json.Unmarshal(b, vOneOfType21005); err == nil {
		if len(*vOneOfType21005) == 0 || (vOneOfType21005 != nil && (*vOneOfType21005)[0].ObjectType_ != nil && "licensing.v4.config.Setting" == *((*vOneOfType21005)[0].ObjectType_)) {
			p.oneOfType21005 = *vOneOfType21005
			if nil == p.Discriminator {
				p.Discriminator = new(string)
			}
			*p.Discriminator = "List<licensing.v4.config.Setting>"
			if nil == p.ObjectType_ {
				p.ObjectType_ = new(string)
			}
			*p.ObjectType_ = "List<licensing.v4.config.Setting>"
			return nil
		}
	}
	vOneOfType400 := new(import1.ErrorResponse)
	if err := json.Unmarshal(b, vOneOfType400); err == nil {
		if vOneOfType400.ObjectType_ != nil && "licensing.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
			if nil == p.oneOfType400 {
				p.oneOfType400 = new(import1.ErrorResponse)
			}
			*p.oneOfType400 = *vOneOfType400
			if nil == p.Discriminator {
				p.Discriminator = new(string)
			}
			*p.Discriminator = *p.oneOfType400.ObjectType_
			if nil == p.ObjectType_ {
				p.ObjectType_ = new(string)
			}
			*p.ObjectType_ = *p.oneOfType400.ObjectType_
			return nil
		}
	}
	// Store raw when no known variant matched
	var unknownRaw map[string]interface{}
	if err := json.Unmarshal(b, &unknownRaw); err == nil {
		p.UnknownValue_ = unknownRaw
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		if ot, ok := unknownRaw["$objectType"].(string); ok && ot != "" {
			*p.Discriminator = ot
		} else {
			*p.Discriminator = "UNKNOWN"
		}
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = *p.Discriminator
		return nil
	}
	return errors.New(fmt.Sprintf("Unable to unmarshal for OneOfListSettingsApiResponseData"))
}

func (p *OneOfListSettingsApiResponseData) MarshalJSON() ([]byte, error) {
	if p.UnknownValue_ != nil {
		return json.Marshal(p.UnknownValue_)
	}
	if "List<licensing.v4.config.Setting>" == *p.Discriminator {
		return json.Marshal(p.oneOfType21005)
	}
	if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
		return json.Marshal(p.oneOfType400)
	}
	return nil, errors.New("No value to marshal for OneOfListSettingsApiResponseData")
}

type OneOfUploadLicenseSummaryFileApiResponseData struct {
	Discriminator *string                `json:"-"`
	ObjectType_   *string                `json:"-"`
	oneOfType2080 *string                `json:"-"`
	oneOfType400  *import1.ErrorResponse `json:"-"`
	// Holds data with unknown oneOf types
	UnknownValue_ interface{} `json:"-"`
}

func NewOneOfUploadLicenseSummaryFileApiResponseData() *OneOfUploadLicenseSummaryFileApiResponseData {
	p := new(OneOfUploadLicenseSummaryFileApiResponseData)
	p.Discriminator = new(string)
	p.ObjectType_ = new(string)
	return p
}

func (p *OneOfUploadLicenseSummaryFileApiResponseData) SetValue(v interface{}) error {
	if nil == p {
		return errors.New(fmt.Sprintf("OneOfUploadLicenseSummaryFileApiResponseData is nil"))
	}
	switch v.(type) {
	case string:
		if nil == p.oneOfType2080 {
			p.oneOfType2080 = new(string)
		}
		*p.oneOfType2080 = v.(string)
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		*p.Discriminator = "String"
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = "String"
	case import1.ErrorResponse:
		if nil == p.oneOfType400 {
			p.oneOfType400 = new(import1.ErrorResponse)
		}
		*p.oneOfType400 = v.(import1.ErrorResponse)
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		*p.Discriminator = *p.oneOfType400.ObjectType_
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = *p.oneOfType400.ObjectType_
	default:
		return errors.New(fmt.Sprintf("%T(%v) is not expected type", v, v))
	}
	return nil
}

func (p *OneOfUploadLicenseSummaryFileApiResponseData) GetValue() interface{} {
	if p.UnknownValue_ != nil {
		return p.UnknownValue_
	}
	if "String" == *p.Discriminator {
		return *p.oneOfType2080
	}
	if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
		return *p.oneOfType400
	}
	return nil
}

func (p *OneOfUploadLicenseSummaryFileApiResponseData) UnmarshalJSON(b []byte) error {
	p.UnknownValue_ = nil
	// Try to handle nested structure like {"": {"value": {...}}}
	// This recursively unwraps {"field": {"value": {...}}} patterns for nested oneOf fields
	var rawMap map[string]interface{}
	if err := json.Unmarshal(b, &rawMap); err == nil {
		// Check if this field name exists in the map (handles nested structure)
		if nestedMap, ok := rawMap["String"].(map[string]interface{}); ok {
			// Check for "value" wrapper
			if valueData, ok := nestedMap["value"]; ok {
				valueJSON, marshalErr := json.Marshal(valueData)
				if marshalErr == nil {
					vOneOfType2080 := new(string)
					var unmarshalErr error
					// Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
					unmarshalErr = json.Unmarshal(valueJSON, vOneOfType2080)
					if unmarshalErr == nil {
						if nil == p.oneOfType2080 {
							p.oneOfType2080 = new(string)
						}
						*p.oneOfType2080 = *vOneOfType2080
						if nil == p.Discriminator {
							p.Discriminator = new(string)
						}
						*p.Discriminator = "String"
						if nil == p.ObjectType_ {
							p.ObjectType_ = new(string)
						}
						*p.ObjectType_ = "String"
						return nil
					}
				}
			}
		}
		// Check if this field name exists in the map (handles nested structure)
		if nestedMap, ok := rawMap["ObjectType_"].(map[string]interface{}); ok {
			// Check for "value" wrapper
			if valueData, ok := nestedMap["value"]; ok {
				valueJSON, marshalErr := json.Marshal(valueData)
				if marshalErr == nil {
					vOneOfType400 := new(import1.ErrorResponse)
					var unmarshalErr error
					// Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
					unmarshalErr = json.Unmarshal(valueJSON, vOneOfType400)
					if unmarshalErr == nil {
						// For struct items, verify the ObjectType matches
						if vOneOfType400.ObjectType_ != nil && "licensing.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
							if nil == p.oneOfType400 {
								p.oneOfType400 = new(import1.ErrorResponse)
							}
							*p.oneOfType400 = *vOneOfType400
							if nil == p.Discriminator {
								p.Discriminator = new(string)
							}
							*p.Discriminator = *p.oneOfType400.ObjectType_
							if nil == p.ObjectType_ {
								p.ObjectType_ = new(string)
							}
							*p.ObjectType_ = *p.oneOfType400.ObjectType_
							return nil
						}
					}
				}
			}
		}
	}

	// Fallback: try direct unmarshalling (for non-nested structures)
	vOneOfType2080 := new(string)
	if err := json.Unmarshal(b, vOneOfType2080); err == nil {
		if nil == p.oneOfType2080 {
			p.oneOfType2080 = new(string)
		}
		*p.oneOfType2080 = *vOneOfType2080
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		*p.Discriminator = "String"
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = "String"
		return nil
	}
	vOneOfType400 := new(import1.ErrorResponse)
	if err := json.Unmarshal(b, vOneOfType400); err == nil {
		if vOneOfType400.ObjectType_ != nil && "licensing.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
			if nil == p.oneOfType400 {
				p.oneOfType400 = new(import1.ErrorResponse)
			}
			*p.oneOfType400 = *vOneOfType400
			if nil == p.Discriminator {
				p.Discriminator = new(string)
			}
			*p.Discriminator = *p.oneOfType400.ObjectType_
			if nil == p.ObjectType_ {
				p.ObjectType_ = new(string)
			}
			*p.ObjectType_ = *p.oneOfType400.ObjectType_
			return nil
		}
	}
	// Store raw when no known variant matched
	var unknownRaw map[string]interface{}
	if err := json.Unmarshal(b, &unknownRaw); err == nil {
		p.UnknownValue_ = unknownRaw
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		if ot, ok := unknownRaw["$objectType"].(string); ok && ot != "" {
			*p.Discriminator = ot
		} else {
			*p.Discriminator = "UNKNOWN"
		}
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = *p.Discriminator
		return nil
	}
	return errors.New(fmt.Sprintf("Unable to unmarshal for OneOfUploadLicenseSummaryFileApiResponseData"))
}

func (p *OneOfUploadLicenseSummaryFileApiResponseData) MarshalJSON() ([]byte, error) {
	if p.UnknownValue_ != nil {
		return json.Marshal(p.UnknownValue_)
	}
	if "String" == *p.Discriminator {
		return json.Marshal(p.oneOfType2080)
	}
	if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
		return json.Marshal(p.oneOfType400)
	}
	return nil, errors.New("No value to marshal for OneOfUploadLicenseSummaryFileApiResponseData")
}

type OneOfGetSettingApiResponseData struct {
	Discriminator  *string                `json:"-"`
	ObjectType_    *string                `json:"-"`
	oneOfType21023 *Setting               `json:"-"`
	oneOfType400   *import1.ErrorResponse `json:"-"`
	// Holds data with unknown oneOf types
	UnknownValue_ interface{} `json:"-"`
}

func NewOneOfGetSettingApiResponseData() *OneOfGetSettingApiResponseData {
	p := new(OneOfGetSettingApiResponseData)
	p.Discriminator = new(string)
	p.ObjectType_ = new(string)
	return p
}

func (p *OneOfGetSettingApiResponseData) SetValue(v interface{}) error {
	if nil == p {
		return errors.New(fmt.Sprintf("OneOfGetSettingApiResponseData is nil"))
	}
	switch v.(type) {
	case Setting:
		if nil == p.oneOfType21023 {
			p.oneOfType21023 = new(Setting)
		}
		*p.oneOfType21023 = v.(Setting)
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		*p.Discriminator = *p.oneOfType21023.ObjectType_
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = *p.oneOfType21023.ObjectType_
	case import1.ErrorResponse:
		if nil == p.oneOfType400 {
			p.oneOfType400 = new(import1.ErrorResponse)
		}
		*p.oneOfType400 = v.(import1.ErrorResponse)
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		*p.Discriminator = *p.oneOfType400.ObjectType_
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = *p.oneOfType400.ObjectType_
	default:
		return errors.New(fmt.Sprintf("%T(%v) is not expected type", v, v))
	}
	return nil
}

func (p *OneOfGetSettingApiResponseData) GetValue() interface{} {
	if p.UnknownValue_ != nil {
		return p.UnknownValue_
	}
	if p.oneOfType21023 != nil && *p.oneOfType21023.ObjectType_ == *p.Discriminator {
		return *p.oneOfType21023
	}
	if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
		return *p.oneOfType400
	}
	return nil
}

func (p *OneOfGetSettingApiResponseData) UnmarshalJSON(b []byte) error {
	p.UnknownValue_ = nil
	// Try to handle nested structure like {"": {"value": {...}}}
	// This recursively unwraps {"field": {"value": {...}}} patterns for nested oneOf fields
	var rawMap map[string]interface{}
	if err := json.Unmarshal(b, &rawMap); err == nil {
		// Check if this field name exists in the map (handles nested structure)
		if nestedMap, ok := rawMap["ObjectType_"].(map[string]interface{}); ok {
			// Check for "value" wrapper
			if valueData, ok := nestedMap["value"]; ok {
				valueJSON, marshalErr := json.Marshal(valueData)
				if marshalErr == nil {
					vOneOfType21023 := new(Setting)
					var unmarshalErr error
					// Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
					unmarshalErr = json.Unmarshal(valueJSON, vOneOfType21023)
					if unmarshalErr == nil {
						// For struct items, verify the ObjectType matches
						if vOneOfType21023.ObjectType_ != nil && "licensing.v4.config.Setting" == *vOneOfType21023.ObjectType_ {
							if nil == p.oneOfType21023 {
								p.oneOfType21023 = new(Setting)
							}
							*p.oneOfType21023 = *vOneOfType21023
							if nil == p.Discriminator {
								p.Discriminator = new(string)
							}
							*p.Discriminator = *p.oneOfType21023.ObjectType_
							if nil == p.ObjectType_ {
								p.ObjectType_ = new(string)
							}
							*p.ObjectType_ = *p.oneOfType21023.ObjectType_
							return nil
						}
					}
				}
			}
		}
		// Check if this field name exists in the map (handles nested structure)
		if nestedMap, ok := rawMap["ObjectType_"].(map[string]interface{}); ok {
			// Check for "value" wrapper
			if valueData, ok := nestedMap["value"]; ok {
				valueJSON, marshalErr := json.Marshal(valueData)
				if marshalErr == nil {
					vOneOfType400 := new(import1.ErrorResponse)
					var unmarshalErr error
					// Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
					unmarshalErr = json.Unmarshal(valueJSON, vOneOfType400)
					if unmarshalErr == nil {
						// For struct items, verify the ObjectType matches
						if vOneOfType400.ObjectType_ != nil && "licensing.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
							if nil == p.oneOfType400 {
								p.oneOfType400 = new(import1.ErrorResponse)
							}
							*p.oneOfType400 = *vOneOfType400
							if nil == p.Discriminator {
								p.Discriminator = new(string)
							}
							*p.Discriminator = *p.oneOfType400.ObjectType_
							if nil == p.ObjectType_ {
								p.ObjectType_ = new(string)
							}
							*p.ObjectType_ = *p.oneOfType400.ObjectType_
							return nil
						}
					}
				}
			}
		}
	}

	// Fallback: try direct unmarshalling (for non-nested structures)
	vOneOfType21023 := new(Setting)
	if err := json.Unmarshal(b, vOneOfType21023); err == nil {
		if vOneOfType21023.ObjectType_ != nil && "licensing.v4.config.Setting" == *vOneOfType21023.ObjectType_ {
			if nil == p.oneOfType21023 {
				p.oneOfType21023 = new(Setting)
			}
			*p.oneOfType21023 = *vOneOfType21023
			if nil == p.Discriminator {
				p.Discriminator = new(string)
			}
			*p.Discriminator = *p.oneOfType21023.ObjectType_
			if nil == p.ObjectType_ {
				p.ObjectType_ = new(string)
			}
			*p.ObjectType_ = *p.oneOfType21023.ObjectType_
			return nil
		}
	}
	vOneOfType400 := new(import1.ErrorResponse)
	if err := json.Unmarshal(b, vOneOfType400); err == nil {
		if vOneOfType400.ObjectType_ != nil && "licensing.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
			if nil == p.oneOfType400 {
				p.oneOfType400 = new(import1.ErrorResponse)
			}
			*p.oneOfType400 = *vOneOfType400
			if nil == p.Discriminator {
				p.Discriminator = new(string)
			}
			*p.Discriminator = *p.oneOfType400.ObjectType_
			if nil == p.ObjectType_ {
				p.ObjectType_ = new(string)
			}
			*p.ObjectType_ = *p.oneOfType400.ObjectType_
			return nil
		}
	}
	// Store raw when no known variant matched
	var unknownRaw map[string]interface{}
	if err := json.Unmarshal(b, &unknownRaw); err == nil {
		p.UnknownValue_ = unknownRaw
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		if ot, ok := unknownRaw["$objectType"].(string); ok && ot != "" {
			*p.Discriminator = ot
		} else {
			*p.Discriminator = "UNKNOWN"
		}
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = *p.Discriminator
		return nil
	}
	return errors.New(fmt.Sprintf("Unable to unmarshal for OneOfGetSettingApiResponseData"))
}

func (p *OneOfGetSettingApiResponseData) MarshalJSON() ([]byte, error) {
	if p.UnknownValue_ != nil {
		return json.Marshal(p.UnknownValue_)
	}
	if p.oneOfType21023 != nil && *p.oneOfType21023.ObjectType_ == *p.Discriminator {
		return json.Marshal(p.oneOfType21023)
	}
	if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
		return json.Marshal(p.oneOfType400)
	}
	return nil, errors.New("No value to marshal for OneOfGetSettingApiResponseData")
}

type OneOfAssociateLicenseKeysApiResponseData struct {
	Discriminator  *string                `json:"-"`
	ObjectType_    *string                `json:"-"`
	oneOfType31024 []import1.AppMessage   `json:"-"`
	oneOfType400   *import1.ErrorResponse `json:"-"`
	// Holds data with unknown oneOf types
	UnknownValue_ interface{} `json:"-"`
}

func NewOneOfAssociateLicenseKeysApiResponseData() *OneOfAssociateLicenseKeysApiResponseData {
	p := new(OneOfAssociateLicenseKeysApiResponseData)
	p.Discriminator = new(string)
	p.ObjectType_ = new(string)
	return p
}

func (p *OneOfAssociateLicenseKeysApiResponseData) SetValue(v interface{}) error {
	if nil == p {
		return errors.New(fmt.Sprintf("OneOfAssociateLicenseKeysApiResponseData is nil"))
	}
	switch v.(type) {
	case []import1.AppMessage:
		p.oneOfType31024 = v.([]import1.AppMessage)
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		*p.Discriminator = "List<licensing.v4.error.AppMessage>"
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = "List<licensing.v4.error.AppMessage>"
	case import1.ErrorResponse:
		if nil == p.oneOfType400 {
			p.oneOfType400 = new(import1.ErrorResponse)
		}
		*p.oneOfType400 = v.(import1.ErrorResponse)
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		*p.Discriminator = *p.oneOfType400.ObjectType_
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = *p.oneOfType400.ObjectType_
	default:
		return errors.New(fmt.Sprintf("%T(%v) is not expected type", v, v))
	}
	return nil
}

func (p *OneOfAssociateLicenseKeysApiResponseData) GetValue() interface{} {
	if p.UnknownValue_ != nil {
		return p.UnknownValue_
	}
	if "List<licensing.v4.error.AppMessage>" == *p.Discriminator {
		return p.oneOfType31024
	}
	if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
		return *p.oneOfType400
	}
	return nil
}

func (p *OneOfAssociateLicenseKeysApiResponseData) UnmarshalJSON(b []byte) error {
	p.UnknownValue_ = nil
	// Try to handle nested structure like {"": {"value": {...}}}
	// This recursively unwraps {"field": {"value": {...}}} patterns for nested oneOf fields
	var rawMap map[string]interface{}
	if err := json.Unmarshal(b, &rawMap); err == nil {
		// Check if this field name exists in the map (handles nested structure)
		if nestedMap, ok := rawMap["List<licensing.v4.error.AppMessage>"].(map[string]interface{}); ok {
			// Check for "value" wrapper
			if valueData, ok := nestedMap["value"]; ok {
				valueJSON, marshalErr := json.Marshal(valueData)
				if marshalErr == nil {
					vOneOfType31024 := new([]import1.AppMessage)
					var unmarshalErr error
					// Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
					unmarshalErr = json.Unmarshal(valueJSON, vOneOfType31024)
					if unmarshalErr == nil {
						// For arrays, verify the array item ObjectType matches
						if vOneOfType31024 == nil || len(*vOneOfType31024) == 0 || ((*vOneOfType31024)[0].ObjectType_ != nil && "licensing.v4.error.AppMessage" == *((*vOneOfType31024)[0].ObjectType_)) {
							p.oneOfType31024 = *vOneOfType31024
							if nil == p.Discriminator {
								p.Discriminator = new(string)
							}
							*p.Discriminator = "List<licensing.v4.error.AppMessage>"
							if nil == p.ObjectType_ {
								p.ObjectType_ = new(string)
							}
							*p.ObjectType_ = "List<licensing.v4.error.AppMessage>"
							return nil
						}
					}
				}
			}
		}
		// Check if this field name exists in the map (handles nested structure)
		if nestedMap, ok := rawMap["ObjectType_"].(map[string]interface{}); ok {
			// Check for "value" wrapper
			if valueData, ok := nestedMap["value"]; ok {
				valueJSON, marshalErr := json.Marshal(valueData)
				if marshalErr == nil {
					vOneOfType400 := new(import1.ErrorResponse)
					var unmarshalErr error
					// Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
					unmarshalErr = json.Unmarshal(valueJSON, vOneOfType400)
					if unmarshalErr == nil {
						// For struct items, verify the ObjectType matches
						if vOneOfType400.ObjectType_ != nil && "licensing.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
							if nil == p.oneOfType400 {
								p.oneOfType400 = new(import1.ErrorResponse)
							}
							*p.oneOfType400 = *vOneOfType400
							if nil == p.Discriminator {
								p.Discriminator = new(string)
							}
							*p.Discriminator = *p.oneOfType400.ObjectType_
							if nil == p.ObjectType_ {
								p.ObjectType_ = new(string)
							}
							*p.ObjectType_ = *p.oneOfType400.ObjectType_
							return nil
						}
					}
				}
			}
		}
	}

	// Fallback: try direct unmarshalling (for non-nested structures)
	vOneOfType31024 := new([]import1.AppMessage)
	if err := json.Unmarshal(b, vOneOfType31024); err == nil {
		if len(*vOneOfType31024) == 0 || (vOneOfType31024 != nil && (*vOneOfType31024)[0].ObjectType_ != nil && "licensing.v4.error.AppMessage" == *((*vOneOfType31024)[0].ObjectType_)) {
			p.oneOfType31024 = *vOneOfType31024
			if nil == p.Discriminator {
				p.Discriminator = new(string)
			}
			*p.Discriminator = "List<licensing.v4.error.AppMessage>"
			if nil == p.ObjectType_ {
				p.ObjectType_ = new(string)
			}
			*p.ObjectType_ = "List<licensing.v4.error.AppMessage>"
			return nil
		}
	}
	vOneOfType400 := new(import1.ErrorResponse)
	if err := json.Unmarshal(b, vOneOfType400); err == nil {
		if vOneOfType400.ObjectType_ != nil && "licensing.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
			if nil == p.oneOfType400 {
				p.oneOfType400 = new(import1.ErrorResponse)
			}
			*p.oneOfType400 = *vOneOfType400
			if nil == p.Discriminator {
				p.Discriminator = new(string)
			}
			*p.Discriminator = *p.oneOfType400.ObjectType_
			if nil == p.ObjectType_ {
				p.ObjectType_ = new(string)
			}
			*p.ObjectType_ = *p.oneOfType400.ObjectType_
			return nil
		}
	}
	// Store raw when no known variant matched
	var unknownRaw map[string]interface{}
	if err := json.Unmarshal(b, &unknownRaw); err == nil {
		p.UnknownValue_ = unknownRaw
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		if ot, ok := unknownRaw["$objectType"].(string); ok && ot != "" {
			*p.Discriminator = ot
		} else {
			*p.Discriminator = "UNKNOWN"
		}
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = *p.Discriminator
		return nil
	}
	return errors.New(fmt.Sprintf("Unable to unmarshal for OneOfAssociateLicenseKeysApiResponseData"))
}

func (p *OneOfAssociateLicenseKeysApiResponseData) MarshalJSON() ([]byte, error) {
	if p.UnknownValue_ != nil {
		return json.Marshal(p.UnknownValue_)
	}
	if "List<licensing.v4.error.AppMessage>" == *p.Discriminator {
		return json.Marshal(p.oneOfType31024)
	}
	if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
		return json.Marshal(p.oneOfType400)
	}
	return nil, errors.New("No value to marshal for OneOfAssociateLicenseKeysApiResponseData")
}

type OneOfAssignLicenseKeysApiResponseData struct {
	Discriminator  *string                `json:"-"`
	ObjectType_    *string                `json:"-"`
	oneOfType31009 []import1.AppMessage   `json:"-"`
	oneOfType400   *import1.ErrorResponse `json:"-"`
	// Holds data with unknown oneOf types
	UnknownValue_ interface{} `json:"-"`
}

func NewOneOfAssignLicenseKeysApiResponseData() *OneOfAssignLicenseKeysApiResponseData {
	p := new(OneOfAssignLicenseKeysApiResponseData)
	p.Discriminator = new(string)
	p.ObjectType_ = new(string)
	return p
}

func (p *OneOfAssignLicenseKeysApiResponseData) SetValue(v interface{}) error {
	if nil == p {
		return errors.New(fmt.Sprintf("OneOfAssignLicenseKeysApiResponseData is nil"))
	}
	switch v.(type) {
	case []import1.AppMessage:
		p.oneOfType31009 = v.([]import1.AppMessage)
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		*p.Discriminator = "List<licensing.v4.error.AppMessage>"
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = "List<licensing.v4.error.AppMessage>"
	case import1.ErrorResponse:
		if nil == p.oneOfType400 {
			p.oneOfType400 = new(import1.ErrorResponse)
		}
		*p.oneOfType400 = v.(import1.ErrorResponse)
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		*p.Discriminator = *p.oneOfType400.ObjectType_
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = *p.oneOfType400.ObjectType_
	default:
		return errors.New(fmt.Sprintf("%T(%v) is not expected type", v, v))
	}
	return nil
}

func (p *OneOfAssignLicenseKeysApiResponseData) GetValue() interface{} {
	if p.UnknownValue_ != nil {
		return p.UnknownValue_
	}
	if "List<licensing.v4.error.AppMessage>" == *p.Discriminator {
		return p.oneOfType31009
	}
	if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
		return *p.oneOfType400
	}
	return nil
}

func (p *OneOfAssignLicenseKeysApiResponseData) UnmarshalJSON(b []byte) error {
	p.UnknownValue_ = nil
	// Try to handle nested structure like {"": {"value": {...}}}
	// This recursively unwraps {"field": {"value": {...}}} patterns for nested oneOf fields
	var rawMap map[string]interface{}
	if err := json.Unmarshal(b, &rawMap); err == nil {
		// Check if this field name exists in the map (handles nested structure)
		if nestedMap, ok := rawMap["List<licensing.v4.error.AppMessage>"].(map[string]interface{}); ok {
			// Check for "value" wrapper
			if valueData, ok := nestedMap["value"]; ok {
				valueJSON, marshalErr := json.Marshal(valueData)
				if marshalErr == nil {
					vOneOfType31009 := new([]import1.AppMessage)
					var unmarshalErr error
					// Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
					unmarshalErr = json.Unmarshal(valueJSON, vOneOfType31009)
					if unmarshalErr == nil {
						// For arrays, verify the array item ObjectType matches
						if vOneOfType31009 == nil || len(*vOneOfType31009) == 0 || ((*vOneOfType31009)[0].ObjectType_ != nil && "licensing.v4.error.AppMessage" == *((*vOneOfType31009)[0].ObjectType_)) {
							p.oneOfType31009 = *vOneOfType31009
							if nil == p.Discriminator {
								p.Discriminator = new(string)
							}
							*p.Discriminator = "List<licensing.v4.error.AppMessage>"
							if nil == p.ObjectType_ {
								p.ObjectType_ = new(string)
							}
							*p.ObjectType_ = "List<licensing.v4.error.AppMessage>"
							return nil
						}
					}
				}
			}
		}
		// Check if this field name exists in the map (handles nested structure)
		if nestedMap, ok := rawMap["ObjectType_"].(map[string]interface{}); ok {
			// Check for "value" wrapper
			if valueData, ok := nestedMap["value"]; ok {
				valueJSON, marshalErr := json.Marshal(valueData)
				if marshalErr == nil {
					vOneOfType400 := new(import1.ErrorResponse)
					var unmarshalErr error
					// Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
					unmarshalErr = json.Unmarshal(valueJSON, vOneOfType400)
					if unmarshalErr == nil {
						// For struct items, verify the ObjectType matches
						if vOneOfType400.ObjectType_ != nil && "licensing.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
							if nil == p.oneOfType400 {
								p.oneOfType400 = new(import1.ErrorResponse)
							}
							*p.oneOfType400 = *vOneOfType400
							if nil == p.Discriminator {
								p.Discriminator = new(string)
							}
							*p.Discriminator = *p.oneOfType400.ObjectType_
							if nil == p.ObjectType_ {
								p.ObjectType_ = new(string)
							}
							*p.ObjectType_ = *p.oneOfType400.ObjectType_
							return nil
						}
					}
				}
			}
		}
	}

	// Fallback: try direct unmarshalling (for non-nested structures)
	vOneOfType31009 := new([]import1.AppMessage)
	if err := json.Unmarshal(b, vOneOfType31009); err == nil {
		if len(*vOneOfType31009) == 0 || (vOneOfType31009 != nil && (*vOneOfType31009)[0].ObjectType_ != nil && "licensing.v4.error.AppMessage" == *((*vOneOfType31009)[0].ObjectType_)) {
			p.oneOfType31009 = *vOneOfType31009
			if nil == p.Discriminator {
				p.Discriminator = new(string)
			}
			*p.Discriminator = "List<licensing.v4.error.AppMessage>"
			if nil == p.ObjectType_ {
				p.ObjectType_ = new(string)
			}
			*p.ObjectType_ = "List<licensing.v4.error.AppMessage>"
			return nil
		}
	}
	vOneOfType400 := new(import1.ErrorResponse)
	if err := json.Unmarshal(b, vOneOfType400); err == nil {
		if vOneOfType400.ObjectType_ != nil && "licensing.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
			if nil == p.oneOfType400 {
				p.oneOfType400 = new(import1.ErrorResponse)
			}
			*p.oneOfType400 = *vOneOfType400
			if nil == p.Discriminator {
				p.Discriminator = new(string)
			}
			*p.Discriminator = *p.oneOfType400.ObjectType_
			if nil == p.ObjectType_ {
				p.ObjectType_ = new(string)
			}
			*p.ObjectType_ = *p.oneOfType400.ObjectType_
			return nil
		}
	}
	// Store raw when no known variant matched
	var unknownRaw map[string]interface{}
	if err := json.Unmarshal(b, &unknownRaw); err == nil {
		p.UnknownValue_ = unknownRaw
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		if ot, ok := unknownRaw["$objectType"].(string); ok && ot != "" {
			*p.Discriminator = ot
		} else {
			*p.Discriminator = "UNKNOWN"
		}
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = *p.Discriminator
		return nil
	}
	return errors.New(fmt.Sprintf("Unable to unmarshal for OneOfAssignLicenseKeysApiResponseData"))
}

func (p *OneOfAssignLicenseKeysApiResponseData) MarshalJSON() ([]byte, error) {
	if p.UnknownValue_ != nil {
		return json.Marshal(p.UnknownValue_)
	}
	if "List<licensing.v4.error.AppMessage>" == *p.Discriminator {
		return json.Marshal(p.oneOfType31009)
	}
	if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
		return json.Marshal(p.oneOfType400)
	}
	return nil, errors.New("No value to marshal for OneOfAssignLicenseKeysApiResponseData")
}

type OneOfFeatureValue struct {
	Discriminator  *string `json:"-"`
	ObjectType_    *string `json:"-"`
	oneOfType10032 *int    `json:"-"`
	oneOfType10022 *bool   `json:"-"`
	// Holds data with unknown oneOf types
	UnknownValue_ interface{} `json:"-"`
}

func NewOneOfFeatureValue() *OneOfFeatureValue {
	p := new(OneOfFeatureValue)
	p.Discriminator = new(string)
	p.ObjectType_ = new(string)
	return p
}

func (p *OneOfFeatureValue) SetValue(v interface{}) error {
	if nil == p {
		return errors.New(fmt.Sprintf("OneOfFeatureValue is nil"))
	}
	switch v.(type) {
	case int:
		if nil == p.oneOfType10032 {
			p.oneOfType10032 = new(int)
		}
		*p.oneOfType10032 = v.(int)
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		*p.Discriminator = "Integer"
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = "Integer"
	case bool:
		if nil == p.oneOfType10022 {
			p.oneOfType10022 = new(bool)
		}
		*p.oneOfType10022 = v.(bool)
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		*p.Discriminator = "Boolean"
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = "Boolean"
	default:
		return errors.New(fmt.Sprintf("%T(%v) is not expected type", v, v))
	}
	return nil
}

func (p *OneOfFeatureValue) GetValue() interface{} {
	if p.UnknownValue_ != nil {
		return p.UnknownValue_
	}
	if "Integer" == *p.Discriminator {
		return *p.oneOfType10032
	}
	if "Boolean" == *p.Discriminator {
		return *p.oneOfType10022
	}
	return nil
}

func (p *OneOfFeatureValue) UnmarshalJSON(b []byte) error {
	p.UnknownValue_ = nil
	// Try to handle nested structure like {"": {"value": {...}}}
	// This recursively unwraps {"field": {"value": {...}}} patterns for nested oneOf fields
	var rawMap map[string]interface{}
	if err := json.Unmarshal(b, &rawMap); err == nil {
		// Check if this field name exists in the map (handles nested structure)
		if nestedMap, ok := rawMap["Integer"].(map[string]interface{}); ok {
			// Check for "value" wrapper
			if valueData, ok := nestedMap["value"]; ok {
				valueJSON, marshalErr := json.Marshal(valueData)
				if marshalErr == nil {
					vOneOfType10032 := new(int)
					var unmarshalErr error
					// Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
					unmarshalErr = json.Unmarshal(valueJSON, vOneOfType10032)
					if unmarshalErr == nil {
						if nil == p.oneOfType10032 {
							p.oneOfType10032 = new(int)
						}
						*p.oneOfType10032 = *vOneOfType10032
						if nil == p.Discriminator {
							p.Discriminator = new(string)
						}
						*p.Discriminator = "Integer"
						if nil == p.ObjectType_ {
							p.ObjectType_ = new(string)
						}
						*p.ObjectType_ = "Integer"
						return nil
					}
				}
			}
		}
		// Check if this field name exists in the map (handles nested structure)
		if nestedMap, ok := rawMap["Boolean"].(map[string]interface{}); ok {
			// Check for "value" wrapper
			if valueData, ok := nestedMap["value"]; ok {
				valueJSON, marshalErr := json.Marshal(valueData)
				if marshalErr == nil {
					vOneOfType10022 := new(bool)
					var unmarshalErr error
					// Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
					unmarshalErr = json.Unmarshal(valueJSON, vOneOfType10022)
					if unmarshalErr == nil {
						if nil == p.oneOfType10022 {
							p.oneOfType10022 = new(bool)
						}
						*p.oneOfType10022 = *vOneOfType10022
						if nil == p.Discriminator {
							p.Discriminator = new(string)
						}
						*p.Discriminator = "Boolean"
						if nil == p.ObjectType_ {
							p.ObjectType_ = new(string)
						}
						*p.ObjectType_ = "Boolean"
						return nil
					}
				}
			}
		}
	}

	// Fallback: try direct unmarshalling (for non-nested structures)
	vOneOfType10032 := new(int)
	if err := json.Unmarshal(b, vOneOfType10032); err == nil {
		if nil == p.oneOfType10032 {
			p.oneOfType10032 = new(int)
		}
		*p.oneOfType10032 = *vOneOfType10032
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		*p.Discriminator = "Integer"
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = "Integer"
		return nil
	}
	vOneOfType10022 := new(bool)
	if err := json.Unmarshal(b, vOneOfType10022); err == nil {
		if nil == p.oneOfType10022 {
			p.oneOfType10022 = new(bool)
		}
		*p.oneOfType10022 = *vOneOfType10022
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		*p.Discriminator = "Boolean"
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = "Boolean"
		return nil
	}
	// Store raw when no known variant matched
	var unknownRaw map[string]interface{}
	if err := json.Unmarshal(b, &unknownRaw); err == nil {
		p.UnknownValue_ = unknownRaw
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		if ot, ok := unknownRaw["$objectType"].(string); ok && ot != "" {
			*p.Discriminator = ot
		} else {
			*p.Discriminator = "UNKNOWN"
		}
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = *p.Discriminator
		return nil
	}
	return errors.New(fmt.Sprintf("Unable to unmarshal for OneOfFeatureValue"))
}

func (p *OneOfFeatureValue) MarshalJSON() ([]byte, error) {
	if p.UnknownValue_ != nil {
		return json.Marshal(p.UnknownValue_)
	}
	if "Integer" == *p.Discriminator {
		return json.Marshal(p.oneOfType10032)
	}
	if "Boolean" == *p.Discriminator {
		return json.Marshal(p.oneOfType10022)
	}
	return nil, errors.New("No value to marshal for OneOfFeatureValue")
}

type OneOfReclaimLicenseKeyApiResponseData struct {
	Discriminator  *string                `json:"-"`
	ObjectType_    *string                `json:"-"`
	oneOfType400   *import1.ErrorResponse `json:"-"`
	oneOfType31016 []import1.AppMessage   `json:"-"`
	// Holds data with unknown oneOf types
	UnknownValue_ interface{} `json:"-"`
}

func NewOneOfReclaimLicenseKeyApiResponseData() *OneOfReclaimLicenseKeyApiResponseData {
	p := new(OneOfReclaimLicenseKeyApiResponseData)
	p.Discriminator = new(string)
	p.ObjectType_ = new(string)
	return p
}

func (p *OneOfReclaimLicenseKeyApiResponseData) SetValue(v interface{}) error {
	if nil == p {
		return errors.New(fmt.Sprintf("OneOfReclaimLicenseKeyApiResponseData is nil"))
	}
	switch v.(type) {
	case import1.ErrorResponse:
		if nil == p.oneOfType400 {
			p.oneOfType400 = new(import1.ErrorResponse)
		}
		*p.oneOfType400 = v.(import1.ErrorResponse)
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		*p.Discriminator = *p.oneOfType400.ObjectType_
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = *p.oneOfType400.ObjectType_
	case []import1.AppMessage:
		p.oneOfType31016 = v.([]import1.AppMessage)
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		*p.Discriminator = "List<licensing.v4.error.AppMessage>"
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = "List<licensing.v4.error.AppMessage>"
	default:
		return errors.New(fmt.Sprintf("%T(%v) is not expected type", v, v))
	}
	return nil
}

func (p *OneOfReclaimLicenseKeyApiResponseData) GetValue() interface{} {
	if p.UnknownValue_ != nil {
		return p.UnknownValue_
	}
	if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
		return *p.oneOfType400
	}
	if "List<licensing.v4.error.AppMessage>" == *p.Discriminator {
		return p.oneOfType31016
	}
	return nil
}

func (p *OneOfReclaimLicenseKeyApiResponseData) UnmarshalJSON(b []byte) error {
	p.UnknownValue_ = nil
	// Try to handle nested structure like {"": {"value": {...}}}
	// This recursively unwraps {"field": {"value": {...}}} patterns for nested oneOf fields
	var rawMap map[string]interface{}
	if err := json.Unmarshal(b, &rawMap); err == nil {
		// Check if this field name exists in the map (handles nested structure)
		if nestedMap, ok := rawMap["ObjectType_"].(map[string]interface{}); ok {
			// Check for "value" wrapper
			if valueData, ok := nestedMap["value"]; ok {
				valueJSON, marshalErr := json.Marshal(valueData)
				if marshalErr == nil {
					vOneOfType400 := new(import1.ErrorResponse)
					var unmarshalErr error
					// Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
					unmarshalErr = json.Unmarshal(valueJSON, vOneOfType400)
					if unmarshalErr == nil {
						// For struct items, verify the ObjectType matches
						if vOneOfType400.ObjectType_ != nil && "licensing.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
							if nil == p.oneOfType400 {
								p.oneOfType400 = new(import1.ErrorResponse)
							}
							*p.oneOfType400 = *vOneOfType400
							if nil == p.Discriminator {
								p.Discriminator = new(string)
							}
							*p.Discriminator = *p.oneOfType400.ObjectType_
							if nil == p.ObjectType_ {
								p.ObjectType_ = new(string)
							}
							*p.ObjectType_ = *p.oneOfType400.ObjectType_
							return nil
						}
					}
				}
			}
		}
		// Check if this field name exists in the map (handles nested structure)
		if nestedMap, ok := rawMap["List<licensing.v4.error.AppMessage>"].(map[string]interface{}); ok {
			// Check for "value" wrapper
			if valueData, ok := nestedMap["value"]; ok {
				valueJSON, marshalErr := json.Marshal(valueData)
				if marshalErr == nil {
					vOneOfType31016 := new([]import1.AppMessage)
					var unmarshalErr error
					// Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
					unmarshalErr = json.Unmarshal(valueJSON, vOneOfType31016)
					if unmarshalErr == nil {
						// For arrays, verify the array item ObjectType matches
						if vOneOfType31016 == nil || len(*vOneOfType31016) == 0 || ((*vOneOfType31016)[0].ObjectType_ != nil && "licensing.v4.error.AppMessage" == *((*vOneOfType31016)[0].ObjectType_)) {
							p.oneOfType31016 = *vOneOfType31016
							if nil == p.Discriminator {
								p.Discriminator = new(string)
							}
							*p.Discriminator = "List<licensing.v4.error.AppMessage>"
							if nil == p.ObjectType_ {
								p.ObjectType_ = new(string)
							}
							*p.ObjectType_ = "List<licensing.v4.error.AppMessage>"
							return nil
						}
					}
				}
			}
		}
	}

	// Fallback: try direct unmarshalling (for non-nested structures)
	vOneOfType400 := new(import1.ErrorResponse)
	if err := json.Unmarshal(b, vOneOfType400); err == nil {
		if vOneOfType400.ObjectType_ != nil && "licensing.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
			if nil == p.oneOfType400 {
				p.oneOfType400 = new(import1.ErrorResponse)
			}
			*p.oneOfType400 = *vOneOfType400
			if nil == p.Discriminator {
				p.Discriminator = new(string)
			}
			*p.Discriminator = *p.oneOfType400.ObjectType_
			if nil == p.ObjectType_ {
				p.ObjectType_ = new(string)
			}
			*p.ObjectType_ = *p.oneOfType400.ObjectType_
			return nil
		}
	}
	vOneOfType31016 := new([]import1.AppMessage)
	if err := json.Unmarshal(b, vOneOfType31016); err == nil {
		if len(*vOneOfType31016) == 0 || (vOneOfType31016 != nil && (*vOneOfType31016)[0].ObjectType_ != nil && "licensing.v4.error.AppMessage" == *((*vOneOfType31016)[0].ObjectType_)) {
			p.oneOfType31016 = *vOneOfType31016
			if nil == p.Discriminator {
				p.Discriminator = new(string)
			}
			*p.Discriminator = "List<licensing.v4.error.AppMessage>"
			if nil == p.ObjectType_ {
				p.ObjectType_ = new(string)
			}
			*p.ObjectType_ = "List<licensing.v4.error.AppMessage>"
			return nil
		}
	}
	// Store raw when no known variant matched
	var unknownRaw map[string]interface{}
	if err := json.Unmarshal(b, &unknownRaw); err == nil {
		p.UnknownValue_ = unknownRaw
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		if ot, ok := unknownRaw["$objectType"].(string); ok && ot != "" {
			*p.Discriminator = ot
		} else {
			*p.Discriminator = "UNKNOWN"
		}
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = *p.Discriminator
		return nil
	}
	return errors.New(fmt.Sprintf("Unable to unmarshal for OneOfReclaimLicenseKeyApiResponseData"))
}

func (p *OneOfReclaimLicenseKeyApiResponseData) MarshalJSON() ([]byte, error) {
	if p.UnknownValue_ != nil {
		return json.Marshal(p.UnknownValue_)
	}
	if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
		return json.Marshal(p.oneOfType400)
	}
	if "List<licensing.v4.error.AppMessage>" == *p.Discriminator {
		return json.Marshal(p.oneOfType31016)
	}
	return nil, errors.New("No value to marshal for OneOfReclaimLicenseKeyApiResponseData")
}

type OneOfListEntitlementsApiResponseData struct {
	Discriminator  *string                 `json:"-"`
	ObjectType_    *string                 `json:"-"`
	oneOfType401   []EntitlementProjection `json:"-"`
	oneOfType21010 []Entitlement           `json:"-"`
	oneOfType400   *import1.ErrorResponse  `json:"-"`
	// Holds data with unknown oneOf types
	UnknownValue_ interface{} `json:"-"`
}

func NewOneOfListEntitlementsApiResponseData() *OneOfListEntitlementsApiResponseData {
	p := new(OneOfListEntitlementsApiResponseData)
	p.Discriminator = new(string)
	p.ObjectType_ = new(string)
	return p
}

func (p *OneOfListEntitlementsApiResponseData) SetValue(v interface{}) error {
	if nil == p {
		return errors.New(fmt.Sprintf("OneOfListEntitlementsApiResponseData is nil"))
	}
	switch v.(type) {
	case []EntitlementProjection:
		p.oneOfType401 = v.([]EntitlementProjection)
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		*p.Discriminator = "List<licensing.v4.config.EntitlementProjection>"
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = "List<licensing.v4.config.EntitlementProjection>"
	case []Entitlement:
		p.oneOfType21010 = v.([]Entitlement)
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		*p.Discriminator = "List<licensing.v4.config.Entitlement>"
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = "List<licensing.v4.config.Entitlement>"
	case import1.ErrorResponse:
		if nil == p.oneOfType400 {
			p.oneOfType400 = new(import1.ErrorResponse)
		}
		*p.oneOfType400 = v.(import1.ErrorResponse)
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		*p.Discriminator = *p.oneOfType400.ObjectType_
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = *p.oneOfType400.ObjectType_
	default:
		return errors.New(fmt.Sprintf("%T(%v) is not expected type", v, v))
	}
	return nil
}

func (p *OneOfListEntitlementsApiResponseData) GetValue() interface{} {
	if p.UnknownValue_ != nil {
		return p.UnknownValue_
	}
	if "List<licensing.v4.config.EntitlementProjection>" == *p.Discriminator {
		return p.oneOfType401
	}
	if "List<licensing.v4.config.Entitlement>" == *p.Discriminator {
		return p.oneOfType21010
	}
	if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
		return *p.oneOfType400
	}
	return nil
}

func (p *OneOfListEntitlementsApiResponseData) UnmarshalJSON(b []byte) error {
	p.UnknownValue_ = nil
	// Try to handle nested structure like {"": {"value": {...}}}
	// This recursively unwraps {"field": {"value": {...}}} patterns for nested oneOf fields
	var rawMap map[string]interface{}
	if err := json.Unmarshal(b, &rawMap); err == nil {
		// Check if this field name exists in the map (handles nested structure)
		if nestedMap, ok := rawMap["List<licensing.v4.config.EntitlementProjection>"].(map[string]interface{}); ok {
			// Check for "value" wrapper
			if valueData, ok := nestedMap["value"]; ok {
				valueJSON, marshalErr := json.Marshal(valueData)
				if marshalErr == nil {
					vOneOfType401 := new([]EntitlementProjection)
					var unmarshalErr error
					// Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
					unmarshalErr = json.Unmarshal(valueJSON, vOneOfType401)
					if unmarshalErr == nil {
						// For arrays, verify the array item ObjectType matches
						if vOneOfType401 == nil || len(*vOneOfType401) == 0 || ((*vOneOfType401)[0].ObjectType_ != nil && "licensing.v4.config.EntitlementProjection" == *((*vOneOfType401)[0].ObjectType_)) {
							p.oneOfType401 = *vOneOfType401
							if nil == p.Discriminator {
								p.Discriminator = new(string)
							}
							*p.Discriminator = "List<licensing.v4.config.EntitlementProjection>"
							if nil == p.ObjectType_ {
								p.ObjectType_ = new(string)
							}
							*p.ObjectType_ = "List<licensing.v4.config.EntitlementProjection>"
							return nil
						}
					}
				}
			}
		}
		// Check if this field name exists in the map (handles nested structure)
		if nestedMap, ok := rawMap["List<licensing.v4.config.Entitlement>"].(map[string]interface{}); ok {
			// Check for "value" wrapper
			if valueData, ok := nestedMap["value"]; ok {
				valueJSON, marshalErr := json.Marshal(valueData)
				if marshalErr == nil {
					vOneOfType21010 := new([]Entitlement)
					var unmarshalErr error
					// Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
					unmarshalErr = json.Unmarshal(valueJSON, vOneOfType21010)
					if unmarshalErr == nil {
						// For arrays, verify the array item ObjectType matches
						if vOneOfType21010 == nil || len(*vOneOfType21010) == 0 || ((*vOneOfType21010)[0].ObjectType_ != nil && "licensing.v4.config.Entitlement" == *((*vOneOfType21010)[0].ObjectType_)) {
							p.oneOfType21010 = *vOneOfType21010
							if nil == p.Discriminator {
								p.Discriminator = new(string)
							}
							*p.Discriminator = "List<licensing.v4.config.Entitlement>"
							if nil == p.ObjectType_ {
								p.ObjectType_ = new(string)
							}
							*p.ObjectType_ = "List<licensing.v4.config.Entitlement>"
							return nil
						}
					}
				}
			}
		}
		// Check if this field name exists in the map (handles nested structure)
		if nestedMap, ok := rawMap["ObjectType_"].(map[string]interface{}); ok {
			// Check for "value" wrapper
			if valueData, ok := nestedMap["value"]; ok {
				valueJSON, marshalErr := json.Marshal(valueData)
				if marshalErr == nil {
					vOneOfType400 := new(import1.ErrorResponse)
					var unmarshalErr error
					// Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
					unmarshalErr = json.Unmarshal(valueJSON, vOneOfType400)
					if unmarshalErr == nil {
						// For struct items, verify the ObjectType matches
						if vOneOfType400.ObjectType_ != nil && "licensing.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
							if nil == p.oneOfType400 {
								p.oneOfType400 = new(import1.ErrorResponse)
							}
							*p.oneOfType400 = *vOneOfType400
							if nil == p.Discriminator {
								p.Discriminator = new(string)
							}
							*p.Discriminator = *p.oneOfType400.ObjectType_
							if nil == p.ObjectType_ {
								p.ObjectType_ = new(string)
							}
							*p.ObjectType_ = *p.oneOfType400.ObjectType_
							return nil
						}
					}
				}
			}
		}
	}

	// Fallback: try direct unmarshalling (for non-nested structures)
	vOneOfType401 := new([]EntitlementProjection)
	if err := json.Unmarshal(b, vOneOfType401); err == nil {
		if len(*vOneOfType401) == 0 || (vOneOfType401 != nil && (*vOneOfType401)[0].ObjectType_ != nil && "licensing.v4.config.EntitlementProjection" == *((*vOneOfType401)[0].ObjectType_)) {
			p.oneOfType401 = *vOneOfType401
			if nil == p.Discriminator {
				p.Discriminator = new(string)
			}
			*p.Discriminator = "List<licensing.v4.config.EntitlementProjection>"
			if nil == p.ObjectType_ {
				p.ObjectType_ = new(string)
			}
			*p.ObjectType_ = "List<licensing.v4.config.EntitlementProjection>"
			return nil
		}
	}
	vOneOfType21010 := new([]Entitlement)
	if err := json.Unmarshal(b, vOneOfType21010); err == nil {
		if len(*vOneOfType21010) == 0 || (vOneOfType21010 != nil && (*vOneOfType21010)[0].ObjectType_ != nil && "licensing.v4.config.Entitlement" == *((*vOneOfType21010)[0].ObjectType_)) {
			p.oneOfType21010 = *vOneOfType21010
			if nil == p.Discriminator {
				p.Discriminator = new(string)
			}
			*p.Discriminator = "List<licensing.v4.config.Entitlement>"
			if nil == p.ObjectType_ {
				p.ObjectType_ = new(string)
			}
			*p.ObjectType_ = "List<licensing.v4.config.Entitlement>"
			return nil
		}
	}
	vOneOfType400 := new(import1.ErrorResponse)
	if err := json.Unmarshal(b, vOneOfType400); err == nil {
		if vOneOfType400.ObjectType_ != nil && "licensing.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
			if nil == p.oneOfType400 {
				p.oneOfType400 = new(import1.ErrorResponse)
			}
			*p.oneOfType400 = *vOneOfType400
			if nil == p.Discriminator {
				p.Discriminator = new(string)
			}
			*p.Discriminator = *p.oneOfType400.ObjectType_
			if nil == p.ObjectType_ {
				p.ObjectType_ = new(string)
			}
			*p.ObjectType_ = *p.oneOfType400.ObjectType_
			return nil
		}
	}
	// Store raw when no known variant matched
	var unknownRaw map[string]interface{}
	if err := json.Unmarshal(b, &unknownRaw); err == nil {
		p.UnknownValue_ = unknownRaw
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		if ot, ok := unknownRaw["$objectType"].(string); ok && ot != "" {
			*p.Discriminator = ot
		} else {
			*p.Discriminator = "UNKNOWN"
		}
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = *p.Discriminator
		return nil
	}
	return errors.New(fmt.Sprintf("Unable to unmarshal for OneOfListEntitlementsApiResponseData"))
}

func (p *OneOfListEntitlementsApiResponseData) MarshalJSON() ([]byte, error) {
	if p.UnknownValue_ != nil {
		return json.Marshal(p.UnknownValue_)
	}
	if "List<licensing.v4.config.EntitlementProjection>" == *p.Discriminator {
		return json.Marshal(p.oneOfType401)
	}
	if "List<licensing.v4.config.Entitlement>" == *p.Discriminator {
		return json.Marshal(p.oneOfType21010)
	}
	if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
		return json.Marshal(p.oneOfType400)
	}
	return nil, errors.New("No value to marshal for OneOfListEntitlementsApiResponseData")
}

type OneOfListFeaturesApiResponseData struct {
	Discriminator  *string                `json:"-"`
	ObjectType_    *string                `json:"-"`
	oneOfType21003 []Feature              `json:"-"`
	oneOfType400   *import1.ErrorResponse `json:"-"`
	oneOfType401   []FeatureProjection    `json:"-"`
	// Holds data with unknown oneOf types
	UnknownValue_ interface{} `json:"-"`
}

func NewOneOfListFeaturesApiResponseData() *OneOfListFeaturesApiResponseData {
	p := new(OneOfListFeaturesApiResponseData)
	p.Discriminator = new(string)
	p.ObjectType_ = new(string)
	return p
}

func (p *OneOfListFeaturesApiResponseData) SetValue(v interface{}) error {
	if nil == p {
		return errors.New(fmt.Sprintf("OneOfListFeaturesApiResponseData is nil"))
	}
	switch v.(type) {
	case []Feature:
		p.oneOfType21003 = v.([]Feature)
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		*p.Discriminator = "List<licensing.v4.config.Feature>"
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = "List<licensing.v4.config.Feature>"
	case import1.ErrorResponse:
		if nil == p.oneOfType400 {
			p.oneOfType400 = new(import1.ErrorResponse)
		}
		*p.oneOfType400 = v.(import1.ErrorResponse)
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		*p.Discriminator = *p.oneOfType400.ObjectType_
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = *p.oneOfType400.ObjectType_
	case []FeatureProjection:
		p.oneOfType401 = v.([]FeatureProjection)
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		*p.Discriminator = "List<licensing.v4.config.FeatureProjection>"
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = "List<licensing.v4.config.FeatureProjection>"
	default:
		return errors.New(fmt.Sprintf("%T(%v) is not expected type", v, v))
	}
	return nil
}

func (p *OneOfListFeaturesApiResponseData) GetValue() interface{} {
	if p.UnknownValue_ != nil {
		return p.UnknownValue_
	}
	if "List<licensing.v4.config.Feature>" == *p.Discriminator {
		return p.oneOfType21003
	}
	if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
		return *p.oneOfType400
	}
	if "List<licensing.v4.config.FeatureProjection>" == *p.Discriminator {
		return p.oneOfType401
	}
	return nil
}

func (p *OneOfListFeaturesApiResponseData) UnmarshalJSON(b []byte) error {
	p.UnknownValue_ = nil
	// Try to handle nested structure like {"": {"value": {...}}}
	// This recursively unwraps {"field": {"value": {...}}} patterns for nested oneOf fields
	var rawMap map[string]interface{}
	if err := json.Unmarshal(b, &rawMap); err == nil {
		// Check if this field name exists in the map (handles nested structure)
		if nestedMap, ok := rawMap["List<licensing.v4.config.Feature>"].(map[string]interface{}); ok {
			// Check for "value" wrapper
			if valueData, ok := nestedMap["value"]; ok {
				valueJSON, marshalErr := json.Marshal(valueData)
				if marshalErr == nil {
					vOneOfType21003 := new([]Feature)
					var unmarshalErr error
					// Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
					unmarshalErr = json.Unmarshal(valueJSON, vOneOfType21003)
					if unmarshalErr == nil {
						// For arrays, verify the array item ObjectType matches
						if vOneOfType21003 == nil || len(*vOneOfType21003) == 0 || ((*vOneOfType21003)[0].ObjectType_ != nil && "licensing.v4.config.Feature" == *((*vOneOfType21003)[0].ObjectType_)) {
							p.oneOfType21003 = *vOneOfType21003
							if nil == p.Discriminator {
								p.Discriminator = new(string)
							}
							*p.Discriminator = "List<licensing.v4.config.Feature>"
							if nil == p.ObjectType_ {
								p.ObjectType_ = new(string)
							}
							*p.ObjectType_ = "List<licensing.v4.config.Feature>"
							return nil
						}
					}
				}
			}
		}
		// Check if this field name exists in the map (handles nested structure)
		if nestedMap, ok := rawMap["ObjectType_"].(map[string]interface{}); ok {
			// Check for "value" wrapper
			if valueData, ok := nestedMap["value"]; ok {
				valueJSON, marshalErr := json.Marshal(valueData)
				if marshalErr == nil {
					vOneOfType400 := new(import1.ErrorResponse)
					var unmarshalErr error
					// Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
					unmarshalErr = json.Unmarshal(valueJSON, vOneOfType400)
					if unmarshalErr == nil {
						// For struct items, verify the ObjectType matches
						if vOneOfType400.ObjectType_ != nil && "licensing.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
							if nil == p.oneOfType400 {
								p.oneOfType400 = new(import1.ErrorResponse)
							}
							*p.oneOfType400 = *vOneOfType400
							if nil == p.Discriminator {
								p.Discriminator = new(string)
							}
							*p.Discriminator = *p.oneOfType400.ObjectType_
							if nil == p.ObjectType_ {
								p.ObjectType_ = new(string)
							}
							*p.ObjectType_ = *p.oneOfType400.ObjectType_
							return nil
						}
					}
				}
			}
		}
		// Check if this field name exists in the map (handles nested structure)
		if nestedMap, ok := rawMap["List<licensing.v4.config.FeatureProjection>"].(map[string]interface{}); ok {
			// Check for "value" wrapper
			if valueData, ok := nestedMap["value"]; ok {
				valueJSON, marshalErr := json.Marshal(valueData)
				if marshalErr == nil {
					vOneOfType401 := new([]FeatureProjection)
					var unmarshalErr error
					// Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
					unmarshalErr = json.Unmarshal(valueJSON, vOneOfType401)
					if unmarshalErr == nil {
						// For arrays, verify the array item ObjectType matches
						if vOneOfType401 == nil || len(*vOneOfType401) == 0 || ((*vOneOfType401)[0].ObjectType_ != nil && "licensing.v4.config.FeatureProjection" == *((*vOneOfType401)[0].ObjectType_)) {
							p.oneOfType401 = *vOneOfType401
							if nil == p.Discriminator {
								p.Discriminator = new(string)
							}
							*p.Discriminator = "List<licensing.v4.config.FeatureProjection>"
							if nil == p.ObjectType_ {
								p.ObjectType_ = new(string)
							}
							*p.ObjectType_ = "List<licensing.v4.config.FeatureProjection>"
							return nil
						}
					}
				}
			}
		}
	}

	// Fallback: try direct unmarshalling (for non-nested structures)
	vOneOfType21003 := new([]Feature)
	if err := json.Unmarshal(b, vOneOfType21003); err == nil {
		if len(*vOneOfType21003) == 0 || (vOneOfType21003 != nil && (*vOneOfType21003)[0].ObjectType_ != nil && "licensing.v4.config.Feature" == *((*vOneOfType21003)[0].ObjectType_)) {
			p.oneOfType21003 = *vOneOfType21003
			if nil == p.Discriminator {
				p.Discriminator = new(string)
			}
			*p.Discriminator = "List<licensing.v4.config.Feature>"
			if nil == p.ObjectType_ {
				p.ObjectType_ = new(string)
			}
			*p.ObjectType_ = "List<licensing.v4.config.Feature>"
			return nil
		}
	}
	vOneOfType400 := new(import1.ErrorResponse)
	if err := json.Unmarshal(b, vOneOfType400); err == nil {
		if vOneOfType400.ObjectType_ != nil && "licensing.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
			if nil == p.oneOfType400 {
				p.oneOfType400 = new(import1.ErrorResponse)
			}
			*p.oneOfType400 = *vOneOfType400
			if nil == p.Discriminator {
				p.Discriminator = new(string)
			}
			*p.Discriminator = *p.oneOfType400.ObjectType_
			if nil == p.ObjectType_ {
				p.ObjectType_ = new(string)
			}
			*p.ObjectType_ = *p.oneOfType400.ObjectType_
			return nil
		}
	}
	vOneOfType401 := new([]FeatureProjection)
	if err := json.Unmarshal(b, vOneOfType401); err == nil {
		if len(*vOneOfType401) == 0 || (vOneOfType401 != nil && (*vOneOfType401)[0].ObjectType_ != nil && "licensing.v4.config.FeatureProjection" == *((*vOneOfType401)[0].ObjectType_)) {
			p.oneOfType401 = *vOneOfType401
			if nil == p.Discriminator {
				p.Discriminator = new(string)
			}
			*p.Discriminator = "List<licensing.v4.config.FeatureProjection>"
			if nil == p.ObjectType_ {
				p.ObjectType_ = new(string)
			}
			*p.ObjectType_ = "List<licensing.v4.config.FeatureProjection>"
			return nil
		}
	}
	// Store raw when no known variant matched
	var unknownRaw map[string]interface{}
	if err := json.Unmarshal(b, &unknownRaw); err == nil {
		p.UnknownValue_ = unknownRaw
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		if ot, ok := unknownRaw["$objectType"].(string); ok && ot != "" {
			*p.Discriminator = ot
		} else {
			*p.Discriminator = "UNKNOWN"
		}
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = *p.Discriminator
		return nil
	}
	return errors.New(fmt.Sprintf("Unable to unmarshal for OneOfListFeaturesApiResponseData"))
}

func (p *OneOfListFeaturesApiResponseData) MarshalJSON() ([]byte, error) {
	if p.UnknownValue_ != nil {
		return json.Marshal(p.UnknownValue_)
	}
	if "List<licensing.v4.config.Feature>" == *p.Discriminator {
		return json.Marshal(p.oneOfType21003)
	}
	if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
		return json.Marshal(p.oneOfType400)
	}
	if "List<licensing.v4.config.FeatureProjection>" == *p.Discriminator {
		return json.Marshal(p.oneOfType401)
	}
	return nil, errors.New("No value to marshal for OneOfListFeaturesApiResponseData")
}

type OneOfListReclaimLicenseTokensApiResponseData struct {
	Discriminator  *string                         `json:"-"`
	ObjectType_    *string                         `json:"-"`
	oneOfType31021 []ReclaimLicenseToken           `json:"-"`
	oneOfType401   []ReclaimLicenseTokenProjection `json:"-"`
	oneOfType400   *import1.ErrorResponse          `json:"-"`
	// Holds data with unknown oneOf types
	UnknownValue_ interface{} `json:"-"`
}

func NewOneOfListReclaimLicenseTokensApiResponseData() *OneOfListReclaimLicenseTokensApiResponseData {
	p := new(OneOfListReclaimLicenseTokensApiResponseData)
	p.Discriminator = new(string)
	p.ObjectType_ = new(string)
	return p
}

func (p *OneOfListReclaimLicenseTokensApiResponseData) SetValue(v interface{}) error {
	if nil == p {
		return errors.New(fmt.Sprintf("OneOfListReclaimLicenseTokensApiResponseData is nil"))
	}
	switch v.(type) {
	case []ReclaimLicenseToken:
		p.oneOfType31021 = v.([]ReclaimLicenseToken)
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		*p.Discriminator = "List<licensing.v4.config.ReclaimLicenseToken>"
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = "List<licensing.v4.config.ReclaimLicenseToken>"
	case []ReclaimLicenseTokenProjection:
		p.oneOfType401 = v.([]ReclaimLicenseTokenProjection)
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		*p.Discriminator = "List<licensing.v4.config.ReclaimLicenseTokenProjection>"
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = "List<licensing.v4.config.ReclaimLicenseTokenProjection>"
	case import1.ErrorResponse:
		if nil == p.oneOfType400 {
			p.oneOfType400 = new(import1.ErrorResponse)
		}
		*p.oneOfType400 = v.(import1.ErrorResponse)
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		*p.Discriminator = *p.oneOfType400.ObjectType_
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = *p.oneOfType400.ObjectType_
	default:
		return errors.New(fmt.Sprintf("%T(%v) is not expected type", v, v))
	}
	return nil
}

func (p *OneOfListReclaimLicenseTokensApiResponseData) GetValue() interface{} {
	if p.UnknownValue_ != nil {
		return p.UnknownValue_
	}
	if "List<licensing.v4.config.ReclaimLicenseToken>" == *p.Discriminator {
		return p.oneOfType31021
	}
	if "List<licensing.v4.config.ReclaimLicenseTokenProjection>" == *p.Discriminator {
		return p.oneOfType401
	}
	if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
		return *p.oneOfType400
	}
	return nil
}

func (p *OneOfListReclaimLicenseTokensApiResponseData) UnmarshalJSON(b []byte) error {
	p.UnknownValue_ = nil
	// Try to handle nested structure like {"": {"value": {...}}}
	// This recursively unwraps {"field": {"value": {...}}} patterns for nested oneOf fields
	var rawMap map[string]interface{}
	if err := json.Unmarshal(b, &rawMap); err == nil {
		// Check if this field name exists in the map (handles nested structure)
		if nestedMap, ok := rawMap["List<licensing.v4.config.ReclaimLicenseToken>"].(map[string]interface{}); ok {
			// Check for "value" wrapper
			if valueData, ok := nestedMap["value"]; ok {
				valueJSON, marshalErr := json.Marshal(valueData)
				if marshalErr == nil {
					vOneOfType31021 := new([]ReclaimLicenseToken)
					var unmarshalErr error
					// Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
					unmarshalErr = json.Unmarshal(valueJSON, vOneOfType31021)
					if unmarshalErr == nil {
						// For arrays, verify the array item ObjectType matches
						if vOneOfType31021 == nil || len(*vOneOfType31021) == 0 || ((*vOneOfType31021)[0].ObjectType_ != nil && "licensing.v4.config.ReclaimLicenseToken" == *((*vOneOfType31021)[0].ObjectType_)) {
							p.oneOfType31021 = *vOneOfType31021
							if nil == p.Discriminator {
								p.Discriminator = new(string)
							}
							*p.Discriminator = "List<licensing.v4.config.ReclaimLicenseToken>"
							if nil == p.ObjectType_ {
								p.ObjectType_ = new(string)
							}
							*p.ObjectType_ = "List<licensing.v4.config.ReclaimLicenseToken>"
							return nil
						}
					}
				}
			}
		}
		// Check if this field name exists in the map (handles nested structure)
		if nestedMap, ok := rawMap["List<licensing.v4.config.ReclaimLicenseTokenProjection>"].(map[string]interface{}); ok {
			// Check for "value" wrapper
			if valueData, ok := nestedMap["value"]; ok {
				valueJSON, marshalErr := json.Marshal(valueData)
				if marshalErr == nil {
					vOneOfType401 := new([]ReclaimLicenseTokenProjection)
					var unmarshalErr error
					// Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
					unmarshalErr = json.Unmarshal(valueJSON, vOneOfType401)
					if unmarshalErr == nil {
						// For arrays, verify the array item ObjectType matches
						if vOneOfType401 == nil || len(*vOneOfType401) == 0 || ((*vOneOfType401)[0].ObjectType_ != nil && "licensing.v4.config.ReclaimLicenseTokenProjection" == *((*vOneOfType401)[0].ObjectType_)) {
							p.oneOfType401 = *vOneOfType401
							if nil == p.Discriminator {
								p.Discriminator = new(string)
							}
							*p.Discriminator = "List<licensing.v4.config.ReclaimLicenseTokenProjection>"
							if nil == p.ObjectType_ {
								p.ObjectType_ = new(string)
							}
							*p.ObjectType_ = "List<licensing.v4.config.ReclaimLicenseTokenProjection>"
							return nil
						}
					}
				}
			}
		}
		// Check if this field name exists in the map (handles nested structure)
		if nestedMap, ok := rawMap["ObjectType_"].(map[string]interface{}); ok {
			// Check for "value" wrapper
			if valueData, ok := nestedMap["value"]; ok {
				valueJSON, marshalErr := json.Marshal(valueData)
				if marshalErr == nil {
					vOneOfType400 := new(import1.ErrorResponse)
					var unmarshalErr error
					// Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
					unmarshalErr = json.Unmarshal(valueJSON, vOneOfType400)
					if unmarshalErr == nil {
						// For struct items, verify the ObjectType matches
						if vOneOfType400.ObjectType_ != nil && "licensing.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
							if nil == p.oneOfType400 {
								p.oneOfType400 = new(import1.ErrorResponse)
							}
							*p.oneOfType400 = *vOneOfType400
							if nil == p.Discriminator {
								p.Discriminator = new(string)
							}
							*p.Discriminator = *p.oneOfType400.ObjectType_
							if nil == p.ObjectType_ {
								p.ObjectType_ = new(string)
							}
							*p.ObjectType_ = *p.oneOfType400.ObjectType_
							return nil
						}
					}
				}
			}
		}
	}

	// Fallback: try direct unmarshalling (for non-nested structures)
	vOneOfType31021 := new([]ReclaimLicenseToken)
	if err := json.Unmarshal(b, vOneOfType31021); err == nil {
		if len(*vOneOfType31021) == 0 || (vOneOfType31021 != nil && (*vOneOfType31021)[0].ObjectType_ != nil && "licensing.v4.config.ReclaimLicenseToken" == *((*vOneOfType31021)[0].ObjectType_)) {
			p.oneOfType31021 = *vOneOfType31021
			if nil == p.Discriminator {
				p.Discriminator = new(string)
			}
			*p.Discriminator = "List<licensing.v4.config.ReclaimLicenseToken>"
			if nil == p.ObjectType_ {
				p.ObjectType_ = new(string)
			}
			*p.ObjectType_ = "List<licensing.v4.config.ReclaimLicenseToken>"
			return nil
		}
	}
	vOneOfType401 := new([]ReclaimLicenseTokenProjection)
	if err := json.Unmarshal(b, vOneOfType401); err == nil {
		if len(*vOneOfType401) == 0 || (vOneOfType401 != nil && (*vOneOfType401)[0].ObjectType_ != nil && "licensing.v4.config.ReclaimLicenseTokenProjection" == *((*vOneOfType401)[0].ObjectType_)) {
			p.oneOfType401 = *vOneOfType401
			if nil == p.Discriminator {
				p.Discriminator = new(string)
			}
			*p.Discriminator = "List<licensing.v4.config.ReclaimLicenseTokenProjection>"
			if nil == p.ObjectType_ {
				p.ObjectType_ = new(string)
			}
			*p.ObjectType_ = "List<licensing.v4.config.ReclaimLicenseTokenProjection>"
			return nil
		}
	}
	vOneOfType400 := new(import1.ErrorResponse)
	if err := json.Unmarshal(b, vOneOfType400); err == nil {
		if vOneOfType400.ObjectType_ != nil && "licensing.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
			if nil == p.oneOfType400 {
				p.oneOfType400 = new(import1.ErrorResponse)
			}
			*p.oneOfType400 = *vOneOfType400
			if nil == p.Discriminator {
				p.Discriminator = new(string)
			}
			*p.Discriminator = *p.oneOfType400.ObjectType_
			if nil == p.ObjectType_ {
				p.ObjectType_ = new(string)
			}
			*p.ObjectType_ = *p.oneOfType400.ObjectType_
			return nil
		}
	}
	// Store raw when no known variant matched
	var unknownRaw map[string]interface{}
	if err := json.Unmarshal(b, &unknownRaw); err == nil {
		p.UnknownValue_ = unknownRaw
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		if ot, ok := unknownRaw["$objectType"].(string); ok && ot != "" {
			*p.Discriminator = ot
		} else {
			*p.Discriminator = "UNKNOWN"
		}
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = *p.Discriminator
		return nil
	}
	return errors.New(fmt.Sprintf("Unable to unmarshal for OneOfListReclaimLicenseTokensApiResponseData"))
}

func (p *OneOfListReclaimLicenseTokensApiResponseData) MarshalJSON() ([]byte, error) {
	if p.UnknownValue_ != nil {
		return json.Marshal(p.UnknownValue_)
	}
	if "List<licensing.v4.config.ReclaimLicenseToken>" == *p.Discriminator {
		return json.Marshal(p.oneOfType31021)
	}
	if "List<licensing.v4.config.ReclaimLicenseTokenProjection>" == *p.Discriminator {
		return json.Marshal(p.oneOfType401)
	}
	if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
		return json.Marshal(p.oneOfType400)
	}
	return nil, errors.New("No value to marshal for OneOfListReclaimLicenseTokensApiResponseData")
}

type OneOfDownloadClusterSummaryFileApiResponseData struct {
	Discriminator *string                `json:"-"`
	ObjectType_   *string                `json:"-"`
	oneOfType4000 *FileDetail            `json:"-"`
	oneOfType400  *import1.ErrorResponse `json:"-"`
	// Holds data with unknown oneOf types
	UnknownValue_ interface{} `json:"-"`
}

func NewOneOfDownloadClusterSummaryFileApiResponseData() *OneOfDownloadClusterSummaryFileApiResponseData {
	p := new(OneOfDownloadClusterSummaryFileApiResponseData)
	p.Discriminator = new(string)
	p.ObjectType_ = new(string)
	return p
}

func (p *OneOfDownloadClusterSummaryFileApiResponseData) SetValue(v interface{}) error {
	if nil == p {
		return errors.New(fmt.Sprintf("OneOfDownloadClusterSummaryFileApiResponseData is nil"))
	}
	switch v.(type) {
	case FileDetail:
		if nil == p.oneOfType4000 {
			p.oneOfType4000 = new(FileDetail)
		}
		*p.oneOfType4000 = v.(FileDetail)
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		*p.Discriminator = "FileDetail"
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = "FileDetail"
	case import1.ErrorResponse:
		if nil == p.oneOfType400 {
			p.oneOfType400 = new(import1.ErrorResponse)
		}
		*p.oneOfType400 = v.(import1.ErrorResponse)
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		*p.Discriminator = *p.oneOfType400.ObjectType_
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = *p.oneOfType400.ObjectType_
	default:
		return errors.New(fmt.Sprintf("%T(%v) is not expected type", v, v))
	}
	return nil
}

func (p *OneOfDownloadClusterSummaryFileApiResponseData) GetValue() interface{} {
	if p.UnknownValue_ != nil {
		return p.UnknownValue_
	}
	if p.oneOfType4000 != nil && "FileDetail" == *p.Discriminator {
		return *p.oneOfType4000
	}
	if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
		return *p.oneOfType400
	}
	return nil
}

func (p *OneOfDownloadClusterSummaryFileApiResponseData) UnmarshalJSON(b []byte) error {
	p.UnknownValue_ = nil
	// Try to handle nested structure like {"": {"value": {...}}}
	// This recursively unwraps {"field": {"value": {...}}} patterns for nested oneOf fields
	var rawMap map[string]interface{}
	if err := json.Unmarshal(b, &rawMap); err == nil {
		// Check if this field name exists in the map (handles nested structure)
		if nestedMap, ok := rawMap["FileDetail"].(map[string]interface{}); ok {
			// Check for "value" wrapper
			if valueData, ok := nestedMap["value"]; ok {
				valueJSON, marshalErr := json.Marshal(valueData)
				if marshalErr == nil {
					vOneOfType4000 := new(FileDetail)
					var unmarshalErr error
					// Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
					unmarshalErr = json.Unmarshal(valueJSON, vOneOfType4000)
					if unmarshalErr == nil {
						if nil == p.oneOfType4000 {
							p.oneOfType4000 = new(FileDetail)
						}
						*p.oneOfType4000 = *vOneOfType4000
						if nil == p.Discriminator {
							p.Discriminator = new(string)
						}
						*p.Discriminator = "FileDetail"
						if nil == p.ObjectType_ {
							p.ObjectType_ = new(string)
						}
						*p.ObjectType_ = "FileDetail"
						return nil
					}
				}
			}
		}
		// Check if this field name exists in the map (handles nested structure)
		if nestedMap, ok := rawMap["ObjectType_"].(map[string]interface{}); ok {
			// Check for "value" wrapper
			if valueData, ok := nestedMap["value"]; ok {
				valueJSON, marshalErr := json.Marshal(valueData)
				if marshalErr == nil {
					vOneOfType400 := new(import1.ErrorResponse)
					var unmarshalErr error
					// Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
					unmarshalErr = json.Unmarshal(valueJSON, vOneOfType400)
					if unmarshalErr == nil {
						// For struct items, verify the ObjectType matches
						if vOneOfType400.ObjectType_ != nil && "licensing.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
							if nil == p.oneOfType400 {
								p.oneOfType400 = new(import1.ErrorResponse)
							}
							*p.oneOfType400 = *vOneOfType400
							if nil == p.Discriminator {
								p.Discriminator = new(string)
							}
							*p.Discriminator = *p.oneOfType400.ObjectType_
							if nil == p.ObjectType_ {
								p.ObjectType_ = new(string)
							}
							*p.ObjectType_ = *p.oneOfType400.ObjectType_
							return nil
						}
					}
				}
			}
		}
	}

	// Fallback: try direct unmarshalling (for non-nested structures)
	vOneOfType4000 := new(FileDetail)
	if err := json.Unmarshal(b, vOneOfType4000); err == nil {
		if nil == p.oneOfType4000 {
			p.oneOfType4000 = new(FileDetail)
		}
		*p.oneOfType4000 = *vOneOfType4000
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		*p.Discriminator = "FileDetail"
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = "FileDetail"
		return nil
	}
	vOneOfType400 := new(import1.ErrorResponse)
	if err := json.Unmarshal(b, vOneOfType400); err == nil {
		if vOneOfType400.ObjectType_ != nil && "licensing.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
			if nil == p.oneOfType400 {
				p.oneOfType400 = new(import1.ErrorResponse)
			}
			*p.oneOfType400 = *vOneOfType400
			if nil == p.Discriminator {
				p.Discriminator = new(string)
			}
			*p.Discriminator = *p.oneOfType400.ObjectType_
			if nil == p.ObjectType_ {
				p.ObjectType_ = new(string)
			}
			*p.ObjectType_ = *p.oneOfType400.ObjectType_
			return nil
		}
	}
	// Store raw when no known variant matched
	var unknownRaw map[string]interface{}
	if err := json.Unmarshal(b, &unknownRaw); err == nil {
		p.UnknownValue_ = unknownRaw
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		if ot, ok := unknownRaw["$objectType"].(string); ok && ot != "" {
			*p.Discriminator = ot
		} else {
			*p.Discriminator = "UNKNOWN"
		}
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = *p.Discriminator
		return nil
	}
	return errors.New(fmt.Sprintf("Unable to unmarshal for OneOfDownloadClusterSummaryFileApiResponseData"))
}

func (p *OneOfDownloadClusterSummaryFileApiResponseData) MarshalJSON() ([]byte, error) {
	if p.UnknownValue_ != nil {
		return json.Marshal(p.UnknownValue_)
	}
	if p.oneOfType4000 != nil && "FileDetail" == *p.Discriminator {
		return json.Marshal(p.oneOfType4000)
	}
	if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
		return json.Marshal(p.oneOfType400)
	}
	return nil, errors.New("No value to marshal for OneOfDownloadClusterSummaryFileApiResponseData")
}

type OneOfListLicensesApiResponseData struct {
	Discriminator  *string                `json:"-"`
	ObjectType_    *string                `json:"-"`
	oneOfType401   []LicenseProjection    `json:"-"`
	oneOfType21003 []License              `json:"-"`
	oneOfType400   *import1.ErrorResponse `json:"-"`
	// Holds data with unknown oneOf types
	UnknownValue_ interface{} `json:"-"`
}

func NewOneOfListLicensesApiResponseData() *OneOfListLicensesApiResponseData {
	p := new(OneOfListLicensesApiResponseData)
	p.Discriminator = new(string)
	p.ObjectType_ = new(string)
	return p
}

func (p *OneOfListLicensesApiResponseData) SetValue(v interface{}) error {
	if nil == p {
		return errors.New(fmt.Sprintf("OneOfListLicensesApiResponseData is nil"))
	}
	switch v.(type) {
	case []LicenseProjection:
		p.oneOfType401 = v.([]LicenseProjection)
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		*p.Discriminator = "List<licensing.v4.config.LicenseProjection>"
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = "List<licensing.v4.config.LicenseProjection>"
	case []License:
		p.oneOfType21003 = v.([]License)
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		*p.Discriminator = "List<licensing.v4.config.License>"
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = "List<licensing.v4.config.License>"
	case import1.ErrorResponse:
		if nil == p.oneOfType400 {
			p.oneOfType400 = new(import1.ErrorResponse)
		}
		*p.oneOfType400 = v.(import1.ErrorResponse)
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		*p.Discriminator = *p.oneOfType400.ObjectType_
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = *p.oneOfType400.ObjectType_
	default:
		return errors.New(fmt.Sprintf("%T(%v) is not expected type", v, v))
	}
	return nil
}

func (p *OneOfListLicensesApiResponseData) GetValue() interface{} {
	if p.UnknownValue_ != nil {
		return p.UnknownValue_
	}
	if "List<licensing.v4.config.LicenseProjection>" == *p.Discriminator {
		return p.oneOfType401
	}
	if "List<licensing.v4.config.License>" == *p.Discriminator {
		return p.oneOfType21003
	}
	if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
		return *p.oneOfType400
	}
	return nil
}

func (p *OneOfListLicensesApiResponseData) UnmarshalJSON(b []byte) error {
	p.UnknownValue_ = nil
	// Try to handle nested structure like {"": {"value": {...}}}
	// This recursively unwraps {"field": {"value": {...}}} patterns for nested oneOf fields
	var rawMap map[string]interface{}
	if err := json.Unmarshal(b, &rawMap); err == nil {
		// Check if this field name exists in the map (handles nested structure)
		if nestedMap, ok := rawMap["List<licensing.v4.config.LicenseProjection>"].(map[string]interface{}); ok {
			// Check for "value" wrapper
			if valueData, ok := nestedMap["value"]; ok {
				valueJSON, marshalErr := json.Marshal(valueData)
				if marshalErr == nil {
					vOneOfType401 := new([]LicenseProjection)
					var unmarshalErr error
					// Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
					unmarshalErr = json.Unmarshal(valueJSON, vOneOfType401)
					if unmarshalErr == nil {
						// For arrays, verify the array item ObjectType matches
						if vOneOfType401 == nil || len(*vOneOfType401) == 0 || ((*vOneOfType401)[0].ObjectType_ != nil && "licensing.v4.config.LicenseProjection" == *((*vOneOfType401)[0].ObjectType_)) {
							p.oneOfType401 = *vOneOfType401
							if nil == p.Discriminator {
								p.Discriminator = new(string)
							}
							*p.Discriminator = "List<licensing.v4.config.LicenseProjection>"
							if nil == p.ObjectType_ {
								p.ObjectType_ = new(string)
							}
							*p.ObjectType_ = "List<licensing.v4.config.LicenseProjection>"
							return nil
						}
					}
				}
			}
		}
		// Check if this field name exists in the map (handles nested structure)
		if nestedMap, ok := rawMap["List<licensing.v4.config.License>"].(map[string]interface{}); ok {
			// Check for "value" wrapper
			if valueData, ok := nestedMap["value"]; ok {
				valueJSON, marshalErr := json.Marshal(valueData)
				if marshalErr == nil {
					vOneOfType21003 := new([]License)
					var unmarshalErr error
					// Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
					unmarshalErr = json.Unmarshal(valueJSON, vOneOfType21003)
					if unmarshalErr == nil {
						// For arrays, verify the array item ObjectType matches
						if vOneOfType21003 == nil || len(*vOneOfType21003) == 0 || ((*vOneOfType21003)[0].ObjectType_ != nil && "licensing.v4.config.License" == *((*vOneOfType21003)[0].ObjectType_)) {
							p.oneOfType21003 = *vOneOfType21003
							if nil == p.Discriminator {
								p.Discriminator = new(string)
							}
							*p.Discriminator = "List<licensing.v4.config.License>"
							if nil == p.ObjectType_ {
								p.ObjectType_ = new(string)
							}
							*p.ObjectType_ = "List<licensing.v4.config.License>"
							return nil
						}
					}
				}
			}
		}
		// Check if this field name exists in the map (handles nested structure)
		if nestedMap, ok := rawMap["ObjectType_"].(map[string]interface{}); ok {
			// Check for "value" wrapper
			if valueData, ok := nestedMap["value"]; ok {
				valueJSON, marshalErr := json.Marshal(valueData)
				if marshalErr == nil {
					vOneOfType400 := new(import1.ErrorResponse)
					var unmarshalErr error
					// Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
					unmarshalErr = json.Unmarshal(valueJSON, vOneOfType400)
					if unmarshalErr == nil {
						// For struct items, verify the ObjectType matches
						if vOneOfType400.ObjectType_ != nil && "licensing.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
							if nil == p.oneOfType400 {
								p.oneOfType400 = new(import1.ErrorResponse)
							}
							*p.oneOfType400 = *vOneOfType400
							if nil == p.Discriminator {
								p.Discriminator = new(string)
							}
							*p.Discriminator = *p.oneOfType400.ObjectType_
							if nil == p.ObjectType_ {
								p.ObjectType_ = new(string)
							}
							*p.ObjectType_ = *p.oneOfType400.ObjectType_
							return nil
						}
					}
				}
			}
		}
	}

	// Fallback: try direct unmarshalling (for non-nested structures)
	vOneOfType401 := new([]LicenseProjection)
	if err := json.Unmarshal(b, vOneOfType401); err == nil {
		if len(*vOneOfType401) == 0 || (vOneOfType401 != nil && (*vOneOfType401)[0].ObjectType_ != nil && "licensing.v4.config.LicenseProjection" == *((*vOneOfType401)[0].ObjectType_)) {
			p.oneOfType401 = *vOneOfType401
			if nil == p.Discriminator {
				p.Discriminator = new(string)
			}
			*p.Discriminator = "List<licensing.v4.config.LicenseProjection>"
			if nil == p.ObjectType_ {
				p.ObjectType_ = new(string)
			}
			*p.ObjectType_ = "List<licensing.v4.config.LicenseProjection>"
			return nil
		}
	}
	vOneOfType21003 := new([]License)
	if err := json.Unmarshal(b, vOneOfType21003); err == nil {
		if len(*vOneOfType21003) == 0 || (vOneOfType21003 != nil && (*vOneOfType21003)[0].ObjectType_ != nil && "licensing.v4.config.License" == *((*vOneOfType21003)[0].ObjectType_)) {
			p.oneOfType21003 = *vOneOfType21003
			if nil == p.Discriminator {
				p.Discriminator = new(string)
			}
			*p.Discriminator = "List<licensing.v4.config.License>"
			if nil == p.ObjectType_ {
				p.ObjectType_ = new(string)
			}
			*p.ObjectType_ = "List<licensing.v4.config.License>"
			return nil
		}
	}
	vOneOfType400 := new(import1.ErrorResponse)
	if err := json.Unmarshal(b, vOneOfType400); err == nil {
		if vOneOfType400.ObjectType_ != nil && "licensing.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
			if nil == p.oneOfType400 {
				p.oneOfType400 = new(import1.ErrorResponse)
			}
			*p.oneOfType400 = *vOneOfType400
			if nil == p.Discriminator {
				p.Discriminator = new(string)
			}
			*p.Discriminator = *p.oneOfType400.ObjectType_
			if nil == p.ObjectType_ {
				p.ObjectType_ = new(string)
			}
			*p.ObjectType_ = *p.oneOfType400.ObjectType_
			return nil
		}
	}
	// Store raw when no known variant matched
	var unknownRaw map[string]interface{}
	if err := json.Unmarshal(b, &unknownRaw); err == nil {
		p.UnknownValue_ = unknownRaw
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		if ot, ok := unknownRaw["$objectType"].(string); ok && ot != "" {
			*p.Discriminator = ot
		} else {
			*p.Discriminator = "UNKNOWN"
		}
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = *p.Discriminator
		return nil
	}
	return errors.New(fmt.Sprintf("Unable to unmarshal for OneOfListLicensesApiResponseData"))
}

func (p *OneOfListLicensesApiResponseData) MarshalJSON() ([]byte, error) {
	if p.UnknownValue_ != nil {
		return json.Marshal(p.UnknownValue_)
	}
	if "List<licensing.v4.config.LicenseProjection>" == *p.Discriminator {
		return json.Marshal(p.oneOfType401)
	}
	if "List<licensing.v4.config.License>" == *p.Discriminator {
		return json.Marshal(p.oneOfType21003)
	}
	if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
		return json.Marshal(p.oneOfType400)
	}
	return nil, errors.New("No value to marshal for OneOfListLicensesApiResponseData")
}

type OneOfListRecommendationsApiResponseData struct {
	Discriminator  *string                `json:"-"`
	ObjectType_    *string                `json:"-"`
	oneOfType400   *import1.ErrorResponse `json:"-"`
	oneOfType21003 []Recommendation       `json:"-"`
	// Holds data with unknown oneOf types
	UnknownValue_ interface{} `json:"-"`
}

func NewOneOfListRecommendationsApiResponseData() *OneOfListRecommendationsApiResponseData {
	p := new(OneOfListRecommendationsApiResponseData)
	p.Discriminator = new(string)
	p.ObjectType_ = new(string)
	return p
}

func (p *OneOfListRecommendationsApiResponseData) SetValue(v interface{}) error {
	if nil == p {
		return errors.New(fmt.Sprintf("OneOfListRecommendationsApiResponseData is nil"))
	}
	switch v.(type) {
	case import1.ErrorResponse:
		if nil == p.oneOfType400 {
			p.oneOfType400 = new(import1.ErrorResponse)
		}
		*p.oneOfType400 = v.(import1.ErrorResponse)
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		*p.Discriminator = *p.oneOfType400.ObjectType_
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = *p.oneOfType400.ObjectType_
	case []Recommendation:
		p.oneOfType21003 = v.([]Recommendation)
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		*p.Discriminator = "List<licensing.v4.config.Recommendation>"
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = "List<licensing.v4.config.Recommendation>"
	default:
		return errors.New(fmt.Sprintf("%T(%v) is not expected type", v, v))
	}
	return nil
}

func (p *OneOfListRecommendationsApiResponseData) GetValue() interface{} {
	if p.UnknownValue_ != nil {
		return p.UnknownValue_
	}
	if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
		return *p.oneOfType400
	}
	if "List<licensing.v4.config.Recommendation>" == *p.Discriminator {
		return p.oneOfType21003
	}
	return nil
}

func (p *OneOfListRecommendationsApiResponseData) UnmarshalJSON(b []byte) error {
	p.UnknownValue_ = nil
	// Try to handle nested structure like {"": {"value": {...}}}
	// This recursively unwraps {"field": {"value": {...}}} patterns for nested oneOf fields
	var rawMap map[string]interface{}
	if err := json.Unmarshal(b, &rawMap); err == nil {
		// Check if this field name exists in the map (handles nested structure)
		if nestedMap, ok := rawMap["ObjectType_"].(map[string]interface{}); ok {
			// Check for "value" wrapper
			if valueData, ok := nestedMap["value"]; ok {
				valueJSON, marshalErr := json.Marshal(valueData)
				if marshalErr == nil {
					vOneOfType400 := new(import1.ErrorResponse)
					var unmarshalErr error
					// Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
					unmarshalErr = json.Unmarshal(valueJSON, vOneOfType400)
					if unmarshalErr == nil {
						// For struct items, verify the ObjectType matches
						if vOneOfType400.ObjectType_ != nil && "licensing.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
							if nil == p.oneOfType400 {
								p.oneOfType400 = new(import1.ErrorResponse)
							}
							*p.oneOfType400 = *vOneOfType400
							if nil == p.Discriminator {
								p.Discriminator = new(string)
							}
							*p.Discriminator = *p.oneOfType400.ObjectType_
							if nil == p.ObjectType_ {
								p.ObjectType_ = new(string)
							}
							*p.ObjectType_ = *p.oneOfType400.ObjectType_
							return nil
						}
					}
				}
			}
		}
		// Check if this field name exists in the map (handles nested structure)
		if nestedMap, ok := rawMap["List<licensing.v4.config.Recommendation>"].(map[string]interface{}); ok {
			// Check for "value" wrapper
			if valueData, ok := nestedMap["value"]; ok {
				valueJSON, marshalErr := json.Marshal(valueData)
				if marshalErr == nil {
					vOneOfType21003 := new([]Recommendation)
					var unmarshalErr error
					// Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
					unmarshalErr = json.Unmarshal(valueJSON, vOneOfType21003)
					if unmarshalErr == nil {
						// For arrays, verify the array item ObjectType matches
						if vOneOfType21003 == nil || len(*vOneOfType21003) == 0 || ((*vOneOfType21003)[0].ObjectType_ != nil && "licensing.v4.config.Recommendation" == *((*vOneOfType21003)[0].ObjectType_)) {
							p.oneOfType21003 = *vOneOfType21003
							if nil == p.Discriminator {
								p.Discriminator = new(string)
							}
							*p.Discriminator = "List<licensing.v4.config.Recommendation>"
							if nil == p.ObjectType_ {
								p.ObjectType_ = new(string)
							}
							*p.ObjectType_ = "List<licensing.v4.config.Recommendation>"
							return nil
						}
					}
				}
			}
		}
	}

	// Fallback: try direct unmarshalling (for non-nested structures)
	vOneOfType400 := new(import1.ErrorResponse)
	if err := json.Unmarshal(b, vOneOfType400); err == nil {
		if vOneOfType400.ObjectType_ != nil && "licensing.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
			if nil == p.oneOfType400 {
				p.oneOfType400 = new(import1.ErrorResponse)
			}
			*p.oneOfType400 = *vOneOfType400
			if nil == p.Discriminator {
				p.Discriminator = new(string)
			}
			*p.Discriminator = *p.oneOfType400.ObjectType_
			if nil == p.ObjectType_ {
				p.ObjectType_ = new(string)
			}
			*p.ObjectType_ = *p.oneOfType400.ObjectType_
			return nil
		}
	}
	vOneOfType21003 := new([]Recommendation)
	if err := json.Unmarshal(b, vOneOfType21003); err == nil {
		if len(*vOneOfType21003) == 0 || (vOneOfType21003 != nil && (*vOneOfType21003)[0].ObjectType_ != nil && "licensing.v4.config.Recommendation" == *((*vOneOfType21003)[0].ObjectType_)) {
			p.oneOfType21003 = *vOneOfType21003
			if nil == p.Discriminator {
				p.Discriminator = new(string)
			}
			*p.Discriminator = "List<licensing.v4.config.Recommendation>"
			if nil == p.ObjectType_ {
				p.ObjectType_ = new(string)
			}
			*p.ObjectType_ = "List<licensing.v4.config.Recommendation>"
			return nil
		}
	}
	// Store raw when no known variant matched
	var unknownRaw map[string]interface{}
	if err := json.Unmarshal(b, &unknownRaw); err == nil {
		p.UnknownValue_ = unknownRaw
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		if ot, ok := unknownRaw["$objectType"].(string); ok && ot != "" {
			*p.Discriminator = ot
		} else {
			*p.Discriminator = "UNKNOWN"
		}
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = *p.Discriminator
		return nil
	}
	return errors.New(fmt.Sprintf("Unable to unmarshal for OneOfListRecommendationsApiResponseData"))
}

func (p *OneOfListRecommendationsApiResponseData) MarshalJSON() ([]byte, error) {
	if p.UnknownValue_ != nil {
		return json.Marshal(p.UnknownValue_)
	}
	if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
		return json.Marshal(p.oneOfType400)
	}
	if "List<licensing.v4.config.Recommendation>" == *p.Discriminator {
		return json.Marshal(p.oneOfType21003)
	}
	return nil, errors.New("No value to marshal for OneOfListRecommendationsApiResponseData")
}

type FileDetail struct {
	Path        *string `json:"-"`
	ObjectType_ *string `json:"-"`
}

func NewFileDetail() *FileDetail {
	p := new(FileDetail)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "FileDetail"

	return p
}
