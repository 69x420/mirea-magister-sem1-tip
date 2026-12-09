package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/69x420/mirea-magister-sem1-tip/pr14/internal/db"
)

func main() {
	ctx := context.Background()
	cfg := db.DefaultPoolConfig()
	database, err := db.Open("file:demo_db?mode=memory&cache=shared", cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = database.Close() }()

	if err := db.InitSchema(ctx, database, false); err != nil {
		log.Fatal(err)
	}
	if err := db.SeedNotes(ctx, database, 10000); err != nil {
		log.Fatal(err)
	}

	seenAt := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC).Add(2001 * time.Second)

	planBefore, _ := db.ExplainKeyset(ctx, database, seenAt, 2001, 20)
	fmt.Println("=== EXPLAIN QUERY PLAN (before index) ===")
	for _, l := range planBefore {
		fmt.Println(" ", l)
	}

	if err := db.InitSchema(ctx, database, true); err != nil {
		log.Fatal(err)
	}
	planAfter, _ := db.ExplainKeyset(ctx, database, seenAt, 2001, 20)
	fmt.Println("=== EXPLAIN QUERY PLAN (after idx_notes_created_id) ===")
	for _, l := range planAfter {
		fmt.Println(" ", l)
	}

	stats := database.Stats()
	fmt.Printf("=== Pool Stats ===\n  MaxOpen=%d Open=%d InUse=%d Idle=%d\n",
		stats.MaxOpenConnections, stats.OpenConnections, stats.InUse, stats.Idle)
}
