# UsageAiTokensByokGet200ResponseDataInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Day** | **string** | The day the usage occurred, in YYYY-MM-DD format (UTC) | 
**OrgId** | **string** | The id of the organization the usage is attributed to | 
**SurfaceArea** | **string** | The Retool surface area that originated the AI usage, as a human-readable label. Surfaces we do not yet have a label for are reported as \&quot;Others\&quot;. | 
**Model** | **string** | The name of the AI model that was used | 
**ProviderName** | **string** | The name of the AI provider that served the model | 
**InputTokens** | **float64** | The number of input tokens consumed on the given day | 
**OutputTokens** | **float64** | The number of output tokens produced on the given day | 
**CacheReadTokens** | **float64** | The number of tokens read from the provider prompt cache on the given day | 
**CacheWriteTokens** | **float64** | The number of tokens written to the provider prompt cache on the given day | 
**UserId** | **NullableString** | The id of the user the usage is attributed to | 
**UserEmail** | **NullableString** | The email of the user the usage is attributed to | 
**AppId** | **NullableString** | The page UUID of the app this row is attributed to. Set only when every usage record in the row belongs to the same app; otherwise null. | 
**AppName** | **NullableString** | The current name of the app this row is attributed to. Null when the row has no single app attribution or the app was deleted. | 
**ResourceId** | **NullableInt64** | The id of the AI resource used to serve the request | 
**ResourceDisplayName** | **NullableString** | The display name of the AI resource used to serve the request | 

## Methods

### NewUsageAiTokensByokGet200ResponseDataInner

`func NewUsageAiTokensByokGet200ResponseDataInner(day string, orgId string, surfaceArea string, model string, providerName string, inputTokens float64, outputTokens float64, cacheReadTokens float64, cacheWriteTokens float64, userId NullableString, userEmail NullableString, appId NullableString, appName NullableString, resourceId NullableInt64, resourceDisplayName NullableString, ) *UsageAiTokensByokGet200ResponseDataInner`

NewUsageAiTokensByokGet200ResponseDataInner instantiates a new UsageAiTokensByokGet200ResponseDataInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUsageAiTokensByokGet200ResponseDataInnerWithDefaults

`func NewUsageAiTokensByokGet200ResponseDataInnerWithDefaults() *UsageAiTokensByokGet200ResponseDataInner`

NewUsageAiTokensByokGet200ResponseDataInnerWithDefaults instantiates a new UsageAiTokensByokGet200ResponseDataInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDay

`func (o *UsageAiTokensByokGet200ResponseDataInner) GetDay() string`

GetDay returns the Day field if non-nil, zero value otherwise.

### GetDayOk

`func (o *UsageAiTokensByokGet200ResponseDataInner) GetDayOk() (*string, bool)`

GetDayOk returns a tuple with the Day field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDay

`func (o *UsageAiTokensByokGet200ResponseDataInner) SetDay(v string)`

SetDay sets Day field to given value.


### GetOrgId

`func (o *UsageAiTokensByokGet200ResponseDataInner) GetOrgId() string`

GetOrgId returns the OrgId field if non-nil, zero value otherwise.

### GetOrgIdOk

`func (o *UsageAiTokensByokGet200ResponseDataInner) GetOrgIdOk() (*string, bool)`

GetOrgIdOk returns a tuple with the OrgId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrgId

`func (o *UsageAiTokensByokGet200ResponseDataInner) SetOrgId(v string)`

SetOrgId sets OrgId field to given value.


### GetSurfaceArea

`func (o *UsageAiTokensByokGet200ResponseDataInner) GetSurfaceArea() string`

GetSurfaceArea returns the SurfaceArea field if non-nil, zero value otherwise.

### GetSurfaceAreaOk

`func (o *UsageAiTokensByokGet200ResponseDataInner) GetSurfaceAreaOk() (*string, bool)`

GetSurfaceAreaOk returns a tuple with the SurfaceArea field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSurfaceArea

`func (o *UsageAiTokensByokGet200ResponseDataInner) SetSurfaceArea(v string)`

SetSurfaceArea sets SurfaceArea field to given value.


### GetModel

`func (o *UsageAiTokensByokGet200ResponseDataInner) GetModel() string`

GetModel returns the Model field if non-nil, zero value otherwise.

### GetModelOk

`func (o *UsageAiTokensByokGet200ResponseDataInner) GetModelOk() (*string, bool)`

GetModelOk returns a tuple with the Model field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModel

`func (o *UsageAiTokensByokGet200ResponseDataInner) SetModel(v string)`

SetModel sets Model field to given value.


### GetProviderName

`func (o *UsageAiTokensByokGet200ResponseDataInner) GetProviderName() string`

GetProviderName returns the ProviderName field if non-nil, zero value otherwise.

### GetProviderNameOk

`func (o *UsageAiTokensByokGet200ResponseDataInner) GetProviderNameOk() (*string, bool)`

GetProviderNameOk returns a tuple with the ProviderName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProviderName

`func (o *UsageAiTokensByokGet200ResponseDataInner) SetProviderName(v string)`

SetProviderName sets ProviderName field to given value.


### GetInputTokens

`func (o *UsageAiTokensByokGet200ResponseDataInner) GetInputTokens() float64`

GetInputTokens returns the InputTokens field if non-nil, zero value otherwise.

### GetInputTokensOk

`func (o *UsageAiTokensByokGet200ResponseDataInner) GetInputTokensOk() (*float64, bool)`

GetInputTokensOk returns a tuple with the InputTokens field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInputTokens

`func (o *UsageAiTokensByokGet200ResponseDataInner) SetInputTokens(v float64)`

SetInputTokens sets InputTokens field to given value.


### GetOutputTokens

`func (o *UsageAiTokensByokGet200ResponseDataInner) GetOutputTokens() float64`

GetOutputTokens returns the OutputTokens field if non-nil, zero value otherwise.

### GetOutputTokensOk

`func (o *UsageAiTokensByokGet200ResponseDataInner) GetOutputTokensOk() (*float64, bool)`

GetOutputTokensOk returns a tuple with the OutputTokens field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOutputTokens

`func (o *UsageAiTokensByokGet200ResponseDataInner) SetOutputTokens(v float64)`

SetOutputTokens sets OutputTokens field to given value.


### GetCacheReadTokens

`func (o *UsageAiTokensByokGet200ResponseDataInner) GetCacheReadTokens() float64`

GetCacheReadTokens returns the CacheReadTokens field if non-nil, zero value otherwise.

### GetCacheReadTokensOk

`func (o *UsageAiTokensByokGet200ResponseDataInner) GetCacheReadTokensOk() (*float64, bool)`

GetCacheReadTokensOk returns a tuple with the CacheReadTokens field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCacheReadTokens

`func (o *UsageAiTokensByokGet200ResponseDataInner) SetCacheReadTokens(v float64)`

SetCacheReadTokens sets CacheReadTokens field to given value.


### GetCacheWriteTokens

`func (o *UsageAiTokensByokGet200ResponseDataInner) GetCacheWriteTokens() float64`

GetCacheWriteTokens returns the CacheWriteTokens field if non-nil, zero value otherwise.

### GetCacheWriteTokensOk

`func (o *UsageAiTokensByokGet200ResponseDataInner) GetCacheWriteTokensOk() (*float64, bool)`

GetCacheWriteTokensOk returns a tuple with the CacheWriteTokens field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCacheWriteTokens

`func (o *UsageAiTokensByokGet200ResponseDataInner) SetCacheWriteTokens(v float64)`

SetCacheWriteTokens sets CacheWriteTokens field to given value.


### GetUserId

`func (o *UsageAiTokensByokGet200ResponseDataInner) GetUserId() string`

GetUserId returns the UserId field if non-nil, zero value otherwise.

### GetUserIdOk

`func (o *UsageAiTokensByokGet200ResponseDataInner) GetUserIdOk() (*string, bool)`

GetUserIdOk returns a tuple with the UserId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserId

`func (o *UsageAiTokensByokGet200ResponseDataInner) SetUserId(v string)`

SetUserId sets UserId field to given value.


### SetUserIdNil

`func (o *UsageAiTokensByokGet200ResponseDataInner) SetUserIdNil(b bool)`

 SetUserIdNil sets the value for UserId to be an explicit nil

### UnsetUserId
`func (o *UsageAiTokensByokGet200ResponseDataInner) UnsetUserId()`

UnsetUserId ensures that no value is present for UserId, not even an explicit nil
### GetUserEmail

`func (o *UsageAiTokensByokGet200ResponseDataInner) GetUserEmail() string`

GetUserEmail returns the UserEmail field if non-nil, zero value otherwise.

### GetUserEmailOk

`func (o *UsageAiTokensByokGet200ResponseDataInner) GetUserEmailOk() (*string, bool)`

GetUserEmailOk returns a tuple with the UserEmail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserEmail

`func (o *UsageAiTokensByokGet200ResponseDataInner) SetUserEmail(v string)`

SetUserEmail sets UserEmail field to given value.


### SetUserEmailNil

`func (o *UsageAiTokensByokGet200ResponseDataInner) SetUserEmailNil(b bool)`

 SetUserEmailNil sets the value for UserEmail to be an explicit nil

### UnsetUserEmail
`func (o *UsageAiTokensByokGet200ResponseDataInner) UnsetUserEmail()`

UnsetUserEmail ensures that no value is present for UserEmail, not even an explicit nil
### GetAppId

`func (o *UsageAiTokensByokGet200ResponseDataInner) GetAppId() string`

GetAppId returns the AppId field if non-nil, zero value otherwise.

### GetAppIdOk

`func (o *UsageAiTokensByokGet200ResponseDataInner) GetAppIdOk() (*string, bool)`

GetAppIdOk returns a tuple with the AppId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAppId

`func (o *UsageAiTokensByokGet200ResponseDataInner) SetAppId(v string)`

SetAppId sets AppId field to given value.


### SetAppIdNil

`func (o *UsageAiTokensByokGet200ResponseDataInner) SetAppIdNil(b bool)`

 SetAppIdNil sets the value for AppId to be an explicit nil

### UnsetAppId
`func (o *UsageAiTokensByokGet200ResponseDataInner) UnsetAppId()`

UnsetAppId ensures that no value is present for AppId, not even an explicit nil
### GetAppName

`func (o *UsageAiTokensByokGet200ResponseDataInner) GetAppName() string`

GetAppName returns the AppName field if non-nil, zero value otherwise.

### GetAppNameOk

`func (o *UsageAiTokensByokGet200ResponseDataInner) GetAppNameOk() (*string, bool)`

GetAppNameOk returns a tuple with the AppName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAppName

`func (o *UsageAiTokensByokGet200ResponseDataInner) SetAppName(v string)`

SetAppName sets AppName field to given value.


### SetAppNameNil

`func (o *UsageAiTokensByokGet200ResponseDataInner) SetAppNameNil(b bool)`

 SetAppNameNil sets the value for AppName to be an explicit nil

### UnsetAppName
`func (o *UsageAiTokensByokGet200ResponseDataInner) UnsetAppName()`

UnsetAppName ensures that no value is present for AppName, not even an explicit nil
### GetResourceId

`func (o *UsageAiTokensByokGet200ResponseDataInner) GetResourceId() int64`

GetResourceId returns the ResourceId field if non-nil, zero value otherwise.

### GetResourceIdOk

`func (o *UsageAiTokensByokGet200ResponseDataInner) GetResourceIdOk() (*int64, bool)`

GetResourceIdOk returns a tuple with the ResourceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResourceId

`func (o *UsageAiTokensByokGet200ResponseDataInner) SetResourceId(v int64)`

SetResourceId sets ResourceId field to given value.


### SetResourceIdNil

`func (o *UsageAiTokensByokGet200ResponseDataInner) SetResourceIdNil(b bool)`

 SetResourceIdNil sets the value for ResourceId to be an explicit nil

### UnsetResourceId
`func (o *UsageAiTokensByokGet200ResponseDataInner) UnsetResourceId()`

UnsetResourceId ensures that no value is present for ResourceId, not even an explicit nil
### GetResourceDisplayName

`func (o *UsageAiTokensByokGet200ResponseDataInner) GetResourceDisplayName() string`

GetResourceDisplayName returns the ResourceDisplayName field if non-nil, zero value otherwise.

### GetResourceDisplayNameOk

`func (o *UsageAiTokensByokGet200ResponseDataInner) GetResourceDisplayNameOk() (*string, bool)`

GetResourceDisplayNameOk returns a tuple with the ResourceDisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResourceDisplayName

`func (o *UsageAiTokensByokGet200ResponseDataInner) SetResourceDisplayName(v string)`

SetResourceDisplayName sets ResourceDisplayName field to given value.


### SetResourceDisplayNameNil

`func (o *UsageAiTokensByokGet200ResponseDataInner) SetResourceDisplayNameNil(b bool)`

 SetResourceDisplayNameNil sets the value for ResourceDisplayName to be an explicit nil

### UnsetResourceDisplayName
`func (o *UsageAiTokensByokGet200ResponseDataInner) UnsetResourceDisplayName()`

UnsetResourceDisplayName ensures that no value is present for ResourceDisplayName, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


