# AiControlsUsageControlsPostRequestControlsInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**UsageControlId** | Pointer to **NullableString** | The ID of the usage control to update. Omit to create a control or update the newest matching one. | [optional] 
**ControlType** | **string** | Whether the limit sends a notification or blocks usage. | 
**SubjectType** | **string** |  | 
**SubjectEmail** | **string** | The email address of the user. | 
**UsageTargetType** | **string** |  | 
**Threshold** | **NullableFloat64** | The limit value. Set to null to remove the limit for this control type. | 
**SubjectGroupId** | **int64** | The ID of the group. | 
**SubjectOrgSid** | **string** | The ID of the admin organization or one of its spaces. | 
**UsageTarget** | **string** | The encoded usage target of the model. | 
**SubjectRetoolosAgentId** | **string** | The ID of the RetoolOS agent. | 

## Methods

### NewAiControlsUsageControlsPostRequestControlsInner

`func NewAiControlsUsageControlsPostRequestControlsInner(controlType string, subjectType string, subjectEmail string, usageTargetType string, threshold NullableFloat64, subjectGroupId int64, subjectOrgSid string, usageTarget string, subjectRetoolosAgentId string, ) *AiControlsUsageControlsPostRequestControlsInner`

NewAiControlsUsageControlsPostRequestControlsInner instantiates a new AiControlsUsageControlsPostRequestControlsInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAiControlsUsageControlsPostRequestControlsInnerWithDefaults

`func NewAiControlsUsageControlsPostRequestControlsInnerWithDefaults() *AiControlsUsageControlsPostRequestControlsInner`

NewAiControlsUsageControlsPostRequestControlsInnerWithDefaults instantiates a new AiControlsUsageControlsPostRequestControlsInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetUsageControlId

`func (o *AiControlsUsageControlsPostRequestControlsInner) GetUsageControlId() string`

GetUsageControlId returns the UsageControlId field if non-nil, zero value otherwise.

### GetUsageControlIdOk

`func (o *AiControlsUsageControlsPostRequestControlsInner) GetUsageControlIdOk() (*string, bool)`

GetUsageControlIdOk returns a tuple with the UsageControlId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsageControlId

`func (o *AiControlsUsageControlsPostRequestControlsInner) SetUsageControlId(v string)`

SetUsageControlId sets UsageControlId field to given value.

### HasUsageControlId

`func (o *AiControlsUsageControlsPostRequestControlsInner) HasUsageControlId() bool`

HasUsageControlId returns a boolean if a field has been set.

### SetUsageControlIdNil

`func (o *AiControlsUsageControlsPostRequestControlsInner) SetUsageControlIdNil(b bool)`

 SetUsageControlIdNil sets the value for UsageControlId to be an explicit nil

### UnsetUsageControlId
`func (o *AiControlsUsageControlsPostRequestControlsInner) UnsetUsageControlId()`

UnsetUsageControlId ensures that no value is present for UsageControlId, not even an explicit nil
### GetControlType

`func (o *AiControlsUsageControlsPostRequestControlsInner) GetControlType() string`

GetControlType returns the ControlType field if non-nil, zero value otherwise.

### GetControlTypeOk

`func (o *AiControlsUsageControlsPostRequestControlsInner) GetControlTypeOk() (*string, bool)`

GetControlTypeOk returns a tuple with the ControlType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetControlType

`func (o *AiControlsUsageControlsPostRequestControlsInner) SetControlType(v string)`

SetControlType sets ControlType field to given value.


### GetSubjectType

`func (o *AiControlsUsageControlsPostRequestControlsInner) GetSubjectType() string`

GetSubjectType returns the SubjectType field if non-nil, zero value otherwise.

### GetSubjectTypeOk

`func (o *AiControlsUsageControlsPostRequestControlsInner) GetSubjectTypeOk() (*string, bool)`

GetSubjectTypeOk returns a tuple with the SubjectType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubjectType

`func (o *AiControlsUsageControlsPostRequestControlsInner) SetSubjectType(v string)`

SetSubjectType sets SubjectType field to given value.


### GetSubjectEmail

`func (o *AiControlsUsageControlsPostRequestControlsInner) GetSubjectEmail() string`

GetSubjectEmail returns the SubjectEmail field if non-nil, zero value otherwise.

### GetSubjectEmailOk

`func (o *AiControlsUsageControlsPostRequestControlsInner) GetSubjectEmailOk() (*string, bool)`

GetSubjectEmailOk returns a tuple with the SubjectEmail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubjectEmail

`func (o *AiControlsUsageControlsPostRequestControlsInner) SetSubjectEmail(v string)`

SetSubjectEmail sets SubjectEmail field to given value.


### GetUsageTargetType

`func (o *AiControlsUsageControlsPostRequestControlsInner) GetUsageTargetType() string`

GetUsageTargetType returns the UsageTargetType field if non-nil, zero value otherwise.

### GetUsageTargetTypeOk

`func (o *AiControlsUsageControlsPostRequestControlsInner) GetUsageTargetTypeOk() (*string, bool)`

GetUsageTargetTypeOk returns a tuple with the UsageTargetType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsageTargetType

`func (o *AiControlsUsageControlsPostRequestControlsInner) SetUsageTargetType(v string)`

SetUsageTargetType sets UsageTargetType field to given value.


### GetThreshold

`func (o *AiControlsUsageControlsPostRequestControlsInner) GetThreshold() float64`

GetThreshold returns the Threshold field if non-nil, zero value otherwise.

### GetThresholdOk

`func (o *AiControlsUsageControlsPostRequestControlsInner) GetThresholdOk() (*float64, bool)`

GetThresholdOk returns a tuple with the Threshold field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThreshold

`func (o *AiControlsUsageControlsPostRequestControlsInner) SetThreshold(v float64)`

SetThreshold sets Threshold field to given value.


### SetThresholdNil

`func (o *AiControlsUsageControlsPostRequestControlsInner) SetThresholdNil(b bool)`

 SetThresholdNil sets the value for Threshold to be an explicit nil

### UnsetThreshold
`func (o *AiControlsUsageControlsPostRequestControlsInner) UnsetThreshold()`

UnsetThreshold ensures that no value is present for Threshold, not even an explicit nil
### GetSubjectGroupId

`func (o *AiControlsUsageControlsPostRequestControlsInner) GetSubjectGroupId() int64`

GetSubjectGroupId returns the SubjectGroupId field if non-nil, zero value otherwise.

### GetSubjectGroupIdOk

`func (o *AiControlsUsageControlsPostRequestControlsInner) GetSubjectGroupIdOk() (*int64, bool)`

GetSubjectGroupIdOk returns a tuple with the SubjectGroupId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubjectGroupId

`func (o *AiControlsUsageControlsPostRequestControlsInner) SetSubjectGroupId(v int64)`

SetSubjectGroupId sets SubjectGroupId field to given value.


### GetSubjectOrgSid

`func (o *AiControlsUsageControlsPostRequestControlsInner) GetSubjectOrgSid() string`

GetSubjectOrgSid returns the SubjectOrgSid field if non-nil, zero value otherwise.

### GetSubjectOrgSidOk

`func (o *AiControlsUsageControlsPostRequestControlsInner) GetSubjectOrgSidOk() (*string, bool)`

GetSubjectOrgSidOk returns a tuple with the SubjectOrgSid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubjectOrgSid

`func (o *AiControlsUsageControlsPostRequestControlsInner) SetSubjectOrgSid(v string)`

SetSubjectOrgSid sets SubjectOrgSid field to given value.


### GetUsageTarget

`func (o *AiControlsUsageControlsPostRequestControlsInner) GetUsageTarget() string`

GetUsageTarget returns the UsageTarget field if non-nil, zero value otherwise.

### GetUsageTargetOk

`func (o *AiControlsUsageControlsPostRequestControlsInner) GetUsageTargetOk() (*string, bool)`

GetUsageTargetOk returns a tuple with the UsageTarget field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsageTarget

`func (o *AiControlsUsageControlsPostRequestControlsInner) SetUsageTarget(v string)`

SetUsageTarget sets UsageTarget field to given value.


### GetSubjectRetoolosAgentId

`func (o *AiControlsUsageControlsPostRequestControlsInner) GetSubjectRetoolosAgentId() string`

GetSubjectRetoolosAgentId returns the SubjectRetoolosAgentId field if non-nil, zero value otherwise.

### GetSubjectRetoolosAgentIdOk

`func (o *AiControlsUsageControlsPostRequestControlsInner) GetSubjectRetoolosAgentIdOk() (*string, bool)`

GetSubjectRetoolosAgentIdOk returns a tuple with the SubjectRetoolosAgentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubjectRetoolosAgentId

`func (o *AiControlsUsageControlsPostRequestControlsInner) SetSubjectRetoolosAgentId(v string)`

SetSubjectRetoolosAgentId sets SubjectRetoolosAgentId field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


