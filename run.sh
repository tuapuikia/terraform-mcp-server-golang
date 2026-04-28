#!/bin/bash

# Run the Go MCP server
# Usage: ./run.sh [stdio|sse]

TRANSPORT=${1:-stdio}

cd terraform-mcp-server-golang

if [ "$TRANSPORT" == "sse" ]; then
    go run main.go -transport sse -port 8080
else
    go run main.go -transport stdio
fi
