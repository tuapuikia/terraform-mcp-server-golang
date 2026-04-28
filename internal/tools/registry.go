package tools

import (
	"context"
	"fmt"
	"strings"

	"github.com/tuapuikia/terraform-mcp-server-golang/internal/registry"
	"github.com/tuapuikia/terraform-mcp-server-golang/internal/utils"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func RegisterRegistryTools(s *server.MCPServer, registryClient *registry.RegistryClient) {
	s.AddTool(mcp.NewTool("search_providers",
		mcp.WithDescription("Search for a provider document ID in the Terraform Registry."),
		mcp.WithString("provider_name", mcp.Required(), mcp.Description("The name of the provider")),
		mcp.WithString("provider_namespace", mcp.Description("The namespace of the provider (default: hashicorp)")),
		mcp.WithString("service_slug", mcp.Description("The service slug to filter by")),
		mcp.WithString("provider_document_type", mcp.Description("The document type (default: resources)")),
		mcp.WithString("provider_version", mcp.Description("The provider version (default: latest)")),
	), func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		providerName := request.GetString("provider_name", "")
		providerNamespace := request.GetString("provider_namespace", "hashicorp")
		serviceSlug := request.GetString("service_slug", "")
		providerDocumentType := request.GetString("provider_document_type", "resources")
		providerVersion := request.GetString("provider_version", "latest")

		if providerVersion == "latest" {
			v, err := registryClient.GetLatestProviderVersion(providerNamespace, providerName)
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			providerVersion = v
		}

		if utils.IsV2ProviderDocumentType(providerDocumentType) {
			return mcp.NewToolResultText(fmt.Sprintf("V2 documentation search for %s not fully implemented in this port yet.", providerDocumentType)), nil
		}

		data, err := registryClient.GetProviderData(providerNamespace, providerName, providerVersion)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		docs, ok := data["docs"].([]interface{})
		if !ok {
			return mcp.NewToolResultText("No documentation found"), nil
		}

		var results []string
		for _, d := range docs {
			doc := d.(map[string]interface{})
			if doc["language"] == "hcl" && doc["category"] == providerDocumentType {
				slug := doc["slug"].(string)
				if strings.Contains(strings.ToLower(slug), strings.ToLower(serviceSlug)) ||
					strings.Contains(strings.ToLower(fmt.Sprintf("%s_%s", providerName, slug)), strings.ToLower(serviceSlug)) {
					results = append(results, fmt.Sprintf("- providerDocID: %s\n  Title: %s\n  Category: %s", doc["id"], doc["title"], doc["category"]))
				}
			}
		}

		if len(results) == 0 {
			return mcp.NewToolResultText(fmt.Sprintf("No documentation found for service_slug '%s'", serviceSlug)), nil
		}

		return mcp.NewToolResultText("Available Documentation:\n\n" + strings.Join(results, "\n---\n")), nil
	})

	s.AddTool(mcp.NewTool("get_provider_details",
		mcp.WithDescription("Fetch detailed Terraform provider documentation using a document ID."),
		mcp.WithString("provider_doc_id", mcp.Required(), mcp.Description("The document ID")),
	), func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		providerDocID := request.GetString("provider_doc_id", "")
		data, err := registryClient.GetProviderDocs(providerDocID)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		content := "No content found"
		if d, ok := data["data"].(map[string]interface{}); ok {
			if a, ok := d["attributes"].(map[string]interface{}); ok {
				if c, ok := a["content"].(string); ok {
					content = c
				}
			}
		}

		return mcp.NewToolResultText(content), nil
	})

	s.AddTool(mcp.NewTool("get_latest_provider_version",
		mcp.WithDescription("Fetches the latest version of a Terraform provider from the public registry."),
		mcp.WithString("namespace", mcp.Required(), mcp.Description("The namespace")),
		mcp.WithString("name", mcp.Required(), mcp.Description("The name")),
	), func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		namespace := request.GetString("namespace", "")
		name := request.GetString("name", "")
		version, err := registryClient.GetLatestProviderVersion(namespace, name)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(version), nil
	})

	s.AddTool(mcp.NewTool("search_modules",
		mcp.WithDescription("Search for Terraform modules in the public registry."),
		mcp.WithString("module_query", mcp.Required(), mcp.Description("The search query")),
		mcp.WithNumber("current_offset", mcp.Description("The offset for pagination")),
	), func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		moduleQuery := request.GetString("module_query", "")
		currentOffset := int(request.GetFloat("current_offset", 0))

		data, err := registryClient.SearchModules(moduleQuery, currentOffset)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		modules, ok := data["modules"].([]interface{})
		if !ok || len(modules) == 0 {
			return mcp.NewToolResultText(fmt.Sprintf("No modules found for query: %s", moduleQuery)), nil
		}

		var results []string
		for _, m := range modules {
			mod := m.(map[string]interface{})
			results = append(results, fmt.Sprintf("- module_id: %s\n  Name: %s\n  Description: %s\n  Downloads: %v", mod["id"], mod["name"], mod["description"], mod["downloads"]))
		}

		return mcp.NewToolResultText(fmt.Sprintf("Available Terraform Modules for %s:\n\n", moduleQuery) + strings.Join(results, "\n---\n")), nil
	})

	s.AddTool(mcp.NewTool("get_provider_capabilities",
		mcp.WithDescription("Get the capabilities of a Terraform provider (resources, data sources, etc.)."),
		mcp.WithString("namespace", mcp.Required(), mcp.Description("The namespace")),
		mcp.WithString("name", mcp.Required(), mcp.Description("The name")),
		mcp.WithString("version", mcp.Description("The version (default: latest)")),
	), func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		namespace := request.GetString("namespace", "")
		name := request.GetString("name", "")
		version := request.GetString("version", "latest")

		if version == "latest" {
			v, err := registryClient.GetLatestProviderVersion(namespace, name)
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			version = v
		}

		data, err := registryClient.GetProviderData(namespace, name, version)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		docs, ok := data["docs"].([]interface{})
		if !ok {
			return mcp.NewToolResultText("No documentation found"), nil
		}

		capabilities := make(map[string]int)
		for _, d := range docs {
			doc := d.(map[string]interface{})
			if doc["language"] == "hcl" {
				cat := "other"
				if c, ok := doc["category"].(string); ok {
					cat = c
				}
				capabilities[cat]++
			}
		}

		res := fmt.Sprintf("Provider Capabilities: %s/%s (v%s)\n\n", namespace, name, version)
		for cat, count := range capabilities {
			res += fmt.Sprintf("- %s: %d available\n", strings.Title(strings.ReplaceAll(cat, "-", " ")), count)
		}

		return mcp.NewToolResultText(res), nil
	})

	s.AddTool(mcp.NewTool("search_policies",
		mcp.WithDescription("Search for Terraform policies in the public registry."),
		mcp.WithString("policy_query", mcp.Required(), mcp.Description("The search query")),
	), func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		policyQuery := request.GetString("policy_query", "")
		data, err := registryClient.SearchPolicies(policyQuery)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		policies, ok := data["data"].([]interface{})
		if !ok {
			return mcp.NewToolResultText(fmt.Sprintf("No policies found for query: %s", policyQuery)), nil
		}

		var results []string
		for _, p := range policies {
			pol := p.(map[string]interface{})
			attrs := pol["attributes"].(map[string]interface{})
			title := attrs["title"].(string)
			name := attrs["name"].(string)

			if strings.Contains(strings.ToLower(title), strings.ToLower(policyQuery)) ||
				strings.Contains(strings.ToLower(name), strings.ToLower(policyQuery)) {
				
				verID := ""
				if rel, ok := pol["relationships"].(map[string]interface{}); ok {
					if lv, ok := rel["latest-version"].(map[string]interface{}); ok {
						if links, ok := lv["links"].(map[string]interface{}); ok {
							if related, ok := links["related"].(string); ok {
								verID = strings.ReplaceAll(related, "/v2/", "")
							}
						}
					}
				}
				results = append(results, fmt.Sprintf("- terraform_policy_id: %s\n  Name: %s\n  Title: %s\n  Downloads: %v", verID, name, title, attrs["downloads"]))
			}
		}

		if len(results) == 0 {
			return mcp.NewToolResultText(fmt.Sprintf("No policies found for query: %s", policyQuery)), nil
		}

		return mcp.NewToolResultText(fmt.Sprintf("Matching Terraform Policies for %s:\n\n", policyQuery) + strings.Join(results, "\n---\n")), nil
	})

	s.AddTool(mcp.NewTool("get_policy_details",
		mcp.WithDescription("Fetch detailed Terraform policy documentation."),
		mcp.WithString("terraform_policy_id", mcp.Required(), mcp.Description("The policy ID")),
	), func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		policyID := request.GetString("terraform_policy_id", "")
		data, err := registryClient.GetPolicyDetails(policyID)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		readme := "No readme found"
		if d, ok := data["data"].(map[string]interface{}); ok {
			if a, ok := d["attributes"].(map[string]interface{}); ok {
				if r, ok := a["readme"].(string); ok {
					readme = r
				}
			}
		}

		res := fmt.Sprintf("## Policy details about %s\n\n%s", policyID, readme)
		return mcp.NewToolResultText(res), nil
	})
}
