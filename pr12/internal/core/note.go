package core

import "time"

type Note struct {
	ID        int64      `json:"id" example:"1"`
	Title     string     `json:"title" example:"Первая заметка"`
	Content   string     `json:"content" example:"Текст заметки"`
	CreatedAt time.Time  `json:"createdAt"`
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`
}

type NoteCreate struct {
	Title   string `json:"title" example:"Новая заметка"`
	Content string `json:"content" example:"Текст новой заметки"`
}

type NoteUpdate struct {
	Title   *string `json:"title,omitempty" example:"Обновлённый заголовок"`
	Content *string `json:"content,omitempty" example:"Обновлённый текст"`
}
