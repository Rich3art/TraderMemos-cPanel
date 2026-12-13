package drawalerts

import (
	"context"
	"log/slog"
	"strings"
	"time"
	"uuid"

	"github.com/tradermemos/api/internal/mailer"
	"github.com/tradermemos/api/internal/marketdata"
	"github.com/tradermemos/api/internal/store"
)

// Deliverer reaches the channels shared with the journal alerts.
type Deliverer interface {
	PushApp(ctx context.Context, userID, title, body string) error
	PostText(ctx context.Context, url, body string) error
}

// Service checks active alerts against fresh prices.
type Service struct {
	Store    Store
	Users    store.Querier
	Provider marketdata.Provider
	Deliver  Deliverer
	Log      *slog.Logger
	Now      func() time.Time
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

// Price returns the latest traded price, used as the starting side of a line.
func (s *Service) Price(ctx context.Context, symbol, instrumentType string) (float64, bool) {
	now := s.now().UTC()
	bars, err := s.fetch(ctx, symbol, instrumentType, "1", now.Add(-12*time.Hour), now)
	if err != nil || len(bars) == 0 {
		// Markets closed: fall back to the last daily close.
		bars, err = s.fetch(ctx, symbol, instrumentType, "D", now.Add(-10*24*time.Hour), now)
	}
	if err != nil || len(bars) == 0 {
		return 0, false
	}
	return bars[len(bars)-1].Close, true
}

func (s *Service) fetch(ctx context.Context, symbol, instrumentType, interval string, from, to time.Time) ([]marketdata.Bar, error) {
	// Straight to the provider: the bar cache would hand back stale prices.
	return s.Provider.FetchBars(ctx, marketdata.Request{
		Symbol: symbol, InstrumentType: instrumentType, Interval: interval, From: from, To: to,
	})
}

// Run checks every active alert once. One failing symbol does not stop the rest.
func (s *Service) Run(ctx context.Context) error {
	alerts, err := s.Store.Active(ctx)
	if err != nil {
		return err
	}
	now := s.now().UTC()
	cache := map[string][]marketdata.Bar{}
	for _, a := range alerts {
		d := a.Definition
		if d.ExpiresAt > 0 && now.Unix() >= d.ExpiresAt {
			a.Status = StatusExpired
			if err := s.Store.Save(ctx, a); err != nil {
				return err
			}
			continue
		}
		// Twelve hours of minutes stays inside one exchange response.
		interval, back := "1", 12*time.Hour
		if d.Trigger == OncePerBarClose {
			interval = d.Interval
			back = time.Duration(intervalSeconds[d.Interval]) * time.Second * 10
		}
		key := strings.Join([]string{a.Symbol, d.InstrumentType, interval}, "|")
		bars, ok := cache[key]
		if !ok {
			bars, err = s.fetch(ctx, a.Symbol, d.InstrumentType, interval, now.Add(-back), now)
			if err != nil {
				s.Log.Warn("drawing alert price fetch failed", "symbol", a.Symbol, "err", err)
				continue
			}
			cache[key] = bars
		}
		hit := Evaluate(d, &a.State, bars, now.Unix())
		if hit != nil && d.Trigger == Once {
			a.Status = StatusTriggered
		}
		// Save before delivering: a slow channel must not cause a repeat.
		if err := s.Store.Save(ctx, a); err != nil {
			return err
		}
		if hit != nil {
			s.notify(ctx, a, *hit, now)
		}
	}
	return nil
}

func (s *Service) notify(ctx context.Context, a Alert, hit Hit, now time.Time) {
	n := a.Definition.Notify
	if n.WeekdaysOnly {
		loc, err := time.LoadLocation(n.Timezone)
		if err != nil {
			loc = time.UTC
		}
		if day := now.In(loc).Weekday(); day == time.Saturday || day == time.Sunday {
			return
		}
	}
	title := strings.TrimSpace(a.Definition.Name)
	if title == "" {
		title = a.Symbol + " alert"
	}
	title = strings.NewReplacer("\r", " ", "\n", " ").Replace(title)
	body := Message(a, hit, now)
	warn := func(channel string, err error) {
		if err != nil {
			s.Log.Warn("drawing alert delivery failed", "channel", channel, "alert", a.ID, "err", err)
		}
	}
	if n.Toast || n.Sound {
		warn("web", s.Store.AddEvent(ctx, a.UserID, Event{
			ID: uuid.New().String(), AlertID: a.ID, Title: title, Body: body,
			Toast: n.Toast, Sound: n.Sound, SoundName: n.SoundName, SoundRepeat: n.SoundRepeat,
			FiredAt: now.Unix(),
		}))
	}
	if n.App && s.Deliver != nil {
		warn("app", s.Deliver.PushApp(ctx, a.UserID, title, body))
	}
	if n.Webhook && s.Deliver != nil {
		warn("webhook", s.Deliver.PostText(ctx, n.WebhookURL, body))
	}
	if !n.Email && !n.PlainText {
		return
	}
	cfg, err := s.Users.GetSmtpSettings(ctx)
	if err != nil {
		warn("email", err)
		return
	}
	if n.Email {
		u, err := s.Users.GetUserByID(ctx, a.UserID)
		if err == nil {
			err = mailer.SendSMTPMail(cfg, []string{u.Email}, title, body)
		}
		warn("email", err)
	}
	if n.PlainText {
		warn("plain text", mailer.SendSMTPMail(cfg, []string{n.PlainEmail}, "Alert", body))
	}
}
