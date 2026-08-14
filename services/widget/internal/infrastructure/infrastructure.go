package infrastructure

import (
	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
	repositories "github.com/M2IE/Interactive-onboarding/services/widget/internal/infrastructure/repository"
	"github.com/M2IE/Interactive-onboarding/services/widget/queries"
)

type WidgetInfrastructure struct {
	*repositories.EventClickHouseRepository
}

func NewWidgetInfrastructure(q *queries.Query, chConn driver.Conn) *WidgetInfrastructure {
	return &WidgetInfrastructure{
		EventClickHouseRepository: repositories.NewEventClickHouseRepository(chConn, q),
	}
}
