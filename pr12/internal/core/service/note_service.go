package service

import (
	"errors"
	"strings"
	"time"

	"github.com/69x420/mirea-magister-sem1-tip/pr12/internal/core"
	"github.com/69x420/mirea-magister-sem1-tip/pr12/internal/repo"
)

var ErrValidation = errors.New("validation failed")

type NoteService struct {
	repo *repo.NoteRepoMem
}

func NewNoteService(r *repo.NoteRepoMem) *NoteService {
	return &NoteService{repo: r}
}

func (s *NoteService) Create(title, content string) (core.Note, error) {
	title = strings.TrimSpace(title)
	content = strings.TrimSpace(content)
	if title == "" || content == "" {
		return core.Note{}, ErrValidation
	}
	n := core.Note{Title: title, Content: content, CreatedAt: time.Now().UTC()}
	id, err := s.repo.Create(n)
	if err != nil {
		return core.Note{}, err
	}
	n.ID = id
	return n, nil
}

func (s *NoteService) Get(id int64) (core.Note, error) {
	return s.repo.Get(id)
}

func (s *NoteService) List() ([]core.Note, error) {
	return s.repo.List()
}

func (s *NoteService) Update(id int64, title, content *string) (core.Note, error) {
	n, err := s.repo.Get(id)
	if err != nil {
		return core.Note{}, err
	}
	if title != nil {
		t := strings.TrimSpace(*title)
		if t == "" {
			return core.Note{}, ErrValidation
		}
		n.Title = t
	}
	if content != nil {
		c := strings.TrimSpace(*content)
		if c == "" {
			return core.Note{}, ErrValidation
		}
		n.Content = c
	}
	now := time.Now().UTC()
	n.UpdatedAt = &now
	if err := s.repo.Update(n); err != nil {
		return core.Note{}, err
	}
	return n, nil
}

func (s *NoteService) Delete(id int64) error {
	return s.repo.Delete(id)
}
