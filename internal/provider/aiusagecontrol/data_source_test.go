package aiusagecontrol_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	"github.com/tryretool/terraform-provider-retool/internal/acctest"
)

const testAccAIUsageControlsDataSourceConfig = `
data "retool_ai_usage_controls" "test" {}
`

func TestAccAIUsageControlsDataSource(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: testAccAIUsageControlsDataSourceConfig,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.retool_ai_usage_controls.test", "usage_controls.#", "2"),
					resource.TestCheckResourceAttr("data.retool_ai_usage_controls.test", "usage_controls.0.id", "11111111-1111-1111-1111-111111111111"),
					resource.TestCheckResourceAttr("data.retool_ai_usage_controls.test", "usage_controls.0.control_type", "AI_USAGE_BLOCK"),
					resource.TestCheckResourceAttr("data.retool_ai_usage_controls.test", "usage_controls.0.subject_type", "EMAIL"),
					resource.TestCheckResourceAttr("data.retool_ai_usage_controls.test", "usage_controls.0.subject_email", "ai-controls@example.com"),
					resource.TestCheckResourceAttr("data.retool_ai_usage_controls.test", "usage_controls.0.usage_target_type", "AI_CREDITS_ALL_MODELS"),
					resource.TestCheckResourceAttr("data.retool_ai_usage_controls.test", "usage_controls.0.threshold", "1000"),
					resource.TestCheckResourceAttrSet("data.retool_ai_usage_controls.test", "usage_controls.0.updated_at"),
					resource.TestCheckNoResourceAttr("data.retool_ai_usage_controls.test", "usage_controls.0.subject_group_id"),
					resource.TestCheckNoResourceAttr("data.retool_ai_usage_controls.test", "usage_controls.0.subject_org_sid"),
					resource.TestCheckNoResourceAttr("data.retool_ai_usage_controls.test", "usage_controls.0.subject_retoolos_agent_id"),
					resource.TestCheckNoResourceAttr("data.retool_ai_usage_controls.test", "usage_controls.0.usage_target"),
					resource.TestCheckResourceAttr("data.retool_ai_usage_controls.test", "usage_controls.1.id", "22222222-2222-2222-2222-222222222222"),
					resource.TestCheckResourceAttr("data.retool_ai_usage_controls.test", "usage_controls.1.control_type", "AI_USAGE_NOTIFICATION"),
					resource.TestCheckResourceAttr("data.retool_ai_usage_controls.test", "usage_controls.1.subject_type", "RETOOLOS_AGENT"),
					resource.TestCheckResourceAttr("data.retool_ai_usage_controls.test", "usage_controls.1.subject_retoolos_agent_id", "33333333-4444-5555-6666-777777777777"),
					resource.TestCheckResourceAttr("data.retool_ai_usage_controls.test", "usage_controls.1.usage_target_type", "BYOK_ALL_MODELS"),
					resource.TestCheckResourceAttr("data.retool_ai_usage_controls.test", "usage_controls.1.threshold", "5000"),
				),
			},
		},
	})
}
