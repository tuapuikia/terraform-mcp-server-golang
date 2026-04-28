package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/tuapuikia/terraform-mcp-server-golang/internal/config"
	"github.com/tuapuikia/terraform-mcp-server-golang/internal/registry"
	"github.com/tuapuikia/terraform-mcp-server-golang/internal/tfe"
	"github.com/tuapuikia/terraform-mcp-server-golang/internal/tools"
	"github.com/mark3labs/mcp-go/server"
)

func main() {
	transport := flag.String("transport", "stdio", "Transport mode (stdio or sse)")
	port := flag.Int("port", 8080, "Port for SSE transport")
	host := flag.String("host", "127.0.0.1", "Host for SSE transport")
	flag.Parse()

	settings := config.Load()

	s := server.NewMCPServer(
		"terraform-mcp-server",
		"0.1.0",
		server.WithInstructions("The Terraform MCP server provides tools for generating better Terraform code through registry integration and automating workflows via HCP Terraform/Enterprise APIs.\n\nALWAYS consult the MCP server before generating any Terraform code to retrieve latest provider documentation and constraints."),
	)

	registryClient := registry.NewClient(settings)
	tfeClient := tfe.NewClient(settings)

	tools.RegisterRegistryTools(s, registryClient)
	tools.RegisterTFETools(s, tfeClient)

	switch *transport {
	case "stdio":
		if err := server.ServeStdio(s); err != nil {
			log.Fatalf("Server error: %v", err)
		}
	case "sse":
		addr := fmt.Sprintf("%s:%d", *host, *port)
		fmt.Fprintf(os.Stderr, "Starting SSE server on %s\n", addr)
		sseServer := server.NewSSEServer(s)
		if err := sseServer.Start(addr); err != nil {
			log.Fatalf("Server error: %v", err)
		}
	default:
		log.Fatalf("Invalid transport: %s", *transport)
	}
}
