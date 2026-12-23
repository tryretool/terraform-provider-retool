package aimodels_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	"github.com/tryretool/terraform-provider-retool/internal/acctest"
)

func TestMain(m *testing.M) {
	resource.TestMain(m)
}

const testAccAIModelsDataSourceConfig = `
data "retool_ai_models" "test" {}
`

func TestAccAIModelsDataSource(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: testAccAIModelsDataSourceConfig,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.retool_ai_models.test", "models.#", "2"),
					resource.TestCheckResourceAttr("data.retool_ai_models.test", "models.0.provider_name", "anthropic"),
					resource.TestCheckResourceAttr("data.retool_ai_models.test", "models.0.model", "claude-sonnet-4-5"),
					resource.TestCheckResourceAttr("data.retool_ai_models.test", "models.0.usage_target", "anthropic___:::___claude-sonnet-4-5"),
					resource.TestCheckResourceAttr("data.retool_ai_models.test", "models.0.allowed_for_managed_keys", "true"),
					resource.TestCheckResourceAttr("data.retool_ai_models.test", "models.0.shared_ai_credits_usage", "1234567890.25"),
					resource.TestCheckResourceAttr("data.retool_ai_models.test", "models.0.byok_token_usage", "2000000000"),
					resource.TestCheckResourceAttr("data.retool_ai_models.test", "models.1.provider_name", "openAI"),
					resource.TestCheckResourceAttr("data.retool_ai_models.test", "models.1.model", "gpt-4o"),
					resource.TestCheckResourceAttr("data.retool_ai_models.test", "models.1.usage_target", "openAI___:::___gpt-4o"),
					resource.TestCheckResourceAttr("data.retool_ai_models.test", "models.1.allowed_for_managed_keys", "false"),
					resource.TestCheckResourceAttr("data.retool_ai_models.test", "models.1.shared_ai_credits_usage", "0"),
					resource.TestCheckResourceAttr("data.retool_ai_models.test", "models.1.byok_token_usage", "75.5"),
				),
			},
		},
	})
}
