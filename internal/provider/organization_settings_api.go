package provider

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"strings"
)

const organizationSettingsMediaType = "application/vnd.api+json"
const maxOrganizationSettingsResponseBytes = 1 << 20

type organizationSettingsAPI struct {
	endpoint  *url.URL
	token     string
	userAgent string
	client    *http.Client
}

type organizationSettings struct {
	DefaultProjectID        string
	ProjectLandingTab       string
	ManagedInCodeRepository string
	ManagedInCodeMode       string
	PrApplyMinRequirement   string
	ExecutionMode           string
	DefaultAgentPoolID      string
}

type organizationSettingsResponse struct {
	Data struct {
		ID            string                     `json:"id"`
		Attributes    map[string]json.RawMessage `json:"attributes"`
		Relationships map[string]struct {
			Data *struct {
				ID string `json:"id"`
			} `json:"data"`
		} `json:"relationships"`
	} `json:"data"`
}

type organizationSettingsAPIError struct {
	statusCode int
	body       []byte
}

func (e *organizationSettingsAPIError) Error() string {
	return fmt.Sprintf("Terrakube API returned %d %s", e.statusCode, http.StatusText(e.statusCode))
}

func newOrganizationSettingsAPI(endpoint, token, userAgent string, insecureTLS bool) (*organizationSettingsAPI, error) {
	baseURL, err := url.Parse(endpoint)
	if err != nil {
		return nil, fmt.Errorf("parsing Terrakube endpoint: %w", err)
	}
	if baseURL.Scheme == "" || baseURL.Host == "" {
		return nil, fmt.Errorf("Terrakube endpoint must include a scheme and host")
	}
	if baseURL.Scheme != "http" && baseURL.Scheme != "https" {
		return nil, fmt.Errorf("Terrakube endpoint scheme must be http or https")
	}

	client := &http.Client{
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	if insecureTLS {
		baseTransport, ok := http.DefaultTransport.(*http.Transport)
		if !ok {
			return nil, fmt.Errorf("insecure_http_client requires the default HTTP transport to be *http.Transport, got %T", http.DefaultTransport)
		}
		transport := baseTransport.Clone()
		if transport.TLSClientConfig == nil {
			transport.TLSClientConfig = &tls.Config{} //nolint:gosec // Explicitly requested by insecure_http_client.
		}
		transport.TLSClientConfig.InsecureSkipVerify = true //nolint:gosec // Explicitly requested by insecure_http_client.
		client.Transport = transport
	}

	return &organizationSettingsAPI{
		endpoint:  baseURL,
		token:     token,
		userAgent: userAgent,
		client:    client,
	}, nil
}

func (c *organizationSettingsAPI) read(ctx context.Context, organizationID string) (*organizationSettings, error) {
	if !uuidPattern.MatchString(organizationID) {
		return nil, fmt.Errorf("organization ID %q is not a UUID", organizationID)
	}
	requestURL := c.organizationURL(organizationID)
	query := requestURL.Query()
	query.Set("include", "defaultAgent")
	requestURL.RawQuery = query.Encode()

	request, err := c.newRequest(ctx, http.MethodGet, requestURL, nil)
	if err != nil {
		return nil, err
	}

	responseBody, err := c.do(request)
	if err != nil {
		return nil, err
	}

	var response organizationSettingsResponse
	if err := json.Unmarshal(responseBody, &response); err != nil {
		return nil, fmt.Errorf("decoding organization settings response: %w", err)
	}
	if response.Data.ID != organizationID {
		return nil, fmt.Errorf("organization settings response ID %q did not match requested organization %q", response.Data.ID, organizationID)
	}

	attributes := response.Data.Attributes
	defaultProjectID, err := organizationSettingString(attributes, "default_project_id", "")
	if err != nil {
		return nil, err
	}
	landingTab, err := organizationSettingString(attributes, "projectLandingTab", "overview")
	if err != nil {
		return nil, err
	}
	managedRepository, err := organizationSettingString(attributes, "managedInCodeRepository", "")
	if err != nil {
		return nil, err
	}
	managedMode, err := organizationSettingString(attributes, "managedInCodeMode", "warn")
	if err != nil {
		return nil, err
	}
	prApplyMinimum, err := organizationSettingString(attributes, "prApplyMinRequirement", "WRITE")
	if err != nil {
		return nil, err
	}
	executionMode, err := organizationSettingString(attributes, "executionMode", "remote")
	if err != nil {
		return nil, err
	}

	settings := &organizationSettings{
		DefaultProjectID:        defaultProjectID,
		ProjectLandingTab:       landingTab,
		ManagedInCodeRepository: managedRepository,
		ManagedInCodeMode:       managedMode,
		PrApplyMinRequirement:   prApplyMinimum,
		ExecutionMode:           executionMode,
	}
	if agent, ok := response.Data.Relationships["defaultAgent"]; ok && agent.Data != nil {
		settings.DefaultAgentPoolID = agent.Data.ID
	}

	return settings, nil
}

func (c *organizationSettingsAPI) update(ctx context.Context, organizationID string, attributes map[string]any, relationships map[string]any) error {
	if !uuidPattern.MatchString(organizationID) {
		return fmt.Errorf("organization ID %q is not a UUID", organizationID)
	}
	if len(attributes) == 0 && len(relationships) == 0 {
		return nil
	}

	data := map[string]any{
		"type": "organization",
		"id":   organizationID,
	}
	if len(attributes) > 0 {
		data["attributes"] = attributes
	}
	if len(relationships) > 0 {
		data["relationships"] = relationships
	}

	body, err := json.Marshal(map[string]any{"data": data})
	if err != nil {
		return fmt.Errorf("encoding organization settings update: %w", err)
	}

	request, err := c.newRequest(ctx, http.MethodPatch, c.organizationURL(organizationID), bytes.NewReader(body))
	if err != nil {
		return err
	}

	_, err = c.do(request)
	return err
}

func (c *organizationSettingsAPI) organizationURL(organizationID string) *url.URL {
	requestURL := *c.endpoint
	requestURL.Path = path.Join("/", requestURL.Path, "api", "v1", "organization", organizationID)
	requestURL.RawPath = ""
	requestURL.RawQuery = ""
	requestURL.Fragment = ""
	return &requestURL
}

func (c *organizationSettingsAPI) newRequest(ctx context.Context, method string, requestURL *url.URL, body io.Reader) (*http.Request, error) {
	request, err := http.NewRequestWithContext(ctx, method, requestURL.String(), body)
	if err != nil {
		return nil, fmt.Errorf("building organization settings request: %w", err)
	}
	request.Header.Set("Authorization", "Bearer "+c.token)
	request.Header.Set("User-Agent", c.userAgent)
	request.Header.Set("Accept", organizationSettingsMediaType)
	if method == http.MethodPatch {
		request.Header.Set("Content-Type", organizationSettingsMediaType)
	}
	return request, nil
}

func (c *organizationSettingsAPI) do(request *http.Request) ([]byte, error) {
	response, err := c.client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("sending organization settings request: %w", err)
	}
	defer response.Body.Close()

	limit := int64(maxErrorDetailBytes + 1)
	if response.StatusCode >= http.StatusOK && response.StatusCode < http.StatusMultipleChoices {
		limit = maxOrganizationSettingsResponseBytes + 1
	}
	responseBody, err := io.ReadAll(io.LimitReader(response.Body, limit))
	if err != nil {
		return nil, fmt.Errorf("reading organization settings response: %w", err)
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return nil, &organizationSettingsAPIError{statusCode: response.StatusCode, body: responseBody}
	}
	if int64(len(responseBody)) > maxOrganizationSettingsResponseBytes {
		return nil, fmt.Errorf("organization settings response exceeded %d bytes", maxOrganizationSettingsResponseBytes)
	}

	return responseBody, nil
}

func organizationSettingString(attributes map[string]json.RawMessage, name, defaultValue string) (string, error) {
	raw, ok := attributes[name]
	if !ok || bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
		return defaultValue, nil
	}

	var value string
	if err := json.Unmarshal(raw, &value); err != nil {
		return "", fmt.Errorf("decoding organization setting %q: %w", name, err)
	}
	return value, nil
}

func reportOrganizationSettingsError(diags interface {
	AddError(summary, detail string)
}, action string, err error) {
	var apiErr *organizationSettingsAPIError
	if errors.As(err, &apiErr) {
		diags.AddError(
			fmt.Sprintf("Error %s: %d %s", action, apiErr.statusCode, http.StatusText(apiErr.statusCode)),
			apiErrorDetail(apiErr.body),
		)
		return
	}

	diags.AddError(fmt.Sprintf("Error %s", action), strings.TrimSpace(err.Error()))
}
