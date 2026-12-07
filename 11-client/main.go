package main

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

type Ticket struct {
	ID         uint64
	CustomerID uint64
	Title      string
	Status     string
	CreatedAt  time.Time
	ResolvedAt sql.NullTime
}

func listTickets(ctx context.Context, db *sql.DB, customer uint64, limit int, title string) ([]Ticket, error) {
	if customer == 0 || limit < 1 || limit > 50 {
		return nil, inputError("客户编号须大于0，每次查询1至50条")
	}
	if title != "" && (!utf8.ValidString(title) || strings.TrimSpace(title) == "" || utf8.RuneCountInString(title) > 120 || strings.IndexFunc(title, unicode.IsControl) >= 0) {
		return nil, inputError("标题须为1至120个字符的单行文本")
	}
	query := `SELECT ticket_id, customer_id, title, status, created_at, resolved_at
FROM tickets WHERE customer_id = ?`
	args := []any{customer}
	if title != "" {
		query += " AND title = ?"
		args = append(args, title)
	}
	query += " ORDER BY created_at DESC, ticket_id DESC LIMIT ?"
	args = append(args, limit)
	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query tickets: %w", err)
	}
	defer rows.Close()
	tickets := make([]Ticket, 0)
	for rows.Next() {
		var ticket Ticket
		if err := rows.Scan(&ticket.ID, &ticket.CustomerID, &ticket.Title, &ticket.Status, &ticket.CreatedAt, &ticket.ResolvedAt); err != nil {
			return nil, fmt.Errorf("scan ticket: %w", err)
		}
		tickets = append(tickets, ticket)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read tickets: %w", err)
	}
	return tickets, nil
}

func run(ctx context.Context, args []string, out io.Writer) error {
	flags := flag.NewFlagSet("sql-ticket", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	customer := flags.Uint64("customer", 1, "客户编号")
	limit := flags.Int("limit", 5, "最多返回条数")
	title := flags.String("title", "", "按完整标题筛选")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprintln(out, "用法：sql-ticket -customer 1 -limit 5 [-title 完整标题]")
			return nil
		}
		return inputError("参数格式错误；使用-customer、-limit和-title")
	}
	if flags.NArg() != 0 {
		return inputError("存在未识别的位置参数")
	}
	cfg, err := loadConfig()
	if err != nil {
		return err
	}
	db, err := openDatabase(ctx, cfg)
	if err != nil {
		return err
	}
	defer db.Close()
	queryCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	tickets, err := listTickets(queryCtx, db, *customer, *limit, *title)
	if err != nil {
		return err
	}
	for _, ticket := range tickets {
		resolved := "-"
		if ticket.ResolvedAt.Valid {
			resolved = ticket.ResolvedAt.Time.UTC().Format(time.RFC3339)
		}
		fmt.Fprintf(out, "%d customer=%d status=%s created=%s resolved=%s title=%q\n", ticket.ID, ticket.CustomerID, ticket.Status, ticket.CreatedAt.UTC().Format(time.RFC3339), resolved, ticket.Title)
	}
	fmt.Fprintf(out, "rows=%d\n", len(tickets))
	return nil
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	if err := run(ctx, os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, publicMessage(err))
		os.Exit(1)
	}
}
