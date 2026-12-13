package api_test

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/tradermemos/api/internal/api"
	"github.com/tradermemos/api/internal/auth"
	"github.com/tradermemos/api/internal/db"
	"github.com/tradermemos/api/internal/storage"
	"github.com/tradermemos/api/internal/store"
	"github.com/tradermemos/api/internal/trades"
)

func authFeatureTestServer(t *testing.T, configure func(*api.Deps)) (*api.Server, *sql.DB, store.Querier) {
	t.Helper()
	conn, err := db.Open(filepath.Join(t.TempDir(), "t.db"))
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, conn.Close()) })
	require.NoError(t, db.Migrate(conn))
	q := store.NewForDriver(conn, db.DriverSQLite)
	j := auth.NewJWT("test")
	deps := api.Deps{
		JWT:            j,
		Auth:           auth.NewService(q, j, true),
		DB:             conn,
		Driver:         db.DriverSQLite,
		Store:          q,
		Trades:         trades.NewService(q),
		Storage:        storage.NewLocalDisk(filepath.Join(t.TempDir(), "attach")),
		AttachMaxBytes: 10 << 20,
	}
	if configure != nil {
		configure(&deps)
	}
	return api.New(deps), conn, q
}

func TestUnverifiedEmailCannotLoginUntilTokenVerified(t *testing.T) {
	s, conn, q := authFeatureTestServer(t, nil)
	hash, err := auth.HashPassword(testPassword)
	require.NoError(t, err)
	u, err := q.CreateUser(t.Context(), store.CreateUserParams{
		ID:            "unverified-user",
		Email:         "verify-me@example.com",
		PasswordHash:  hash,
		IsAdmin:       0,
		EmailVerified: 0,
	})
	require.NoError(t, err)

	loginBody := `{"email":"verify-me@example.com","password":"` + testPassword + `"}`
	rec := do(s, http.MethodPost, "/api/v1/auth/login", loginBody, "")
	require.Equal(t, http.StatusForbidden, rec.Code, rec.Body.String())
	require.Contains(t, rec.Body.String(), "email_unverified")

	rawToken := "email-token-for-test"
	sum := sha256.Sum256([]byte(rawToken))
	_, err = conn.ExecContext(t.Context(), `
		INSERT INTO email_verification_tokens (id, user_id, token_hash, expires_at)
		VALUES (?, ?, ?, ?)
	`, "verify-token-1", u.ID, hex.EncodeToString(sum[:]), time.Now().Add(time.Hour))
	require.NoError(t, err)

	rec = do(s, http.MethodPost, "/api/v1/auth/email/verify", `{"token":"`+rawToken+`"}`, "")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

	rec = do(s, http.MethodPost, "/api/v1/auth/login", loginBody, "")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

	rec = do(s, http.MethodPost, "/api/v1/auth/email/verify", `{"token":"`+rawToken+`"}`, "")
	require.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
	require.Contains(t, rec.Body.String(), "invalid_token")
}

func TestRegisterWithoutSMTPAutoVerifiesEmail(t *testing.T) {
	s, _, q := authFeatureTestServer(t, nil)
	rec := do(s, http.MethodPost, "/api/v1/setup", `{"email":"owner@example.com","password":"`+testPassword+`"}`, "")
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())

	rec = do(s, http.MethodPost, "/api/v1/auth/register", `{"email":"new-user@example.com","password":"`+testPassword+`"}`, "")
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	require.Contains(t, rec.Body.String(), `"email_verification_required":false`)

	u, err := q.GetUserByEmail(t.Context(), "new-user@example.com")
	require.NoError(t, err)
	require.Equal(t, int64(1), u.EmailVerified)
}

func TestSetupStatusReportsGoogleLoginEnabled(t *testing.T) {
	s, _, _ := authFeatureTestServer(t, func(deps *api.Deps) {
		deps.GoogleOAuthClientID = "google-client-id"
		deps.GoogleOAuthClientSecret = "google-client-secret"
	})
	rec := do(s, http.MethodGet, "/api/v1/setup/status", "", "")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var out map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &out))
	require.Equal(t, true, out["google_login_enabled"])
}

func TestGoogleStartRequiresConfiguredCredentials(t *testing.T) {
	s, _, _ := authFeatureTestServer(t, nil)
	rec := do(s, http.MethodGet, "/api/v1/auth/google/start", "", "")
	require.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
	require.Contains(t, rec.Body.String(), "google_not_configured")
}

func TestGoogleStartRedirectUsesPublicBaseURLAndStateCookie(t *testing.T) {
	s, _, _ := authFeatureTestServer(t, func(deps *api.Deps) {
		deps.GoogleOAuthClientID = "google-client-id"
		deps.GoogleOAuthClientSecret = "google-client-secret"
		deps.PublicWebURL = "https://journal.example"
	})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/google/start", nil)
	rec := httptest.NewRecorder()
	s.Echo.ServeHTTP(rec, req)
	require.Equal(t, http.StatusFound, rec.Code, rec.Body.String())

	location := rec.Header().Get("Location")
	require.True(t, strings.HasPrefix(location, "https://accounts.google.com/o/oauth2/v2/auth?"), location)
	parsed, err := url.Parse(location)
	require.NoError(t, err)
	require.Equal(t, "google-client-id", parsed.Query().Get("client_id"))
	require.Equal(t, "https://journal.example/api/v1/auth/google/callback", parsed.Query().Get("redirect_uri"))
	require.NotEmpty(t, parsed.Query().Get("state"))

	cookies := rec.Result().Cookies()
	require.Len(t, cookies, 1)
	require.Equal(t, "tm_google_oauth_state", cookies[0].Name)
	require.Equal(t, parsed.Query().Get("state"), cookies[0].Value)
	require.True(t, cookies[0].HttpOnly)
	require.Equal(t, http.SameSiteLaxMode, cookies[0].SameSite)
}
