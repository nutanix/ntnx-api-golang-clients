/*
 * Generated file models/dataprotection/v4/content/content_model.go.
 *
 * Product version: 4.4.3
 *
 * Part of the Nutanix Data Protection APIs
 *
 * (c) 2026 Nutanix Inc.  All rights reserved
 *
 */

/*
  Module dataprotection.v4.content of Nutanix Data Protection APIs
*/
package content

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	import2 "github.com/nutanix/ntnx-api-golang-clients/dataprotection-go-client/v4/models/common/v1/response"
	import1 "github.com/nutanix/ntnx-api-golang-clients/dataprotection-go-client/v4/models/dataprotection/v4/error"
)

type BaseRecoveryPointSpec struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	/*
	  Disk recovery point external identifier.
	*/ReferenceDiskRecoveryPointExtId *string `json:"referenceDiskRecoveryPointExtId,omitempty"`
	/*
	  The external identifier that can be used to retrieve the recovery point using its URL.
	*/ReferenceRecoveryPointExtId *string `json:"referenceRecoveryPointExtId,omitempty"`
}

func (p *BaseRecoveryPointSpec) MarshalJSON() ([]byte, error) {
	// Create Alias to avoid infinite recursion
	type Alias BaseRecoveryPointSpec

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

func (p *BaseRecoveryPointSpec) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias BaseRecoveryPointSpec
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewBaseRecoveryPointSpec()

	if known.ObjectType_ != nil {
		p.ObjectType_ = known.ObjectType_
	}
	if known.Reserved_ != nil {
		p.Reserved_ = known.Reserved_
	}
	if known.UnknownFields_ != nil {
		p.UnknownFields_ = known.UnknownFields_
	}
	if known.ReferenceDiskRecoveryPointExtId != nil {
		p.ReferenceDiskRecoveryPointExtId = known.ReferenceDiskRecoveryPointExtId
	}
	if known.ReferenceRecoveryPointExtId != nil {
		p.ReferenceRecoveryPointExtId = known.ReferenceRecoveryPointExtId
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "referenceDiskRecoveryPointExtId")
	delete(allFields, "referenceRecoveryPointExtId")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewBaseRecoveryPointSpec() *BaseRecoveryPointSpec {
	p := new(BaseRecoveryPointSpec)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "dataprotection.v4.content.BaseRecoveryPointSpec"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

/*
Changed region comprising of offset, length, and type of the region.
*/
type ChangedRegion struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	/*
	  The length of the region in bytes. (Required)
	*/Length *int64 `json:"length"`
	/*
	  The start offset of the region in bytes. (Required)
	*/Offset *int64 `json:"offset"`
	// (Required)
	RegionType *RegionType `json:"regionType"`
}

func (p *ChangedRegion) MarshalJSON() ([]byte, error) {
	type ChangedRegionProxy ChangedRegion

	// Step 1: Marshal known fields via proxy to enforce required fields
	baseStruct := struct {
		*ChangedRegionProxy
		Length     *int64      `json:"length,omitempty"`
		Offset     *int64      `json:"offset,omitempty"`
		RegionType *RegionType `json:"regionType,omitempty"`
	}{
		ChangedRegionProxy: (*ChangedRegionProxy)(p),
		Length:             p.Length,
		Offset:             p.Offset,
		RegionType:         p.RegionType,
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

func (p *ChangedRegion) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias ChangedRegion
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewChangedRegion()

	if known.ObjectType_ != nil {
		p.ObjectType_ = known.ObjectType_
	}
	if known.Reserved_ != nil {
		p.Reserved_ = known.Reserved_
	}
	if known.UnknownFields_ != nil {
		p.UnknownFields_ = known.UnknownFields_
	}
	if known.Length != nil {
		p.Length = known.Length
	}
	if known.Offset != nil {
		p.Offset = known.Offset
	}
	if known.RegionType != nil {
		p.RegionType = known.RegionType
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "length")
	delete(allFields, "offset")
	delete(allFields, "regionType")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewChangedRegion() *ChangedRegion {
	p := new(ChangedRegion)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "dataprotection.v4.content.ChangedRegion"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

/*
REST response for all response codes in API path /dataprotection/v4.4/content/recovery-points/{recoveryPointExtId}/vm-recovery-points/{vmRecoveryPointExtId}/disk-recovery-points/{extId}/$actions/compute-changed-regions Post operation
*/
type ChangedVmRegionsApiResponse struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	/*

	 */DataItemDiscriminator_ *string                               `json:"$dataItemDiscriminator,omitempty"`
	Data                      *OneOfChangedVmRegionsApiResponseData `json:"data,omitempty"`
	Metadata                  *import2.ApiResponseMetadata          `json:"metadata,omitempty"`
}

func (p *ChangedVmRegionsApiResponse) MarshalJSON() ([]byte, error) {
	// Create Alias to avoid infinite recursion
	type Alias ChangedVmRegionsApiResponse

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

func (p *ChangedVmRegionsApiResponse) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias ChangedVmRegionsApiResponse
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewChangedVmRegionsApiResponse()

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

func NewChangedVmRegionsApiResponse() *ChangedVmRegionsApiResponse {
	p := new(ChangedVmRegionsApiResponse)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "dataprotection.v4.content.ChangedVmRegionsApiResponse"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

func (p *ChangedVmRegionsApiResponse) GetData() interface{} {
	if nil == p.Data {
		return nil
	}
	return p.Data.GetValue()
}

func (p *ChangedVmRegionsApiResponse) SetData(v interface{}) error {
	if nil == p.Data {
		p.Data = NewOneOfChangedVmRegionsApiResponseData()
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
REST response for all response codes in API path /dataprotection/v4.4/content/recovery-points/{recoveryPointExtId}/volume-group-recovery-points/{volumeGroupRecoveryPointExtId}/disk-recovery-points/{extId}/$actions/compute-changed-regions Post operation
*/
type ChangedVolumeGroupRegionsApiResponse struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	/*

	 */DataItemDiscriminator_ *string                                        `json:"$dataItemDiscriminator,omitempty"`
	Data                      *OneOfChangedVolumeGroupRegionsApiResponseData `json:"data,omitempty"`
	Metadata                  *import2.ApiResponseMetadata                   `json:"metadata,omitempty"`
}

func (p *ChangedVolumeGroupRegionsApiResponse) MarshalJSON() ([]byte, error) {
	// Create Alias to avoid infinite recursion
	type Alias ChangedVolumeGroupRegionsApiResponse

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

func (p *ChangedVolumeGroupRegionsApiResponse) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias ChangedVolumeGroupRegionsApiResponse
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewChangedVolumeGroupRegionsApiResponse()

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

func NewChangedVolumeGroupRegionsApiResponse() *ChangedVolumeGroupRegionsApiResponse {
	p := new(ChangedVolumeGroupRegionsApiResponse)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "dataprotection.v4.content.ChangedVolumeGroupRegionsApiResponse"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

func (p *ChangedVolumeGroupRegionsApiResponse) GetData() interface{} {
	if nil == p.Data {
		return nil
	}
	return p.Data.GetValue()
}

func (p *ChangedVolumeGroupRegionsApiResponse) SetData(v interface{}) error {
	if nil == p.Data {
		p.Data = NewOneOfChangedVolumeGroupRegionsApiResponseData()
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
Represents the operation for which discover cluster API is being called.
*/
type ClusterDiscoverOperation int

const (
	CLUSTERDISCOVEROPERATION_UNKNOWN                 ClusterDiscoverOperation = 0
	CLUSTERDISCOVEROPERATION_REDACTED                ClusterDiscoverOperation = 1
	CLUSTERDISCOVEROPERATION_GET_VSS_METADATA        ClusterDiscoverOperation = 2
	CLUSTERDISCOVEROPERATION_COMPUTE_CHANGED_REGIONS ClusterDiscoverOperation = 3
)

// Returns the name of the enum given an ordinal number
//
// Deprecated: Please use GetName instead of name
func (e *ClusterDiscoverOperation) name(index int) string {
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"GET_VSS_METADATA",
		"COMPUTE_CHANGED_REGIONS",
	}
	if index < 0 || index >= len(names) {
		return "$UNKNOWN"
	}
	return names[index]
}

// Returns the name of the enum
func (e ClusterDiscoverOperation) GetName() string {
	index := int(e)
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"GET_VSS_METADATA",
		"COMPUTE_CHANGED_REGIONS",
	}
	if index < 0 || index >= len(names) {
		return "$UNKNOWN"
	}
	return names[index]
}

// Returns the enum type given a string value
func (e *ClusterDiscoverOperation) index(name string) ClusterDiscoverOperation {
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"GET_VSS_METADATA",
		"COMPUTE_CHANGED_REGIONS",
	}
	for idx := range names {
		if names[idx] == name {
			return ClusterDiscoverOperation(idx)
		}
	}
	return CLUSTERDISCOVEROPERATION_UNKNOWN
}

func (e *ClusterDiscoverOperation) UnmarshalJSON(b []byte) error {
	var enumStr string
	if err := json.Unmarshal(b, &enumStr); err != nil {
		return errors.New(fmt.Sprintf("Unable to unmarshal for ClusterDiscoverOperation:%s", err))
	}
	*e = e.index(enumStr)
	return nil
}

func (e *ClusterDiscoverOperation) MarshalJSON() ([]byte, error) {
	b := bytes.NewBufferString(`"`)
	b.WriteString(e.name(int(*e)))
	b.WriteString(`"`)
	return b.Bytes(), nil
}

func (e ClusterDiscoverOperation) Ref() *ClusterDiscoverOperation {
	return &e
}

/*
Request body containing recovery point specifications for discovering the cluster.
*/
type ClusterDiscoverSpec struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	// (Required)
	Operation *ClusterDiscoverOperation `json:"operation"`
	/*

	 */SpecItemDiscriminator_ *string `json:"$specItemDiscriminator,omitempty"`
	/*
	  Specifications corresponding to the requested operation. (Required)
	*/Spec *OneOfClusterDiscoverSpecSpec `json:"spec"`
}

func (p *ClusterDiscoverSpec) MarshalJSON() ([]byte, error) {
	type ClusterDiscoverSpecProxy ClusterDiscoverSpec

	// Step 1: Marshal known fields via proxy to enforce required fields
	baseStruct := struct {
		*ClusterDiscoverSpecProxy
		Operation *ClusterDiscoverOperation     `json:"operation,omitempty"`
		Spec      *OneOfClusterDiscoverSpecSpec `json:"spec,omitempty"`
	}{
		ClusterDiscoverSpecProxy: (*ClusterDiscoverSpecProxy)(p),
		Operation:                p.Operation,
		Spec:                     p.Spec,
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

func (p *ClusterDiscoverSpec) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias ClusterDiscoverSpec
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewClusterDiscoverSpec()

	if known.ObjectType_ != nil {
		p.ObjectType_ = known.ObjectType_
	}
	if known.Reserved_ != nil {
		p.Reserved_ = known.Reserved_
	}
	if known.UnknownFields_ != nil {
		p.UnknownFields_ = known.UnknownFields_
	}
	if known.Operation != nil {
		p.Operation = known.Operation
	}
	if known.SpecItemDiscriminator_ != nil {
		p.SpecItemDiscriminator_ = known.SpecItemDiscriminator_
	}
	if known.Spec != nil {
		p.Spec = known.Spec
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "operation")
	delete(allFields, "$specItemDiscriminator")
	delete(allFields, "spec")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewClusterDiscoverSpec() *ClusterDiscoverSpec {
	p := new(ClusterDiscoverSpec)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "dataprotection.v4.content.ClusterDiscoverSpec"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

func (p *ClusterDiscoverSpec) GetSpec() interface{} {
	if nil == p.Spec {
		return nil
	}
	return p.Spec.GetValue()
}

func (p *ClusterDiscoverSpec) SetSpec(v interface{}) error {
	if nil == p.Spec {
		p.Spec = NewOneOfClusterDiscoverSpecSpec()
	}
	e := p.Spec.SetValue(v)
	if nil == e {
		if nil == p.SpecItemDiscriminator_ {
			p.SpecItemDiscriminator_ = new(string)
		}
		*p.SpecItemDiscriminator_ = *p.Spec.Discriminator
	}
	return e
}

/*
Specifications required to fetch the cluster information for compute change region operation.
*/
type ComputeChangedRegionsClusterDiscoverSpec struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	/*

	 */DiskRecoveryPointItemDiscriminator_ *string `json:"$diskRecoveryPointItemDiscriminator,omitempty"`
	/*
	  Disk recovery point for compute changed regions operation. (Required)
	*/DiskRecoveryPoint *OneOfComputeChangedRegionsClusterDiscoverSpecDiskRecoveryPoint `json:"diskRecoveryPoint"`
	/*

	 */ReferenceDiskRecoveryPointItemDiscriminator_ *string `json:"$referenceDiskRecoveryPointItemDiscriminator,omitempty"`
	/*
	  Reference disk recovery point for compute changed regions operation.
	*/ReferenceDiskRecoveryPoint *OneOfComputeChangedRegionsClusterDiscoverSpecReferenceDiskRecoveryPoint `json:"referenceDiskRecoveryPoint,omitempty"`
}

func (p *ComputeChangedRegionsClusterDiscoverSpec) MarshalJSON() ([]byte, error) {
	type ComputeChangedRegionsClusterDiscoverSpecProxy ComputeChangedRegionsClusterDiscoverSpec

	// Step 1: Marshal known fields via proxy to enforce required fields
	baseStruct := struct {
		*ComputeChangedRegionsClusterDiscoverSpecProxy
		DiskRecoveryPoint *OneOfComputeChangedRegionsClusterDiscoverSpecDiskRecoveryPoint `json:"diskRecoveryPoint,omitempty"`
	}{
		ComputeChangedRegionsClusterDiscoverSpecProxy: (*ComputeChangedRegionsClusterDiscoverSpecProxy)(p),
		DiskRecoveryPoint: p.DiskRecoveryPoint,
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

func (p *ComputeChangedRegionsClusterDiscoverSpec) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias ComputeChangedRegionsClusterDiscoverSpec
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewComputeChangedRegionsClusterDiscoverSpec()

	if known.ObjectType_ != nil {
		p.ObjectType_ = known.ObjectType_
	}
	if known.Reserved_ != nil {
		p.Reserved_ = known.Reserved_
	}
	if known.UnknownFields_ != nil {
		p.UnknownFields_ = known.UnknownFields_
	}
	if known.DiskRecoveryPointItemDiscriminator_ != nil {
		p.DiskRecoveryPointItemDiscriminator_ = known.DiskRecoveryPointItemDiscriminator_
	}
	if known.DiskRecoveryPoint != nil {
		p.DiskRecoveryPoint = known.DiskRecoveryPoint
	}
	if known.ReferenceDiskRecoveryPointItemDiscriminator_ != nil {
		p.ReferenceDiskRecoveryPointItemDiscriminator_ = known.ReferenceDiskRecoveryPointItemDiscriminator_
	}
	if known.ReferenceDiskRecoveryPoint != nil {
		p.ReferenceDiskRecoveryPoint = known.ReferenceDiskRecoveryPoint
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "$diskRecoveryPointItemDiscriminator")
	delete(allFields, "diskRecoveryPoint")
	delete(allFields, "$referenceDiskRecoveryPointItemDiscriminator")
	delete(allFields, "referenceDiskRecoveryPoint")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewComputeChangedRegionsClusterDiscoverSpec() *ComputeChangedRegionsClusterDiscoverSpec {
	p := new(ComputeChangedRegionsClusterDiscoverSpec)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "dataprotection.v4.content.ComputeChangedRegionsClusterDiscoverSpec"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

func (p *ComputeChangedRegionsClusterDiscoverSpec) GetReferenceDiskRecoveryPoint() interface{} {
	if nil == p.ReferenceDiskRecoveryPoint {
		return nil
	}
	return p.ReferenceDiskRecoveryPoint.GetValue()
}

func (p *ComputeChangedRegionsClusterDiscoverSpec) SetReferenceDiskRecoveryPoint(v interface{}) error {
	if nil == p.ReferenceDiskRecoveryPoint {
		p.ReferenceDiskRecoveryPoint = NewOneOfComputeChangedRegionsClusterDiscoverSpecReferenceDiskRecoveryPoint()
	}
	e := p.ReferenceDiskRecoveryPoint.SetValue(v)
	if nil == e {
		if nil == p.ReferenceDiskRecoveryPointItemDiscriminator_ {
			p.ReferenceDiskRecoveryPointItemDiscriminator_ = new(string)
		}
		*p.ReferenceDiskRecoveryPointItemDiscriminator_ = *p.ReferenceDiskRecoveryPoint.Discriminator
	}
	return e
}

/*
Specifications containing disk recovery point information used to discover the cluster.
*/
type DiskRecoveryPointReference struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	/*
	  Disk recovery point external identifier.
	*/DiskRecoveryPointExtId *string `json:"diskRecoveryPointExtId,omitempty"`
	/*
	  The external identifier that can be used to retrieve the recovery point using its URL.
	*/RecoveryPointExtId *string `json:"recoveryPointExtId,omitempty"`
}

func (p *DiskRecoveryPointReference) MarshalJSON() ([]byte, error) {
	// Create Alias to avoid infinite recursion
	type Alias DiskRecoveryPointReference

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

func (p *DiskRecoveryPointReference) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias DiskRecoveryPointReference
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewDiskRecoveryPointReference()

	if known.ObjectType_ != nil {
		p.ObjectType_ = known.ObjectType_
	}
	if known.Reserved_ != nil {
		p.Reserved_ = known.Reserved_
	}
	if known.UnknownFields_ != nil {
		p.UnknownFields_ = known.UnknownFields_
	}
	if known.DiskRecoveryPointExtId != nil {
		p.DiskRecoveryPointExtId = known.DiskRecoveryPointExtId
	}
	if known.RecoveryPointExtId != nil {
		p.RecoveryPointExtId = known.RecoveryPointExtId
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "diskRecoveryPointExtId")
	delete(allFields, "recoveryPointExtId")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewDiskRecoveryPointReference() *DiskRecoveryPointReference {
	p := new(DiskRecoveryPointReference)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "dataprotection.v4.content.DiskRecoveryPointReference"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

type FileWrapper struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
}

func (p *FileWrapper) MarshalJSON() ([]byte, error) {
	// Create Alias to avoid infinite recursion
	type Alias FileWrapper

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

func (p *FileWrapper) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias FileWrapper
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewFileWrapper()

	if known.ObjectType_ != nil {
		p.ObjectType_ = known.ObjectType_
	}
	if known.Reserved_ != nil {
		p.Reserved_ = known.Reserved_
	}
	if known.UnknownFields_ != nil {
		p.UnknownFields_ = known.UnknownFields_
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewFileWrapper() *FileWrapper {
	p := new(FileWrapper)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "dataprotection.v4.content.FileWrapper"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

/*
REST response for all response codes in API path /dataprotection/v4.4/content/recovery-points/{recoveryPointExtId}/vm-recovery-points/{vmRecoveryPointExtId}/vss-metadata Get operation
*/
type GetVssMetadataApiResponse struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	/*

	 */DataItemDiscriminator_ *string                             `json:"$dataItemDiscriminator,omitempty"`
	Data                      *OneOfGetVssMetadataApiResponseData `json:"data,omitempty"`
	Metadata                  *import2.ApiResponseMetadata        `json:"metadata,omitempty"`
}

func (p *GetVssMetadataApiResponse) MarshalJSON() ([]byte, error) {
	// Create Alias to avoid infinite recursion
	type Alias GetVssMetadataApiResponse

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

func (p *GetVssMetadataApiResponse) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias GetVssMetadataApiResponse
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewGetVssMetadataApiResponse()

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

func NewGetVssMetadataApiResponse() *GetVssMetadataApiResponse {
	p := new(GetVssMetadataApiResponse)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "dataprotection.v4.content.GetVssMetadataApiResponse"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

func (p *GetVssMetadataApiResponse) GetData() interface{} {
	if nil == p.Data {
		return nil
	}
	return p.Data.GetValue()
}

func (p *GetVssMetadataApiResponse) SetData(v interface{}) error {
	if nil == p.Data {
		p.Data = NewOneOfGetVssMetadataApiResponseData()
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
Specification of the get VSS metadata operation.
*/
type GetVssMetadataClusterDiscoverSpec struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	/*
	  The external identifier that can be used to retrieve the VM recovery point using its URL. (Required)
	*/VmRecoveryPointExtId *string `json:"vmRecoveryPointExtId"`
}

func (p *GetVssMetadataClusterDiscoverSpec) MarshalJSON() ([]byte, error) {
	type GetVssMetadataClusterDiscoverSpecProxy GetVssMetadataClusterDiscoverSpec

	// Step 1: Marshal known fields via proxy to enforce required fields
	baseStruct := struct {
		*GetVssMetadataClusterDiscoverSpecProxy
		VmRecoveryPointExtId *string `json:"vmRecoveryPointExtId,omitempty"`
	}{
		GetVssMetadataClusterDiscoverSpecProxy: (*GetVssMetadataClusterDiscoverSpecProxy)(p),
		VmRecoveryPointExtId:                   p.VmRecoveryPointExtId,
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

func (p *GetVssMetadataClusterDiscoverSpec) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias GetVssMetadataClusterDiscoverSpec
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewGetVssMetadataClusterDiscoverSpec()

	if known.ObjectType_ != nil {
		p.ObjectType_ = known.ObjectType_
	}
	if known.Reserved_ != nil {
		p.Reserved_ = known.Reserved_
	}
	if known.UnknownFields_ != nil {
		p.UnknownFields_ = known.UnknownFields_
	}
	if known.VmRecoveryPointExtId != nil {
		p.VmRecoveryPointExtId = known.VmRecoveryPointExtId
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "vmRecoveryPointExtId")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewGetVssMetadataClusterDiscoverSpec() *GetVssMetadataClusterDiscoverSpec {
	p := new(GetVssMetadataClusterDiscoverSpec)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "dataprotection.v4.content.GetVssMetadataClusterDiscoverSpec"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

/*
The type of the region.
*/
type RegionType int

const (
	REGIONTYPE_UNKNOWN  RegionType = 0
	REGIONTYPE_REDACTED RegionType = 1
	REGIONTYPE_ZEROED   RegionType = 2
	REGIONTYPE_REGULAR  RegionType = 3
)

// Returns the name of the enum given an ordinal number
//
// Deprecated: Please use GetName instead of name
func (e *RegionType) name(index int) string {
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"ZEROED",
		"REGULAR",
	}
	if index < 0 || index >= len(names) {
		return "$UNKNOWN"
	}
	return names[index]
}

// Returns the name of the enum
func (e RegionType) GetName() string {
	index := int(e)
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"ZEROED",
		"REGULAR",
	}
	if index < 0 || index >= len(names) {
		return "$UNKNOWN"
	}
	return names[index]
}

// Returns the enum type given a string value
func (e *RegionType) index(name string) RegionType {
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"ZEROED",
		"REGULAR",
	}
	for idx := range names {
		if names[idx] == name {
			return RegionType(idx)
		}
	}
	return REGIONTYPE_UNKNOWN
}

func (e *RegionType) UnmarshalJSON(b []byte) error {
	var enumStr string
	if err := json.Unmarshal(b, &enumStr); err != nil {
		return errors.New(fmt.Sprintf("Unable to unmarshal for RegionType:%s", err))
	}
	*e = e.index(enumStr)
	return nil
}

func (e *RegionType) MarshalJSON() ([]byte, error) {
	b := bytes.NewBufferString(`"`)
	b.WriteString(e.name(int(*e)))
	b.WriteString(`"`)
	return b.Bytes(), nil
}

func (e RegionType) Ref() *RegionType {
	return &e
}

/*
Pass all required IDs to generate a token and discover the cluster. All parameters are optional. However, if a reference disk recovery point needs to be set, the following three parameters must be specified: recoveryPointExtId, vmRecoveryPointExtId, and extId.
*/
type VmDiskRecoveryPointClusterDiscoverSpec struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	/*
	  Disk recovery point external identifier.
	*/ReferenceDiskRecoveryPointExtId *string `json:"referenceDiskRecoveryPointExtId,omitempty"`
	/*
	  The external identifier that can be used to retrieve the recovery point using its URL.
	*/ReferenceRecoveryPointExtId *string `json:"referenceRecoveryPointExtId,omitempty"`
	/*
	  The external identifier that can be used to identify a VM recovery point.
	*/ReferenceVmRecoveryPointExtId *string `json:"referenceVmRecoveryPointExtId,omitempty"`
}

func (p *VmDiskRecoveryPointClusterDiscoverSpec) MarshalJSON() ([]byte, error) {
	// Create Alias to avoid infinite recursion
	type Alias VmDiskRecoveryPointClusterDiscoverSpec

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

func (p *VmDiskRecoveryPointClusterDiscoverSpec) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias VmDiskRecoveryPointClusterDiscoverSpec
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewVmDiskRecoveryPointClusterDiscoverSpec()

	if known.ObjectType_ != nil {
		p.ObjectType_ = known.ObjectType_
	}
	if known.Reserved_ != nil {
		p.Reserved_ = known.Reserved_
	}
	if known.UnknownFields_ != nil {
		p.UnknownFields_ = known.UnknownFields_
	}
	if known.ReferenceDiskRecoveryPointExtId != nil {
		p.ReferenceDiskRecoveryPointExtId = known.ReferenceDiskRecoveryPointExtId
	}
	if known.ReferenceRecoveryPointExtId != nil {
		p.ReferenceRecoveryPointExtId = known.ReferenceRecoveryPointExtId
	}
	if known.ReferenceVmRecoveryPointExtId != nil {
		p.ReferenceVmRecoveryPointExtId = known.ReferenceVmRecoveryPointExtId
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "referenceDiskRecoveryPointExtId")
	delete(allFields, "referenceRecoveryPointExtId")
	delete(allFields, "referenceVmRecoveryPointExtId")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewVmDiskRecoveryPointClusterDiscoverSpec() *VmDiskRecoveryPointClusterDiscoverSpec {
	p := new(VmDiskRecoveryPointClusterDiscoverSpec)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "dataprotection.v4.content.VmDiskRecoveryPointClusterDiscoverSpec"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

/*
Reference to the disk recovery point that is a part of a VM recovery point.
*/
type VmDiskRecoveryPointReference struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	/*
	  Disk recovery point external identifier.
	*/DiskRecoveryPointExtId *string `json:"diskRecoveryPointExtId,omitempty"`
	/*
	  The external identifier that can be used to retrieve the recovery point using its URL.
	*/RecoveryPointExtId *string `json:"recoveryPointExtId,omitempty"`
	/*
	  The external identifier that can be used to identify a VM recovery point.
	*/VmRecoveryPointExtId *string `json:"vmRecoveryPointExtId,omitempty"`
}

func (p *VmDiskRecoveryPointReference) MarshalJSON() ([]byte, error) {
	// Create Alias to avoid infinite recursion
	type Alias VmDiskRecoveryPointReference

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

func (p *VmDiskRecoveryPointReference) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias VmDiskRecoveryPointReference
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewVmDiskRecoveryPointReference()

	if known.ObjectType_ != nil {
		p.ObjectType_ = known.ObjectType_
	}
	if known.Reserved_ != nil {
		p.Reserved_ = known.Reserved_
	}
	if known.UnknownFields_ != nil {
		p.UnknownFields_ = known.UnknownFields_
	}
	if known.DiskRecoveryPointExtId != nil {
		p.DiskRecoveryPointExtId = known.DiskRecoveryPointExtId
	}
	if known.RecoveryPointExtId != nil {
		p.RecoveryPointExtId = known.RecoveryPointExtId
	}
	if known.VmRecoveryPointExtId != nil {
		p.VmRecoveryPointExtId = known.VmRecoveryPointExtId
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "diskRecoveryPointExtId")
	delete(allFields, "recoveryPointExtId")
	delete(allFields, "vmRecoveryPointExtId")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewVmDiskRecoveryPointReference() *VmDiskRecoveryPointReference {
	p := new(VmDiskRecoveryPointReference)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "dataprotection.v4.content.VmDiskRecoveryPointReference"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

/*
Compute changed region parameters. These parameters allow you to specify a start offset, length, block size, and a reference disk recovery point. All parameters are optional. However, if you need to set a reference disk recovery point, you must specify all three parameters: recovery point ID, VM recovery point ID, and disk recovery point ID.
*/
type VmRecoveryPointChangedRegionsComputeSpec struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	/*
	  When blockSizeByte is set, all returned ranges start and end at blockSize addresses, and the changed blocks match the block size. Supported values of blockSizeByte are [32768, 65536, 131072, 262144]. Example: if blockSizeByte is set to 32768 (i.e 32KB), all ranges start at multiple of 32KB and end at multiple of 32KB value.
	*/BlockSizeByte *int64 `json:"blockSizeByte,omitempty"`
	/*
	  The length to compute the changed region. If the value is not provided, then the difference is performed from the start offset to the end of the disk. Note: the end offset might automatically align to a system-defined block boundary.
	*/Length *int64 `json:"length,omitempty"`
	/*
	  The start offset value to compute the changed region. If the value is not provided, then the difference is executed from the offset of 0. Note: the start offset might automatically align to a system-defined block boundary.
	*/Offset *int64 `json:"offset,omitempty"`
	/*
	  Disk recovery point external identifier.
	*/ReferenceDiskRecoveryPointExtId *string `json:"referenceDiskRecoveryPointExtId,omitempty"`
	/*
	  The external identifier that can be used to retrieve the recovery point using its URL.
	*/ReferenceRecoveryPointExtId *string `json:"referenceRecoveryPointExtId,omitempty"`
	/*
	  The external identifier that can be used to identify a VM recovery point.
	*/ReferenceVmRecoveryPointExtId *string `json:"referenceVmRecoveryPointExtId,omitempty"`
}

func (p *VmRecoveryPointChangedRegionsComputeSpec) MarshalJSON() ([]byte, error) {
	// Create Alias to avoid infinite recursion
	type Alias VmRecoveryPointChangedRegionsComputeSpec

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

func (p *VmRecoveryPointChangedRegionsComputeSpec) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias VmRecoveryPointChangedRegionsComputeSpec
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewVmRecoveryPointChangedRegionsComputeSpec()

	if known.ObjectType_ != nil {
		p.ObjectType_ = known.ObjectType_
	}
	if known.Reserved_ != nil {
		p.Reserved_ = known.Reserved_
	}
	if known.UnknownFields_ != nil {
		p.UnknownFields_ = known.UnknownFields_
	}
	if known.BlockSizeByte != nil {
		p.BlockSizeByte = known.BlockSizeByte
	}
	if known.Length != nil {
		p.Length = known.Length
	}
	if known.Offset != nil {
		p.Offset = known.Offset
	}
	if known.ReferenceDiskRecoveryPointExtId != nil {
		p.ReferenceDiskRecoveryPointExtId = known.ReferenceDiskRecoveryPointExtId
	}
	if known.ReferenceRecoveryPointExtId != nil {
		p.ReferenceRecoveryPointExtId = known.ReferenceRecoveryPointExtId
	}
	if known.ReferenceVmRecoveryPointExtId != nil {
		p.ReferenceVmRecoveryPointExtId = known.ReferenceVmRecoveryPointExtId
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "blockSizeByte")
	delete(allFields, "length")
	delete(allFields, "offset")
	delete(allFields, "referenceDiskRecoveryPointExtId")
	delete(allFields, "referenceRecoveryPointExtId")
	delete(allFields, "referenceVmRecoveryPointExtId")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewVmRecoveryPointChangedRegionsComputeSpec() *VmRecoveryPointChangedRegionsComputeSpec {
	p := new(VmRecoveryPointChangedRegionsComputeSpec)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "dataprotection.v4.content.VmRecoveryPointChangedRegionsComputeSpec"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

/*
Pass all required IDs to generate a token and discover the cluster. All parameters are optional. However, if a reference disk recovery point needs to be set, the following three parameters must be specified: recoveryPointExtId,volumeGroupRecoveryPointExtId, and extId.
*/
type VolumeGroupDiskRecoveryPointClusterDiscoverSpec struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	/*
	  Disk recovery point external identifier.
	*/ReferenceDiskRecoveryPointExtId *string `json:"referenceDiskRecoveryPointExtId,omitempty"`
	/*
	  The external identifier that can be used to retrieve the recovery point using its URL.
	*/ReferenceRecoveryPointExtId *string `json:"referenceRecoveryPointExtId,omitempty"`
	/*
	  The external identifier that can be used to retrieve the volume group recovery point using its URL (Note: This attribute will be removed in future releases; therefore, use the volume group recovery point external identifier instead).
	*/ReferenceVolumeGroupRecoveryPointExtId *string `json:"referenceVolumeGroupRecoveryPointExtId,omitempty"`
}

func (p *VolumeGroupDiskRecoveryPointClusterDiscoverSpec) MarshalJSON() ([]byte, error) {
	// Create Alias to avoid infinite recursion
	type Alias VolumeGroupDiskRecoveryPointClusterDiscoverSpec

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

func (p *VolumeGroupDiskRecoveryPointClusterDiscoverSpec) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias VolumeGroupDiskRecoveryPointClusterDiscoverSpec
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewVolumeGroupDiskRecoveryPointClusterDiscoverSpec()

	if known.ObjectType_ != nil {
		p.ObjectType_ = known.ObjectType_
	}
	if known.Reserved_ != nil {
		p.Reserved_ = known.Reserved_
	}
	if known.UnknownFields_ != nil {
		p.UnknownFields_ = known.UnknownFields_
	}
	if known.ReferenceDiskRecoveryPointExtId != nil {
		p.ReferenceDiskRecoveryPointExtId = known.ReferenceDiskRecoveryPointExtId
	}
	if known.ReferenceRecoveryPointExtId != nil {
		p.ReferenceRecoveryPointExtId = known.ReferenceRecoveryPointExtId
	}
	if known.ReferenceVolumeGroupRecoveryPointExtId != nil {
		p.ReferenceVolumeGroupRecoveryPointExtId = known.ReferenceVolumeGroupRecoveryPointExtId
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "referenceDiskRecoveryPointExtId")
	delete(allFields, "referenceRecoveryPointExtId")
	delete(allFields, "referenceVolumeGroupRecoveryPointExtId")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewVolumeGroupDiskRecoveryPointClusterDiscoverSpec() *VolumeGroupDiskRecoveryPointClusterDiscoverSpec {
	p := new(VolumeGroupDiskRecoveryPointClusterDiscoverSpec)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "dataprotection.v4.content.VolumeGroupDiskRecoveryPointClusterDiscoverSpec"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

/*
Specifications containing VM disk recovery point information used to discover the cluster.
*/
type VolumeGroupDiskRecoveryPointReference struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	/*
	  Disk recovery point external identifier.
	*/DiskRecoveryPointExtId *string `json:"diskRecoveryPointExtId,omitempty"`
	/*
	  The external identifier that can be used to retrieve the recovery point using its URL.
	*/RecoveryPointExtId *string `json:"recoveryPointExtId,omitempty"`
	/*
	  The external identifier that can be used to retrieve the volume group recovery point using its URL (Note: This attribute will be removed in future releases; therefore, use the volume group recovery point external identifier instead).
	*/VolumeGroupRecoveryPointExtId *string `json:"volumeGroupRecoveryPointExtId,omitempty"`
}

func (p *VolumeGroupDiskRecoveryPointReference) MarshalJSON() ([]byte, error) {
	// Create Alias to avoid infinite recursion
	type Alias VolumeGroupDiskRecoveryPointReference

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

func (p *VolumeGroupDiskRecoveryPointReference) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias VolumeGroupDiskRecoveryPointReference
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewVolumeGroupDiskRecoveryPointReference()

	if known.ObjectType_ != nil {
		p.ObjectType_ = known.ObjectType_
	}
	if known.Reserved_ != nil {
		p.Reserved_ = known.Reserved_
	}
	if known.UnknownFields_ != nil {
		p.UnknownFields_ = known.UnknownFields_
	}
	if known.DiskRecoveryPointExtId != nil {
		p.DiskRecoveryPointExtId = known.DiskRecoveryPointExtId
	}
	if known.RecoveryPointExtId != nil {
		p.RecoveryPointExtId = known.RecoveryPointExtId
	}
	if known.VolumeGroupRecoveryPointExtId != nil {
		p.VolumeGroupRecoveryPointExtId = known.VolumeGroupRecoveryPointExtId
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "diskRecoveryPointExtId")
	delete(allFields, "recoveryPointExtId")
	delete(allFields, "volumeGroupRecoveryPointExtId")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewVolumeGroupDiskRecoveryPointReference() *VolumeGroupDiskRecoveryPointReference {
	p := new(VolumeGroupDiskRecoveryPointReference)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "dataprotection.v4.content.VolumeGroupDiskRecoveryPointReference"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

/*
Compute changed region parameters. These parameters allow you to specify a start offset, length, block size, and a reference disk recovery point. All parameters are optional. However, if you need to set a reference disk recovery point, you must specify all three parameters: recovery point ID, volume group recovery point ID, and disk recovery point ID.
*/
type VolumeGroupRecoveryPointChangedRegionsComputeSpec struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	/*
	  When blockSizeByte is set, all returned ranges start and end at blockSize addresses, and the changed blocks match the block size. Supported values of blockSizeByte are [32768, 65536, 131072, 262144]. Example: if blockSizeByte is set to 32768 (i.e 32KB), all ranges start at multiple of 32KB and end at multiple of 32KB value.
	*/BlockSizeByte *int64 `json:"blockSizeByte,omitempty"`
	/*
	  The length to compute the changed region. If the value is not provided, then the difference is performed from the start offset to the end of the disk. Note: the end offset might automatically align to a system-defined block boundary.
	*/Length *int64 `json:"length,omitempty"`
	/*
	  The start offset value to compute the changed region. If the value is not provided, then the difference is executed from the offset of 0. Note: the start offset might automatically align to a system-defined block boundary.
	*/Offset *int64 `json:"offset,omitempty"`
	/*
	  Disk recovery point external identifier.
	*/ReferenceDiskRecoveryPointExtId *string `json:"referenceDiskRecoveryPointExtId,omitempty"`
	/*
	  The external identifier that can be used to retrieve the recovery point using its URL.
	*/ReferenceRecoveryPointExtId *string `json:"referenceRecoveryPointExtId,omitempty"`
	/*
	  The external identifier that can be used to retrieve the volume group recovery point using its URL (Note: This attribute will be removed in future releases; therefore, use the volume group recovery point external identifier instead).
	*/ReferenceVolumeGroupRecoveryPointExtId *string `json:"referenceVolumeGroupRecoveryPointExtId,omitempty"`
}

func (p *VolumeGroupRecoveryPointChangedRegionsComputeSpec) MarshalJSON() ([]byte, error) {
	// Create Alias to avoid infinite recursion
	type Alias VolumeGroupRecoveryPointChangedRegionsComputeSpec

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

func (p *VolumeGroupRecoveryPointChangedRegionsComputeSpec) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias VolumeGroupRecoveryPointChangedRegionsComputeSpec
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewVolumeGroupRecoveryPointChangedRegionsComputeSpec()

	if known.ObjectType_ != nil {
		p.ObjectType_ = known.ObjectType_
	}
	if known.Reserved_ != nil {
		p.Reserved_ = known.Reserved_
	}
	if known.UnknownFields_ != nil {
		p.UnknownFields_ = known.UnknownFields_
	}
	if known.BlockSizeByte != nil {
		p.BlockSizeByte = known.BlockSizeByte
	}
	if known.Length != nil {
		p.Length = known.Length
	}
	if known.Offset != nil {
		p.Offset = known.Offset
	}
	if known.ReferenceDiskRecoveryPointExtId != nil {
		p.ReferenceDiskRecoveryPointExtId = known.ReferenceDiskRecoveryPointExtId
	}
	if known.ReferenceRecoveryPointExtId != nil {
		p.ReferenceRecoveryPointExtId = known.ReferenceRecoveryPointExtId
	}
	if known.ReferenceVolumeGroupRecoveryPointExtId != nil {
		p.ReferenceVolumeGroupRecoveryPointExtId = known.ReferenceVolumeGroupRecoveryPointExtId
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "blockSizeByte")
	delete(allFields, "length")
	delete(allFields, "offset")
	delete(allFields, "referenceDiskRecoveryPointExtId")
	delete(allFields, "referenceRecoveryPointExtId")
	delete(allFields, "referenceVolumeGroupRecoveryPointExtId")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewVolumeGroupRecoveryPointChangedRegionsComputeSpec() *VolumeGroupRecoveryPointChangedRegionsComputeSpec {
	p := new(VolumeGroupRecoveryPointChangedRegionsComputeSpec)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "dataprotection.v4.content.VolumeGroupRecoveryPointChangedRegionsComputeSpec"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r4"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

type OneOfChangedVolumeGroupRegionsApiResponseData struct {
	Discriminator *string                `json:"-"`
	ObjectType_   *string                `json:"-"`
	oneOfType400  *import1.ErrorResponse `json:"-"`
	oneOfType2001 []ChangedRegion        `json:"-"`
	// Holds data with unknown oneOf types
	UnknownValue_ interface{} `json:"-"`
}

func NewOneOfChangedVolumeGroupRegionsApiResponseData() *OneOfChangedVolumeGroupRegionsApiResponseData {
	p := new(OneOfChangedVolumeGroupRegionsApiResponseData)
	p.Discriminator = new(string)
	p.ObjectType_ = new(string)
	return p
}

func (p *OneOfChangedVolumeGroupRegionsApiResponseData) SetValue(v interface{}) error {
	if nil == p {
		return errors.New(fmt.Sprintf("OneOfChangedVolumeGroupRegionsApiResponseData is nil"))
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
	case []ChangedRegion:
		p.oneOfType2001 = v.([]ChangedRegion)
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		*p.Discriminator = "List<dataprotection.v4.content.ChangedRegion>"
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = "List<dataprotection.v4.content.ChangedRegion>"
	default:
		return errors.New(fmt.Sprintf("%T(%v) is not expected type", v, v))
	}
	return nil
}

func (p *OneOfChangedVolumeGroupRegionsApiResponseData) GetValue() interface{} {
	if p.UnknownValue_ != nil {
		return p.UnknownValue_
	}
	if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
		return *p.oneOfType400
	}
	if "List<dataprotection.v4.content.ChangedRegion>" == *p.Discriminator {
		return p.oneOfType2001
	}
	return nil
}

func (p *OneOfChangedVolumeGroupRegionsApiResponseData) UnmarshalJSON(b []byte) error {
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
						if vOneOfType400.ObjectType_ != nil && "dataprotection.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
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
		if nestedMap, ok := rawMap["List<dataprotection.v4.content.ChangedRegion>"].(map[string]interface{}); ok {
			// Check for "value" wrapper
			if valueData, ok := nestedMap["value"]; ok {
				valueJSON, marshalErr := json.Marshal(valueData)
				if marshalErr == nil {
					vOneOfType2001 := new([]ChangedRegion)
					var unmarshalErr error
					// Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
					unmarshalErr = json.Unmarshal(valueJSON, vOneOfType2001)
					if unmarshalErr == nil {
						// For arrays, verify the array item ObjectType matches
						if vOneOfType2001 == nil || len(*vOneOfType2001) == 0 || ((*vOneOfType2001)[0].ObjectType_ != nil && "dataprotection.v4.content.ChangedRegion" == *((*vOneOfType2001)[0].ObjectType_)) {
							p.oneOfType2001 = *vOneOfType2001
							if nil == p.Discriminator {
								p.Discriminator = new(string)
							}
							*p.Discriminator = "List<dataprotection.v4.content.ChangedRegion>"
							if nil == p.ObjectType_ {
								p.ObjectType_ = new(string)
							}
							*p.ObjectType_ = "List<dataprotection.v4.content.ChangedRegion>"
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
		if vOneOfType400.ObjectType_ != nil && "dataprotection.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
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
	vOneOfType2001 := new([]ChangedRegion)
	if err := json.Unmarshal(b, vOneOfType2001); err == nil {
		if len(*vOneOfType2001) == 0 || (vOneOfType2001 != nil && (*vOneOfType2001)[0].ObjectType_ != nil && "dataprotection.v4.content.ChangedRegion" == *((*vOneOfType2001)[0].ObjectType_)) {
			p.oneOfType2001 = *vOneOfType2001
			if nil == p.Discriminator {
				p.Discriminator = new(string)
			}
			*p.Discriminator = "List<dataprotection.v4.content.ChangedRegion>"
			if nil == p.ObjectType_ {
				p.ObjectType_ = new(string)
			}
			*p.ObjectType_ = "List<dataprotection.v4.content.ChangedRegion>"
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
	return errors.New(fmt.Sprintf("Unable to unmarshal for OneOfChangedVolumeGroupRegionsApiResponseData"))
}

func (p *OneOfChangedVolumeGroupRegionsApiResponseData) MarshalJSON() ([]byte, error) {
	if p.UnknownValue_ != nil {
		return json.Marshal(p.UnknownValue_)
	}
	if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
		return json.Marshal(p.oneOfType400)
	}
	if "List<dataprotection.v4.content.ChangedRegion>" == *p.Discriminator {
		return json.Marshal(p.oneOfType2001)
	}
	return nil, errors.New("No value to marshal for OneOfChangedVolumeGroupRegionsApiResponseData")
}

type OneOfClusterDiscoverSpecSpec struct {
	Discriminator *string                                   `json:"-"`
	ObjectType_   *string                                   `json:"-"`
	oneOfType2102 *ComputeChangedRegionsClusterDiscoverSpec `json:"-"`
	oneOfType2101 *GetVssMetadataClusterDiscoverSpec        `json:"-"`
	// Holds data with unknown oneOf types
	UnknownValue_ interface{} `json:"-"`
}

func NewOneOfClusterDiscoverSpecSpec() *OneOfClusterDiscoverSpecSpec {
	p := new(OneOfClusterDiscoverSpecSpec)
	p.Discriminator = new(string)
	p.ObjectType_ = new(string)
	return p
}

func (p *OneOfClusterDiscoverSpecSpec) SetValue(v interface{}) error {
	if nil == p {
		return errors.New(fmt.Sprintf("OneOfClusterDiscoverSpecSpec is nil"))
	}
	switch v.(type) {
	case ComputeChangedRegionsClusterDiscoverSpec:
		if nil == p.oneOfType2102 {
			p.oneOfType2102 = new(ComputeChangedRegionsClusterDiscoverSpec)
		}
		*p.oneOfType2102 = v.(ComputeChangedRegionsClusterDiscoverSpec)
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		*p.Discriminator = *p.oneOfType2102.ObjectType_
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = *p.oneOfType2102.ObjectType_
	case GetVssMetadataClusterDiscoverSpec:
		if nil == p.oneOfType2101 {
			p.oneOfType2101 = new(GetVssMetadataClusterDiscoverSpec)
		}
		*p.oneOfType2101 = v.(GetVssMetadataClusterDiscoverSpec)
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		*p.Discriminator = *p.oneOfType2101.ObjectType_
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = *p.oneOfType2101.ObjectType_
	default:
		return errors.New(fmt.Sprintf("%T(%v) is not expected type", v, v))
	}
	return nil
}

func (p *OneOfClusterDiscoverSpecSpec) GetValue() interface{} {
	if p.UnknownValue_ != nil {
		return p.UnknownValue_
	}
	if p.oneOfType2102 != nil && *p.oneOfType2102.ObjectType_ == *p.Discriminator {
		return *p.oneOfType2102
	}
	if p.oneOfType2101 != nil && *p.oneOfType2101.ObjectType_ == *p.Discriminator {
		return *p.oneOfType2101
	}
	return nil
}

func (p *OneOfClusterDiscoverSpecSpec) UnmarshalJSON(b []byte) error {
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
					vOneOfType2102 := new(ComputeChangedRegionsClusterDiscoverSpec)
					var unmarshalErr error
					// Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
					unmarshalErr = json.Unmarshal(valueJSON, vOneOfType2102)
					if unmarshalErr == nil {
						// For struct items, verify the ObjectType matches
						if vOneOfType2102.ObjectType_ != nil && "dataprotection.v4.content.ComputeChangedRegionsClusterDiscoverSpec" == *vOneOfType2102.ObjectType_ {
							if nil == p.oneOfType2102 {
								p.oneOfType2102 = new(ComputeChangedRegionsClusterDiscoverSpec)
							}
							*p.oneOfType2102 = *vOneOfType2102
							if nil == p.Discriminator {
								p.Discriminator = new(string)
							}
							*p.Discriminator = *p.oneOfType2102.ObjectType_
							if nil == p.ObjectType_ {
								p.ObjectType_ = new(string)
							}
							*p.ObjectType_ = *p.oneOfType2102.ObjectType_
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
					vOneOfType2101 := new(GetVssMetadataClusterDiscoverSpec)
					var unmarshalErr error
					// Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
					unmarshalErr = json.Unmarshal(valueJSON, vOneOfType2101)
					if unmarshalErr == nil {
						// For struct items, verify the ObjectType matches
						if vOneOfType2101.ObjectType_ != nil && "dataprotection.v4.content.GetVssMetadataClusterDiscoverSpec" == *vOneOfType2101.ObjectType_ {
							if nil == p.oneOfType2101 {
								p.oneOfType2101 = new(GetVssMetadataClusterDiscoverSpec)
							}
							*p.oneOfType2101 = *vOneOfType2101
							if nil == p.Discriminator {
								p.Discriminator = new(string)
							}
							*p.Discriminator = *p.oneOfType2101.ObjectType_
							if nil == p.ObjectType_ {
								p.ObjectType_ = new(string)
							}
							*p.ObjectType_ = *p.oneOfType2101.ObjectType_
							return nil
						}
					}
				}
			}
		}
	}

	// Fallback: try direct unmarshalling (for non-nested structures)
	vOneOfType2102 := new(ComputeChangedRegionsClusterDiscoverSpec)
	if err := json.Unmarshal(b, vOneOfType2102); err == nil {
		if vOneOfType2102.ObjectType_ != nil && "dataprotection.v4.content.ComputeChangedRegionsClusterDiscoverSpec" == *vOneOfType2102.ObjectType_ {
			if nil == p.oneOfType2102 {
				p.oneOfType2102 = new(ComputeChangedRegionsClusterDiscoverSpec)
			}
			*p.oneOfType2102 = *vOneOfType2102
			if nil == p.Discriminator {
				p.Discriminator = new(string)
			}
			*p.Discriminator = *p.oneOfType2102.ObjectType_
			if nil == p.ObjectType_ {
				p.ObjectType_ = new(string)
			}
			*p.ObjectType_ = *p.oneOfType2102.ObjectType_
			return nil
		}
	}
	vOneOfType2101 := new(GetVssMetadataClusterDiscoverSpec)
	if err := json.Unmarshal(b, vOneOfType2101); err == nil {
		if vOneOfType2101.ObjectType_ != nil && "dataprotection.v4.content.GetVssMetadataClusterDiscoverSpec" == *vOneOfType2101.ObjectType_ {
			if nil == p.oneOfType2101 {
				p.oneOfType2101 = new(GetVssMetadataClusterDiscoverSpec)
			}
			*p.oneOfType2101 = *vOneOfType2101
			if nil == p.Discriminator {
				p.Discriminator = new(string)
			}
			*p.Discriminator = *p.oneOfType2101.ObjectType_
			if nil == p.ObjectType_ {
				p.ObjectType_ = new(string)
			}
			*p.ObjectType_ = *p.oneOfType2101.ObjectType_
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
	return errors.New(fmt.Sprintf("Unable to unmarshal for OneOfClusterDiscoverSpecSpec"))
}

func (p *OneOfClusterDiscoverSpecSpec) MarshalJSON() ([]byte, error) {
	if p.UnknownValue_ != nil {
		return json.Marshal(p.UnknownValue_)
	}
	if p.oneOfType2102 != nil && *p.oneOfType2102.ObjectType_ == *p.Discriminator {
		return json.Marshal(p.oneOfType2102)
	}
	if p.oneOfType2101 != nil && *p.oneOfType2101.ObjectType_ == *p.Discriminator {
		return json.Marshal(p.oneOfType2101)
	}
	return nil, errors.New("No value to marshal for OneOfClusterDiscoverSpecSpec")
}

type OneOfGetVssMetadataApiResponseData struct {
	Discriminator *string                `json:"-"`
	ObjectType_   *string                `json:"-"`
	oneOfType400  *import1.ErrorResponse `json:"-"`
	oneOfType2001 *FileWrapper           `json:"-"`
	// Holds data with unknown oneOf types
	UnknownValue_ interface{} `json:"-"`
}

func NewOneOfGetVssMetadataApiResponseData() *OneOfGetVssMetadataApiResponseData {
	p := new(OneOfGetVssMetadataApiResponseData)
	p.Discriminator = new(string)
	p.ObjectType_ = new(string)
	return p
}

func (p *OneOfGetVssMetadataApiResponseData) SetValue(v interface{}) error {
	if nil == p {
		return errors.New(fmt.Sprintf("OneOfGetVssMetadataApiResponseData is nil"))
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
	case FileWrapper:
		if nil == p.oneOfType2001 {
			p.oneOfType2001 = new(FileWrapper)
		}
		*p.oneOfType2001 = v.(FileWrapper)
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		*p.Discriminator = *p.oneOfType2001.ObjectType_
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = *p.oneOfType2001.ObjectType_
	default:
		return errors.New(fmt.Sprintf("%T(%v) is not expected type", v, v))
	}
	return nil
}

func (p *OneOfGetVssMetadataApiResponseData) GetValue() interface{} {
	if p.UnknownValue_ != nil {
		return p.UnknownValue_
	}
	if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
		return *p.oneOfType400
	}
	if p.oneOfType2001 != nil && *p.oneOfType2001.ObjectType_ == *p.Discriminator {
		return *p.oneOfType2001
	}
	return nil
}

func (p *OneOfGetVssMetadataApiResponseData) UnmarshalJSON(b []byte) error {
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
						if vOneOfType400.ObjectType_ != nil && "dataprotection.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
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
					vOneOfType2001 := new(FileWrapper)
					var unmarshalErr error
					// Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
					unmarshalErr = json.Unmarshal(valueJSON, vOneOfType2001)
					if unmarshalErr == nil {
						// For struct items, verify the ObjectType matches
						if vOneOfType2001.ObjectType_ != nil && "dataprotection.v4.content.FileWrapper" == *vOneOfType2001.ObjectType_ {
							if nil == p.oneOfType2001 {
								p.oneOfType2001 = new(FileWrapper)
							}
							*p.oneOfType2001 = *vOneOfType2001
							if nil == p.Discriminator {
								p.Discriminator = new(string)
							}
							*p.Discriminator = *p.oneOfType2001.ObjectType_
							if nil == p.ObjectType_ {
								p.ObjectType_ = new(string)
							}
							*p.ObjectType_ = *p.oneOfType2001.ObjectType_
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
		if vOneOfType400.ObjectType_ != nil && "dataprotection.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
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
	vOneOfType2001 := new(FileWrapper)
	if err := json.Unmarshal(b, vOneOfType2001); err == nil {
		if vOneOfType2001.ObjectType_ != nil && "dataprotection.v4.content.FileWrapper" == *vOneOfType2001.ObjectType_ {
			if nil == p.oneOfType2001 {
				p.oneOfType2001 = new(FileWrapper)
			}
			*p.oneOfType2001 = *vOneOfType2001
			if nil == p.Discriminator {
				p.Discriminator = new(string)
			}
			*p.Discriminator = *p.oneOfType2001.ObjectType_
			if nil == p.ObjectType_ {
				p.ObjectType_ = new(string)
			}
			*p.ObjectType_ = *p.oneOfType2001.ObjectType_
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
	return errors.New(fmt.Sprintf("Unable to unmarshal for OneOfGetVssMetadataApiResponseData"))
}

func (p *OneOfGetVssMetadataApiResponseData) MarshalJSON() ([]byte, error) {
	if p.UnknownValue_ != nil {
		return json.Marshal(p.UnknownValue_)
	}
	if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
		return json.Marshal(p.oneOfType400)
	}
	if p.oneOfType2001 != nil && *p.oneOfType2001.ObjectType_ == *p.Discriminator {
		return json.Marshal(p.oneOfType2001)
	}
	return nil, errors.New("No value to marshal for OneOfGetVssMetadataApiResponseData")
}

type OneOfComputeChangedRegionsClusterDiscoverSpecDiskRecoveryPoint struct {
	Discriminator *string                                `json:"-"`
	ObjectType_   *string                                `json:"-"`
	oneOfType2102 *VolumeGroupDiskRecoveryPointReference `json:"-"`
	oneOfType2101 *VmDiskRecoveryPointReference          `json:"-"`
	// Holds data with unknown oneOf types
	UnknownValue_ interface{} `json:"-"`
}

func NewOneOfComputeChangedRegionsClusterDiscoverSpecDiskRecoveryPoint() *OneOfComputeChangedRegionsClusterDiscoverSpecDiskRecoveryPoint {
	p := new(OneOfComputeChangedRegionsClusterDiscoverSpecDiskRecoveryPoint)
	p.Discriminator = new(string)
	p.ObjectType_ = new(string)
	return p
}

func (p *OneOfComputeChangedRegionsClusterDiscoverSpecDiskRecoveryPoint) SetValue(v interface{}) error {
	if nil == p {
		return errors.New(fmt.Sprintf("OneOfComputeChangedRegionsClusterDiscoverSpecDiskRecoveryPoint is nil"))
	}
	switch v.(type) {
	case VolumeGroupDiskRecoveryPointReference:
		if nil == p.oneOfType2102 {
			p.oneOfType2102 = new(VolumeGroupDiskRecoveryPointReference)
		}
		*p.oneOfType2102 = v.(VolumeGroupDiskRecoveryPointReference)
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		*p.Discriminator = *p.oneOfType2102.ObjectType_
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = *p.oneOfType2102.ObjectType_
	case VmDiskRecoveryPointReference:
		if nil == p.oneOfType2101 {
			p.oneOfType2101 = new(VmDiskRecoveryPointReference)
		}
		*p.oneOfType2101 = v.(VmDiskRecoveryPointReference)
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		*p.Discriminator = *p.oneOfType2101.ObjectType_
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = *p.oneOfType2101.ObjectType_
	default:
		return errors.New(fmt.Sprintf("%T(%v) is not expected type", v, v))
	}
	return nil
}

func (p *OneOfComputeChangedRegionsClusterDiscoverSpecDiskRecoveryPoint) GetValue() interface{} {
	if p.UnknownValue_ != nil {
		return p.UnknownValue_
	}
	if p.oneOfType2102 != nil && *p.oneOfType2102.ObjectType_ == *p.Discriminator {
		return *p.oneOfType2102
	}
	if p.oneOfType2101 != nil && *p.oneOfType2101.ObjectType_ == *p.Discriminator {
		return *p.oneOfType2101
	}
	return nil
}

func (p *OneOfComputeChangedRegionsClusterDiscoverSpecDiskRecoveryPoint) UnmarshalJSON(b []byte) error {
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
					vOneOfType2102 := new(VolumeGroupDiskRecoveryPointReference)
					var unmarshalErr error
					// Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
					unmarshalErr = json.Unmarshal(valueJSON, vOneOfType2102)
					if unmarshalErr == nil {
						// For struct items, verify the ObjectType matches
						if vOneOfType2102.ObjectType_ != nil && "dataprotection.v4.content.VolumeGroupDiskRecoveryPointReference" == *vOneOfType2102.ObjectType_ {
							if nil == p.oneOfType2102 {
								p.oneOfType2102 = new(VolumeGroupDiskRecoveryPointReference)
							}
							*p.oneOfType2102 = *vOneOfType2102
							if nil == p.Discriminator {
								p.Discriminator = new(string)
							}
							*p.Discriminator = *p.oneOfType2102.ObjectType_
							if nil == p.ObjectType_ {
								p.ObjectType_ = new(string)
							}
							*p.ObjectType_ = *p.oneOfType2102.ObjectType_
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
					vOneOfType2101 := new(VmDiskRecoveryPointReference)
					var unmarshalErr error
					// Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
					unmarshalErr = json.Unmarshal(valueJSON, vOneOfType2101)
					if unmarshalErr == nil {
						// For struct items, verify the ObjectType matches
						if vOneOfType2101.ObjectType_ != nil && "dataprotection.v4.content.VmDiskRecoveryPointReference" == *vOneOfType2101.ObjectType_ {
							if nil == p.oneOfType2101 {
								p.oneOfType2101 = new(VmDiskRecoveryPointReference)
							}
							*p.oneOfType2101 = *vOneOfType2101
							if nil == p.Discriminator {
								p.Discriminator = new(string)
							}
							*p.Discriminator = *p.oneOfType2101.ObjectType_
							if nil == p.ObjectType_ {
								p.ObjectType_ = new(string)
							}
							*p.ObjectType_ = *p.oneOfType2101.ObjectType_
							return nil
						}
					}
				}
			}
		}
	}

	// Fallback: try direct unmarshalling (for non-nested structures)
	vOneOfType2102 := new(VolumeGroupDiskRecoveryPointReference)
	if err := json.Unmarshal(b, vOneOfType2102); err == nil {
		if vOneOfType2102.ObjectType_ != nil && "dataprotection.v4.content.VolumeGroupDiskRecoveryPointReference" == *vOneOfType2102.ObjectType_ {
			if nil == p.oneOfType2102 {
				p.oneOfType2102 = new(VolumeGroupDiskRecoveryPointReference)
			}
			*p.oneOfType2102 = *vOneOfType2102
			if nil == p.Discriminator {
				p.Discriminator = new(string)
			}
			*p.Discriminator = *p.oneOfType2102.ObjectType_
			if nil == p.ObjectType_ {
				p.ObjectType_ = new(string)
			}
			*p.ObjectType_ = *p.oneOfType2102.ObjectType_
			return nil
		}
	}
	vOneOfType2101 := new(VmDiskRecoveryPointReference)
	if err := json.Unmarshal(b, vOneOfType2101); err == nil {
		if vOneOfType2101.ObjectType_ != nil && "dataprotection.v4.content.VmDiskRecoveryPointReference" == *vOneOfType2101.ObjectType_ {
			if nil == p.oneOfType2101 {
				p.oneOfType2101 = new(VmDiskRecoveryPointReference)
			}
			*p.oneOfType2101 = *vOneOfType2101
			if nil == p.Discriminator {
				p.Discriminator = new(string)
			}
			*p.Discriminator = *p.oneOfType2101.ObjectType_
			if nil == p.ObjectType_ {
				p.ObjectType_ = new(string)
			}
			*p.ObjectType_ = *p.oneOfType2101.ObjectType_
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
	return errors.New(fmt.Sprintf("Unable to unmarshal for OneOfComputeChangedRegionsClusterDiscoverSpecDiskRecoveryPoint"))
}

func (p *OneOfComputeChangedRegionsClusterDiscoverSpecDiskRecoveryPoint) MarshalJSON() ([]byte, error) {
	if p.UnknownValue_ != nil {
		return json.Marshal(p.UnknownValue_)
	}
	if p.oneOfType2102 != nil && *p.oneOfType2102.ObjectType_ == *p.Discriminator {
		return json.Marshal(p.oneOfType2102)
	}
	if p.oneOfType2101 != nil && *p.oneOfType2101.ObjectType_ == *p.Discriminator {
		return json.Marshal(p.oneOfType2101)
	}
	return nil, errors.New("No value to marshal for OneOfComputeChangedRegionsClusterDiscoverSpecDiskRecoveryPoint")
}

type OneOfChangedVmRegionsApiResponseData struct {
	Discriminator *string                `json:"-"`
	ObjectType_   *string                `json:"-"`
	oneOfType400  *import1.ErrorResponse `json:"-"`
	oneOfType2001 []ChangedRegion        `json:"-"`
	// Holds data with unknown oneOf types
	UnknownValue_ interface{} `json:"-"`
}

func NewOneOfChangedVmRegionsApiResponseData() *OneOfChangedVmRegionsApiResponseData {
	p := new(OneOfChangedVmRegionsApiResponseData)
	p.Discriminator = new(string)
	p.ObjectType_ = new(string)
	return p
}

func (p *OneOfChangedVmRegionsApiResponseData) SetValue(v interface{}) error {
	if nil == p {
		return errors.New(fmt.Sprintf("OneOfChangedVmRegionsApiResponseData is nil"))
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
	case []ChangedRegion:
		p.oneOfType2001 = v.([]ChangedRegion)
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		*p.Discriminator = "List<dataprotection.v4.content.ChangedRegion>"
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = "List<dataprotection.v4.content.ChangedRegion>"
	default:
		return errors.New(fmt.Sprintf("%T(%v) is not expected type", v, v))
	}
	return nil
}

func (p *OneOfChangedVmRegionsApiResponseData) GetValue() interface{} {
	if p.UnknownValue_ != nil {
		return p.UnknownValue_
	}
	if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
		return *p.oneOfType400
	}
	if "List<dataprotection.v4.content.ChangedRegion>" == *p.Discriminator {
		return p.oneOfType2001
	}
	return nil
}

func (p *OneOfChangedVmRegionsApiResponseData) UnmarshalJSON(b []byte) error {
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
						if vOneOfType400.ObjectType_ != nil && "dataprotection.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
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
		if nestedMap, ok := rawMap["List<dataprotection.v4.content.ChangedRegion>"].(map[string]interface{}); ok {
			// Check for "value" wrapper
			if valueData, ok := nestedMap["value"]; ok {
				valueJSON, marshalErr := json.Marshal(valueData)
				if marshalErr == nil {
					vOneOfType2001 := new([]ChangedRegion)
					var unmarshalErr error
					// Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
					unmarshalErr = json.Unmarshal(valueJSON, vOneOfType2001)
					if unmarshalErr == nil {
						// For arrays, verify the array item ObjectType matches
						if vOneOfType2001 == nil || len(*vOneOfType2001) == 0 || ((*vOneOfType2001)[0].ObjectType_ != nil && "dataprotection.v4.content.ChangedRegion" == *((*vOneOfType2001)[0].ObjectType_)) {
							p.oneOfType2001 = *vOneOfType2001
							if nil == p.Discriminator {
								p.Discriminator = new(string)
							}
							*p.Discriminator = "List<dataprotection.v4.content.ChangedRegion>"
							if nil == p.ObjectType_ {
								p.ObjectType_ = new(string)
							}
							*p.ObjectType_ = "List<dataprotection.v4.content.ChangedRegion>"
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
		if vOneOfType400.ObjectType_ != nil && "dataprotection.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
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
	vOneOfType2001 := new([]ChangedRegion)
	if err := json.Unmarshal(b, vOneOfType2001); err == nil {
		if len(*vOneOfType2001) == 0 || (vOneOfType2001 != nil && (*vOneOfType2001)[0].ObjectType_ != nil && "dataprotection.v4.content.ChangedRegion" == *((*vOneOfType2001)[0].ObjectType_)) {
			p.oneOfType2001 = *vOneOfType2001
			if nil == p.Discriminator {
				p.Discriminator = new(string)
			}
			*p.Discriminator = "List<dataprotection.v4.content.ChangedRegion>"
			if nil == p.ObjectType_ {
				p.ObjectType_ = new(string)
			}
			*p.ObjectType_ = "List<dataprotection.v4.content.ChangedRegion>"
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
	return errors.New(fmt.Sprintf("Unable to unmarshal for OneOfChangedVmRegionsApiResponseData"))
}

func (p *OneOfChangedVmRegionsApiResponseData) MarshalJSON() ([]byte, error) {
	if p.UnknownValue_ != nil {
		return json.Marshal(p.UnknownValue_)
	}
	if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
		return json.Marshal(p.oneOfType400)
	}
	if "List<dataprotection.v4.content.ChangedRegion>" == *p.Discriminator {
		return json.Marshal(p.oneOfType2001)
	}
	return nil, errors.New("No value to marshal for OneOfChangedVmRegionsApiResponseData")
}

type OneOfComputeChangedRegionsClusterDiscoverSpecReferenceDiskRecoveryPoint struct {
	Discriminator *string                                `json:"-"`
	ObjectType_   *string                                `json:"-"`
	oneOfType2104 *VolumeGroupDiskRecoveryPointReference `json:"-"`
	oneOfType2103 *VmDiskRecoveryPointReference          `json:"-"`
	// Holds data with unknown oneOf types
	UnknownValue_ interface{} `json:"-"`
}

func NewOneOfComputeChangedRegionsClusterDiscoverSpecReferenceDiskRecoveryPoint() *OneOfComputeChangedRegionsClusterDiscoverSpecReferenceDiskRecoveryPoint {
	p := new(OneOfComputeChangedRegionsClusterDiscoverSpecReferenceDiskRecoveryPoint)
	p.Discriminator = new(string)
	p.ObjectType_ = new(string)
	return p
}

func (p *OneOfComputeChangedRegionsClusterDiscoverSpecReferenceDiskRecoveryPoint) SetValue(v interface{}) error {
	if nil == p {
		return errors.New(fmt.Sprintf("OneOfComputeChangedRegionsClusterDiscoverSpecReferenceDiskRecoveryPoint is nil"))
	}
	switch v.(type) {
	case VolumeGroupDiskRecoveryPointReference:
		if nil == p.oneOfType2104 {
			p.oneOfType2104 = new(VolumeGroupDiskRecoveryPointReference)
		}
		*p.oneOfType2104 = v.(VolumeGroupDiskRecoveryPointReference)
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		*p.Discriminator = *p.oneOfType2104.ObjectType_
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = *p.oneOfType2104.ObjectType_
	case VmDiskRecoveryPointReference:
		if nil == p.oneOfType2103 {
			p.oneOfType2103 = new(VmDiskRecoveryPointReference)
		}
		*p.oneOfType2103 = v.(VmDiskRecoveryPointReference)
		if nil == p.Discriminator {
			p.Discriminator = new(string)
		}
		*p.Discriminator = *p.oneOfType2103.ObjectType_
		if nil == p.ObjectType_ {
			p.ObjectType_ = new(string)
		}
		*p.ObjectType_ = *p.oneOfType2103.ObjectType_
	default:
		return errors.New(fmt.Sprintf("%T(%v) is not expected type", v, v))
	}
	return nil
}

func (p *OneOfComputeChangedRegionsClusterDiscoverSpecReferenceDiskRecoveryPoint) GetValue() interface{} {
	if p.UnknownValue_ != nil {
		return p.UnknownValue_
	}
	if p.oneOfType2104 != nil && *p.oneOfType2104.ObjectType_ == *p.Discriminator {
		return *p.oneOfType2104
	}
	if p.oneOfType2103 != nil && *p.oneOfType2103.ObjectType_ == *p.Discriminator {
		return *p.oneOfType2103
	}
	return nil
}

func (p *OneOfComputeChangedRegionsClusterDiscoverSpecReferenceDiskRecoveryPoint) UnmarshalJSON(b []byte) error {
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
					vOneOfType2104 := new(VolumeGroupDiskRecoveryPointReference)
					var unmarshalErr error
					// Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
					unmarshalErr = json.Unmarshal(valueJSON, vOneOfType2104)
					if unmarshalErr == nil {
						// For struct items, verify the ObjectType matches
						if vOneOfType2104.ObjectType_ != nil && "dataprotection.v4.content.VolumeGroupDiskRecoveryPointReference" == *vOneOfType2104.ObjectType_ {
							if nil == p.oneOfType2104 {
								p.oneOfType2104 = new(VolumeGroupDiskRecoveryPointReference)
							}
							*p.oneOfType2104 = *vOneOfType2104
							if nil == p.Discriminator {
								p.Discriminator = new(string)
							}
							*p.Discriminator = *p.oneOfType2104.ObjectType_
							if nil == p.ObjectType_ {
								p.ObjectType_ = new(string)
							}
							*p.ObjectType_ = *p.oneOfType2104.ObjectType_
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
					vOneOfType2103 := new(VmDiskRecoveryPointReference)
					var unmarshalErr error
					// Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
					unmarshalErr = json.Unmarshal(valueJSON, vOneOfType2103)
					if unmarshalErr == nil {
						// For struct items, verify the ObjectType matches
						if vOneOfType2103.ObjectType_ != nil && "dataprotection.v4.content.VmDiskRecoveryPointReference" == *vOneOfType2103.ObjectType_ {
							if nil == p.oneOfType2103 {
								p.oneOfType2103 = new(VmDiskRecoveryPointReference)
							}
							*p.oneOfType2103 = *vOneOfType2103
							if nil == p.Discriminator {
								p.Discriminator = new(string)
							}
							*p.Discriminator = *p.oneOfType2103.ObjectType_
							if nil == p.ObjectType_ {
								p.ObjectType_ = new(string)
							}
							*p.ObjectType_ = *p.oneOfType2103.ObjectType_
							return nil
						}
					}
				}
			}
		}
	}

	// Fallback: try direct unmarshalling (for non-nested structures)
	vOneOfType2104 := new(VolumeGroupDiskRecoveryPointReference)
	if err := json.Unmarshal(b, vOneOfType2104); err == nil {
		if vOneOfType2104.ObjectType_ != nil && "dataprotection.v4.content.VolumeGroupDiskRecoveryPointReference" == *vOneOfType2104.ObjectType_ {
			if nil == p.oneOfType2104 {
				p.oneOfType2104 = new(VolumeGroupDiskRecoveryPointReference)
			}
			*p.oneOfType2104 = *vOneOfType2104
			if nil == p.Discriminator {
				p.Discriminator = new(string)
			}
			*p.Discriminator = *p.oneOfType2104.ObjectType_
			if nil == p.ObjectType_ {
				p.ObjectType_ = new(string)
			}
			*p.ObjectType_ = *p.oneOfType2104.ObjectType_
			return nil
		}
	}
	vOneOfType2103 := new(VmDiskRecoveryPointReference)
	if err := json.Unmarshal(b, vOneOfType2103); err == nil {
		if vOneOfType2103.ObjectType_ != nil && "dataprotection.v4.content.VmDiskRecoveryPointReference" == *vOneOfType2103.ObjectType_ {
			if nil == p.oneOfType2103 {
				p.oneOfType2103 = new(VmDiskRecoveryPointReference)
			}
			*p.oneOfType2103 = *vOneOfType2103
			if nil == p.Discriminator {
				p.Discriminator = new(string)
			}
			*p.Discriminator = *p.oneOfType2103.ObjectType_
			if nil == p.ObjectType_ {
				p.ObjectType_ = new(string)
			}
			*p.ObjectType_ = *p.oneOfType2103.ObjectType_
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
	return errors.New(fmt.Sprintf("Unable to unmarshal for OneOfComputeChangedRegionsClusterDiscoverSpecReferenceDiskRecoveryPoint"))
}

func (p *OneOfComputeChangedRegionsClusterDiscoverSpecReferenceDiskRecoveryPoint) MarshalJSON() ([]byte, error) {
	if p.UnknownValue_ != nil {
		return json.Marshal(p.UnknownValue_)
	}
	if p.oneOfType2104 != nil && *p.oneOfType2104.ObjectType_ == *p.Discriminator {
		return json.Marshal(p.oneOfType2104)
	}
	if p.oneOfType2103 != nil && *p.oneOfType2103.ObjectType_ == *p.Discriminator {
		return json.Marshal(p.oneOfType2103)
	}
	return nil, errors.New("No value to marshal for OneOfComputeChangedRegionsClusterDiscoverSpecReferenceDiskRecoveryPoint")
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
