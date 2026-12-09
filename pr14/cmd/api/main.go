package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"flag"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/69x420/mirea-magister-sem1-tip/pr14/internal/db"
)

// dsn — общая in-memory БД: все соединения пула видят одну и ту же таблицу notes.
const dsn = "file:notes_api?mode=memory&cache=shared"

type poolStats struct {
	MaxOpen   int   `json:"max_open"`
	Open      int   `json:"open"`
	InUse     int   `json:"in_use"`
	Idle      int   `json:"idle"`
	WaitCount int64 `json:"wait_count"`
	WaitNS    int64 `json:"wait_ns"`
}

func main() {
	addr := flag.String("addr", ":8080", "адрес HTTP-сервера")
	seed := flag.Int("seed", 10000, "количество заметок в БД")
	withIndex := flag.Bool("index", true, "создавать индекс idx_notes_created_id")
	maxOpen := flag.Int("max-open", 20, "SetMaxOpenConns")
	maxIdle := flag.Int("max-idle", 10, "SetMaxIdleConns")
	flag.Parse()

	ctx := context.Background()
	cfg := db.DefaultPoolConfig()
	cfg.MaxOpenConns = *maxOpen
	cfg.MaxIdleConns = *maxIdle

	database, err := db.Open(dsn, cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = database.Close() }()

	if err := db.InitSchema(ctx, database, *withIndex); err != nil {
		log.Fatal(err)
	}
	if err := db.SeedNotes(ctx, database, *seed); err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("/stats", statsHandler(database))
	mux.HandleFunc("/notes", listHandler(database))
	mux.HandleFunc("/notes/by-ids", byIDsHandler(database))

	log.Printf("notes-api started: addr=%s notes=%d index=%v MaxOpenConns=%d MaxIdleConns=%d",
		*addr, *seed, *withIndex, *maxOpen, *maxIdle)
	log.Fatal(http.ListenAndServe(*addr, mux))
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

// listHandler — «список заметок»: mode=offset (OFFSET/LIMIT) или mode=keyset (по опорной строке).
func listHandler(database *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		limit := atoiDefault(q.Get("limit"), 20)
		if limit <= 0 || limit > 1000 {
			http.Error(w, "bad limit", http.StatusBadRequest)
			return
		}

		var (
			notes []db.Note
			err   error
		)
		switch q.Get("mode") {
		case "offset":
			offset := atoiDefault(q.Get("offset"), 0)
			if offset < 0 {
				http.Error(w, "bad offset", http.StatusBadRequest)
				return
			}
			notes, err = db.ListOffset(r.Context(), database, offset, limit)
		case "keyset":
			seenAt, parseErr := time.Parse(time.RFC3339, q.Get("seen_at"))
			if parseErr != nil {
				http.Error(w, "bad seen_at (RFC3339)", http.StatusBadRequest)
				return
			}
			seenID, parseErr := strconv.ParseInt(q.Get("seen_id"), 10, 64)
			if parseErr != nil {
				http.Error(w, "bad seen_id", http.StatusBadRequest)
				return
			}
			notes, err = db.ListKeyset(r.Context(), database, seenAt, seenID, limit)
		default:
			http.Error(w, "unknown mode", http.StatusBadRequest)
			return
		}
		if err != nil {
			http.Error(w, "query error", http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, notes)
	}
}

// byIDsHandler — «получение по id»: mode=nplus1 (N одиночных запросов) или mode=batch (один IN (...)).
func byIDsHandler(database *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		ids, err := parseIDs(q.Get("ids"))
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		var notes []db.Note
		switch q.Get("mode") {
		case "nplus1":
			notes, err = db.GetManyNPlusOne(r.Context(), database, ids)
		case "batch":
			notes, err = db.GetManyBatch(r.Context(), database, ids)
		default:
			http.Error(w, "unknown mode", http.StatusBadRequest)
			return
		}
		if err != nil {
			http.Error(w, "query error", http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, notes)
	}
}

func statsHandler(database *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		s := database.Stats()
		writeJSON(w, http.StatusOK, poolStats{
			MaxOpen:   s.MaxOpenConnections,
			Open:      s.OpenConnections,
			InUse:     s.InUse,
			Idle:      s.Idle,
			WaitCount: s.WaitCount,
			WaitNS:    int64(s.WaitDuration),
		})
	}
}

func atoiDefault(raw string, def int) int {
	if raw == "" {
		return def
	}
	v, err := strconv.Atoi(raw)
	if err != nil {
		return def
	}
	return v
}

func parseIDs(raw string) ([]int64, error) {
	parts := strings.Split(raw, ",")
	ids := make([]int64, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		id, err := strconv.ParseInt(part, 10, 64)
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	if len(ids) == 0 || len(ids) > 100 {
		return nil, errors.New("bad ids")
	}
	return ids, nil
}
