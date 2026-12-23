# \AIControlsAPI

All URIs are relative to *https://stable-4-0.retool.dev/api/v2*

Method | HTTP request | Description
------------- | ------------- | -------------
[**AiControlsAdminOrgGet**](AIControlsAPI.md#AiControlsAdminOrgGet) | **Get** /ai_controls/admin_org | Get the AI control admin organization
[**AiControlsAgentsGet**](AIControlsAPI.md#AiControlsAgentsGet) | **Get** /ai_controls/agents | List AI control agents
[**AiControlsAiModelsGet**](AIControlsAPI.md#AiControlsAiModelsGet) | **Get** /ai_controls/ai_models | List AI control models
[**AiControlsGroupsGet**](AIControlsAPI.md#AiControlsGroupsGet) | **Get** /ai_controls/groups | List AI control groups
[**AiControlsUsageControlsGet**](AIControlsAPI.md#AiControlsUsageControlsGet) | **Get** /ai_controls/usage_controls | List AI usage controls
[**AiControlsUsageControlsPost**](AIControlsAPI.md#AiControlsUsageControlsPost) | **Post** /ai_controls/usage_controls | Save AI usage controls
[**AiControlsUsersGet**](AIControlsAPI.md#AiControlsUsersGet) | **Get** /ai_controls/users | List AI control users



## AiControlsAdminOrgGet

> AiControlsAdminOrgGet200Response AiControlsAdminOrgGet(ctx).Execute()

Get the AI control admin organization



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/GIT_USER_ID/GIT_REPO_ID"
)

func main() {

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AIControlsAPI.AiControlsAdminOrgGet(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AIControlsAPI.AiControlsAdminOrgGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `AiControlsAdminOrgGet`: AiControlsAdminOrgGet200Response
	fmt.Fprintf(os.Stdout, "Response from `AIControlsAPI.AiControlsAdminOrgGet`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiAiControlsAdminOrgGetRequest struct via the builder pattern


### Return type

[**AiControlsAdminOrgGet200Response**](AiControlsAdminOrgGet200Response.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## AiControlsAgentsGet

> AiControlsAgentsGet200Response AiControlsAgentsGet(ctx).Limit(limit).NextToken(nextToken).Execute()

List AI control agents



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/GIT_USER_ID/GIT_REPO_ID"
)

func main() {
	limit := int32(50) // int32 |  (optional)
	nextToken := "eyJsYXN0SWQiOjEyM30..." // string |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AIControlsAPI.AiControlsAgentsGet(context.Background()).Limit(limit).NextToken(nextToken).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AIControlsAPI.AiControlsAgentsGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `AiControlsAgentsGet`: AiControlsAgentsGet200Response
	fmt.Fprintf(os.Stdout, "Response from `AIControlsAPI.AiControlsAgentsGet`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiAiControlsAgentsGetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **limit** | **int32** |  | 
 **nextToken** | **string** |  | 

### Return type

[**AiControlsAgentsGet200Response**](AiControlsAgentsGet200Response.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## AiControlsAiModelsGet

> AiControlsAiModelsGet200Response AiControlsAiModelsGet(ctx).Limit(limit).NextToken(nextToken).Execute()

List AI control models



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/GIT_USER_ID/GIT_REPO_ID"
)

func main() {
	limit := int32(50) // int32 |  (optional)
	nextToken := "eyJsYXN0SWQiOjEyM30..." // string |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AIControlsAPI.AiControlsAiModelsGet(context.Background()).Limit(limit).NextToken(nextToken).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AIControlsAPI.AiControlsAiModelsGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `AiControlsAiModelsGet`: AiControlsAiModelsGet200Response
	fmt.Fprintf(os.Stdout, "Response from `AIControlsAPI.AiControlsAiModelsGet`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiAiControlsAiModelsGetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **limit** | **int32** |  | 
 **nextToken** | **string** |  | 

### Return type

[**AiControlsAiModelsGet200Response**](AiControlsAiModelsGet200Response.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## AiControlsGroupsGet

> AiControlsGroupsGet200Response AiControlsGroupsGet(ctx).Limit(limit).NextToken(nextToken).Execute()

List AI control groups



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/GIT_USER_ID/GIT_REPO_ID"
)

func main() {
	limit := int32(50) // int32 |  (optional)
	nextToken := "eyJsYXN0SWQiOjEyM30..." // string |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AIControlsAPI.AiControlsGroupsGet(context.Background()).Limit(limit).NextToken(nextToken).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AIControlsAPI.AiControlsGroupsGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `AiControlsGroupsGet`: AiControlsGroupsGet200Response
	fmt.Fprintf(os.Stdout, "Response from `AIControlsAPI.AiControlsGroupsGet`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiAiControlsGroupsGetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **limit** | **int32** |  | 
 **nextToken** | **string** |  | 

### Return type

[**AiControlsGroupsGet200Response**](AiControlsGroupsGet200Response.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## AiControlsUsageControlsGet

> AiControlsUsageControlsGet200Response AiControlsUsageControlsGet(ctx).Limit(limit).NextToken(nextToken).Execute()

List AI usage controls



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/GIT_USER_ID/GIT_REPO_ID"
)

func main() {
	limit := int32(50) // int32 |  (optional)
	nextToken := "eyJsYXN0SWQiOjEyM30..." // string |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AIControlsAPI.AiControlsUsageControlsGet(context.Background()).Limit(limit).NextToken(nextToken).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AIControlsAPI.AiControlsUsageControlsGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `AiControlsUsageControlsGet`: AiControlsUsageControlsGet200Response
	fmt.Fprintf(os.Stdout, "Response from `AIControlsAPI.AiControlsUsageControlsGet`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiAiControlsUsageControlsGetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **limit** | **int32** |  | 
 **nextToken** | **string** |  | 

### Return type

[**AiControlsUsageControlsGet200Response**](AiControlsUsageControlsGet200Response.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## AiControlsUsageControlsPost

> AiControlsUsageControlsPost200Response AiControlsUsageControlsPost(ctx).AiControlsUsageControlsPostRequest(aiControlsUsageControlsPostRequest).Execute()

Save AI usage controls



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/GIT_USER_ID/GIT_REPO_ID"
)

func main() {
	aiControlsUsageControlsPostRequest := *openapiclient.NewAiControlsUsageControlsPostRequest([]openapiclient.AiControlsUsageControlsPostRequestControlsInner{openapiclient._ai_controls_usage_controls_post_request_controls_inner{AiControlsUsageControlsPostRequestControlsInnerOneOf: openapiclient.NewAiControlsUsageControlsPostRequestControlsInnerOneOf("ControlType_example", "SubjectType_example", "SubjectEmail_example", "UsageTargetType_example", NullableFloat64(123))}}) // AiControlsUsageControlsPostRequest |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AIControlsAPI.AiControlsUsageControlsPost(context.Background()).AiControlsUsageControlsPostRequest(aiControlsUsageControlsPostRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AIControlsAPI.AiControlsUsageControlsPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `AiControlsUsageControlsPost`: AiControlsUsageControlsPost200Response
	fmt.Fprintf(os.Stdout, "Response from `AIControlsAPI.AiControlsUsageControlsPost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiAiControlsUsageControlsPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **aiControlsUsageControlsPostRequest** | [**AiControlsUsageControlsPostRequest**](AiControlsUsageControlsPostRequest.md) |  | 

### Return type

[**AiControlsUsageControlsPost200Response**](AiControlsUsageControlsPost200Response.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## AiControlsUsersGet

> AiControlsUsersGet200Response AiControlsUsersGet(ctx).Limit(limit).NextToken(nextToken).Execute()

List AI control users



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/GIT_USER_ID/GIT_REPO_ID"
)

func main() {
	limit := int32(50) // int32 |  (optional)
	nextToken := "eyJsYXN0SWQiOjEyM30..." // string |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AIControlsAPI.AiControlsUsersGet(context.Background()).Limit(limit).NextToken(nextToken).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AIControlsAPI.AiControlsUsersGet``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `AiControlsUsersGet`: AiControlsUsersGet200Response
	fmt.Fprintf(os.Stdout, "Response from `AIControlsAPI.AiControlsUsersGet`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiAiControlsUsersGetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **limit** | **int32** |  | 
 **nextToken** | **string** |  | 

### Return type

[**AiControlsUsersGet200Response**](AiControlsUsersGet200Response.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

