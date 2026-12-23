# AiControlsUsageControlsPost200Response

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Success** | **bool** | Whether the API request was successful. | 
**Data** | [**[]AiControlsUsageControlsPost200ResponseDataInner**](AiControlsUsageControlsPost200ResponseDataInner.md) | An array of requested items. | 

## Methods

### NewAiControlsUsageControlsPost200Response

`func NewAiControlsUsageControlsPost200Response(success bool, data []AiControlsUsageControlsPost200ResponseDataInner, ) *AiControlsUsageControlsPost200Response`

NewAiControlsUsageControlsPost200Response instantiates a new AiControlsUsageControlsPost200Response object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAiControlsUsageControlsPost200ResponseWithDefaults

`func NewAiControlsUsageControlsPost200ResponseWithDefaults() *AiControlsUsageControlsPost200Response`

NewAiControlsUsageControlsPost200ResponseWithDefaults instantiates a new AiControlsUsageControlsPost200Response object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSuccess

`func (o *AiControlsUsageControlsPost200Response) GetSuccess() bool`

GetSuccess returns the Success field if non-nil, zero value otherwise.

### GetSuccessOk

`func (o *AiControlsUsageControlsPost200Response) GetSuccessOk() (*bool, bool)`

GetSuccessOk returns a tuple with the Success field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSuccess

`func (o *AiControlsUsageControlsPost200Response) SetSuccess(v bool)`

SetSuccess sets Success field to given value.


### GetData

`func (o *AiControlsUsageControlsPost200Response) GetData() []AiControlsUsageControlsPost200ResponseDataInner`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *AiControlsUsageControlsPost200Response) GetDataOk() (*[]AiControlsUsageControlsPost200ResponseDataInner, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *AiControlsUsageControlsPost200Response) SetData(v []AiControlsUsageControlsPost200ResponseDataInner)`

SetData sets Data field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


