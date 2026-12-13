package api

import (
	"crypto/hmac"
	"crypto/sha512"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v5"
)

func TestVerifyPaystackWebhook(t *testing.T) {
	body := []byte(`{"event":"charge.success"}`)
	secret := "paystack-secret"

	ctx := paystackWebhookContext(body, secret)
	if !verifyPaystackWebhook(ctx, secret, body) {
		t.Fatal("valid Paystack webhook signature should pass")
	}

	if verifyPaystackWebhook(ctx, secret, []byte(`{"event":"charge.failed"}`)) {
		t.Fatal("tampered Paystack webhook body should fail")
	}

	if verifyPaystackWebhook(ctx, "", body) {
		t.Fatal("empty Paystack secret should fail")
	}
}

func TestPaystackRawSucceeded(t *testing.T) {
	success := map[string]any{"status": true, "data": map[string]any{"status": "success"}}
	if !paystackRawSucceeded(success) {
		t.Fatal("successful Paystack verification should pass")
	}

	webhookSuccess := map[string]any{"event": "charge.success", "data": map[string]any{"status": "success"}}
	if !paystackRawSucceeded(webhookSuccess) {
		t.Fatal("successful Paystack webhook should pass")
	}

	for _, raw := range []map[string]any{
		{"status": false, "data": map[string]any{"status": "success"}},
		{"status": true, "data": map[string]any{"status": "failed"}},
		{"data": map[string]any{"status": "abandoned"}},
	} {
		if paystackRawSucceeded(raw) {
			t.Fatalf("raw %#v should not be successful", raw)
		}
	}
}

func TestPaystackTransactionID(t *testing.T) {
	if got := paystackTransactionID(map[string]any{"data": map[string]any{"id": "txn_123"}}); got != "txn_123" {
		t.Fatalf("string id = %q, want txn_123", got)
	}
	if got := paystackTransactionID(map[string]any{"data": map[string]any{"id": float64(12345)}}); got != "12345" {
		t.Fatalf("numeric id = %q, want 12345", got)
	}
	if got := paystackTransactionID(map[string]any{"data": map[string]any{"reference": "ref_123"}}); got != "ref_123" {
		t.Fatalf("reference fallback = %q, want ref_123", got)
	}
}

func paystackWebhookContext(body []byte, secret string) *echo.Context {
	e := echo.New()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/public/webhooks/paystack", nil)
	req.Header.Set("x-paystack-signature", paystackSignature(secret, body))
	rec := httptest.NewRecorder()
	ctx := e.NewContext(req, rec)
	return ctx
}

func paystackSignature(secret string, body []byte) string {
	mac := hmac.New(sha512.New, []byte(secret))
	mac.Write(body)
	return hex.EncodeToString(mac.Sum(nil))
}
