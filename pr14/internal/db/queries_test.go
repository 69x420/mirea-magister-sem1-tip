package db

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestPaginationAndBatch(t *testing.T) {
	ctx := context.Background()
	database, err := Open("file:test_mem1?mode=memory&cache=shared", DefaultPoolConfig())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = database.Close() }()

	if err := InitSchema(ctx, database, true); err != nil {
		t.Fatal(err)
	}
	if err := SeedNotes(ctx, database, 100); err != nil {
		t.Fatal(err)
	}

	page1, err := ListOffset(ctx, database, 10, 5)
	if err != nil || len(page1) != 5 {
		t.Fatalf("ListOffset failed: len=%d err=%v", len(page1), err)
	}

	// Keyset from item #91 (created_at = base + 91s, id = 91)
	seenAt := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC).Add(91 * time.Second)
	pageKeyset, err := ListKeyset(ctx, database, seenAt, 91, 5)
	if err != nil || len(pageKeyset) != 5 {
		t.Fatalf("ListKeyset failed: len=%d err=%v", len(pageKeyset), err)
	}
	if page1[0].ID != pageKeyset[0].ID {
		t.Fatalf("mismatch: offset[0]=%d keyset[0]=%d", page1[0].ID, pageKeyset[0].ID)
	}

	ids := []int64{1, 5, 10, 20, 50}
	n1, err := GetManyNPlusOne(ctx, database, ids)
	if err != nil || len(n1) != len(ids) {
		t.Fatalf("GetManyNPlusOne failed: %v", err)
	}
	batch, err := GetManyBatch(ctx, database, ids)
	if err != nil || len(batch) != len(ids) {
		t.Fatalf("GetManyBatch failed: %v", err)
	}
}

// TestKeysetUsesIndex проверяет, что keyset-запрос ищет диапазон в индексе,
// а не обходит таблицу целиком.
func TestKeysetUsesIndex(t *testing.T) {
	ctx := context.Background()
	database, err := Open("file:test_plan?mode=memory&cache=shared", DefaultPoolConfig())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = database.Close() }()

	if err := InitSchema(ctx, database, true); err != nil {
		t.Fatal(err)
	}
	if err := SeedNotes(ctx, database, 1000); err != nil {
		t.Fatal(err)
	}

	seenAt := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC).Add(500 * time.Second)
	plan, err := ExplainKeyset(ctx, database, seenAt, 500, 20)
	if err != nil {
		t.Fatal(err)
	}
	joined := strings.Join(plan, "\n")
	if !strings.Contains(joined, "SEARCH notes USING INDEX idx_notes_created_id") {
		t.Fatalf("keyset-запрос не использует индекс: %s", joined)
	}
	if strings.Contains(joined, "TEMP B-TREE") {
		t.Fatalf("keyset-запрос требует дополнительной сортировки: %s", joined)
	}
}

func BenchmarkOffsetPagination(b *testing.B) {
	ctx := context.Background()
	database, err := Open("file:bench_off?mode=memory&cache=shared", DefaultPoolConfig())
	if err != nil {
		b.Fatal(err)
	}
	defer func() { _ = database.Close() }()
	_ = InitSchema(ctx, database, true)
	_ = SeedNotes(ctx, database, 10000)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := ListOffset(ctx, database, 8000, 20); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkKeysetPagination(b *testing.B) {
	ctx := context.Background()
	database, err := Open("file:bench_ks?mode=memory&cache=shared", DefaultPoolConfig())
	if err != nil {
		b.Fatal(err)
	}
	defer func() { _ = database.Close() }()
	_ = InitSchema(ctx, database, true)
	_ = SeedNotes(ctx, database, 10000)
	seenAt := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC).Add(2001 * time.Second)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := ListKeyset(ctx, database, seenAt, 2001, 20); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkNPlusOne(b *testing.B) {
	ctx := context.Background()
	database, err := Open("file:bench_n1?mode=memory&cache=shared", DefaultPoolConfig())
	if err != nil {
		b.Fatal(err)
	}
	defer func() { _ = database.Close() }()
	_ = InitSchema(ctx, database, true)
	_ = SeedNotes(ctx, database, 1000)
	ids := []int64{1, 10, 20, 30, 40, 50, 60, 70, 80, 90, 100, 110, 120, 130, 140, 150, 160, 170, 180, 190}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := GetManyNPlusOne(ctx, database, ids); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkBatchIN(b *testing.B) {
	ctx := context.Background()
	database, err := Open("file:bench_batch?mode=memory&cache=shared", DefaultPoolConfig())
	if err != nil {
		b.Fatal(err)
	}
	defer func() { _ = database.Close() }()
	_ = InitSchema(ctx, database, true)
	_ = SeedNotes(ctx, database, 1000)
	ids := []int64{1, 10, 20, 30, 40, 50, 60, 70, 80, 90, 100, 110, 120, 130, 140, 150, 160, 170, 180, 190}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := GetManyBatch(ctx, database, ids); err != nil {
			b.Fatal(err)
		}
	}
}
