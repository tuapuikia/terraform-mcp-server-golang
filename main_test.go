package main

import (
	"testing"

	"github.com/tuapuikia/terraform-mcp-server-golang/internal/config"
	"github.com/tuapuikia/terraform-mcp-server-golang/internal/registry"
	"github.com/tuapuikia/terraform-mcp-server-golang/internal/tfe"
	"github.com/tuapuikia/terraform-mcp-server-golang/internal/tools"
	"github.com/mark3labs/mcp-go/server"
)

func TestToolRegistration(t *testing.T) {
	settings := config.Load()
	s := server.NewMCPServer("test", "0.1.0")

	registryClient := registry.NewClient(settings)
	tfeClient := tfe.NewClient(settings)

	tools.RegisterRegistryTools(s, registryClient)
	tools.RegisterTFETools(s, tfeClient)

	expectedTools := []string{
		"search_providers",
		"get_provider_details",
		"get_latest_provider_version",
		"search_modules",
		"get_provider_capabilities",
		"search_policies",
		"get_policy_details",
		"list_terraform_orgs",
		"list_workspaces",
		"create_workspace",
		"delete_workspace_safely",
		"list_runs",
		"create_run",
		"get_run_details",
	}

	registeredTools := s.ListTools()
	toolMap := make(map[string]bool)
	for _, tool := range registeredTools {
		toolMap[tool.Tool.Name] = true
	}

	for _, name := range expectedTools {
		if !toolMap[name] {
			t.Errorf("Expected tool %s not registered", name)
		}
	}
}
