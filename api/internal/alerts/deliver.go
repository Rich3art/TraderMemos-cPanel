package alerts

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// PushApp sends one notification to the user's registered mobile installs.
func (s *Service) PushApp(ctx context.Context, userID, title, body string) error {
	channels, err := s.q.ListEnabledAlertChannels(ctx, userID)
	if err != nil {
		return err
	}
	var tokens []string
	for _, ch := range channels {
		if ch.Kind == "expo" {
			tokens = append(tokens, ch.Target)
		}
	}
	if len(tokens) == 0 {
		return nil
	}
	errs, err := s.sendExpo(ctx, tokens, Event{Title: title, Body: body})
	if err != nil {
		return err
	}
	for _, e := range errs {
		if e != nil {
			return e
		}
	}
	return nil
}

// PostText posts an alert message as written, through the SSRF-guarded client.
func (s *Service) PostText(ctx context.Context, url, body string) error {
	contentType := "text/plain; charset=utf-8"
	if json.Valid([]byte(body)) {
		contentType = "application/json"
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, strings.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", contentType)
	resp, err := s.webhookc.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	if resp.StatusCode >= 300 {
		return fmt.Errorf("webhook returned %s", resp.Status)
	}
	return nil
}
