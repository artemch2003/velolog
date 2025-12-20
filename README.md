# Velolog

Монорепозиторий с двумя Go‑сервисами:

- **`activity-service`** — приём/хранение активностей (Postgres), кэш/идемпотентность (Redis), публикация событий в Kafka.
- **`analytics-service`** — аналитика/дашборд/план по данным активностей; читает события из Kafka, использует Postgres/Redis.

Оба сервиса поднимают:

- **gRPC** (внутренний транспорт)
- **HTTP (gRPC‑Gateway)** + **Swagger UI**

## Быстрый старт (локально)

### 1) Поднять инфраструктуру

В корне репозитория:

```bash
make up
```

Поднимется:

- Postgres: `localhost:56432` (user/pass/db: `admin/admin/artem`)
- Redis: `localhost:6380`
- Kafka: `localhost:19092`
- Kafka UI: `http://localhost:8090`
- Kafka topics создаются init‑контейнером: `activity.upsert`, `activity.dlq`

Остановить:

```bash
make down
```

### 2) Запустить сервисы

В отдельных терминалах:

```bash
make -C activity-service run
```

```bash
make -C analytics-service run
```

## Порты и Swagger

### `activity-service`

- **gRPC**: `localhost:50061`
- **HTTP (Gateway)**: `http://localhost:8080`
- **Swagger JSON**: `http://localhost:8080/swagger.json`
- **Swagger UI**: `http://localhost:8080/docs/index.html`

### `analytics-service`

- **gRPC**: `localhost:50062`
- **HTTP (Gateway)**: `http://localhost:8081`
- **Swagger JSON**: `http://localhost:8081/swagger.json`
- **Swagger UI**: `http://localhost:8081/docs/index.html`

## Конфигурация

Сервисы читают конфиг из YAML, путь передаётся через env‑переменную **`configPath`**.
По умолчанию `make run` уже выставляет:

- `configPath=./config.yaml`
- `swaggerPath=./internal/pb/swagger/.../*.swagger.json`

Файлы конфигурации:

- `activity-service/config.yaml`
- `analytics-service/config.yaml`

## Генерация API (proto → gRPC / Gateway / OpenAPI)

Если меняете `.proto`, в директории сервиса:

```bash
make -C activity-service generate-api
make -C analytics-service generate-api
```

Скрипты генерации лежат в:

- `activity-service/scripts/generate.sh`
- `analytics-service/scripts/generate.sh`

### Требования к тулчейну генерации

Для `generate-api` нужны `protoc` и плагины:

- `protoc-gen-go`
- `protoc-gen-go-grpc`
- `protoc-gen-grpc-gateway`
- `protoc-gen-openapiv2`

## Тесты

Запуск unit‑тестов с покрытием:

```bash
make -C activity-service cov
make -C analytics-service cov
```

## Полезные заметки

- **Go workspace**: используется `go.work` (см. версию Go в файле `go.work`).
- Если Swagger не открывается, проверьте что файл по `swaggerPath` существует (он должен быть сгенерен `generate-api`).




