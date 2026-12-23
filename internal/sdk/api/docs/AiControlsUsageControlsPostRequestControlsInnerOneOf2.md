# AiControlsUsageControlsPostRequestControlsInnerOneOf2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**UsageControlId** | Pointer to **NullableString** | The ID of the usage control to update. Omit to create a control or update the newest matching one. | [optional] 
**ControlType** | **string** | Whether the limit sends a notification or blocks usage. | 
**SubjectType** | **string** |  | 
**SubjectOrgSid** | **string** | The ID of the admin organization or one of its spaces. | 
**UsageTargetType** | **string** |  | 
**Threshold** | **NullableFloat64** | The limit value. Set to null to remove the limit for this control type. | 

## Methods

### NewAiControlsUsageControlsPostRequestControlsInnerOneOf2

`func NewAiControlsUsageControlsPostRequestControlsInnerOneOf2(controlType string, subjectType string, subjectOrgSid string, usageTargetType string, threshold NullableFloat64, ) *AiControlsUsageControlsPostRequestControlsInnerOneOf2`

NewAiControlsUsageControlsPostRequestControlsInnerOneOf2 instantiates a new AiControlsUsageControlsPostRequestControlsInnerOneOf2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAiControlsUsageControlsPostRequestControlsInnerOneOf2WithDefaults

`func NewAiControlsUsageControlsPostRequestControlsInnerOneOf2WithDefaults() *AiControlsUsageControlsPostRequestControlsInnerOneOf2`

NewAiControlsUsageControlsPostRequestControlsInnerOneOf2WithDefaults instantiates a new AiControlsUsageControlsPostRequestControlsInnerOneOf2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetUsageControlId

`func (o *AiControlsUsageControlsPostRequestControlsInnerOneOf2) GetUsageControlId() string`

GetUsageControlId returns the UsageControlId field if non-nil, zero value otherwise.

### GetUsageControlIdOk

`func (o *AiControlsUsageControlsPostRequestControlsInnerOneOf2) GetUsageControlIdOk() (*string, bool)`

GetUsageControlIdOk returns a tuple with the UsageControlId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsageControlId

`func (o *AiControlsUsageControlsPostRequestControlsInnerOneOf2) SetUsageControlId(v string)`

SetUsageControlId sets UsageControlId field to given value.

### HasUsageControlId

`func (o *AiControlsUsageControlsPostRequestControlsInnerOneOf2) HasUsageControlId() bool`

HasUsageControlId returns a boolean if a field has been set.

### SetUsageControlIdNil

`func (o *AiControlsUsageControlsPostRequestControlsInnerOneOf2) SetUsageControlIdNil(b bool)`

 SetUsageControlIdNil sets the value for UsageControlId to be an explicit nil

### UnsetUsageControlId
`func (o *AiControlsUsageControlsPostRequestControlsInnerOneOf2) UnsetUsageControlId()`

UnsetUsageControlId ensures that no value is present for UsageControlId, not even an explicit nil
### GetControlType

`func (o *AiControlsUsageControlsPostRequestControlsInnerOneOf2) GetControlType() string`

GetControlType returns the ControlType field if non-nil, zero value otherwise.

### GetControlTypeOk

`func (o *AiControlsUsageControlsPostRequestControlsInnerOneOf2) GetControlTypeOk() (*string, bool)`

GetControlTypeOk returns a tuple with the ControlType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetControlType

`func (o *AiControlsUsageControlsPostRequestControlsInnerOneOf2) SetControlType(v string)`

SetControlType sets ControlType field to given value.


### GetSubjectType

`func (o *AiControlsUsageControlsPostRequestControlsInnerOneOf2) GetSubjectType() string`

GetSubjectType returns the SubjectType field if non-nil, zero value otherwise.

### GetSubjectTypeOk

`func (o *AiControlsUsageControlsPostRequestControlsInnerOneOf2) GetSubjectTypeOk() (*string, bool)`

GetSubjectTypeOk returns a tuple with the SubjectType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubjectType

`func (o *AiControlsUsageControlsPostRequestControlsInnerOneOf2) SetSubjectType(v string)`

SetSubjectType sets SubjectType field to given value.


### GetSubjectOrgSid

`func (o *AiControlsUsageControlsPostRequestControlsInnerOneOf2) GetSubjectOrgSid() string`

GetSubjectOrgSid returns the SubjectOrgSid field if non-nil, zero value otherwise.

### GetSubjectOrgSidOk

`func (o *AiControlsUsageControlsPostRequestControlsInnerOneOf2) GetSubjectOrgSidOk() (*string, bool)`

GetSubjectOrgSidOk returns a tuple with the SubjectOrgSid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubjectOrgSid

`func (o *AiControlsUsageControlsPostRequestControlsInnerOneOf2) SetSubjectOrgSid(v string)`

SetSubjectOrgSid sets SubjectOrgSid field to given value.


### GetUsageTargetType

`func (o *AiControlsUsageControlsPostRequestControlsInnerOneOf2) GetUsageTargetType() string`

GetUsageTargetType returns the UsageTargetType field if non-nil, zero value otherwise.

### GetUsageTargetTypeOk

`func (o *AiControlsUsageControlsPostRequestControlsInnerOneOf2) GetUsageTargetTypeOk() (*string, bool)`

GetUsageTargetTypeOk returns a tuple with the UsageTargetType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsageTargetType

`func (o *AiControlsUsageControlsPostRequestControlsInnerOneOf2) SetUsageTargetType(v string)`

SetUsageTargetType sets UsageTargetType field to given value.


### GetThreshold

`func (o *AiControlsUsageControlsPostRequestControlsInnerOneOf2) GetThreshold() float64`

GetThreshold returns the Threshold field if non-nil, zero value otherwise.

### GetThresholdOk

`func (o *AiControlsUsageControlsPostRequestControlsInnerOneOf2) GetThresholdOk() (*float64, bool)`

GetThresholdOk returns a tuple with the Threshold field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThreshold

`func (o *AiControlsUsageControlsPostRequestControlsInnerOneOf2) SetThreshold(v float64)`

SetThreshold sets Threshold field to given value.


### SetThresholdNil

`func (o *AiControlsUsageControlsPostRequestControlsInnerOneOf2) SetThresholdNil(b bool)`

 SetThresholdNil sets the value for Threshold to be an explicit nil

### UnsetThreshold
`func (o *AiControlsUsageControlsPostRequestControlsInnerOneOf2) UnsetThreshold()`

UnsetThreshold ensures that no value is present for Threshold, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


