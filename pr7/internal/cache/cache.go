// Package cache реализует минимальную обёртку над Redis для практического занятия №7.
// Опирается на github.com/redis/go-redis/v9.
package cache

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

// Cache — тонкий фасад над redis.Client (SET/GET/TTL).
type Cache struct {
	rdb *redis.Client
}

// New создаёт Cache для сервера Redis по адресу addr (например "localhost:6379").
func New(addr string) *Cache {
	rdb := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: "", // если пароля нет
		DB:       0,  // индекс базы (по умолчанию 0)
	})
	return &Cache{rdb: rdb}
}

// Set сохраняет value по ключу key на время ttl.
func (c *Cache) Set(key string, value string, ttl time.Duration) error {
	return c.rdb.Set(context.Background(), key, value, ttl).Err()
}

// Get возвращает значение по ключу key.
func (c *Cache) Get(key string) (string, error) {
	return c.rdb.Get(context.Background(), key).Result()
}

// TTL возвращает, сколько осталось жить ключу key.
func (c *Cache) TTL(key string) (time.Duration, error) {
	return c.rdb.TTL(context.Background(), key).Result()
}

// Ping проверяет соединение с Redis (используется при старте приложения).
func (c *Cache) Ping() error {
	return c.rdb.Ping(context.Background()).Err()
}

// Close закрывает соединение с Redis.
func (c *Cache) Close() error {
	return c.rdb.Close()
}
