package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"

	"github.com/joho/godotenv"
)

type MCPServer struct {
	jiraClient       *JiraClient
	confluenceClient *ConfluenceClient
}

type MCPRequest struct {
	JsonRPC string      `json:"jsonrpc"`
	ID      interface{} `json:"id,omitempty"`
	Method  string      `json:"method"`
	Params  interface{} `json:"params,omitempty"`
}

type MCPResponse struct {
	JsonRPC string      `json:"jsonrpc"`
	ID      interface{} `json:"id,omitempty"`
	Result  interface{} `json:"result,omitempty"`
	Error   interface{} `json:"error,omitempty"`
}

func main() {
	godotenv.Load()

	jiraURL := os.Getenv("JIRA_URL")
	jiraToken := os.Getenv("JIRA_TOKEN")
	jiraEmail := os.Getenv("JIRA_EMAIL")
	confluenceURL := os.Getenv("CONFLUENCE_URL")

	if jiraURL == "" || jiraToken == "" || jiraEmail == "" {
		log.Fatal("Missing required environment variables: JIRA_URL, JIRA_TOKEN, JIRA_EMAIL")
	}

	// Use same URL as Jira if Confluence URL not specified
	if confluenceURL == "" {
		confluenceURL = jiraURL
	}

	server := &MCPServer{
		jiraClient:       NewJiraClient(jiraURL, jiraEmail, jiraToken),
		confluenceClient: NewConfluenceClient(confluenceURL, jiraEmail, jiraToken),
	}

	log.Printf("MCP Atlassian server started, waiting for JSON-RPC requests...")
	server.Run()
}

func (s *MCPServer) Run() {
	decoder := json.NewDecoder(os.Stdin)
	encoder := json.NewEncoder(os.Stdout)

	for {
		var req MCPRequest
		if err := decoder.Decode(&req); err != nil {
			if err == io.EOF {
				// Input closed, exit gracefully
				return
			}
			log.Printf("Error decoding request: %v", err)
			continue
		}

		resp := s.handleRequest(req)
		// Only send response if it's not empty (for notifications)
		if resp.JsonRPC != "" || resp.ID != nil || resp.Result != nil || resp.Error != nil {
			if err := encoder.Encode(resp); err != nil {
				log.Printf("Error encoding response: %v", err)
			}
		}
	}
}

func (s *MCPServer) handleRequest(req MCPRequest) MCPResponse {
	// Handle notification methods (no response needed)
	if req.Method == "notifications/initialized" {
		// This is a notification, no response needed
		return MCPResponse{}
	}

	// Ensure we have a valid method
	if req.Method == "" {
		return MCPResponse{
			JsonRPC: "2.0",
			ID:      req.ID,
			Error: map[string]interface{}{
				"code":    -32600,
				"message": "Invalid Request: missing method",
			},
		}
	}

	switch req.Method {
	case "initialize":
		return MCPResponse{
			JsonRPC: "2.0",
			ID:      req.ID,
			Result: map[string]interface{}{
				"protocolVersion": "2024-11-05",
				"capabilities": map[string]interface{}{
					"tools": map[string]interface{}{},
				},
				"serverInfo": map[string]interface{}{
					"name":    "mcp-atlassian-server",
					"version": "1.0.0",
				},
			},
		}

	case "tools/list":
		return MCPResponse{
			JsonRPC: "2.0",
			ID:      req.ID,
			Result: map[string]interface{}{
				"tools": []map[string]interface{}{
					{
						"name":        "get_issue",
						"description": "Get Jira issue by key",
						"inputSchema": map[string]interface{}{
							"type": "object",
							"properties": map[string]interface{}{
								"key": map[string]interface{}{
									"type":        "string",
									"description": "Jira issue key (e.g., PROJECT-123)",
								},
							},
							"required": []string{"key"},
						},
					},
					{
						"name":        "search_issues",
						"description": "Search Jira issues using JQL",
						"inputSchema": map[string]interface{}{
							"type": "object",
							"properties": map[string]interface{}{
								"jql": map[string]interface{}{
									"type":        "string",
									"description": "JQL query string",
								},
							},
							"required": []string{"jql"},
						},
					},
					{
						"name":        "get_confluence_page",
						"description": "Get Confluence page by ID or title",
						"inputSchema": map[string]interface{}{
							"type": "object",
							"properties": map[string]interface{}{
								"page_id": map[string]interface{}{
									"type":        "string",
									"description": "Confluence page ID",
								},
								"title": map[string]interface{}{
									"type":        "string",
									"description": "Page title (requires space_key)",
								},
								"space_key": map[string]interface{}{
									"type":        "string",
									"description": "Space key (required when using title)",
								},
							},
						},
					},
					{
						"name":        "search_confluence",
						"description": "Search Confluence content using CQL",
						"inputSchema": map[string]interface{}{
							"type": "object",
							"properties": map[string]interface{}{
								"query": map[string]interface{}{
									"type":        "string",
									"description": "CQL query string (e.g., 'text ~ \"search term\"')",
								},
							},
							"required": []string{"query"},
						},
					},
					{
						"name":        "list_confluence_spaces",
						"description": "List available Confluence spaces",
						"inputSchema": map[string]interface{}{
							"type": "object",
							"properties": map[string]interface{}{
								"random_string": map[string]interface{}{
									"type":        "string",
									"description": "Dummy parameter for no-parameter tools",
								},
							},
							"required": []string{"random_string"},
						},
					},
				},
			},
		}

	case "tools/call":
		return s.handleToolCall(req)

	default:
		return MCPResponse{
			JsonRPC: "2.0",
			ID:      req.ID,
			Error: map[string]interface{}{
				"code":    -32601,
				"message": fmt.Sprintf("Method not found: %s", req.Method),
			},
		}
	}
}

func (s *MCPServer) handleToolCall(req MCPRequest) MCPResponse {
	params, ok := req.Params.(map[string]interface{})
	if !ok {
		return MCPResponse{
			JsonRPC: "2.0",
			ID:      req.ID,
			Error: map[string]interface{}{
				"code":    -32602,
				"message": "Invalid params",
			},
		}
	}

	name, ok := params["name"].(string)
	if !ok {
		return MCPResponse{
			JsonRPC: "2.0",
			ID:      req.ID,
			Error: map[string]interface{}{
				"code":    -32602,
				"message": "Missing tool name",
			},
		}
	}

	arguments, ok := params["arguments"].(map[string]interface{})
	if !ok {
		arguments = make(map[string]interface{})
	}

	switch name {
	case "get_issue":
		key, ok := arguments["key"].(string)
		if !ok {
			return MCPResponse{
				JsonRPC: "2.0",
				ID:      req.ID,
				Error: map[string]interface{}{
					"code":    -32602,
					"message": "Missing or invalid key parameter",
				},
			}
		}

		issue, err := s.jiraClient.GetIssue(key)
		if err != nil {
			return MCPResponse{
				JsonRPC: "2.0",
				ID:      req.ID,
				Error: map[string]interface{}{
					"code":    -32603,
					"message": fmt.Sprintf("Error getting issue: %v", err),
				},
			}
		}

		return MCPResponse{
			JsonRPC: "2.0",
			ID:      req.ID,
			Result: map[string]interface{}{
				"content": []map[string]interface{}{
					{
						"type": "text",
						"text": fmt.Sprintf("Issue: %s\nSummary: %s\nStatus: %s\nDescription: %s",
							issue.Key, issue.Fields.Summary, issue.Fields.Status.Name, issue.Fields.Description),
					},
				},
			},
		}

	case "search_issues":
		jql, ok := arguments["jql"].(string)
		if !ok {
			return MCPResponse{
				JsonRPC: "2.0",
				ID:      req.ID,
				Error: map[string]interface{}{
					"code":    -32602,
					"message": "Missing or invalid jql parameter",
				},
			}
		}

		issues, err := s.jiraClient.SearchIssues(jql)
		if err != nil {
			return MCPResponse{
				JsonRPC: "2.0",
				ID:      req.ID,
				Error: map[string]interface{}{
					"code":    -32603,
					"message": fmt.Sprintf("Error searching issues: %v", err),
				},
			}
		}

		result := fmt.Sprintf("Found %d issues:\n", len(issues))
		for _, issue := range issues {
			result += fmt.Sprintf("- %s: %s (%s)\n", issue.Key, issue.Fields.Summary, issue.Fields.Status.Name)
		}

		return MCPResponse{
			JsonRPC: "2.0",
			ID:      req.ID,
			Result: map[string]interface{}{
				"content": []map[string]interface{}{
					{
						"type": "text",
						"text": result,
					},
				},
			},
		}

	case "get_confluence_page":
		pageID, hasPageID := arguments["page_id"].(string)
		title, hasTitle := arguments["title"].(string)
		spaceKey, hasSpaceKey := arguments["space_key"].(string)

		var page *ConfluencePage
		var err error

		if hasPageID {
			page, err = s.confluenceClient.GetPage(pageID)
		} else if hasTitle && hasSpaceKey {
			page, err = s.confluenceClient.GetPageByTitle(spaceKey, title)
		} else {
			return MCPResponse{
				JsonRPC: "2.0",
				ID:      req.ID,
				Error: map[string]interface{}{
					"code":    -32602,
					"message": "Provide either page_id or both title and space_key",
				},
			}
		}

		if err != nil {
			return MCPResponse{
				JsonRPC: "2.0",
				ID:      req.ID,
				Error: map[string]interface{}{
					"code":    -32603,
					"message": fmt.Sprintf("Error getting page: %v", err),
				},
			}
		}

		content := extractTextFromStorage(page.Body)
		spaceID := getSpaceIDAsString(page.Space)
		return MCPResponse{
			JsonRPC: "2.0",
			ID:      req.ID,
			Result: map[string]interface{}{
				"content": []map[string]interface{}{
					{
						"type": "text",
						"text": fmt.Sprintf("Page: %s\nSpace: %s (%s) - ID: %s\nContent:\n%s",
							page.Title, page.Space.Name, page.Space.Key, spaceID, content),
					},
				},
			},
		}

	case "search_confluence":
		query, ok := arguments["query"].(string)
		if !ok {
			return MCPResponse{
				JsonRPC: "2.0",
				ID:      req.ID,
				Error: map[string]interface{}{
					"code":    -32602,
					"message": "Missing or invalid query parameter",
				},
			}
		}

		results, err := s.confluenceClient.SearchContent(query)
		if err != nil {
			return MCPResponse{
				JsonRPC: "2.0",
				ID:      req.ID,
				Error: map[string]interface{}{
					"code":    -32603,
					"message": fmt.Sprintf("Error searching content: %v", err),
				},
			}
		}

		result := fmt.Sprintf("Found %d pages:\n", len(results))
		for _, item := range results {
			spaceID := getSpaceIDAsString(item.Content.Space)
			result += fmt.Sprintf("- %s (ID: %s, Space: %s - %s)\n  %s\n\n",
				item.Content.Title, item.Content.ID, item.Content.Space.Key, spaceID, item.Excerpt)
		}

		return MCPResponse{
			JsonRPC: "2.0",
			ID:      req.ID,
			Result: map[string]interface{}{
				"content": []map[string]interface{}{
					{
						"type": "text",
						"text": result,
					},
				},
			},
		}

	case "list_confluence_spaces":
		spaces, err := s.confluenceClient.GetSpaces()
		if err != nil {
			return MCPResponse{
				JsonRPC: "2.0",
				ID:      req.ID,
				Error: map[string]interface{}{
					"code":    -32603,
					"message": fmt.Sprintf("Error getting spaces: %v", err),
				},
			}
		}

		result := fmt.Sprintf("Available spaces (%d):\n", len(spaces))
		for _, space := range spaces {
			spaceID := getSpaceIDAsString(space)
			result += fmt.Sprintf("- %s (%s) - ID: %s\n", space.Name, space.Key, spaceID)
		}

		return MCPResponse{
			JsonRPC: "2.0",
			ID:      req.ID,
			Result: map[string]interface{}{
				"content": []map[string]interface{}{
					{
						"type": "text",
						"text": result,
					},
				},
			},
		}

	default:
		return MCPResponse{
			JsonRPC: "2.0",
			ID:      req.ID,
			Error: map[string]interface{}{
				"code":    -32601,
				"message": fmt.Sprintf("Tool not found: %s", name),
			},
		}
	}
}
