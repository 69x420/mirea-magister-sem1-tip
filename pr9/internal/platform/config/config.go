package config

import (
	"os"
	"strconv"
)

const (
	// bcrypt требует cost в диапазоне [4, 31]; для учебных стендов держим разумные пределы.
	bcryptMinCost = 4
	bcryptMaxCost = 15
)

// Config хранит настройки приложения.
type Config struct {
	// DBDSN — строка подключения к PostgreSQL.
	DBDSN string
	// BcryptCost — сложность хэширования пароля (по умолчанию 12).
	BcryptCost int
	// Addr — адрес HTTP-сервера (по умолчанию ":8080").
	Addr string
}

// Load читает настройки из переменных окружения: DB_DSN, BCRYPT_COST, APP_ADDR.
func Load() Config {
	cost := 12
	if v := os.Getenv("BCRYPT_COST"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= bcryptMinCost && n <= bcryptMaxCost {
			cost = n
		}
	}

	addr := os.Getenv("APP_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	return Config{
		DBDSN:      os.Getenv("DB_DSN"),
		BcryptCost: cost,
		Addr:       addr,
	}
}
