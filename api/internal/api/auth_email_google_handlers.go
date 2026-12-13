package api

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
	"uuid"

	"github.com/labstack/echo/v5"
	"github.com/tradermemos/api/internal/auth"
	"github.com/tradermemos/api/internal/mailer"
	"github.com/tradermemos/api/internal/store"
)

type emailVerifyReq struct {
	Token string `json:"token"`
}

func (s *Server) handleVerifyEmail(c *echo.Context) error {
	var in emailVerifyReq
	if err := c.Bind(&in); err != nil || strings.TrimSpace(in.Token) == "" {
		return Fail(http.StatusBadRequest, "bad_request", "token is required", nil)
	}
	hash := hashAuthToken(in.Token)
	var tokenID, userID string
	var expiresAt time.Time
	var usedAt sql.NullTime
	err := s.deps.DB.QueryRowContext(c.Request().Context(), s.contentSQL(`
		SELECT id, user_id, expires_at, used_at
		FROM email_verification_tokens
		WHERE token_hash = ?
	`), hash).Scan(&tokenID, &userID, &expiresAt, &usedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Fail(http.StatusBadRequest, "invalid_token", "verification link is invalid or expired", nil)
	}
	if err != nil {
		return Fail(http.StatusInternalServerError, "internal", "could not verify email", nil)
	}
	if usedAt.Valid || time.Now().After(expiresAt) {
		return Fail(http.StatusBadRequest, "invalid_token", "verification link is invalid or expired", nil)
	}
	if _, err := s.deps.Store.MarkUserEmailVerified(c.Request().Context(), userID); err != nil {
		return Fail(http.StatusInternalServerError, "internal", "could not verify email", nil)
	}
	_, _ = s.deps.DB.ExecContext(c.Request().Context(), s.contentSQL(`
		UPDATE email_verification_tokens SET used_at = CURRENT_TIMESTAMP WHERE id = ?
	`), tokenID)
	return c.JSON(http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleResendEmailVerification(c *echo.Context) error {
	var in struct {
		Email string `json:"email"`
	}
	if err := c.Bind(&in); err != nil || strings.TrimSpace(in.Email) == "" {
		return Fail(http.StatusBadRequest, "bad_request", "email is required", nil)
	}
	u, err := s.deps.Store.GetUserByEmail(c.Request().Context(), strings.TrimSpace(in.Email))
	if err != nil {
		return c.JSON(http.StatusOK, map[string]any{"ok": true})
	}
	if u.EmailVerified == 1 {
		return c.JSON(http.StatusOK, map[string]any{"ok": true, "already_verified": true})
	}
	sent, err := s.sendEmailVerification(c, u)
	if err != nil {
		return Fail(http.StatusBadGateway, "email_failed", "could not send verification email", nil)
	}
	return c.JSON(http.StatusOK, map[string]any{"ok": true, "verification_email_sent": sent})
}

func (s *Server) sendEmailVerification(c *echo.Context, u store.User) (bool, error) {
	smtpCfg, err := s.deps.Store.GetSmtpSettings(c.Request().Context())
	if errors.Is(err, sql.ErrNoRows) || smtpCfg.Enabled != 1 {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	raw, err := randomURLToken(32)
	if err != nil {
		return false, err
	}
	_, err = s.deps.DB.ExecContext(c.Request().Context(), s.contentSQL(`
		INSERT INTO email_verification_tokens (id, user_id, token_hash, expires_at)
		VALUES (?, ?, ?, ?)
	`), uuid.New().String(), u.ID, hashAuthToken(raw), time.Now().Add(24*time.Hour))
	if err != nil {
		return false, err
	}
	tpl := store.EmailTemplate{
		Subject: "Verify your TraderMemo email",
		Body:    "Hi {{user_name}},\n\nVerify your email address here:\n{{verification_link}}",
	}
	if rows, err := s.deps.Store.ListEmailTemplates(c.Request().Context()); err == nil {
		for _, row := range rows {
			if row.Key == "email_verification" {
				tpl = row
				break
			}
		}
	}
	link := strings.TrimRight(publicBaseURL(c, s), "/") + "/login?verify_email=" + url.QueryEscape(raw)
	vars := map[string]string{
		"user_name":         userNameFromEmail(u.Email),
		"email":             u.Email,
		"site_name":         "TraderMemo",
		"verification_link": link,
	}
	return true, mailer.SendSMTPMail(smtpCfg, []string{u.Email}, mailer.RenderTemplate(tpl.Subject, vars), mailer.RenderTemplate(tpl.Body, vars))
}

func (s *Server) handleGoogleStart(c *echo.Context) error {
	if !s.googleOAuthConfigured() {
		return Fail(http.StatusBadRequest, "google_not_configured", "Google login is not configured", nil)
	}
	state, err := randomURLToken(24)
	if err != nil {
		return Fail(http.StatusInternalServerError, "internal", "could not start Google login", nil)
	}
	c.SetCookie(&http.Cookie{
		Name:     "tm_google_oauth_state",
		Value:    state,
		Path:     "/api/v1/auth/google",
		MaxAge:   600,
		HttpOnly: true,
		Secure:   requestIsHTTPS(c),
		SameSite: http.SameSiteLaxMode,
	})
	redirectURL := s.googleRedirectURL(c)
	u := url.URL{Scheme: "https", Host: "accounts.google.com", Path: "/o/oauth2/v2/auth"}
	q := u.Query()
	q.Set("client_id", s.deps.GoogleOAuthClientID)
	q.Set("redirect_uri", redirectURL)
	q.Set("response_type", "code")
	q.Set("scope", "openid email profile")
	q.Set("state", state)
	u.RawQuery = q.Encode()
	return c.Redirect(http.StatusFound, u.String())
}

func (s *Server) googleOAuthConfigured() bool {
	return s.deps.GoogleOAuthClientID != "" && s.deps.GoogleOAuthClientSecret != ""
}

func (s *Server) handleGoogleCallback(c *echo.Context) error {
	stateCookie, err := c.Cookie("tm_google_oauth_state")
	if err != nil || stateCookie.Value == "" || stateCookie.Value != c.QueryParam("state") {
		return Fail(http.StatusBadRequest, "bad_request", "invalid Google login state", nil)
	}
	code := strings.TrimSpace(c.QueryParam("code"))
	if code == "" {
		return Fail(http.StatusBadRequest, "bad_request", "missing Google authorization code", nil)
	}
	profile, err := s.exchangeGoogleCode(c, code)
	if err != nil {
		return Fail(http.StatusBadGateway, "google_unavailable", "could not verify Google login", nil)
	}
	if profile.Sub == "" || profile.Email == "" || !profile.EmailVerified {
		return Fail(http.StatusUnauthorized, "unauthorized", "Google account email is not verified", nil)
	}
	u, err := s.userForGoogleProfile(c, profile)
	if err != nil {
		return err
	}
	toks, err := s.deps.Auth.MintForUser(c.Request().Context(), u)
	if err != nil {
		return Fail(http.StatusInternalServerError, "internal", "could not sign in", nil)
	}
	redirect := strings.TrimRight(publicBaseURL(c, s), "/") + "/login#access_token=" + url.QueryEscape(toks.Access) + "&refresh_token=" + url.QueryEscape(toks.Refresh)
	return c.Redirect(http.StatusFound, redirect)
}

type googleProfile struct {
	Sub           string `json:"sub"`
	Email         string `json:"email"`
	EmailVerified bool   `json:"email_verified"`
}

func (s *Server) exchangeGoogleCode(c *echo.Context, code string) (googleProfile, error) {
	values := url.Values{}
	values.Set("client_id", s.deps.GoogleOAuthClientID)
	values.Set("client_secret", s.deps.GoogleOAuthClientSecret)
	values.Set("code", code)
	values.Set("grant_type", "authorization_code")
	values.Set("redirect_uri", s.googleRedirectURL(c))
	req, err := http.NewRequestWithContext(c.Request().Context(), http.MethodPost, "https://oauth2.googleapis.com/token", strings.NewReader(values.Encode()))
	if err != nil {
		return googleProfile{}, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return googleProfile{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return googleProfile{}, fmt.Errorf("google token status %d", resp.StatusCode)
	}
	var tokenResp struct {
		IDToken string `json:"id_token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return googleProfile{}, err
	}
	return s.verifyGoogleIDToken(c, tokenResp.IDToken)
}

func (s *Server) verifyGoogleIDToken(c *echo.Context, idToken string) (googleProfile, error) {
	if strings.TrimSpace(idToken) == "" {
		return googleProfile{}, errors.New("missing id token")
	}
	u := url.URL{Scheme: "https", Host: "oauth2.googleapis.com", Path: "/tokeninfo"}
	q := u.Query()
	q.Set("id_token", idToken)
	u.RawQuery = q.Encode()
	req, err := http.NewRequestWithContext(c.Request().Context(), http.MethodGet, u.String(), nil)
	if err != nil {
		return googleProfile{}, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return googleProfile{}, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return googleProfile{}, fmt.Errorf("google tokeninfo status %d", resp.StatusCode)
	}
	var raw struct {
		Aud           string `json:"aud"`
		Sub           string `json:"sub"`
		Email         string `json:"email"`
		EmailVerified string `json:"email_verified"`
	}
	if err := json.Unmarshal(body, &raw); err != nil {
		return googleProfile{}, err
	}
	if raw.Aud != s.deps.GoogleOAuthClientID {
		return googleProfile{}, errors.New("google id token audience mismatch")
	}
	return googleProfile{
		Sub:           raw.Sub,
		Email:         raw.Email,
		EmailVerified: raw.EmailVerified == "true" || raw.EmailVerified == "1",
	}, nil
}

func (s *Server) userForGoogleProfile(c *echo.Context, profile googleProfile) (store.User, error) {
	if u, err := s.deps.Store.GetUserByGoogleSub(c.Request().Context(), profile.Sub); err == nil {
		return u, nil
	}
	if u, err := s.deps.Store.GetUserByEmail(c.Request().Context(), profile.Email); err == nil {
		return s.deps.Store.LinkUserGoogleSub(c.Request().Context(), store.LinkUserGoogleSubParams{ID: u.ID, GoogleSub: profile.Sub})
	}
	pw, err := randomURLToken(32)
	if err != nil {
		return store.User{}, Fail(http.StatusInternalServerError, "internal", "could not create user", nil)
	}
	hash, err := auth.HashPassword(pw)
	if err != nil {
		return store.User{}, Fail(http.StatusInternalServerError, "internal", "could not create user", nil)
	}
	u, err := s.deps.Store.CreateUser(c.Request().Context(), store.CreateUserParams{
		ID:            uuid.New().String(),
		Email:         profile.Email,
		PasswordHash:  hash,
		IsAdmin:       0,
		EmailVerified: 1,
	})
	if err != nil {
		return store.User{}, Fail(http.StatusConflict, "conflict", "could not create user", nil)
	}
	if err := store.SeedDefaultSetups(c.Request().Context(), s.deps.Store, u.ID); err != nil {
		return store.User{}, Fail(http.StatusInternalServerError, "internal", "could not create user defaults", nil)
	}
	return s.deps.Store.LinkUserGoogleSub(c.Request().Context(), store.LinkUserGoogleSubParams{ID: u.ID, GoogleSub: profile.Sub})
}

func (s *Server) googleRedirectURL(c *echo.Context) string {
	if s.deps.GoogleOAuthRedirectURL != "" {
		return s.deps.GoogleOAuthRedirectURL
	}
	return strings.TrimRight(publicBaseURL(c, s), "/") + "/api/v1/auth/google/callback"
}

func publicBaseURL(c *echo.Context, s *Server) string {
	if s.deps.PublicWebURL != "" {
		return s.deps.PublicWebURL
	}
	scheme := "https"
	if c.Scheme() != "" {
		scheme = c.Scheme()
	}
	return scheme + "://" + c.Request().Host
}

func requestIsHTTPS(c *echo.Context) bool {
	return c.Scheme() == "https" || strings.EqualFold(c.Request().Header.Get("X-Forwarded-Proto"), "https")
}

func randomURLToken(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func hashAuthToken(token string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(token)))
	return hex.EncodeToString(sum[:])
}

func userNameFromEmail(email string) string {
	name, _, ok := strings.Cut(email, "@")
	if !ok || strings.TrimSpace(name) == "" {
		return "Trader"
	}
	return name
}
