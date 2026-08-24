# go-microservices

Учебный проект на Go, демонстрирующий взаимодействие микросервисов через асинхронный обмен сообщениями. Пользователь регистрируется в `auth-service`, который публикует событие в RabbitMQ, а `notifications-service` подхватывает его и обрабатывает уведомление.

## Архитектура

```
                      ┌──────────────────┐
   HTTP (REST)        │                  │
  ────────────────▶   │   auth-service   │
  /api/v1/auth/*      │   (Echo, :8880)  │
                      │                  │
                      └────────┬─────────┘
                               │ publish
                               │ exchange: notifications
                               │ routing key: user.registered
                               ▼
                      ┌──────────────────┐
                      │     RabbitMQ     │
                      │   (:5672/:15672) │
                      └────────┬─────────┘
                               │ consume
                               │ queue: notifications.user.registered
                               ▼
                      ┌────────────────────────┐
                      │  notifications-service  │
                      │   (consumer, без HTTP)  │
                      └────────────────────────┘
```

- **auth-service** — REST API для регистрации и входа. При успешной регистрации публикует событие `user.registered` в RabbitMQ.
- **notifications-service** — фоновый consumer. Слушает очередь и обрабатывает уведомления о новых пользователях.
- **RabbitMQ** — брокер сообщений (direct exchange), обеспечивает слабую связанность сервисов.

## Технологии

| Назначение            | Библиотека / инструмент                    |
| --------------------- | ------------------------------------------ |
| Язык                  | Go 1.25+                                    |
| HTTP-фреймворк        | [Echo v4](https://echo.labstack.com/)      |
| Брокер сообщений      | RabbitMQ + `rabbitmq/amqp091-go`           |
| JWT                   | `golang-jwt/jwt/v5` (HS256, TTL 24 часа)   |
| Хеширование паролей   | `golang.org/x/crypto/bcrypt`               |
| Конфигурация          | `ilyakaznacheev/cleanenv` (YAML)           |
| Логирование           | `log/slog` (структурные логи)              |
| Тесты                 | `stretchr/testify`                         |
| Контейнеризация       | Docker, Docker Compose                     |

## Структура проекта

```
.
├── docker-compose.yml          # auth-service + notifications-service + RabbitMQ
├── auth-service/
│   ├── cmd/auth-service/       # точка входа (main.go)
│   ├── config/                 # загрузка и файлы конфигурации
│   ├── internal/
│   │   ├── broker/             # обёртка над RabbitMQ (publish)
│   │   ├── delivery/rest/      # HTTP-хендлеры (Echo)
│   │   ├── model/              # модели User, Claims, DTO
│   │   ├── service/            # бизнес-логика: auth + JWT
│   │   └── storage/            # in-memory хранилище пользователей
│   └── pkg/
│       ├── logger/             # настройка slog
│       └── response/           # единый формат ответов
└── notifications-service/
    ├── cmd/notifications-service/  # точка входа (consumer)
    ├── config/
    ├── internal/broker/            # обёртка над RabbitMQ (consume)
    └── pkg/logger/
```

## Требования

- [Go 1.25+](https://go.dev/dl/) — для локального запуска
- [Docker](https://docs.docker.com/get-docker/) и Docker Compose — для запуска в контейнерах

## Быстрый старт (Docker Compose)

Поднимает оба сервиса и RabbitMQ одной командой:

```bash
docker compose up --build
```

После запуска будут доступны:

- **auth-service** — `http://localhost:8880`
- **RabbitMQ Management UI** — `http://localhost:15672` (логин/пароль: `guest` / `guest`)

## Конфигурация

Настройки задаются в `config/config.yaml` каждого сервиса.

**auth-service:**

```yaml
app:
  name: auth-service
  version: 1.0.0
  stage: dev        # dev → DEBUG, prod → WARN, иначе INFO

server:
  host: 0.0.0.0
  port: 8880

rabbitmq:
  url: "amqp://guest:guest@rabbitmq:5672/"

jwt:
  secret_key: <your-secret>   # обязательно смените в проде
```

**notifications-service:**

```yaml
app:
  name: notification-service
  version: 1.0.0
  stage: dev

rabbitmq:
  url: "amqp://guest:guest@rabbitmq:5672/"
```

## API

Префикс: `/api/v1`

### `GET /health`

Проверка доступности сервиса.

```bash
curl http://localhost:8880/api/v1/health
# → ok
```

### `POST /auth/register`

Регистрирует пользователя, возвращает данные пользователя и JWT-токен. Пароль хешируется через bcrypt, публикуется событие `user.registered`.

```bash
curl -X POST http://localhost:8880/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email": "user@example.com", "password": "password123"}'
```

Ответ `201 Created`:

```json
{
  "data": {
    "user": {
      "id": "1",
      "email": "user@example.com",
      "created_at": "2026-08-17T12:00:00Z",
      "updated_at": "2026-08-17T12:00:00Z"
    },
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
  }
}
```

### `POST /auth/login`

Аутентифицирует пользователя и возвращает новый JWT-токен.

```bash
curl -X POST http://localhost:8880/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email": "user@example.com", "password": "password123"}'
```

Ответ `200 OK` — той же структуры, что и при регистрации. При неверных данных — `401 Unauthorized`.

## Поток событий

1. Клиент вызывает `POST /api/v1/auth/register`.
2. `auth-service` сохраняет пользователя и публикует сообщение в exchange `notifications` с routing key `user.registered` (тело — email пользователя).
3. `notifications-service` получает сообщение из очереди `notifications.user.registered` и обрабатывает его (сейчас — логирование, точка расширения для реальной отправки писем).

Если публикация в RabbitMQ не удалась, регистрация всё равно завершается успешно (событие некритично для основного сценария).

## Тестирование

Юнит-тесты покрывают слои `service` и `storage` в `auth-service`:

```bash
cd auth-service
go test ./...
```

Проверяются: успешная регистрация и вход, уникальность ID, корректность хеширования пароля bcrypt, а также устойчивость регистрации к сбою брокера сообщений.

