# MCP Atlassian Server

A Go-based MCP (Model Context Protocol) server for Jira and Confluence Cloud integration. Exposes Jira and Confluence APIs as MCP tools consumable by any compatible client (e.g. Claude Desktop, Cursor).

## Requirements

- Go 1.21+
- Atlassian Cloud account with API token
- Docker (optional)

## Setup

1. Copy `env.example` to `.env` and fill in your Atlassian details:

```bash
cp env.example .env
```

2. Edit `.env`:

```env
JIRA_URL=https://your-domain.atlassian.net
JIRA_EMAIL=your-email@company.com
JIRA_TOKEN=your-api-token
CONFLUENCE_URL=https://your-domain.atlassian.net/wiki
```

> **Note:** `CONFLUENCE_URL` must include the `/wiki` suffix for Confluence Cloud (e.g. `https://your-domain.atlassian.net/wiki`). If omitted, it falls back to `JIRA_URL` (without `/wiki`).

3. Get a Jira API token from: https://id.atlassian.com/manage-profile/security/api-tokens

4. Build the server:

```bash
make build
```

## Integration

### Claude Desktop

**Option 1: Direct execution with environment variables**

Add to your Claude Desktop config (`~/Library/Application Support/Claude/claude_desktop_config.json` on macOS):

```json
{
  "mcpServers": {
    "atlassian": {
      "command": "/path/to/your/mcp-atlassian-server",
      "env": {
        "JIRA_URL": "https://your-domain.atlassian.net",
        "JIRA_EMAIL": "your-email@company.com",
        "JIRA_TOKEN": "your-api-token",
        "CONFLUENCE_URL": "https://your-domain.atlassian.net/wiki"
      }
    }
  }
}
```

**Option 2: Using the wrapper script (recommended)**

```json
{
  "mcpServers": {
    "atlassian": {
      "command": "/path/to/your/run-mcp-atlassian.sh"
    }
  }
}
```

The wrapper script (`run-mcp-atlassian.sh`) automatically loads your `.env` file and runs the server from its own directory.

**Option 3: Using Docker**

```json
{
  "mcpServers": {
    "atlassian": {
      "command": "docker",
      "args": [
        "run",
        "--rm",
        "-i",
        "--env-file",
        "/path/to/your/.env",
        "mcp-atlassian-server"
      ]
    }
  }
}
```

Or with inline environment variables:

```json
{
  "mcpServers": {
    "atlassian": {
      "command": "docker",
      "args": [
        "run",
        "--rm",
        "-i",
        "-e", "JIRA_URL=https://your-domain.atlassian.net",
        "-e", "JIRA_EMAIL=your-email@company.com",
        "-e", "JIRA_TOKEN=your-api-token",
        "-e", "CONFLUENCE_URL=https://your-domain.atlassian.net/wiki",
        "mcp-atlassian-server"
      ]
    }
  }
}
```

### Cursor IDE

Add to your Cursor MCP config (`~/.cursor/mcp.json`):

```json
{
  "mcpServers": {
    "atlassian": {
      "command": "/path/to/your/run-mcp-atlassian.sh"
    }
  }
}
```

### Other MCP Clients

The server implements the MCP protocol (`2024-11-05`) over stdio and works with any compatible client:

```bash
# Direct execution (reads .env automatically)
./mcp-atlassian-server

# With explicit environment variables
JIRA_URL=https://your-domain.atlassian.net \
JIRA_EMAIL=your@email.com \
JIRA_TOKEN=your-token \
CONFLUENCE_URL=https://your-domain.atlassian.net/wiki \
./mcp-atlassian-server
```

## Tools

### Jira

| Tool | Description | Parameters |
|------|-------------|------------|
| `get_issue` | Get a Jira issue by key | `key` (required) — e.g. `PROJECT-123` |
| `search_issues` | Search issues using JQL (max 50 results) | `jql` (required) — JQL query string |

### Confluence

| Tool | Description | Parameters |
|------|-------------|------------|
| `get_confluence_page` | Get a page by ID or by title + space | `page_id` OR (`title` + `space_key`) |
| `search_confluence` | Search content using CQL (max 25 results) | `query` (required) — CQL query string |
| `list_confluence_spaces` | List available spaces (max 50) | `random_string` (required, any value) |

## Usage Examples

Once integrated with an MCP client (like Claude Desktop), you can ask:

### Jira

- "Get me details for ticket PROJECT-123"
- "Search for all open bugs in PROJECT"
- "Find issues assigned to john.doe"

### Confluence

- "Get the API documentation page from the DEV space"
- "Search for authentication guides"
- "List all available spaces"
- "Find pages about deployment in the INFRA space"

### Example JQL queries

```
project = PROJECT AND status = Open
assignee = currentUser() AND resolution = Unresolved
project = PROJECT AND created >= -7d
```

### Example CQL queries

```
text ~ "authentication" AND space = DEV
title ~ "API" AND type = page
space = INFRA AND created >= now("-30d")
```

## Manual Testing

For development/testing, the server accepts JSON-RPC via stdin:

```bash
# Build and run the example test
make example

# Or run without building
make run
```

### Manual JSON-RPC requests

```bash
# List available tools
echo '{"jsonrpc":"2.0","id":1,"method":"tools/list"}' | ./mcp-atlassian-server

# Get a Jira issue
echo '{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"get_issue","arguments":{"key":"PROJECT-123"}}}' | ./mcp-atlassian-server

# Search Jira issues
echo '{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"search_issues","arguments":{"jql":"project = PROJECT AND status = Open"}}}' | ./mcp-atlassian-server

# Search Confluence
echo '{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"search_confluence","arguments":{"query":"text ~ \"API\""}}}' | ./mcp-atlassian-server

# List Confluence spaces
echo '{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"list_confluence_spaces","arguments":{"random_string":"x"}}}' | ./mcp-atlassian-server
```

## Development

```bash
# Build binary
make build

# Run directly (without building)
make run

# Run example test requests
make example

# Run tests
make test

# Build and run with Docker Compose
make docker

# Clean build artifacts
make clean
```

## Docker Usage

### Building the image

```bash
docker build -t mcp-atlassian-server .
```

### Running with Docker

```bash
# Using an environment file
docker run --rm -i --env-file .env mcp-atlassian-server

# Using inline environment variables
docker run --rm -i \
  -e JIRA_URL=https://your-domain.atlassian.net \
  -e JIRA_EMAIL=your-email@company.com \
  -e JIRA_TOKEN=your-api-token \
  -e CONFLUENCE_URL=https://your-domain.atlassian.net/wiki \
  mcp-atlassian-server

# Long-running production deployment
docker run -d --name mcp-atlassian \
  --restart unless-stopped \
  --env-file .env \
  mcp-atlassian-server
```

### Using Docker Compose

```bash
# Build and start (reads environment from .env via shell expansion)
docker-compose up --build

# Or via Makefile
make docker
```

## Troubleshooting

### Claude Desktop / Cursor integration issues

1. **Check the config path**:
   - macOS: `~/Library/Application Support/Claude/claude_desktop_config.json`
   - Windows: `%APPDATA%\Claude\claude_desktop_config.json`
   - Cursor: `~/.cursor/mcp.json`

2. **Use absolute paths** — relative paths are not supported in MCP client configs.

3. **Test the binary manually first**:
   ```bash
   ./mcp-atlassian-server
   # Should print: MCP Atlassian server started, waiting for JSON-RPC requests...
   ```

4. **Check environment variables** — ensure `.env` exists with correct values, including the `/wiki` suffix on `CONFLUENCE_URL`.

5. **Restart the client** after any config changes.

### API authentication issues

- Verify the API token is valid and has the required permissions.
- Check URLs have no trailing slashes.
- Ensure the email matches the API token owner.
- Only **Confluence Cloud** is supported (not Server or Data Center).

## File Structure

```
mcp-atlassian-server/
├── main.go                 # MCP server and request routing
├── jira.go                 # Jira API client
├── confluence.go           # Confluence API client
├── go.mod                  # Go module definition
├── go.sum                  # Go dependency checksums
├── Dockerfile              # Multi-stage Docker build
├── docker-compose.yml      # Docker Compose configuration
├── run-mcp-atlassian.sh    # Wrapper script for MCP client integration
├── env.example             # Environment variable template
├── examples.json           # Example JSON-RPC requests
├── Makefile                # Build and development commands
└── README.md               # This file
```
