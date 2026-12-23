data "retool_ai_usage_controls" "all_controls" {}

output "ai_usage_controls" {
  value = data.retool_ai_usage_controls.all_controls.usage_controls
}
