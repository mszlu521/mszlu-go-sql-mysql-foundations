package main

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"
)

func TestCreateReadAndComplete(t *testing.T) {
	db := testDatabase(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	const id uint64 = 501
	const title = "练习：核对工单完成时间"
	created := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	if err := createTicket(ctx, db, id, 1, title, created); err != nil {
		t.Fatalf("create: %s；请先核对练习编号501是否空闲", publicMessage(err))
	}
	t.Cleanup(func() {
		cleanup, stop := context.WithTimeout(context.Background(), 2*time.Second)
		defer stop()
		if _, err := db.ExecContext(cleanup, "DELETE FROM tickets WHERE ticket_id = ? AND customer_id = ? AND title = ?", id, 1, title); err != nil {
			t.Errorf("cleanup: %s", publicMessage(err))
		}
	})
	ticket, err := getTicket(ctx, db, id, 1)
	if err != nil || ticket.Title != title || ticket.Status != "new" || ticket.ResolvedAt.Valid || !ticket.CreatedAt.Equal(created) {
		t.Fatalf("created ticket=%+v err=%v", ticket, err)
	}
	if _, err := getTicket(ctx, db, id, 2); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("wrong customer read: %v", err)
	}
	if _, err := completeTicket(ctx, db, id, 2, created.Add(time.Minute)); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("wrong customer update: %v", err)
	}
	duplicate := createTicket(ctx, db, id, 1, "另一个标题", created)
	var conflict *mysql.MySQLError
	if !errors.As(duplicate, &conflict) || conflict.Number != 1062 {
		t.Fatalf("expected duplicate key, got %v", duplicate)
	}
	completed := created.Add(2 * time.Minute)
	changed, err := completeTicket(ctx, db, id, 1, completed)
	if err != nil || !changed {
		t.Fatalf("first completion: changed=%t err=%v", changed, err)
	}
	changed, err = completeTicket(ctx, db, id, 1, completed.Add(time.Hour))
	if err != nil || changed {
		t.Fatalf("repeated completion: changed=%t err=%v", changed, err)
	}
	ticket, err = getTicket(ctx, db, id, 1)
	if err != nil || ticket.Title != title || ticket.Status != "done" || !ticket.ResolvedAt.Valid || !ticket.ResolvedAt.Time.Equal(completed) {
		t.Fatalf("saved ticket=%+v err=%v", ticket, err)
	}
}

func TestRejectedCreatesLeaveNoRecord(t *testing.T) {
	db := testDatabase(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	const id uint64 = 502
	var count int
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM tickets WHERE ticket_id = ?", id).Scan(&count); err != nil || count != 0 {
		t.Fatalf("练习编号502须为空：count=%d err=%v", count, err)
	}
	for _, title := range []string{"", "   ", "\t", "第一行\n第二行", string([]byte{0xff})} {
		err := createTicket(ctx, db, id, 1, title, time.Now())
		var invalid inputError
		if !errors.As(err, &invalid) {
			t.Fatalf("expected invalid title, got %v", err)
		}
	}
	foreign := createTicket(ctx, db, id, 999, "客户不存在", time.Now())
	var dbErr *mysql.MySQLError
	if !errors.As(foreign, &dbErr) || (dbErr.Number != 1216 && dbErr.Number != 1452) {
		t.Fatalf("expected foreign key rejection, got %v", foreign)
	}
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM tickets WHERE ticket_id = ?", id).Scan(&count); err != nil || count != 0 {
		t.Fatalf("rejected insert persisted: count=%d err=%v", count, err)
	}
}
