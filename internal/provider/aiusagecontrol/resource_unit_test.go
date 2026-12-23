package aiusagecontrol

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/tryretool/terraform-provider-retool/internal/sdk/api"
)

func baseControlModel(subjectType, usageTargetType string) aiUsageControlModel {
	return aiUsageControlModel{
		ControlType:            types.StringValue(controlTypeBlock),
		SubjectType:            types.StringValue(subjectType),
		SubjectEmail:           types.StringNull(),
		SubjectGroupID:         types.Int64Null(),
		SubjectOrgSID:          types.StringNull(),
		SubjectRetoolosAgentID: types.StringNull(),
		UsageTargetType:        types.StringValue(usageTargetType),
		UsageTarget:            types.StringNull(),
		Threshold:              types.Float64Value(12.5),
	}
}

func marshalControl(t *testing.T, model aiUsageControlModel, usageControlID *string, threshold *float64) map[string]any {
	t.Helper()
	control, err := usageControlRequestFromModel(model, usageControlID, threshold)
	require.NoError(t, err)
	raw, err := json.Marshal(control)
	require.NoError(t, err)
	var decoded map[string]any
	require.NoError(t, json.Unmarshal(raw, &decoded))
	return decoded
}

func TestUsageControlRequestFromModelSubjectTypes(t *testing.T) {
	t.Parallel()

	agentID := "11111111-2222-3333-4444-555555555555"
	tests := []struct {
		name        string
		model       aiUsageControlModel
		wantField   string
		wantValue   any
		forbiddenIs []string
	}{
		{
			name: "email",
			model: func() aiUsageControlModel {
				m := baseControlModel(subjectTypeEmail, targetTypeAICreditsAllModels)
				m.SubjectEmail = types.StringValue("builder@example.com")
				return m
			}(),
			wantField:   "subject_email",
			wantValue:   "builder@example.com",
			forbiddenIs: []string{"subject_group_id", "subject_org_sid", "subject_retoolos_agent_id", "usage_target", "usage_control_id"},
		},
		{
			name: "group",
			model: func() aiUsageControlModel {
				m := baseControlModel(subjectTypeGroup, targetTypeBYOKAllModels)
				m.SubjectGroupID = types.Int64Value(42)
				return m
			}(),
			wantField:   "subject_group_id",
			wantValue:   float64(42),
			forbiddenIs: []string{"subject_email", "subject_org_sid", "subject_retoolos_agent_id", "usage_target", "usage_control_id"},
		},
		{
			name: "org default",
			model: func() aiUsageControlModel {
				m := baseControlModel(subjectTypeOrgUserMonthlyDefault, targetTypeAICreditsAllModels)
				m.SubjectOrgSID = types.StringValue("org_admin_123")
				return m
			}(),
			wantField:   "subject_org_sid",
			wantValue:   "org_admin_123",
			forbiddenIs: []string{"subject_email", "subject_group_id", "subject_retoolos_agent_id", "usage_target", "usage_control_id"},
		},
		{
			name: "specific model",
			model: func() aiUsageControlModel {
				m := baseControlModel(subjectTypeAdminOrgAndSpaces, targetTypeBYOKSpecificModel)
				m.UsageTarget = types.StringValue("anthropic___:::___claude-sonnet-4-5")
				return m
			}(),
			wantField:   "usage_target",
			wantValue:   "anthropic___:::___claude-sonnet-4-5",
			forbiddenIs: []string{"subject_email", "subject_group_id", "subject_org_sid", "subject_retoolos_agent_id", "usage_control_id"},
		},
		{
			name: "retoolos agent",
			model: func() aiUsageControlModel {
				m := baseControlModel(subjectTypeRetoolOSAgent, targetTypeAICreditsAllModels)
				m.SubjectRetoolosAgentID = types.StringValue(agentID)
				return m
			}(),
			wantField:   "subject_retoolos_agent_id",
			wantValue:   agentID,
			forbiddenIs: []string{"subject_email", "subject_group_id", "subject_org_sid", "usage_target", "usage_control_id"},
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			threshold := 12.5
			decoded := marshalControl(t, tt.model, nil, &threshold)
			assert.Equal(t, controlTypeBlock, decoded["control_type"])
			assert.Equal(t, tt.model.SubjectType.ValueString(), decoded["subject_type"])
			assert.Equal(t, tt.model.UsageTargetType.ValueString(), decoded["usage_target_type"])
			assert.Equal(t, 12.5, decoded["threshold"])
			assert.Equal(t, tt.wantValue, decoded[tt.wantField])
			for _, forbidden := range tt.forbiddenIs {
				_, ok := decoded[forbidden]
				assert.False(t, ok, "%s should be omitted for %s", forbidden, tt.name)
			}
			assert.Len(t, decoded, 5)
		})
	}
}

func TestUsageControlRequestFromModelUpdateAndDelete(t *testing.T) {
	t.Parallel()

	model := baseControlModel(subjectTypeEmail, targetTypeAICreditsAllModels)
	model.SubjectEmail = types.StringValue("builder@example.com")
	id := "11111111-1111-1111-1111-111111111111"
	threshold := 500.25
	decoded := marshalControl(t, model, &id, &threshold)
	assert.Equal(t, id, decoded["usage_control_id"])
	assert.Equal(t, 500.25, decoded["threshold"])

	deleted := marshalControl(t, model, &id, nil)
	value, ok := deleted["threshold"]
	assert.True(t, ok)
	assert.Nil(t, value)
	assert.Equal(t, id, deleted["usage_control_id"])
}

func TestUsageControlRequestFromModelUnsupportedSubjectType(t *testing.T) {
	t.Parallel()

	model := baseControlModel("UNKNOWN", targetTypeAICreditsAllModels)
	threshold := 10.0
	_, err := usageControlRequestFromModel(model, nil, &threshold)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "unsupported subject_type")
}

func TestValidateUsageControlConfig(t *testing.T) {
	t.Parallel()

	validEmail := baseControlModel(subjectTypeEmail, targetTypeAICreditsAllModels)
	validEmail.SubjectEmail = types.StringValue("builder@example.com")
	validGroup := baseControlModel(subjectTypeGroup, targetTypeBYOKAllModels)
	validGroup.SubjectGroupID = types.Int64Value(42)
	validOrg := baseControlModel(subjectTypeOrgUserMonthlyDefault, targetTypeAICreditsAllModels)
	validOrg.SubjectOrgSID = types.StringValue("org_admin_123")
	validModel := baseControlModel(subjectTypeAdminOrgAndSpaces, targetTypeBYOKSpecificModel)
	validModel.UsageTarget = types.StringValue("anthropic___:::___claude-sonnet-4-5")
	validAgent := baseControlModel(subjectTypeRetoolOSAgent, targetTypeAICreditsAllModels)
	validAgent.SubjectRetoolosAgentID = types.StringValue("11111111-2222-3333-4444-555555555555")

	for name, model := range map[string]aiUsageControlModel{
		"email": validEmail,
		"group": validGroup,
		"org":   validOrg,
		"model": validModel,
		"agent": validAgent,
	} {
		assert.Empty(t, validateUsageControlConfig(model), "expected valid %s config", name)
	}

	tests := []struct {
		name    string
		model   func() aiUsageControlModel
		wantErr string
	}{
		{
			name: "email missing subject_email",
			model: func() aiUsageControlModel {
				m := baseControlModel(subjectTypeEmail, targetTypeAICreditsAllModels)
				return m
			},
			wantErr: "subject_email is required",
		},
		{
			name: "email with group id",
			model: func() aiUsageControlModel {
				m := baseControlModel(subjectTypeEmail, targetTypeAICreditsAllModels)
				m.SubjectEmail = types.StringValue("builder@example.com")
				m.SubjectGroupID = types.Int64Value(42)
				return m
			},
			wantErr: "subject_group_id must not be set",
		},
		{
			name: "email with specific model target",
			model: func() aiUsageControlModel {
				m := baseControlModel(subjectTypeEmail, targetTypeBYOKSpecificModel)
				m.SubjectEmail = types.StringValue("builder@example.com")
				return m
			},
			wantErr: "usage_target_type must be AI_CREDITS_ALL_MODELS or BYOK_ALL_MODELS",
		},
		{
			name: "email with usage_target",
			model: func() aiUsageControlModel {
				m := baseControlModel(subjectTypeEmail, targetTypeAICreditsAllModels)
				m.SubjectEmail = types.StringValue("builder@example.com")
				m.UsageTarget = types.StringValue("openAI___:::___gpt-4o")
				return m
			},
			wantErr: "usage_target must not be set",
		},
		{
			name: "group missing group id",
			model: func() aiUsageControlModel {
				return baseControlModel(subjectTypeGroup, targetTypeAICreditsAllModels)
			},
			wantErr: "subject_group_id is required",
		},
		{
			name: "org missing org sid",
			model: func() aiUsageControlModel {
				return baseControlModel(subjectTypeOrgUserMonthlyDefault, targetTypeAICreditsAllModels)
			},
			wantErr: "subject_org_sid is required",
		},
		{
			name: "agent missing agent id",
			model: func() aiUsageControlModel {
				return baseControlModel(subjectTypeRetoolOSAgent, targetTypeAICreditsAllModels)
			},
			wantErr: "subject_retoolos_agent_id is required",
		},
		{
			name: "model missing usage target",
			model: func() aiUsageControlModel {
				return baseControlModel(subjectTypeAdminOrgAndSpaces, targetTypeBYOKSpecificModel)
			},
			wantErr: "usage_target is required",
		},
		{
			name: "model with all-models target",
			model: func() aiUsageControlModel {
				m := baseControlModel(subjectTypeAdminOrgAndSpaces, targetTypeAICreditsAllModels)
				m.UsageTarget = types.StringValue("openAI___:::___gpt-4o")
				return m
			},
			wantErr: "usage_target_type must be AI_CREDITS_SPECIFIC_MODEL or BYOK_SPECIFIC_MODEL",
		},
		{
			name: "model with subject org sid",
			model: func() aiUsageControlModel {
				m := baseControlModel(subjectTypeAdminOrgAndSpaces, targetTypeBYOKSpecificModel)
				m.UsageTarget = types.StringValue("openAI___:::___gpt-4o")
				m.SubjectOrgSID = types.StringValue("org_admin_123")
				return m
			},
			wantErr: "subject_org_sid must not be set",
		},
		{
			name: "unknown subject type is skipped",
			model: func() aiUsageControlModel {
				return baseControlModel("UNKNOWN", targetTypeAICreditsAllModels)
			},
			wantErr: "",
		},
		{
			name: "unknown subject field is skipped",
			model: func() aiUsageControlModel {
				m := baseControlModel(subjectTypeEmail, targetTypeAICreditsAllModels)
				m.SubjectEmail = types.StringUnknown()
				return m
			},
			wantErr: "",
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			problems := validateUsageControlConfig(tt.model())
			if tt.wantErr == "" {
				assert.Empty(t, problems)
				return
			}
			require.NotEmpty(t, problems)
			assert.Contains(t, strings.Join(problems, "; "), tt.wantErr)
		})
	}
}

func TestUsageControlModelMappingHidesAdminOrgSIDForModelControls(t *testing.T) {
	t.Parallel()

	orgSID := "org_admin_123"
	record := &api.AiControlsUsageControlsGet200ResponseDataInner{
		Id:              "11111111-1111-1111-1111-111111111111",
		ControlType:     controlTypeBlock,
		SubjectType:     subjectTypeAdminOrgAndSpaces,
		SubjectOrgSid:   *api.NewNullableString(&orgSID),
		UsageTargetType: targetTypeBYOKSpecificModel,
		UsageTarget:     *api.NewNullableString(api.PtrString("openAI___:::___gpt-4o")),
		Threshold:       100,
	}
	require.NoError(t, json.Unmarshal([]byte(`"2026-12-20T10:00:00Z"`), &record.UpdatedAt))

	resourceModel := usageControlModelFromRecord(record)
	assert.True(t, resourceModel.SubjectOrgSID.IsNull())

	listModel := usageControlListModelFromRecord(record)
	assert.Equal(t, orgSID, listModel.SubjectOrgSID.ValueString())
}

func testAPIClientForServer(serverURL string) *api.APIClient {
	cfg := api.NewConfiguration()
	cfg.Host = strings.TrimPrefix(serverURL, "http://")
	cfg.Scheme = "http"
	cfg.Servers = api.ServerConfigurations{{URL: "/api/v2"}}
	return api.NewAPIClient(cfg)
}

func TestListAllUsageControlsPaginates(t *testing.T) {
	t.Parallel()

	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		assert.Equal(t, "/api/v2/ai_controls/usage_controls", r.URL.Path)
		assert.Equal(t, "100", r.URL.Query().Get("limit"))
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Query().Get("next_token") == "" {
			_, _ = w.Write([]byte(`{"success":true,"data":[{"id":"11111111-1111-1111-1111-111111111111","control_type":"AI_USAGE_BLOCK","subject_type":"EMAIL","subject_email":"a@example.com","subject_group_id":null,"subject_org_sid":null,"subject_retoolos_agent_id":null,"usage_target_type":"AI_CREDITS_ALL_MODELS","usage_target":null,"threshold":100,"updated_at":"2026-12-20T10:00:00Z"}],"total_count":2,"next_token":"page-2","has_more":true}`))
			return
		}
		assert.Equal(t, "page-2", r.URL.Query().Get("next_token"))
		_, _ = w.Write([]byte(`{"success":true,"data":[{"id":"22222222-2222-2222-2222-222222222222","control_type":"AI_USAGE_NOTIFICATION","subject_type":"GROUP","subject_email":null,"subject_group_id":42,"subject_org_sid":null,"subject_retoolos_agent_id":null,"usage_target_type":"BYOK_ALL_MODELS","usage_target":null,"threshold":200,"updated_at":"2026-12-20T10:00:00Z"}],"total_count":2,"next_token":null,"has_more":false}`))
	}))
	defer server.Close()

	controls, _, err := listAllUsageControls(context.Background(), testAPIClientForServer(server.URL))
	require.NoError(t, err)
	require.Len(t, controls, 2)
	assert.Equal(t, "11111111-1111-1111-1111-111111111111", controls[0].Id)
	assert.Equal(t, "22222222-2222-2222-2222-222222222222", controls[1].Id)
	assert.Equal(t, 2, requests)
}

func TestListAllUsageControlsGuardsPagination(t *testing.T) {
	t.Parallel()

	t.Run("repeated next_token", func(t *testing.T) {
		t.Parallel()
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"success":true,"data":[],"total_count":0,"next_token":"same-token","has_more":true}`))
		}))
		defer server.Close()

		_, _, err := listAllUsageControls(context.Background(), testAPIClientForServer(server.URL))
		require.Error(t, err)
		assert.Contains(t, err.Error(), "repeated next_token")
	})

	t.Run("missing next_token with has_more", func(t *testing.T) {
		t.Parallel()
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"success":true,"data":[],"total_count":0,"next_token":null,"has_more":true}`))
		}))
		defer server.Close()

		_, _, err := listAllUsageControls(context.Background(), testAPIClientForServer(server.URL))
		require.Error(t, err)
		assert.Contains(t, err.Error(), "did not return a next_token")
	})
}
