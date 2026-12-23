package aiusagecontrol

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/tryretool/terraform-provider-retool/internal/provider/utils"
	"github.com/tryretool/terraform-provider-retool/internal/sdk/api"
)

// NewDataSource creates a new data source for AI usage controls.
func NewDataSource() datasource.DataSource {
	return &usageControlsDataSource{}
}

// Ensure the implementation satisfies the expected interfaces.
var (
	_ datasource.DataSource              = &usageControlsDataSource{}
	_ datasource.DataSourceWithConfigure = &usageControlsDataSource{}
)

type usageControlsDataSource struct {
	client *api.APIClient
}

type usageControlsDataSourceModel struct {
	UsageControls []aiUsageControlModel `tfsdk:"usage_controls"`
}

func (d *usageControlsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *usageControlsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_ai_usage_controls"
}

func (d *usageControlsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "AI usage controls data source allows you to retrieve the AI spend limits configured on the admin organization.",
		Attributes: map[string]schema.Attribute{
			"usage_controls": schema.ListNestedAttribute{
				Computed:    true,
				Description: "A list of AI usage controls, newest first.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							Computed:    true,
							Description: "The ID of the AI usage control.",
						},
						"control_type": schema.StringAttribute{
							Computed:    true,
							Description: "Whether the limit sends a notification or blocks usage. Values: AI_USAGE_NOTIFICATION, AI_USAGE_BLOCK.",
						},
						"subject_type": schema.StringAttribute{
							Computed:    true,
							Description: "What the limit applies to. Values: EMAIL, GROUP, ORG_USER_MONTHLY_DEFAULT, ADMIN_ORG_AND_SPACES, RETOOLOS_AGENT.",
						},
						"subject_email": schema.StringAttribute{
							Computed:    true,
							Description: "The email address of the user the limit applies to.",
						},
						"subject_group_id": schema.Int64Attribute{
							Computed:    true,
							Description: "The ID of the group the limit applies to.",
						},
						"subject_org_sid": schema.StringAttribute{
							Computed:    true,
							Description: "The ID of the organization the limit applies to.",
						},
						"subject_retoolos_agent_id": schema.StringAttribute{
							Computed:    true,
							Description: "The ID of the RetoolOS agent the limit applies to.",
						},
						"usage_target_type": schema.StringAttribute{
							Computed:    true,
							Description: "Which AI spend the limit counts. Values: AI_CREDITS_ALL_MODELS, BYOK_ALL_MODELS, AI_CREDITS_SPECIFIC_MODEL, BYOK_SPECIFIC_MODEL.",
						},
						"usage_target": schema.StringAttribute{
							Computed:    true,
							Description: "The encoded model target for per-model limits.",
						},
						"threshold": schema.Float64Attribute{
							Computed:    true,
							Description: "The limit value in credits or tokens.",
						},
						"updated_at": schema.StringAttribute{
							Computed:    true,
							Description: "When the limit was last updated.",
						},
					},
				},
			},
		},
	}
}

func (d *usageControlsDataSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	controls, httpResponse, err := listAllUsageControls(ctx, d.client)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to Read AI Usage Controls via Retool API",
			err.Error(),
		)
		tflog.Error(ctx, "Error reading AI usage controls", utils.AddHTTPStatusCode(map[string]any{"error": err.Error()}, httpResponse))
		return
	}
	tflog.Info(ctx, "Read AI usage controls via Retool API", map[string]any{"num_controls": len(controls)})

	state := usageControlsDataSourceModel{
		UsageControls: make([]aiUsageControlModel, 0, len(controls)),
	}
	for i := range controls {
		state.UsageControls = append(state.UsageControls, usageControlListModelFromRecord(&controls[i]))
	}

	diags := resp.State.Set(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
}
