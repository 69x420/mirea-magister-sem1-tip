# Практическое занятие 8 - Работа с MongoDB: подключение, коллекции, CRUD

**Выполнил:** Зайцев А. А., группа ЭФМО-02-26.

REST API на Go (`chi` + официальный драйвер `go.mongodb.org/mongo-driver`) с
коллекцией `notes` в MongoDB: создание, список с поиском по заголовку и
пагинацией, чтение, частичное обновление, удаление. Уникальный индекс по
`title`, таймауты на всех операциях, HTTP 409 при дублировании `title`.

## Требования

- Go 1.21+
- MongoDB 7 (через `docker compose` либо локальная установка) или mongosh
- curl (или Postman)

## Запуск

```bash
# 1) MongoDB на localhost:27017
docker compose up -d

# 2) API на :8080 (API читает переменные окружения; значения по умолчанию
#    совпадают с docker-compose.yml, поэтому отдельно задавать их не нужно)
go run ./cmd/api
```

Переменные окружения (при необходимости переопределить):

- `MONGO_URI` - строка подключения, по умолчанию `mongodb://root:secret@localhost:27017/?authSource=admin`;
- `MONGO_DB` - имя базы, по умолчанию `pz8`;
- `HTTP_ADDR` - адрес HTTP-сервера, по умолчанию `:8080`.

`.env.example` приведён как справочник по переменным (логин и пароль совпадают с
`docker-compose.yml`). Программа читает переменные из окружения, а не из файла;
чтобы значения подхватились, задайте их в оболочке: в bash — `export MONGO_URI=...`,
в PowerShell — `$env:MONGO_URI = '...'`. `.env` в `.gitignore` и не коммитится.

## Примеры запросов

```bash
# Создать заметку
curl -s -X POST http://localhost:8080/api/v1/notes \
  -H "Content-Type: application/json" \
  -d '{"title":"First note","content":"Hello Mongo!"}'

# Список (поиск по подстроке заголовка, пагинация)
curl -s "http://localhost:8080/api/v1/notes?limit=5&skip=0&q=first"

# Получить по id
curl -s http://localhost:8080/api/v1/notes/<id>

# Частично обновить
curl -s -X PATCH http://localhost:8080/api/v1/notes/<id> \
  -H "Content-Type: application/json" \
  -d '{"content":"Updated content"}'

# Удалить
curl -i -X DELETE http://localhost:8080/api/v1/notes/<id>
```

Windows (PowerShell): используйте `curl.exe` (он входит в состав Windows 10/11) —
тогда синтаксис полностью совпадает с примерами выше. Либо нативный
`Invoke-RestMethod`:

```powershell
# Создать заметку
Invoke-RestMethod -Method Post -Uri http://localhost:8080/api/v1/notes `
  -ContentType 'application/json' `
  -Body '{"title":"First note","content":"Hello Mongo!"}'

# Список
Invoke-RestMethod -Uri 'http://localhost:8080/api/v1/notes?limit=5&skip=0&q=first'

# Получить по id
Invoke-RestMethod -Uri http://localhost:8080/api/v1/notes/<id>

# Частично обновить
Invoke-RestMethod -Method Patch -Uri http://localhost:8080/api/v1/notes/<id> `
  -ContentType 'application/json' `
  -Body '{"content":"Updated content"}'

# Удалить (вернёт пустое тело и код 204)
Invoke-WebRequest -Method Delete -Uri http://localhost:8080/api/v1/notes/<id> | Select-Object StatusCode
```

Ответы:

| Операция | Коды | Пример |
| :--- | :--- | :--- |
| `POST /api/v1/notes` | 201, 400, 409 | `{"id":"...","title":"First note",...}` |
| `GET /api/v1/notes?q=&limit=&skip=` | 200 | `[{"id":...}]` |
| `GET /api/v1/notes/{id}` | 200, 404 | `{"id":"..."}` |
| `PATCH /api/v1/notes/{id}` | 200, 400, 404, 409 | `{"id":"...","updatedAt":"..."}` |
| `DELETE /api/v1/notes/{id}` | 204, 404 | пустое тело |
| `GET /health` | 200 | `{"status":"ok"}` |

Повторное создание заметки с тем же `title` возвращает HTTP 409 — срабатывает
уникальный индекс `title_1` в коллекции `notes`. Некорректный `id`
(шестнадцатеричная строка не из 24 символов) маппится на HTTP 404.

## Структура проекта

```text
pr8/
|-- cmd/api/main.go                       # точка входа, /health, /api/v1/notes
|-- internal/db/mongo.go                  # ConnectMongo: dial 10s, ping 3s
|-- internal/notes/model.go               # Note (bson/json-теги)
|-- internal/notes/repo.go                # Repo: CRUD + уникальный индекс title
|-- internal/notes/handler.go             # HTTP-обработчики, chi-маршрутизация
|-- internal/notes/repo_test.go           # интеграционный тест (MONGO_URI)
|-- docker-compose.yml                    # mongo:7, root/secret, volume mongo_data
|-- .env.example                          # MONGO_URI, MONGO_DB=pz8, HTTP_ADDR
|-- Makefile                              # цели build, test, vet
|-- README.md
`-- ЭФМО-02-26_ЗайцевАА_ТИП_ПР8.docx
```

## Проверка

```bash
go build ./...
go vet ./...
# интеграционный тест (поднимет временную базу pz8_test_* и удалит её после себя)
MONGO_URI=mongodb://root:secret@localhost:27017/?authSource=admin go test ./... -count=1 -v
```

В Windows (PowerShell) переменную задают так:

```powershell
$env:MONGO_URI = 'mongodb://root:secret@localhost:27017/?authSource=admin'
go test ./... -count=1 -v
# аналогично можно переопределить и переменные для запуска API, например:
$env:HTTP_ADDR = ':8080'; go run ./cmd/api
```

## Типовые проблемы

- `connection refused` / `i/o timeout` — контейнер с MongoDB не запущен или
  порт 27017 не проброшен: `docker compose up -d`, `docker compose ps`.
- Ошибка аутентификации — в `MONGO_URI` используйте `?authSource=admin` и
  учётные данные `root`/`secret` из `docker-compose.yml`.
- `duplicate key error` — сработал уникальный индекс по `title`; API вернёт
  HTTP 409 при создании/обновлении.
- `not_found` при корректном на вид `id` — проверьте длину (24 hex-символа) и
  существование документа.
- Пустой список при `?q=` — поиск регистронезависимый (`$regex` + `i`), но по
  подстроке заголовка; проверьте саму подстроку.

## Звёздочка (по желанию)

Можно добавить: текстовый индекс и `$text:{$search:...}` вместо regex;
TTL-индекс по полю `expiresAt`; курсорную пагинацию (`after=<ObjectID>`);
агрегацию со статистикой заметок.
