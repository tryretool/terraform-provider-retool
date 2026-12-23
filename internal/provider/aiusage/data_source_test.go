package aiusage_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	"github.com/tryretool/terraform-provider-retool/internal/acctest"
)

func TestMain(m *testing.M) {
	resource.TestMain(m)
}

const testAccAIUsageDataSourceConfig = `
data "retool_ai_usage" "test" {
  start_date = "2026-01-01"
  end_date   = "2026-01-02"
  org_ids    = ["org_alpha", "org_beta"]
}
`

func TestAccAIUsageDataSource(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: testAccAIUsageDataSourceConfig,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.retool_ai_usage.test", "ai_credits.#", "2"),
					resource.TestCheckResourceAttr("data.retool_ai_usage.test", "ai_credits.0.day", "2026-01-01"),
					resource.TestCheckResourceAttr("data.retool_ai_usage.test", "ai_credits.0.org_id", "org_alpha"),
					resource.TestCheckResourceAttr("data.retool_ai_usage.test", "ai_credits.0.surface_area", "Apps"),
					resource.TestCheckResourceAttr("data.retool_ai_usage.test", "ai_credits.0.model", "claude-sonnet-4-5"),
					resource.TestCheckResourceAttr("data.retool_ai_usage.test", "ai_credits.0.provider_name", "anthropic"),
					resource.TestCheckResourceAttr("data.retool_ai_usage.test", "ai_credits.0.user_id", "user_abc"),
					resource.TestCheckResourceAttr("data.retool_ai_usage.test", "ai_credits.0.user_email", "builder@example.com"),
					resource.TestCheckResourceAttr("data.retool_ai_usage.test", "ai_credits.0.app_id", "6f1c2a7e-7d4e-4b1e-9a2b-0c3d4e5f6a7b"),
					resource.TestCheckResourceAttr("data.retool_ai_usage.test", "ai_credits.0.app_name", "Usage Dashboard"),
					resource.TestCheckResourceAttr("data.retool_ai_usage.test", "ai_credits.0.credits", "1234567890.25"),
					resource.TestCheckResourceAttr("data.retool_ai_usage.test", "ai_credits.0.credits_pool_source", "org_pool"),
					resource.TestCheckNoResourceAttr("data.retool_ai_usage.test", "ai_credits.0.additional_ai_credits_pool_id"),
					resource.TestCheckResourceAttr("data.retool_ai_usage.test", "ai_credits.1.day", "2026-01-02"),
					resource.TestCheckResourceAttr("data.retool_ai_usage.test", "ai_credits.1.org_id", "org_beta"),
					resource.TestCheckResourceAttr("data.retool_ai_usage.test", "ai_credits.1.surface_area", "Others"),
					resource.TestCheckResourceAttr("data.retool_ai_usage.test", "ai_credits.1.model", "gpt-4o"),
					resource.TestCheckResourceAttr("data.retool_ai_usage.test", "ai_credits.1.provider_name", "openAI"),
					resource.TestCheckNoResourceAttr("data.retool_ai_usage.test", "ai_credits.1.user_id"),
					resource.TestCheckNoResourceAttr("data.retool_ai_usage.test", "ai_credits.1.user_email"),
					resource.TestCheckNoResourceAttr("data.retool_ai_usage.test", "ai_credits.1.app_id"),
					resource.TestCheckNoResourceAttr("data.retool_ai_usage.test", "ai_credits.1.app_name"),
					resource.TestCheckResourceAttr("data.retool_ai_usage.test", "ai_credits.1.credits", "0.5"),
					resource.TestCheckResourceAttr("data.retool_ai_usage.test", "ai_credits.1.credits_pool_source", "additional_ai_credits_pool"),
					resource.TestCheckResourceAttr("data.retool_ai_usage.test", "ai_credits.1.additional_ai_credits_pool_id", "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"),
					resource.TestCheckResourceAttr("data.retool_ai_usage.test", "byok_tokens.#", "2"),
					resource.TestCheckResourceAttr("data.retool_ai_usage.test", "byok_tokens.0.day", "2026-01-01"),
					resource.TestCheckResourceAttr("data.retool_ai_usage.test", "byok_tokens.0.org_id", "org_alpha"),
					resource.TestCheckResourceAttr("data.retool_ai_usage.test", "byok_tokens.0.surface_area", "Apps"),
					resource.TestCheckResourceAttr("data.retool_ai_usage.test", "byok_tokens.0.model", "claude-sonnet-4-5"),
					resource.TestCheckResourceAttr("data.retool_ai_usage.test", "byok_tokens.0.provider_name", "anthropic"),
					resource.TestCheckResourceAttr("data.retool_ai_usage.test", "byok_tokens.0.input_tokens", "1000000000"),
					resource.TestCheckResourceAttr("data.retool_ai_usage.test", "byok_tokens.0.output_tokens", "2500000"),
					resource.TestCheckResourceAttr("data.retool_ai_usage.test", "byok_tokens.0.cache_read_tokens", "125000"),
					resource.TestCheckResourceAttr("data.retool_ai_usage.test", "byok_tokens.0.cache_write_tokens", "5000"),
					resource.TestCheckResourceAttr("data.retool_ai_usage.test", "byok_tokens.0.user_id", "user_abc"),
					resource.TestCheckResourceAttr("data.retool_ai_usage.test", "byok_tokens.0.user_email", "builder@example.com"),
					resource.TestCheckResourceAttr("data.retool_ai_usage.test", "byok_tokens.0.app_id", "6f1c2a7e-7d4e-4b1e-9a2b-0c3d4e5f6a7b"),
					resource.TestCheckResourceAttr("data.retool_ai_usage.test", "byok_tokens.0.app_name", "Usage Dashboard"),
					resource.TestCheckResourceAttr("data.retool_ai_usage.test", "byok_tokens.0.resource_id", "77"),
					resource.TestCheckResourceAttr("data.retool_ai_usage.test", "byok_tokens.0.resource_display_name", "Claude key"),
					resource.TestCheckResourceAttr("data.retool_ai_usage.test", "byok_tokens.1.day", "2026-01-02"),
					resource.TestCheckResourceAttr("data.retool_ai_usage.test", "byok_tokens.1.org_id", "org_beta"),
					resource.TestCheckResourceAttr("data.retool_ai_usage.test", "byok_tokens.1.input_tokens", "1"),
					resource.TestCheckResourceAttr("data.retool_ai_usage.test", "byok_tokens.1.output_tokens", "2"),
					resource.TestCheckResourceAttr("data.retool_ai_usage.test", "byok_tokens.1.cache_read_tokens", "3"),
					resource.TestCheckResourceAttr("data.retool_ai_usage.test", "byok_tokens.1.cache_write_tokens", "4"),
					resource.TestCheckNoResourceAttr("data.retool_ai_usage.test", "byok_tokens.1.user_id"),
					resource.TestCheckNoResourceAttr("data.retool_ai_usage.test", "byok_tokens.1.user_email"),
					resource.TestCheckNoResourceAttr("data.retool_ai_usage.test", "byok_tokens.1.app_id"),
					resource.TestCheckNoResourceAttr("data.retool_ai_usage.test", "byok_tokens.1.app_name"),
					resource.TestCheckNoResourceAttr("data.retool_ai_usage.test", "byok_tokens.1.resource_id"),
					resource.TestCheckNoResourceAttr("data.retool_ai_usage.test", "byok_tokens.1.resource_display_name"),
				),
			},
		},
	})
}
