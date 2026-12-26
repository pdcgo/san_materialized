package san_materialized

import (
	"context"
	"errors"
	"log/slog"

	"gorm.io/gorm"
)

type Metric interface {
	Build(ctx *ComputeContext, ex *MetricExecution) error
	MetricID() string
}

type ComputeContext struct {
	db        *gorm.DB
	ctx       context.Context
	stack     *Stack[*MetricExecution]
	metricMap map[string]Metric
	Schema    string
}

func NewComputeContext(ctx context.Context, schema string, db *gorm.DB) *ComputeContext {
	return &ComputeContext{
		ctx:       ctx,
		stack:     NewStack[*MetricExecution](),
		metricMap: map[string]Metric{},
		db:        db,
		Schema:    schema,
	}
}

func (c *ComputeContext) DB() *gorm.DB {
	return c.db
}

func (c *ComputeContext) Depend(metric Metric) (Metric, error) {
	id := metric.MetricID()
	_, ok := c.metricMap[id]
	if ok {
		return metric, nil
	}

	ex := NewMetricExecution(metric)

	err := metric.Build(c, ex)
	if err != nil {
		return nil, err
	}

	c.stack.Push(ex)
	c.metricMap[id] = metric
	return metric, err
}

func (c *ComputeContext) Compute(metrics ...Metric) error {

	if len(metrics) == 0 {
		return errors.New("compute empty metric")
	}

	// build execution
	var err error
	for _, metric := range metrics {
		_, err = c.Depend(metric)
		if err != nil {
			return err
		}
	}

	// execution
Loop:
	for {
		select {
		case <-c.ctx.Done():
			break Loop
		default:
			ex, ok := c.stack.Pop()
			if !ok {
				break Loop
			}

			for _, handler := range ex.handlers {
				err = handler()
				if err != nil {
					slog.Error(err.Error(), "metric_name", ex.metricID)
					return err
				}
			}

		}
	}

	return err

}
