# AiControlsUsersGet200ResponseDataInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Email** | **string** | The email address of the user. | 
**Name** | **string** | The name of the user. | 
**GroupIds** | **[]int64** | The IDs of the groups the user belongs to. | 
**SharedAiCreditsUsage** | **float64** | AI credits from the organization pool used by this user in the current cycle. | 
**ByokTokenUsage** | **float64** | Tokens used by this user through customer-managed keys in the current cycle. | 

## Methods

### NewAiControlsUsersGet200ResponseDataInner

`func NewAiControlsUsersGet200ResponseDataInner(email string, name string, groupIds []int64, sharedAiCreditsUsage float64, byokTokenUsage float64, ) *AiControlsUsersGet200ResponseDataInner`

NewAiControlsUsersGet200ResponseDataInner instantiates a new AiControlsUsersGet200ResponseDataInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAiControlsUsersGet200ResponseDataInnerWithDefaults

`func NewAiControlsUsersGet200ResponseDataInnerWithDefaults() *AiControlsUsersGet200ResponseDataInner`

NewAiControlsUsersGet200ResponseDataInnerWithDefaults instantiates a new AiControlsUsersGet200ResponseDataInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEmail

`func (o *AiControlsUsersGet200ResponseDataInner) GetEmail() string`

GetEmail returns the Email field if non-nil, zero value otherwise.

### GetEmailOk

`func (o *AiControlsUsersGet200ResponseDataInner) GetEmailOk() (*string, bool)`

GetEmailOk returns a tuple with the Email field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmail

`func (o *AiControlsUsersGet200ResponseDataInner) SetEmail(v string)`

SetEmail sets Email field to given value.


### GetName

`func (o *AiControlsUsersGet200ResponseDataInner) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *AiControlsUsersGet200ResponseDataInner) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *AiControlsUsersGet200ResponseDataInner) SetName(v string)`

SetName sets Name field to given value.


### GetGroupIds

`func (o *AiControlsUsersGet200ResponseDataInner) GetGroupIds() []int64`

GetGroupIds returns the GroupIds field if non-nil, zero value otherwise.

### GetGroupIdsOk

`func (o *AiControlsUsersGet200ResponseDataInner) GetGroupIdsOk() (*[]int64, bool)`

GetGroupIdsOk returns a tuple with the GroupIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroupIds

`func (o *AiControlsUsersGet200ResponseDataInner) SetGroupIds(v []int64)`

SetGroupIds sets GroupIds field to given value.


### GetSharedAiCreditsUsage

`func (o *AiControlsUsersGet200ResponseDataInner) GetSharedAiCreditsUsage() float64`

GetSharedAiCreditsUsage returns the SharedAiCreditsUsage field if non-nil, zero value otherwise.

### GetSharedAiCreditsUsageOk

`func (o *AiControlsUsersGet200ResponseDataInner) GetSharedAiCreditsUsageOk() (*float64, bool)`

GetSharedAiCreditsUsageOk returns a tuple with the SharedAiCreditsUsage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSharedAiCreditsUsage

`func (o *AiControlsUsersGet200ResponseDataInner) SetSharedAiCreditsUsage(v float64)`

SetSharedAiCreditsUsage sets SharedAiCreditsUsage field to given value.


### GetByokTokenUsage

`func (o *AiControlsUsersGet200ResponseDataInner) GetByokTokenUsage() float64`

GetByokTokenUsage returns the ByokTokenUsage field if non-nil, zero value otherwise.

### GetByokTokenUsageOk

`func (o *AiControlsUsersGet200ResponseDataInner) GetByokTokenUsageOk() (*float64, bool)`

GetByokTokenUsageOk returns a tuple with the ByokTokenUsage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetByokTokenUsage

`func (o *AiControlsUsersGet200ResponseDataInner) SetByokTokenUsage(v float64)`

SetByokTokenUsage sets ByokTokenUsage field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


