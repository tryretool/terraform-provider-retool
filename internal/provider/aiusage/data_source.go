// Package aiusage provides the AI usage history data source.
package aiusage

import (
	"context"
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/tryretool/terraform-provider-retool/internal/provider/utils"
	"github.com/tryretool/terraform-provider-retool/internal/sdk/api"
)

var dateRegex = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

// NewDataSource creates a new data source for AI usage history.
func NewDataSource() datasource.DataSource {
	return &aiUsageDataSource{}
}

// Ensure the implementation satisfies the expected interfaces.
var (
	_ datasource.DataSource              = &aiUsageDataSource{}
	_ datasource.DataSourceWithConfigure = &aiUsageDataSource{}
)

type aiUsageDataSource struct {
	client *api.APIClient
}

type aiUsageDataSourceModel struct {
	StartDate  types.String          `tfsdk:"start_date"`
	EndDate    types.String          `tfsdk:"end_date"`
	OrgIDs     types.List            `tfsdk:"org_ids"`
	AICredits  []aiCreditUsageModel  `tfsdk:"ai_credits"`
	BYOKTokens []byokTokenUsageModel `tfsdk:"byok_tokens"`
}

type aiCreditUsageModel struct {
	Day                       types.String  `tfsdk:"day"`
	OrgID                     types.String  `tfsdk:"org_id"`
	SurfaceArea               types.String  `tfsdk:"surface_area"`
	Model                     types.String  `tfsdk:"model"`
	ProviderName              types.String  `tfsdk:"provider_name"`
	UserID                    types.String  `tfsdk:"user_id"`
	UserEmail                 types.String  `tfsdk:"user_email"`
	AppID                     types.String  `tfsdk:"app_id"`
	AppName                   types.String  `tfsdk:"app_name"`
	Credits                   types.Float64 `tfsdk:"credits"`
	CreditsPoolSource         types.String  `tfsdk:"credits_pool_source"`
	AdditionalAICreditsPoolID types.String  `tfsdk:"additional_ai_credits_pool_id"`
}

type byokTokenUsageModel struct {
	Day                 types.String  `tfsdk:"day"`
	OrgID               types.String  `tfsdk:"org_id"`
	SurfaceArea         types.String  `tfsdk:"surface_area"`
	Model               types.String  `tfsdk:"model"`
	ProviderName        types.String  `tfsdk:"provider_name"`
	InputTokens         types.Float64 `tfsdk:"input_tokens"`
	OutputTokens        types.Float64 `tfsdk:"output_tokens"`
	CacheReadTokens     types.Float64 `tfsdk:"cache_read_tokens"`
	CacheWriteTokens    types.Float64 `tfsdk:"cache_write_tokens"`
	UserID              types.String  `tfsdk:"user_id"`
	UserEmail           types.String  `tfsdk:"user_email"`
	AppID               types.String  `tfsdk:"app_id"`
	AppName             types.String  `tfsdk:"app_name"`
	ResourceID          types.Int64   `tfsdk:"resource_id"`
	ResourceDisplayName types.String  `tfsdk:"resource_display_name"`
}

func (d *aiUsageDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	providerData, ok := req.ProviderData.(*utils.ProviderData)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Expected *utils.ProviderData, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return
	}

	d.client = providerData.Client
}

func (d *aiUsageDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_ai_usage"
}

func (d *aiUsageDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "AI usage data source allows you to retrieve historical AI credit usage and BYOK AI token usage for your organizations. The API token must have exactly one usage scope.",
		Attributes: map[string]schema.Attribute{
			"start_date": schema.StringAttribute{
				Required:    true,
				Description: "The start date of the date range in YYYY-MM-DD format.",
				Validators: []validator.String{
					stringvalidator.RegexMatches(dateRegex, "must be in YYYY-MM-DD format"),
				},
			},
			"end_date": schema.StringAttribute{
				Optional:    true,
				Description: "The end date of the date range in YYYY-MM-DD format. If not specified, then minimum(start_date + 30 days, today - 1) is used.",
				Validators: []validator.String{
					stringvalidator.RegexMatches(dateRegex, "must be in YYYY-MM-DD format"),
				},
			},
			"org_ids": schema.ListAttribute{
				Optional:    true,
				Description: "A list of organization IDs to retrieve usage data for. If omitted, usage for all organizations the API token can access is returned.",
				ElementType: types.StringType,
			},
			"ai_credits": schema.ListNestedAttribute{
				Computed:    true,
				Description: "A list of AI credit usage rows.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"day": schema.StringAttribute{
							Computed:    true,
							Description: "The day the usage occurred, in YYYY-MM-DD format (UTC).",
						},
						"org_id": schema.StringAttribute{
							Computed:    true,
							Description: "The ID of the root organization the usage is attributed to.",
						},
						"surface_area": schema.StringAttribute{
							Computed:    true,
							Description: "The Retool surface area that originated the AI usage, as a human-readable label. Surfaces without a label are reported as \"Others\".",
						},
						"model": schema.StringAttribute{
							Computed:    true,
							Description: "The name of the AI model that was used.",
						},
						"provider_name": schema.StringAttribute{
							Computed:    true,
							Description: "The name of the AI provider that served the model.",
						},
						"user_id": schema.StringAttribute{
							Computed:    true,
							Description: "The ID of the user the usage is attributed to.",
						},
						"user_email": schema.StringAttribute{
							Computed:    true,
							Description: "The email of the user the usage is attributed to.",
						},
						"app_id": schema.StringAttribute{
							Computed:    true,
							Description: "The page UUID of the app this row is attributed to. Set only when every usage record in the row belongs to the same app; otherwise null.",
						},
						"app_name": schema.StringAttribute{
							Computed:    true,
							Description: "The current name of the app this row is attributed to. Null when the row has no single app attribution or the app was deleted.",
						},
						"credits": schema.Float64Attribute{
							Computed:    true,
							Description: "The number of AI credits consumed on the given day.",
						},
						"credits_pool_source": schema.StringAttribute{
							Computed:    true,
							Description: "The credit pool from which the credits were deducted. Values: org_pool, builder_pool, additional_ai_credits_pool.",
						},
						"additional_ai_credits_pool_id": schema.StringAttribute{
							Computed:    true,
							Description: "The ID of the additional AI credits pack. Non-null only when credits_pool_source is additional_ai_credits_pool.",
						},
					},
				},
			},
			"byok_tokens": schema.ListNestedAttribute{
				Computed:    true,
				Description: "A list of BYOK AI token usage rows.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"day": schema.StringAttribute{
							Computed:    true,
							Description: "The day the usage occurred, in YYYY-MM-DD format (UTC).",
						},
						"org_id": schema.StringAttribute{
							Computed:    true,
							Description: "The ID of the organization the usage is attributed to.",
						},
						"surface_area": schema.StringAttribute{
							Computed:    true,
							Description: "The Retool surface area that originated the AI usage, as a human-readable label. Surfaces without a label are reported as \"Others\".",
						},
						"model": schema.StringAttribute{
							Computed:    true,
							Description: "The name of the AI model that was used.",
						},
						"provider_name": schema.StringAttribute{
							Computed:    true,
							Description: "The name of the AI provider that served the model.",
						},
						"input_tokens": schema.Float64Attribute{
							Computed:    true,
							Description: "The number of input tokens consumed on the given day.",
						},
						"output_tokens": schema.Float64Attribute{
							Computed:    true,
							Description: "The number of output tokens produced on the given day.",
						},
						"cache_read_tokens": schema.Float64Attribute{
							Computed:    true,
							Description: "The number of tokens read from the provider prompt cache on the given day.",
						},
						"cache_write_tokens": schema.Float64Attribute{
							Computed:    true,
							Description: "The number of tokens written to the provider prompt cache on the given day.",
						},
						"user_id": schema.StringAttribute{
							Computed:    true,
							Description: "The ID of the user the usage is attributed to.",
						},
						"user_email": schema.StringAttribute{
							Computed:    true,
							Description: "The email of the user the usage is attributed to.",
						},
						"app_id": schema.StringAttribute{
							Computed:    true,
							Description: "The page UUID of the app this row is attributed to. Set only when every usage record in the row belongs to the same app; otherwise null.",
						},
						"app_name": schema.StringAttribute{
							Computed:    true,
							Description: "The current name of the app this row is attributed to. Null when the row has no single app attribution or the app was deleted.",
						},
						"resource_id": schema.Int64Attribute{
							Computed:    true,
							Description: "The ID of the AI resource used to serve the request.",
						},
						"resource_display_name": schema.StringAttribute{
							Computed:    true,
							Description: "The display name of the AI resource used to serve the request.",
						},
					},
				},
			},
		},
	}
}

func fetchAllAICredits(ctx context.Context, client *api.APIClient, startDate, endDate, orgIDs string) ([]api.UsageAiCreditsGet200ResponseDataInner, *http.Response, error) {
	const pageLimit int32 = 100
	var rows []api.UsageAiCreditsGet200ResponseDataInner
	nextToken := ""
	seenTokens := make(map[string]struct{})
	var lastResponse *http.Response

	for {
		request := client.UsageAPI.UsageAiCreditsGet(ctx).StartDate(startDate).Limit(pageLimit)
		if endDate != "" {
			request = request.EndDate(endDate)
		}
		if orgIDs != "" {
			request = request.OrgIds(orgIDs)
		}
		if nextToken != "" {
			request = request.NextToken(nextToken)
		}
		response, httpResponse, err := request.Execute()
		lastResponse = httpResponse
		if err != nil {
			return nil, httpResponse, err
		}
		rows = append(rows, response.Data...)

		if !response.HasMore {
			return rows, lastResponse, nil
		}
		next := response.NextToken.Get()
		if next == nil || *next == "" {
			return nil, httpResponse, fmt.Errorf("API reported more AI credit rows but did not return a next_token")
		}
		if _, seen := seenTokens[*next]; seen {
			return nil, httpResponse, fmt.Errorf("pagination returned repeated next_token")
		}
		seenTokens[*next] = struct{}{}
		nextToken = *next
	}
}

func fetchAllBYOKTokens(ctx context.Context, client *api.APIClient, startDate, endDate, orgIDs string) ([]api.UsageAiTokensByokGet200ResponseDataInner, *http.Response, error) {
	const pageLimit int32 = 100
	var rows []api.UsageAiTokensByokGet200ResponseDataInner
	nextToken := ""
	seenTokens := make(map[string]struct{})
	var lastResponse *http.Response

	for {
		request := client.UsageAPI.UsageAiTokensByokGet(ctx).StartDate(startDate).Limit(pageLimit)
		if endDate != "" {
			request = request.EndDate(endDate)
		}
		if orgIDs != "" {
			request = request.OrgIds(orgIDs)
		}
		if nextToken != "" {
			request = request.NextToken(nextToken)
		}
		response, httpResponse, err := request.Execute()
		lastResponse = httpResponse
		if err != nil {
			return nil, httpResponse, err
		}
		rows = append(rows, response.Data...)

		if !response.HasMore {
			return rows, lastResponse, nil
		}
		next := response.NextToken.Get()
		if next == nil || *next == "" {
			return nil, httpResponse, fmt.Errorf("API reported more BYOK token rows but did not return a next_token")
		}
		if _, seen := seenTokens[*next]; seen {
			return nil, httpResponse, fmt.Errorf("pagination returned repeated next_token")
		}
		seenTokens[*next] = struct{}{}
		nextToken = *next
	}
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

func (d *aiUsageDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config aiUsageDataSourceModel
	diags := req.Config.Get(ctx, &config)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	startDate := config.StartDate.ValueString()
	endDate := ""
	if !config.EndDate.IsNull() && !config.EndDate.IsUnknown() {
		endDate = config.EndDate.ValueString()
	}
	orgIDs := ""
	if !config.OrgIDs.IsNull() && !config.OrgIDs.IsUnknown() {
		orgIDList := utils.GetStringListValue(ctx, config.OrgIDs, &resp.Diagnostics)
		if resp.Diagnostics.HasError() {
			return
		}
		orgIDs = strings.Join(orgIDList, ",")
	}

	tflog.Info(ctx, "Reading AI usage via Retool API", map[string]any{"start_date": startDate, "end_date": endDate})
	creditRows, httpResponse, err := fetchAllAICredits(ctx, d.client, startDate, endDate, orgIDs)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to Read AI Credit Usage via Retool API",
			err.Error(),
		)
		tflog.Error(ctx, "Error reading AI credit usage", utils.AddHTTPStatusCode(map[string]any{"error": err.Error()}, httpResponse))
		return
	}
	byokRows, httpResponse, err := fetchAllBYOKTokens(ctx, d.client, startDate, endDate, orgIDs)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to Read BYOK AI Token Usage via Retool API",
			err.Error(),
		)
		tflog.Error(ctx, "Error reading BYOK AI token usage", utils.AddHTTPStatusCode(map[string]any{"error": err.Error()}, httpResponse))
		return
	}
	tflog.Info(ctx, "Read AI usage via Retool API", map[string]any{
		"num_ai_credits": len(creditRows),
		"num_byok_rows":  len(byokRows),
	})

	state := aiUsageDataSourceModel{
		StartDate:  config.StartDate,
		EndDate:    config.EndDate,
		OrgIDs:     config.OrgIDs,
		AICredits:  make([]aiCreditUsageModel, 0, len(creditRows)),
		BYOKTokens: make([]byokTokenUsageModel, 0, len(byokRows)),
	}
	for _, row := range creditRows {
		state.AICredits = append(state.AICredits, aiCreditUsageModel{
			Day:                       types.StringValue(row.Day),
			OrgID:                     types.StringValue(row.OrgId),
			SurfaceArea:               types.StringValue(row.SurfaceArea),
			Model:                     types.StringValue(row.Model),
			ProviderName:              types.StringValue(row.ProviderName),
			UserID:                    nullableStringValue(row.UserId),
			UserEmail:                 nullableStringValue(row.UserEmail),
			AppID:                     nullableStringValue(row.AppId),
			AppName:                   nullableStringValue(row.AppName),
			Credits:                   types.Float64Value(row.Credits),
			CreditsPoolSource:         types.StringValue(row.CreditsPoolSource),
			AdditionalAICreditsPoolID: nullableStringValue(row.AdditionalAiCreditsPoolId),
		})
	}
	for _, row := range byokRows {
		state.BYOKTokens = append(state.BYOKTokens, byokTokenUsageModel{
			Day:                 types.StringValue(row.Day),
			OrgID:               types.StringValue(row.OrgId),
			SurfaceArea:         types.StringValue(row.SurfaceArea),
			Model:               types.StringValue(row.Model),
			ProviderName:        types.StringValue(row.ProviderName),
			InputTokens:         types.Float64Value(row.InputTokens),
			OutputTokens:        types.Float64Value(row.OutputTokens),
			CacheReadTokens:     types.Float64Value(row.CacheReadTokens),
			CacheWriteTokens:    types.Float64Value(row.CacheWriteTokens),
			UserID:              nullableStringValue(row.UserId),
			UserEmail:           nullableStringValue(row.UserEmail),
			AppID:               nullableStringValue(row.AppId),
			AppName:             nullableStringValue(row.AppName),
			ResourceID:          nullableInt64Value(row.ResourceId),
			ResourceDisplayName: nullableStringValue(row.ResourceDisplayName),
		})
	}

	diags = resp.State.Set(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
}
