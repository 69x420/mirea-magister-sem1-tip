package config

import (
	"log"
	"os"
	"time"
)

type Config struct {
	Port       string
	JWTSecret  []byte
	AccessTTL  time.Duration
	RefreshTTL time.Duration
}

func Load() Config {
	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}

	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		log.Fatal("JWT_SECRET is required")
	}

	access := envDuration("JWT_TTL", 15*time.Minute)          // access-токен
	refresh := envDuration("JWT_REFRESH_TTL", 7*24*time.Hour) // refresh-токен

	return Config{Port: ":" + port, JWTSecret: []byte(secret), AccessTTL: access, RefreshTTL: refresh}
}

func envDuration(key string, def time.Duration) time.Duration {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		log.Fatal("bad " + key)
	}
	return d
}
