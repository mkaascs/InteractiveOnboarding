package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
	"github.com/M2IE/Interactive-onboarding/pkg/clickhouse"
	chq "github.com/M2IE/Interactive-onboarding/services/admin/queries/clickhouse"
	"github.com/google/uuid"
)

type stepDef struct {
	orderNum int32
	selector string
	title    string
	body     string
	nextURL  string
}

func main() {
	chConn, err := clickhouse.New(ctx, clickhouse.Options{
		Addr:     cfg.Addr(),
		Database: cfg.ClickHouseConfig.DBName,
		Username: cfg.ClickHouseConfig.User,
		Password: cfg.ClickHouseConfig.Password,
	})

	if err != nil {
		slog.Error("failed to connect to clickhouse", "error", err)
		os.Exit(1)
	}

	defer func() { _ = chConn.Close() }()
}

func seedEvents(ctx context.Context, ch driver.Conn, projectID, scenarioID uuid.UUID, stepIDs []uuid.UUID) error {
	batch, err := ch.PrepareBatch(ctx, chq.InsertEvent)
	if err != nil {
		return err
	}

	add := func(stepID *uuid.UUID, sessionID, eventType string) error {
		return batch.Append(uuid.New(), projectID, scenarioID, stepID, sessionID, eventType, uuid.NewString())
	}

	step1 := &stepIDs[0]
	step2 := &stepIDs[1]

	specs := []struct {
		count     int
		stepID    *uuid.UUID
		prefix    string
		eventType string
	}{
		{10, step1, "session-s1", "step_viewed"},
		{7, step2, "session-s2", "step_viewed"},
		{5, step1, "session-c1", "step_completed"},
		{3, step2, "session-c2", "step_completed"},
		{2, nil, "session-sc", "scenario_completed"},
		{1, nil, "session-dismiss", "scenario_dismissed"},
	}

	for _, sp := range specs {
		for i := range sp.count {
			if err := add(sp.stepID, fmt.Sprintf("%s-%d", sp.prefix, i), sp.eventType); err != nil {
				return err
			}
		}
	}

	return batch.Send()
}
