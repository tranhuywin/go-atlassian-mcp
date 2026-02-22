package main

import (
	"fmt"
	"strings"

	"github.com/go-resty/resty/v2"
)

type ConfluenceClient struct {
	client  *resty.Client
	baseURL string
}

type ConfluencePage struct {
	ID     string                 `json:"id"`
	Type   string                 `json:"type"`
	Status string                 `json:"status"`
	Title  string                 `json:"title"`
	Body   map[string]interface{} `json:"body"`
	Space  Space                  `json:"space"`
}

type Space struct {
	ID   interface{} `json:"id"`
	Key  string      `json:"key"`
	Name string      `json:"name"`
}

type ConfluenceSearchResponse struct {
	Results []ConfluenceSearchResult `json:"results"`
	Size    int                      `json:"size"`
}

type ConfluenceSearchResult struct {
	Content ConfluencePage `json:"content"`
	Title   string         `json:"title"`
	Excerpt string         `json:"excerpt"`
}

func NewConfluenceClient(baseURL, email, token string) *ConfluenceClient {
	client := resty.New()
	client.SetBasicAuth(email, token)
	client.SetHeader("Accept", "application/json")
	client.SetHeader("Content-Type", "application/json")

	return &ConfluenceClient{
		client:  client,
		baseURL: baseURL,
	}
}

func (c *ConfluenceClient) GetPage(pageID string) (*ConfluencePage, error) {
	var page ConfluencePage
	resp, err := c.client.R().
		SetQueryParam("expand", "body.storage,space").
		SetResult(&page).
		Get(fmt.Sprintf("%s/rest/api/content/%s", c.baseURL, pageID))

	if err != nil {
		return nil, fmt.Errorf("failed to get page: %w", err)
	}

	if resp.StatusCode() != 200 {
		return nil, fmt.Errorf("API returned status %d: %s", resp.StatusCode(), resp.String())
	}

	return &page, nil
}

func (c *ConfluenceClient) GetPageByTitle(spaceKey, title string) (*ConfluencePage, error) {
	var response struct {
		Results []ConfluencePage `json:"results"`
	}

	resp, err := c.client.R().
		SetQueryParam("spaceKey", spaceKey).
		SetQueryParam("title", title).
		SetQueryParam("expand", "body.storage,space").
		SetResult(&response).
		Get(fmt.Sprintf("%s/rest/api/content", c.baseURL))

	if err != nil {
		return nil, fmt.Errorf("failed to search page: %w", err)
	}

	if resp.StatusCode() != 200 {
		return nil, fmt.Errorf("API returned status %d: %s", resp.StatusCode(), resp.String())
	}

	if len(response.Results) == 0 {
		return nil, fmt.Errorf("page not found: '%s' in space '%s'", title, spaceKey)
	}

	return &response.Results[0], nil
}

func (c *ConfluenceClient) SearchContent(query string) ([]ConfluenceSearchResult, error) {
	var searchResp ConfluenceSearchResponse
	resp, err := c.client.R().
		SetQueryParam("cql", query).
		SetQueryParam("limit", "25").
		SetQueryParam("expand", "content.body.storage,content.space").
		SetResult(&searchResp).
		Get(fmt.Sprintf("%s/rest/api/search", c.baseURL))

	if err != nil {
		return nil, fmt.Errorf("failed to search content: %w", err)
	}

	if resp.StatusCode() != 200 {
		return nil, fmt.Errorf("API returned status %d: %s", resp.StatusCode(), resp.String())
	}

	return searchResp.Results, nil
}

func (c *ConfluenceClient) GetSpaces() ([]Space, error) {
	var response struct {
		Results []Space `json:"results"`
	}

	resp, err := c.client.R().
		SetQueryParam("limit", "50").
		SetResult(&response).
		Get(fmt.Sprintf("%s/rest/api/space", c.baseURL))

	if err != nil {
		return nil, fmt.Errorf("failed to get spaces: %w", err)
	}

	if resp.StatusCode() != 200 {
		return nil, fmt.Errorf("API returned status %d: %s", resp.StatusCode(), resp.String())
	}

	return response.Results, nil
}

// Helper function to get space ID as string (handles both number and string IDs)
func getSpaceIDAsString(space Space) string {
	switch id := space.ID.(type) {
	case string:
		return id
	case float64:
		return fmt.Sprintf("%.0f", id)
	case int:
		return fmt.Sprintf("%d", id)
	default:
		return fmt.Sprintf("%v", id)
	}
}

func extractTextFromStorage(body map[string]interface{}) string {
	if storage, ok := body["storage"].(map[string]interface{}); ok {
		if value, ok := storage["value"].(string); ok {
			// Basic HTML tag removal for readability
			value = strings.ReplaceAll(value, "<p>", "\n")
			value = strings.ReplaceAll(value, "</p>", "")
			value = strings.ReplaceAll(value, "<br/>", "\n")
			value = strings.ReplaceAll(value, "<br>", "\n")
			// Remove other HTML tags (basic cleanup)
			for strings.Contains(value, "<") && strings.Contains(value, ">") {
				start := strings.Index(value, "<")
				end := strings.Index(value[start:], ">")
				if end == -1 {
					break
				}
				value = value[:start] + value[start+end+1:]
			}
			return strings.TrimSpace(value)
		}
	}
	return ""
}
