package api_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPayPalGatewaySettingsDoNotExposeSecrets(t *testing.T) {
	s := testServer(t)
	owner := registerAndLogin(t, s, "paypal-owner@example.com")

	rec := adminCall(t, s, http.MethodPut, "/settings/payment-gateways/paypal", `{
		"enabled": true,
		"mode": "sandbox",
		"client_id": "paypal-client-id",
		"client_secret": "paypal-secret-value",
		"webhook_id": "paypal-webhook-id"
	}`, owner)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

	var saved map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &saved))
	require.Equal(t, true, saved["client_secret_set"])
	require.Equal(t, true, saved["webhook_id_set"])
	require.NotContains(t, saved, "client_secret")
	require.NotContains(t, saved, "webhook_id")
	require.Contains(t, saved["client_secret_hint"], "pay")
	require.Contains(t, saved["webhook_id_hint"], "pay")

	rec = adminCall(t, s, http.MethodGet, "/settings/payment-gateways/paypal", "", owner)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var loaded map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &loaded))
	require.Equal(t, "paypal-client-id", loaded["client_id"])
	require.Equal(t, true, loaded["client_secret_set"])
	require.Equal(t, true, loaded["webhook_id_set"])
	require.NotContains(t, loaded, "client_secret")
	require.NotContains(t, loaded, "webhook_id")

	rec = adminCall(t, s, http.MethodPut, "/settings/payment-gateways/paypal", `{
		"enabled": true,
		"mode": "production",
		"client_id": "paypal-client-id"
	}`, owner)
	require.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
}

func TestPayPalGatewaySettingsCanClearSecrets(t *testing.T) {
	s := testServer(t)
	owner := registerAndLogin(t, s, "paypal-clear@example.com")

	rec := adminCall(t, s, http.MethodPut, "/settings/payment-gateways/paypal", `{
		"enabled": true,
		"mode": "live",
		"client_id": "paypal-client-id",
		"client_secret": "paypal-secret-value",
		"webhook_id": "paypal-webhook-id"
	}`, owner)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

	rec = adminCall(t, s, http.MethodPut, "/settings/payment-gateways/paypal", `{
		"enabled": false,
		"mode": "live",
		"client_id": "paypal-client-id",
		"clear_client_secret": true,
		"clear_webhook_id": true
	}`, owner)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var out map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &out))
	require.Equal(t, false, out["client_secret_set"])
	require.Equal(t, false, out["webhook_id_set"])
	require.NotContains(t, out, "client_secret")
	require.NotContains(t, out, "webhook_id")
}
