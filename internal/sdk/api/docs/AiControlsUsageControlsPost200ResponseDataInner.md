# AiControlsUsageControlsPost200ResponseDataInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**UsageControlId** | **NullableString** | The ID of the saved control, if one remains. | 
**ControlType** | **string** | Whether the limit sends a notification or blocks usage. | 
**SubjectType** | **string** | What the limit applies to. | 
**SubjectEmail** | **NullableString** | The user email the limit applies to. | 
**SubjectGroupId** | **NullableInt64** | The group ID the limit applies to. | 
**SubjectOrgSid** | **NullableString** | The organization ID the limit applies to. | 
**SubjectRetoolosAgentId** | **NullableString** | The RetoolOS agent ID the limit applies to. | 
**Threshold** | **NullableFloat64** | The saved limit value. Null when the limit was removed. | 

## Methods

### NewAiControlsUsageControlsPost200ResponseDataInner

`func NewAiControlsUsageControlsPost200ResponseDataInner(usageControlId NullableString, controlType string, subjectType string, subjectEmail NullableString, subjectGroupId NullableInt64, subjectOrgSid NullableString, subjectRetoolosAgentId NullableString, threshold NullableFloat64, ) *AiControlsUsageControlsPost200ResponseDataInner`

NewAiControlsUsageControlsPost200ResponseDataInner instantiates a new AiControlsUsageControlsPost200ResponseDataInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAiControlsUsageControlsPost200ResponseDataInnerWithDefaults

`func NewAiControlsUsageControlsPost200ResponseDataInnerWithDefaults() *AiControlsUsageControlsPost200ResponseDataInner`

NewAiControlsUsageControlsPost200ResponseDataInnerWithDefaults instantiates a new AiControlsUsageControlsPost200ResponseDataInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetUsageControlId

`func (o *AiControlsUsageControlsPost200ResponseDataInner) GetUsageControlId() string`

GetUsageControlId returns the UsageControlId field if non-nil, zero value otherwise.

### GetUsageControlIdOk

`func (o *AiControlsUsageControlsPost200ResponseDataInner) GetUsageControlIdOk() (*string, bool)`

GetUsageControlIdOk returns a tuple with the UsageControlId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsageControlId

`func (o *AiControlsUsageControlsPost200ResponseDataInner) SetUsageControlId(v string)`

SetUsageControlId sets UsageControlId field to given value.


### SetUsageControlIdNil

`func (o *AiControlsUsageControlsPost200ResponseDataInner) SetUsageControlIdNil(b bool)`

 SetUsageControlIdNil sets the value for UsageControlId to be an explicit nil

### UnsetUsageControlId
`func (o *AiControlsUsageControlsPost200ResponseDataInner) UnsetUsageControlId()`

UnsetUsageControlId ensures that no value is present for UsageControlId, not even an explicit nil
### GetControlType

`func (o *AiControlsUsageControlsPost200ResponseDataInner) GetControlType() string`

GetControlType returns the ControlType field if non-nil, zero value otherwise.

### GetControlTypeOk

`func (o *AiControlsUsageControlsPost200ResponseDataInner) GetControlTypeOk() (*string, bool)`

GetControlTypeOk returns a tuple with the ControlType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetControlType

`func (o *AiControlsUsageControlsPost200ResponseDataInner) SetControlType(v string)`

SetControlType sets ControlType field to given value.


### GetSubjectType

`func (o *AiControlsUsageControlsPost200ResponseDataInner) GetSubjectType() string`

GetSubjectType returns the SubjectType field if non-nil, zero value otherwise.

### GetSubjectTypeOk

`func (o *AiControlsUsageControlsPost200ResponseDataInner) GetSubjectTypeOk() (*string, bool)`

GetSubjectTypeOk returns a tuple with the SubjectType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubjectType

`func (o *AiControlsUsageControlsPost200ResponseDataInner) SetSubjectType(v string)`

SetSubjectType sets SubjectType field to given value.


### GetSubjectEmail

`func (o *AiControlsUsageControlsPost200ResponseDataInner) GetSubjectEmail() string`

GetSubjectEmail returns the SubjectEmail field if non-nil, zero value otherwise.

### GetSubjectEmailOk

`func (o *AiControlsUsageControlsPost200ResponseDataInner) GetSubjectEmailOk() (*string, bool)`

GetSubjectEmailOk returns a tuple with the SubjectEmail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubjectEmail

`func (o *AiControlsUsageControlsPost200ResponseDataInner) SetSubjectEmail(v string)`

SetSubjectEmail sets SubjectEmail field to given value.


### SetSubjectEmailNil

`func (o *AiControlsUsageControlsPost200ResponseDataInner) SetSubjectEmailNil(b bool)`

 SetSubjectEmailNil sets the value for SubjectEmail to be an explicit nil

### UnsetSubjectEmail
`func (o *AiControlsUsageControlsPost200ResponseDataInner) UnsetSubjectEmail()`

UnsetSubjectEmail ensures that no value is present for SubjectEmail, not even an explicit nil
### GetSubjectGroupId

`func (o *AiControlsUsageControlsPost200ResponseDataInner) GetSubjectGroupId() int64`

GetSubjectGroupId returns the SubjectGroupId field if non-nil, zero value otherwise.

### GetSubjectGroupIdOk

`func (o *AiControlsUsageControlsPost200ResponseDataInner) GetSubjectGroupIdOk() (*int64, bool)`

GetSubjectGroupIdOk returns a tuple with the SubjectGroupId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubjectGroupId

`func (o *AiControlsUsageControlsPost200ResponseDataInner) SetSubjectGroupId(v int64)`

SetSubjectGroupId sets SubjectGroupId field to given value.


### SetSubjectGroupIdNil

`func (o *AiControlsUsageControlsPost200ResponseDataInner) SetSubjectGroupIdNil(b bool)`

 SetSubjectGroupIdNil sets the value for SubjectGroupId to be an explicit nil

### UnsetSubjectGroupId
`func (o *AiControlsUsageControlsPost200ResponseDataInner) UnsetSubjectGroupId()`

UnsetSubjectGroupId ensures that no value is present for SubjectGroupId, not even an explicit nil
### GetSubjectOrgSid

`func (o *AiControlsUsageControlsPost200ResponseDataInner) GetSubjectOrgSid() string`

GetSubjectOrgSid returns the SubjectOrgSid field if non-nil, zero value otherwise.

### GetSubjectOrgSidOk

`func (o *AiControlsUsageControlsPost200ResponseDataInner) GetSubjectOrgSidOk() (*string, bool)`

GetSubjectOrgSidOk returns a tuple with the SubjectOrgSid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubjectOrgSid

`func (o *AiControlsUsageControlsPost200ResponseDataInner) SetSubjectOrgSid(v string)`

SetSubjectOrgSid sets SubjectOrgSid field to given value.


### SetSubjectOrgSidNil

`func (o *AiControlsUsageControlsPost200ResponseDataInner) SetSubjectOrgSidNil(b bool)`

 SetSubjectOrgSidNil sets the value for SubjectOrgSid to be an explicit nil

### UnsetSubjectOrgSid
`func (o *AiControlsUsageControlsPost200ResponseDataInner) UnsetSubjectOrgSid()`

UnsetSubjectOrgSid ensures that no value is present for SubjectOrgSid, not even an explicit nil
### GetSubjectRetoolosAgentId

`func (o *AiControlsUsageControlsPost200ResponseDataInner) GetSubjectRetoolosAgentId() string`

GetSubjectRetoolosAgentId returns the SubjectRetoolosAgentId field if non-nil, zero value otherwise.

### GetSubjectRetoolosAgentIdOk

`func (o *AiControlsUsageControlsPost200ResponseDataInner) GetSubjectRetoolosAgentIdOk() (*string, bool)`

GetSubjectRetoolosAgentIdOk returns a tuple with the SubjectRetoolosAgentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubjectRetoolosAgentId

`func (o *AiControlsUsageControlsPost200ResponseDataInner) SetSubjectRetoolosAgentId(v string)`

SetSubjectRetoolosAgentId sets SubjectRetoolosAgentId field to given value.


### SetSubjectRetoolosAgentIdNil

`func (o *AiControlsUsageControlsPost200ResponseDataInner) SetSubjectRetoolosAgentIdNil(b bool)`

 SetSubjectRetoolosAgentIdNil sets the value for SubjectRetoolosAgentId to be an explicit nil

### UnsetSubjectRetoolosAgentId
`func (o *AiControlsUsageControlsPost200ResponseDataInner) UnsetSubjectRetoolosAgentId()`

UnsetSubjectRetoolosAgentId ensures that no value is present for SubjectRetoolosAgentId, not even an explicit nil
### GetThreshold

`func (o *AiControlsUsageControlsPost200ResponseDataInner) GetThreshold() float64`

GetThreshold returns the Threshold field if non-nil, zero value otherwise.

### GetThresholdOk

`func (o *AiControlsUsageControlsPost200ResponseDataInner) GetThresholdOk() (*float64, bool)`

GetThresholdOk returns a tuple with the Threshold field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThreshold

`func (o *AiControlsUsageControlsPost200ResponseDataInner) SetThreshold(v float64)`

SetThreshold sets Threshold field to given value.


### SetThresholdNil

`func (o *AiControlsUsageControlsPost200ResponseDataInner) SetThresholdNil(b bool)`

 SetThresholdNil sets the value for Threshold to be an explicit nil

### UnsetThreshold
`func (o *AiControlsUsageControlsPost200ResponseDataInner) UnsetThreshold()`

UnsetThreshold ensures that no value is present for Threshold, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


