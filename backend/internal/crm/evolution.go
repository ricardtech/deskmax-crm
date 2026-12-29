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

func (c *EvolutionClient) CreateInstance(ctx context.Context, instanceKey, token string) (string, error) {
	if c == nil || c.BaseURL == "" || c.APIKey == "" {
		return "", nil
	}
	payload := map[string]any{
		"instanceName": instanceKey,
		"token":        token,
		"qrcode":       true,
		"integration":  "WHATSAPP-BAILEYS",
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	endpoint := fmt.Sprintf("%s/instance/create", c.BaseURL)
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
		QRCode struct {
			Base64 string `json:"base64"`
		} `json:"qrcode"`
	}
	_ = json.Unmarshal(respBytes, &parsed)
	return parsed.QRCode.Base64, nil
}

func (c *EvolutionClient) FetchQRCode(ctx context.Context, instanceKey string) (string, string, error) {
	if c == nil || c.BaseURL == "" || c.APIKey == "" {
		return "", "connecting", nil
	}
	endpoint := fmt.Sprintf("%s/instance/connect/%s", c.BaseURL, url.PathEscape(instanceKey))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return "", "", err
	}
	req.Header.Set("apikey", c.APIKey)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()
	respBytes, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode >= 300 {
		return "", "", fmt.Errorf("Evolution API HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(respBytes)))
	}
	var parsed struct {
		Base64   string `json:"base64"`
		Instance struct {
			State string `json:"state"`
		} `json:"instance"`
	}
	_ = json.Unmarshal(respBytes, &parsed)
	status := strings.TrimSpace(parsed.Instance.State)
	if status == "" {
		status = "connecting"
	}
	return parsed.Base64, status, nil
}

func (c *EvolutionClient) DeleteInstance(ctx context.Context, instanceKey string) error {
	if c == nil || c.BaseURL == "" || c.APIKey == "" {
		return nil
	}
	endpoint := fmt.Sprintf("%s/instance/delete/%s", c.BaseURL, url.PathEscape(instanceKey))
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, endpoint, nil)
	if err != nil {
		return err
	}
	req.Header.Set("apikey", c.APIKey)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 && resp.StatusCode != http.StatusNotFound {
		respBytes, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		return fmt.Errorf("Evolution API HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(respBytes)))
	}
	return nil
}
