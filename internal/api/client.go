package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Client talks to FloMorphic API extension endpoints.
type Client struct {
	BaseURL    string
	Token      string
	HTTPClient *http.Client
}

func New(baseURL, token string) *Client {
	return &Client{
		BaseURL: strings.TrimRight(strings.TrimSpace(baseURL), "/"),
		Token:   strings.TrimSpace(token),
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// ExtensionRecord mirrors the FloMorphic extension row we create/read.
type ExtensionRecord struct {
	ID          string       `json:"id"`
	Kind        string       `json:"kind"`
	Type        string       `json:"type"`
	Name        string       `json:"name"`
	Description string       `json:"description"`
	PluginID    string       `json:"pluginId"`
	Install     InstallSpec  `json:"install"`
	CreatedAt   int64        `json:"createdAt"`
	UpdatedAt   int64        `json:"updatedAt"`
}

type InstallSpec struct {
	Runtime string   `json:"runtime,omitempty"`
	EnvFile string   `json:"envFile,omitempty"`
	Repo    string   `json:"repo,omitempty"`
	Ref     string   `json:"ref,omitempty"`
	Env     []EnvVar `json:"env,omitempty"`
}

type EnvVar struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type EnvResponse struct {
	Env      string `json:"env"`
	EnvFile  string `json:"envFile"`
	Cred     string `json:"cred"`
	PluginID string `json:"pluginId"`
}

type SyncResult struct {
	PluginID string `json:"pluginId"`
	Added    int    `json:"added"`
	Updated  int    `json:"updated"`
	Removed  int    `json:"removed"`
}

type envelope struct {
	Data  json.RawMessage `json:"data"`
	Error *errorBody      `json:"error"`
}

type errorBody struct {
	Message string `json:"message"`
	Code    int    `json:"code"`
}

// RegisterPlugin creates (or updates) an extension row and returns it with a server-assigned PluginID.
func (c *Client) RegisterPlugin(name, description, runtime string) (*ExtensionRecord, error) {
	if strings.TrimSpace(name) == "" {
		return nil, fmt.Errorf("name is required")
	}
	if runtime == "" || runtime == "cli" || runtime == "xgo" || runtime == "python" {
		// FloMorphic install runtimes: auto|go|node|docker. CLI/xgo/python are local-only.
		runtime = "auto"
	}
	body := ExtensionRecord{
		Kind:        "extension",
		Type:        "plugin",
		Name:        name,
		Description: description,
		Install: InstallSpec{
			Runtime: runtime,
			EnvFile: ".env.inflow",
		},
	}
	var out ExtensionRecord
	if err := c.doJSON(http.MethodPost, "/extension", body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// UpdatePlugin updates an existing extension by id (keeps PluginID).
func (c *Client) UpdatePlugin(id, name, description, runtime string) (*ExtensionRecord, error) {
	if strings.TrimSpace(id) == "" {
		return nil, fmt.Errorf("extension id is required")
	}
	if runtime == "" || runtime == "cli" || runtime == "xgo" || runtime == "python" {
		runtime = "auto"
	}
	body := ExtensionRecord{
		ID:          id,
		Kind:        "extension",
		Type:        "plugin",
		Name:        name,
		Description: description,
		Install: InstallSpec{
			Runtime: runtime,
			EnvFile: ".env.inflow",
		},
	}
	var out ExtensionRecord
	if err := c.doJSON(http.MethodPost, "/extension", body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// FetchEnv mints a credential and returns the dotenv content for the extension.
func (c *Client) FetchEnv(extensionID string) (*EnvResponse, error) {
	if strings.TrimSpace(extensionID) == "" {
		return nil, fmt.Errorf("extension id is required")
	}
	var out EnvResponse
	if err := c.doJSON(http.MethodGet, "/extension/id/"+extensionID+"/env", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Sync rebuilds palette rows from the live plugin's @actions.
func (c *Client) Sync(extensionID string) (*SyncResult, error) {
	if strings.TrimSpace(extensionID) == "" {
		return nil, fmt.Errorf("extension id is required")
	}
	var out SyncResult
	if err := c.doJSON(http.MethodPost, "/extension/id/"+extensionID+"/sync", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Get returns one extension by id.
func (c *Client) Get(extensionID string) (*ExtensionRecord, error) {
	var out ExtensionRecord
	if err := c.doJSON(http.MethodGet, "/extension/id/"+extensionID, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) doJSON(method, path string, body any, out any) error {
	if c.BaseURL == "" {
		return fmt.Errorf("FLOMORPHIC_API_URL is required")
	}
	var rdr io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		rdr = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, c.BaseURL+path, rdr)
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Accept", "application/json")
	if c.Token != "" {
		token := c.Token
		if !strings.HasPrefix(strings.ToLower(token), "bearer ") {
			token = "Bearer " + token
		}
		req.Header.Set("Authorization", token)
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("flomorphic api: %w", err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	var env envelope
	if err := json.Unmarshal(raw, &env); err != nil {
		return fmt.Errorf("flomorphic api: bad response (%d): %s", resp.StatusCode, truncate(string(raw), 200))
	}
	if env.Error != nil && env.Error.Message != "" {
		return fmt.Errorf("flomorphic api: %s (code %d)", env.Error.Message, env.Error.Code)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("flomorphic api: HTTP %d: %s", resp.StatusCode, truncate(string(raw), 200))
	}
	if out == nil || len(env.Data) == 0 || string(env.Data) == "null" {
		return nil
	}
	if err := json.Unmarshal(env.Data, out); err != nil {
		return fmt.Errorf("flomorphic api: decode data: %w", err)
	}
	return nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}
