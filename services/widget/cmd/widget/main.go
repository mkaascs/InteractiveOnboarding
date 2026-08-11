package main

import (
	"context"
	"github.com/M2IE/Interactive-onboarding/pkg/clickhouse"
	"log/slog"
)

func main() {
	chConn, err := clickhouse.New(context.Background(), clickhouse.Options{
		Addr:     cfg.Addr(),
		Database: cfg.ClickHouseConfig.DBName,
		Username: cfg.ClickHouseConfig.User,
		Password: cfg.ClickHouseConfig.Password,
	})

	if err != nil {
		slog.Error("ClickHouse connection error", "error", err)
		return
	}

	defer func() {
		if err = chConn.Close(); err != nil {
			slog.Error("error while closing clickhouse", "error", err)
		}
	}()
}
