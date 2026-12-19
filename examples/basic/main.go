package main

import (
	"context"

	"github.com/pdcgo/san_materialized"
)

type AssetMetric struct{}

// MetricID implements [san_materialized.Metric].
func (a *AssetMetric) MetricID() string {
	return "materialize_asset_metric"
}

// Build implements [san_materialized.Metric].
func (a *AssetMetric) Build(ctx *san_materialized.ComputeContext) error {
	panic("unimplemented")
}

func main() {
	ctx := context.Background()

	err := san_materialized.Compute(ctx, "stat_test",
		&AssetMetric{},
	)
	if err != nil {
		panic(err)
	}

}
