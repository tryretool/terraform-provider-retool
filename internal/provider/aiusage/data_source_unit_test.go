package aiusage

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/tryretool/terraform-provider-retool/internal/sdk/api"
)

func testUsageAPIClient(serverURL string) *api.APIClient {
	cfg := api.NewConfiguration()
	cfg.Host = strings.TrimPrefix(serverURL, "http://")
	cfg.Scheme = "http"
	cfg.Servers = api.ServerConfigurations{{URL: "/api/v2"}}
	return api.NewAPIClient(cfg)
}

func TestFetchAllAICreditsPaginatesAndSendsFilters(t *testing.T) {
	t.Parallel()

	var queries []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/api/v2/usage/ai_credits", r.URL.Path)
		queries = append(queries, r.URL.RawQuery)
		assert.Equal(t, "2026-01-01", r.URL.Query().Get("start_date"))
		assert.Equal(t, "2026-01-02", r.URL.Query().Get("end_date"))
		assert.Equal(t, "org_alpha,org_beta", r.URL.Query().Get("org_ids"))
		assert.Equal(t, "100", r.URL.Query().Get("limit"))
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Query().Get("next_token") == "" {
			_, _ = w.Write([]byte(`{"success":true,"data":[{"day":"2026-01-01","org_id":"org_alpha","surface_area":"Apps","model":"claude-sonnet-4-5","provider_name":"anthropic","user_id":"user_abc","user_email":"builder@example.com","app_id":null,"app_name":null,"credits":1234567890.25,"credits_pool_source":"org_pool","additional_ai_credits_pool_id":null}],"total_count":2,"next_token":"credit-page-2","has_more":true}`))
			return
		}
		_, _ = w.Write([]byte(`{"success":true,"data":[{"day":"2026-01-02","org_id":"org_beta","surface_area":"Others","model":"gpt-4o","provider_name":"openAI","user_id":null,"user_email":null,"app_id":null,"app_name":null,"credits":0.5,"credits_pool_source":"additional_ai_credits_pool","additional_ai_credits_pool_id":"aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"}],"total_count":2,"next_token":null,"has_more":false}`))
	}))
	defer server.Close()

	rows, _, err := fetchAllAICredits(context.Background(), testUsageAPIClient(server.URL), "2026-01-01", "2026-01-02", "org_alpha,org_beta")
	require.NoError(t, err)
	require.Len(t, rows, 2)
	assert.Equal(t, "2026-01-01", rows[0].Day)
	assert.Equal(t, 1234567890.25, rows[0].Credits)
	assert.Equal(t, "2026-01-02", rows[1].Day)
	assert.Equal(t, 0.5, rows[1].Credits)
	require.Len(t, queries, 2)
	assert.NotContains(t, queries[0], "next_token")
	assert.Contains(t, queries[1], "next_token=credit-page-2")
}

func TestFetchAllBYOKTokensPaginatesAndSendsFilters(t *testing.T) {
	t.Parallel()

	var queries []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/api/v2/usage/ai_tokens/byok", r.URL.Path)
		queries = append(queries, r.URL.RawQuery)
		assert.Empty(t, r.URL.Query().Get("org_ids"))
		assert.Equal(t, "2026-01-01", r.URL.Query().Get("start_date"))
		assert.Empty(t, r.URL.Query().Get("end_date"))
		assert.Equal(t, "100", r.URL.Query().Get("limit"))
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Query().Get("next_token") == "" {
			_, _ = w.Write([]byte(`{"success":true,"data":[{"day":"2026-01-01","org_id":"org_alpha","surface_area":"Apps","model":"claude-sonnet-4-5","provider_name":"anthropic","input_tokens":1000000000,"output_tokens":2500000,"cache_read_tokens":125000,"cache_write_tokens":5000,"user_id":"user_abc","user_email":"builder@example.com","app_id":null,"app_name":null,"resource_id":77,"resource_display_name":"Claude key"}],"total_count":2,"next_token":"byok-page-2","has_more":true}`))
			return
		}
		_, _ = w.Write([]byte(`{"success":true,"data":[{"day":"2026-01-02","org_id":"org_beta","surface_area":"Others","model":"gpt-4o","provider_name":"openAI","input_tokens":1,"output_tokens":2,"cache_read_tokens":3,"cache_write_tokens":4,"user_id":null,"user_email":null,"app_id":null,"app_name":null,"resource_id":null,"resource_display_name":null}],"total_count":2,"next_token":null,"has_more":false}`))
	}))
	defer server.Close()

	rows, _, err := fetchAllBYOKTokens(context.Background(), testUsageAPIClient(server.URL), "2026-01-01", "", "")
	require.NoError(t, err)
	require.Len(t, rows, 2)
	assert.Equal(t, 1000000000.0, rows[0].InputTokens)
	require.NotNil(t, rows[0].ResourceId.Get())
	assert.Equal(t, int64(77), *rows[0].ResourceId.Get())
	assert.Nil(t, rows[1].ResourceId.Get())
	require.Len(t, queries, 2)
	assert.Contains(t, queries[1], "next_token=byok-page-2")
}

func TestFetchAIUsageGuardsRepeatedNextToken(t *testing.T) {
	t.Parallel()

	t.Run("ai credits", func(t *testing.T) {
		t.Parallel()
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"success":true,"data":[],"total_count":0,"next_token":"same-token","has_more":true}`))
		}))
		defer server.Close()

		_, _, err := fetchAllAICredits(context.Background(), testUsageAPIClient(server.URL), "2026-01-01", "", "")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "repeated next_token")
	})

	t.Run("byok tokens", func(t *testing.T) {
		t.Parallel()
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"success":true,"data":[],"total_count":0,"next_token":"same-token","has_more":true}`))
		}))
		defer server.Close()

		_, _, err := fetchAllBYOKTokens(context.Background(), testUsageAPIClient(server.URL), "2026-01-01", "", "")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "repeated next_token")
	})
}
