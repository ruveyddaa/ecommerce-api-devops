variable "aws_region" {
  type    = string
  default = "eu-north-1"
}

variable "github_repo" {
  description = "owner/repo biçiminde GitHub reposu"
  type        = string
  default     = "ruveyddaa/ecommerce-api-devops"
}

# Temmuz 2026'dan sonra açılan repolarda GitHub OIDC token'ının sub alanı
# isimlerin yanında değişmeyen numaralar taşıyor: repo:owner@OWNER_ID/repo@REPO_ID:...
# Bulmak için: curl -s https://api.github.com/repos/<owner>/<repo> | grep -m2 '"id"'
variable "github_owner_id" {
  description = "GitHub kullanıcı/organizasyon numarası"
  type        = string
  default     = "128253489"
}

variable "github_repo_id" {
  description = "GitHub repo numarası"
  type        = string
  default     = "1478445224"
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
