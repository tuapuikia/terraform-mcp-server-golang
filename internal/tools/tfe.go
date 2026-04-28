package tools

import (
	"context"
	"fmt"
	"strings"

	"github.com/tuapuikia/terraform-mcp-server-golang/internal/tfe"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func RegisterTFETools(s *server.MCPServer, tfeClient *tfe.TFEClient) {
	s.AddTool(mcp.NewTool("list_terraform_orgs",
		mcp.WithDescription("Fetches a list of all Terraform organizations."),
	), func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		data, err := tfeClient.ListOrganizations()
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		orgs, ok := data["data"].([]interface{})
		if !ok || len(orgs) == 0 {
			return mcp.NewToolResultText("No organizations found."), nil
		}

		var results []string
		for _, o := range orgs {
			org := o.(map[string]interface{})
			attrs := org["attributes"].(map[string]interface{})
			results = append(results, fmt.Sprintf("- Name: %v\n  Email: %v", attrs["name"], attrs["email"]))
		}

		return mcp.NewToolResultText("Terraform Organizations:\n\n" + strings.Join(results, "\n")), nil
	})

	s.AddTool(mcp.NewTool("list_workspaces",
		mcp.WithDescription("Search and list Terraform workspaces within a specified organization."),
		mcp.WithString("terraform_org_name", mcp.Required(), mcp.Description("The organization name")),
	), func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		orgName := request.GetString("terraform_org_name", "")
		data, err := tfeClient.ListWorkspaces(orgName)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		workspaces, ok := data["data"].([]interface{})
		if !ok || len(workspaces) == 0 {
			return mcp.NewToolResultText(fmt.Sprintf("No workspaces found in organization %s.", orgName)), nil
		}

		var results []string
		for _, w := range workspaces {
			ws := w.(map[string]interface{})
			attrs := ws["attributes"].(map[string]interface{})
			results = append(results, fmt.Sprintf("- ID: %v\n  Name: %v\n  Execution Mode: %v", ws["id"], attrs["name"], attrs["execution-mode"]))
		}

		return mcp.NewToolResultText(fmt.Sprintf("Workspaces in %s:\n\n", orgName) + strings.Join(results, "\n")), nil
	})

	s.AddTool(mcp.NewTool("create_workspace",
		mcp.WithDescription("Creates a new Terraform workspace in the specified organization."),
		mcp.WithString("terraform_org_name", mcp.Required(), mcp.Description("The organization name")),
		mcp.WithString("workspace_name", mcp.Required(), mcp.Description("The workspace name")),
		mcp.WithString("description", mcp.Description("The workspace description")),
		mcp.WithString("terraform_version", mcp.Description("The Terraform version")),
		mcp.WithString("execution_mode", mcp.Description("The execution mode (default: remote)")),
	), func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		orgName := request.GetString("terraform_org_name", "")
		workspaceName := request.GetString("workspace_name", "")
		description := request.GetString("description", "")
		terraformVersion := request.GetString("terraform_version", "")
		executionMode := request.GetString("execution_mode", "remote")

		attrs := map[string]interface{}{
			"name":           workspaceName,
			"description":    description,
			"execution-mode": executionMode,
		}
		if terraformVersion != "" {
			attrs["terraform-version"] = terraformVersion
		}

		data := map[string]interface{}{
			"type":       "workspaces",
			"attributes": attrs,
		}

		res, err := tfeClient.CreateWorkspace(orgName, data)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		wsID := ""
		if d, ok := res["data"].(map[string]interface{}); ok {
			wsID = d["id"].(string)
		}

		return mcp.NewToolResultText(fmt.Sprintf("Workspace created successfully: %s", wsID)), nil
	})

	s.AddTool(mcp.NewTool("delete_workspace_safely",
		mcp.WithDescription("Safely deletes a Terraform workspace by ID. (Ported as basic delete for now)"),
		mcp.WithString("workspace_id", mcp.Required(), mcp.Description("The workspace ID")),
	), func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		workspaceID := request.GetString("workspace_id", "")
		_, err := tfeClient.DeleteWorkspace(workspaceID)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(fmt.Sprintf("Workspace %s deleted successfully.", workspaceID)), nil
	})

	s.AddTool(mcp.NewTool("list_runs",
		mcp.WithDescription("List Terraform runs in a specific workspace."),
		mcp.WithString("terraform_org_name", mcp.Required(), mcp.Description("The organization name")),
		mcp.WithString("workspace_name", mcp.Required(), mcp.Description("The workspace name")),
	), func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		orgName := request.GetString("terraform_org_name", "")
		workspaceName := request.GetString("workspace_name", "")

		ws, err := tfeClient.GetWorkspace(orgName, workspaceName)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		wsID := ""
		if d, ok := ws["data"].(map[string]interface{}); ok {
			wsID = d["id"].(string)
		}

		data, err := tfeClient.ListRuns(wsID)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		runs, ok := data["data"].([]interface{})
		if !ok || len(runs) == 0 {
			return mcp.NewToolResultText(fmt.Sprintf("No runs found in workspace %s.", workspaceName)), nil
		}

		var results []string
		for _, r := range runs {
			run := r.(map[string]interface{})
			attrs := run["attributes"].(map[string]interface{})
			results = append(results, fmt.Sprintf("- ID: %v\n  Status: %v\n  Message: %v", run["id"], attrs["status"], attrs["message"]))
		}

		return mcp.NewToolResultText(fmt.Sprintf("Runs in %s:\n\n", workspaceName) + strings.Join(results, "\n")), nil
	})

	s.AddTool(mcp.NewTool("create_run",
		mcp.WithDescription("Creates a new Terraform run in the specified workspace."),
		mcp.WithString("terraform_org_name", mcp.Required(), mcp.Description("The organization name")),
		mcp.WithString("workspace_name", mcp.Required(), mcp.Description("The workspace name")),
		mcp.WithString("message", mcp.Description("The run message")),
	), func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		orgName := request.GetString("terraform_org_name", "")
		workspaceName := request.GetString("workspace_name", "")
		message := request.GetString("message", "Triggered via MCP")

		ws, err := tfeClient.GetWorkspace(orgName, workspaceName)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		wsID := ""
		if d, ok := ws["data"].(map[string]interface{}); ok {
			wsID = d["id"].(string)
		}

		data := map[string]interface{}{
			"type": "runs",
			"attributes": map[string]interface{}{
				"message": message,
			},
			"relationships": map[string]interface{}{
				"workspace": map[string]interface{}{
					"data": map[string]interface{}{
						"type": "workspaces",
						"id":   wsID,
					},
				},
			},
		}

		res, err := tfeClient.CreateRun(data)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		runID := ""
		if d, ok := res["data"].(map[string]interface{}); ok {
			runID = d["id"].(string)
		}

		return mcp.NewToolResultText(fmt.Sprintf("Run created successfully: %s", runID)), nil
	})

	s.AddTool(mcp.NewTool("get_run_details",
		mcp.WithDescription("Fetches detailed information about a specific Terraform run."),
		mcp.WithString("run_id", mcp.Required(), mcp.Description("The run ID")),
	), func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		runID := request.GetString("run_id", "")
		res, err := tfeClient.GetRun(runID)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		attrs := res["data"].(map[string]interface{})["attributes"].(map[string]interface{})
		return mcp.NewToolResultText(fmt.Sprintf("# Run: %s\n- Status: %v\n- Message: %v\n- Created At: %v", runID, attrs["status"], attrs["message"], attrs["created-at"])), nil
	})
}
