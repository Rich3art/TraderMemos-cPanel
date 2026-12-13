package drawalerts

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tradermemos/api/internal/marketdata"
)

const t0 = int64(1_790_000_040) // on a minute boundary

func bar(at int64, low, high, close float64) marketdata.Bar {
	return marketdata.Bar{Time: at, Open: close, High: high, Low: low, Close: close}
}

func def(condition, trigger string) Definition {
	return Definition{Interval: "1", Line: Line{Type: "horizontal", Price: 100}, Condition: condition, Trigger: trigger}
}

func TestCrossingNeedsAPriorSide(t *testing.T) {
	st := &State{}
	require.Nil(t, Evaluate(def(Crossing, Once), st, []marketdata.Bar{bar(t0, 99, 101, 101)}, t0+30))
	require.NotNil(t, Evaluate(def(Crossing, Once), st, []marketdata.Bar{bar(t0+60, 99, 101, 99)}, t0+90))
}

func TestDirectionMatters(t *testing.T) {
	below := 99.0
	up := []marketdata.Bar{bar(t0, 99, 101, 101)}
	require.NotNil(t, Evaluate(def(CrossingUp, Once), &State{LastPrice: &below}, up, t0+30))
	require.Nil(t, Evaluate(def(CrossingDown, Once), &State{LastPrice: &below}, up, t0+30))
}

func TestOncePerMinuteDoesNotRepeatWithinTheMinute(t *testing.T) {
	st := &State{}
	d := def(GreaterThan, OncePerMinute)
	bars := []marketdata.Bar{bar(t0, 101, 102, 101)}
	require.NotNil(t, Evaluate(d, st, bars, t0+10))
	require.Nil(t, Evaluate(d, st, bars, t0+40))
	require.NotNil(t, Evaluate(d, st, []marketdata.Bar{bar(t0+60, 101, 102, 101)}, t0+70))
}

func TestBarCloseWaitsForTheClose(t *testing.T) {
	below := 99.0
	st := &State{LastPrice: &below, CheckedAt: t0}
	d := def(Crossing, OncePerBarClose)
	bars := []marketdata.Bar{bar(t0, 99, 101, 101)}
	require.Nil(t, Evaluate(d, st, bars, t0+30), "bar still forming")
	require.NotNil(t, Evaluate(d, st, bars, t0+61))
	require.Nil(t, Evaluate(d, st, bars, t0+90), "same bar again")
}

func TestRayExtendsAndTrendLineStops(t *testing.T) {
	line := Line{Type: "ray", From: &Point{Time: chartTime(t0 - 7200), Price: 80}, To: &Point{Time: chartTime(t0 - 3600), Price: 90}}
	level, ok := LevelAt(line, t0)
	require.True(t, ok)
	assert.InDelta(t, 100, level, 0.01)
	_, ok = LevelAt(line, t0-9000)
	assert.False(t, ok, "before the ray starts")
	line.Type = "trendline"
	_, ok = LevelAt(line, t0)
	assert.False(t, ok, "past the end of a trend line")
}

func TestMessagePlaceholders(t *testing.T) {
	a := Alert{Symbol: "SOLUSDT", Definition: Definition{Interval: "D", Message: "{{ticker}} {{interval}} at {{close}}"}}
	got := Message(a, Hit{Bar: bar(t0, 1, 200, 187.5)}, time.Unix(t0, 0))
	assert.Equal(t, "SOLUSDT 1D at 187.50", got)
}
