package main

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"
)

func testDatabase(t *testing.T) *sql.DB {
	t.Helper()
	cfg, err := loadConfig()
	if err != nil {
		t.Fatal(publicMessage(err))
	}
	db, err := openDatabase(context.Background(), cfg)
	if err != nil {
		t.Fatal(publicMessage(err))
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func TestPoolWaitAndRecovery(t *testing.T) {
	db := testDatabase(t)
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	rows, err := db.QueryContext(context.Background(), "SELECT ticket_id FROM tickets ORDER BY ticket_id LIMIT 2")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	if !rows.Next() {
		t.Fatalf("expected first row: %v", rows.Err())
	}
	var first uint64
	if err := rows.Scan(&first); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	var count int
	err = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM tickets").Scan(&count)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected pool wait deadline, got %v", err)
	}
	if err := rows.Close(); err != nil {
		t.Fatal(err)
	}
	recovery, stop := context.WithTimeout(context.Background(), time.Second)
	defer stop()
	if err := db.QueryRowContext(recovery, "SELECT COUNT(*) FROM tickets").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 6 || db.Stats().WaitCount < 1 {
		t.Fatalf("count=%d stats=%+v", count, db.Stats())
	}
	t.Logf("first=%d recovered_count=%d", first, count)
}

func TestNullAndMissingRow(t *testing.T) {
	db := testDatabase(t)
	var wrong time.Time
	if err := db.QueryRow("SELECT resolved_at FROM tickets WHERE ticket_id=106").Scan(&wrong); err == nil {
		t.Fatal("NULL should not scan into time.Time")
	}
	var resolved sql.NullTime
	if err := db.QueryRow("SELECT resolved_at FROM tickets WHERE ticket_id=106").Scan(&resolved); err != nil || resolved.Valid {
		t.Fatalf("resolved=%+v err=%v", resolved, err)
	}
	var id uint64
	err := db.QueryRow("SELECT ticket_id FROM tickets WHERE ticket_id=999").Scan(&id)
	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected sql.ErrNoRows, got %v", err)
	}
	tickets, err := listTickets(context.Background(), db, 999, 5, "")
	if err != nil || len(tickets) != 0 {
		t.Fatalf("empty list=%v err=%v", tickets, err)
	}
}

func TestPoolCanUseSecondConnection(t *testing.T) {
	db := testDatabase(t)
	rows, err := db.Query("SELECT ticket_id FROM tickets ORDER BY ticket_id LIMIT 2")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	if !rows.Next() {
		t.Fatalf("expected first row: %v", rows.Err())
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	var count int
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM tickets").Scan(&count); err != nil || count != 6 {
		t.Fatalf("count=%d err=%v", count, err)
	}
	if db.Stats().OpenConnections != 2 {
		t.Fatalf("expected two connections, stats=%+v", db.Stats())
	}
}

func TestTitleIsAValue(t *testing.T) {
	db := testDatabase(t)
	title := "O'Reilly; DELETE FROM tickets; -- 课程无法访问"
	tickets, err := listTickets(context.Background(), db, 1, 5, title)
	if err != nil || len(tickets) != 1 || tickets[0].ID != 104 || tickets[0].Title != title {
		t.Fatalf("tickets=%v err=%v", tickets, err)
	}
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM tickets").Scan(&count); err != nil || count != 6 {
		t.Fatalf("count=%d err=%v", count, err)
	}
}
