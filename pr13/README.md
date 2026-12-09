# Практическое занятие 13 — Профилирование Go-приложения (pprof). Измерение времени работы функций

**Выполнил:** Зайцев А. А., группа ЭФМО-02-26.

Учебный HTTP-сервис `pprof-lab` с подключённым профилировщиком `net/http/pprof` (`/debug/pprof/`), ручным таймером `TimeIt` и двумя реализациями расчёта чисел Фибоначчи: рекурсивной (`Fib`) и оптимизированной итеративной (`FibFast`).

## Структура проекта

```text
pr13/
|-- cmd/api/main.go          # HTTP-сервер, /work, /debug/pprof/
|-- internal/work/
|   |-- slow.go              # Fib (рекурсия) и FibFast (итерация)
|   |-- timer.go             # ручной таймер TimeIt
|   `-- slow_test.go         # тесты и бенчмарки BenchmarkFib / BenchmarkFibFast
|-- Makefile
|-- README.md
`-- go.mod
```

## Запуск и профилирование

```bash
export APP_PORT=8080
make build && ./bin/pprof-lab

# Нагрузка (рекурсивный вариант)
for i in $(seq 1 10); do curl -s http://localhost:8080/work > /dev/null; done

# Снятие CPU и Heap профилей
go tool pprof -top "http://localhost:8080/debug/pprof/profile?seconds=5"
go tool pprof -top "http://localhost:8080/debug/pprof/heap"

# Бенчмарки до и после оптимизации
make bench
```
