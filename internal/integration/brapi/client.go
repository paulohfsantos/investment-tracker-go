package brapi

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"investment-tracker-br/pkg/logger"
)

const (
	baseURL = "https://brapi.dev/api"
	timeout = 30 * time.Second
)

type Client struct {
	httpClient *http.Client
	apiKey     string
	logger     *logger.Logger
}

// New cria um novo cliente da brapi
func New(apiKey string, log *logger.Logger) *Client {
	return &Client{
		httpClient: &http.Client{
			Timeout: timeout,
		},
		apiKey: apiKey,
		logger: log,
	}
}

// GetQuote busca cotação de um ou mais tickers
// Exemplo: GetQuote(ctx, "PETR4,VALE3,MXRF11")
func (c *Client) GetQuote(ctx context.Context, tickers string) (*QuoteResponse, error) {
	// Normalizar tickers para uppercase
	tickers = strings.ToUpper(tickers)

	url := fmt.Sprintf("%s/quote/%s", baseURL, tickers)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Accept", "application/json")

	// Adicionar Authorization Bearer token se disponível
	if c.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
	}

	c.logger.Debug("brapi request: GET %s", url)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		var errResp ErrorResponse
		if err := json.Unmarshal(body, &errResp); err == nil {
			return nil, fmt.Errorf("brapi error: %s", errResp.Message)
		}
		return nil, fmt.Errorf("brapi returned status %d: %s", resp.StatusCode, string(body))
	}

	var quoteResp QuoteResponse
	if err := json.Unmarshal(body, &quoteResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	c.logger.Info("✅ Fetched %d quotes from brapi", len(quoteResp.Results))
	return &quoteResp, nil
}

// GetDividends busca histórico de dividendos de um ticker
func (c *Client) GetDividends(ctx context.Context, ticker string) (*DividendsResponse, error) {
	ticker = strings.ToUpper(ticker)

	url := fmt.Sprintf("%s/quote/%s/dividends", baseURL, ticker)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Accept", "application/json")

	// Adicionar Authorization Bearer token se disponível
	if c.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
	}

	c.logger.Debug("brapi request: GET %s", url)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		var errResp ErrorResponse
		if err := json.Unmarshal(body, &errResp); err == nil {
			return nil, fmt.Errorf("brapi error: %s", errResp.Message)
		}
		return nil, fmt.Errorf("brapi returned status %d", resp.StatusCode)
	}

	var divResp DividendsResponse
	if err := json.Unmarshal(body, &divResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	c.logger.Info("✅ Fetched dividends for %s from brapi", ticker)
	return &divResp, nil
}

// GetAvailableTickers retorna lista de tickers disponíveis
func (c *Client) GetAvailableTickers(ctx context.Context) ([]string, error) {
	url := fmt.Sprintf("%s/available", baseURL)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Accept", "application/json")

	// Adicionar Authorization Bearer token se disponível
	if c.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("brapi returned status %d", resp.StatusCode)
	}

	var response struct {
		Stocks []string `json:"stocks"`
	}

	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return response.Stocks, nil
}
