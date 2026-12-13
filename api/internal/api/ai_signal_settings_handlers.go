package api

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strings"

	"github.com/labstack/echo/v5"
	"github.com/tradermemos/api/internal/ocr"
)

const defaultAISignalPrompt = `You generate structured pre-trade AI signals for a trading journal. Use only the context supplied by the user and application. Return a practical candidate with direction, timeframe, entry, stop loss, take profit, risk-to-reward, confidence, reasoning, invalidation, and market/news/economic-event risks. Avoid certainty, label uncertainty clearly, and do not provide financial advice.`

type aiSignalSettingsDTO struct {
	Enabled       bool   `json:"enabled"`
	BaseURL       string `json:"base_url"`
	Model         string `json:"model"`
	CustomPrompt  string `json:"custom_prompt"`
	DefaultPrompt string `json:"default_prompt"`
	APIKeySet     bool   `json:"api_key_set"`
	APIKeyHint    string `json:"api_key_hint,omitempty"`
}

type aiSignalSettingsPutDTO struct {
	Enabled      bool    `json:"enabled"`
	BaseURL      string  `json:"base_url"`
	Model        string  `json:"model"`
	CustomPrompt string  `json:"custom_prompt"`
	APIKey       *string `json:"api_key"`
}

type aiSignalTestRequestDTO struct {
	BaseURL string  `json:"base_url"`
	Model   string  `json:"model"`
	APIKey  *string `json:"api_key"`
}

type aiSignalModelsRequestDTO struct {
	BaseURL string  `json:"base_url"`
	APIKey  *string `json:"api_key"`
}

func (s *Server) handleGetAISignalSettings(c *echo.Context) error {
	cfg := s.effectiveAISignalConfig(c.Request().Context())
	return c.JSON(http.StatusOK, toAISignalSettingsDTO(cfg))
}

func (s *Server) handlePutAISignalSettings(c *echo.Context) error {
	var in aiSignalSettingsPutDTO
	if err := c.Bind(&in); err != nil {
		return Fail(http.StatusBadRequest, "bad_request", "invalid body", nil)
	}
	in.BaseURL = strings.TrimSpace(in.BaseURL)
	in.Model = strings.TrimSpace(in.Model)
	in.CustomPrompt = strings.TrimSpace(in.CustomPrompt)
	if in.BaseURL == "" {
		return Fail(http.StatusBadRequest, "bad_request", "base_url is required", nil)
	}
	if !strings.HasPrefix(in.BaseURL, "http://") && !strings.HasPrefix(in.BaseURL, "https://") {
		return Fail(http.StatusBadRequest, "bad_request", "base_url must be http(s)", nil)
	}
	if in.Model == "" {
		in.Model = "gpt-4o-mini"
	}

	existingKey := strings.TrimSpace(s.deps.CoachDefaults.APIKey)
	if row, err := s.readAISignalSettings(c.Request().Context()); err == nil && strings.TrimSpace(row.APIKey) != "" {
		existingKey = row.APIKey
	} else if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return Fail(http.StatusInternalServerError, "internal", "could not load AI signal settings", nil)
	}
	apiKey := existingKey
	if in.APIKey != nil {
		if trimmed := strings.TrimSpace(*in.APIKey); trimmed != "" {
			apiKey = trimmed
		}
	}

	enabled := int64(0)
	if in.Enabled {
		enabled = 1
	}
	_, err := s.deps.DB.ExecContext(c.Request().Context(), s.contentSQL(`
		INSERT INTO ai_signal_settings (id, enabled, base_url, api_key, model, custom_prompt, updated_at)
		VALUES (1, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP)
		ON CONFLICT(id) DO UPDATE SET
			enabled = excluded.enabled,
			base_url = excluded.base_url,
			api_key = excluded.api_key,
			model = excluded.model,
			custom_prompt = excluded.custom_prompt,
			updated_at = CURRENT_TIMESTAMP
	`), enabled, in.BaseURL, apiKey, in.Model, in.CustomPrompt)
	if err != nil {
		return Fail(http.StatusInternalServerError, "internal", "could not save AI signal settings", nil)
	}
	return c.JSON(http.StatusOK, toAISignalSettingsDTO(s.effectiveAISignalConfig(c.Request().Context())))
}

func (s *Server) handleTestAISignalSettings(c *echo.Context) error {
	var in aiSignalTestRequestDTO
	_ = c.Bind(&in)
	cfg, err := s.aiSignalConfigWithOverrides(c.Request().Context(), in.BaseURL, in.Model, in.APIKey)
	if err != nil {
		return Fail(http.StatusBadRequest, "bad_request", err.Error(), nil)
	}
	if !cfg.AuthReady() {
		return c.JSON(http.StatusOK, ocrTestResultDTO{OK: false, Error: "set base URL and API key to test connection"})
	}
	if err := ocr.TestVisionConnection(c.Request().Context(), cfg); err != nil {
		return c.JSON(http.StatusOK, ocrTestResultDTO{OK: false, Error: err.Error()})
	}
	return c.JSON(http.StatusOK, ocrTestResultDTO{OK: true})
}

func (s *Server) handleListAISignalModels(c *echo.Context) error {
	var in aiSignalModelsRequestDTO
	if err := c.Bind(&in); err != nil {
		return Fail(http.StatusBadRequest, "bad_request", "invalid body", nil)
	}
	cfg, err := s.aiSignalConfigWithOverrides(c.Request().Context(), in.BaseURL, "", in.APIKey)
	if err != nil {
		return Fail(http.StatusBadRequest, "bad_request", err.Error(), nil)
	}
	if !cfg.AuthReady() {
		return c.JSON(http.StatusOK, ocrModelsResultDTO{Models: []string{}, Error: "set base URL and API key to fetch models"})
	}
	models, err := ocr.ListModels(c.Request().Context(), cfg)
	if err != nil {
		return c.JSON(http.StatusOK, ocrModelsResultDTO{Models: []string{}, Error: err.Error()})
	}
	return c.JSON(http.StatusOK, ocrModelsResultDTO{Models: models})
}

type aiSignalSettingsRow struct {
	Enabled      int64
	BaseURL      string
	APIKey       string
	Model        string
	CustomPrompt string
}

func (s *Server) readAISignalSettings(ctx context.Context) (aiSignalSettingsRow, error) {
	var row aiSignalSettingsRow
	err := s.deps.DB.QueryRowContext(ctx, s.contentSQL(`
		SELECT enabled, base_url, api_key, model, custom_prompt
		FROM ai_signal_settings WHERE id = 1
	`)).Scan(&row.Enabled, &row.BaseURL, &row.APIKey, &row.Model, &row.CustomPrompt)
	return row, err
}

func (s *Server) aiSignalConfigWithOverrides(ctx context.Context, baseURL, model string, apiKey *string) (ocr.VisionConfig, error) {
	cfg := s.effectiveAISignalConfig(ctx)
	if trimmed := strings.TrimSpace(baseURL); trimmed != "" {
		if !strings.HasPrefix(trimmed, "http://") && !strings.HasPrefix(trimmed, "https://") {
			return ocr.VisionConfig{}, errors.New("base_url must be http(s)")
		}
		cfg.BaseURL = trimmed
	}
	if trimmed := strings.TrimSpace(model); trimmed != "" {
		cfg.Model = trimmed
	}
	if apiKey != nil {
		if trimmed := strings.TrimSpace(*apiKey); trimmed != "" {
			cfg.APIKey = trimmed
			return cfg, nil
		}
	}
	if row, err := s.readAISignalSettings(ctx); err == nil && row.APIKey != "" {
		cfg.APIKey = row.APIKey
	} else if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return ocr.VisionConfig{}, err
	}
	return cfg, nil
}

func (s *Server) effectiveAISignalConfig(ctx context.Context) ocr.VisionConfig {
	cfg := s.deps.CoachDefaults
	if cfg.Model == "" {
		cfg.Model = "gpt-4o-mini"
	}
	row, err := s.readAISignalSettings(ctx)
	if errors.Is(err, sql.ErrNoRows) || err != nil {
		return cfg
	}
	return ocr.MergeVisionConfig(cfg, ocr.VisionConfig{
		Enabled:      row.Enabled != 0,
		BaseURL:      row.BaseURL,
		APIKey:       row.APIKey,
		Model:        row.Model,
		CustomPrompt: row.CustomPrompt,
	})
}

func toAISignalSettingsDTO(cfg ocr.VisionConfig) aiSignalSettingsDTO {
	return aiSignalSettingsDTO{
		Enabled:       cfg.Enabled,
		BaseURL:       strings.TrimSpace(cfg.BaseURL),
		Model:         strings.TrimSpace(cfg.Model),
		CustomPrompt:  strings.TrimSpace(cfg.CustomPrompt),
		DefaultPrompt: defaultAISignalPrompt,
		APIKeySet:     strings.TrimSpace(cfg.APIKey) != "",
		APIKeyHint:    ocr.MaskAPIKeyHint(cfg.APIKey),
	}
}
