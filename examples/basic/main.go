package main

import (
	"context"

	"github.com/pdcgo/san_materialized"
)

type ReadyStockMetric struct{}

// Build implements [san_materialized.Metric].
func (a *ReadyStockMetric) Build(ctx *san_materialized.ComputeContext, ex *san_materialized.MetricExecution) error {

	return nil
}

// MetricID implements [san_materialized.Metric].
func (a *ReadyStockMetric) MetricID() string {
	return "materialize_asset_metric"
}

func main() {
	ctx := context.Background()
	schema := "stat_test"

	compute := san_materialized.NewComputeContext(ctx, schema, nil)
	err := compute.Compute(&ReadyStockMetric{})
	if err != nil {
		panic(err)
	}

}
