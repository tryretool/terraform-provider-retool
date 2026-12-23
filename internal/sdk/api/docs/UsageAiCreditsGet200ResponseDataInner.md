# UsageAiCreditsGet200ResponseDataInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Day** | **string** | The day the usage occurred, in YYYY-MM-DD format (UTC) | 
**OrgId** | **string** | The id of the root organization the usage is attributed to | 
**SurfaceArea** | **string** | The Retool surface area that originated the AI usage, as a human-readable label. Surfaces we do not yet have a label for are reported as \&quot;Others\&quot;. | 
**Model** | **string** | The name of the AI model that was used | 
**ProviderName** | **string** | The name of the AI provider that served the model | 
**UserId** | **NullableString** | The id of the user the usage is attributed to | 
**UserEmail** | **NullableString** | The email of the user the usage is attributed to | 
**AppId** | **NullableString** | The page UUID of the app this row is attributed to. Set only when every usage record in the row belongs to the same app; otherwise null. | 
**AppName** | **NullableString** | The current name of the app this row is attributed to. Null when the row has no single app attribution or the app was deleted. | 
**Credits** | **float64** | The number of AI credits consumed on the given day | 
**CreditsPoolSource** | **string** | The credit pool from which the credits were deducted | 
**AdditionalAiCreditsPoolId** | **NullableString** | The id of the additional AI credits pack. This is non-null only when credits_pool_source is additional_ai_credits_pool. | 

## Methods

### NewUsageAiCreditsGet200ResponseDataInner

`func NewUsageAiCreditsGet200ResponseDataInner(day string, orgId string, surfaceArea string, model string, providerName string, userId NullableString, userEmail NullableString, appId NullableString, appName NullableString, credits float64, creditsPoolSource string, additionalAiCreditsPoolId NullableString, ) *UsageAiCreditsGet200ResponseDataInner`

NewUsageAiCreditsGet200ResponseDataInner instantiates a new UsageAiCreditsGet200ResponseDataInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUsageAiCreditsGet200ResponseDataInnerWithDefaults

`func NewUsageAiCreditsGet200ResponseDataInnerWithDefaults() *UsageAiCreditsGet200ResponseDataInner`

NewUsageAiCreditsGet200ResponseDataInnerWithDefaults instantiates a new UsageAiCreditsGet200ResponseDataInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDay

`func (o *UsageAiCreditsGet200ResponseDataInner) GetDay() string`

GetDay returns the Day field if non-nil, zero value otherwise.

### GetDayOk

`func (o *UsageAiCreditsGet200ResponseDataInner) GetDayOk() (*string, bool)`

GetDayOk returns a tuple with the Day field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDay

`func (o *UsageAiCreditsGet200ResponseDataInner) SetDay(v string)`

SetDay sets Day field to given value.


### GetOrgId

`func (o *UsageAiCreditsGet200ResponseDataInner) GetOrgId() string`

GetOrgId returns the OrgId field if non-nil, zero value otherwise.

### GetOrgIdOk

`func (o *UsageAiCreditsGet200ResponseDataInner) GetOrgIdOk() (*string, bool)`

GetOrgIdOk returns a tuple with the OrgId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrgId

`func (o *UsageAiCreditsGet200ResponseDataInner) SetOrgId(v string)`

SetOrgId sets OrgId field to given value.


### GetSurfaceArea

`func (o *UsageAiCreditsGet200ResponseDataInner) GetSurfaceArea() string`

GetSurfaceArea returns the SurfaceArea field if non-nil, zero value otherwise.

### GetSurfaceAreaOk

`func (o *UsageAiCreditsGet200ResponseDataInner) GetSurfaceAreaOk() (*string, bool)`

GetSurfaceAreaOk returns a tuple with the SurfaceArea field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSurfaceArea

`func (o *UsageAiCreditsGet200ResponseDataInner) SetSurfaceArea(v string)`

SetSurfaceArea sets SurfaceArea field to given value.


### GetModel

`func (o *UsageAiCreditsGet200ResponseDataInner) GetModel() string`

GetModel returns the Model field if non-nil, zero value otherwise.

### GetModelOk

`func (o *UsageAiCreditsGet200ResponseDataInner) GetModelOk() (*string, bool)`

GetModelOk returns a tuple with the Model field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModel

`func (o *UsageAiCreditsGet200ResponseDataInner) SetModel(v string)`

SetModel sets Model field to given value.


### GetProviderName

`func (o *UsageAiCreditsGet200ResponseDataInner) GetProviderName() string`

GetProviderName returns the ProviderName field if non-nil, zero value otherwise.

### GetProviderNameOk

`func (o *UsageAiCreditsGet200ResponseDataInner) GetProviderNameOk() (*string, bool)`

GetProviderNameOk returns a tuple with the ProviderName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProviderName

`func (o *UsageAiCreditsGet200ResponseDataInner) SetProviderName(v string)`

SetProviderName sets ProviderName field to given value.


### GetUserId

`func (o *UsageAiCreditsGet200ResponseDataInner) GetUserId() string`

GetUserId returns the UserId field if non-nil, zero value otherwise.

### GetUserIdOk

`func (o *UsageAiCreditsGet200ResponseDataInner) GetUserIdOk() (*string, bool)`

GetUserIdOk returns a tuple with the UserId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserId

`func (o *UsageAiCreditsGet200ResponseDataInner) SetUserId(v string)`

SetUserId sets UserId field to given value.


### SetUserIdNil

`func (o *UsageAiCreditsGet200ResponseDataInner) SetUserIdNil(b bool)`

 SetUserIdNil sets the value for UserId to be an explicit nil

### UnsetUserId
`func (o *UsageAiCreditsGet200ResponseDataInner) UnsetUserId()`

UnsetUserId ensures that no value is present for UserId, not even an explicit nil
### GetUserEmail

`func (o *UsageAiCreditsGet200ResponseDataInner) GetUserEmail() string`

GetUserEmail returns the UserEmail field if non-nil, zero value otherwise.

### GetUserEmailOk

`func (o *UsageAiCreditsGet200ResponseDataInner) GetUserEmailOk() (*string, bool)`

GetUserEmailOk returns a tuple with the UserEmail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserEmail

`func (o *UsageAiCreditsGet200ResponseDataInner) SetUserEmail(v string)`

SetUserEmail sets UserEmail field to given value.


### SetUserEmailNil

`func (o *UsageAiCreditsGet200ResponseDataInner) SetUserEmailNil(b bool)`

 SetUserEmailNil sets the value for UserEmail to be an explicit nil

### UnsetUserEmail
`func (o *UsageAiCreditsGet200ResponseDataInner) UnsetUserEmail()`

UnsetUserEmail ensures that no value is present for UserEmail, not even an explicit nil
### GetAppId

`func (o *UsageAiCreditsGet200ResponseDataInner) GetAppId() string`

GetAppId returns the AppId field if non-nil, zero value otherwise.

### GetAppIdOk

`func (o *UsageAiCreditsGet200ResponseDataInner) GetAppIdOk() (*string, bool)`

GetAppIdOk returns a tuple with the AppId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAppId

`func (o *UsageAiCreditsGet200ResponseDataInner) SetAppId(v string)`

SetAppId sets AppId field to given value.


### SetAppIdNil

`func (o *UsageAiCreditsGet200ResponseDataInner) SetAppIdNil(b bool)`

 SetAppIdNil sets the value for AppId to be an explicit nil

### UnsetAppId
`func (o *UsageAiCreditsGet200ResponseDataInner) UnsetAppId()`

UnsetAppId ensures that no value is present for AppId, not even an explicit nil
### GetAppName

`func (o *UsageAiCreditsGet200ResponseDataInner) GetAppName() string`

GetAppName returns the AppName field if non-nil, zero value otherwise.

### GetAppNameOk

`func (o *UsageAiCreditsGet200ResponseDataInner) GetAppNameOk() (*string, bool)`

GetAppNameOk returns a tuple with the AppName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAppName

`func (o *UsageAiCreditsGet200ResponseDataInner) SetAppName(v string)`

SetAppName sets AppName field to given value.


### SetAppNameNil

`func (o *UsageAiCreditsGet200ResponseDataInner) SetAppNameNil(b bool)`

 SetAppNameNil sets the value for AppName to be an explicit nil

### UnsetAppName
`func (o *UsageAiCreditsGet200ResponseDataInner) UnsetAppName()`

UnsetAppName ensures that no value is present for AppName, not even an explicit nil
### GetCredits

`func (o *UsageAiCreditsGet200ResponseDataInner) GetCredits() float64`

GetCredits returns the Credits field if non-nil, zero value otherwise.

### GetCreditsOk

`func (o *UsageAiCreditsGet200ResponseDataInner) GetCreditsOk() (*float64, bool)`

GetCreditsOk returns a tuple with the Credits field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCredits

`func (o *UsageAiCreditsGet200ResponseDataInner) SetCredits(v float64)`

SetCredits sets Credits field to given value.


### GetCreditsPoolSource

`func (o *UsageAiCreditsGet200ResponseDataInner) GetCreditsPoolSource() string`

GetCreditsPoolSource returns the CreditsPoolSource field if non-nil, zero value otherwise.

### GetCreditsPoolSourceOk

`func (o *UsageAiCreditsGet200ResponseDataInner) GetCreditsPoolSourceOk() (*string, bool)`

GetCreditsPoolSourceOk returns a tuple with the CreditsPoolSource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreditsPoolSource

`func (o *UsageAiCreditsGet200ResponseDataInner) SetCreditsPoolSource(v string)`

SetCreditsPoolSource sets CreditsPoolSource field to given value.


### GetAdditionalAiCreditsPoolId

`func (o *UsageAiCreditsGet200ResponseDataInner) GetAdditionalAiCreditsPoolId() string`

GetAdditionalAiCreditsPoolId returns the AdditionalAiCreditsPoolId field if non-nil, zero value otherwise.

### GetAdditionalAiCreditsPoolIdOk

`func (o *UsageAiCreditsGet200ResponseDataInner) GetAdditionalAiCreditsPoolIdOk() (*string, bool)`

GetAdditionalAiCreditsPoolIdOk returns a tuple with the AdditionalAiCreditsPoolId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdditionalAiCreditsPoolId

`func (o *UsageAiCreditsGet200ResponseDataInner) SetAdditionalAiCreditsPoolId(v string)`

SetAdditionalAiCreditsPoolId sets AdditionalAiCreditsPoolId field to given value.


### SetAdditionalAiCreditsPoolIdNil

`func (o *UsageAiCreditsGet200ResponseDataInner) SetAdditionalAiCreditsPoolIdNil(b bool)`

 SetAdditionalAiCreditsPoolIdNil sets the value for AdditionalAiCreditsPoolId to be an explicit nil

### UnsetAdditionalAiCreditsPoolId
`func (o *UsageAiCreditsGet200ResponseDataInner) UnsetAdditionalAiCreditsPoolId()`

UnsetAdditionalAiCreditsPoolId ensures that no value is present for AdditionalAiCreditsPoolId, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


