package service

import (
	"errors"
	"testing"

	"github.com/69x420/mirea-magister-sem1-tip/pr12/internal/repo"
)

func newService() *NoteService {
	return NewNoteService(repo.NewNoteRepoMem())
}

func TestCreateAndGet(t *testing.T) {
	s := newService()
	n, err := s.Create("Первая заметка", "Это тест")
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if n.ID != 1 {
		t.Fatalf("id = %d, want 1", n.ID)
	}
	if n.CreatedAt.IsZero() {
		t.Fatal("createdAt must be set")
	}
	got, err := s.Get(n.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Title != "Первая заметка" || got.Content != "Это тест" {
		t.Fatalf("unexpected note: %+v", got)
	}
}

func TestCreateValidation(t *testing.T) {
	s := newService()
	for _, tc := range [][2]string{{"", "x"}, {"x", ""}, {"   ", "x"}} {
		if _, err := s.Create(tc[0], tc[1]); !errors.Is(err, ErrValidation) {
			t.Fatalf("title=%q content=%q: want ErrValidation, got %v", tc[0], tc[1], err)
		}
	}
}

func TestListSortedByID(t *testing.T) {
	s := newService()
	_, _ = s.Create("b", "b")
	_, _ = s.Create("a", "a")
	list, err := s.List()
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(list) != 2 || list[0].ID != 1 || list[1].ID != 2 {
		t.Fatalf("list not sorted by id: %+v", list)
	}
}

func TestUpdateSetsUpdatedAt(t *testing.T) {
	s := newService()
	n, _ := s.Create("title", "content")
	sz := "новый заголовок"
	got, err := s.Update(n.ID, &sz, nil)
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if got.Title != sz {
		t.Fatalf("title = %q", got.Title)
	}
	if got.UpdatedAt == nil {
		t.Fatal("updatedAt must be set")
	}
	if got.Content != "content" {
		t.Fatalf("content must stay unchanged: %q", got.Content)
	}
}

func TestUpdateNotFound(t *testing.T) {
	s := newService()
	sz := "x"
	if _, err := s.Update(999, &sz, nil); !errors.Is(err, repo.ErrNotFound) {
		t.Fatalf("want repo.ErrNotFound, got %v", err)
	}
}

func TestDeleteThenGet(t *testing.T) {
	s := newService()
	n, _ := s.Create("title", "content")
	if err := s.Delete(n.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := s.Get(n.ID); !errors.Is(err, repo.ErrNotFound) {
		t.Fatalf("want repo.ErrNotFound, got %v", err)
	}
	if err := s.Delete(n.ID); !errors.Is(err, repo.ErrNotFound) {
		t.Fatalf("delete twice: want repo.ErrNotFound, got %v", err)
	}
}
