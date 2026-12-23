# AiControlsUsageControlsPostRequestControlsInnerOneOf4

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**UsageControlId** | Pointer to **NullableString** | The ID of the usage control to update. Omit to create a control or update the newest matching one. | [optional] 
**ControlType** | **string** | Whether the limit sends a notification or blocks usage. | 
**SubjectType** | **string** |  | 
**SubjectRetoolosAgentId** | **string** | The ID of the RetoolOS agent. | 
**UsageTargetType** | **string** |  | 
**Threshold** | **NullableFloat64** | The limit value. Set to null to remove the limit for this control type. | 

## Methods

### NewAiControlsUsageControlsPostRequestControlsInnerOneOf4

`func NewAiControlsUsageControlsPostRequestControlsInnerOneOf4(controlType string, subjectType string, subjectRetoolosAgentId string, usageTargetType string, threshold NullableFloat64, ) *AiControlsUsageControlsPostRequestControlsInnerOneOf4`

NewAiControlsUsageControlsPostRequestControlsInnerOneOf4 instantiates a new AiControlsUsageControlsPostRequestControlsInnerOneOf4 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAiControlsUsageControlsPostRequestControlsInnerOneOf4WithDefaults

`func NewAiControlsUsageControlsPostRequestControlsInnerOneOf4WithDefaults() *AiControlsUsageControlsPostRequestControlsInnerOneOf4`

NewAiControlsUsageControlsPostRequestControlsInnerOneOf4WithDefaults instantiates a new AiControlsUsageControlsPostRequestControlsInnerOneOf4 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetUsageControlId

`func (o *AiControlsUsageControlsPostRequestControlsInnerOneOf4) GetUsageControlId() string`

GetUsageControlId returns the UsageControlId field if non-nil, zero value otherwise.

### GetUsageControlIdOk

`func (o *AiControlsUsageControlsPostRequestControlsInnerOneOf4) GetUsageControlIdOk() (*string, bool)`

GetUsageControlIdOk returns a tuple with the UsageControlId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsageControlId

`func (o *AiControlsUsageControlsPostRequestControlsInnerOneOf4) SetUsageControlId(v string)`

SetUsageControlId sets UsageControlId field to given value.

### HasUsageControlId

`func (o *AiControlsUsageControlsPostRequestControlsInnerOneOf4) HasUsageControlId() bool`

HasUsageControlId returns a boolean if a field has been set.

### SetUsageControlIdNil

`func (o *AiControlsUsageControlsPostRequestControlsInnerOneOf4) SetUsageControlIdNil(b bool)`

 SetUsageControlIdNil sets the value for UsageControlId to be an explicit nil

### UnsetUsageControlId
`func (o *AiControlsUsageControlsPostRequestControlsInnerOneOf4) UnsetUsageControlId()`

UnsetUsageControlId ensures that no value is present for UsageControlId, not even an explicit nil
### GetControlType

`func (o *AiControlsUsageControlsPostRequestControlsInnerOneOf4) GetControlType() string`

GetControlType returns the ControlType field if non-nil, zero value otherwise.

### GetControlTypeOk

`func (o *AiControlsUsageControlsPostRequestControlsInnerOneOf4) GetControlTypeOk() (*string, bool)`

GetControlTypeOk returns a tuple with the ControlType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetControlType

`func (o *AiControlsUsageControlsPostRequestControlsInnerOneOf4) SetControlType(v string)`

SetControlType sets ControlType field to given value.


### GetSubjectType

`func (o *AiControlsUsageControlsPostRequestControlsInnerOneOf4) GetSubjectType() string`

GetSubjectType returns the SubjectType field if non-nil, zero value otherwise.

### GetSubjectTypeOk

`func (o *AiControlsUsageControlsPostRequestControlsInnerOneOf4) GetSubjectTypeOk() (*string, bool)`

GetSubjectTypeOk returns a tuple with the SubjectType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubjectType

`func (o *AiControlsUsageControlsPostRequestControlsInnerOneOf4) SetSubjectType(v string)`

SetSubjectType sets SubjectType field to given value.


### GetSubjectRetoolosAgentId

`func (o *AiControlsUsageControlsPostRequestControlsInnerOneOf4) GetSubjectRetoolosAgentId() string`

GetSubjectRetoolosAgentId returns the SubjectRetoolosAgentId field if non-nil, zero value otherwise.

### GetSubjectRetoolosAgentIdOk

`func (o *AiControlsUsageControlsPostRequestControlsInnerOneOf4) GetSubjectRetoolosAgentIdOk() (*string, bool)`

GetSubjectRetoolosAgentIdOk returns a tuple with the SubjectRetoolosAgentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubjectRetoolosAgentId

`func (o *AiControlsUsageControlsPostRequestControlsInnerOneOf4) SetSubjectRetoolosAgentId(v string)`

SetSubjectRetoolosAgentId sets SubjectRetoolosAgentId field to given value.


### GetUsageTargetType

`func (o *AiControlsUsageControlsPostRequestControlsInnerOneOf4) GetUsageTargetType() string`

GetUsageTargetType returns the UsageTargetType field if non-nil, zero value otherwise.

### GetUsageTargetTypeOk

`func (o *AiControlsUsageControlsPostRequestControlsInnerOneOf4) GetUsageTargetTypeOk() (*string, bool)`

GetUsageTargetTypeOk returns a tuple with the UsageTargetType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsageTargetType

`func (o *AiControlsUsageControlsPostRequestControlsInnerOneOf4) SetUsageTargetType(v string)`

SetUsageTargetType sets UsageTargetType field to given value.


### GetThreshold

`func (o *AiControlsUsageControlsPostRequestControlsInnerOneOf4) GetThreshold() float64`

GetThreshold returns the Threshold field if non-nil, zero value otherwise.

### GetThresholdOk

`func (o *AiControlsUsageControlsPostRequestControlsInnerOneOf4) GetThresholdOk() (*float64, bool)`

GetThresholdOk returns a tuple with the Threshold field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThreshold

`func (o *AiControlsUsageControlsPostRequestControlsInnerOneOf4) SetThreshold(v float64)`

SetThreshold sets Threshold field to given value.


### SetThresholdNil

`func (o *AiControlsUsageControlsPostRequestControlsInnerOneOf4) SetThresholdNil(b bool)`

 SetThresholdNil sets the value for Threshold to be an explicit nil

### UnsetThreshold
`func (o *AiControlsUsageControlsPostRequestControlsInnerOneOf4) UnsetThreshold()`

UnsetThreshold ensures that no value is present for Threshold, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


