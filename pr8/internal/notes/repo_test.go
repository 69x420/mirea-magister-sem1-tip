package notes_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/69x420/mirea-magister-sem1-tip/pr8/internal/db"
	"github.com/69x420/mirea-magister-sem1-tip/pr8/internal/notes"
)

// TestCreateAndGet проверяет создание заметки и чтение по идентификатору.
// Тест использует отдельную базу pz8_test_<random> и удаляет её после себя.
// Запускается только при заданной переменной MONGO_URI.
func TestCreateAndGet(t *testing.T) {
	uri := os.Getenv("MONGO_URI")
	if uri == "" {
		t.Skip("MONGO_URI не задан — пропускаем интеграционный тест")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	testDB := fmt.Sprintf("pz8_test_%d", time.Now().UnixNano())
	deps, err := db.ConnectMongo(ctx, uri, testDB)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cleanupCancel()
		_ = deps.Database.Drop(cleanupCtx)
		_ = deps.Client.Disconnect(cleanupCtx)
	})

	r, err := notes.NewRepo(deps.Database)
	if err != nil {
		t.Fatal(err)
	}

	created, err := r.Create(ctx, "T1", "C1")
	if err != nil {
		t.Fatal(err)
	}

	got, err := r.ByID(ctx, created.ID.Hex())
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "T1" {
		t.Fatalf("want T1 got %s", got.Title)
	}

	if _, err := r.Create(ctx, "T1", "C2"); err == nil {
		t.Fatal("ожидалась ошибка уникального индекса при повторе title")
	}

	if _, err := r.ByID(ctx, "не-hex-id"); !errors.Is(err, notes.ErrNotFound) {
		t.Fatalf("ожидалось ErrNotFound для некорректного id, получено: %v", err)
	}

	if err := r.Delete(ctx, created.ID.Hex()); err != nil {
		t.Fatal(err)
	}
	if _, err := r.ByID(ctx, created.ID.Hex()); !errors.Is(err, notes.ErrNotFound) {
		t.Fatalf("ожидалось ErrNotFound после удаления, получено: %v", err)
	}
}
