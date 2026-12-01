variable "aws_region" {
  type    = string
  default = "eu-central-1"
}

variable "github_repo" {
  description = "owner/repo biçiminde GitHub reposu"
  type        = string
  default     = "ruveyddaa/ecommerce-api-devops"
}

variable "github_branch" {
  description = "AWS'e push yapabilecek tek branch"
  type        = string
  default     = "master"
}

variable "services" {
  type    = list(string)
  default = ["customer-service", "order-service"]
}
