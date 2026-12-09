package db

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"
)

type Note struct {
	ID        int64
	Title     string
	Content   string
	CreatedAt time.Time
}

func ListOffset(ctx context.Context, db *sql.DB, offset, limit int) ([]Note, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT id, title, content, created_at
		FROM notes
		ORDER BY created_at DESC, id DESC
		LIMIT ? OFFSET ?`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var out []Note
	for rows.Next() {
		var n Note
		if err := rows.Scan(&n.ID, &n.Title, &n.Content, &n.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

// KeysetQuery — выборка страницы «после» опорной строки (seenAt, seenID).
// Сравнение идёт по кортежу (created_at, id), поэтому SQLite ищет диапазон
// в индексе idx_notes_created_id (SEARCH), а не обходит его целиком.
const KeysetQuery = `SELECT id, title, content, created_at
FROM notes
WHERE (created_at, id) < (?, ?)
ORDER BY created_at DESC, id DESC
LIMIT ?`

func ListKeyset(ctx context.Context, db *sql.DB, seenAt time.Time, seenID int64, limit int) ([]Note, error) {
	rows, err := db.QueryContext(ctx, KeysetQuery, seenAt, seenID, limit)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var out []Note
	for rows.Next() {
		var n Note
		if err := rows.Scan(&n.ID, &n.Title, &n.Content, &n.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

func GetManyNPlusOne(ctx context.Context, db *sql.DB, ids []int64) ([]Note, error) {
	out := make([]Note, 0, len(ids))
	for _, id := range ids {
		var n Note
		err := db.QueryRowContext(ctx, `SELECT id, title, content, created_at FROM notes WHERE id = ?`, id).
			Scan(&n.ID, &n.Title, &n.Content, &n.CreatedAt)
		if err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, nil
}

func GetManyBatch(ctx context.Context, db *sql.DB, ids []int64) ([]Note, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	placeholders := strings.TrimRight(strings.Repeat("?,", len(ids)), ",")
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	rows, err := db.QueryContext(ctx, fmt.Sprintf(
		`SELECT id, title, content, created_at FROM notes WHERE id IN (%s)`, placeholders), args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var out []Note
	for rows.Next() {
		var n Note
		if err := rows.Scan(&n.ID, &n.Title, &n.Content, &n.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

// ExplainKeyset возвращает план запроса keyset-пагинации для опорной строки.
func ExplainKeyset(ctx context.Context, db *sql.DB, seenAt time.Time, seenID int64, limit int) ([]string, error) {
	return ExplainQuery(ctx, db, KeysetQuery, seenAt, seenID, limit)
}

func ExplainQuery(ctx context.Context, db *sql.DB, query string, args ...any) ([]string, error) {
	rows, err := db.QueryContext(ctx, "EXPLAIN QUERY PLAN "+query, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var plan []string
	for rows.Next() {
		var id, parent, notused int
		var detail string
		if err := rows.Scan(&id, &parent, &notused, &detail); err != nil {
			return nil, err
		}
		plan = append(plan, detail)
	}
	return plan, rows.Err()
}
