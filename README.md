# E-Commerce API: Go Microservices on Kubernetes

[![CI/CD](https://github.com/ruveyddaa/ecommerce-api-devops/actions/workflows/ci-cd.yml/badge.svg)](https://github.com/ruveyddaa/ecommerce-api-devops/actions/workflows/ci-cd.yml)

Customer ve Order servislerinden oluşan Go/Echo mikroservis API'si. GitHub Actions ile CI/CD, Kubernetes üzerinde çalışma ve Terraform ile kurulmuş AWS altyapısı.

## Mimari

```mermaid
flowchart LR
    dev[Geliştirici] -->|git push| gh[GitHub]
    gh --> ci[GitHub Actions<br/>vet · test · build]
    ci -->|OIDC ile geçici yetki<br/>statik anahtar yok| iam[AWS IAM Role]
    ci -->|SHA etiketli image| ecr[(Amazon ECR<br/>customer / order)]
    tf[Terraform] -.->|kurar| ecr
    tf -.->|kurar| iam

    subgraph kind[Kubernetes kind, lokal]
        cs[customer-service x2<br/>:8001] --> db[(MongoDB)]
        os[order-service x2<br/>:8002] --> db
        os -->|http://customer-service:8001| cs
    end
```

- **customer-service** (8001): kayıt, giriş (JWT), müşteri CRUD
- **order-service** (8002): sipariş oluşturma, kargo/teslim/iptal, rol bazlı fiyatlandırma. Müşteri bilgisini customer-service'ten HTTP ile alır.
- İki servis aynı Go modülünü paylaşır. Her birinin kendi giriş noktası (`cmd/<servis>`) ve kendi image'ı vardır.

## Teknolojiler

Go, Echo, MongoDB, JWT, Docker (multi-stage, distroless), Kubernetes (kind), GitHub Actions, Terraform, AWS (ECR, IAM, OIDC)

## Proje Yapısı

```
cmd/customer-service/   customer servisinin main'i
cmd/order-service/      order servisinin main'i
CustomerService/        customer handler, service, repository
OrderService/           order handler, service, repository
pkg/                    ortak kod: auth, middleware, server, health, client
k8s/                    Kubernetes manifestleri
terraform/              AWS altyapısı (ECR + GitHub OIDC rolü)
.github/workflows/      CI/CD pipeline
```

## CI/CD Akışı

| Olay | Çalışanlar |
|---|---|
| Pull request | `go vet` + `go test -race` → iki servisin Docker build'i (push yok) |
| `master`'a push | yukarıdakiler + image'lar commit SHA ve `latest` etiketiyle ECR'a push |

- Build job'ları `needs: test` ile testlere bağlı: test kırmızıysa image üretilmez.
- GitHub Actions AWS'e **OIDC** ile bağlanır, repoda hiçbir AWS anahtarı yok. IAM rolünün trust policy'si sadece bu reponun `master` branch'ine izin verir.
- Workflow varsayılan olarak sadece `contents: read` yetkisiyle çalışır (least privilege).

## Lokal Çalıştırma

### Docker Compose

```bash
cp .env.example .env          # JWT_SECRET'ı değiştir: openssl rand -hex 32
docker compose up --build -d
curl localhost:8001/health    # {"status":"ok"}
```

### Kubernetes (kind)

```bash
kind create cluster --name ecommerce
docker build --build-arg SERVICE=customer-service -t customer-service:dev .
docker build --build-arg SERVICE=order-service    -t order-service:dev .
kind load docker-image customer-service:dev order-service:dev --name ecommerce

kubectl apply -f k8s/00-namespace.yaml
kubectl -n ecommerce create secret generic app-secrets \
  --from-literal=JWT_SECRET="$(openssl rand -hex 32)"
kubectl apply -f k8s/

kubectl -n ecommerce get pods
kubectl -n ecommerce port-forward svc/customer-service 8001:8001
```

Swagger: http://localhost:8001/swagger/index.html

Manifestlerde readiness/liveness probe'ları (`/health`), CPU/RAM limitleri, ConfigMap ve Secret ile konfigürasyon var. Servisler birbirini Kubernetes DNS adıyla (`customer-service:8001`) buluyor.

## Altyapı (Terraform)

```bash
cd terraform
terraform init
terraform plan
terraform apply
terraform output -raw github_actions_role_arn   # GitHub secret: AWS_ROLE_ARN
```

Kurulanlar: iki ECR deposu (push'ta güvenlik taraması, son 5 image'ı tutan lifecycle policy), GitHub OIDC provider ve sadece bu iki depoya push yetkisi olan IAM rolü.

Kapatmak için: `terraform destroy` ve `kind delete cluster --name ecommerce`

## Testler

```bash
go vet ./...
go test ./... -race -cover
```

## AI Destekli Geliştirme

Bu projenin DevOps kısmı Claude ile birlikte, adım adım geliştirildi:

- Monolitik `main.go`'yu iki ayrı servise bölme planı, multi-stage Dockerfile, Kubernetes manifestleri ve Terraform modüllerinin ilk taslakları
- Hataların loglardan teşhisi, örneğin:
  - Pod'ların `CreateContainerConfigError` vermesi → eksik Kubernetes Secret
  - `terraform apply`'da ECR için `explicit deny in a service control policy` → yeni AWS hesabının ana bölgeye kilitli olması, bölgeyi `eu-north-1` yapmak
  - GitHub Actions'ta `Not authorized to perform sts:AssumeRoleWithWebIdentity` → GitHub'ın 2026'da yeni repolar için OIDC `sub` claim'ine değişmeyen owner/repo ID'leri eklemesi, trust policy'yi buna göre güncellemek
- Üretilen her dosya satır satır incelendi, anlaşılmayan kısımlar sorularak öğrenildi.

## Bilinen Kısıtlar ve Sonraki Adımlar

- **MongoDB `emptyDir` kullanıyor:** pod silinince veri gider. Gerçek ortamda StatefulSet + PersistentVolume veya MongoDB Atlas / DocumentDB.
- **Terraform state lokal:** takım çalışması için S3 + DynamoDB (lock) backend.
- **CD adımı yok:** ECR'daki image'lar henüz bir cluster'a otomatik deploy edilmiyor. Sonraki adım ArgoCD veya EKS.
- **Graceful shutdown yok:** servisler SIGTERM'de yarım kalan istekleri beklemeden kapanıyor.
- **Test kapsamı düşük:** handler ve service katmanları için mock'lu testler eklenebilir.

## API Endpoint'leri

### Customer Servisi

| HTTP | Endpoint | Açıklama |
|---|---|---|
| POST | /customer/create | Yeni kullanıcı oluştur |
| POST | /customer/login | Kullanıcı girişi (JWT) |
| GET | /customer/:id | ID'ye göre kullanıcı |
| GET | /customer/email/:email | Email'e göre kullanıcı (yetkili) |
| PUT | /customer/:id | Kullanıcıyı güncelle |
| DELETE | /customer/:id | Kullanıcıyı sil |
| GET | /customer/list | Tüm kullanıcılar |
| GET | /customer/verify | JWT doğrulama |

### Order Servisi

| HTTP | Endpoint | Açıklama |
|---|---|---|
| POST | /order | Yeni sipariş |
| GET | /order/:id | ID'ye göre sipariş |
| PATCH | /order/:id/ship | Kargoya ver |
| PATCH | /order/:id/deliver | Teslim et |
| DELETE | /order/cancel/:id | İptal et |
| GET | /order/list | Tüm siparişler |

### Uygulama Katmanı

- **Middleware:** Authentication, rol bazlı Authorization, Correlation ID, Logging, Recovery, merkezi Error Handling, Role Routing
- **Validation:** kayıt, giriş ve sipariş isteklerinde doğrulama
- **Hata yapısı:** kendi error paketi, detaylı mesaj ve HTTP durum kodları
