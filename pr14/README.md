# Практическое занятие 14 — Оптимизация запросов к БД. Использование connection pool

**Выполнил:** Зайцев А. А., группа ЭФМО-02-26.

Демонстрационный проект на Go (`database/sql` + `go-sqlite3`) с настройкой пула подключений (`SetMaxOpenConns`, `SetMaxIdleConns`, `SetConnMaxLifetime`, `SetConnMaxIdleTime`), планами выполнения `EXPLAIN QUERY PLAN` до и после создания индекса `idx_notes_created_id`, бенчмарками `OFFSET` vs `Keyset` и `N+1` vs `Batch IN (...)`, а также HTTP API и генератором нагрузки для замера RPS, p95/p99 и доли ошибок.

## Структура проекта

```text
pr14/
|-- cmd/api/main.go          # HTTP API: /notes, /notes/by-ids, /stats, /health
|-- cmd/demo/main.go         # демонстрация EXPLAIN QUERY PLAN и Pool Stats
|-- cmd/loadtest/main.go     # генератор нагрузки: RPS, p50/p95/p99, error rate
|-- internal/db/
|   |-- pool.go              # настройка connection pool и схема БД
|   |-- queries.go           # OFFSET, Keyset, N+1, Batch IN, EXPLAIN
|   `-- queries_test.go      # тесты и бенчмарки
|-- Makefile
|-- README.md
|-- go.mod
`-- go.sum
```

## Запуск и бенчмарки

```bash
make build && ./bin/db-opt-demo
make test
make bench
```

## HTTP API и нагрузочный тест

```bash
make build
./bin/notes-api -index=true -max-open=20 -max-idle=10 &   # сервер на :8080
./bin/loadtest -url "http://127.0.0.1:8080/notes?mode=keyset&seen_at=2026-01-01T00:33:21Z&seen_id=2001&limit=20" \
    -stats http://127.0.0.1:8080/stats -c 50 -d 15s
```

Эндпоинты:

- `GET /notes?mode=offset&offset=8000&limit=20` — пагинация через `OFFSET/LIMIT`;
- `GET /notes?mode=keyset&seen_at=<RFC3339>&seen_id=<id>&limit=20` — keyset-пагинация по индексу `idx_notes_created_id`;
- `GET /notes/by-ids?mode=nplus1&ids=1,10,20` — N одиночных запросов по `id`;
- `GET /notes/by-ids?mode=batch&ids=1,10,20` — один запрос `WHERE id IN (...)`;
- `GET /stats` — состояние пула (`db.Stats()`); `GET /health` — проверка готовности.

Флаги `notes-api`: `-index` (создавать индекс), `-max-open`, `-max-idle`, `-seed` (число заметок), `-addr`.
Флаги `loadtest`: `-url`, `-c` (число воркеров), `-d` (длительность), `-warmup`, `-stats`, `-timeout`.
