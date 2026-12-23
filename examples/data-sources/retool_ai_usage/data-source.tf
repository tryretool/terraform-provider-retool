data "retool_ai_usage" "example" {
  start_date = "2026-01-01"
  end_date   = "2026-01-31"
  org_ids    = ["org_id1", "org_id2"]
}

output "ai_credits" {
  value = data.retool_ai_usage.example.ai_credits
}

output "byok_tokens" {
  value = data.retool_ai_usage.example.byok_tokens
}
