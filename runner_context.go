package san_materialized

import (
	"context"
	"errors"
)

type Metric interface {
	Build(ctx *ComputeContext) error
	MetricID() string
}

type ComputeContext struct {
	ctx       context.Context
	stack     *Stack[Metric]
	metricMap map[string]Metric
	Schema    string
}

func NewComputeContext(ctx context.Context, schema string) *ComputeContext {
	return &ComputeContext{
		ctx:       ctx,
		stack:     NewStack[Metric](),
		metricMap: map[string]Metric{},
		Schema:    schema,
	}
}

func (c *ComputeContext) Depend(metric Metric) (Metric, error) {
	id := metric.MetricID()
	_, ok := c.metricMap[id]
	if ok {
		return metric, nil
	}

	err := metric.Build(c)
	if err != nil {
		return nil, err
	}

	c.stack.Push(metric)
	c.metricMap[id] = metric
	return metric, err
}

func Compute(ctx context.Context, schema string, metrics ...Metric) error {

	compute := NewComputeContext(ctx, schema)

	if len(metrics) == 0 {
		return errors.New("compute empty metric")
	}

	// build execution
	var err error
	for _, metric := range metrics {
		compute.stack.Push(metric)
		err = metric.Build(compute)
		if err != nil {
			return err
		}
	}

	return err

	// execution
Loop:
	for {
		select {
		case <-ctx.Done():
			break Loop
		default:
			metric, ok := compute.stack.Pop()
			if !ok {
				break Loop
			}

			metric.
		}
	}

}

type ReportMetric struct{}
