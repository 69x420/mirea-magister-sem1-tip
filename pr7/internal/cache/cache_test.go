package cache

import (
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
)

func TestSetGetTTL(t *testing.T) {
	mr := miniredis.RunT(t)

	c := New(mr.Addr())
	defer func() { _ = c.Close() }()

	if err := c.Ping(); err != nil {
		t.Fatalf("Ping() error = %v", err)
	}

	if err := c.Set("foo", "bar", 10*time.Second); err != nil {
		t.Fatalf("Set() error = %v", err)
	}

	got, err := c.Get("foo")
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if got != "bar" {
		t.Fatalf("Get() = %q, want %q", got, "bar")
	}

	ttl, err := c.TTL("foo")
	if err != nil {
		t.Fatalf("TTL() error = %v", err)
	}
	if ttl <= 0 || ttl > 10*time.Second {
		t.Fatalf("TTL() = %v, want (0, 10s]", ttl)
	}

	// Ключ протухает по TTL: miniredis умеет быстро «перематывать» время.
	mr.FastForward(11 * time.Second)
	if _, err := c.Get("foo"); err == nil {
		t.Fatal("Get() after TTL expiry: expected error, got nil")
	}
}
