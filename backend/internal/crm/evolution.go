package crm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

var optOutKeywords = []string{"SAIR", "PARE", "STOP", "CANCELAR", "DESCADASTRAR"}

func IsOptOutMessage(body string) bool {
	upper := strings.ToUpper(strings.TrimSpace(body))
	if upper == "" {
		return false
	}
	for _, kw := range optOutKeywords {
		if upper == kw || strings.HasPrefix(upper, kw+" ") {
			return true
		}
	}
	return false
}

type EvolutionClient struct {
	BaseURL string
	APIKey  string
	HTTP    *http.Client
}

func NewEvolutionClient(baseURL, apiKey string) *EvolutionClient {
	return &EvolutionClient{
		BaseURL: strings.TrimRight(strings.TrimSpace(baseURL), "/"),
		APIKey:  strings.TrimSpace(apiKey),
		HTTP:    &http.Client{Timeout: 15 * time.Second},
	}
}

func (c *EvolutionClient) SendText(ctx context.Context, instanceKey, number, text string, delayMs int) (string, error) {
	if c == nil || c.BaseURL == "" || c.APIKey == "" {
		// Modo compatível quando Evolution API ainda não foi configurada no ambiente
		return fmt.Sprintf("local-%d", time.Now().UnixNano()), nil
	}

	payload := map[string]any{
		"number": number,
		"text":   text,
	}
	if delayMs > 0 {
		payload["delay"] = delayMs
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}

	endpoint := fmt.Sprintf("%s/message/sendText/%s", c.BaseURL, url.PathEscape(instanceKey))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(raw))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("apikey", c.APIKey)

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	respBytes, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode >= 300 {
		return "", fmt.Errorf("Evolution API HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(respBytes)))
	}

	var parsed struct {
		Key struct {
			ID string `json:"id"`
		} `json:"key"`
	}
	if err := json.Unmarshal(respBytes, &parsed); err == nil && parsed.Key.ID != "" {
		return parsed.Key.ID, nil
	}
	return fmt.Sprintf("evo-%d", time.Now().UnixNano()), nil
}
