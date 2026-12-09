package integration

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"

	"github.com/69x420/mirea-magister-sem1-tip/pr16/internal/db"
	"github.com/69x420/mirea-magister-sem1-tip/pr16/internal/httpapi"
	"github.com/69x420/mirea-magister-sem1-tip/pr16/internal/repo"
	"github.com/69x420/mirea-magister-sem1-tip/pr16/internal/service"
)

func openTestDB(t *testing.T) *sql.DB {
	t.Helper()
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		t.Skip("DB_DSN not set (use `make up` and `make test`)")
	}

	dbx, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := dbx.Ping(); err != nil {
		t.Fatalf("ping db: %v", err)
	}

	db.MustApplyMigrations(dbx)
	if _, err := dbx.Exec(`TRUNCATE TABLE notes RESTART IDENTITY`); err != nil {
		t.Fatalf("truncate notes: %v", err)
	}

	t.Cleanup(func() {
		_, _ = dbx.Exec(`TRUNCATE TABLE notes RESTART IDENTITY`)
		_ = dbx.Close()
	})
	return dbx
}

func newTestServer(t *testing.T, dbx *sql.DB) *httptest.Server {
	t.Helper()
	gin.SetMode(gin.TestMode)

	r := gin.New()
	svc := service.Service{Notes: repo.NoteRepo{DB: dbx}}
	httpapi.Router{Svc: &svc}.Register(r)

	srv := httptest.NewServer(r)
	t.Cleanup(srv.Close)
	return srv
}

func doJSON(t *testing.T, method, url string, body any) *http.Response {
	t.Helper()
	var reader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
		reader = bytes.NewReader(b)
	}

	req, err := http.NewRequest(method, url, reader)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("do request: %v", err)
	}
	return resp
}

func decodeJSON[T any](t *testing.T, resp *http.Response) T {
	t.Helper()
	defer resp.Body.Close()
	var v T
	if err := json.NewDecoder(resp.Body).Decode(&v); err != nil {
		t.Fatalf("decode json: %v", err)
	}
	return v
}

func TestCreateAndGetNote(t *testing.T) {
	dbx := openTestDB(t)
	srv := newTestServer(t, dbx)

	resp := doJSON(t, http.MethodPost, srv.URL+"/notes", map[string]string{
		"title":   "Hello",
		"content": "World",
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create status = %d, want %d", resp.StatusCode, http.StatusCreated)
	}
	created := decodeJSON[map[string]any](t, resp)

	id := int64(created["id"].(float64))
	if id <= 0 {
		t.Fatalf("expected positive id, got %v", created["id"])
	}
	if created["title"] != "Hello" {
		t.Fatalf("title = %v, want Hello", created["title"])
	}

	resp2 := doJSON(t, http.MethodGet, fmt.Sprintf("%s/notes/%d", srv.URL, id), nil)
	if resp2.StatusCode != http.StatusOK {
		t.Fatalf("get status = %d, want %d", resp2.StatusCode, http.StatusOK)
	}
	got := decodeJSON[map[string]any](t, resp2)
	if got["content"] != "World" {
		t.Fatalf("content = %v, want World", got["content"])
	}
}

func TestGetNote_NotFound(t *testing.T) {
	dbx := openTestDB(t)
	srv := newTestServer(t, dbx)

	resp := doJSON(t, http.MethodGet, srv.URL+"/notes/999999", nil)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusNotFound)
	}
}

func TestCreateNote_BadJSON(t *testing.T) {
	dbx := openTestDB(t)
	srv := newTestServer(t, dbx)

	req, err := http.NewRequest(http.MethodPost, srv.URL+"/notes", bytes.NewBufferString("{bad json"))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusBadRequest)
	}
}

func TestCreateNote_Validation(t *testing.T) {
	dbx := openTestDB(t)
	srv := newTestServer(t, dbx)

	resp := doJSON(t, http.MethodPost, srv.URL+"/notes", map[string]string{
		"title":   "   ",
		"content": "text",
	})
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusBadRequest)
	}
}

func TestListNotes(t *testing.T) {
	dbx := openTestDB(t)
	srv := newTestServer(t, dbx)

	for i, title := range []string{"first", "second"} {
		resp := doJSON(t, http.MethodPost, srv.URL+"/notes", map[string]string{
			"title":   title,
			"content": fmt.Sprintf("content-%d", i+1),
		})
		if resp.StatusCode != http.StatusCreated {
			t.Fatalf("create %s: status = %d, want %d", title, resp.StatusCode, http.StatusCreated)
		}
		resp.Body.Close()
	}

	resp := doJSON(t, http.MethodGet, srv.URL+"/notes", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("list status = %d, want %d", resp.StatusCode, http.StatusOK)
	}
	items := decodeJSON[[]map[string]any](t, resp)
	if len(items) != 2 {
		t.Fatalf("len(items) = %d, want 2", len(items))
	}
	if items[0]["title"] != "first" || items[1]["title"] != "second" {
		t.Fatalf("unexpected order/titles: %+v", items)
	}
}

func TestUpdateNote(t *testing.T) {
	dbx := openTestDB(t)
	srv := newTestServer(t, dbx)

	resp := doJSON(t, http.MethodPost, srv.URL+"/notes", map[string]string{
		"title":   "Old",
		"content": "Before",
	})
	created := decodeJSON[map[string]any](t, resp)
	id := int64(created["id"].(float64))

	resp2 := doJSON(t, http.MethodPut, fmt.Sprintf("%s/notes/%d", srv.URL, id), map[string]string{
		"title":   "New",
		"content": "After",
	})
	if resp2.StatusCode != http.StatusOK {
		t.Fatalf("update status = %d, want %d", resp2.StatusCode, http.StatusOK)
	}
	updated := decodeJSON[map[string]any](t, resp2)
	if updated["title"] != "New" || updated["content"] != "After" {
		t.Fatalf("unexpected updated note: %+v", updated)
	}

	resp3 := doJSON(t, http.MethodGet, fmt.Sprintf("%s/notes/%d", srv.URL, id), nil)
	got := decodeJSON[map[string]any](t, resp3)
	if got["title"] != "New" {
		t.Fatalf("stored title = %v, want New", got["title"])
	}
}

func TestDeleteNote(t *testing.T) {
	dbx := openTestDB(t)
	srv := newTestServer(t, dbx)

	resp := doJSON(t, http.MethodPost, srv.URL+"/notes", map[string]string{
		"title":   "To delete",
		"content": "tmp",
	})
	created := decodeJSON[map[string]any](t, resp)
	id := int64(created["id"].(float64))

	resp2 := doJSON(t, http.MethodDelete, fmt.Sprintf("%s/notes/%d", srv.URL, id), nil)
	defer resp2.Body.Close()
	if resp2.StatusCode != http.StatusNoContent {
		t.Fatalf("delete status = %d, want %d", resp2.StatusCode, http.StatusNoContent)
	}

	resp3 := doJSON(t, http.MethodGet, fmt.Sprintf("%s/notes/%d", srv.URL, id), nil)
	defer resp3.Body.Close()
	if resp3.StatusCode != http.StatusNotFound {
		t.Fatalf("get after delete status = %d, want %d", resp3.StatusCode, http.StatusNotFound)
	}
}
