package aiusagecontrol_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	"github.com/tryretool/terraform-provider-retool/internal/acctest"
)

func TestMain(m *testing.M) {
	resource.TestMain(m)
}

func testAccAIUsageControlEmailConfig(threshold string) string {
	return fmt.Sprintf(`
resource "retool_ai_usage_control" "test" {
  control_type      = "AI_USAGE_BLOCK"
  subject_type      = "EMAIL"
  subject_email     = "ai-controls@example.com"
  usage_target_type = "AI_CREDITS_ALL_MODELS"
  threshold         = %s
}
`, threshold)
}

func TestAccAIUsageControl(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: testAccAIUsageControlEmailConfig("1000"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("retool_ai_usage_control.test", "id"),
					resource.TestCheckResourceAttr("retool_ai_usage_control.test", "control_type", "AI_USAGE_BLOCK"),
					resource.TestCheckResourceAttr("retool_ai_usage_control.test", "subject_type", "EMAIL"),
					resource.TestCheckResourceAttr("retool_ai_usage_control.test", "subject_email", "ai-controls@example.com"),
					resource.TestCheckResourceAttr("retool_ai_usage_control.test", "usage_target_type", "AI_CREDITS_ALL_MODELS"),
					resource.TestCheckResourceAttr("retool_ai_usage_control.test", "threshold", "1000"),
					resource.TestCheckResourceAttrSet("retool_ai_usage_control.test", "updated_at"),
					resource.TestCheckNoResourceAttr("retool_ai_usage_control.test", "subject_group_id"),
					resource.TestCheckNoResourceAttr("retool_ai_usage_control.test", "subject_org_sid"),
					resource.TestCheckNoResourceAttr("retool_ai_usage_control.test", "subject_retoolos_agent_id"),
					resource.TestCheckNoResourceAttr("retool_ai_usage_control.test", "usage_target"),
				),
			},
			{
				Config: testAccAIUsageControlEmailConfig("2500.5"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("retool_ai_usage_control.test", "id"),
					resource.TestCheckResourceAttr("retool_ai_usage_control.test", "subject_email", "ai-controls@example.com"),
					resource.TestCheckResourceAttr("retool_ai_usage_control.test", "threshold", "2500.5"),
					resource.TestCheckResourceAttrSet("retool_ai_usage_control.test", "updated_at"),
				),
			},
			{
				ResourceName:      "retool_ai_usage_control.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

const testAccAIUsageControlGroupConfig = `
resource "retool_ai_usage_control" "test" {
  control_type      = "AI_USAGE_NOTIFICATION"
  subject_type      = "GROUP"
  subject_group_id  = 42
  usage_target_type = "BYOK_ALL_MODELS"
  threshold         = 5000000
}
`

func TestAccAIUsageControlGroup(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: testAccAIUsageControlGroupConfig,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("retool_ai_usage_control.test", "id"),
					resource.TestCheckResourceAttr("retool_ai_usage_control.test", "control_type", "AI_USAGE_NOTIFICATION"),
					resource.TestCheckResourceAttr("retool_ai_usage_control.test", "subject_type", "GROUP"),
					resource.TestCheckResourceAttr("retool_ai_usage_control.test", "subject_group_id", "42"),
					resource.TestCheckResourceAttr("retool_ai_usage_control.test", "usage_target_type", "BYOK_ALL_MODELS"),
					resource.TestCheckResourceAttr("retool_ai_usage_control.test", "threshold", "5000000"),
					resource.TestCheckResourceAttrSet("retool_ai_usage_control.test", "updated_at"),
				),
			},
		},
	})
}

const testAccAIUsageControlOrgDefaultConfig = `
resource "retool_ai_usage_control" "test" {
  control_type      = "AI_USAGE_BLOCK"
  subject_type      = "ORG_USER_MONTHLY_DEFAULT"
  subject_org_sid   = "org_admin_123"
  usage_target_type = "AI_CREDITS_ALL_MODELS"
  threshold         = 100
}
`

func TestAccAIUsageControlOrgDefault(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: testAccAIUsageControlOrgDefaultConfig,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("retool_ai_usage_control.test", "id"),
					resource.TestCheckResourceAttr("retool_ai_usage_control.test", "subject_type", "ORG_USER_MONTHLY_DEFAULT"),
					resource.TestCheckResourceAttr("retool_ai_usage_control.test", "subject_org_sid", "org_admin_123"),
					resource.TestCheckResourceAttr("retool_ai_usage_control.test", "threshold", "100"),
				),
			},
		},
	})
}

const testAccAIUsageControlSpecificModelConfig = `
resource "retool_ai_usage_control" "test" {
  control_type      = "AI_USAGE_NOTIFICATION"
  subject_type      = "ADMIN_ORG_AND_SPACES"
  usage_target_type = "BYOK_SPECIFIC_MODEL"
  usage_target      = "anthropic___:::___claude-sonnet-4-5"
  threshold         = 200
}
`

func TestAccAIUsageControlSpecificModel(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: testAccAIUsageControlSpecificModelConfig,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("retool_ai_usage_control.test", "id"),
					resource.TestCheckResourceAttr("retool_ai_usage_control.test", "subject_type", "ADMIN_ORG_AND_SPACES"),
					resource.TestCheckResourceAttr("retool_ai_usage_control.test", "usage_target_type", "BYOK_SPECIFIC_MODEL"),
					resource.TestCheckResourceAttr("retool_ai_usage_control.test", "usage_target", "anthropic___:::___claude-sonnet-4-5"),
					resource.TestCheckNoResourceAttr("retool_ai_usage_control.test", "subject_org_sid"),
					resource.TestCheckResourceAttr("retool_ai_usage_control.test", "threshold", "200"),
				),
			},
			{
				ResourceName:      "retool_ai_usage_control.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

const testAccAIUsageControlRetoolOSAgentConfig = `
resource "retool_ai_usage_control" "test" {
  control_type              = "AI_USAGE_BLOCK"
  subject_type              = "RETOOLOS_AGENT"
  subject_retoolos_agent_id = "11111111-2222-3333-4444-555555555555"
  usage_target_type         = "AI_CREDITS_ALL_MODELS"
  threshold                 = 300
}
`

func TestAccAIUsageControlRetoolOSAgent(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: testAccAIUsageControlRetoolOSAgentConfig,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("retool_ai_usage_control.test", "id"),
					resource.TestCheckResourceAttr("retool_ai_usage_control.test", "subject_type", "RETOOLOS_AGENT"),
					resource.TestCheckResourceAttr("retool_ai_usage_control.test", "subject_retoolos_agent_id", "11111111-2222-3333-4444-555555555555"),
					resource.TestCheckResourceAttr("retool_ai_usage_control.test", "threshold", "300"),
				),
			},
		},
	})
}
