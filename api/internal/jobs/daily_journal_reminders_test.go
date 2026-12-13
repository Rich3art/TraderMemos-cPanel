package jobs

import (
	"testing"
	"time"

	"github.com/tradermemos/api/internal/store"
)

func TestDailyJournalReminderDueUsesUserTimezoneAndDedupes(t *testing.T) {
	loc, err := time.LoadLocation("Asia/Dubai")
	if err != nil {
		t.Fatal(err)
	}
	setting := store.DailyJournalReminderSetting{
		ReminderTime: "18:00",
		Timezone:     "Asia/Dubai",
	}

	due, dayKey := dailyJournalReminderDue(setting, time.Date(2026, 9, 20, 17, 59, 0, 0, loc), loc)
	if due {
		t.Fatal("reminder should not be due before the configured local time")
	}
	if dayKey != "2026-09-20" {
		t.Fatalf("dayKey = %q, want 2026-09-20", dayKey)
	}

	due, dayKey = dailyJournalReminderDue(setting, time.Date(2026, 9, 20, 18, 0, 0, 0, loc), loc)
	if !due {
		t.Fatal("reminder should be due at the configured local time")
	}
	if dayKey != "2026-09-20" {
		t.Fatalf("dayKey = %q, want 2026-09-20", dayKey)
	}

	setting.LastSentFor = "2026-09-20"
	due, _ = dailyJournalReminderDue(setting, time.Date(2026, 9, 20, 23, 0, 0, 0, loc), loc)
	if due {
		t.Fatal("reminder should not be due again for a day that was already sent")
	}
}

func TestDailyJournalReminderDueRejectsInvalidTimes(t *testing.T) {
	loc := time.UTC
	now := time.Date(2026, 9, 20, 20, 0, 0, 0, loc)
	for _, reminderTime := range []string{"", "6pm", "24:01", "18:00:00"} {
		setting := store.DailyJournalReminderSetting{ReminderTime: reminderTime}
		due, dayKey := dailyJournalReminderDue(setting, now, loc)
		if due {
			t.Fatalf("reminder time %q should not be due", reminderTime)
		}
		if dayKey != "2026-09-20" {
			t.Fatalf("dayKey for %q = %q, want 2026-09-20", reminderTime, dayKey)
		}
	}
}

func TestDailyJournalReminderTemplatePrefersSavedTemplate(t *testing.T) {
	tpl := dailyJournalReminderTemplate([]store.EmailTemplate{
		{Key: "other", Subject: "wrong", Body: "wrong"},
		{Key: "daily_journal_reminder", Subject: "Saved subject", Body: "Saved body"},
	})
	if tpl.Subject != "Saved subject" || tpl.Body != "Saved body" {
		t.Fatalf("template = %#v, want saved daily journal reminder template", tpl)
	}
}

func TestDailyJournalReminderTemplateFallback(t *testing.T) {
	tpl := dailyJournalReminderTemplate(nil)
	if tpl.Key != "daily_journal_reminder" || tpl.Subject == "" || tpl.Body == "" {
		t.Fatalf("fallback template = %#v", tpl)
	}
}
