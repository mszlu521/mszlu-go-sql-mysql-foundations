package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

func createTicket(ctx context.Context, db *sql.DB, id, customer uint64, title string, now time.Time) error {
	if id == 0 || customer == 0 {
		return inputError("工单编号和客户编号须大于0")
	}
	if !utf8.ValidString(title) || strings.TrimSpace(title) == "" || utf8.RuneCountInString(title) > 120 || strings.IndexFunc(title, unicode.IsControl) >= 0 {
		return inputError("标题须为1至120个字符的单行文本")
	}
	_, err := db.ExecContext(ctx, `INSERT INTO tickets
(ticket_id, customer_id, title, status, created_at, resolved_at)
VALUES (?, ?, ?, 'new', ?, NULL)`, id, customer, title, now.UTC())
	if err != nil {
		return fmt.Errorf("insert ticket: %w", err)
	}
	return nil
}

func getTicket(ctx context.Context, db *sql.DB, id, customer uint64) (Ticket, error) {
	var ticket Ticket
	if id == 0 || customer == 0 {
		return ticket, inputError("工单编号和客户编号须大于0")
	}
	err := db.QueryRowContext(ctx, `SELECT ticket_id, customer_id, title, status, created_at, resolved_at
FROM tickets WHERE ticket_id = ? AND customer_id = ?`, id, customer).Scan(
		&ticket.ID, &ticket.CustomerID, &ticket.Title, &ticket.Status, &ticket.CreatedAt, &ticket.ResolvedAt,
	)
	if err != nil {
		return Ticket{}, fmt.Errorf("get ticket: %w", err)
	}
	return ticket, nil
}

func completeTicket(ctx context.Context, db *sql.DB, id, customer uint64, now time.Time) (bool, error) {
	if id == 0 || customer == 0 {
		return false, inputError("工单编号和客户编号须大于0")
	}
	result, err := db.ExecContext(ctx, `UPDATE tickets SET status = 'done', resolved_at = ?
WHERE ticket_id = ? AND customer_id = ? AND status IN ('new', 'doing')`, now.UTC(), id, customer)
	if err != nil {
		return false, fmt.Errorf("complete ticket: %w", err)
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("count changed tickets: %w", err)
	}
	if changed == 1 {
		return true, nil
	}
	ticket, err := getTicket(ctx, db, id, customer)
	if err != nil {
		return false, err
	}
	if ticket.Status == "done" {
		return false, nil
	}
	return false, errors.New("工单状态已变化，请重新查询")
}
