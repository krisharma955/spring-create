package generator

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	DefaultBaseURL = "https://start.spring.io"
	DefaultTimeout = 30 * time.Second
	UserAgent      = "spring-create/1.0"
)

// InitializrClient communicates with a Spring Initializr API instance.
type InitializrClient struct {
	baseURL    string
	httpClient *http.Client
}

// APIError represents an error returned by the Spring Initializr API.
type APIError struct {
	StatusCode int
	Message    string
}

func (e *APIError) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("Initializr API error (HTTP %d): %s", e.StatusCode, e.Message)
	}
	return fmt.Sprintf("Initializr API error (HTTP %d)", e.StatusCode)
}

// NewClient creates an InitializrClient with the given base URL.
// If baseURL is empty, DefaultBaseURL is used.
func NewClient(baseURL string, timeout time.Duration) *InitializrClient {
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}
	baseURL = strings.TrimRight(baseURL, "/")
	if timeout <= 0 {
		timeout = DefaultTimeout
	}
	return &InitializrClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}
}

// BaseURL returns the configured Initializr API base URL.
func (c *InitializrClient) BaseURL() string {
	return c.baseURL
}

// doGet performs a GET request with context, User-Agent, and optional Accept header.
func (c *InitializrClient) doGet(ctx context.Context, path string, accept string) (*http.Response, error) {
	url := c.baseURL + path
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request for %s: %w", url, err)
	}
	req.Header.Set("User-Agent", UserAgent)
	if accept != "" {
		req.Header.Set("Accept", accept)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("requesting %s: %w", url, err)
	}
	return resp, nil
}

// parseAPIError extracts a meaningful error message from a non-2xx HTTP response.
func parseAPIError(resp *http.Response) error {
	body, err := io.ReadAll(io.LimitReader(resp.Body, 64*1024))
	if err != nil {
		return &APIError{StatusCode: resp.StatusCode, Message: resp.Status}
	}

	var errPayload struct {
		Message string `json:"message"`
		Error   string `json:"error"`
	}
	if json.Unmarshal(body, &errPayload) == nil {
		if errPayload.Message != "" {
			return &APIError{StatusCode: resp.StatusCode, Message: errPayload.Message}
		}
		if errPayload.Error != "" {
			return &APIError{StatusCode: resp.StatusCode, Message: errPayload.Error}
		}
	}

	msg := strings.TrimSpace(string(body))
	if msg == "" {
		msg = resp.Status
	}
	return &APIError{StatusCode: resp.StatusCode, Message: msg}
}
