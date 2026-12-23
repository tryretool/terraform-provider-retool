# AiControlsUsageControlsPostRequestControlsInnerOneOf1

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**UsageControlId** | Pointer to **NullableString** | The ID of the usage control to update. Omit to create a control or update the newest matching one. | [optional] 
**ControlType** | **string** | Whether the limit sends a notification or blocks usage. | 
**SubjectType** | **string** |  | 
**SubjectGroupId** | **int64** | The ID of the group. | 
**UsageTargetType** | **string** |  | 
**Threshold** | **NullableFloat64** | The limit value. Set to null to remove the limit for this control type. | 

## Methods

### NewAiControlsUsageControlsPostRequestControlsInnerOneOf1

`func NewAiControlsUsageControlsPostRequestControlsInnerOneOf1(controlType string, subjectType string, subjectGroupId int64, usageTargetType string, threshold NullableFloat64, ) *AiControlsUsageControlsPostRequestControlsInnerOneOf1`

NewAiControlsUsageControlsPostRequestControlsInnerOneOf1 instantiates a new AiControlsUsageControlsPostRequestControlsInnerOneOf1 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAiControlsUsageControlsPostRequestControlsInnerOneOf1WithDefaults

`func NewAiControlsUsageControlsPostRequestControlsInnerOneOf1WithDefaults() *AiControlsUsageControlsPostRequestControlsInnerOneOf1`

NewAiControlsUsageControlsPostRequestControlsInnerOneOf1WithDefaults instantiates a new AiControlsUsageControlsPostRequestControlsInnerOneOf1 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetUsageControlId

`func (o *AiControlsUsageControlsPostRequestControlsInnerOneOf1) GetUsageControlId() string`

GetUsageControlId returns the UsageControlId field if non-nil, zero value otherwise.

### GetUsageControlIdOk

`func (o *AiControlsUsageControlsPostRequestControlsInnerOneOf1) GetUsageControlIdOk() (*string, bool)`

GetUsageControlIdOk returns a tuple with the UsageControlId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsageControlId

`func (o *AiControlsUsageControlsPostRequestControlsInnerOneOf1) SetUsageControlId(v string)`

SetUsageControlId sets UsageControlId field to given value.

### HasUsageControlId

`func (o *AiControlsUsageControlsPostRequestControlsInnerOneOf1) HasUsageControlId() bool`

HasUsageControlId returns a boolean if a field has been set.

### SetUsageControlIdNil

`func (o *AiControlsUsageControlsPostRequestControlsInnerOneOf1) SetUsageControlIdNil(b bool)`

 SetUsageControlIdNil sets the value for UsageControlId to be an explicit nil

### UnsetUsageControlId
`func (o *AiControlsUsageControlsPostRequestControlsInnerOneOf1) UnsetUsageControlId()`

UnsetUsageControlId ensures that no value is present for UsageControlId, not even an explicit nil
### GetControlType

`func (o *AiControlsUsageControlsPostRequestControlsInnerOneOf1) GetControlType() string`

GetControlType returns the ControlType field if non-nil, zero value otherwise.

### GetControlTypeOk

`func (o *AiControlsUsageControlsPostRequestControlsInnerOneOf1) GetControlTypeOk() (*string, bool)`

GetControlTypeOk returns a tuple with the ControlType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetControlType

`func (o *AiControlsUsageControlsPostRequestControlsInnerOneOf1) SetControlType(v string)`

SetControlType sets ControlType field to given value.


### GetSubjectType

`func (o *AiControlsUsageControlsPostRequestControlsInnerOneOf1) GetSubjectType() string`

GetSubjectType returns the SubjectType field if non-nil, zero value otherwise.

### GetSubjectTypeOk

`func (o *AiControlsUsageControlsPostRequestControlsInnerOneOf1) GetSubjectTypeOk() (*string, bool)`

GetSubjectTypeOk returns a tuple with the SubjectType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubjectType

`func (o *AiControlsUsageControlsPostRequestControlsInnerOneOf1) SetSubjectType(v string)`

SetSubjectType sets SubjectType field to given value.


### GetSubjectGroupId

`func (o *AiControlsUsageControlsPostRequestControlsInnerOneOf1) GetSubjectGroupId() int64`

GetSubjectGroupId returns the SubjectGroupId field if non-nil, zero value otherwise.

### GetSubjectGroupIdOk

`func (o *AiControlsUsageControlsPostRequestControlsInnerOneOf1) GetSubjectGroupIdOk() (*int64, bool)`

GetSubjectGroupIdOk returns a tuple with the SubjectGroupId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubjectGroupId

`func (o *AiControlsUsageControlsPostRequestControlsInnerOneOf1) SetSubjectGroupId(v int64)`

SetSubjectGroupId sets SubjectGroupId field to given value.


### GetUsageTargetType

`func (o *AiControlsUsageControlsPostRequestControlsInnerOneOf1) GetUsageTargetType() string`

GetUsageTargetType returns the UsageTargetType field if non-nil, zero value otherwise.

### GetUsageTargetTypeOk

`func (o *AiControlsUsageControlsPostRequestControlsInnerOneOf1) GetUsageTargetTypeOk() (*string, bool)`

GetUsageTargetTypeOk returns a tuple with the UsageTargetType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsageTargetType

`func (o *AiControlsUsageControlsPostRequestControlsInnerOneOf1) SetUsageTargetType(v string)`

SetUsageTargetType sets UsageTargetType field to given value.


### GetThreshold

`func (o *AiControlsUsageControlsPostRequestControlsInnerOneOf1) GetThreshold() float64`

GetThreshold returns the Threshold field if non-nil, zero value otherwise.

### GetThresholdOk

`func (o *AiControlsUsageControlsPostRequestControlsInnerOneOf1) GetThresholdOk() (*float64, bool)`

GetThresholdOk returns a tuple with the Threshold field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThreshold

`func (o *AiControlsUsageControlsPostRequestControlsInnerOneOf1) SetThreshold(v float64)`

SetThreshold sets Threshold field to given value.


### SetThresholdNil

`func (o *AiControlsUsageControlsPostRequestControlsInnerOneOf1) SetThresholdNil(b bool)`

 SetThresholdNil sets the value for Threshold to be an explicit nil

### UnsetThreshold
`func (o *AiControlsUsageControlsPostRequestControlsInnerOneOf1) UnsetThreshold()`

UnsetThreshold ensures that no value is present for Threshold, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


