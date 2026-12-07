package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net"
	"os"
	"regexp"
	"strconv"
	"time"

	"github.com/go-sql-driver/mysql"
)

type inputError string

func (e inputError) Error() string { return string(e) }

func loadConfig() (*mysql.Config, error) {
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	name := os.Getenv("DB_NAME")
	addr := os.Getenv("DB_ADDR")
	if name == "" {
		name = "mszlu_sql_lab"
	}
	if addr == "" {
		addr = "127.0.0.1:3306"
	}
	if !regexp.MustCompile(`^[A-Za-z0-9_]{1,32}$`).MatchString(user) || password == "" {
		return nil, inputError("请设置练习账号的DB_USER和非空DB_PASSWORD")
	}
	if !regexp.MustCompile(`^[A-Za-z0-9_]{1,64}$`).MatchString(name) {
		return nil, inputError("DB_NAME须为1至64位英文字母、数字或下划线")
	}
	host, port, err := net.SplitHostPort(addr)
	if err != nil || (host != "127.0.0.1" && host != "::1") {
		return nil, inputError("DB_ADDR须为本机回环地址与端口，例如127.0.0.1:3306")
	}
	n, err := strconv.Atoi(port)
	if err != nil || n < 1 || n > 65535 {
		return nil, inputError("数据库端口须为1至65535的整数")
	}
	cfg := mysql.NewConfig()
	cfg.User, cfg.Passwd = user, password
	cfg.Net, cfg.Addr, cfg.DBName = "tcp", addr, name
	cfg.ParseTime, cfg.Loc = true, time.UTC
	if err := cfg.Apply(mysql.Charset("utf8mb4", "utf8mb4_0900_ai_ci")); err != nil {
		return nil, fmt.Errorf("configure charset: %w", err)
	}
	cfg.Params = map[string]string{"time_zone": "'+00:00'"}
	cfg.Timeout, cfg.ReadTimeout, cfg.WriteTimeout = 2*time.Second, 3*time.Second, 3*time.Second
	cfg.ClientFoundRows, cfg.MultiStatements, cfg.InterpolateParams = false, false, false
	return cfg, nil
}

func openDatabase(ctx context.Context, cfg *mysql.Config) (*sql.DB, error) {
	connector, err := mysql.NewConnector(cfg)
	if err != nil {
		return nil, fmt.Errorf("create connector: %w", err)
	}
	db := sql.OpenDB(connector)
	db.SetMaxOpenConns(2)
	db.SetMaxIdleConns(2)
	db.SetConnMaxLifetime(5 * time.Minute)
	db.SetConnMaxIdleTime(time.Minute)
	pingCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	if err := db.PingContext(pingCtx); err != nil {
		db.Close()
		return nil, fmt.Errorf("ping: %w", err)
	}
	return db, nil
}

func publicMessage(err error) string {
	var invalid inputError
	if errors.As(err, &invalid) {
		return invalid.Error()
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return "数据库操作超时，检查服务响应及连接池占用"
	}
	if errors.Is(err, context.Canceled) {
		return "数据库操作已取消"
	}
	if errors.Is(err, sql.ErrNoRows) {
		return "未找到记录"
	}
	var dbErr *mysql.MySQLError
	if errors.As(err, &dbErr) {
		switch dbErr.Number {
		case 1062:
			return "工单编号已存在（1062），请先查询原记录"
		case 1216, 1452:
			return fmt.Sprintf("引用的客户不存在（%d），请核对客户编号", dbErr.Number)
		}
		return fmt.Sprintf("数据库返回错误，编号%d", dbErr.Number)
	}
	return "数据库操作失败，请检查连接配置、服务状态和表结构"
}
