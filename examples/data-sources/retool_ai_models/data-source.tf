data "retool_ai_models" "all_models" {}

output "ai_models" {
  value = data.retool_ai_models.all_models.models
}
