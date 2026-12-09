package httpx_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/69x420/mirea-magister-sem1-tip/pr11/internal/core/service"
	httpx "github.com/69x420/mirea-magister-sem1-tip/pr11/internal/http"
	"github.com/69x420/mirea-magister-sem1-tip/pr11/internal/http/handlers"
	"github.com/69x420/mirea-magister-sem1-tip/pr11/internal/repo"
)

func setup() http.Handler {
	r := repo.NewNoteRepoMem()
	svc := service.NewNoteService(r)
	h := &handlers.Handler{Service: svc}
	return httpx.NewRouter(h)
}

func doJSON(t *testing.T, router http.Handler, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatalf("encode: %v", err)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	return rr
}

func TestCRUDFlow(t *testing.T) {
	router := setup()

	// Create
	rr := doJSON(t, router, http.MethodPost, "/api/v1/notes", map[string]string{"title": "Первая заметка", "content": "Это тест"})
	if rr.Code != http.StatusCreated {
		t.Fatalf("create: code %d, body %s", rr.Code, rr.Body.String())
	}
	var created map[string]any
	if err := json.Unmarshal(rr.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode: %v", err)
	}
	id := int64(created["id"].(float64))

	// Get
	rr = doJSON(t, router, http.MethodGet, "/api/v1/notes/"+strconv.FormatInt(id, 10), nil)
	if rr.Code != http.StatusOK {
		t.Fatalf("get: code %d", rr.Code)
	}

	// List
	rr = doJSON(t, router, http.MethodGet, "/api/v1/notes", nil)
	if rr.Code != http.StatusOK {
		t.Fatalf("list: code %d", rr.Code)
	}
	var list []map[string]any
	if err := json.Unmarshal(rr.Body.Bytes(), &list); err != nil {
		t.Fatalf("decode list: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("list len = %d", len(list))
	}

	// Patch
	rr = doJSON(t, router, http.MethodPatch, "/api/v1/notes/"+strconv.FormatInt(id, 10), map[string]*string{"content": strptr("обновлено")})
	if rr.Code != http.StatusOK {
		t.Fatalf("patch: code %d, body %s", rr.Code, rr.Body.String())
	}

	// Delete
	rr = doJSON(t, router, http.MethodDelete, "/api/v1/notes/"+strconv.FormatInt(id, 10), nil)
	if rr.Code != http.StatusNoContent {
		t.Fatalf("delete: code %d", rr.Code)
	}

	// Get after delete -> 404
	rr = doJSON(t, router, http.MethodGet, "/api/v1/notes/"+strconv.FormatInt(id, 10), nil)
	if rr.Code != http.StatusNotFound {
		t.Fatalf("get after delete: code %d", rr.Code)
	}
}

func TestCreateNoteInvalidJSON(t *testing.T) {
	router := setup()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/notes", bytes.NewBufferString("{not json"))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("code = %d", rr.Code)
	}
}

func TestCreateNoteEmptyFields(t *testing.T) {
	router := setup()
	rr := doJSON(t, router, http.MethodPost, "/api/v1/notes", map[string]string{"title": "", "content": ""})
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("code = %d", rr.Code)
	}
}

func TestGetMissingNote(t *testing.T) {
	router := setup()
	rr := doJSON(t, router, http.MethodGet, "/api/v1/notes/999", nil)
	if rr.Code != http.StatusNotFound {
		t.Fatalf("code = %d", rr.Code)
	}
}

func strptr(s string) *string { return &s }
