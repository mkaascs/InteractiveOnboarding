//go:build integration

package analytics

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
	"github.com/M2IE/Interactive-onboarding/pkg/database"
	chq "github.com/M2IE/Interactive-onboarding/services/admin/queries/clickhouse"
	"github.com/M2IE/Interactive-onboarding/tests/dbScenario"
	"github.com/google/uuid"
)

var (
	testDB database.Database
	testCH driver.Conn
)

func TestMain(m *testing.M) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	db, cleanup, err := dbScenario.StartPostgres(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "setup postgres: %v\n", err)
		os.Exit(1)
	}

	testDB = db
	ch, chCleanup, err := dbScenario.StartClickHouse(ctx)
	if err != nil {
		cleanup()
		fmt.Fprintf(os.Stderr, "setup clickhouse: %v\n", err)
		os.Exit(1)
	}

	testCH = ch

	code := m.Run()
	chCleanup()
	cleanup()
	os.Exit(code)
}

func insertCHEvents(t *testing.T, ctx context.Context, projID, scID uuid.UUID, stepID *uuid.UUID, eventType string, n int) {
	t.Helper()
	batch, err := testCH.PrepareBatch(ctx, chq.InsertEvent)

	if err != nil {
		t.Fatalf("prepare ch batch: %v", err)
	}
	for i := 0; i < n; i++ {
		if err := batch.Append(uuid.New(), projID, scID, stepID, fmt.Sprintf("sess-%s-%d", eventType, i), eventType, uuid.NewString()); err != nil {
			t.Fatalf("append ch event: %v", err)
		}
	}

	if err := batch.Send(); err != nil {
		t.Fatalf("send ch batch: %v", err)
	}
}
