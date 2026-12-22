/*
 * Generated file models/iam/v4/authn/authn_model.go.
 *
 * Product version: 4.2.2
 *
 * Part of the Nutanix Security APIs
 *
 * (c) 2026 Nutanix Inc.  All rights reserved
 *
 */

/*
  Module iam.v4.authn of Nutanix Security APIs
*/
package authn

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	import2 "github.com/nutanix/ntnx-api-golang-clients/security-go-client/v4/models/common/v1/config"
	import1 "github.com/nutanix/ntnx-api-golang-clients/security-go-client/v4/models/common/v1/response"
	"time"
)

/*
Information of bucket access key.
*/
type BucketsAccessKey struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	/*
	  Access key identifier.
	*/AccessKeyId *string `json:"accessKeyId,omitempty"`
	/*
	  Name of the bucket access key. (Required)
	*/AccessKeyName *string `json:"accessKeyName"`
	/*
	  External client to whom this key is allocated.
	*/AssignedTo *string `json:"assignedTo,omitempty"`
	/*
	  Service account user who created the buckets access key.
	*/CreatedBy *string `json:"createdBy,omitempty"`
	/*
	  Creation time for the bucket access key.
	*/CreatedTime *time.Time    `json:"createdTime,omitempty"`
	CreationType  *CreationType `json:"creationType,omitempty"`
	/*
	  The expiry time of the buckets access Key.
	*/ExpiryTime *time.Time `json:"expiryTime,omitempty"`
	/*
	  A globally unique identifier of an instance that is suitable for external consumption.
	*/ExtId *string `json:"extId,omitempty"`
	/*
	  Entity that updated the buckets access key.
	*/LastUpdatedBy *string `json:"lastUpdatedBy,omitempty"`
	/*
	  Creation time for the bucket access key.
	*/LastUpdatedTime *time.Time `json:"lastUpdatedTime,omitempty"`
	/*
	  A HATEOAS style link for the response.  Each link contains a user-friendly name identifying the link and an address for retrieving the particular resource.
	*/Links []import1.ApiLink `json:"links,omitempty"`
	/*
	  This represents secret access key, which will be returned only during access key creation.
	*/SecretAccessKey *string                     `json:"secretAccessKey,omitempty"`
	Status            *BucketsAccessKeyStatusType `json:"status,omitempty"`
	/*
	  A globally unique identifier that represents the tenant that owns this entity. The system automatically assigns it, and it and is immutable from an API consumer perspective (some use cases may cause this ID to change - For instance, a use case may require the transfer of ownership of the entity, but these cases are handled automatically on the server).
	*/TenantId *string `json:"tenantId,omitempty"`
	/*
	  User identifier who owns the bucket access key.
	*/UserId *string `json:"userId,omitempty"`
}

func (p *BucketsAccessKey) MarshalJSON() ([]byte, error) {
	type BucketsAccessKeyProxy BucketsAccessKey

	// Step 1: Marshal known fields via proxy to enforce required fields
	baseStruct := struct {
		*BucketsAccessKeyProxy
		AccessKeyName *string `json:"accessKeyName,omitempty"`
	}{
		BucketsAccessKeyProxy: (*BucketsAccessKeyProxy)(p),
		AccessKeyName:         p.AccessKeyName,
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

func (p *BucketsAccessKey) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias BucketsAccessKey
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewBucketsAccessKey()

	if known.ObjectType_ != nil {
		p.ObjectType_ = known.ObjectType_
	}
	if known.Reserved_ != nil {
		p.Reserved_ = known.Reserved_
	}
	if known.UnknownFields_ != nil {
		p.UnknownFields_ = known.UnknownFields_
	}
	if known.AccessKeyId != nil {
		p.AccessKeyId = known.AccessKeyId
	}
	if known.AccessKeyName != nil {
		p.AccessKeyName = known.AccessKeyName
	}
	if known.AssignedTo != nil {
		p.AssignedTo = known.AssignedTo
	}
	if known.CreatedBy != nil {
		p.CreatedBy = known.CreatedBy
	}
	if known.CreatedTime != nil {
		p.CreatedTime = known.CreatedTime
	}
	if known.CreationType != nil {
		p.CreationType = known.CreationType
	}
	if known.ExpiryTime != nil {
		p.ExpiryTime = known.ExpiryTime
	}
	if known.ExtId != nil {
		p.ExtId = known.ExtId
	}
	if known.LastUpdatedBy != nil {
		p.LastUpdatedBy = known.LastUpdatedBy
	}
	if known.LastUpdatedTime != nil {
		p.LastUpdatedTime = known.LastUpdatedTime
	}
	if known.Links != nil {
		p.Links = known.Links
	}
	if known.SecretAccessKey != nil {
		p.SecretAccessKey = known.SecretAccessKey
	}
	if known.Status != nil {
		p.Status = known.Status
	}
	if known.TenantId != nil {
		p.TenantId = known.TenantId
	}
	if known.UserId != nil {
		p.UserId = known.UserId
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "accessKeyId")
	delete(allFields, "accessKeyName")
	delete(allFields, "assignedTo")
	delete(allFields, "createdBy")
	delete(allFields, "createdTime")
	delete(allFields, "creationType")
	delete(allFields, "expiryTime")
	delete(allFields, "extId")
	delete(allFields, "lastUpdatedBy")
	delete(allFields, "lastUpdatedTime")
	delete(allFields, "links")
	delete(allFields, "secretAccessKey")
	delete(allFields, "status")
	delete(allFields, "tenantId")
	delete(allFields, "userId")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewBucketsAccessKey() *BucketsAccessKey {
	p := new(BucketsAccessKey)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "iam.v4.authn.BucketsAccessKey"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r1.b3"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

/*
The status of the buckets access key, that is, valid, expired or revoked.
*/
type BucketsAccessKeyStatusType int

const (
	BUCKETSACCESSKEYSTATUSTYPE_UNKNOWN  BucketsAccessKeyStatusType = 0
	BUCKETSACCESSKEYSTATUSTYPE_REDACTED BucketsAccessKeyStatusType = 1
	BUCKETSACCESSKEYSTATUSTYPE_VALID    BucketsAccessKeyStatusType = 2
	BUCKETSACCESSKEYSTATUSTYPE_REVOKED  BucketsAccessKeyStatusType = 3
	BUCKETSACCESSKEYSTATUSTYPE_EXPIRED  BucketsAccessKeyStatusType = 4
)

// Returns the name of the enum given an ordinal number
//
// Deprecated: Please use GetName instead of name
func (e *BucketsAccessKeyStatusType) name(index int) string {
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"VALID",
		"REVOKED",
		"EXPIRED",
	}
	if index < 0 || index >= len(names) {
		return "$UNKNOWN"
	}
	return names[index]
}

// Returns the name of the enum
func (e BucketsAccessKeyStatusType) GetName() string {
	index := int(e)
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"VALID",
		"REVOKED",
		"EXPIRED",
	}
	if index < 0 || index >= len(names) {
		return "$UNKNOWN"
	}
	return names[index]
}

// Returns the enum type given a string value
func (e *BucketsAccessKeyStatusType) index(name string) BucketsAccessKeyStatusType {
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"VALID",
		"REVOKED",
		"EXPIRED",
	}
	for idx := range names {
		if names[idx] == name {
			return BucketsAccessKeyStatusType(idx)
		}
	}
	return BUCKETSACCESSKEYSTATUSTYPE_UNKNOWN
}

func (e *BucketsAccessKeyStatusType) UnmarshalJSON(b []byte) error {
	var enumStr string
	if err := json.Unmarshal(b, &enumStr); err != nil {
		return errors.New(fmt.Sprintf("Unable to unmarshal for BucketsAccessKeyStatusType:%s", err))
	}
	*e = e.index(enumStr)
	return nil
}

func (e *BucketsAccessKeyStatusType) MarshalJSON() ([]byte, error) {
	b := bytes.NewBufferString(`"`)
	b.WriteString(e.name(int(*e)))
	b.WriteString(`"`)
	return b.Bytes(), nil
}

func (e BucketsAccessKeyStatusType) Ref() *BucketsAccessKeyStatusType {
	return &e
}

/*
The creation mechanism of this entity.
*/
type CreationType int

const (
	CREATIONTYPE_UNKNOWN        CreationType = 0
	CREATIONTYPE_REDACTED       CreationType = 1
	CREATIONTYPE_PREDEFINED     CreationType = 2
	CREATIONTYPE_USERDEFINED    CreationType = 3
	CREATIONTYPE_SERVICEDEFINED CreationType = 4
)

// Returns the name of the enum given an ordinal number
//
// Deprecated: Please use GetName instead of name
func (e *CreationType) name(index int) string {
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"PREDEFINED",
		"USERDEFINED",
		"SERVICEDEFINED",
	}
	if index < 0 || index >= len(names) {
		return "$UNKNOWN"
	}
	return names[index]
}

// Returns the name of the enum
func (e CreationType) GetName() string {
	index := int(e)
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"PREDEFINED",
		"USERDEFINED",
		"SERVICEDEFINED",
	}
	if index < 0 || index >= len(names) {
		return "$UNKNOWN"
	}
	return names[index]
}

// Returns the enum type given a string value
func (e *CreationType) index(name string) CreationType {
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"PREDEFINED",
		"USERDEFINED",
		"SERVICEDEFINED",
	}
	for idx := range names {
		if names[idx] == name {
			return CreationType(idx)
		}
	}
	return CREATIONTYPE_UNKNOWN
}

func (e *CreationType) UnmarshalJSON(b []byte) error {
	var enumStr string
	if err := json.Unmarshal(b, &enumStr); err != nil {
		return errors.New(fmt.Sprintf("Unable to unmarshal for CreationType:%s", err))
	}
	*e = e.index(enumStr)
	return nil
}

func (e *CreationType) MarshalJSON() ([]byte, error) {
	b := bytes.NewBufferString(`"`)
	b.WriteString(e.name(int(*e)))
	b.WriteString(`"`)
	return b.Bytes(), nil
}

func (e CreationType) Ref() *CreationType {
	return &e
}

/*
Type of the login provider configured.
*/
type IdpType int

const (
	IDPTYPE_UNKNOWN         IdpType = 0
	IDPTYPE_REDACTED        IdpType = 1
	IDPTYPE_LOCAL           IdpType = 2
	IDPTYPE_SAML            IdpType = 3
	IDPTYPE_LDAP            IdpType = 4
	IDPTYPE_CERT            IdpType = 5
	IDPTYPE_SERVICE_ACCOUNT IdpType = 6
)

// Returns the name of the enum given an ordinal number
//
// Deprecated: Please use GetName instead of name
func (e *IdpType) name(index int) string {
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"local",
		"saml",
		"ldap",
		"cert",
		"service_account",
	}
	if index < 0 || index >= len(names) {
		return "$UNKNOWN"
	}
	return names[index]
}

// Returns the name of the enum
func (e IdpType) GetName() string {
	index := int(e)
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"local",
		"saml",
		"ldap",
		"cert",
		"service_account",
	}
	if index < 0 || index >= len(names) {
		return "$UNKNOWN"
	}
	return names[index]
}

// Returns the enum type given a string value
func (e *IdpType) index(name string) IdpType {
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"local",
		"saml",
		"ldap",
		"cert",
		"service_account",
	}
	for idx := range names {
		if names[idx] == name {
			return IdpType(idx)
		}
	}
	return IDPTYPE_UNKNOWN
}

func (e *IdpType) UnmarshalJSON(b []byte) error {
	var enumStr string
	if err := json.Unmarshal(b, &enumStr); err != nil {
		return errors.New(fmt.Sprintf("Unable to unmarshal for IdpType:%s", err))
	}
	*e = e.index(enumStr)
	return nil
}

func (e *IdpType) MarshalJSON() ([]byte, error) {
	b := bytes.NewBufferString(`"`)
	b.WriteString(e.name(int(*e)))
	b.WriteString(`"`)
	return b.Bytes(), nil
}

func (e IdpType) Ref() *IdpType {
	return &e
}

/*
Description of the login provider configured.
*/
type LoginProvider struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	/*
	  Creation time of the login provider.
	*/CreatedTime *time.Time `json:"createdTime,omitempty"`
	/*
	  A globally unique identifier of an instance that is suitable for external consumption.
	*/ExtId *string `json:"extId,omitempty"`
	/*
	  Flag for filtering the connectors for the UI to display.
	*/IsBrowserLoginSupported *bool `json:"isBrowserLoginSupported,omitempty"`
	/*
	  Flag indicating whether the login provider is shared with all projects or not.
	*/IsSharedWithAllProjects *bool `json:"isSharedWithAllProjects,omitempty"`
	/*
	  Last update time of the login provider.
	*/LastUpdatedTime *time.Time `json:"lastUpdatedTime,omitempty"`
	/*
	  A HATEOAS style link for the response.  Each link contains a user-friendly name identifying the link and an address for retrieving the particular resource.
	*/Links []import1.ApiLink `json:"links,omitempty"`
	/*
	  Name of the login provider configured.
	*/Name *string `json:"name,omitempty"`
	/*
	  Project reference for the login provider.
	*/ProjectExtId *string `json:"projectExtId,omitempty"`
	/*
	  List of projects with which the login provider is shared.
	*/SharedWithProjects []string `json:"sharedWithProjects,omitempty"`
	/*
	  A globally unique identifier that represents the tenant that owns this entity. The system automatically assigns it, and it and is immutable from an API consumer perspective (some use cases may cause this ID to change - For instance, a use case may require the transfer of ownership of the entity, but these cases are handled automatically on the server).
	*/TenantId *string  `json:"tenantId,omitempty"`
	Type       *IdpType `json:"type,omitempty"`
}

func (p *LoginProvider) MarshalJSON() ([]byte, error) {
	// Create Alias to avoid infinite recursion
	type Alias LoginProvider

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

func (p *LoginProvider) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias LoginProvider
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewLoginProvider()

	if known.ObjectType_ != nil {
		p.ObjectType_ = known.ObjectType_
	}
	if known.Reserved_ != nil {
		p.Reserved_ = known.Reserved_
	}
	if known.UnknownFields_ != nil {
		p.UnknownFields_ = known.UnknownFields_
	}
	if known.CreatedTime != nil {
		p.CreatedTime = known.CreatedTime
	}
	if known.ExtId != nil {
		p.ExtId = known.ExtId
	}
	if known.IsBrowserLoginSupported != nil {
		p.IsBrowserLoginSupported = known.IsBrowserLoginSupported
	}
	if known.IsSharedWithAllProjects != nil {
		p.IsSharedWithAllProjects = known.IsSharedWithAllProjects
	}
	if known.LastUpdatedTime != nil {
		p.LastUpdatedTime = known.LastUpdatedTime
	}
	if known.Links != nil {
		p.Links = known.Links
	}
	if known.Name != nil {
		p.Name = known.Name
	}
	if known.ProjectExtId != nil {
		p.ProjectExtId = known.ProjectExtId
	}
	if known.SharedWithProjects != nil {
		p.SharedWithProjects = known.SharedWithProjects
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
	delete(allFields, "createdTime")
	delete(allFields, "extId")
	delete(allFields, "isBrowserLoginSupported")
	delete(allFields, "isSharedWithAllProjects")
	delete(allFields, "lastUpdatedTime")
	delete(allFields, "links")
	delete(allFields, "name")
	delete(allFields, "projectExtId")
	delete(allFields, "sharedWithProjects")
	delete(allFields, "tenantId")
	delete(allFields, "type")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewLoginProvider() *LoginProvider {
	p := new(LoginProvider)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "iam.v4.authn.LoginProvider"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r1.b3"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

/*
Information of the user.
*/
type User struct {
	ObjectType_    *string                `json:"$objectType,omitempty"`
	Reserved_      map[string]interface{} `json:"$reserved,omitempty"`
	UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
	/*
	  Indicates additional attributes of the user.
	*/AdditionalAttributes []import2.KVPair `json:"additionalAttributes,omitempty"`
	/*
	  Bucket access keys for the user.
	*/BucketsAccessKeys []BucketsAccessKey `json:"bucketsAccessKeys,omitempty"`
	/*
	  User or Service who created the user.
	*/CreatedBy *string `json:"createdBy,omitempty"`
	/*
	  Creation time of the user.
	*/CreatedTime *time.Time    `json:"createdTime,omitempty"`
	CreationType  *CreationType `json:"creationType,omitempty"`
	/*
	  Default Landing Page for User
	*/DefaultLandingPagePath *string `json:"defaultLandingPagePath,omitempty"`
	/*
	  Description of the user.
	*/Description *string `json:"description,omitempty"`
	/*
	  Display name of the user. For LDAP and SAML users, this is set from AD config.
	*/DisplayName *string `json:"displayName,omitempty"`
	/*
	  Email ID of the user.
	*/EmailId *string `json:"emailId,omitempty"`
	/*
	  A globally unique identifier of an instance that is suitable for external consumption.
	*/ExtId *string `json:"extId,omitempty"`
	/*
	  First name of the user.
	*/FirstName *string `json:"firstName,omitempty"`
	/*
	  Flag indicating whether the user has object keys or not.
	*/HasObjectKeys *bool `json:"hasObjectKeys,omitempty"`
	/*
	  Identifier of the IDP for the user.
	*/IdpId *string `json:"idpId,omitempty"`
	/*
	  Flag to force the user to reset password.
	*/IsForceResetPasswordEnabled *bool `json:"isForceResetPasswordEnabled,omitempty"`
	/*
	  The last successful login time for the user.
	*/LastLoginTime *time.Time `json:"lastLoginTime,omitempty"`
	/*
	  Last name of the user.
	*/LastName *string `json:"lastName,omitempty"`
	/*
	  Last updated by this user ID.
	*/LastUpdatedBy *string `json:"lastUpdatedBy,omitempty"`
	/*
	  The last updated time for the user.
	*/LastUpdatedTime *time.Time `json:"lastUpdatedTime,omitempty"`
	/*
	  A HATEOAS style link for the response.  Each link contains a user-friendly name identifying the link and an address for retrieving the particular resource.
	*/Links []import1.ApiLink `json:"links,omitempty"`
	/*
	  Default locale of the user.
	*/Locale *string `json:"locale,omitempty"`
	/*
	  Middle name of the user.
	*/MiddleInitial *string `json:"middleInitial,omitempty"`
	/*
	  Password of the user.
	*/Password *string `json:"password,omitempty"`
	/*
	  Default region of the user.
	*/Region *string         `json:"region,omitempty"`
	Status   *UserStatusType `json:"status,omitempty"`
	/*
	  A globally unique identifier that represents the tenant that owns this entity. The system automatically assigns it, and it and is immutable from an API consumer perspective (some use cases may cause this ID to change - For instance, a use case may require the transfer of ownership of the entity, but these cases are handled automatically on the server).
	*/TenantId *string   `json:"tenantId,omitempty"`
	UserType   *UserType `json:"userType,omitempty"`
	/*
	  Identifier of the user.
	*/Username *string `json:"username,omitempty"`
}

func (p *User) MarshalJSON() ([]byte, error) {
	// Create Alias to avoid infinite recursion
	type Alias User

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

func (p *User) UnmarshalJSON(b []byte) error {
	// Step 1: Unmarshal into a generic map to capture all fields
	var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

	// Step 2: Unmarshal into a temporary struct with known fields
	type Alias User
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

	// Step 3: Assign known fields
	*p = *NewUser()

	if known.ObjectType_ != nil {
		p.ObjectType_ = known.ObjectType_
	}
	if known.Reserved_ != nil {
		p.Reserved_ = known.Reserved_
	}
	if known.UnknownFields_ != nil {
		p.UnknownFields_ = known.UnknownFields_
	}
	if known.AdditionalAttributes != nil {
		p.AdditionalAttributes = known.AdditionalAttributes
	}
	if known.BucketsAccessKeys != nil {
		p.BucketsAccessKeys = known.BucketsAccessKeys
	}
	if known.CreatedBy != nil {
		p.CreatedBy = known.CreatedBy
	}
	if known.CreatedTime != nil {
		p.CreatedTime = known.CreatedTime
	}
	if known.CreationType != nil {
		p.CreationType = known.CreationType
	}
	if known.DefaultLandingPagePath != nil {
		p.DefaultLandingPagePath = known.DefaultLandingPagePath
	}
	if known.Description != nil {
		p.Description = known.Description
	}
	if known.DisplayName != nil {
		p.DisplayName = known.DisplayName
	}
	if known.EmailId != nil {
		p.EmailId = known.EmailId
	}
	if known.ExtId != nil {
		p.ExtId = known.ExtId
	}
	if known.FirstName != nil {
		p.FirstName = known.FirstName
	}
	if known.HasObjectKeys != nil {
		p.HasObjectKeys = known.HasObjectKeys
	}
	if known.IdpId != nil {
		p.IdpId = known.IdpId
	}
	if known.IsForceResetPasswordEnabled != nil {
		p.IsForceResetPasswordEnabled = known.IsForceResetPasswordEnabled
	}
	if known.LastLoginTime != nil {
		p.LastLoginTime = known.LastLoginTime
	}
	if known.LastName != nil {
		p.LastName = known.LastName
	}
	if known.LastUpdatedBy != nil {
		p.LastUpdatedBy = known.LastUpdatedBy
	}
	if known.LastUpdatedTime != nil {
		p.LastUpdatedTime = known.LastUpdatedTime
	}
	if known.Links != nil {
		p.Links = known.Links
	}
	if known.Locale != nil {
		p.Locale = known.Locale
	}
	if known.MiddleInitial != nil {
		p.MiddleInitial = known.MiddleInitial
	}
	if known.Password != nil {
		p.Password = known.Password
	}
	if known.Region != nil {
		p.Region = known.Region
	}
	if known.Status != nil {
		p.Status = known.Status
	}
	if known.TenantId != nil {
		p.TenantId = known.TenantId
	}
	if known.UserType != nil {
		p.UserType = known.UserType
	}
	if known.Username != nil {
		p.Username = known.Username
	}

	// Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "additionalAttributes")
	delete(allFields, "bucketsAccessKeys")
	delete(allFields, "createdBy")
	delete(allFields, "createdTime")
	delete(allFields, "creationType")
	delete(allFields, "defaultLandingPagePath")
	delete(allFields, "description")
	delete(allFields, "displayName")
	delete(allFields, "emailId")
	delete(allFields, "extId")
	delete(allFields, "firstName")
	delete(allFields, "hasObjectKeys")
	delete(allFields, "idpId")
	delete(allFields, "isForceResetPasswordEnabled")
	delete(allFields, "lastLoginTime")
	delete(allFields, "lastName")
	delete(allFields, "lastUpdatedBy")
	delete(allFields, "lastUpdatedTime")
	delete(allFields, "links")
	delete(allFields, "locale")
	delete(allFields, "middleInitial")
	delete(allFields, "password")
	delete(allFields, "region")
	delete(allFields, "status")
	delete(allFields, "tenantId")
	delete(allFields, "userType")
	delete(allFields, "username")

	// Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
		p.UnknownFields_[key] = value
	}

	return nil
}

func NewUser() *User {
	p := new(User)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "iam.v4.authn.User"
	p.Reserved_ = map[string]interface{}{"$fv": "v4.r1.b3"}
	p.UnknownFields_ = map[string]interface{}{}

	return p
}

/*
Status of the user.
*/
type UserStatusType int

const (
	USERSTATUSTYPE_UNKNOWN  UserStatusType = 0
	USERSTATUSTYPE_REDACTED UserStatusType = 1
	USERSTATUSTYPE_ACTIVE   UserStatusType = 2
	USERSTATUSTYPE_INACTIVE UserStatusType = 3
)

// Returns the name of the enum given an ordinal number
//
// Deprecated: Please use GetName instead of name
func (e *UserStatusType) name(index int) string {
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
func (e UserStatusType) GetName() string {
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
func (e *UserStatusType) index(name string) UserStatusType {
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"ACTIVE",
		"INACTIVE",
	}
	for idx := range names {
		if names[idx] == name {
			return UserStatusType(idx)
		}
	}
	return USERSTATUSTYPE_UNKNOWN
}

func (e *UserStatusType) UnmarshalJSON(b []byte) error {
	var enumStr string
	if err := json.Unmarshal(b, &enumStr); err != nil {
		return errors.New(fmt.Sprintf("Unable to unmarshal for UserStatusType:%s", err))
	}
	*e = e.index(enumStr)
	return nil
}

func (e *UserStatusType) MarshalJSON() ([]byte, error) {
	b := bytes.NewBufferString(`"`)
	b.WriteString(e.name(int(*e)))
	b.WriteString(`"`)
	return b.Bytes(), nil
}

func (e UserStatusType) Ref() *UserStatusType {
	return &e
}

/*
User type like SAML user or local user, and so on.
*/
type UserType int

const (
	USERTYPE_UNKNOWN         UserType = 0
	USERTYPE_REDACTED        UserType = 1
	USERTYPE_LOCAL           UserType = 2
	USERTYPE_SAML            UserType = 3
	USERTYPE_LDAP            UserType = 4
	USERTYPE_EXTERNAL        UserType = 5
	USERTYPE_SERVICE_ACCOUNT UserType = 6
	USERTYPE_PROPAGATED      UserType = 7
)

// Returns the name of the enum given an ordinal number
//
// Deprecated: Please use GetName instead of name
func (e *UserType) name(index int) string {
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"LOCAL",
		"SAML",
		"LDAP",
		"EXTERNAL",
		"SERVICE_ACCOUNT",
		"PROPAGATED",
	}
	if index < 0 || index >= len(names) {
		return "$UNKNOWN"
	}
	return names[index]
}

// Returns the name of the enum
func (e UserType) GetName() string {
	index := int(e)
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"LOCAL",
		"SAML",
		"LDAP",
		"EXTERNAL",
		"SERVICE_ACCOUNT",
		"PROPAGATED",
	}
	if index < 0 || index >= len(names) {
		return "$UNKNOWN"
	}
	return names[index]
}

// Returns the enum type given a string value
func (e *UserType) index(name string) UserType {
	names := [...]string{
		"$UNKNOWN",
		"$REDACTED",
		"LOCAL",
		"SAML",
		"LDAP",
		"EXTERNAL",
		"SERVICE_ACCOUNT",
		"PROPAGATED",
	}
	for idx := range names {
		if names[idx] == name {
			return UserType(idx)
		}
	}
	return USERTYPE_UNKNOWN
}

func (e *UserType) UnmarshalJSON(b []byte) error {
	var enumStr string
	if err := json.Unmarshal(b, &enumStr); err != nil {
		return errors.New(fmt.Sprintf("Unable to unmarshal for UserType:%s", err))
	}
	*e = e.index(enumStr)
	return nil
}

func (e *UserType) MarshalJSON() ([]byte, error) {
	b := bytes.NewBufferString(`"`)
	b.WriteString(e.name(int(*e)))
	b.WriteString(`"`)
	return b.Bytes(), nil
}

func (e UserType) Ref() *UserType {
	return &e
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
