// Package appskyline is the official Go client for the AppSkyline
// App Store Optimization REST API at https://api.appskyline.com.
//
// Authenticated calls use a scoped API key created in the AppSkyline
// dashboard (https://app.appskyline.com). The complete REST contract is
// published at https://www.appskyline.com/developers/openapi.json and
// documented at https://www.appskyline.com/api.md.
package appskyline

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

// DefaultBaseURL is the production AppSkyline REST API origin.
const DefaultBaseURL = "https://api.appskyline.com"

// Client calls the AppSkyline REST API. Create one with NewClient.
type Client struct {
	// BaseURL is the API origin, without a trailing slash.
	BaseURL string
	// APIKey is a scoped AppSkyline API key.
	APIKey string
	// HTTPClient makes the requests; http.DefaultClient when nil.
	HTTPClient *http.Client
}

// NewClient returns a Client for the production API.
func NewClient(apiKey string) *Client {
	return &Client{BaseURL: DefaultBaseURL, APIKey: apiKey}
}

// App is one tracked application and the store it is tracked on.
type App struct {
	ID             string `json:"_id,omitempty"`
	OrganizationID string `json:"organizationId,omitempty"`
	Name           string `json:"name"`
	Domain         string `json:"domain,omitempty"`
	Store          string `json:"store,omitempty"`
	Country        string `json:"country,omitempty"`
}

// Keyword is one tracked search term for an app.
type Keyword struct {
	ID          string   `json:"_id,omitempty"`
	AppID       string   `json:"appId,omitempty"`
	SearchTerms []string `json:"searchTerms,omitempty"`
	Country     string   `json:"country,omitempty"`
	Language    string   `json:"language,omitempty"`
	Rank        int      `json:"rank,omitempty"`
}

// APIError is a structured AppSkyline API error response.
type APIError struct {
	Name       string `json:"name"`
	Message    string `json:"message"`
	StatusCode int    `json:"status"`
}

func (e *APIError) Error() string {
	return fmt.Sprintf("appskyline: %s (%d): %s", e.Name, e.StatusCode, e.Message)
}

func (c *Client) httpClient() *http.Client {
	if c.HTTPClient != nil {
		return c.HTTPClient
	}
	return http.DefaultClient
}

func (c *Client) get(ctx context.Context, path string, query url.Values, out any) error {
	endpoint := c.BaseURL + path
	if len(query) > 0 {
		endpoint += "?" + query.Encode()
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}
	request.Header.Set("Accept", "application/json")
	if c.APIKey == "" {
		return fmt.Errorf("appskyline: an API key is required for GET %s", path)
	}
	request.Header.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte(c.APIKey)))

	response, err := c.httpClient().Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()

	payload, err := io.ReadAll(response.Body)
	if err != nil {
		return err
	}

	if response.StatusCode >= 400 {
		apiError := &APIError{}
		if json.Unmarshal(payload, apiError) == nil && apiError.Message != "" {
			if apiError.StatusCode == 0 {
				apiError.StatusCode = response.StatusCode
			}
			return apiError
		}
		return fmt.Errorf("appskyline: GET %s answered HTTP %d", path, response.StatusCode)
	}

	return json.Unmarshal(payload, out)
}

// Apps lists the applications the authenticated organization tracks.
func (c *Client) Apps(ctx context.Context) ([]App, error) {
	var apps []App
	if err := c.get(ctx, "/api/apps", nil, &apps); err != nil {
		return nil, err
	}
	return apps, nil
}

// App reads one tracked application by id.
func (c *Client) App(ctx context.Context, appID string) (*App, error) {
	app := &App{}
	if err := c.get(ctx, "/api/apps/"+url.PathEscape(appID), nil, app); err != nil {
		return nil, err
	}
	return app, nil
}

// Keywords lists the search terms the organization tracks across stores.
func (c *Client) Keywords(ctx context.Context) ([]Keyword, error) {
	var keywords []Keyword
	if err := c.get(ctx, "/api/keywords", nil, &keywords); err != nil {
		return nil, err
	}
	return keywords, nil
}
