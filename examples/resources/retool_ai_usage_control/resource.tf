resource "retool_ai_usage_control" "email_block" {
  control_type      = "AI_USAGE_BLOCK"
  subject_type      = "EMAIL"
  subject_email     = "builder@example.com"
  usage_target_type = "AI_CREDITS_ALL_MODELS"
  threshold         = 5000
}

resource "retool_ai_usage_control" "model_notification" {
  control_type      = "AI_USAGE_NOTIFICATION"
  subject_type      = "ADMIN_ORG_AND_SPACES"
  usage_target_type = "BYOK_SPECIFIC_MODEL"
  usage_target      = "anthropic___:::___claude-sonnet-4-5"
  threshold         = 1000000
}
