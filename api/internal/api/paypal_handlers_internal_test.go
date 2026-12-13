package api

import "testing"

func TestPayPalRawLooksCompleted(t *testing.T) {
	for _, raw := range []any{
		map[string]any{"status": "COMPLETED"},
		map[string]any{"event_type": "PAYMENT.CAPTURE.COMPLETED"},
		map[string]any{"resource": map[string]any{"status": "completed"}},
	} {
		if !paypalRawLooksCompleted(raw) {
			t.Fatalf("raw %#v should be recognized as completed", raw)
		}
	}
	for _, raw := range []any{
		map[string]any{"status": "APPROVED"},
		map[string]any{"event_type": "PAYMENT.CAPTURE.DENIED"},
		map[string]any{"resource": map[string]any{"status": "pending"}},
	} {
		if paypalRawLooksCompleted(raw) {
			t.Fatalf("raw %#v should not be recognized as completed", raw)
		}
	}
}

func TestPayPalOrderIDFromResource(t *testing.T) {
	resource := map[string]any{
		"supplementary_data": map[string]any{
			"related_ids": map[string]any{
				"order_id": "ORDER-123",
			},
		},
	}
	if got := paypalOrderIDFromResource(resource); got != "ORDER-123" {
		t.Fatalf("order id = %q, want ORDER-123", got)
	}

	if got := paypalOrderIDFromResource(map[string]any{"id": "CAPTURE-123"}); got != "CAPTURE-123" {
		t.Fatalf("fallback id = %q, want CAPTURE-123", got)
	}

	if got := paypalOrderIDFromResource(map[string]any{"supplementary_data": "bad"}); got != "" {
		t.Fatalf("missing order id = %q, want empty", got)
	}
}
