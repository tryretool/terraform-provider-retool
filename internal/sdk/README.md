# Go client library for Retool API
The library code is generated from OpenAPI spec using [OpenAPI Generator](https://openapi-generator.tech/).

## Install
Install OpenAPI Generator [launcher script](https://openapi-generator.tech/docs/installation#bash-launcher-script)
```
brew install mvn

mkdir -p ~/bin/openapitools
curl https://raw.githubusercontent.com/OpenAPITools/openapi-generator/master/bin/utils/openapi-generator-cli.sh > ~/bin/openapitools/openapi-generator-cli
chmod u+x ~/bin/openapitools/openapi-generator-cli
export PATH=$PATH:~/bin/openapitools/
```

You'd want to update your shell file (.bashrc or equivalent) so that it adds `~/bin/openapitools/` to your `PATH` .

NOTE: You might have to install newer version of JDK that we have by default on our laptops. I downloaded one from https://adoptium.net/ and set my JAVA_HOME env var to `/Library/Java/JavaVirtualMachines/temurin-21.jdk/Contents/Home`

## Prepare the OpenAPI spec
If you want to update the client code to cover recent changes in the Retool API, you'd need to update `openAPISpec.json` file first:
- download new spec from e.g. https://api.retool.com/api/v2/spec
- format it so that it's human-readable ("Format Document" command in VSCode would do)
- manually make sure that every `tags` element has only one value. 
  
Why do we have to manually edit `tags`? Otherwise OpenAPI Generator will generate the same request/response structure for every tag value and you'll get compile errors. 
Leave the tag that corresponds to the top-level element in the endpoint path. So, if the tags are `["Users", "User Attributes"]` for `/users/{userId}/user_attributes/{attributeName}`, you should only leave `["Users"]`.
See https://github.com/OpenAPITools/openapi-generator/issues/741 for more details and potential alternatives that we may explore in the future.

NOTE: To make the client work with our API, I had to manually update `openAPISpec.json` in quite a few places. So, I'd recommend manually copying the fragment of the spec that you need into the file instead of trying to replace the file completely.

One of these is for the imprecise conversion of zod discriminated unions (used internally) to openapi - instead of `oneOf` schemas, `anyOf` is more accurate for nested object types.

### Known OpenAPI Spec Corrections

#### Bitbucket Source Control Configuration
The OpenAPI spec incorrectly marks the `type` field as required for Bitbucket configurations (both `AppPassword` and `Token` variants). In practice, the Retool API does not accept this field for Bitbucket configs and returns a 400 error if it's included. The `type` field has been removed from the `required` arrays for all Bitbucket configuration schemas (12 locations across GET/POST/PUT endpoints for both request and response schemas).

#### Permissions OneOf → AnyOf (Fixed)
The permissions API endpoints (`/permissions/listObjects`, `/permissions/grant`, `/permissions/revoke`) return schemas where all variants have identical structure (type, id, access_level) but different enum values for the `type` field (folder, app, resource, resource_configuration). 

**The Problem**: Using `oneOf` causes the OpenAPI Generator to create unmarshaling code that requires exactly one schema to match. Since all variants have the same fields, multiple schemas match, causing "data matches more than one schema in oneOf" errors.

**The Solution**: Changed from `oneOf` to `anyOf` in the OpenAPI spec (lines 16892, 17236, 17570). With `anyOf`, the generator allows multiple matches, which resolves the unmarshaling issue. The spec change includes discriminators on the `type` field, though the generator doesn't fully utilize them for Go - it falls back to trying all variants, which works fine with `anyOf`.

**Additional Fix**: The OpenAPI Generator failed to create separate type files for the grant and revoke endpoint array items (`PermissionsGrantPost200ResponseDataInner` and `PermissionsRevokePost200ResponseDataInner`). Type aliases were manually created to point these to `PermissionsListObjectsPost200ResponseDataInner` since all three endpoints use identical structures.

#### Resource `data_access_enforced`
Retool 4.34 added `data_access_enforced` to the resources API response. The 4.0 spec this SDK was generated from predates it, and the generated models reject unknown fields, so reads failed with `json: unknown field "data_access_enforced"` against any 4.34+ instance.

The property was backported into all 10 inlined copies of the Resource schema (`/resources`, `/resources/{resourceId}`, and the `resource` sub-object on `/resource_configurations`). It is deliberately **not** in the `required` arrays: the API marks it required, but instances older than 4.34 omit it, and the provider has to read both. `data_access_enforced` is listed in `transform_spec.py`'s `OPTIONAL_RESPONSE_FIELDS` so a future regen from a raw 4.34+ spec keeps it optional.

## Generate client library code
Just run `go generate` in this folder. All generated code lives in the `api` folder.
Command line parameters for `openapi-generator` invocation are controlled via `generate.go` file.

### Post-Generation Fixes
The OpenAPI Generator has some bugs that affect the generated Go code. We automatically fix these issues after generation using `fix_generated_code.sh`, which is run automatically by the `go generate` command.

#### Bug 1: Pointer-to-Pointer Marshaling
The generator creates `json.Marshal(&src.Field)` where `Field` is already a pointer type (e.g., `*GitHub`). This causes Go's JSON marshaler to use reflection and expose internal struct field names instead of calling the custom `MarshalJSON` method. The fix changes these to `json.Marshal(src.Field)`.

#### Bug 2: Value Receiver for MarshalJSON
The generator creates `MarshalJSON` methods with pointer receivers (`func (src *Type) MarshalJSON()`), but when these structs are used as value types in parent structs (e.g., `Config SourceControlConfigPutRequestConfig` in `SourceControlConfigPutRequest`), Go won't call the pointer receiver method. The fix changes all `MarshalJSON` methods to use value receivers (`func (src Type) MarshalJSON()`).

#### Strict unmarshaling
Schemas the API declares as strict (zod `.strict()` → `additionalProperties: false`) get a `decoder.DisallowUnknownFields()` call in their generated `UnmarshalJSON`. That makes any response field the spec doesn't know about a hard error, which is the wrong trade for a Terraform provider: a released provider binary has to keep reading instances on Retool versions newer than the spec it was built from. Retool 4.34 adding `data_access_enforced` broke every `retool_resource` read this way, and a failed refresh aborts the whole `terraform plan`.

`fix_generated_code.sh` removes the call. The required-property check above it stays, so genuinely malformed responses are still rejected — the client stops caring about *extra* fields, not *missing* ones.

**oneOf/anyOf variants keep their strictness.** A union's `UnmarshalJSON` tries each variant and counts how many decode cleanly. Because a variant with its own `UnmarshalJSON` bypasses whatever settings the calling `json.Decoder` had, that count comes from the variant's own `DisallowUnknownFields`, *not* from `newStrictDecoder`. Strip it there and several variants match at once, so unions fail with `data matches more than one schema in oneOf`. `GoogleSAML` is the clearest case: its required properties are a superset of both `Google`'s and `SAML`'s, so the required-property check alone can't separate them. The script derives the variant list from the generated code (the types passed to `newStrictDecoder`) rather than hard-coding it, so it keeps up with spec changes.

`decoding_test.go` covers both halves: unknown fields ignored, required fields still enforced, and variants still discriminated.

## Test client library
There's a simple executable in `client` folder that makes an API request to localhost:3000 and prints out the response.
You can run it as follows:
```
RETOOL_ACCESS_TOKEN=<your API token generated on localhost:3000> go run client/main.go
```


## Notes from updating to 2.9.0

LLMs have sped this up a fair bit. With Sonnet 4.5 in cursor I was able to add a copy of the original spec this was based on (2.4.0), point it at the modified spec in this repo, and add the spec we were targeting (2.9.0). The following propmt yielded really good results:
```
@openAPISpecv2.4.0.json was updated to @openAPISpec.json to support terraform client autogeneration as described in @README.md 

Understand those changes, and attempt to update autogeneration to v2.9.0 as described in @openApiSpecv2.9.json 

You can understand what commands to run to build the library, and get more context on how the original file was modified in the README file
```

Following that a cursor agent was able to make remarkable progress on updating the provider code to respect this, including tests.

## Notes from adding AI controls and AI usage endpoints

Added the `/ai_controls/*` paths (users, groups, agents, ai_models, usage_controls GET/POST, admin_org) and the `/usage/ai_credits` and `/usage/ai_tokens/byok` paths to the 4.0 spec, matching the public API v2 contract from retool_development#94787. The paths were copied into `openAPISpec.json` without replacing the rest of the spec, and the SDK was regenerated with OpenAPI Generator 7.6.0 and the stale-file cleanup from AGENTS.md.

- Numeric fields that the provider exposes or sends (thresholds, usage counts, and all-model/specific-model statistics) use `format: double` and IDs use `format: int64` in the spec fragments, so the generated Go models use `float64`/`int64` instead of the generator's default `float32`. This preserves precision for large thresholds and token counts while keeping the JSON contract unchanged.
- No new spec transform was needed. `transform_spec.py` and `fix_generated_code.sh` were left unchanged.
- Unit tests and acceptance replay tests for the new resource and data sources pass.

## Notes from updating to 4.0.0

Updated from 2.12.0 to 4.0.0 (Retool stable 3.334 -> 4.0).

### Spec transformation
The ad-hoc transformation steps (single tag per operation, permissions
`oneOf`->`anyOf`, free-form resource `options` request bodies, and relaxing
response-only required fields `folder_id`, `seat_type`, `default_value`) are now
consolidated into `transform_spec.py`. Regenerate with:
```
python3 transform_spec.py <raw_4.0_spec.json> openAPISpec.json
go generate
```
Notes:
- 4.0 already emits a single tag per operation, so that step is a no-op now.
- 4.0 pluralized several tags (e.g. `Access Request` -> `Access Requests`),
  which renames the generated `api_*.go` files. `--minimal-update` does not
  delete the old files, so stale files must be removed (compare the tree
  against `api/.openapi-generator/FILES`).

### API changes relevant to the provider
- **`GET /users/{userId}`**: response `data` is now a flat object instead of an
  `anyOf` wrapper. `internal/provider/user` updated to read `user.Data` directly.
- **AWS CodeCommit source control config**: `access_key_id`, `secret_access_key`,
  `https_username`, `https_password` are now optional (only `url`/`region`
  required), and `assume_role` / `auth_with_default_credential_provider_chain`
  were added. `NewAWSCodeCommitConfig` now takes only `(url, region)`.
- **Bitbucket source control config**: 4.0 once again *requires* the `type`
  field (`AppPassword`/`Token`) on the Bitbucket config (2.12.0 had to omit it).
  The old "remove Bitbucket `type`" transform was therefore dropped, and
  `NewBitbucketConfigAnyOf` now takes `(type_, username, appPassword)`; the
  provider sends `"AppPassword"`.
- **`folder_id` / `seat_type` / `default_value`**: marked required on responses
  but omitted by not-yet-migrated instances; relaxed to optional in the spec
  (verified against a live 4.0 instance returning 400 / unmarshal errors).
- **Resource `options` request bodies are now free-form objects** (issue #61).
  The provider treats a resource's / resource configuration's `options` as an
  opaque JSON blob, but the spec modeled it as a large `anyOf` union. The
  generated client ambiguously matched "thin" option objects (e.g. bearer-token
  REST API auth) to the wrong union member and silently dropped fields like
  `base_url`. `transform_spec.py` rewrites the `options` *request* schema for
  `/resources` and `/resource_configurations` to `{type: object}` so options
  pass through untouched (`ResourcesPostRequest.Options` is now
  `map[string]interface{}`). Responses are left typed. Splitting the request
  type out caused the response options model to regenerate and hit the
  generator's invalid-field-name bug, so `fix_generated_code.sh` now rewrites
  `map[string]interface{} *map[string]interface{}` -> `AdditionalProperties`
  across every affected file (not just the one hard-coded path).
- New optional fields elsewhere (handled by regen, surfaced separately as
  provider attributes): user `seat_type`, configuration variable
  `default_value`, SSO `oidc_end_session_url`.

### Testing
- Unit tests: passing.
- Acceptance tests: see commit history / test recordings.

## Notes from updating to 2.12.0

Updated from 2.9.0 to 2.12.0 using automated transformation script. Key changes:

### API Changes
- **User data structure**: The `/users/{userId}` endpoint now returns data wrapped in an anyOf structure (`UsersUserIdGet200ResponseDataAnyOf` and `UsersUserIdGet200ResponseDataAnyOf1`). Provider code updated to unwrap this structure.
- **Bitbucket configuration**: The `type` field was incorrectly marked as required in the spec but API rejects it. Fixed by removing from spec entirely.
- **Resource `folder_id` field**: Incorrectly marked as required in response schemas but API doesn't always return it. Fixed by creating `fix_folder_id_response.py` script to remove from required arrays. Field is now optional for backwards/forwards compatibility.

### Generator Fixes
Added automatic fixes in `fix_generated_code.sh` for OpenAPI Generator bugs in version 2.12.0:
- **Invalid field names**: Generator creates invalid Go field names using keywords/types (e.g., `[]string *[]string`, `map[string]interface{} *map[string]interface{}`). Script now automatically renames these to valid identifiers (`ArrayOfString`, `AdditionalProperties`).
- **Pointer-to-pointer marshaling**: Fixed `json.Marshal(&src.Field)` → `json.Marshal(src.Field)` for anyOf types
- Files affected: `model__user_tasks_get_assigned_to_users_parameter.go`, `model__resources_post_request_options.go`

### Spec Transformation Scripts
- **`fix_folder_id_response.py`**: Removes `folder_id` from required arrays in all resource and resource_configuration response schemas
- **`fix_bitbucket_type.py`**: Removed `type` from Bitbucket configuration schemas (deprecated)

### Testing Results
- **Unit tests**: All passing ✓ (100%)
- **Acceptance tests** (replay mode): All passing ✓ (13/13 test suites)
  - ✅ provider, configurationvariable, environments, folder, group, permissions
  - ✅ resourceconfiguration, retoolresource (fixed!)
  - ✅ sourcecontrol, sourcecontrolsettings, space, sso, user

