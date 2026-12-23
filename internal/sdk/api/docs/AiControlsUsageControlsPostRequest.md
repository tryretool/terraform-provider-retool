# AiControlsUsageControlsPostRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Controls** | [**[]AiControlsUsageControlsPostRequestControlsInner**](AiControlsUsageControlsPostRequestControlsInner.md) | The usage controls to create, update, or remove in one transaction. | 

## Methods

### NewAiControlsUsageControlsPostRequest

`func NewAiControlsUsageControlsPostRequest(controls []AiControlsUsageControlsPostRequestControlsInner, ) *AiControlsUsageControlsPostRequest`

NewAiControlsUsageControlsPostRequest instantiates a new AiControlsUsageControlsPostRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAiControlsUsageControlsPostRequestWithDefaults

`func NewAiControlsUsageControlsPostRequestWithDefaults() *AiControlsUsageControlsPostRequest`

NewAiControlsUsageControlsPostRequestWithDefaults instantiates a new AiControlsUsageControlsPostRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetControls

`func (o *AiControlsUsageControlsPostRequest) GetControls() []AiControlsUsageControlsPostRequestControlsInner`

GetControls returns the Controls field if non-nil, zero value otherwise.

### GetControlsOk

`func (o *AiControlsUsageControlsPostRequest) GetControlsOk() (*[]AiControlsUsageControlsPostRequestControlsInner, bool)`

GetControlsOk returns a tuple with the Controls field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetControls

`func (o *AiControlsUsageControlsPostRequest) SetControls(v []AiControlsUsageControlsPostRequestControlsInner)`

SetControls sets Controls field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


