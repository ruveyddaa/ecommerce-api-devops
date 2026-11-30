# Tek Dockerfile, iki servis: hangi servisin build edileceğini SERVICE build-arg'ı seçer.
#   docker build --build-arg SERVICE=customer-service -t customer-service:dev .
#   docker build --build-arg SERVICE=order-service    -t order-service:dev .

# --- build aşaması ---
FROM golang:1.24-alpine AS build
ARG SERVICE
WORKDIR /src

# Önce sadece bağımlılıklar: go.mod değişmedikçe bu katman cache'ten gelir
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN if [ -z "$SERVICE" ]; then echo "HATA: --build-arg SERVICE=customer-service|order-service gerekli" && exit 1; fi \
 && CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app ./cmd/${SERVICE}

# --- çalışma aşaması ---
# distroless: shell, paket yöneticisi yok; sadece binary + CA sertifikaları
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /app /app
USER nonroot:nonroot
ENTRYPOINT ["/app"]
