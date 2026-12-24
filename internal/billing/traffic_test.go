package billing

import (
	"github.com/komari-monitor/komari/database/models"
	v2 "github.com/komari-monitor/komari/protocol/v2"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"testing"
	"time"
)

func instant(s string) time.Time {
	v, e := time.Parse(time.RFC3339, s)
	if e != nil {
		panic(e)
	}
	return v
}
func TestWindows(t *testing.T) {
	for _, tc := range []struct{ mode, anchor, zone, now, start, next string }{
		{"monthly", "2027-01-05T00:00", "UTC", "2026-12-24T01:00:00Z", "2026-12-05T00:00:00Z", "2027-01-05T00:00:00Z"},
		{"monthly", "2026-10-22T00:00", "UTC", "2026-12-22T00:00:00Z", "2026-12-22T00:00:00Z", "2027-01-22T00:00:00Z"},
		{"monthly", "2027-03-31T00:00", "UTC", "2027-03-01T01:00:00Z", "2027-02-28T00:00:00Z", "2027-03-31T00:00:00Z"},
		{"yearly", "2024-02-29T08:30", "Asia/Shanghai", "2027-03-01T00:00:00Z", "2027-02-28T00:30:00Z", "2028-02-29T00:30:00Z"},
		{"weekly", "2026-03-02T00:00", "America/Los_Angeles", "2026-03-08T13:00:00Z", "2026-03-02T08:00:00Z", "2026-03-09T07:00:00Z"},
		{"days", "2027-01-10T15:00", "UTC", "2026-12-27T14:59:59Z", "2026-12-13T15:00:00Z", "2026-12-27T15:00:00Z"},
	} {
		c := models.Client{TrafficReset: tc.mode, TrafficDays: 14, TrafficZone: tc.zone, TrafficAnchor: tc.anchor}
		start, next, err := window(c, instant(tc.now))
		if err != nil || !start.Equal(instant(tc.start)) || !next.Equal(instant(tc.next)) {
			t.Errorf("%s %v %v %v", tc.mode, start, next, err)
		}
	}
}
func TestUsageAndCheckpoint(t *testing.T) {
	for mode, want := range map[string]int64{"up": 8, "down": 15, "max": 15, "min": 8, "sum": 23} {
		if Used(mode, 8, 15) != want {
			t.Fatal(mode)
		}
	}
	c := models.Client{UUID: "test", TrafficLimitType: "sum", TrafficReset: "monthly", TrafficAnchor: "2026-12-22T00:00", TrafficZone: "UTC"}
	r := v2.Report{UUID: c.UUID, UpdatedAt: instant("2026-12-24T06:00:00Z")}
	r.Network.TotalUp = 700 << 30
	r.Network.TotalDown = 500 << 30
	u := map[string]any{"traffic_calibration": float64(123450000000)}
	if err := Configure(t.Context(), c, u, &r, r.UpdatedAt); err != nil {
		t.Fatal(err)
	}
	c.TrafficCheckpoint = u["traffic_checkpoint"].(string)
	r.UpdatedAt = r.UpdatedAt.Add(time.Minute)
	r.Network.TotalUp += 7
	r.Network.TotalDown += 16
	p, encoded, err := Project(c, r)
	if err != nil || p.Used != 123450000023 || !p.Calibrated || p.Up != 7 || p.Down != 16 {
		t.Fatal(p, err)
	}
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if db.AutoMigrate(&models.Client{}) != nil || db.Create(&c).Error != nil {
		t.Fatal("fixture")
	}
	if err := Persist(db, c, encoded); err != nil {
		t.Fatal(err)
	}
	if err := Persist(db, c, "stale"); err != nil {
		t.Fatal(err)
	}
	var restored models.Client
	if db.First(&restored).Error != nil || restored.TrafficCheckpoint != encoded {
		t.Fatal("lost checkpoint")
	}
	p, _, err = Project(restored, r)
	if err != nil || p.Used != 123450000023 {
		t.Fatal("double count", p)
	}
	r.UpdatedAt = r.UpdatedAt.Add(time.Minute)
	r.Network.TotalUp = 19
	r.Network.TotalDown = 10
	p, _, _ = Project(restored, r)
	if p.Used != 123450000052 {
		t.Fatal("counter reset", p)
	}
	r.UpdatedAt = instant("2027-01-22T00:00:00Z")
	p, _, _ = Project(restored, r)
	if p.Calibrated || p.Used != 0 || p.Partial {
		t.Fatal("rollover", p)
	}
	if p, _, _ := Project(models.Client{}, r); p != nil {
		t.Fatal("legacy totals changed")
	}
}
func TestRejectInvalidEdits(t *testing.T) {
	for _, u := range []map[string]any{{"traffic_days": 1.5}, {"traffic_checkpoint": "bad"}, {"traffic_reset": "other"}, {"traffic_limit_type": "foo"}, {"traffic_reset": "days", "traffic_zone": "UTC", "traffic_anchor": "2026-10-20T00:00", "traffic_days": 0.0}, {"traffic_calibration": 9.0}} {
		if Configure(t.Context(), models.Client{}, u, nil, time.Now()) == nil {
			t.Fatal(u)
		}
	}
}
