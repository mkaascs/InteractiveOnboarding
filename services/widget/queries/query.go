package queries

import (
	chq "github.com/M2IE/Interactive-onboarding/services/widget/queries/clickhouse"
)

type Query struct {
	*chq.CHQueries
}

func New() *Query {
	return &Query{
		chq.NewCH(),
	}
}
