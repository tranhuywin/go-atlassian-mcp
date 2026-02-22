package main

import (
	"fmt"

	"github.com/go-resty/resty/v2"
)

type JiraClient struct {
	client  *resty.Client
	baseURL string
}

type Issue struct {
	Key    string `json:"key"`
	Fields Fields `json:"fields"`
}

type Fields struct {
	Summary     string `json:"summary"`
	Description string `json:"description"`
	Status      Status `json:"status"`
}

type Status struct {
	Name string `json:"name"`
}

type SearchResponse struct {
	Issues []Issue `json:"issues"`
	Total  int     `json:"total"`
}

func NewJiraClient(baseURL, email, token string) *JiraClient {
	client := resty.New()
	client.SetBasicAuth(email, token)
	client.SetHeader("Accept", "application/json")
	client.SetHeader("Content-Type", "application/json")

	return &JiraClient{
		client:  client,
		baseURL: baseURL,
	}
}

func (j *JiraClient) GetIssue(key string) (*Issue, error) {
	var issue Issue
	resp, err := j.client.R().
		SetResult(&issue).
		Get(fmt.Sprintf("%s/rest/api/2/issue/%s", j.baseURL, key))

	if err != nil {
		return nil, fmt.Errorf("failed to get issue: %w", err)
	}

	if resp.StatusCode() != 200 {
		return nil, fmt.Errorf("API returned status %d: %s", resp.StatusCode(), resp.String())
	}

	return &issue, nil
}

func (j *JiraClient) SearchIssues(jql string) ([]Issue, error) {
	var searchResp SearchResponse
	resp, err := j.client.R().
		SetQueryParam("jql", jql).
		SetQueryParam("maxResults", "50").
		SetResult(&searchResp).
		Get(fmt.Sprintf("%s/rest/api/2/search", j.baseURL))

	if err != nil {
		return nil, fmt.Errorf("failed to search issues: %w", err)
	}

	if resp.StatusCode() != 200 {
		return nil, fmt.Errorf("API returned status %d: %s", resp.StatusCode(), resp.String())
	}

	return searchResp.Issues, nil
}
