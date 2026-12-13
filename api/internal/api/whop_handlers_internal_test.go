package api

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/labstack/echo/v5"
)

func TestVerifyWhopWebhook(t *testing.T) {
	body := []byte(`{"type":"payment.succeeded"}`)
	secret := "whop-webhook-secret"
	now := time.Now().Unix()

	ctx := whopWebhookContext(body, secret, "msg_123", now)
	if !verifyWhopWebhook(ctx, secret, body) {
		t.Fatal("valid Whop webhook signature should pass")
	}

	if verifyWhopWebhook(ctx, secret, []byte(`{"type":"payment.failed"}`)) {
		t.Fatal("tampered Whop webhook body should fail")
	}

	stale := whopWebhookContext(body, secret, "msg_123", time.Now().Add(-10*time.Minute).Unix())
	if verifyWhopWebhook(stale, secret, body) {
		t.Fatal("stale Whop webhook timestamp should fail")
	}

	missingSecret := whopWebhookContext(body, secret, "msg_123", now)
	if verifyWhopWebhook(missingSecret, "", body) {
		t.Fatal("empty Whop webhook secret should fail")
	}
}

func whopWebhookContext(body []byte, secret, id string, ts int64) *echo.Context {
	e := echo.New()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/public/webhooks/whop", nil)
	timestamp := strconv.FormatInt(ts, 10)
	req.Header.Set("webhook-id", id)
	req.Header.Set("webhook-timestamp", timestamp)
	req.Header.Set("webhook-signature", "v1,"+whopSignature(secret, id, timestamp, body))
	rec := httptest.NewRecorder()
	ctx := e.NewContext(req, rec)
	return ctx
}

func whopSignature(secret, id, timestamp string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(id + "." + timestamp + "." + string(body)))
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}
