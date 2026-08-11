package analytics

import (
	"context"
	"database/sql"
	"errors"
	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
	"github.com/M2IE/Interactive-onboarding/pkg/database"
	"github.com/M2IE/Interactive-onboarding/services/admin/internal/domain"
	chq "github.com/M2IE/Interactive-onboarding/services/admin/queries/clickhouse"
	"github.com/google/uuid"
)

type AnalyticsInfrastructure struct {
	ch driver.Conn
}

func NewAnalyticsInfrastructure(ch driver.Conn) *AnalyticsInfrastructure {
	return &AnalyticsInfrastructure{
		ch: ch,
	}
}

func (a *AnalyticsInfrastructure) GetScenarioAnalytics(ctx context.Context, db database.Querier, scenarioID uuid.UUID) (*domain.Analytics, error) {
	firstStepID, err := a.q.GetFirstStepID(ctx, a.querier(db), scenarioID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}

	var totalViews, completed, dismissed uint64
	err = a.ch.QueryRow(ctx, chq.GetScenarioAnalytics, firstStepID, scenarioID).
		Scan(&totalViews, &completed, &dismissed)

	if err != nil {
		return nil, err
	}

	return &domain.Analytics{
		TotalViews: int(totalViews),
		Completed:  int(completed),
		Dismissed:  int(dismissed),
	}, nil
}

func (a *AnalyticsInfrastructure) GetStepAnalytics(ctx context.Context, db database.Querier, scenarioID uuid.UUID) ([]domain.StepAnalytics, error) {
	steps, err := a.q.GetStepsByScenario(ctx, a.querier(db), scenarioID)
	if err != nil {
		return nil, err
	}

	type counts struct{ views, completed uint64 }
	byStep := make(map[uuid.UUID]counts)

	rows, err := a.ch.Query(ctx, chq.GetStepAnalytics, scenarioID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var stepID *uuid.UUID
		var views, completed uint64
		if err := rows.Scan(&stepID, &views, &completed); err != nil {
			return nil, err
		}
		if stepID != nil {
			byStep[*stepID] = counts{views: views, completed: completed}
		}
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	result := make([]domain.StepAnalytics, 0, len(steps))
	for _, s := range steps {
		c := byStep[s.ID]
		result = append(result, domain.StepAnalytics{
			StepID:    s.ID,
			Title:     s.Title,
			OrderNum:  int(s.OrderNum),
			Views:     int(c.views),
			Completed: int(c.completed),
		})
	}

	return result, nil
}
