# Практическое занятие 7 - Redis: set/get, TTL, простой кэш

**Выполнил:** Зайцев А. А., группа ЭФМО-02-26.

HTTP-сервер на `net/http` + клиент `github.com/redis/go-redis/v9`. Ручки
`/set`, `/get`, `/ttl` сохраняют строковые значения в Redis с TTL 10 секунд и
читают их обратно — базовый шаблон кэширования "проверь кэш → при промахе
сходи в БД".

## Требования

- Go 1.24+
- Redis 7.x (в стенде Redis 7.2.4 собран из исходного кода)

## Запуск

```bash
# 1) Redis на localhost:6379 (любой подходящий способ)
redis-server --port 6379

# 2) Сервер
go build -o bin/server ./cmd/server
PORT=8080 REDIS_ADDR=localhost:6379 ./bin/server

# 3) Проверка
curl 'http://localhost:8080/set?key=test&value=hello'
curl 'http://localhost:8080/get?key=test'
curl 'http://localhost:8080/ttl?key=test'

# тесты (без живого Redis - используется miniredis)
go test ./... -count=1
```

Переменные окружения:

- `PORT` - порт HTTP-сервера, по умолчанию `8080`;
- `REDIS_ADDR` - адрес Redis, по умолчанию `localhost:6379`.

## Маршруты

| Метод и путь | Параметры | Коды | Пример ответа |
| :--- | :--- | :--- | :--- |
| `GET /set` | `key`, `value` | 200, 400 | `OK: test=hello (TTL 10s)` |
| `GET /get` | `key` | 200, 400, 404 | `VALUE: test=hello` / `redis: nil` |
| `GET /ttl` | `key` | 200, 400 | `TTL for test: 10s` |

Ключ живёт 10 секунд (`SETEX`-подобное поведение), дальше Redis
автоматически его удаляет; повторный `GET` возвращает `redis: nil` (HTTP 404).

## Структура проекта

```text
pr7/
|-- cmd/server/main.go                    # net/http-сервер, ручки /set /get /ttl
|-- internal/cache/cache.go               # Cache: Set/Get/TTL над go-redis/v9
|-- internal/cache/cache_test.go          # miniredis-тест (без живого Redis)
|-- Makefile                              # цели build, test, vet
|-- README.md
`-- ЭФМО-02-26_ЗайцевАА_ТИП_ПР7.docx
```

Файл с тестами собран на `github.com/alicebob/miniredis/v2` — тест не
требует поднятого Redis.
