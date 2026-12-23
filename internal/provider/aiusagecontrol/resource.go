// Package aiusagecontrol provides the AI usage control resource and data source.
package aiusagecontrol

import (
	"context"
	"fmt"
	"net/http"
	"regexp"
	"time"

	"github.com/hashicorp/terraform-plugin-framework-validators/float64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/tryretool/terraform-provider-retool/internal/provider/utils"
	"github.com/tryretool/terraform-provider-retool/internal/sdk/api"
)

const (
	controlTypeNotification = "AI_USAGE_NOTIFICATION"
	controlTypeBlock        = "AI_USAGE_BLOCK"

	subjectTypeEmail                 = "EMAIL"
	subjectTypeGroup                 = "GROUP"
	subjectTypeOrgUserMonthlyDefault = "ORG_USER_MONTHLY_DEFAULT"
	subjectTypeAdminOrgAndSpaces     = "ADMIN_ORG_AND_SPACES"
	subjectTypeRetoolOSAgent         = "RETOOLOS_AGENT"

	targetTypeAICreditsAllModels     = "AI_CREDITS_ALL_MODELS" //nolint:gosec // API enum value, not a credential.
	targetTypeBYOKAllModels          = "BYOK_ALL_MODELS"
	targetTypeAICreditsSpecificModel = "AI_CREDITS_SPECIFIC_MODEL" //nolint:gosec // API enum value, not a credential.
	targetTypeBYOKSpecificModel      = "BYOK_SPECIFIC_MODEL"
)

var uuidRegex = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// Ensure AIUsageControlResource implements the tfsdk.Resource interfaces.
var (
	_ resource.Resource                   = &aiUsageControlResource{}
	_ resource.ResourceWithConfigure      = &aiUsageControlResource{}
	_ resource.ResourceWithImportState    = &aiUsageControlResource{}
	_ resource.ResourceWithValidateConfig = &aiUsageControlResource{}
)

type aiUsageControlResource struct {
	client *api.APIClient
}

// aiUsageControlModel defines the data model for the AI usage control resource and list data source.
type aiUsageControlModel struct {
	ID                     types.String  `tfsdk:"id"`
	ControlType            types.String  `tfsdk:"control_type"`
	SubjectType            types.String  `tfsdk:"subject_type"`
	SubjectEmail           types.String  `tfsdk:"subject_email"`
	SubjectGroupID         types.Int64   `tfsdk:"subject_group_id"`
	SubjectOrgSID          types.String  `tfsdk:"subject_org_sid"`
	SubjectRetoolosAgentID types.String  `tfsdk:"subject_retoolos_agent_id"`
	UsageTargetType        types.String  `tfsdk:"usage_target_type"`
	UsageTarget            types.String  `tfsdk:"usage_target"`
	Threshold              types.Float64 `tfsdk:"threshold"`
	UpdatedAt              types.String  `tfsdk:"updated_at"`
}

// NewResource creates a new AI usage control resource.
func NewResource() resource.Resource {
	return &aiUsageControlResource{}
}

func (r *aiUsageControlResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_ai_usage_control"
}

func (r *aiUsageControlResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "AI usage control resource allows you to create and manage AI spend limits for users, groups, organizations, RetoolOS agents, and specific AI models. Limits can send notifications or block further usage. On delete, the provider removes the limit by saving a null threshold.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the AI usage control.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"control_type": schema.StringAttribute{
				Required:    true,
				Description: "Whether the limit sends a notification or blocks usage. Accepted values: AI_USAGE_NOTIFICATION, AI_USAGE_BLOCK.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.OneOf(controlTypeNotification, controlTypeBlock),
				},
			},
			"subject_type": schema.StringAttribute{
				Required:    true,
				Description: "What the limit applies to. Accepted values: EMAIL, GROUP, ORG_USER_MONTHLY_DEFAULT, ADMIN_ORG_AND_SPACES, RETOOLOS_AGENT.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.OneOf(
						subjectTypeEmail,
						subjectTypeGroup,
						subjectTypeOrgUserMonthlyDefault,
						subjectTypeAdminOrgAndSpaces,
						subjectTypeRetoolOSAgent,
					),
				},
			},
			"subject_email": schema.StringAttribute{
				Optional:    true,
				Description: "The email address of the user the limit applies to. Required when subject_type is EMAIL and must be unset otherwise.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"subject_group_id": schema.Int64Attribute{
				Optional:    true,
				Description: "The ID of the group the limit applies to. Required when subject_type is GROUP and must be unset otherwise.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.RequiresReplace(),
				},
				Validators: []validator.Int64{
					int64validator.AtLeast(1),
				},
			},
			"subject_org_sid": schema.StringAttribute{
				Optional:    true,
				Description: "The ID of the organization the limit applies to. Required when subject_type is ORG_USER_MONTHLY_DEFAULT and must be unset otherwise.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"subject_retoolos_agent_id": schema.StringAttribute{
				Optional:    true,
				Description: "The ID of the RetoolOS agent the limit applies to. Required when subject_type is RETOOLOS_AGENT and must be unset otherwise.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.RegexMatches(uuidRegex, "must be a valid UUID"),
				},
			},
			"usage_target_type": schema.StringAttribute{
				Required:    true,
				Description: "Which AI spend the limit counts. Accepted values: AI_CREDITS_ALL_MODELS, BYOK_ALL_MODELS, AI_CREDITS_SPECIFIC_MODEL, BYOK_SPECIFIC_MODEL. All-model target types are required for EMAIL, GROUP, ORG_USER_MONTHLY_DEFAULT and RETOOLOS_AGENT subjects; specific-model target types are required for ADMIN_ORG_AND_SPACES.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.OneOf(
						targetTypeAICreditsAllModels,
						targetTypeBYOKAllModels,
						targetTypeAICreditsSpecificModel,
						targetTypeBYOKSpecificModel,
					),
				},
			},
			"usage_target": schema.StringAttribute{
				Optional:    true,
				Description: "The encoded model target for per-model limits. Required when subject_type is ADMIN_ORG_AND_SPACES and must be unset otherwise. Use the usage_target value from the retool_ai_models data source.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"threshold": schema.Float64Attribute{
				Required:    true,
				Description: "The limit value in credits or tokens. Must be greater than or equal to 0.",
				Validators: []validator.Float64{
					float64validator.AtLeast(0),
				},
			},
			"updated_at": schema.StringAttribute{
				Computed:    true,
				Description: "When the limit was last updated.",
			},
		},
	}
}

func (r *aiUsageControlResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	providerData, ok := req.ProviderData.(*utils.ProviderData)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *utils.ProviderData, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return
	}
	r.client = providerData.Client
}

func validateUsageControlConfig(config aiUsageControlModel) []string {
	var problems []string
	if config.SubjectType.IsNull() || config.SubjectType.IsUnknown() {
		return problems
	}
	subjectType := config.SubjectType.ValueString()

	checkNotSetString := func(value types.String, name string) {
		if !value.IsNull() && !value.IsUnknown() {
			problems = append(problems, fmt.Sprintf("%s must not be set when subject_type is %s", name, subjectType))
		}
	}
	checkNotSetInt64 := func(value types.Int64, name string) {
		if !value.IsNull() && !value.IsUnknown() {
			problems = append(problems, fmt.Sprintf("%s must not be set when subject_type is %s", name, subjectType))
		}
	}

	switch subjectType {
	case subjectTypeEmail:
		checkNotSetInt64(config.SubjectGroupID, "subject_group_id")
		checkNotSetString(config.SubjectOrgSID, "subject_org_sid")
		checkNotSetString(config.SubjectRetoolosAgentID, "subject_retoolos_agent_id")
		if config.SubjectEmail.IsNull() {
			problems = append(problems, "subject_email is required when subject_type is EMAIL")
		}
	case subjectTypeGroup:
		checkNotSetString(config.SubjectEmail, "subject_email")
		checkNotSetString(config.SubjectOrgSID, "subject_org_sid")
		checkNotSetString(config.SubjectRetoolosAgentID, "subject_retoolos_agent_id")
		if config.SubjectGroupID.IsNull() {
			problems = append(problems, "subject_group_id is required when subject_type is GROUP")
		}
	case subjectTypeOrgUserMonthlyDefault:
		checkNotSetString(config.SubjectEmail, "subject_email")
		checkNotSetInt64(config.SubjectGroupID, "subject_group_id")
		checkNotSetString(config.SubjectRetoolosAgentID, "subject_retoolos_agent_id")
		if config.SubjectOrgSID.IsNull() {
			problems = append(problems, "subject_org_sid is required when subject_type is ORG_USER_MONTHLY_DEFAULT")
		}
	case subjectTypeAdminOrgAndSpaces:
		checkNotSetString(config.SubjectEmail, "subject_email")
		checkNotSetInt64(config.SubjectGroupID, "subject_group_id")
		checkNotSetString(config.SubjectOrgSID, "subject_org_sid")
		checkNotSetString(config.SubjectRetoolosAgentID, "subject_retoolos_agent_id")
		if !config.UsageTargetType.IsNull() && !config.UsageTargetType.IsUnknown() {
			usageTargetType := config.UsageTargetType.ValueString()
			if usageTargetType != targetTypeAICreditsSpecificModel && usageTargetType != targetTypeBYOKSpecificModel {
				problems = append(problems, fmt.Sprintf("usage_target_type must be AI_CREDITS_SPECIFIC_MODEL or BYOK_SPECIFIC_MODEL when subject_type is %s", subjectType))
			}
		}
		if config.UsageTarget.IsNull() {
			problems = append(problems, "usage_target is required when subject_type is ADMIN_ORG_AND_SPACES")
		}
		return problems
	case subjectTypeRetoolOSAgent:
		checkNotSetString(config.SubjectEmail, "subject_email")
		checkNotSetInt64(config.SubjectGroupID, "subject_group_id")
		checkNotSetString(config.SubjectOrgSID, "subject_org_sid")
		if config.SubjectRetoolosAgentID.IsNull() {
			problems = append(problems, "subject_retoolos_agent_id is required when subject_type is RETOOLOS_AGENT")
		}
	default:
		return problems
	}

	if !config.UsageTargetType.IsNull() && !config.UsageTargetType.IsUnknown() {
		usageTargetType := config.UsageTargetType.ValueString()
		if usageTargetType != targetTypeAICreditsAllModels && usageTargetType != targetTypeBYOKAllModels {
			problems = append(problems, fmt.Sprintf("usage_target_type must be AI_CREDITS_ALL_MODELS or BYOK_ALL_MODELS when subject_type is %s", subjectType))
		}
	}
	checkNotSetString(config.UsageTarget, "usage_target")
	return problems
}

// ValidateConfig checks that the subject fields and target fields match the selected subject type.
func (r *aiUsageControlResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var config aiUsageControlModel
	diags := req.Config.Get(ctx, &config)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	for _, problem := range validateUsageControlConfig(config) {
		resp.Diagnostics.AddError("Invalid AI usage control configuration", problem)
	}
}

// usageControlRequestFromModel builds a single control payload for the save endpoint.
// A nil usageControlID is omitted, and a nil threshold sends null to remove the limit.
func usageControlRequestFromModel(model aiUsageControlModel, usageControlID *string, threshold *float64) (api.AiControlsUsageControlsPostRequestControlsInner, error) {
	controlType := model.ControlType.ValueString()
	subjectType := model.SubjectType.ValueString()
	usageTargetType := model.UsageTargetType.ValueString()
	thresholdValue := api.NewNullableFloat64(threshold)

	var control api.AiControlsUsageControlsPostRequestControlsInner
	switch subjectType {
	case subjectTypeEmail:
		field := &api.AiControlsUsageControlsPostRequestControlsInnerOneOf{
			ControlType:     controlType,
			SubjectType:     subjectType,
			SubjectEmail:    model.SubjectEmail.ValueString(),
			UsageTargetType: usageTargetType,
			Threshold:       *thresholdValue,
		}
		if usageControlID != nil {
			field.UsageControlId = *api.NewNullableString(usageControlID)
		}
		control = api.AiControlsUsageControlsPostRequestControlsInnerOneOfAsAiControlsUsageControlsPostRequestControlsInner(field)
	case subjectTypeGroup:
		field := &api.AiControlsUsageControlsPostRequestControlsInnerOneOf1{
			ControlType:     controlType,
			SubjectType:     subjectType,
			SubjectGroupId:  model.SubjectGroupID.ValueInt64(),
			UsageTargetType: usageTargetType,
			Threshold:       *thresholdValue,
		}
		if usageControlID != nil {
			field.UsageControlId = *api.NewNullableString(usageControlID)
		}
		control = api.AiControlsUsageControlsPostRequestControlsInnerOneOf1AsAiControlsUsageControlsPostRequestControlsInner(field)
	case subjectTypeOrgUserMonthlyDefault:
		field := &api.AiControlsUsageControlsPostRequestControlsInnerOneOf2{
			ControlType:     controlType,
			SubjectType:     subjectType,
			SubjectOrgSid:   model.SubjectOrgSID.ValueString(),
			UsageTargetType: usageTargetType,
			Threshold:       *thresholdValue,
		}
		if usageControlID != nil {
			field.UsageControlId = *api.NewNullableString(usageControlID)
		}
		control = api.AiControlsUsageControlsPostRequestControlsInnerOneOf2AsAiControlsUsageControlsPostRequestControlsInner(field)
	case subjectTypeAdminOrgAndSpaces:
		field := &api.AiControlsUsageControlsPostRequestControlsInnerOneOf3{
			ControlType:     controlType,
			SubjectType:     subjectType,
			UsageTargetType: usageTargetType,
			UsageTarget:     model.UsageTarget.ValueString(),
			Threshold:       *thresholdValue,
		}
		if usageControlID != nil {
			field.UsageControlId = *api.NewNullableString(usageControlID)
		}
		control = api.AiControlsUsageControlsPostRequestControlsInnerOneOf3AsAiControlsUsageControlsPostRequestControlsInner(field)
	case subjectTypeRetoolOSAgent:
		field := &api.AiControlsUsageControlsPostRequestControlsInnerOneOf4{
			ControlType:            controlType,
			SubjectType:            subjectType,
			SubjectRetoolosAgentId: model.SubjectRetoolosAgentID.ValueString(),
			UsageTargetType:        usageTargetType,
			Threshold:              *thresholdValue,
		}
		if usageControlID != nil {
			field.UsageControlId = *api.NewNullableString(usageControlID)
		}
		control = api.AiControlsUsageControlsPostRequestControlsInnerOneOf4AsAiControlsUsageControlsPostRequestControlsInner(field)
	default:
		return control, fmt.Errorf("unsupported subject_type %q", subjectType)
	}

	return control, nil
}

func saveUsageControl(ctx context.Context, client *api.APIClient, model aiUsageControlModel, usageControlID *string, threshold *float64) ([]api.AiControlsUsageControlsPost200ResponseDataInner, *http.Response, error) {
	control, err := usageControlRequestFromModel(model, usageControlID, threshold)
	if err != nil {
		return nil, nil, err
	}
	request := api.NewAiControlsUsageControlsPostRequest([]api.AiControlsUsageControlsPostRequestControlsInner{control})
	response, httpResponse, err := client.AIControlsAPI.AiControlsUsageControlsPost(ctx).AiControlsUsageControlsPostRequest(*request).Execute()
	if err != nil {
		return nil, httpResponse, err
	}
	return response.Data, httpResponse, nil
}

func listAllUsageControls(ctx context.Context, client *api.APIClient) ([]api.AiControlsUsageControlsGet200ResponseDataInner, *http.Response, error) {
	const pageLimit int32 = 100
	var controls []api.AiControlsUsageControlsGet200ResponseDataInner
	nextToken := ""
	seenTokens := make(map[string]struct{})
	var lastResponse *http.Response

	for {
		request := client.AIControlsAPI.AiControlsUsageControlsGet(ctx).Limit(pageLimit)
		if nextToken != "" {
			request = request.NextToken(nextToken)
		}
		response, httpResponse, err := request.Execute()
		lastResponse = httpResponse
		if err != nil {
			return nil, httpResponse, err
		}
		controls = append(controls, response.Data...)

		if !response.HasMore {
			return controls, lastResponse, nil
		}
		next := response.NextToken.Get()
		if next == nil || *next == "" {
			return nil, httpResponse, fmt.Errorf("API reported more usage controls but did not return a next_token")
		}
		if _, seen := seenTokens[*next]; seen {
			return nil, httpResponse, fmt.Errorf("pagination returned repeated next_token")
		}
		seenTokens[*next] = struct{}{}
		nextToken = *next
	}
}

func findUsageControlByID(ctx context.Context, client *api.APIClient, id string) (*api.AiControlsUsageControlsGet200ResponseDataInner, *http.Response, error) {
	controls, httpResponse, err := listAllUsageControls(ctx, client)
	if err != nil {
		return nil, httpResponse, err
	}
	for i := range controls {
		if controls[i].Id == id {
			return &controls[i], httpResponse, nil
		}
	}
	return nil, httpResponse, nil
}

func nullableStringValue(value api.NullableString) types.String {
	if pointer := value.Get(); pointer != nil {
		return types.StringValue(*pointer)
	}
	return types.StringNull()
}

func nullableInt64Value(value api.NullableInt64) types.Int64 {
	if pointer := value.Get(); pointer != nil {
		return types.Int64Value(*pointer)
	}
	return types.Int64Null()
}

func usageControlModelFromRecord(record *api.AiControlsUsageControlsGet200ResponseDataInner) aiUsageControlModel {
	// The API stores the admin organization SID on per-model controls, but the
	// control is configured without subject_org_sid, so keep that field unset.
	subjectOrgSID := nullableStringValue(record.SubjectOrgSid)
	if record.SubjectType == subjectTypeAdminOrgAndSpaces {
		subjectOrgSID = types.StringNull()
	}
	return aiUsageControlModel{
		ID:                     types.StringValue(record.Id),
		ControlType:            types.StringValue(record.ControlType),
		SubjectType:            types.StringValue(record.SubjectType),
		SubjectEmail:           nullableStringValue(record.SubjectEmail),
		SubjectGroupID:         nullableInt64Value(record.SubjectGroupId),
		SubjectOrgSID:          subjectOrgSID,
		SubjectRetoolosAgentID: nullableStringValue(record.SubjectRetoolosAgentId),
		UsageTargetType:        types.StringValue(record.UsageTargetType),
		UsageTarget:            nullableStringValue(record.UsageTarget),
		Threshold:              types.Float64Value(record.Threshold),
		UpdatedAt:              types.StringValue(record.UpdatedAt.Format(time.RFC3339Nano)),
	}
}

// usageControlListModelFromRecord maps a control for the list data source, which exposes every API field.
func usageControlListModelFromRecord(record *api.AiControlsUsageControlsGet200ResponseDataInner) aiUsageControlModel {
	model := usageControlModelFromRecord(record)
	model.SubjectOrgSID = nullableStringValue(record.SubjectOrgSid)
	return model
}

func (r *aiUsageControlResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan aiUsageControlModel
	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Info(ctx, "Creating AI usage control", map[string]any{
		"control_type":      plan.ControlType.ValueString(),
		"subject_type":      plan.SubjectType.ValueString(),
		"usage_target_type": plan.UsageTargetType.ValueString(),
	})

	saved, httpResponse, err := saveUsageControl(ctx, r.client, plan, nil, plan.Threshold.ValueFloat64Pointer())
	if err != nil {
		resp.Diagnostics.AddError(
			"Error creating AI usage control",
			"Could not create AI usage control, unexpected error: "+err.Error(),
		)
		tflog.Error(ctx, "Error creating AI usage control", utils.AddHTTPStatusCode(map[string]any{"error": err.Error()}, httpResponse))
		return
	}
	if len(saved) != 1 {
		resp.Diagnostics.AddError(
			"Error creating AI usage control",
			fmt.Sprintf("Expected one saved usage control in the response, got %d", len(saved)),
		)
		return
	}
	usageControlID := saved[0].UsageControlId.Get()
	if usageControlID == nil || *usageControlID == "" {
		resp.Diagnostics.AddError(
			"Error creating AI usage control",
			"The API response did not include a usage_control_id",
		)
		return
	}

	record, httpResponse, err := findUsageControlByID(ctx, r.client, *usageControlID)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error reading created AI usage control",
			"Could not read AI usage control with id "+*usageControlID+", unexpected error: "+err.Error(),
		)
		tflog.Error(ctx, "Error reading created AI usage control", utils.AddHTTPStatusCode(map[string]any{"error": err.Error(), "id": *usageControlID}, httpResponse))
		return
	}
	if record == nil {
		resp.Diagnostics.AddError(
			"Error reading created AI usage control",
			"Created AI usage control with id "+*usageControlID+" was not found",
		)
		return
	}

	plan = usageControlModelFromRecord(record)
	diags = resp.State.Set(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	tflog.Info(ctx, "AI usage control created", map[string]any{"id": plan.ID.ValueString()})
}

func (r *aiUsageControlResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state aiUsageControlModel
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	usageControlID := state.ID.ValueString()
	tflog.Info(ctx, "Reading AI usage control", map[string]any{"id": usageControlID})
	record, httpResponse, err := findUsageControlByID(ctx, r.client, usageControlID)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error reading AI usage control",
			"Could not read AI usage control with id "+usageControlID+", unexpected error: "+err.Error(),
		)
		tflog.Error(ctx, "Error reading AI usage control", utils.AddHTTPStatusCode(map[string]any{"error": err.Error(), "id": usageControlID}, httpResponse))
		return
	}
	if record == nil {
		tflog.Info(ctx, "AI usage control not found", map[string]any{"id": usageControlID})
		resp.State.RemoveResource(ctx)
		return
	}

	state = usageControlModelFromRecord(record)
	diags = resp.State.Set(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	tflog.Info(ctx, "AI usage control read", map[string]any{"id": usageControlID})
}

func (r *aiUsageControlResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var state aiUsageControlModel
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	var plan aiUsageControlModel
	diags = req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	usageControlID := state.ID.ValueString()
	tflog.Info(ctx, "Updating AI usage control", map[string]any{"id": usageControlID, "threshold": plan.Threshold.ValueFloat64()})

	saved, httpResponse, err := saveUsageControl(ctx, r.client, plan, &usageControlID, plan.Threshold.ValueFloat64Pointer())
	if err != nil {
		resp.Diagnostics.AddError(
			"Error updating AI usage control",
			"Could not update AI usage control with id "+usageControlID+", unexpected error: "+err.Error(),
		)
		tflog.Error(ctx, "Error updating AI usage control", utils.AddHTTPStatusCode(map[string]any{"error": err.Error(), "id": usageControlID}, httpResponse))
		return
	}
	if len(saved) != 1 {
		resp.Diagnostics.AddError(
			"Error updating AI usage control",
			fmt.Sprintf("Expected one saved usage control in the response, got %d", len(saved)),
		)
		return
	}
	if savedID := saved[0].UsageControlId.Get(); savedID == nil || *savedID == "" {
		resp.Diagnostics.AddError(
			"Error updating AI usage control",
			"The API response did not include a usage_control_id",
		)
		return
	}

	record, httpResponse, err := findUsageControlByID(ctx, r.client, usageControlID)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error reading updated AI usage control",
			"Could not read AI usage control with id "+usageControlID+", unexpected error: "+err.Error(),
		)
		tflog.Error(ctx, "Error reading updated AI usage control", utils.AddHTTPStatusCode(map[string]any{"error": err.Error(), "id": usageControlID}, httpResponse))
		return
	}
	if record == nil {
		resp.Diagnostics.AddError(
			"Error reading updated AI usage control",
			"Updated AI usage control with id "+usageControlID+" was not found",
		)
		return
	}

	plan = usageControlModelFromRecord(record)
	diags = resp.State.Set(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	tflog.Info(ctx, "AI usage control updated", map[string]any{"id": usageControlID})
}

func (r *aiUsageControlResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state aiUsageControlModel
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	usageControlID := state.ID.ValueString()
	tflog.Info(ctx, "Deleting AI usage control", map[string]any{"id": usageControlID})
	_, httpResponse, err := saveUsageControl(ctx, r.client, state, &usageControlID, nil)
	if err != nil {
		if httpResponse != nil && httpResponse.StatusCode == http.StatusNotFound {
			tflog.Info(ctx, "AI usage control already deleted", map[string]any{"id": usageControlID})
			return
		}
		resp.Diagnostics.AddError(
			"Error deleting AI usage control",
			"Could not delete AI usage control with id "+usageControlID+", unexpected error: "+err.Error(),
		)
		tflog.Error(ctx, "Error deleting AI usage control", utils.AddHTTPStatusCode(map[string]any{"error": err.Error(), "id": usageControlID}, httpResponse))
		return
	}
	tflog.Info(ctx, "AI usage control deleted", map[string]any{"id": usageControlID})
}

// ImportState allows importing an AI usage control by its usage_control_id.
func (r *aiUsageControlResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
