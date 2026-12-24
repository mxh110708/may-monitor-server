// Package billing projects raw interface counters into optional, per-node quota periods.
// Stored metrics and the Agent's counters are never reset or overwritten.
package billing

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"
	_ "time/tzdata"

	"github.com/komari-monitor/komari/database/models"
	"github.com/komari-monitor/komari/internal/metricstore"
	v2 "github.com/komari-monitor/komari/protocol/v2"
	"gorm.io/gorm"
)

type Period struct {
	Start      time.Time `json:"start"`
	Next       time.Time `json:"next"`
	Up         int64     `json:"up"`
	Down       int64     `json:"down"`
	Used       int64     `json:"used"`
	Partial    bool      `json:"partial"`
	Calibrated bool      `json:"calibrated"`
}

type checkpoint struct {
	Start                    time.Time
	At                       time.Time
	RawUp, RawDown, Up, Down int64
	Partial                  bool
	CalibrationMode          string
	Offset                   int64
}

func window(c models.Client, now time.Time) (time.Time, time.Time, error) {
	if len(c.TrafficZone) > 64 || c.TrafficZone == "" || c.TrafficZone == "Local" {
		return time.Time{}, time.Time{}, fmt.Errorf("invalid billing time zone")
	}
	loc, err := time.LoadLocation(c.TrafficZone)
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("invalid billing time zone")
	}
	const layout = "2006-01-02T15:04"
	anchor, err := time.ParseInLocation(layout, c.TrafficAnchor, loc)
	if err != nil || anchor.Year() < 1970 || anchor.Format(layout) != c.TrafficAnchor {
		return time.Time{}, time.Time{}, fmt.Errorf("invalid reset anchor")
	}
	now = now.In(loc)
	var index int
	var at func(int) time.Time
	switch c.TrafficReset {
	case "monthly", "yearly":
		step := 1
		if c.TrafficReset == "yearly" {
			step = 12
		}
		index = ((now.Year()-anchor.Year())*12 + int(now.Month()-anchor.Month())) / step
		at = func(i int) time.Time {
			month := anchor.Month() + time.Month(i*step)
			last := time.Date(anchor.Year(), month+1, 0, 12, 0, 0, 0, loc).Day()
			return time.Date(anchor.Year(), month, min(anchor.Day(), last), anchor.Hour(), anchor.Minute(), 0, 0, loc)
		}
	case "weekly", "days":
		days := c.TrafficDays
		if c.TrafficReset == "weekly" {
			days = 7
		}
		if days < 1 || days > 3660 {
			return time.Time{}, time.Time{}, fmt.Errorf("reset interval must be 1..3660 days")
		}
		// Compare calendar dates, not elapsed 24-hour blocks across DST transitions.
		ordinal := func(t time.Time) int {
			return int(time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC).Unix() / 86400)
		}
		index = (ordinal(now) - ordinal(anchor)) / days
		at = func(i int) time.Time { return anchor.AddDate(0, 0, i*days) }
	default:
		return time.Time{}, time.Time{}, fmt.Errorf("invalid reset cycle")
	}
	// Division rounds toward zero for anchors in the future.
	for at(index).After(now) {
		index--
	}
	return at(index).UTC(), at(index + 1).UTC(), nil
}

func add(a, b int64) int64 {
	if b > 0 && a > math.MaxInt64-b {
		return math.MaxInt64
	}
	return max(0, a+b)
}

func Used(mode string, up, down int64) int64 {
	switch mode {
	case "up":
		return up
	case "down":
		return down
	case "sum":
		return add(up, down)
	case "min":
		return min(up, down)
	default:
		return max(up, down)
	}
}

func encode(cp checkpoint) string {
	data, _ := json.Marshal(cp)
	return string(data)
}

// Advance a copy only. Scheduled work persists a checkpoint once a minute,
// independent of dashboard polling, alert settings and metric retention.
func Project(c models.Client, r v2.Report) (*Period, string, error) {
	if c.TrafficReset == "" || c.TrafficReset == "none" {
		return nil, "", nil
	}
	start, next, err := window(c, r.UpdatedAt)
	if err != nil {
		return nil, "", err
	}
	var cp checkpoint
	if c.TrafficCheckpoint != "" {
		if err = json.Unmarshal([]byte(c.TrafficCheckpoint), &cp); err != nil {
			return nil, "", fmt.Errorf("invalid traffic checkpoint")
		}
	}
	if r.UpdatedAt.Before(cp.At) {
		return nil, "", fmt.Errorf("out-of-order report")
	}
	if !cp.Start.Equal(start) {
		// Never charge the old period's raw counter to the new period.
		cp = checkpoint{Start: start, Partial: r.UpdatedAt.Sub(start) > 2*time.Minute}
	} else if r.UpdatedAt.After(cp.At) {
		cp.Up = add(cp.Up, metricstore.TrafficCounterDelta(r.Network.TotalUp, cp.RawUp))
		cp.Down = add(cp.Down, metricstore.TrafficCounterDelta(r.Network.TotalDown, cp.RawDown))
	}
	cp.At = r.UpdatedAt
	cp.RawUp, cp.RawDown = r.Network.TotalUp, r.Network.TotalDown
	used := Used(c.TrafficLimitType, cp.Up, cp.Down)
	calibrated := cp.CalibrationMode != "" && cp.CalibrationMode == c.TrafficLimitType
	if calibrated {
		used = add(used, cp.Offset)
	}
	return &Period{Start: start, Next: next, Up: cp.Up, Down: cp.Down, Used: used, Partial: cp.Partial, Calibrated: calibrated}, encode(cp), nil
}

func Persist(db *gorm.DB, c models.Client, encoded string) error {
	if encoded == "" || encoded == c.TrafficCheckpoint {
		return nil
	}
	return db.Model(&models.Client{}).Where("uuid = ? AND COALESCE(traffic_checkpoint, '') = ? AND traffic_reset = ? AND traffic_anchor = ? AND traffic_zone = ? AND COALESCE(traffic_days, 0) = ?", c.UUID, c.TrafficCheckpoint, c.TrafficReset, c.TrafficAnchor, c.TrafficZone, c.TrafficDays).UpdateColumn("traffic_checkpoint", encoded).Error
}

// Configure is called only by the authenticated client editor. The checkpoint
// is generated here and committed atomically with the edited schedule.
func Configure(ctx context.Context, c models.Client, updates map[string]any, r *v2.Report, now time.Time) error {
	for k := range updates {
		key := strings.ReplaceAll(strings.ToLower(k), "_", "")
		if key == "trafficcheckpoint" || key == "renewalday" {
			return fmt.Errorf("internal billing field")
		}
	}
	previous := c
	for key, field := range map[string]*string{"traffic_reset": &c.TrafficReset, "traffic_anchor": &c.TrafficAnchor, "traffic_zone": &c.TrafficZone, "traffic_limit_type": &c.TrafficLimitType} {
		if v, exists := updates[key]; exists {
			value, ok := v.(string)
			if !ok {
				return fmt.Errorf("invalid %s", key)
			}
			*field = value
		}
	}
	if value, ok := updates["traffic_days"]; ok {
		n, ok := value.(float64)
		if !ok || n < 0 || n > 3660 || n != math.Trunc(n) {
			return fmt.Errorf("invalid reset interval")
		}
		c.TrafficDays = int(n)
	}
	if _, changed := updates["traffic_limit_type"]; changed {
		switch c.TrafficLimitType {
		case "sum", "max", "min", "up", "down":
		default:
			return fmt.Errorf("invalid traffic mode")
		}
	}
	raw, calibrate := updates["traffic_calibration"]
	delete(updates, "traffic_calibration")
	if c.TrafficReset == "none" || c.TrafficReset == "" {
		if calibrate {
			return fmt.Errorf("select a reset period before calibration")
		}
		if _, ok := updates["traffic_reset"]; ok {
			updates["traffic_anchor"] = ""
			updates["traffic_zone"] = ""
			updates["traffic_days"] = 0
			updates["traffic_checkpoint"] = ""
		}
		return nil
	}
	start, _, err := window(c, now)
	if err != nil {
		return err
	}
	changed := c.TrafficReset != previous.TrafficReset || c.TrafficAnchor != previous.TrafficAnchor || c.TrafficZone != previous.TrafficZone || c.TrafficDays != previous.TrafficDays
	if !changed && !calibrate {
		if c.TrafficLimitType != previous.TrafficLimitType && c.TrafficCheckpoint != "" {
			var cp checkpoint
			if json.Unmarshal([]byte(c.TrafficCheckpoint), &cp) != nil {
				return fmt.Errorf("invalid traffic checkpoint")
			}
			cp.CalibrationMode = ""
			cp.Offset = 0
			updates["traffic_checkpoint"] = encode(cp)
		}
		return nil
	}
	if r == nil || r.UpdatedAt.Before(start) || r.UpdatedAt.After(now) || now.Sub(r.UpdatedAt) > 2*time.Minute {
		if calibrate {
			return fmt.Errorf("a fresh report is required for calibration")
		}
		updates["traffic_checkpoint"] = ""
		return nil
	}
	if changed {
		cp := checkpoint{Start: start, At: r.UpdatedAt, RawUp: r.Network.TotalUp, RawDown: r.Network.TotalDown, Partial: true}
		// Seed from retained *deltas*, never a sum of cumulative samples.
		rows, err := metricstore.GetRecordsByClientAndTime(ctx, c.UUID, start, r.UpdatedAt, metricstore.RecordQueryOptions{MetricNames: []string{metricstore.MetricTrafficUp, metricstore.MetricTrafficDown}})
		if err != nil {
			return fmt.Errorf("load traffic history: %w", err)
		}
		for _, row := range rows {
			if row.Time.Before(start) {
				continue
			}
			cp.Up = add(cp.Up, row.TrafficUp)
			cp.Down = add(cp.Down, row.TrafficDown)
		}
		c.TrafficCheckpoint = encode(cp)
	}
	_, encoded, err := Project(c, *r)
	if err != nil {
		return err
	}
	if calibrate {
		value, ok := raw.(float64)
		if !ok || value < 0 || value > 1<<53-1 || value != math.Trunc(value) {
			return fmt.Errorf("invalid provider usage")
		}
		var cp checkpoint
		if err = json.Unmarshal([]byte(encoded), &cp); err != nil {
			return err
		}
		cp.CalibrationMode = c.TrafficLimitType
		cp.Offset = int64(value) - Used(c.TrafficLimitType, cp.Up, cp.Down)
		encoded = encode(cp)
	}
	updates["traffic_checkpoint"] = encoded
	return nil
}
