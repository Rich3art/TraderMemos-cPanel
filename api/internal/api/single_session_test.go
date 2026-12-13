package api_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tradermemos/api/internal/api"
)

func signIn(t *testing.T, s *api.Server, email string) (access, refresh string) {
	t.Helper()
	rec := httptest.NewRecorder()
	body := `{"email":"` + email + `","password":"` + testPassword + `"}`
	s.Echo.ServeHTTP(rec, jsonReq(http.MethodPost, "/api/v1/auth/login", body, ""))
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var out struct {
		Access  string `json:"access_token"`
		Refresh string `json:"refresh_token"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &out))
	return out.Access, out.Refresh
}

func call(s *api.Server, method, path, body, token string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	s.Echo.ServeHTTP(rec, jsonReq(method, path, body, token))
	return rec
}

// Only the newest sign-in works: the older device loses both of its tokens.
func TestNewSignInSignsOutOtherDevice(t *testing.T) {
	s := testServer(t)
	setup := registerAndLogin(t, s, "one@example.com")

	first, firstRefresh := signIn(t, s, "one@example.com")
	require.Equal(t, http.StatusOK, call(s, http.MethodGet, "/api/v1/me", "", first).Code)
	require.Equal(t, http.StatusUnauthorized, call(s, http.MethodGet, "/api/v1/me", "", setup).Code)

	second, secondRefresh := signIn(t, s, "one@example.com")
	require.Equal(t, http.StatusOK, call(s, http.MethodGet, "/api/v1/me", "", second).Code)
	require.Equal(t, http.StatusUnauthorized, call(s, http.MethodGet, "/api/v1/me", "", first).Code)

	old := call(s, http.MethodPost, "/api/v1/auth/refresh", `{"refresh_token":"`+firstRefresh+`"}`, "")
	require.Equal(t, http.StatusUnauthorized, old.Code)
	require.Contains(t, old.Body.String(), "session_replaced")

	current := call(s, http.MethodPost, "/api/v1/auth/refresh", `{"refresh_token":"`+secondRefresh+`"}`, "")
	require.Equal(t, http.StatusOK, current.Code)
	// Refreshing keeps the same session, so the current access token stays good.
	require.Equal(t, http.StatusOK, call(s, http.MethodGet, "/api/v1/me", "", second).Code)
}

func TestSignInOfAnotherUserDoesNotSignYouOut(t *testing.T) {
	s := testServer(t)
	registerAndLogin(t, s, "a@example.com")
	a, _ := signIn(t, s, "a@example.com")
	registerAndLogin(t, s, "b@example.com")
	require.Equal(t, http.StatusOK, call(s, http.MethodGet, "/api/v1/me", "", a).Code)
}
