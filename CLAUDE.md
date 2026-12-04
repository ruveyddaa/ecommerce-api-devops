# CLAUDE.md

AI asistanının bu repoda çalışırken uyacağı kurallar.

## Proje
- Go 1.24, tek modül (`tesodev-korpes`), iki servis:
  - customer-service → `cmd/customer-service`, port 8001
  - order-service → `cmd/order-service`, port 8002, customer'a `CUSTOMER_SERVICE_URL` ile gider
- Ortam değişkenleri: `PORT`, `MONGO_URL`, `JWT_SECRET`, `CUSTOMER_SERVICE_URL`
- Tek Dockerfile: `docker build --build-arg SERVICE=<servis> .`
- AWS bölgesi: `eu-north-1` (hesap bu bölgeye kilitli)
- Ana branch: `master`

## Kurallar
- Secret'ları (JWT, AWS anahtarları, .env) asla dosyaya yazma veya commit'leme.
- `/health` auth'suz kalmalı (`pkg/skipper.go`); Kubernetes probe'ları buna bağlı.
- Terraform'da her değişiklikten önce `terraform plan` çıktısını göster, `apply`'ı kullanıcı onaylasın.
- OIDC trust policy'deki `sub` koşulu GitHub'ın immutable formatını kullanır: `repo:owner@OWNER_ID/repo@REPO_ID:ref:refs/heads/master`.
- Her değişiklikten sonra: `go vet ./... && go test ./... -race`.
- Commit mesajları: `feat:`, `fix:`, `ci:`, `infra:`, `k8s:`, `docs:`, `chore:`.
