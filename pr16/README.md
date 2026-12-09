# ПЗ №16 — Интеграционное тестирование API (Docker + Postgres)

Минимальный REST API для заметок (`/notes`) на Go + Gin + PostgreSQL (`database/sql`) с интеграционными тестами.

## Структура

```text
pr16/
├── cmd/api/main.go
├── internal/
│   ├── db/migrate.go
│   ├── httpapi/handlers.go
│   ├── models/note.go
│   ├── repo/postgres.go
│   └── service/service.go
├── integration/
│   ├── notes_integration_test.go      # вариант A: DB_DSN (docker-compose)
│   └── notes_tc_integration_test.go   # вариант B: testcontainers-go (build tag testcontainers)
├── docker-compose.yml
├── Makefile
├── go.mod
├── go.sum
└── README.md
```

## Требования

- Go 1.22+ (в `go.mod` указана версия 1.24.0)
- Docker Engine и Docker Compose v2 (`docker compose`) — для вариантов A и B
- Доступ к интернету при первом запуске: загрузка зависимостей Go и Docker-образов (`postgres:16`, служебный образ testcontainers)

## Что проверяется

- `POST /notes` — создание заметки (201, JSON с `id`).
- `GET /notes/:id` — получение заметки (200) / 404 для несуществующей.
- `GET /notes` — список заметок.
- `PUT /notes/:id` — обновление заметки.
- `DELETE /notes/:id` — удаление (204, затем 404 при повторном GET).
- Ошибки: некорректный JSON / пустой `title` -> 400.

Тесты проверяют связку HTTP -> handler -> service -> repository -> реальная PostgreSQL. Перед каждым тестом таблица `notes` очищается (`TRUNCATE ... RESTART IDENTITY`).

## Вариант A: docker-compose

Поднять тестовую БД:

```bash
make up
# или
docker compose up -d
```

Запустить интеграционные тесты:

```bash
make test
# или
DB_DSN="postgres://test:test@localhost:54321/notes_test?sslmode=disable" go test -v ./integration/...
```

Проверить состояние контейнера:

```bash
docker compose ps
docker compose logs -f pg
```

Остановить и удалить контейнер с volume:

```bash
make down
# или
docker compose down -v
```

## Вариант B: testcontainers-go

Тест поднимает PostgreSQL-контейнер сам (требуется Docker). Запуск:

```bash
go test -v -tags=testcontainers ./integration/...
# или
make test-tc
```

## Запуск API локально

```bash
make up
make run
# сервер слушает :8080, использует DB_DSN из Makefile
```

Пример запроса:

```bash
curl -s -X POST http://localhost:8080/notes \
  -H 'Content-Type: application/json' \
  -d '{"title":"Hello","content":"World"}'
```

## Типовые проблемы

- Тесты пропускаются с сообщением `DB_DSN not set (use 'make up' and 'make test')` — переменная `DB_DSN` не задана: сначала `make up`, затем `make test`.
- `dial tcp 127.0.0.1:54321: connect: connection refused` — контейнер с БД не запущен или ещё не готов: проверьте `docker compose ps` (статус `healthy`) и повторите.
- `Bind for 0.0.0.0:54321 failed: port is already allocated` — порт занят другим процессом: измените проброс порта в `docker-compose.yml` и DSN в `Makefile`.
- `pq: password authentication failed for user "test"` — логин и пароль в `DB_DSN` не совпадают с `docker-compose.yml` (`test`/`test`).
- `make test-tc` завершается ошибкой подключения к Docker — демон Docker не запущен; вариант B требует рабочего Docker.
- `missing go.sum entry` после добавления зависимости — выполните `go mod tidy`.
