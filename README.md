# MCP Atlassian Server

Simple MCP server for Jira and Confluence integration.

## Setup

1. Copy `env.example` to `.env` and fill in your Atlassian details:
```bash
cp env.example .env
```

2. Get Jira API token from: https://id.atlassian.com/manage-profile/security/api-tokens

3. Build the server:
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
        "CONFLUENCE_URL": "https://your-domain.atlassian.net"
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

The wrapper script automatically loads your `.env` file and runs the server.

**Option 3: Using Docker (for easy hosting)**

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
        "-e", "CONFLUENCE_URL=https://your-domain.atlassian.net",
        "mcp-atlassian-server"
      ]
    }
  }
}
```

### Other MCP Clients

The server follows the MCP protocol and works with any compatible client:

```bash
# Direct execution
./mcp-atlassian-server

# With environment
JIRA_URL=https://your-domain.atlassian.net \
JIRA_EMAIL=your@email.com \
JIRA_TOKEN=your-token \
./mcp-atlassian-server
```

## Tools

### Jira
- `get_issue` - Get Jira issue by key (e.g., PROJECT-123)
- `search_issues` - Search issues using JQL

### Confluence
- `get_confluence_page` - Get page by ID or title/space
- `search_confluence` - Search content using CQL
- `list_confluence_spaces` - List available spaces

## Usage

Once integrated with an MCP client (like Claude Desktop), you can:

### Ask about Jira issues:
- "Get me details for ticket PROJECT-123"
- "Search for all open bugs in PROJECT"
- "Find issues assigned to john.doe"

### Query Confluence:
- "Get the API documentation page from the DEV space"
- "Search for authentication guides"
- "List all available spaces"
- "Find pages about deployment in the INFRA space"

### Example JQL queries:
- `project = PROJECT AND status = Open`
- `assignee = currentUser() AND resolution = Unresolved`
- `project = PROJECT AND created >= -7d`

### Example CQL queries:
- `text ~ "authentication" AND space = DEV`
- `title ~ "API" AND type = page`
- `space = INFRA AND created >= now("-30d")`

## Manual Testing

For development/testing, the server accepts JSON-RPC via stdin:

```bash
# Test basic functionality
make example

# Manual JSON requests
echo '{"jsonrpc":"2.0","id":1,"method":"tools/list"}' | ./mcp-atlassian-server
```

### Manual Tool Examples:
```bash
# Get Jira issue
echo '{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"get_issue","arguments":{"key":"PROJECT-123"}}}' | ./mcp-atlassian-server

# Search Confluence
echo '{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"search_confluence","arguments":{"query":"text ~ \"API\""}}}' | ./mcp-atlassian-server
```

## Troubleshooting

### Claude Desktop Integration Issues

1. **Check the config path**: 
   - macOS: `~/Library/Application Support/Claude/claude_desktop_config.json`
   - Windows: `%APPDATA%\Claude\claude_desktop_config.json`

2. **Verify absolute paths**: Use full paths to the executable or script

3. **Test manually first**: 
   ```bash
   ./mcp-atlassian-server
   # Should show: "MCP Atlassian server started, waiting for JSON-RPC requests..."
   ```

4. **Check environment variables**: Ensure `.env` file exists with correct values

5. **Restart Claude Desktop** after config changes

### API Authentication Issues

- Verify API token is valid and has proper permissions
- Check Jira/Confluence URLs (no trailing slashes)
- Ensure email matches the API token owner
- Only Confluence Cloud is supported (not Server/DC)

## Development

```bash
# Build and test
make build
make example

# Run with Docker
make docker

# Clean build artifacts  
make clean
```

## Docker Usage

### Building the Docker Image

```bash
# Build the image
docker build -t mcp-atlassian-server .

# Or using the Makefile
make docker
```

### Running with Docker

```bash
# Using environment file
docker run --rm -i --env-file .env mcp-atlassian-server

# Using inline environment variables
docker run --rm -i \
  -e JIRA_URL=https://your-domain.atlassian.net \
  -e JIRA_EMAIL=your-email@company.com \
  -e JIRA_TOKEN=your-api-token \
  -e CONFLUENCE_URL=https://your-domain.atlassian.net \
  mcp-atlassian-server

# For production deployment with restart policy
docker run -d --name mcp-atlassian \
  --restart unless-stopped \
  --env-file .env \
  mcp-atlassian-server
```

## File Structure

```
mcp-atlassian-server/
├── main.go                 # MCP server implementation
├── jira.go                # Jira API client
├── confluence.go          # Confluence API client  
├── go.mod                 # Go dependencies
├── Dockerfile             # Docker build
├── docker-compose.yml     # Docker compose
├── run-mcp-atlassian.sh   # Wrapper script for integration
├── env.example            # Environment template
├── examples.json          # Test requests
├── Makefile              # Build commands
└── README.md             # This file
``` 