package metricstore

import (
	"context"
	"math"
	"testing"
	"time"

	"github.com/komari-monitor/komari/database/models"
	"github.com/komari-monitor/komari/pkg/metric"
)

func TestPingAveragesExcludeLoss(t *testing.T) {
	ctx := context.Background()
	s := useReportTestStore(t, nil)
	// Keep both buckets inside May’s ten-minute ingestion window.
	const interval = 2 * time.Minute
	start := time.Now().UTC().Truncate(interval).Add(-3 * interval)
	var records []models.PingRecord
	for i := range 30 {
		ts := start.Add(time.Duration(i) * (interval / 30))
		v := -1
		if i == 0 {
			v = 168
		}
		records = append(records,
			models.PingRecord{Client: "a", TaskId: 1, Time: ts, Value: v},
			models.PingRecord{Client: "a", TaskId: 2, Time: ts, Value: 42},
			models.PingRecord{Client: "b", TaskId: 1, Time: ts, Value: 55},
			models.PingRecord{Client: "a", TaskId: 1, Time: ts.Add(interval), Value: -1},
		)
	}
	if err := writePingRecords(ctx, records); err != nil {
		t.Fatal(err)
	}
	if err := s.FlushAllHot(ctx); err != nil {
		t.Fatal(err)
	}
	q := MetricsQuery{
		Store: s, Mode: QuerySeries, Source: SourceRollup, Grouping: GroupSeries,
		Entities: EntityScope{IDs: []string{"a", "b"}}, Start: start, End: start.Add(2 * interval),
		Specs: []MetricSpec{{Name: MetricPingLatency, Interval: interval, Aggregations: []metric.Aggregation{metric.AggAvg, metric.AggLast}}},
	}
	for _, lossInterval := range []time.Duration{0, time.Minute, interval} {
		if lossInterval != 0 {
			q.Specs = append(q.Specs[:1], MetricSpec{Name: MetricPingLoss, Interval: lossInterval})
		}
		got, err := QueryMetrics(ctx, q)
		if err != nil {
			t.Fatal(err)
		}
		loss, ok := got.Values[MetricPingLoss]
		if ok != (lossInterval != 0) || got.Intervals[MetricPingLoss] != lossInterval {
			t.Fatalf("unexpected loss series for %v", lossInterval)
		}
		if lossInterval == interval {
			for _, p := range loss[metric.AggAvg] {
				if p.EntityID == "a" && p.Tags["task_id"] == "1" && p.Bucket.Equal(start) && math.Abs(p.Value-29.0/30) > 1e-9 {
					t.Fatalf("loss changed: %v", loss)
				}
			}
		}
		pts := got.Values[MetricPingLatency][metric.AggAvg]
		if len(pts) != 4 {
			t.Fatalf("unexpected averages: %v", pts)
		}
		for _, p := range pts {
			want, valid := 168.0, 1
			switch {
			case p.EntityID == "b":
				want, valid = 55, 30
			case p.Tags["task_id"] == "2":
				want, valid = 42, 30
			case p.Bucket.Equal(start.Add(interval)):
				want, valid = -1, 0
			}
			if p.Count != 30 || p.ValidCount() != valid || math.Abs(p.Value-want) > 1e-9 {
				t.Fatalf("loss interval %v: got %+v, want %v (%d valid)", lossInterval, p, want, valid)
			}
		}
		for _, p := range got.Values[MetricPingLatency][metric.AggLast] {
			if p.EntityID == "a" && p.Tags["task_id"] == "1" && p.Value != -1 {
				t.Fatal("raw failure marker lost in last value")
			}
		}
	}
}
