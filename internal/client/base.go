package client

import (
    "context"
    "fmt"
    "os"
    "path/filepath"
    "strings"
    "time"

    "github.com/go-resty/resty/v2"
)

const (
    defaultBaseURL = "https://api.openai.com"
    defaultTimeout = 200 * time.Second
)

// Config captures optional settings for constructing a BaseClient.
type Config struct {
    APIKey    string
    APIKeyPath string
    BaseURL   string
    Timeout   time.Duration
}

// BaseClient wraps a Resty client with shared authentication and helpers.
type BaseClient struct {
    client  *resty.Client
    timeout time.Duration
}

// NewBaseClient constructs a client with the supplied configuration.
func NewBaseClient(cfg *Config) (*BaseClient, error) {
    if cfg == nil {
        cfg = &Config{}
    }

    apiKey, err := resolveAPIKey(cfg.APIKey, cfg.APIKeyPath)
    if err != nil {
        return nil, err
    }

    baseURL := strings.TrimRight(cfg.BaseURL, "/")
    if baseURL == "" {
        baseURL = defaultBaseURL
    }

    timeout := cfg.Timeout
    if timeout == 0 {
        timeout = defaultTimeout
    }

    restyClient := resty.New()
    restyClient.SetBaseURL(baseURL)
    restyClient.SetAuthToken(apiKey)
    restyClient.SetTimeout(timeout)
    restyClient.SetRetryCount(0)

    return &BaseClient{
        client:  restyClient,
        timeout: timeout,
    }, nil
}

// PostJSON issues a POST with a JSON body and returns the raw response bytes.
func (c *BaseClient) PostJSON(endpoint string, payload any, timeout time.Duration) ([]byte, error) {
    req := c.client.R().SetHeader("Content-Type", "application/json")
    if payload != nil {
        req = req.SetBody(payload)
    }
    resp, err := c.executeWithTimeout(req, endpoint, timeout)
    if err != nil {
        return nil, err
    }
    return resp.Body(), nil
}

// PostMultipart issues a multipart/form-data POST for file uploads.
func (c *BaseClient) PostMultipart(endpoint string, fields map[string]string, files map[string]string, timeout time.Duration) ([]byte, error) {
    req := c.client.R()
    if len(fields) > 0 {
        req = req.SetFormData(fields)
    }
    if len(files) > 0 {
        req = req.SetFiles(files)
    }
    resp, err := c.executeWithTimeout(req, endpoint, timeout)
    if err != nil {
        return nil, err
    }
    return resp.Body(), nil
}

// Close is present for API parity; Resty does not require explicit shutdown.
func (c *BaseClient) Close() error {
    return nil
}

func (c *BaseClient) executeWithTimeout(req *resty.Request, endpoint string, timeout time.Duration) (*resty.Response, error) {
    ctx := context.Background()
    if timeout <= 0 {
        timeout = c.timeout
    }
    if timeout > 0 {
        var cancel context.CancelFunc
        ctx, cancel = context.WithTimeout(ctx, timeout)
        defer cancel()
    }
    req.SetContext(ctx)

    resp, err := req.Post(endpoint)
    if err != nil {
        return nil, err
    }
    if resp.IsError() {
        return nil, fmt.Errorf("openai api request failed (%d): %s", resp.StatusCode(), strings.TrimSpace(string(resp.Body())))
    }
    return resp, nil
}

func resolveAPIKey(explicitKey, apiKeyPath string) (string, error) {
    if key := strings.TrimSpace(explicitKey); key != "" {
        return key, nil
    }

    if envKey := strings.TrimSpace(os.Getenv("OPENAI_API_KEY")); envKey != "" {
        return envKey, nil
    }

    path := apiKeyPath
    if path == "" {
        if envPath := strings.TrimSpace(os.Getenv("OPENAI_API_KEY_PATH")); envPath != "" {
            path = envPath
        } else {
            home, err := os.UserHomeDir()
            if err != nil {
                return "", fmt.Errorf("unable to determine home directory: %w", err)
            }
            path = filepath.Join(home, "openai.key")
        }
    }

    contents, err := os.ReadFile(path)
    if err != nil {
        return "", fmt.Errorf("openai api key file not found: %s", path)
    }
    key := strings.TrimSpace(string(contents))
    if key == "" {
        return "", fmt.Errorf("openai api key file is empty: %s", path)
    }
    return key, nil
}
