package exnify

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

const defaultBaseURL = "https://api.exnify.com"

type HistoryRange string

const (
	Range1d  HistoryRange = "1d"
	Range7d  HistoryRange = "7d"
	Range30d HistoryRange = "30d"
	Range1y  HistoryRange = "1y"
	Range5y  HistoryRange = "5y"
	Range10y HistoryRange = "10y"
)

type APIResponse struct {
	Success bool                   `json:"success"`
	Data    json.RawMessage        `json:"data"`
	Meta    map[string]interface{} `json:"meta,omitempty"`
	Error   *APIError              `json:"error,omitempty"`
}

type APIError struct {
	Message string `json:"message"`
	Code    string `json:"code,omitempty"`
}

type Client struct {
	apiKey  string
	baseURL string
	http    *http.Client
}

func New(apiKey string, baseURL ...string) *Client {
	base := defaultBaseURL
	if len(baseURL) > 0 && baseURL[0] != "" {
		base = strings.TrimRight(baseURL[0], "/")
	}
	return &Client{
		apiKey:  apiKey,
		baseURL: base,
		http:    http.DefaultClient,
	}
}

func (c *Client) request(path string, params url.Values) (*APIResponse, error) {
	endpoint := c.baseURL + path
	if len(params) > 0 {
		endpoint += "?" + params.Encode()
	}

	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-Api-Key", c.apiKey)

	res, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	var parsed APIResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, fmt.Errorf("invalid JSON response: %w", err)
	}

	if res.StatusCode >= 400 || !parsed.Success {
		msg := fmt.Sprintf("request failed with status %d", res.StatusCode)
		code := ""
		if parsed.Error != nil {
			if parsed.Error.Message != "" {
				msg = parsed.Error.Message
			}
			code = parsed.Error.Code
		}
		return nil, &Error{Message: msg, Status: res.StatusCode, Code: code}
	}

	return &parsed, nil
}

func (c *Client) Status() (*APIResponse, error) {
	return c.request("/v1/status", nil)
}

func (c *Client) Currencies() (*APIResponse, error) {
	return c.request("/v1/currencies", nil)
}

func (c *Client) Symbols() (*APIResponse, error) {
	return c.Currencies()
}

func (c *Client) Latest(base string) (*APIResponse, error) {
	params := url.Values{}
	if base != "" {
		params.Set("base", base)
	}
	return c.request("/v1/latest", params)
}

func (c *Client) Popular() (*APIResponse, error) {
	return c.request("/v1/popular", nil)
}

func (c *Client) Convert(from, to string, amount float64) (*APIResponse, error) {
	params := url.Values{
		"from":   {from},
		"to":     {to},
		"amount": {fmt.Sprintf("%g", amount)},
	}
	return c.request("/v1/convert", params)
}

func (c *Client) History(from, to, start, end string) (*APIResponse, error) {
	params := url.Values{
		"from":  {from},
		"to":    {to},
		"start": {start},
		"end":   {end},
	}
	return c.request("/v1/history", params)
}

func (c *Client) HistoryRange(from, to string, historyRange HistoryRange) (*APIResponse, error) {
	params := url.Values{
		"from":  {from},
		"to":    {to},
		"range": {string(historyRange)},
	}
	return c.request("/v1/history/range", params)
}
