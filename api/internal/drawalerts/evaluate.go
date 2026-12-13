package drawalerts

import (
	"math"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata"

	"github.com/tradermemos/api/internal/marketdata"
)

var newYork, _ = time.LoadLocation("America/New_York")

// chartTime converts real unix seconds to the chart's clock.
func chartTime(unix int64) float64 {
	_, offset := time.Unix(unix, 0).In(newYork).Zone()
	return float64(unix + int64(offset))
}

// LevelAt is the line's price at a moment, and false where the line is not drawn:
// a trend line stops at its ends, a ray carries on past its second point.
func LevelAt(l Line, unix int64) (float64, bool) {
	if l.Type == "horizontal" {
		return l.Price, true
	}
	if l.From == nil || l.To == nil || l.From.Time == l.To.Time {
		return 0, false
	}
	along := (chartTime(unix) - l.From.Time) / (l.To.Time - l.From.Time)
	if along < 0 || (l.Type != "ray" && along > 1) {
		return 0, false
	}
	return l.From.Price + along*(l.To.Price-l.From.Price), true
}

// Hit is one reason to notify.
type Hit struct {
	Bar   marketdata.Bar
	Level float64
}

// Evaluate walks bars not yet settled and returns the first hit, updating state.
// For once-per-bar-close the bars are whole interval bars; otherwise they are
// one-minute bars, whose high and low catch a touch between checks.
func Evaluate(d Definition, st *State, bars []marketdata.Bar, now int64) *Hit {
	step := intervalSeconds[d.Interval]
	closeOnly := d.Trigger == OncePerBarClose
	var hit *Hit
	for _, bar := range bars {
		if closeOnly {
			if bar.Time+step > now || bar.Time+step <= st.CheckedAt {
				continue
			}
		} else if bar.Time+60 <= st.CheckedAt {
			continue
		}
		at, high, low := bar.Time, bar.High, bar.Low
		if closeOnly {
			at, high, low = bar.Time+step-1, bar.Close, bar.Close
		}
		level, drawn := LevelAt(d.Line, at)
		if drawn && hit == nil && matches(d.Condition, st.LastPrice, high, low, level) {
			bucket := bar.Time / 60
			if d.Trigger == OncePerBar || closeOnly {
				bucket = bar.Time / step
			}
			if bucket > st.FiredBucket {
				st.FiredBucket = bucket
				st.FiredAt = now
				hit = &Hit{Bar: bar, Level: level}
			}
		}
		price := bar.Close
		st.LastPrice = &price
		if closeOnly {
			st.CheckedAt = bar.Time + step
		} else if bar.Time > st.CheckedAt {
			// Stay on the forming minute so its later ticks are still seen.
			st.CheckedAt = bar.Time
		}
	}
	return hit
}

func matches(condition string, last *float64, high, low, level float64) bool {
	up := last != nil && *last < level && high >= level
	down := last != nil && *last > level && low <= level
	switch condition {
	case Crossing:
		return up || down
	case CrossingUp:
		return up
	case CrossingDown:
		return down
	case GreaterThan:
		return high > level
	case LessThan:
		return low < level
	}
	return false
}

var intervalNames = map[string]string{"1": "1m", "5": "5m", "15": "15m", "60": "1h", "240": "4h", "D": "1D"}

func formatPrice(v float64) string {
	decimals := 2
	if math.Abs(v) < 10 {
		decimals = 5
	}
	return strconv.FormatFloat(v, 'f', decimals, 64)
}

// Message fills the placeholders in the user's alert message.
func Message(a Alert, h Hit, now time.Time) string {
	d := a.Definition
	text := d.Message
	if strings.TrimSpace(text) == "" {
		text = a.Symbol + ", " + intervalNames[d.Interval] + " " + strings.ReplaceAll(d.Condition, "_", " ") + " " + d.Line.Type
	}
	return strings.NewReplacer(
		"{{ticker}}", a.Symbol,
		"{{interval}}", intervalNames[d.Interval],
		"{{open}}", formatPrice(h.Bar.Open),
		"{{high}}", formatPrice(h.Bar.High),
		"{{low}}", formatPrice(h.Bar.Low),
		"{{close}}", formatPrice(h.Bar.Close),
		"{{price}}", formatPrice(h.Level),
		"{{time}}", now.UTC().Format(time.RFC3339),
	).Replace(text)
}
