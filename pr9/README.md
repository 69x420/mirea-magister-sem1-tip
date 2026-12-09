# Практическое занятие 9 - Регистрация и вход пользователей (bcrypt)

**Выполнил:** Зайцев А. А., группа ЭФМО-02-26.

Сервис аутентификации на Go (`chi` + GORM): `POST /auth/register` регистрирует
пользователя (bcrypt-хэш пароля, стоимость 12), `POST /auth/login` проверяет пару
email+password и отвечает `{"status":"ok"}`. Сообщения об ошибках не раскрывают,
что именно не так ("invalid_credentials"); пароль хранится только в виде хэша.

## Требования

- Go 1.21+
- PostgreSQL 14+ (в стенде — PostgreSQL 16) либо `docker compose`
- curl (или Postman)

## Запуск

```bash
# 1) PostgreSQL на localhost:5432, база pz9
docker compose up -d          # postgres:16, postgres/postgres, база pz9
# либо локальный сервер: createdb pz9

# 2) Переменные окружения
export DB_DSN='postgres://postgres@127.0.0.1:5432/pz9?sslmode=disable'
# PowerShell: $env:DB_DSN = 'postgres://postgres@127.0.0.1:5432/pz9?sslmode=disable'

# 3) Миграция и запуск
go run ./cmd/api              # таблицы создаются через GORM AutoMigrate
```

Переменные окружения (см. `.env.example`; программа читает их из окружения,
не из файла):

- `DB_DSN` - строка подключения к PostgreSQL (обязательная);
- `BCRYPT_COST` - сложность bcrypt, по умолчанию `12` (допускаются 4-15);
- `APP_ADDR` - адрес HTTP-сервера, по умолчанию `:8080`.

## Примеры запросов

```bash
# Регистрация
curl -i -X POST http://localhost:8080/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"Secret123!"}'

# Повторная регистрация → 409
curl -i -X POST http://localhost:8080/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"AnotherPass1"}'

# Вход (верный)
curl -i -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"Secret123!"}'

# Вход (неверный) → 401
curl -i -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"wrong"}'
```

Windows (PowerShell): сойдёт и `curl.exe` (тот же синтаксис, что выше), и
`Invoke-RestMethod`:

```powershell
Invoke-RestMethod -Method Post -Uri http://localhost:8080/auth/register `
  -ContentType 'application/json' `
  -Body '{"email":"user@example.com","password":"Secret123!"}'

Invoke-WebRequest -Method Post -Uri http://localhost:8080/auth/login `
  -ContentType 'application/json' `
  -Body '{"email":"user@example.com","password":"Secret123!"}' | Select-Object StatusCode
```

Ответы:

| Операция | Коды | Пример |
| :--- | :--- | :--- |
| `POST /auth/register` | 201, 400, 409, 500 | `{"status":"ok","user":{"id":1,"email":"..."}}` |
| `POST /auth/login` | 200, 400, 401, 500 | `{"status":"ok","user":{...}}` / `{"error":"invalid_credentials"}` |

- Пароль короче 8 символов или пустой email → 400 (`email_required_and_password_min_8`).
- Email приводится к нижнему регистру и обрезается по пробелам перед сохранением.
- Повторный email → 409 (`email_taken`; уникальный индекс `users.email`,
  ограничение SQLSTATE 23505 переводится в `gorm.ErrDuplicatedKey`).

## Структура проекта

```text
pr9/
|-- cmd/api/main.go                       # точка входа, graceful shutdown
|-- internal/core/user.go                 # модель User (gorm)
|-- internal/repo/postgres.go             # Open: gorm + postgres, TranslateError
|-- internal/repo/user_repo.go            # AutoMigrate, Create, ByEmail
|-- internal/http/handlers/auth.go        # Register, Login, bcrypt
|-- internal/http/handlers/auth_test.go   # интеграционный тест (DB_DSN)
|-- internal/platform/config/config.go    # DB_DSN, BCRYPT_COST, APP_ADDR
|-- docker-compose.yml                    # postgres:16 (pz9)
|-- .env.example                          # справочник переменных окружения
|-- Makefile                              # цели run, build, test, vet
|-- README.md
`-- ЭФМО-02-26_ЗайцевАА_ТИП_ПР9.docx
```

## Проверка

```bash
go build ./...
go vet ./...
# интеграционный тест (чистит за собой записи pz9test-*@example.com)
export DB_DSN='postgres://postgres@127.0.0.1:5432/pz9?sslmode=disable'
go test ./... -count=1 -v
```

## Типовые проблемы

- `db connect: ... connection refused` — PostgreSQL не запущен или `DB_DSN`
  указывает не на тот порт/базу; проверьте `docker compose ps` (либо `pg_isready`).
- `migrate: ...` — нет прав на создание таблиц; нужен владелец базы `pz9`.
- `409 email_taken` при "свежей" регистрации — email уже был использован ранее;
  индексом уникален `users.email`, очистка: `DELETE FROM users WHERE email='...'`.
- Логин всегда 401 — убедитесь, что регистрировались с тем же нормализованным
  email (пробелы/регистр удаляются при регистрации и входе).
- Медленная регистрация/логин — уменьшите `BCRYPT_COST` для локальных опытов
  (например, до 10), но не ниже 10 в реальных системах.
