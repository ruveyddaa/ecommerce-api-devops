# ECR = AWS'in Docker image deposu (Docker Hub'ın AWS'teki karşılığı).
# for_each: services listesindeki her isim için bir depo -> 2 depo
resource "aws_ecr_repository" "svc" {
  for_each             = toset(var.services)
  name                 = "ecommerce/${each.key}"
  image_tag_mutability = "MUTABLE"
  force_delete         = true # destroy sırasında içindeki image'larla birlikte silinsin

  image_scanning_configuration {
    scan_on_push = true # push edilen her image'da güvenlik açığı taraması
  }
}

# Sadece son 5 image'ı tut, eskileri otomatik sil (maliyet kontrolü)
resource "aws_ecr_lifecycle_policy" "svc" {
  for_each   = aws_ecr_repository.svc
  repository = each.value.name
  policy = jsonencode({
    rules = [{
      rulePriority = 1
      description  = "Keep last 5 images"
      selection = {
        tagStatus   = "any"
        countType   = "imageCountMoreThan"
        countNumber = 5
      }
      action = { type = "expire" }
    }]
  })
}
