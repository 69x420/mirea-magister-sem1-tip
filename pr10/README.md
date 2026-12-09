# Практическое занятие 10 - JWT-аутентификация и middleware (AuthN/AuthZ)

**Выполнил:** Зайцев А. А., группа ЭФМО-02-26.

Сервис `pz10-auth`: `POST /api/v1/login` выдаёт пару access (15 мин) + refresh
(7 дней) (HS256). Middleware `AuthN` проверяет `Authorization: Bearer <jwt>` и
кладёт клеймы в контекст; `AuthZRoles` — RBAC по роли. Дополнительно: refresh-механика
с in-memory blacklist отозванных refresh-токенов (`POST /api/v1/refresh`, ротация) и
правило ABAC (`user` видит `/api/v1/users/{id}` только с `{id} == sub`, `admin` — любым).

## Требования

- Go 1.21+
- curl, jq (для примеров)

## Запуск

```bash
export JWT_SECRET=dev-secret          # обязателен
export JWT_TTL=15m                    # access TTL, по умолчанию 15m
export JWT_REFRESH_TTL=168h           # refresh TTL, по умолчанию 7 дней
export APP_PORT=8080                  # по умолчанию 8080
go run ./cmd/server                   # или: make run / make build && ./bin/server
```

Windows (PowerShell):

```powershell
$env:JWT_SECRET="dev-secret"; $env:APP_PORT="8080"; go run ./cmd/server
```

Демо-пользователи (bcrypt-хэши создаются при старте): `admin@example.com` / `secret123`
(роль `admin`), `user@example.com` / `secret123` (роль `user`).

## Примеры запросов

```bash
# Логин → пара токенов
curl -s -X POST http://localhost:8080/api/v1/login \
  -H 'Content-Type: application/json' \
  -d '{"Email":"admin@example.com","Password":"secret123"}' | jq .

TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/login \
  -H 'Content-Type: application/json' \
  -d '{"Email":"admin@example.com","Password":"secret123"}' | jq -r .token)

# Профиль из клеймов
curl -s http://localhost:8080/api/v1/me -H "Authorization: Bearer $TOKEN" | jq .

# Только для admin → 200
curl -s -i http://localhost:8080/api/v1/admin/stats -H "Authorization: Bearer $TOKEN"

# Refresh: новая пара; старый refresh отзывается (повторно → 401 refresh_revoked)
NEW=$(curl -s -X POST http://localhost:8080/api/v1/refresh \
  -H 'Content-Type: application/json' -d "{\"refresh\":\"$REFRESH\"}")

# ABAC: user может только свой /users/2, чужой → 403
curl -s -i http://localhost:8080/api/v1/users/2 -H "Authorization: Bearer $UTOKEN"
```

## Эндпоинты

| Метод и путь | Доступ | Ответ |
| :--- | :--- | :--- |
| `POST /api/v1/login` | публичный | 200 `{"token","refresh_token"}` / 401 |
| `POST /api/v1/refresh` | публичный + refresh в теле | 200 новая пара / 401 `invalid_refresh` / `refresh_revoked` |
| `GET /api/v1/me` | access, роли admin,user | 200 профиль из клеймов |
| `GET /api/v1/users/{id}` | access; ABAC: user — только свой id | 200 / 403 / 404 |
| `GET /api/v1/admin/stats` | access, роль admin | 200 / 403 |

## Структура проекта

```text
pr10/
|-- cmd/server/main.go                 # точка входа
|-- internal/http/router.go            # chi + цепочка middleware
|-- internal/http/middleware/authn.go  # JWT-аутентификация (Bearer → клеймы в context)
|-- internal/http/middleware/authz.go  # RBAC (AuthZRoles)
|-- internal/core/user.go              # доменная модель
|-- internal/core/service.go           # login, refresh, me, admin/stats, users/{id} (ABAC)
|-- internal/repo/user_mem.go          # in-memory пользователи (bcrypt-хэши)
|-- internal/repo/blacklist.go         # in-memory blacklist отозванных refresh-токенов
|-- internal/platform/jwt/jwt.go       # HS256: Sign(access|refresh), Parse (typ/iss/aud)
|-- internal/platform/config/config.go # JWT_SECRET, JWT_TTL, JWT_REFRESH_TTL, APP_PORT
|-- Makefile  .env.example  README.md
`-- ЭФМО-02-26_ЗайцевАА_ТИП_ПР10.docx
```

## Проверка

```bash
go build ./...
go vet ./...
go run ./cmd/server &   # см. примеры выше
```

## Типовые проблемы

- `JWT_SECRET is required` — задайте секрет: `export JWT_SECRET=...` (в Git секреты не коммитим).
- 401 на защищённых маршрутах — проверьте схему `Authorization: Bearer <jwt>` и что токен не истёк (`JWT_TTL`).
- 403 на `/admin/stats` — токен роли `user`; для `/api/v1/admin/stats` нужна роль `admin`.
- `refresh_revoked` — этот refresh уже использовался (ротация); выполните `/api/v1/login` заново.
- Часовой пояс/exp: при рассинхроне часов добавьте leeway в парсер (не включено в учебный код).
