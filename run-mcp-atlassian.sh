#!/bin/bash

# MCP Atlassian Server Wrapper Script
# Place this script wherever convenient and update the path in Claude Desktop config

# Set the path to your MCP server directory
MCP_SERVER_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

# Change to server directory
cd "$MCP_SERVER_DIR"

# Load environment variables from .env file
if [ -f ".env" ]; then
    set -a
    source .env
    set +a
fi

# Execute the MCP server
exec ./mcp-atlassian-server 