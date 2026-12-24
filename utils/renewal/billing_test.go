package renewal

import (
	"github.com/komari-monitor/komari/database/models"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"testing"
	"time"
)

func TestCatchUpAndRace(t *testing.T) {
	now := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		due   string
		cycle int
		want  string
	}{{"2026-11-01", 30, "2027-01-01"}, {"2026-12-22", 365, "2027-12-22"}, {"2026-12-01", 7, "2026-12-29"}} {
		due, _ := time.Parse(time.DateOnly, tc.due)
		c := models.Client{UUID: "one", ExpiredAt: &due, BillingCycle: tc.cycle, AutoRenewal: true}
		db, e := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
		if e != nil || db.AutoMigrate(&models.Client{}) != nil || db.Create(&c).Error != nil {
			t.Fatal("fixture")
		}
		next, changed, err := advance(db, c, now)
		if err != nil || !changed || next.Format(time.DateOnly) != tc.want {
			t.Fatal(next, changed, err)
		}
		if _, changed, err = advance(db, c, now); err != nil || changed {
			t.Fatal("duplicate")
		}
		c.AutoRenewal = false
		if _, _, ok := nextExpiry(c, now); ok {
			t.Fatal("disabled")
		}
	}
}
func TestOriginalDaySurvivesShortMonth(t *testing.T) {
	due := time.Date(2027, 1, 31, 12, 15, 0, 0, time.UTC)
	c := models.Client{ExpiredAt: &due, BillingCycle: 30, AutoRenewal: true}
	if _, _, ok := nextExpiry(c, due.Add(-time.Minute)); ok {
		t.Fatal("early")
	}
	next, day, _ := nextExpiry(c, due)
	c.ExpiredAt = &next
	c.RenewalDay = day
	got, _, _ := nextExpiry(c, next)
	if got.Day() != 31 || got.Month() != 3 || got.Hour() != 12 {
		t.Fatal(got)
	}
}
