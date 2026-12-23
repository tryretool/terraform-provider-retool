# AiControlsAgentsGet200ResponseDataInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** | The ID of the RetoolOS agent. | 
**Name** | **string** | The name of the agent. | 
**OwnerGroupId** | **int64** | The ID of the group that owns the agent. | 
**OwnerGroupName** | **string** | The name of the group that owns the agent. | 
**OrgName** | **string** | The name of the organization or space the agent belongs to. | 
**SharedAiCreditsUsage** | **float64** | AI credits from the organization pool used by this agent in the current cycle. | 
**ByokTokenUsage** | **float64** | Tokens used by this agent through customer-managed keys in the current cycle. | 

## Methods

### NewAiControlsAgentsGet200ResponseDataInner

`func NewAiControlsAgentsGet200ResponseDataInner(id string, name string, ownerGroupId int64, ownerGroupName string, orgName string, sharedAiCreditsUsage float64, byokTokenUsage float64, ) *AiControlsAgentsGet200ResponseDataInner`

NewAiControlsAgentsGet200ResponseDataInner instantiates a new AiControlsAgentsGet200ResponseDataInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAiControlsAgentsGet200ResponseDataInnerWithDefaults

`func NewAiControlsAgentsGet200ResponseDataInnerWithDefaults() *AiControlsAgentsGet200ResponseDataInner`

NewAiControlsAgentsGet200ResponseDataInnerWithDefaults instantiates a new AiControlsAgentsGet200ResponseDataInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *AiControlsAgentsGet200ResponseDataInner) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *AiControlsAgentsGet200ResponseDataInner) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *AiControlsAgentsGet200ResponseDataInner) SetId(v string)`

SetId sets Id field to given value.


### GetName

`func (o *AiControlsAgentsGet200ResponseDataInner) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *AiControlsAgentsGet200ResponseDataInner) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *AiControlsAgentsGet200ResponseDataInner) SetName(v string)`

SetName sets Name field to given value.


### GetOwnerGroupId

`func (o *AiControlsAgentsGet200ResponseDataInner) GetOwnerGroupId() int64`

GetOwnerGroupId returns the OwnerGroupId field if non-nil, zero value otherwise.

### GetOwnerGroupIdOk

`func (o *AiControlsAgentsGet200ResponseDataInner) GetOwnerGroupIdOk() (*int64, bool)`

GetOwnerGroupIdOk returns a tuple with the OwnerGroupId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOwnerGroupId

`func (o *AiControlsAgentsGet200ResponseDataInner) SetOwnerGroupId(v int64)`

SetOwnerGroupId sets OwnerGroupId field to given value.


### GetOwnerGroupName

`func (o *AiControlsAgentsGet200ResponseDataInner) GetOwnerGroupName() string`

GetOwnerGroupName returns the OwnerGroupName field if non-nil, zero value otherwise.

### GetOwnerGroupNameOk

`func (o *AiControlsAgentsGet200ResponseDataInner) GetOwnerGroupNameOk() (*string, bool)`

GetOwnerGroupNameOk returns a tuple with the OwnerGroupName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOwnerGroupName

`func (o *AiControlsAgentsGet200ResponseDataInner) SetOwnerGroupName(v string)`

SetOwnerGroupName sets OwnerGroupName field to given value.


### GetOrgName

`func (o *AiControlsAgentsGet200ResponseDataInner) GetOrgName() string`

GetOrgName returns the OrgName field if non-nil, zero value otherwise.

### GetOrgNameOk

`func (o *AiControlsAgentsGet200ResponseDataInner) GetOrgNameOk() (*string, bool)`

GetOrgNameOk returns a tuple with the OrgName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrgName

`func (o *AiControlsAgentsGet200ResponseDataInner) SetOrgName(v string)`

SetOrgName sets OrgName field to given value.


### GetSharedAiCreditsUsage

`func (o *AiControlsAgentsGet200ResponseDataInner) GetSharedAiCreditsUsage() float64`

GetSharedAiCreditsUsage returns the SharedAiCreditsUsage field if non-nil, zero value otherwise.

### GetSharedAiCreditsUsageOk

`func (o *AiControlsAgentsGet200ResponseDataInner) GetSharedAiCreditsUsageOk() (*float64, bool)`

GetSharedAiCreditsUsageOk returns a tuple with the SharedAiCreditsUsage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSharedAiCreditsUsage

`func (o *AiControlsAgentsGet200ResponseDataInner) SetSharedAiCreditsUsage(v float64)`

SetSharedAiCreditsUsage sets SharedAiCreditsUsage field to given value.


### GetByokTokenUsage

`func (o *AiControlsAgentsGet200ResponseDataInner) GetByokTokenUsage() float64`

GetByokTokenUsage returns the ByokTokenUsage field if non-nil, zero value otherwise.

### GetByokTokenUsageOk

`func (o *AiControlsAgentsGet200ResponseDataInner) GetByokTokenUsageOk() (*float64, bool)`

GetByokTokenUsageOk returns a tuple with the ByokTokenUsage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetByokTokenUsage

`func (o *AiControlsAgentsGet200ResponseDataInner) SetByokTokenUsage(v float64)`

SetByokTokenUsage sets ByokTokenUsage field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


