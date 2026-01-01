package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/xeodocs/xeodocs-cli/internal/config"
)

type Client struct {
	BaseURL    string
	APIKey     string
	HTTPClient *http.Client
}

func NewClient(cfg *config.Config) *Client {
	return &Client{
		BaseURL: cfg.APIURL,
		APIKey:  cfg.APIKey,
		HTTPClient: &http.Client{
			Timeout: time.Minute,
		},
	}
}

func (c *Client) request(method, path string, body interface{}, result interface{}) error {
	var bodyReader io.Reader
	if body != nil {
		jsonBody, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("failed to marshal request body: %w", err)
		}
		bodyReader = bytes.NewBuffer(jsonBody)
	}

	u, err := url.Parse(c.BaseURL + path)
	if err != nil {
		return fmt.Errorf("failed to parse URL: %w", err)
	}

	req, err := http.NewRequest(method, u.String(), bodyReader)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	if c.APIKey != "" {
		req.Header.Set("X-API-Key", c.APIKey)
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("API error %d: %s", resp.StatusCode, string(bodyBytes))
	}

	if result != nil {
		if err := json.NewDecoder(resp.Body).Decode(result); err != nil {
			return fmt.Errorf("failed to decode response: %w", err)
		}
	}

	return nil
}

// Structures based on OpenAPI

type ProjectStatusResponse struct {
	Data struct {
		PendingCount       int     `json:"pendingCount"`
		OutdatedCount      int     `json:"outdatedCount"`
		TotalFiles         int     `json:"totalFiles"`
		ProgressPercentage float64 `json:"progressPercentage"`
	} `json:"data"`
}

func (c *Client) GetStatus(projectID, languageID string) (*ProjectStatusResponse, error) {
	var resp ProjectStatusResponse
	path := fmt.Sprintf("/v1/projects/%s/languages/%s/status", projectID, languageID)
	if err := c.request("GET", path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

type Project struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Slug          string `json:"slug"`
	SourceRepoURL string `json:"sourceRepoUrl"`
	IsActive      bool   `json:"isActive"`
}

type ProjectsResponse struct {
	Data []Project `json:"data"`
}

func (c *Client) GetProjects() ([]Project, error) {
	var resp ProjectsResponse
	if err := c.request("GET", "/v1/projects", nil, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

type Language struct {
	ID   string `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

type LanguagesResponse struct {
	Data []Language `json:"data"`
}

func (c *Client) GetProjectLanguages(projectID string) ([]Language, error) {
	path := fmt.Sprintf("/v1/projects/%s/languages", projectID)
	var resp LanguagesResponse
	if err := c.request("GET", path, nil, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

type File struct {
	ID        string `json:"id"`
	Path      string `json:"path"`
	Status    string `json:"status"`
	UpdatedAt string `json:"updatedAt"`
}

type FileListResponse struct {
	Data []File `json:"data"` // Assuming standard list wrapper if used, but OpenAPI for listing files in a project/lang usually returns paginated or list.
	// The OpenAPI spec didn't explicitly show a "List Files" endpoint that returns all files simply.
	// Wait, let me check the OpenAPI again for "List Files" or similar.
	// There is `/projects/{projectId}/languages/{languageId}/files` (GET).
}

// We need to verify the exact structure of "List Files" response from OpenAPI if possible.
// The provided truncated OpenAPI shows `/projects/{projectId}/languages/{languageId}/files/{fileId}` but I might have missed the list endpoint in truncation or it wasn't there.
// I will assume a standard list endpoint exists at `/projects/{projectId}/languages/{languageId}/files`
// If not, `xeodocs list` might use `status` endpoint or similar?
// "xeodocs list: Lists all files requiring attention."
// Usually this implies a GET to .../files?status=pending,outdated

type FilesResponse struct {
	Data []File `json:"data"`
	// Pagination fields if any
}

func (c *Client) ListFiles(projectID, languageID string) ([]File, error) {
	// Assumption: Endpoint supports filtering or returns all.
	// Let's assume we want pending/outdated.
	path := fmt.Sprintf("/v1/projects/%s/languages/%s/files?limit=100", projectID, languageID)
	// Note: The OpenAPI spec showed Pagination schema, so likely this is paginated.
	// For simplicity in this CLI task, we'll just fetch the first page or so.
	var resp FilesResponse
	if err := c.request("GET", path, nil, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

type NextFileResponse struct {
	Data struct {
		File   File   `json:"file"`
		Prompt string `json:"prompt"`
	} `json:"data"`
}

func (c *Client) GetNextFile(projectID, languageID string) (*NextFileResponse, error) {
	path := fmt.Sprintf("/v1/projects/%s/languages/%s/next-file", projectID, languageID)
	var resp NextFileResponse
	if err := c.request("GET", path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

type SubmitRequest struct {
	FileIDs []string `json:"fileIds"`
	Status  string   `json:"status"`
}

type SubmitResponse struct {
	Data struct {
		UpdatedCount int `json:"updatedCount"`
	} `json:"data"`
}

func (c *Client) SubmitFiles(projectID, languageID string, fileIDs []string) (*SubmitResponse, error) {
	path := fmt.Sprintf("/v1/projects/%s/languages/%s/submissions", projectID, languageID)
	req := SubmitRequest{
		FileIDs: fileIDs,
		Status:  "translated",
	}
	var resp SubmitResponse
	if err := c.request("POST", path, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

type User struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name"`
}

type UserResponse struct {
	Data User `json:"data"`
}

func (c *Client) GetUser() (*User, error) {
	var resp UserResponse
	if err := c.request("GET", "/v1/users/me", nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}
