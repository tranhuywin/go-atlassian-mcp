FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY go.* ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o mcp-atlassian-server .

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /app

# Create non-root user
RUN addgroup -g 1001 appuser && \
    adduser -u 1001 -G appuser -s /bin/sh -D appuser

COPY --from=builder /app/mcp-atlassian-server .
RUN chown appuser:appuser mcp-atlassian-server && \
    chmod +x mcp-atlassian-server

USER appuser

# Environment variables that can be overridden
ENV JIRA_URL=""
ENV JIRA_EMAIL=""
ENV JIRA_TOKEN=""
ENV CONFLUENCE_URL=""

CMD ["./mcp-atlassian-server"] 