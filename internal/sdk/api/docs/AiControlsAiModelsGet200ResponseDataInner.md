# AiControlsAiModelsGet200ResponseDataInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ProviderName** | **string** | The AI provider, such as openAI or anthropic. | 
**Model** | **string** | The model name. | 
**UsageTarget** | **string** | The encoded usage target to pass as usage_target when creating a limit. | 
**AllowedForManagedKeys** | **bool** | Whether the model can be used through Retool-managed keys. | 
**SharedAiCreditsUsage** | **float64** | AI credits this model consumed through Retool-managed keys in the current cycle. | 
**ByokTokenUsage** | **float64** | Tokens this model consumed through customer-managed keys in the current cycle. | 

## Methods

### NewAiControlsAiModelsGet200ResponseDataInner

`func NewAiControlsAiModelsGet200ResponseDataInner(providerName string, model string, usageTarget string, allowedForManagedKeys bool, sharedAiCreditsUsage float64, byokTokenUsage float64, ) *AiControlsAiModelsGet200ResponseDataInner`

NewAiControlsAiModelsGet200ResponseDataInner instantiates a new AiControlsAiModelsGet200ResponseDataInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAiControlsAiModelsGet200ResponseDataInnerWithDefaults

`func NewAiControlsAiModelsGet200ResponseDataInnerWithDefaults() *AiControlsAiModelsGet200ResponseDataInner`

NewAiControlsAiModelsGet200ResponseDataInnerWithDefaults instantiates a new AiControlsAiModelsGet200ResponseDataInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetProviderName

`func (o *AiControlsAiModelsGet200ResponseDataInner) GetProviderName() string`

GetProviderName returns the ProviderName field if non-nil, zero value otherwise.

### GetProviderNameOk

`func (o *AiControlsAiModelsGet200ResponseDataInner) GetProviderNameOk() (*string, bool)`

GetProviderNameOk returns a tuple with the ProviderName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProviderName

`func (o *AiControlsAiModelsGet200ResponseDataInner) SetProviderName(v string)`

SetProviderName sets ProviderName field to given value.


### GetModel

`func (o *AiControlsAiModelsGet200ResponseDataInner) GetModel() string`

GetModel returns the Model field if non-nil, zero value otherwise.

### GetModelOk

`func (o *AiControlsAiModelsGet200ResponseDataInner) GetModelOk() (*string, bool)`

GetModelOk returns a tuple with the Model field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModel

`func (o *AiControlsAiModelsGet200ResponseDataInner) SetModel(v string)`

SetModel sets Model field to given value.


### GetUsageTarget

`func (o *AiControlsAiModelsGet200ResponseDataInner) GetUsageTarget() string`

GetUsageTarget returns the UsageTarget field if non-nil, zero value otherwise.

### GetUsageTargetOk

`func (o *AiControlsAiModelsGet200ResponseDataInner) GetUsageTargetOk() (*string, bool)`

GetUsageTargetOk returns a tuple with the UsageTarget field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsageTarget

`func (o *AiControlsAiModelsGet200ResponseDataInner) SetUsageTarget(v string)`

SetUsageTarget sets UsageTarget field to given value.


### GetAllowedForManagedKeys

`func (o *AiControlsAiModelsGet200ResponseDataInner) GetAllowedForManagedKeys() bool`

GetAllowedForManagedKeys returns the AllowedForManagedKeys field if non-nil, zero value otherwise.

### GetAllowedForManagedKeysOk

`func (o *AiControlsAiModelsGet200ResponseDataInner) GetAllowedForManagedKeysOk() (*bool, bool)`

GetAllowedForManagedKeysOk returns a tuple with the AllowedForManagedKeys field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowedForManagedKeys

`func (o *AiControlsAiModelsGet200ResponseDataInner) SetAllowedForManagedKeys(v bool)`

SetAllowedForManagedKeys sets AllowedForManagedKeys field to given value.


### GetSharedAiCreditsUsage

`func (o *AiControlsAiModelsGet200ResponseDataInner) GetSharedAiCreditsUsage() float64`

GetSharedAiCreditsUsage returns the SharedAiCreditsUsage field if non-nil, zero value otherwise.

### GetSharedAiCreditsUsageOk

`func (o *AiControlsAiModelsGet200ResponseDataInner) GetSharedAiCreditsUsageOk() (*float64, bool)`

GetSharedAiCreditsUsageOk returns a tuple with the SharedAiCreditsUsage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSharedAiCreditsUsage

`func (o *AiControlsAiModelsGet200ResponseDataInner) SetSharedAiCreditsUsage(v float64)`

SetSharedAiCreditsUsage sets SharedAiCreditsUsage field to given value.


### GetByokTokenUsage

`func (o *AiControlsAiModelsGet200ResponseDataInner) GetByokTokenUsage() float64`

GetByokTokenUsage returns the ByokTokenUsage field if non-nil, zero value otherwise.

### GetByokTokenUsageOk

`func (o *AiControlsAiModelsGet200ResponseDataInner) GetByokTokenUsageOk() (*float64, bool)`

GetByokTokenUsageOk returns a tuple with the ByokTokenUsage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetByokTokenUsage

`func (o *AiControlsAiModelsGet200ResponseDataInner) SetByokTokenUsage(v float64)`

SetByokTokenUsage sets ByokTokenUsage field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


