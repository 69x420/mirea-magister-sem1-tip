package repo

import (
	"sync"
	"time"
)

// RefreshBlacklist — in-memory список отозванных refresh-токенов с временем жизни.
type RefreshBlacklist struct {
	mu      sync.Mutex
	revoked map[string]time.Time // ключ — сам refresh-токен, значение — его exp
}

func NewRefreshBlacklist() *RefreshBlacklist {
	return &RefreshBlacklist{revoked: map[string]time.Time{}}
}

// Revoke заносит токен в blacklist и чистит просроченные записи.
func (b *RefreshBlacklist) Revoke(token string, exp time.Time) {
	b.mu.Lock()
	defer b.mu.Unlock()
	now := time.Now()
	for k, v := range b.revoked {
		if now.After(v) {
			delete(b.revoked, k)
		}
	}
	b.revoked[token] = exp
}

func (b *RefreshBlacklist) IsRevoked(token string) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	exp, ok := b.revoked[token]
	if !ok {
		return false
	}
	if time.Now().After(exp) { // запись протухла — токен и так истёк
		delete(b.revoked, token)
		return false
	}
	return true
}
