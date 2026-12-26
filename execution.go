package san_materialized

import (
	"fmt"

	"gorm.io/gorm"
)

type MetricExecution struct {
	metricID string
	handlers []func() error
}

func NewMetricExecution(met Metric) *MetricExecution {
	return &MetricExecution{
		metricID: met.MetricID(),
		handlers: []func() error{},
	}
}

func (ex *MetricExecution) Exec(handler func() error) {
	ex.handlers = append(ex.handlers, handler)
}

func (ex *MetricExecution) CreateTableFromQuery(db *gorm.DB, tablename string, query string, values ...interface{}) {

	ex.handlers = append(ex.handlers, func() error {
		sql := fmt.Sprintf("create table %s as %s", tablename, query)
		return db.Exec(sql, values...).Error
	})
}
