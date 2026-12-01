output "github_actions_role_arn" {
  description = "GitHub'a AWS_ROLE_ARN secret'ı olarak girilecek"
  value       = aws_iam_role.github_actions.arn
}

output "ecr_repository_urls" {
  value = { for k, r in aws_ecr_repository.svc : k => r.repository_url }
}
