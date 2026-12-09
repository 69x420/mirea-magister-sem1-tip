# ПЗ №15 — Unit-тестирование функций (testing, testify)

Учебный модуль с примерами модульных тестов на Go: табличные тесты, подзадачи `t.Run`, проверка ошибок и паник, использование `testify` (`assert`/`require`), изоляция зависимостей через интерфейс и стаб, измерение покрытия.

## Структура

```text
pr15/
├── internal/
│   ├── mathx/
│   │   ├── mathx.go        # Sum, Divide, MustDivide
│   │   └── mathx_test.go
│   ├── stringsx/
│   │   ├── stringsx.go     # Clip
│   │   └── stringsx_test.go
│   └── service/
│       ├── repo.go         # интерфейс UserRepo и доменная ошибка
│       ├── service.go      # бизнес-логика FindIDByEmail
│       └── service_test.go # тесты со стабом репозитория
├── go.mod
├── go.sum
├── Makefile
└── README.md
```

## Требования

- Go 1.22+ (в `go.mod` указана версия 1.24.0)
- Доступ к интернету для загрузки зависимостей при первом запуске (`github.com/stretchr/testify`)

## Запуск

```bash
# скачать зависимости
go mod tidy

# запустить все тесты
go test ./...

# подробный вывод
go test -v ./internal/...

# покрытие по пакетам
go test -cover ./...

# сформировать профиль покрытия и открыть HTML-отчёт
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

Через Makefile:

```bash
make test
make cover
make cover-html
make bench
```

## Что проверяют тесты

- `internal/mathx` — табличные тесты `Sum`, проверка нормального деления и ошибки деления на ноль, проверка паники `MustDivide`, бенчмарк `BenchmarkSum`.
- `internal/stringsx` — `Clip` с подзадачами `t.Run` (пустая строка, `max=0`, `max<0`, границы длины, обычная обрезка).
- `internal/service` — `FindIDByEmail` на стабе репозитория: успешный поиск, отсутствие пользователя (`errors.Is`/`assert.ErrorIs`), пустой email.

## Результат

Тесты проходят, покрытие целевых пакетов (`mathx`, `stringsx`, `service`) не ниже 70%. Подробности и скриншоты выполнения — в отчёте.

## Типовые проблемы

- `no required module provides package github.com/stretchr/testify/...` — зависимости ещё не загружены: выполните `go mod tidy`.
- `go: updates to go.mod needed` после ручной правки импортов — выполните `go mod tidy`.
- Повторный `go test ./...` выводит `ok (cached)` и не запускает тесты заново — добавьте `-count=1`.
- `go tool cover -html=coverage.out` не открывает браузер (нет графического окружения) — сохраните отчёт в файл: `go tool cover -html=coverage.out -o coverage.html` и откройте его вручную.
- Бенчмарк без `-benchmem` не выводит `B/op` и `allocs/op` — используйте цель `make bench`.
