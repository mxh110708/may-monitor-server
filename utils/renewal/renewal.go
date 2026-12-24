package renewal

import (
	"fmt"
	"time"

	"github.com/komari-monitor/komari/database/auditlog"
	"github.com/komari-monitor/komari/database/clients"
	"github.com/komari-monitor/komari/database/dbcore"
	"github.com/komari-monitor/komari/database/models"
	messageevent "github.com/komari-monitor/komari/database/models/messageEvent"
	"github.com/komari-monitor/komari/utils/messageSender"
	agent_runtime "github.com/komari-monitor/komari/web/agent"
	"gorm.io/gorm"
)

// The web date picker uses UTC. Advance from the original due date, not the
// reconnect date, even when multiple calendar periods have elapsed.
func nextExpiry(client models.Client, now time.Time) (time.Time, int, bool) {
	if !client.AutoRenewal || client.ExpiredAt == nil || client.BillingCycle <= 0 {
		return time.Time{}, 0, false
	}
	due := client.ExpiredAt.UTC()
	now = now.UTC()
	if due.Year() < 2 || due.After(now) {
		return time.Time{}, 0, false
	}
	cycle := client.BillingCycle
	months := 0
	switch {
	case cycle >= 27 && cycle <= 32:
		months = 1
	case cycle >= 87 && cycle <= 95:
		months = 3
	case cycle >= 175 && cycle <= 185:
		months = 6
	case cycle >= 360 && cycle <= 370:
		months = 12
	case cycle >= 720 && cycle <= 750:
		months = 24
	case cycle >= 1080 && cycle <= 1150:
		months = 36
	case cycle >= 1800 && cycle <= 1850:
		months = 60
	}
	var next time.Time
	day := 0
	if months > 0 {
		day = client.RenewalDay
		if day < 1 || day > 31 {
			day = due.Day()
		}
		elapsed := (now.Year()-due.Year())*12 + int(now.Month()-due.Month())
		n := elapsed / months * months
		next = monthAt(due, n, day)
		if !next.After(now) {
			next = monthAt(due, n+months, day)
		}
	} else {
		if cycle > 3650000 {
			return time.Time{}, 0, false
		}
		elapsed := int((now.Unix() - due.Unix()) / 86400)
		next = due.AddDate(0, 0, (elapsed/cycle+1)*cycle)
	}
	return next, day, next.After(now) && next.Year() <= 9999
}

func advance(db *gorm.DB, client models.Client, now time.Time) (time.Time, bool, error) {
	next, day, due := nextExpiry(client, now)
	if !due {
		return time.Time{}, false, nil
	}
	// The previously read billing settings must still match at commit time.
	result := db.Model(&models.Client{}).Where("uuid = ? AND auto_renewal = ? AND billing_cycle = ? AND expired_at = ?", client.UUID, true, client.BillingCycle, client.ExpiredAt.UTC()).Updates(map[string]any{"expired_at": next, "renewal_day": day, "updated_at": now.UTC()})
	return next, result.RowsAffected == 1, result.Error
}

func CheckAndAutoRenewal(client models.Client) {
	now := time.Now().UTC()
	if _, _, ok := nextExpiry(client, now); !ok {
		return
	}
	reports, online := agent_runtime.GetScopedMonitoringState([]string{client.UUID}, now)
	report, ok := reports[client.UUID]
	if !online[client.UUID] || !ok || report.UpdatedAt.After(now) || now.Sub(report.UpdatedAt) > 2*time.Minute {
		return
	}
	next, changed, err := advance(dbcore.GetDBInstance(), client, now)
	if err != nil {
		auditlog.EventLog("renewal", fmt.Sprintf("Failed to renew client %s: %v", client.UUID, err))
		return
	}
	if !changed {
		return
	}
	client.ExpiredAt = &next
	date := next.Format(time.DateOnly)
	auditlog.EventLog("renewal", fmt.Sprintf("Auto-renewed client: %s until %s", client.Name, date))
	_ = messageSender.SendNotification(models.EventMessage{Event: messageevent.Renew, Clients: []models.Client{client}, Time: now, Emoji: "🔄", Message: fmt.Sprintf("• %s until %s\n", client.Name, date)})
}

func CheckDue() {
	nodes, err := clients.GetAllClientBasicInfo()
	if err != nil {
		return
	}
	for _, c := range nodes {
		CheckAndAutoRenewal(c)
	}
}

// addMonths adds n months and keeps the day within the target month, so a
// renewal due on Oct 31 moves to Nov 30, not Dec 1. time.AddDate would carry
// the overflow into the next month and shift every later renewal.
func addMonths(t time.Time, n int) time.Time {
	return monthAt(t, n, t.Day())
}

func monthAt(t time.Time, n, day int) time.Time {
	first := time.Date(t.Year(), t.Month(), 1, t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), t.Location()).AddDate(0, n, 0)
	lastDay := first.AddDate(0, 1, -1).Day()
	return first.AddDate(0, 0, min(day, lastDay)-1)
}
