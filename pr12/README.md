# Практическое занятие 12 — Подключение Swagger/OpenAPI. Автоматическая генерация документации

**Выполнил:** Зайцев А. А., группа ЭФМО-02-26.

Сервис `notes-api` из ПЗ 11, дополненный автогенерацией OpenAPI-документации по подходу **code-first** (`swaggo/swag` + `http-swagger`) и публикацией интерактивного Swagger UI по адресу `GET /docs/index.html`. Также настроена схема безопасности `BearerAuth` (`Authorization: Bearer <token>`).

## Структура проекта

```text
pr12/
|-- cmd/api/main.go                       # точка входа, верхнеуровневые @-аннотации
|-- docs/                                 # автогенерируемая спецификация OpenAPI
|   |-- docs.go
|   |-- swagger.json
|   `-- swagger.yaml
|-- internal/core/note.go                 # модели Note, NoteCreate, NoteUpdate
|-- internal/core/service/note_service.go # бизнес-логика и валидация
|-- internal/http/router.go               # маршрутизация chi + /docs/*
|-- internal/http/handlers/notes.go       # HTTP-обработчики с godoc-аннотациями
|-- internal/repo/note_mem.go             # потокобезопасный in-memory репозиторий
|-- Makefile
|-- README.md
|-- go.mod
`-- go.sum
```

## Требования

- Go 1.24+
- `swag` v1.8.1 (`go install github.com/swaggo/swag/cmd/swag@v1.8.1`)
- `curl`, `jq` (для проверки запросов)

## Генерация документации и запуск

```bash
make swagger          # генерация docs/docs.go, docs/swagger.json, docs/swagger.yaml
export APP_PORT=8080  # по умолчанию 8080
make run              # или: make build && ./bin/notes-api
```

Спецификация сгенерирована `swag` v1.8.1: более новые версии формируют другой `docs/docs.go`.

После запуска откройте в браузере: `http://localhost:8080/docs/index.html`

## Примеры проверки

```bash
# Проверка спецификации OpenAPI (JSON)
curl -s http://localhost:8080/docs/doc.json | jq '{openapi: .swagger, title: .info.title, paths: (.paths | keys)}'

# Проверка HTML-страницы Swagger UI
curl -s -i http://localhost:8080/docs/index.html | head -6
```
