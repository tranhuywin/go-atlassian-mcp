.PHONY: build run docker clean test example

build:
	go build -o mcp-atlassian-server .

run:
	go run .

docker:
	docker-compose up --build

clean:
	rm -f mcp-atlassian-server

test:
	go test ./...

example: build
	@echo "Testing MCP server..."
	@echo "Initialize:"
	@echo '{"jsonrpc":"2.0","id":1,"method":"initialize"}' | ./mcp-atlassian-server
	@echo ""
	@echo "List tools:"
	@echo '{"jsonrpc":"2.0","id":2,"method":"tools/list"}' | ./mcp-atlassian-server 