package api_test

import (
	"encoding/json"
	"net/http"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tradermemos/api/internal/api"
	"github.com/tradermemos/api/internal/auth"
	"github.com/tradermemos/api/internal/db"
	"github.com/tradermemos/api/internal/secrets"
	"github.com/tradermemos/api/internal/storage"
	"github.com/tradermemos/api/internal/store"
	"github.com/tradermemos/api/internal/trades"
)

func emailSettingsTestServer(t *testing.T) (*api.Server, store.Querier) {
	t.Helper()
	conn, err := db.Open(filepath.Join(t.TempDir(), "t.db"))
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, conn.Close()) })
	require.NoError(t, db.Migrate(conn))
	q := store.NewForDriver(conn, "sqlite")
	j := auth.NewJWT("test")
	return api.New(api.Deps{
		JWT: j, Auth: auth.NewService(q, j, true), DB: conn, Driver: db.DriverSQLite, Store: q, Trades: trades.NewService(q),
		Storage: storage.NewLocalDisk(filepath.Join(t.TempDir(), "attach")), AttachMaxBytes: 10 << 20,
	}), q
}

func TestSMTPSettingsEncryptPasswordAndMaskResponse(t *testing.T) {
	t.Setenv("TM_SECRET_KEY", "test-secret-key-at-least-32-bytes-long")
	s, q := emailSettingsTestServer(t)
	tok := registerAndLogin(t, s, "smtp-owner@example.com")

	body := `{"enabled":true,"host":"smtp.example.com","port":587,"encryption":"starttls","username":"mailer","password":"super-secret-password","from_email":"journal@example.com","from_name":"TraderMemo"}`
	rec := do(s, http.MethodPut, "/api/v1/settings/email", body, tok)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.NotContains(t, rec.Body.String(), "super-secret-password")

	row, err := q.GetSmtpSettings(t.Context())
	require.NoError(t, err)
	require.NotEqual(t, "super-secret-password", row.Password)
	require.True(t, secrets.IsEncrypted(row.Password))
	decrypted, err := secrets.Decrypt(row.Password)
	require.NoError(t, err)
	require.Equal(t, "super-secret-password", decrypted)

	rec = do(s, http.MethodGet, "/api/v1/settings/email", "", tok)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.NotContains(t, rec.Body.String(), "super-secret-password")
	var out map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &out))
	require.Equal(t, true, out["password_set"])
	require.NotEmpty(t, out["password_hint"])
}

func TestSMTPSettingsRequireServerSecretForNewPassword(t *testing.T) {
	t.Setenv("TM_SECRET_KEY", "")
	t.Setenv("TM_JWT_SECRET", "")
	s, _ := emailSettingsTestServer(t)
	tok := registerAndLogin(t, s, "smtp-secret@example.com")

	body := `{"enabled":false,"host":"smtp.example.com","port":587,"encryption":"starttls","username":"mailer","password":"super-secret-password","from_email":"journal@example.com"}`
	rec := do(s, http.MethodPut, "/api/v1/settings/email", body, tok)
	require.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
	require.Contains(t, rec.Body.String(), "TM_SECRET_KEY")
}

func TestEmailTemplateValidation(t *testing.T) {
	s, _ := emailSettingsTestServer(t)
	tok := registerAndLogin(t, s, "smtp-template@example.com")

	rec := do(s, http.MethodGet, "/api/v1/settings/email/templates", "", tok)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var templates []map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &templates))
	require.NotEmpty(t, templates)

	rec = do(s, http.MethodPut, "/api/v1/settings/email/templates/not_allowed", `{"name":"Bad","subject":"Bad","body":"Bad"}`, tok)
	require.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
}

func TestSMTPSettingsLegacyPlaintextPasswordStillLoads(t *testing.T) {
	s, q := emailSettingsTestServer(t)
	tok := registerAndLogin(t, s, "smtp-legacy@example.com")
	_, err := q.UpsertSmtpSettings(t.Context(), store.UpsertSmtpSettingsParams{
		Enabled: 1, Host: "smtp.example.com", Port: 587, Encryption: "starttls",
		Username: "mailer", Password: "legacy-password", FromEmail: "journal@example.com",
	})
	require.NoError(t, err)

	rec := do(s, http.MethodGet, "/api/v1/settings/email", "", tok)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.NotContains(t, rec.Body.String(), "legacy-password")
	var out map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &out))
	require.Equal(t, true, out["password_set"])

	_, err = q.GetSmtpSettings(t.Context())
	require.NoError(t, err)
}
