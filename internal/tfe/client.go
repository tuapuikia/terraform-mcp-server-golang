package tfe

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/tuapuikia/terraform-mcp-server-golang/internal/config"
)

type TFEClient struct {
	token      string
	address    string
	httpClient *http.Client
}

func NewClient(settings *config.Settings) *TFEClient {
	tr := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: settings.TFESkipTLSVerify},
	}
	return &TFEClient{
		token:   settings.TFEToken,
		address: strings.TrimSuffix(settings.TFEAddress, "/"),
		httpClient: &http.Client{
			Transport: tr,
			Timeout:   30 * time.Second,
		},
	}
}

func (c *TFEClient) request(method, path string, body interface{}, params url.Values) (map[string]interface{}, error) {
	if c.token == "" {
		return nil, fmt.Errorf("TFE_TOKEN is required for this operation")
	}

	fullURL := fmt.Sprintf("%s/api/v2/%s", c.address, strings.TrimPrefix(path, "/"))
	if params != nil {
		fullURL = fmt.Sprintf("%s?%s", fullURL, params.Encode())
	}

	var bodyReader *bytes.Reader
	if body != nil {
		jsonBody, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		bodyReader = bytes.NewReader(jsonBody)
	}

	var req *http.Request
	var err error
	if bodyReader != nil {
		req, err = http.NewRequest(method, fullURL, bodyReader)
	} else {
		req, err = http.NewRequest(method, fullURL, nil)
	}
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.token))
	req.Header.Set("Content-Type", "application/vnd.api+json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == 204 {
		return make(map[string]interface{}), nil
	}

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("TFE API error: %s", resp.Status)
	}

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return result, nil
}

func (c *TFEClient) ListOrganizations() (map[string]interface{}, error) {
	return c.request("GET", "organizations", nil, nil)
}

func (c *TFEClient) ListWorkspaces(orgName string) (map[string]interface{}, error) {
	path := fmt.Sprintf("organizations/%s/workspaces", url.PathEscape(orgName))
	return c.request("GET", path, nil, nil)
}

func (c *TFEClient) GetWorkspace(orgName, workspaceName string) (map[string]interface{}, error) {
	path := fmt.Sprintf("organizations/%s/workspaces/%s", url.PathEscape(orgName), url.PathEscape(workspaceName))
	return c.request("GET", path, nil, nil)
}

func (c *TFEClient) CreateWorkspace(orgName string, data map[string]interface{}) (map[string]interface{}, error) {
	path := fmt.Sprintf("organizations/%s/workspaces", url.PathEscape(orgName))
	body := map[string]interface{}{"data": data}
	return c.request("POST", path, body, nil)
}

func (c *TFEClient) DeleteWorkspace(workspaceID string) (map[string]interface{}, error) {
	path := fmt.Sprintf("workspaces/%s", url.PathEscape(workspaceID))
	return c.request("DELETE", path, nil, nil)
}

func (c *TFEClient) ListRuns(workspaceID string) (map[string]interface{}, error) {
	path := fmt.Sprintf("workspaces/%s/runs", url.PathEscape(workspaceID))
	return c.request("GET", path, nil, nil)
}

func (c *TFEClient) GetRun(runID string) (map[string]interface{}, error) {
	path := fmt.Sprintf("runs/%s", url.PathEscape(runID))
	return c.request("GET", path, nil, nil)
}

func (c *TFEClient) CreateRun(data map[string]interface{}) (map[string]interface{}, error) {
	body := map[string]interface{}{"data": data}
	return c.request("POST", "runs", body, nil)
}
