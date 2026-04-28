package registry

import (
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/tuapuikia/terraform-mcp-server-golang/internal/config"
)

const DefaultPublicRegistryURL = "https://registry.terraform.io"

type RegistryClient struct {
	baseURL    string
	httpClient *http.Client
}

func NewClient(settings *config.Settings) *RegistryClient {
	tr := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: settings.TFESkipTLSVerify},
	}
	return &RegistryClient{
		baseURL: DefaultPublicRegistryURL,
		httpClient: &http.Client{
			Transport: tr,
			Timeout:   30 * time.Second,
		},
	}
}

func (c *RegistryClient) sendRegistryCall(method, uri, apiVersion string, params url.Values) (map[string]interface{}, error) {
	fullURL := fmt.Sprintf("%s/%s/%s", c.baseURL, apiVersion, strings.TrimPrefix(uri, "/"))
	if params != nil {
		fullURL = fmt.Sprintf("%s?%s", fullURL, params.Encode())
	}

	req, err := http.NewRequest(method, fullURL, nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("registry API error: %s", resp.Status)
	}

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return result, nil
}

func (c *RegistryClient) GetLatestProviderVersion(namespace, name string) (string, error) {
	uri := fmt.Sprintf("providers/%s/%s", url.PathEscape(namespace), url.PathEscape(name))
	data, err := c.sendRegistryCall("GET", uri, "v1", nil)
	if err != nil {
		return "", err
	}
	version, ok := data["version"].(string)
	if !ok {
		return "", fmt.Errorf("version not found in response")
	}
	return version, nil
}

func (c *RegistryClient) GetProviderDocs(docID string) (map[string]interface{}, error) {
	uri := fmt.Sprintf("provider-docs/%s", url.PathEscape(docID))
	return c.sendRegistryCall("GET", uri, "v2", nil)
}

func (c *RegistryClient) SearchModules(query string, offset int) (map[string]interface{}, error) {
	params := url.Values{}
	params.Set("offset", fmt.Sprintf("%d", offset))
	if query != "" {
		params.Set("q", query)
		return c.sendRegistryCall("GET", "modules/search", "v1", params)
	}
	return c.sendRegistryCall("GET", "modules", "v1", params)
}

func (c *RegistryClient) GetModuleDetails(moduleID string) (map[string]interface{}, error) {
	uri := fmt.Sprintf("modules/%s", url.PathEscape(moduleID))
	return c.sendRegistryCall("GET", uri, "v1", nil)
}

func (c *RegistryClient) SearchPolicies(query string) (map[string]interface{}, error) {
	params := url.Values{}
	params.Set("page[size]", "100")
	params.Set("include", "latest-version")
	return c.sendRegistryCall("GET", "policies", "v2", params)
}

func (c *RegistryClient) GetPolicyDetails(policyID string) (map[string]interface{}, error) {
	uri := fmt.Sprintf("policies/%s", url.PathEscape(strings.TrimPrefix(policyID, "/")))
	params := url.Values{}
	params.Set("include", "policies,policy-modules,policy-library")
	return c.sendRegistryCall("GET", uri, "v2", params)
}

func (c *RegistryClient) GetProviderData(namespace, name, version string) (map[string]interface{}, error) {
	uri := fmt.Sprintf("providers/%s/%s/%s", url.PathEscape(namespace), url.PathEscape(name), url.PathEscape(version))
	return c.sendRegistryCall("GET", uri, "v1", nil)
}
