# shortener

Микросервисный URL-shortener на Go: REST-шлюз + gRPC-сервис, с кэшированием в Redis и хранением в MongoDB.

## Архитектура

```
клиент → gateway (REST, chi) → shortener (gRPC) → MongoDB (хранение)
                                                  → Redis (кэш, TTL 24ч)
```

Два независимых сервиса, каждый со своим Dockerfile — их можно собирать,
масштабировать и деплоить отдельно друг от друга.

## Стек

Go · REST API · gRPC · MongoDB · Redis · Docker · Kubernetes (манифесты для
локального кластера, например minikube)

## Запуск локально

```bash
docker-compose up --build
```

- `POST http://localhost:8080/shorten` с телом `{"url": "https://example.com"}`
  вернёт `{"short_code": "..."}`
- `GET http://localhost:8080/{short_code}` — редирект на оригинальный URL

## Генерация gRPC-кода

Контракт описан в `proto/shortener/shortener.proto`. Сгенерировать Go-код
из него:

```bash
make proto
```

Требует установленных `protoc`, `protoc-gen-go`, `protoc-gen-go-grpc`.

## Тесты

```bash
go test ./...
```

## Kubernetes

Манифесты в `k8s/` — для деплоя в кластер:

```bash
kubectl apply -f k8s/
```

Образы собираются автоматически через GitHub Actions и публикуются в GHCR:
- `ghcr.io/vladimirsharipov/shortener-gateway:latest`
- `ghcr.io/vladimirsharipov/shortener-shortener:latest`

После первого push в `main` сделай пакеты публичными в GitHub → Packages,
либо добавь `imagePullSecrets` для приватного доступа.

Gateway доступен через NodePort на порту 8080.
