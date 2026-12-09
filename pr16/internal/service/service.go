package service

import (
	"context"
	"errors"
	"strings"

	"github.com/69x420/mirea-magister-sem1-tip/pr16/internal/models"
	"github.com/69x420/mirea-magister-sem1-tip/pr16/internal/repo"
)

var ErrInvalidInput = errors.New("invalid input")

type Service struct {
	Notes repo.NoteRepo
}

func (s Service) Create(ctx context.Context, n *models.Note) error {
	n.Title = strings.TrimSpace(n.Title)
	n.Content = strings.TrimSpace(n.Content)
	if n.Title == "" {
		return ErrInvalidInput
	}
	return s.Notes.Create(ctx, n)
}

func (s Service) Get(ctx context.Context, id int64) (models.Note, error) {
	return s.Notes.Get(ctx, id)
}

func (s Service) List(ctx context.Context) ([]models.Note, error) {
	return s.Notes.List(ctx)
}

func (s Service) Update(ctx context.Context, id int64, title, content string) (models.Note, error) {
	title = strings.TrimSpace(title)
	content = strings.TrimSpace(content)
	if title == "" {
		return models.Note{}, ErrInvalidInput
	}
	return s.Notes.Update(ctx, id, title, content)
}

func (s Service) Delete(ctx context.Context, id int64) error {
	return s.Notes.Delete(ctx, id)
}
