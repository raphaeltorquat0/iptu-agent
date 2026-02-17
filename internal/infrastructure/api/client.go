// Package api provides the IPTU API client implementation.
package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/raphaeltorquat0/iptu-agent/internal/config"
	"github.com/raphaeltorquat0/iptu-agent/internal/domain/entity"
	"github.com/raphaeltorquat0/iptu-agent/internal/domain/port"
	"github.com/raphaeltorquat0/iptu-agent/internal/infrastructure/api/dto"
	pkgerrors "github.com/raphaeltorquat0/iptu-agent/pkg/errors"
)

// Ensure Client implements PropertyRepository.
var _ port.PropertyRepository = (*Client)(nil)

// Client is the IPTU API HTTP client.
type Client struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

// NewClient creates a new IPTU API client.
func NewClient(cfg config.IPTUConfig) *Client {
	return &Client{
		baseURL: cfg.BaseURL,
		apiKey:  cfg.APIKey,
		httpClient: &http.Client{
			Timeout: cfg.Timeout,
			Transport: &http.Transport{
				MaxIdleConns:        100,
				MaxIdleConnsPerHost: 10,
				IdleConnTimeout:     90 * time.Second,
			},
		},
	}
}

// GetByInscricao retrieves a property by inscription number.
func (c *Client) GetByInscricao(ctx context.Context, inscricao string) (*entity.Property, error) {
	endpoint := fmt.Sprintf("%s/v1/iptu/%s", c.baseURL, url.PathEscape(inscricao))

	body, err := c.doRequest(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}

	var resp dto.PropertyResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, pkgerrors.APIError("failed to decode property response", err)
	}

	return resp.ToEntity(), nil
}

// SearchByAddress searches properties by address.
func (c *Client) SearchByAddress(ctx context.Context, query port.AddressQuery) (*entity.SearchResult, error) {
	params := url.Values{}
	if query.Street != "" {
		params.Set("logradouro", query.Street)
	}
	if query.Number != "" {
		params.Set("numero", query.Number)
	}
	if query.Neighborhood != "" {
		params.Set("bairro", query.Neighborhood)
	}
	if query.Page > 0 {
		params.Set("page", fmt.Sprintf("%d", query.Page))
	}
	if query.PerPage > 0 {
		params.Set("per_page", fmt.Sprintf("%d", query.PerPage))
	}

	endpoint := fmt.Sprintf("%s/v1/iptu/search?%s", c.baseURL, params.Encode())

	body, err := c.doRequest(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}

	var resp dto.SearchResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, pkgerrors.APIError("failed to decode search response", err)
	}

	return resp.ToEntity(), nil
}

// SearchByGeo searches properties by geographic location.
func (c *Client) SearchByGeo(ctx context.Context, query port.GeoQuery) (*entity.SearchResult, error) {
	params := url.Values{
		"lat":    {fmt.Sprintf("%f", query.Latitude)},
		"lng":    {fmt.Sprintf("%f", query.Longitude)},
		"radius": {fmt.Sprintf("%d", query.RadiusMeters)},
	}
	if query.Page > 0 {
		params.Set("page", fmt.Sprintf("%d", query.Page))
	}
	if query.PerPage > 0 {
		params.Set("per_page", fmt.Sprintf("%d", query.PerPage))
	}

	endpoint := fmt.Sprintf("%s/v1/iptu/geo?%s", c.baseURL, params.Encode())

	body, err := c.doRequest(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}

	var resp dto.SearchResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, pkgerrors.APIError("failed to decode geo search response", err)
	}

	return resp.ToEntity(), nil
}

// GetMarketAnalysis retrieves market analysis for a neighborhood.
func (c *Client) GetMarketAnalysis(ctx context.Context, neighborhood string) (*entity.MarketAnalysis, error) {
	endpoint := fmt.Sprintf("%s/v1/analytics/bairro/%s", c.baseURL, url.PathEscape(neighborhood))

	body, err := c.doRequest(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}

	var resp dto.MarketAnalysisResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, pkgerrors.APIError("failed to decode market analysis response", err)
	}

	return resp.ToEntity(), nil
}

func (c *Client) doRequest(ctx context.Context, method, endpoint string, body io.Reader) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, method, endpoint, body)
	if err != nil {
		return nil, pkgerrors.APIError("failed to create request", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "iptu-agent/1.0")

	if c.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return nil, pkgerrors.TimeoutError("API request")
		}
		return nil, pkgerrors.APIError("failed to execute request", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, pkgerrors.APIError("failed to read response body", err)
	}

	if err := c.checkStatusCode(resp.StatusCode, respBody); err != nil {
		return nil, err
	}

	return respBody, nil
}

func (c *Client) checkStatusCode(statusCode int, body []byte) error {
	switch statusCode {
	case http.StatusOK, http.StatusCreated:
		return nil
	case http.StatusNotFound:
		return pkgerrors.NotFoundError("property", "")
	case http.StatusTooManyRequests:
		return pkgerrors.RateLimitError()
	case http.StatusBadRequest:
		return pkgerrors.ValidationError(string(body))
	default:
		return pkgerrors.APIError(
			fmt.Sprintf("API returned status %d", statusCode),
			fmt.Errorf("body: %s", string(body)),
		)
	}
}
