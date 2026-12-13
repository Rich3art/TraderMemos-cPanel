package api_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPaystackGatewaySettingsDoNotExposeSecret(t *testing.T) {
	s := testServer(t)
	owner := registerAndLogin(t, s, "paystack-owner@example.com")

	rec := adminCall(t, s, http.MethodPut, "/settings/payment-gateways/paystack", `{
		"enabled": true,
		"public_key": "pk_test_123",
		"secret_key": "sk_test_secret"
	}`, owner)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

	var saved map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &saved))
	require.Equal(t, "pk_test_123", saved["public_key"])
	require.Equal(t, true, saved["secret_key_set"])
	require.NotContains(t, saved, "secret_key")

	rec = adminCall(t, s, http.MethodGet, "/settings/payment-gateways/paystack", "", owner)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var loaded map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &loaded))
	require.Equal(t, "pk_test_123", loaded["public_key"])
	require.Equal(t, true, loaded["secret_key_set"])
	require.NotContains(t, loaded, "secret_key")
}

func TestPaystackGatewaySettingsCanClearSecret(t *testing.T) {
	s := testServer(t)
	owner := registerAndLogin(t, s, "paystack-clear@example.com")

	rec := adminCall(t, s, http.MethodPut, "/settings/payment-gateways/paystack", `{
		"enabled": true,
		"public_key": "pk_live_123",
		"secret_key": "sk_live_secret"
	}`, owner)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

	rec = adminCall(t, s, http.MethodPut, "/settings/payment-gateways/paystack", `{
		"enabled": false,
		"public_key": "pk_live_123",
		"clear_secret_key": true
	}`, owner)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var out map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &out))
	require.Equal(t, false, out["secret_key_set"])
	require.NotContains(t, out, "secret_key")
}
