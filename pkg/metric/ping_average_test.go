package metric

import "testing"

func TestPingAverageRequiresMatchingSamples(t *testing.T) {
	key := rollupKey{entityID: "a"}
	lat := metricSeriesAccumulator{
		needSummary: true,
		spec:        BatchSeriesSpec{MetricName: "ping.latency_ms", Aggregations: []Aggregation{AggAvg}},
		groups:      map[rollupKey]*rollupAggregateState{key: {summary: &queryRollupSummary{min: -1, count: 4, sum: -3}}},
	}
	loss := map[rollupKey]*rollupAggregateState{key: {summary: &queryRollupSummary{count: 3, sum: 3}}}
	if points, err := lat.points(OrderAsc, loss); err != nil {
		t.Fatal(err)
	} else if p := points[AggAvg][0]; p.Value != -0.75 || p.ValidCount() != 4 {
		t.Fatalf("mismatched loss should be ignored: %+v", p)
	}
	loss[key].summary.count = 4
	if points, err := lat.points(OrderAsc, loss); err != nil {
		t.Fatal(err)
	} else if p := points[AggAvg][0]; p.Value != 0 || p.ValidCount() != 1 {
		t.Fatalf("zero latency is a valid success: %+v", p)
	}
}
