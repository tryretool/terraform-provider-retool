// Package aimodels provides the AI models data source.
package aimodels

import (
	"context"
	"fmt"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/tryretool/terraform-provider-retool/internal/provider/utils"
	"github.com/tryretool/terraform-provider-retool/internal/sdk/api"
)

// NewDataSource creates a new data source for AI models.
func NewDataSource() datasource.DataSource {
	return &aiModelsDataSource{}
}

// Ensure the implementation satisfies the expected interfaces.
var (
	_ datasource.DataSource              = &aiModelsDataSource{}
	_ datasource.DataSourceWithConfigure = &aiModelsDataSource{}
)

type aiModelsDataSource struct {
	client *api.APIClient
}

type aiModelsDataSourceModel struct {
	Models []aiModelModel `tfsdk:"models"`
}

type aiModelModel struct {
	ProviderName          types.String  `tfsdk:"provider_name"`
	Model                 types.String  `tfsdk:"model"`
	UsageTarget           types.String  `tfsdk:"usage_target"`
	AllowedForManagedKeys types.Bool    `tfsdk:"allowed_for_managed_keys"`
	SharedAICreditsUsage  types.Float64 `tfsdk:"shared_ai_credits_usage"`
	BYOKTokenUsage        types.Float64 `tfsdk:"byok_token_usage"`
}

func (d *aiModelsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *aiModelsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_ai_models"
}

func (d *aiModelsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "AI models data source allows you to retrieve the AI models that usage limits can apply to, with their current-cycle usage and encoded usage targets.",
		Attributes: map[string]schema.Attribute{
			"models": schema.ListNestedAttribute{
				Computed:    true,
				Description: "A list of AI models that usage limits can apply to.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"provider_name": schema.StringAttribute{
							Computed:    true,
							Description: "The AI provider, such as openAI or anthropic.",
						},
						"model": schema.StringAttribute{
							Computed:    true,
							Description: "The model name.",
						},
						"usage_target": schema.StringAttribute{
							Computed:    true,
							Description: "The encoded usage target to pass as usage_target when creating a per-model limit.",
						},
						"allowed_for_managed_keys": schema.BoolAttribute{
							Computed:    true,
							Description: "Whether the model can be used through Retool-managed keys.",
						},
						"shared_ai_credits_usage": schema.Float64Attribute{
							Computed:    true,
							Description: "AI credits this model consumed through Retool-managed keys in the current cycle.",
						},
						"byok_token_usage": schema.Float64Attribute{
							Computed:    true,
							Description: "Tokens this model consumed through customer-managed keys in the current cycle.",
						},
					},
				},
			},
		},
	}
}

func listAllAIModels(ctx context.Context, client *api.APIClient) ([]api.AiControlsAiModelsGet200ResponseDataInner, *http.Response, error) {
	const pageLimit int32 = 100
	var models []api.AiControlsAiModelsGet200ResponseDataInner
	nextToken := ""
	seenTokens := make(map[string]struct{})
	var lastResponse *http.Response

	for {
		request := client.AIControlsAPI.AiControlsAiModelsGet(ctx).Limit(pageLimit)
		if nextToken != "" {
			request = request.NextToken(nextToken)
		}
		response, httpResponse, err := request.Execute()
		lastResponse = httpResponse
		if err != nil {
			return nil, httpResponse, err
		}
		models = append(models, response.Data...)

		if !response.HasMore {
			return models, lastResponse, nil
		}
		next := response.NextToken.Get()
		if next == nil || *next == "" {
			return nil, httpResponse, fmt.Errorf("API reported more AI models but did not return a next_token")
		}
		if _, seen := seenTokens[*next]; seen {
			return nil, httpResponse, fmt.Errorf("pagination returned repeated next_token")
		}
		seenTokens[*next] = struct{}{}
		nextToken = *next
	}
}

func (d *aiModelsDataSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	models, httpResponse, err := listAllAIModels(ctx, d.client)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to Read AI Models via Retool API",
			err.Error(),
		)
		tflog.Error(ctx, "Error reading AI models", utils.AddHTTPStatusCode(map[string]any{"error": err.Error()}, httpResponse))
		return
	}
	tflog.Info(ctx, "Read AI models via Retool API", map[string]any{"num_models": len(models)})

	state := aiModelsDataSourceModel{
		Models: make([]aiModelModel, 0, len(models)),
	}
	for _, model := range models {
		state.Models = append(state.Models, aiModelModel{
			ProviderName:          types.StringValue(model.ProviderName),
			Model:                 types.StringValue(model.Model),
			UsageTarget:           types.StringValue(model.UsageTarget),
			AllowedForManagedKeys: types.BoolValue(model.AllowedForManagedKeys),
			SharedAICreditsUsage:  types.Float64Value(model.SharedAiCreditsUsage),
			BYOKTokenUsage:        types.Float64Value(model.ByokTokenUsage),
		})
	}

	diags := resp.State.Set(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
}
