// Package drawalerts watches prices against lines drawn on a chart.
package drawalerts

import (
	"errors"
	"net/mail"
	"net/url"
	"strings"
)

// Conditions, mirroring the chart's alert dialog.
const (
	Crossing     = "crossing"
	CrossingUp   = "crossing_up"
	CrossingDown = "crossing_down"
	GreaterThan  = "greater_than"
	LessThan     = "less_than"
)

// Triggers say how often an alert may fire.
const (
	Once            = "once"
	OncePerBar      = "once_per_bar"
	OncePerBarClose = "once_per_bar_close"
	OncePerMinute   = "once_per_minute"
)

const (
	StatusActive    = "active"
	StatusTriggered = "triggered"
	StatusExpired   = "expired"
)

// Point is a chart point. Time is chart time: New York wall-clock read as UTC,
// which is what the web chart stores.
type Point struct {
	Time  float64 `json:"time"`
	Price float64 `json:"price"`
}

// Line is the drawing the alert was created on.
type Line struct {
	ID    string  `json:"id"`
	Type  string  `json:"type"`
	Price float64 `json:"price,omitempty"`
	From  *Point  `json:"from,omitempty"`
	To    *Point  `json:"to,omitempty"`
}

// Notify is where a fired alert is delivered.
type Notify struct {
	App          bool   `json:"app"`
	Toast        bool   `json:"toast"`
	Email        bool   `json:"email"`
	Webhook      bool   `json:"webhook"`
	WebhookURL   string `json:"webhook_url"`
	Sound        bool   `json:"sound"`
	SoundName    string `json:"sound_name"`
	SoundRepeat  bool   `json:"sound_repeat"`
	PlainText    bool   `json:"plain_text"`
	PlainEmail   string `json:"plain_email"`
	WeekdaysOnly bool   `json:"weekdays_only"`
	Timezone     string `json:"timezone"`
}

// Definition is what the user chose.
type Definition struct {
	InstrumentType string `json:"instrument_type"`
	Interval       string `json:"interval"`
	Line           Line   `json:"line"`
	Condition      string `json:"condition"`
	Trigger        string `json:"trigger"`
	// ExpiresAt is unix seconds; 0 never expires.
	ExpiresAt int64  `json:"expires_at"`
	Name      string `json:"name"`
	Message   string `json:"message"`
	Notify    Notify `json:"notify"`
}

// State is what the watcher remembers between checks.
type State struct {
	LastPrice   *float64 `json:"last_price,omitempty"`
	CheckedAt   int64    `json:"checked_at"`
	FiredBucket int64    `json:"fired_bucket,omitempty"`
	FiredAt     int64    `json:"fired_at,omitempty"`
}

// Alert is one stored alert.
type Alert struct {
	ID         string     `json:"id"`
	UserID     string     `json:"-"`
	Symbol     string     `json:"symbol"`
	Status     string     `json:"status"`
	Definition Definition `json:"definition"`
	State      State      `json:"state"`
	CreatedAt  int64      `json:"created_at"`
}

var intervalSeconds = map[string]int64{"1": 60, "5": 300, "15": 900, "60": 3600, "240": 14400, "D": 86400}

// Validate rejects anything the watcher could not evaluate or deliver.
func (d Definition) Validate() error {
	if _, ok := intervalSeconds[d.Interval]; !ok {
		return errors.New("unknown interval")
	}
	switch d.Condition {
	case Crossing, CrossingUp, CrossingDown, GreaterThan, LessThan:
	default:
		return errors.New("unknown condition")
	}
	switch d.Trigger {
	case Once, OncePerBar, OncePerBarClose, OncePerMinute:
	default:
		return errors.New("unknown trigger")
	}
	switch d.Line.Type {
	case "horizontal":
		if d.Line.Price <= 0 {
			return errors.New("the line needs a price")
		}
	case "trendline", "ray", "arrow":
		if d.Line.From == nil || d.Line.To == nil || d.Line.From.Time == d.Line.To.Time {
			return errors.New("the line needs two points at different times")
		}
	default:
		return errors.New("alerts work on horizontal lines, trend lines, rays and arrows")
	}
	if len(d.Name) > 200 || len(d.Message) > 4000 {
		return errors.New("name or message is too long")
	}
	n := d.Notify
	if n.Webhook {
		u, err := url.Parse(n.WebhookURL)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return errors.New("enter a valid webhook URL")
		}
	}
	if n.PlainText {
		if _, err := mail.ParseAddress(n.PlainEmail); err != nil || strings.ContainsAny(n.PlainEmail, "\r\n") {
			return errors.New("enter a valid address for plain text")
		}
	}
	return nil
}
