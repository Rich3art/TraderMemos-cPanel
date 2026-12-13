package api

import (
	"bytes"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"uuid"

	"github.com/labstack/echo/v5"
)

const (
	defaultAppName       = "TraderMemos"
	maxBrandingNameLen   = 80
	brandingSingleRowID  = 1
	maxBrandingImageSize = 2 << 20
)

type appBrandingDTO struct {
	AppName    string    `json:"app_name"`
	LogoURL    string    `json:"logo_url"`
	FaviconURL string    `json:"favicon_url"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type appBrandingBody struct {
	AppName string `json:"app_name"`
}

func (s *Server) publicBrandingRoutes(g *echo.Group) {
	g.GET("/branding", s.handleGetPublicBranding)
	g.GET("/branding/assets/:file", s.handleGetBrandingAsset)
}

func (s *Server) appBrandingRoutes(g *echo.Group) {
	admin := g.Group("/settings/branding", s.requireAdmin)
	admin.GET("", s.handleGetAppBranding)
	admin.PUT("", s.handlePutAppBranding)
	admin.POST("/logo", s.handleUploadBrandingLogo)
	admin.POST("/favicon", s.handleUploadBrandingFavicon)
}

func defaultAppBranding() appBrandingDTO {
	return appBrandingDTO{AppName: defaultAppName, UpdatedAt: time.Time{}}
}

func (s *Server) getAppBranding(c *echo.Context) (appBrandingDTO, error) {
	if s.deps.DB == nil {
		return defaultAppBranding(), nil
	}
	var out appBrandingDTO
	err := s.deps.DB.QueryRowContext(c.Request().Context(), s.contentSQL(`
SELECT app_name, COALESCE(logo_url, ''), favicon_url, updated_at
FROM app_branding
WHERE id = ?
`), brandingSingleRowID).Scan(&out.AppName, &out.LogoURL, &out.FaviconURL, &out.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return defaultAppBranding(), nil
	}
	if err != nil {
		return appBrandingDTO{}, err
	}
	if strings.TrimSpace(out.AppName) == "" {
		out.AppName = defaultAppName
	}
	return out, nil
}

func (s *Server) handleGetPublicBranding(c *echo.Context) error {
	out, err := s.getAppBranding(c)
	if err != nil {
		return Fail(http.StatusInternalServerError, "internal", "could not load app branding", nil)
	}
	return c.JSON(http.StatusOK, out)
}

func (s *Server) handleGetAppBranding(c *echo.Context) error {
	return s.handleGetPublicBranding(c)
}

func (s *Server) handlePutAppBranding(c *echo.Context) error {
	if s.deps.DB == nil {
		return contentDBUnavailable()
	}
	var in appBrandingBody
	if err := c.Bind(&in); err != nil {
		return Fail(http.StatusBadRequest, "bad_request", "invalid body", nil)
	}
	body, err := normalizeAppBranding(in)
	if err != nil {
		return Fail(http.StatusBadRequest, "bad_request", err.Error(), nil)
	}
	row := s.deps.DB.QueryRowContext(c.Request().Context(), s.contentSQL(`
INSERT INTO app_branding (id, app_name, favicon_url, updated_at)
VALUES (?, ?, COALESCE((SELECT favicon_url FROM app_branding WHERE id = ?), ''), CURRENT_TIMESTAMP)
ON CONFLICT (id) DO UPDATE SET
  app_name = excluded.app_name,
  updated_at = CURRENT_TIMESTAMP
RETURNING app_name, COALESCE(logo_url, ''), favicon_url, updated_at
`), brandingSingleRowID, body.AppName, brandingSingleRowID)
	var out appBrandingDTO
	if err := row.Scan(&out.AppName, &out.LogoURL, &out.FaviconURL, &out.UpdatedAt); err != nil {
		return Fail(http.StatusInternalServerError, "internal", "could not save app branding", nil)
	}
	return c.JSON(http.StatusOK, out)
}

func normalizeAppBranding(in appBrandingBody) (appBrandingBody, error) {
	appName := strings.TrimSpace(in.AppName)
	if appName == "" {
		appName = defaultAppName
	}
	if len(appName) > maxBrandingNameLen {
		return appBrandingBody{}, errors.New("app_name is too long")
	}
	return appBrandingBody{AppName: appName}, nil
}

func (s *Server) handleUploadBrandingLogo(c *echo.Context) error {
	return s.handleUploadBrandingImage(c, "logo")
}

func (s *Server) handleUploadBrandingFavicon(c *echo.Context) error {
	return s.handleUploadBrandingImage(c, "favicon")
}

func (s *Server) handleUploadBrandingImage(c *echo.Context, kind string) error {
	if s.deps.DB == nil {
		return contentDBUnavailable()
	}
	fh, err := c.FormFile("file")
	if err != nil {
		return Fail(http.StatusBadRequest, "bad_request", "file is required", nil)
	}
	if fh.Size <= 0 {
		return Fail(http.StatusBadRequest, "bad_request", "file is empty", nil)
	}
	if fh.Size > maxBrandingImageSize {
		return Fail(http.StatusRequestEntityTooLarge, "too_large", "branding image must be 2 MB or smaller", nil)
	}
	src, err := fh.Open()
	if err != nil {
		return Fail(http.StatusBadRequest, "bad_request", "could not read file", nil)
	}
	defer src.Close()

	ct, ext, body, err := sniffBrandingImage(src, fh.Filename, fh.Header.Get("Content-Type"), kind)
	if err != nil {
		return Fail(http.StatusBadRequest, "bad_request", err.Error(), nil)
	}

	id := uuid.New().String()
	name := fmt.Sprintf("%s-%s%s", kind, id, ext)
	key := "branding/" + name
	if err := s.deps.Storage.Put(key, body); err != nil {
		return Fail(http.StatusInternalServerError, "internal", "could not store branding image", nil)
	}
	assetURL := "/api/v1/public/branding/assets/" + name
	column := "logo_url"
	if kind == "favicon" {
		column = "favicon_url"
	}

	row := s.deps.DB.QueryRowContext(c.Request().Context(), s.contentSQL(fmt.Sprintf(`
INSERT INTO app_branding (id, app_name, %s, updated_at)
VALUES (?, ?, ?, CURRENT_TIMESTAMP)
ON CONFLICT (id) DO UPDATE SET
  %s = excluded.%s,
  updated_at = CURRENT_TIMESTAMP
RETURNING app_name, COALESCE(logo_url, ''), favicon_url, updated_at
`, column, column, column)), brandingSingleRowID, defaultAppName, assetURL)
	var out appBrandingDTO
	if err := row.Scan(&out.AppName, &out.LogoURL, &out.FaviconURL, &out.UpdatedAt); err != nil {
		_ = s.deps.Storage.Delete(key)
		return Fail(http.StatusInternalServerError, "internal", "could not save branding image", nil)
	}
	c.Response().Header().Set("X-Content-Type-Options", "nosniff")
	_ = ct
	return c.JSON(http.StatusOK, out)
}

func sniffBrandingImage(r io.Reader, filename, declared, kind string) (contentType, ext string, body io.Reader, err error) {
	limited := io.LimitReader(r, maxBrandingImageSize+1)
	data, err := io.ReadAll(limited)
	if err != nil {
		return "", "", nil, err
	}
	if len(data) == 0 {
		return "", "", nil, errors.New("file is empty")
	}
	if len(data) > maxBrandingImageSize {
		return "", "", nil, errors.New("branding image must be 2 MB or smaller")
	}
	detected := http.DetectContentType(data)
	declared = strings.TrimSpace(strings.ToLower(declared))
	fileExt := strings.ToLower(filepath.Ext(filename))
	switch detected {
	case "image/png":
		return detected, ".png", bytes.NewReader(data), nil
	case "image/jpeg":
		return detected, ".jpg", bytes.NewReader(data), nil
	case "image/webp":
		return detected, ".webp", bytes.NewReader(data), nil
	}
	if kind == "favicon" && fileExt == ".ico" && (declared == "image/x-icon" || declared == "image/vnd.microsoft.icon" || declared == "application/octet-stream") {
		return "image/x-icon", ".ico", bytes.NewReader(data), nil
	}
	return "", "", nil, errors.New("only png, jpeg and webp images are allowed; favicon also allows ico")
}

var brandingAssetNameRE = regexp.MustCompile(`^(logo|favicon)-[a-f0-9-]{36}\.(png|jpg|webp|ico)$`)

func (s *Server) handleGetBrandingAsset(c *echo.Context) error {
	name := c.Param("file")
	if !brandingAssetNameRE.MatchString(name) {
		return Fail(http.StatusNotFound, "not_found", "branding asset not found", nil)
	}
	r, err := s.deps.Storage.Get("branding/" + name)
	if err != nil {
		return Fail(http.StatusNotFound, "not_found", "branding asset not found", nil)
	}
	defer r.Close()
	ct := "application/octet-stream"
	switch strings.ToLower(filepath.Ext(name)) {
	case ".png":
		ct = "image/png"
	case ".jpg":
		ct = "image/jpeg"
	case ".webp":
		ct = "image/webp"
	case ".ico":
		ct = "image/x-icon"
	}
	c.Response().Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	c.Response().Header().Set("X-Content-Type-Options", "nosniff")
	return c.Stream(http.StatusOK, ct, r)
}
