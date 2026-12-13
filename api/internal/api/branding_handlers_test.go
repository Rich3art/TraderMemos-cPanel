package api_test

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"testing"

	"github.com/stretchr/testify/require"
)

var brandingPNG1x1 = []byte{
	0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a,
	0x00, 0x00, 0x00, 0x0d, 0x49, 0x48, 0x44, 0x52,
	0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
	0x08, 0x06, 0x00, 0x00, 0x00, 0x1f, 0x15, 0xc4,
	0x89, 0x00, 0x00, 0x00, 0x0a, 0x49, 0x44, 0x41,
	0x54, 0x78, 0x9c, 0x63, 0x00, 0x01, 0x00, 0x00,
	0x05, 0x00, 0x01, 0x0d, 0x0a, 0x2d, 0xb4, 0x00,
	0x00, 0x00, 0x00, 0x49, 0x45, 0x4e, 0x44, 0xae,
	0x42, 0x60, 0x82,
}

func TestAppBrandingPublicReadAndAdminUpdate(t *testing.T) {
	s := testServer(t)
	owner := registerAndLogin(t, s, "branding-owner@example.com")
	member := registerAndLogin(t, s, "branding-member@example.com")

	rec := do(s, http.MethodGet, "/api/v1/public/branding", "", "")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var out map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &out))
	require.Equal(t, "TraderMemos", out["app_name"])

	body := `{"app_name":"Tjournal"}`
	rec = do(s, http.MethodPut, "/api/v1/settings/branding", body, member)
	require.Equal(t, http.StatusForbidden, rec.Code, rec.Body.String())

	rec = do(s, http.MethodPut, "/api/v1/settings/branding", body, owner)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &out))
	require.Equal(t, "Tjournal", out["app_name"])
	require.Equal(t, "", out["favicon_url"])
	require.Equal(t, "", out["logo_url"])

	rec = do(s, http.MethodGet, "/api/v1/public/branding", "", "")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &out))
	require.Equal(t, "Tjournal", out["app_name"])
}

func TestAppBrandingUploadsLogoAndFavicon(t *testing.T) {
	s := testServer(t)
	owner := registerAndLogin(t, s, "branding-upload@example.com")
	member := registerAndLogin(t, s, "branding-upload-member@example.com")

	rec := httptest.NewRecorder()
	s.Echo.ServeHTTP(rec, brandingUploadReq(t, "/api/v1/settings/branding/logo", member, "logo.png", "image/png", brandingPNG1x1))
	require.Equal(t, http.StatusForbidden, rec.Code, rec.Body.String())

	rec = httptest.NewRecorder()
	s.Echo.ServeHTTP(rec, brandingUploadReq(t, "/api/v1/settings/branding/logo", owner, "logo.png", "image/png", brandingPNG1x1))
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var out map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &out))
	logoURL, _ := out["logo_url"].(string)
	require.Contains(t, logoURL, "/api/v1/public/branding/assets/logo-")

	rec = do(s, http.MethodGet, logoURL, "", "")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Equal(t, "image/png", rec.Header().Get("Content-Type"))

	rec = httptest.NewRecorder()
	s.Echo.ServeHTTP(rec, brandingUploadReq(t, "/api/v1/settings/branding/favicon", owner, "favicon.png", "image/png", brandingPNG1x1))
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &out))
	faviconURL, _ := out["favicon_url"].(string)
	require.Contains(t, faviconURL, "/api/v1/public/branding/assets/favicon-")
}

func TestAppBrandingRejectsNonImageUpload(t *testing.T) {
	s := testServer(t)
	owner := registerAndLogin(t, s, "branding-validation@example.com")

	rec := httptest.NewRecorder()
	s.Echo.ServeHTTP(rec, brandingUploadReq(t, "/api/v1/settings/branding/logo", owner, "logo.txt", "text/plain", []byte("alert(1)")))
	require.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())

	rec = do(s, http.MethodGet, "/api/v1/public/branding/assets/../../secret.png", "", "")
	require.Equal(t, http.StatusNotFound, rec.Code, rec.Body.String())
}

func brandingUploadReq(t *testing.T, path, token, filename, contentType string, data []byte) *http.Request {
	t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	h := textproto.MIMEHeader{}
	h.Set("Content-Disposition", `form-data; name="file"; filename="`+filename+`"`)
	h.Set("Content-Type", contentType)
	fw, err := w.CreatePart(h)
	require.NoError(t, err)
	_, _ = fw.Write(data)
	require.NoError(t, w.Close())
	r := httptest.NewRequest(http.MethodPost, path, &buf)
	r.Header.Set("Content-Type", w.FormDataContentType())
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	return r
}
