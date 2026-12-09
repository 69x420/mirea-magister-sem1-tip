package handlers_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/69x420/mirea-magister-sem1-tip/pr9/internal/core"
	"github.com/69x420/mirea-magister-sem1-tip/pr9/internal/http/handlers"
	"github.com/69x420/mirea-magister-sem1-tip/pr9/internal/repo"
)

// TestAuthFlow прогоняет register/login против тестовой базы PostgreSQL.
// Запускается только при заданной переменной DB_DSN.
func TestAuthFlow(t *testing.T) {
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		t.Skip("DB_DSN не задан — пропускаем интеграционный тест")
	}

	email := fmt.Sprintf("pz9test-%d@example.com", time.Now().UnixNano())

	db, err := repo.Open(dsn)
	if err != nil {
		t.Fatal(err)
	}
	users := repo.NewUserRepo(db)
	if err := users.AutoMigrate(); err != nil {
		t.Fatal(err)
	}
	cleanup := func() {
		_ = db.Where("email = ?", email).Delete(&core.User{}).Error
	}
	t.Cleanup(cleanup)
	cleanup() // на случай неуспеха предыдущего прогона

	h := &handlers.AuthHandler{Users: users, BcryptCost: 4}

	// валидация: короткий пароль
	code, body := do(h.Register, `{"email":"`+email+`","password":"short"}`)
	if code != http.StatusBadRequest {
		t.Fatalf("short password: want 400, got %d (%s)", code, body)
	}

	// регистрация
	code, body = do(h.Register, `{"email":"`+email+`","password":"Secret123!"}`)
	if code != http.StatusCreated {
		t.Fatalf("register: want 201, got %d (%s)", code, body)
	}

	// повторная регистрация → 409
	code, body = do(h.Register, `{"email":"`+email+`","password":"AnotherPass1"}`)
	if code != http.StatusConflict {
		t.Fatalf("register duplicate: want 409, got %d (%s)", code, body)
	}

	// вход с верным паролем
	code, body = do(h.Login, `{"email":"`+email+`","password":"Secret123!"}`)
	if code != http.StatusOK {
		t.Fatalf("login ok: want 200, got %d (%s)", code, body)
	}
	var okResp map[string]any
	if err := json.Unmarshal([]byte(body), &okResp); err != nil {
		t.Fatal(err)
	}
	if okResp["status"] != "ok" {
		t.Fatalf("login ok: status=%v", okResp["status"])
	}

	// вход с неверным паролем → 401
	code, body = do(h.Login, `{"email":"`+email+`","password":"wrong-pass"}`)
	if code != http.StatusUnauthorized {
		t.Fatalf("login wrong: want 401, got %d (%s)", code, body)
	}

	// вход с неизвестным email → 401
	code, body = do(h.Login, `{"email":"no-such-pz9test@example.com","password":"whatever1"}`)
	if code != http.StatusUnauthorized {
		t.Fatalf("login unknown: want 401, got %d (%s)", code, body)
	}
}

func do(handler http.HandlerFunc, body string) (int, string) {
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler(rec, req.WithContext(context.Background()))
	return rec.Code, strings.TrimSpace(rec.Body.String())
}
