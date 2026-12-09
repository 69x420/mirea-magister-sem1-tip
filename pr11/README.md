# Практическое занятие 11 — Проектирование REST API (CRUD для заметок). Разработка на Go

**Выполнил:** Зайцев А. А., группа ЭФМО-02-26.

Сервис `notes-api`: RESTful CRUD API для управления заметками (`Note` с автоинкрементным `int64` ID, `title`, `content`, `createdAt`, `updatedAt`) на базе `chi` и потокобезопасного in-memory хранилища (`sync.RWMutex`).

## Структура проекта

```text
pr11/
|-- cmd/api/main.go                       # точка входа, graceful shutdown
|-- internal/core/note.go                 # доменная модель Note
|-- internal/core/service/note_service.go # бизнес-логика и валидация
|-- internal/http/router.go               # маршрутизация chi (/api/v1/notes)
|-- internal/http/handlers/notes.go       # HTTP-обработчики и JSON-ответы
|-- internal/repo/note_mem.go             # потокобезопасный in-memory репозиторий
|-- Makefile
|-- README.md
|-- go.mod
`-- go.sum
```

## Требования

- Go 1.24+
- `curl`, `jq` (для проверки запросов)

## Запуск

```bash
export APP_PORT=8080 # по умолчанию 8080
go run ./cmd/api     # или: make run / make build && ./bin/notes-api
```

Windows (PowerShell):

```powershell
$env:APP_PORT="8080"; go run ./cmd/api
```

## Примеры запросов

```bash
# Проверка работоспособности
curl -s http://localhost:8080/health | jq .

# Создание заметки (201 Created)
curl -s -i -X POST http://localhost:8080/api/v1/notes \
  -H 'Content-Type: application/json' \
  -d '{"title":"Первая заметка","content":"Текст заметки"}'

# Список заметок (200 OK)
curl -s http://localhost:8080/api/v1/notes | jq .

# Получение заметки по ID (200 OK)
curl -s http://localhost:8080/api/v1/notes/1 | jq .

# Частичное обновление (200 OK)
curl -s -X PATCH http://localhost:8080/api/v1/notes/1 \
  -H 'Content-Type: application/json' \
  -d '{"title":"Обновлённый заголовок"}' | jq .

# Удаление (204 No Content)
curl -s -i -X DELETE http://localhost:8080/api/v1/notes/1
```

## Тестирование

```bash
make test
make vet
```
