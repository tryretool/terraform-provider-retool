# AiControlsUsageControlsGet200ResponseDataInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** | The ID of the usage control. | 
**ControlType** | **string** | Whether the limit sends a notification or blocks usage. | 
**SubjectType** | **string** | What the limit applies to. | 
**SubjectEmail** | **NullableString** | The user email the limit applies to. | 
**SubjectGroupId** | **NullableInt64** | The group ID the limit applies to. | 
**SubjectOrgSid** | **NullableString** | The organization ID the limit applies to. | 
**SubjectRetoolosAgentId** | **NullableString** | The RetoolOS agent ID the limit applies to. | 
**UsageTargetType** | **string** | Which AI spend the limit counts. | 
**UsageTarget** | **NullableString** | The encoded model target for per-model limits. | 
**Threshold** | **float64** | The limit value in credits or tokens. | 
**UpdatedAt** | **time.Time** | When the limit was last updated. | 

## Methods

### NewAiControlsUsageControlsGet200ResponseDataInner

`func NewAiControlsUsageControlsGet200ResponseDataInner(id string, controlType string, subjectType string, subjectEmail NullableString, subjectGroupId NullableInt64, subjectOrgSid NullableString, subjectRetoolosAgentId NullableString, usageTargetType string, usageTarget NullableString, threshold float64, updatedAt time.Time, ) *AiControlsUsageControlsGet200ResponseDataInner`

NewAiControlsUsageControlsGet200ResponseDataInner instantiates a new AiControlsUsageControlsGet200ResponseDataInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAiControlsUsageControlsGet200ResponseDataInnerWithDefaults

`func NewAiControlsUsageControlsGet200ResponseDataInnerWithDefaults() *AiControlsUsageControlsGet200ResponseDataInner`

NewAiControlsUsageControlsGet200ResponseDataInnerWithDefaults instantiates a new AiControlsUsageControlsGet200ResponseDataInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *AiControlsUsageControlsGet200ResponseDataInner) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *AiControlsUsageControlsGet200ResponseDataInner) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *AiControlsUsageControlsGet200ResponseDataInner) SetId(v string)`

SetId sets Id field to given value.


### GetControlType

`func (o *AiControlsUsageControlsGet200ResponseDataInner) GetControlType() string`

GetControlType returns the ControlType field if non-nil, zero value otherwise.

### GetControlTypeOk

`func (o *AiControlsUsageControlsGet200ResponseDataInner) GetControlTypeOk() (*string, bool)`

GetControlTypeOk returns a tuple with the ControlType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetControlType

`func (o *AiControlsUsageControlsGet200ResponseDataInner) SetControlType(v string)`

SetControlType sets ControlType field to given value.


### GetSubjectType

`func (o *AiControlsUsageControlsGet200ResponseDataInner) GetSubjectType() string`

GetSubjectType returns the SubjectType field if non-nil, zero value otherwise.

### GetSubjectTypeOk

`func (o *AiControlsUsageControlsGet200ResponseDataInner) GetSubjectTypeOk() (*string, bool)`

GetSubjectTypeOk returns a tuple with the SubjectType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubjectType

`func (o *AiControlsUsageControlsGet200ResponseDataInner) SetSubjectType(v string)`

SetSubjectType sets SubjectType field to given value.


### GetSubjectEmail

`func (o *AiControlsUsageControlsGet200ResponseDataInner) GetSubjectEmail() string`

GetSubjectEmail returns the SubjectEmail field if non-nil, zero value otherwise.

### GetSubjectEmailOk

`func (o *AiControlsUsageControlsGet200ResponseDataInner) GetSubjectEmailOk() (*string, bool)`

GetSubjectEmailOk returns a tuple with the SubjectEmail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubjectEmail

`func (o *AiControlsUsageControlsGet200ResponseDataInner) SetSubjectEmail(v string)`

SetSubjectEmail sets SubjectEmail field to given value.


### SetSubjectEmailNil

`func (o *AiControlsUsageControlsGet200ResponseDataInner) SetSubjectEmailNil(b bool)`

 SetSubjectEmailNil sets the value for SubjectEmail to be an explicit nil

### UnsetSubjectEmail
`func (o *AiControlsUsageControlsGet200ResponseDataInner) UnsetSubjectEmail()`

UnsetSubjectEmail ensures that no value is present for SubjectEmail, not even an explicit nil
### GetSubjectGroupId

`func (o *AiControlsUsageControlsGet200ResponseDataInner) GetSubjectGroupId() int64`

GetSubjectGroupId returns the SubjectGroupId field if non-nil, zero value otherwise.

### GetSubjectGroupIdOk

`func (o *AiControlsUsageControlsGet200ResponseDataInner) GetSubjectGroupIdOk() (*int64, bool)`

GetSubjectGroupIdOk returns a tuple with the SubjectGroupId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubjectGroupId

`func (o *AiControlsUsageControlsGet200ResponseDataInner) SetSubjectGroupId(v int64)`

SetSubjectGroupId sets SubjectGroupId field to given value.


### SetSubjectGroupIdNil

`func (o *AiControlsUsageControlsGet200ResponseDataInner) SetSubjectGroupIdNil(b bool)`

 SetSubjectGroupIdNil sets the value for SubjectGroupId to be an explicit nil

### UnsetSubjectGroupId
`func (o *AiControlsUsageControlsGet200ResponseDataInner) UnsetSubjectGroupId()`

UnsetSubjectGroupId ensures that no value is present for SubjectGroupId, not even an explicit nil
### GetSubjectOrgSid

`func (o *AiControlsUsageControlsGet200ResponseDataInner) GetSubjectOrgSid() string`

GetSubjectOrgSid returns the SubjectOrgSid field if non-nil, zero value otherwise.

### GetSubjectOrgSidOk

`func (o *AiControlsUsageControlsGet200ResponseDataInner) GetSubjectOrgSidOk() (*string, bool)`

GetSubjectOrgSidOk returns a tuple with the SubjectOrgSid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubjectOrgSid

`func (o *AiControlsUsageControlsGet200ResponseDataInner) SetSubjectOrgSid(v string)`

SetSubjectOrgSid sets SubjectOrgSid field to given value.


### SetSubjectOrgSidNil

`func (o *AiControlsUsageControlsGet200ResponseDataInner) SetSubjectOrgSidNil(b bool)`

 SetSubjectOrgSidNil sets the value for SubjectOrgSid to be an explicit nil

### UnsetSubjectOrgSid
`func (o *AiControlsUsageControlsGet200ResponseDataInner) UnsetSubjectOrgSid()`

UnsetSubjectOrgSid ensures that no value is present for SubjectOrgSid, not even an explicit nil
### GetSubjectRetoolosAgentId

`func (o *AiControlsUsageControlsGet200ResponseDataInner) GetSubjectRetoolosAgentId() string`

GetSubjectRetoolosAgentId returns the SubjectRetoolosAgentId field if non-nil, zero value otherwise.

### GetSubjectRetoolosAgentIdOk

`func (o *AiControlsUsageControlsGet200ResponseDataInner) GetSubjectRetoolosAgentIdOk() (*string, bool)`

GetSubjectRetoolosAgentIdOk returns a tuple with the SubjectRetoolosAgentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubjectRetoolosAgentId

`func (o *AiControlsUsageControlsGet200ResponseDataInner) SetSubjectRetoolosAgentId(v string)`

SetSubjectRetoolosAgentId sets SubjectRetoolosAgentId field to given value.


### SetSubjectRetoolosAgentIdNil

`func (o *AiControlsUsageControlsGet200ResponseDataInner) SetSubjectRetoolosAgentIdNil(b bool)`

 SetSubjectRetoolosAgentIdNil sets the value for SubjectRetoolosAgentId to be an explicit nil

### UnsetSubjectRetoolosAgentId
`func (o *AiControlsUsageControlsGet200ResponseDataInner) UnsetSubjectRetoolosAgentId()`

UnsetSubjectRetoolosAgentId ensures that no value is present for SubjectRetoolosAgentId, not even an explicit nil
### GetUsageTargetType

`func (o *AiControlsUsageControlsGet200ResponseDataInner) GetUsageTargetType() string`

GetUsageTargetType returns the UsageTargetType field if non-nil, zero value otherwise.

### GetUsageTargetTypeOk

`func (o *AiControlsUsageControlsGet200ResponseDataInner) GetUsageTargetTypeOk() (*string, bool)`

GetUsageTargetTypeOk returns a tuple with the UsageTargetType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsageTargetType

`func (o *AiControlsUsageControlsGet200ResponseDataInner) SetUsageTargetType(v string)`

SetUsageTargetType sets UsageTargetType field to given value.


### GetUsageTarget

`func (o *AiControlsUsageControlsGet200ResponseDataInner) GetUsageTarget() string`

GetUsageTarget returns the UsageTarget field if non-nil, zero value otherwise.

### GetUsageTargetOk

`func (o *AiControlsUsageControlsGet200ResponseDataInner) GetUsageTargetOk() (*string, bool)`

GetUsageTargetOk returns a tuple with the UsageTarget field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsageTarget

`func (o *AiControlsUsageControlsGet200ResponseDataInner) SetUsageTarget(v string)`

SetUsageTarget sets UsageTarget field to given value.


### SetUsageTargetNil

`func (o *AiControlsUsageControlsGet200ResponseDataInner) SetUsageTargetNil(b bool)`

 SetUsageTargetNil sets the value for UsageTarget to be an explicit nil

### UnsetUsageTarget
`func (o *AiControlsUsageControlsGet200ResponseDataInner) UnsetUsageTarget()`

UnsetUsageTarget ensures that no value is present for UsageTarget, not even an explicit nil
### GetThreshold

`func (o *AiControlsUsageControlsGet200ResponseDataInner) GetThreshold() float64`

GetThreshold returns the Threshold field if non-nil, zero value otherwise.

### GetThresholdOk

`func (o *AiControlsUsageControlsGet200ResponseDataInner) GetThresholdOk() (*float64, bool)`

GetThresholdOk returns a tuple with the Threshold field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThreshold

`func (o *AiControlsUsageControlsGet200ResponseDataInner) SetThreshold(v float64)`

SetThreshold sets Threshold field to given value.


### GetUpdatedAt

`func (o *AiControlsUsageControlsGet200ResponseDataInner) GetUpdatedAt() time.Time`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *AiControlsUsageControlsGet200ResponseDataInner) GetUpdatedAtOk() (*time.Time, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *AiControlsUsageControlsGet200ResponseDataInner) SetUpdatedAt(v time.Time)`

SetUpdatedAt sets UpdatedAt field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


