package api_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestWhopGatewaySettingsDoNotExposeSecrets(t *testing.T) {
	s := testServer(t)
	owner := registerAndLogin(t, s, "whop-owner@example.com")

	rec := adminCall(t, s, http.MethodPut, "/settings/payment-gateways/whop", `{
		"enabled": true,
		"mode": "sandbox",
		"account_id": "biz_123",
		"api_key": "whop-api-key-value",
		"webhook_secret": "whop-webhook-secret"
	}`, owner)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

	var saved map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &saved))
	require.Equal(t, true, saved["api_key_set"])
	require.Equal(t, true, saved["webhook_secret_set"])
	require.NotContains(t, saved, "api_key")
	require.NotContains(t, saved, "webhook_secret")

	rec = adminCall(t, s, http.MethodGet, "/settings/payment-gateways/whop", "", owner)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var loaded map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &loaded))
	require.Equal(t, "biz_123", loaded["account_id"])
	require.Equal(t, true, loaded["api_key_set"])
	require.Equal(t, true, loaded["webhook_secret_set"])
	require.NotContains(t, loaded, "api_key")
	require.NotContains(t, loaded, "webhook_secret")

	rec = adminCall(t, s, http.MethodPut, "/settings/payment-gateways/whop", `{
		"enabled": true,
		"mode": "production",
		"account_id": "biz_123"
	}`, owner)
	require.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
}

func TestWhopGatewaySettingsCanClearSecrets(t *testing.T) {
	s := testServer(t)
	owner := registerAndLogin(t, s, "whop-clear@example.com")

	rec := adminCall(t, s, http.MethodPut, "/settings/payment-gateways/whop", `{
		"enabled": true,
		"mode": "live",
		"account_id": "biz_123",
		"api_key": "whop-api-key-value",
		"webhook_secret": "whop-webhook-secret"
	}`, owner)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

	rec = adminCall(t, s, http.MethodPut, "/settings/payment-gateways/whop", `{
		"enabled": false,
		"mode": "live",
		"account_id": "biz_123",
		"clear_api_key": true,
		"clear_webhook_secret": true
	}`, owner)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var out map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &out))
	require.Equal(t, false, out["api_key_set"])
	require.Equal(t, false, out["webhook_secret_set"])
	require.NotContains(t, out, "api_key")
	require.NotContains(t, out, "webhook_secret")
}
