package client

import (
    "encoding/json"
    "errors"
    "strings"
    "time"
)

// TextClient focuses on /v1/responses interactions.
type TextClient struct {
    base *BaseClient
}

// NewTextClient constructs a TextClient with optional configuration.
func NewTextClient(cfg *Config) (*TextClient, error) {
    base, err := NewBaseClient(cfg)
    if err != nil {
        return nil, err
    }
    return &TextClient{base: base}, nil
}

// Close releases underlying resources.
func (c *TextClient) Close() error {
    if c.base == nil {
        return nil
    }
    return c.base.Close()
}

// GenerateText sends a prompt to the responses endpoint and returns coalesced text.
func (c *TextClient) GenerateText(model, prompt string, extra map[string]any, timeout time.Duration) (string, error) {
    if model == "" {
        return "", errors.New("model must not be empty")
    }
    if prompt == "" {
        return "", errors.New("prompt must not be empty")
    }

    payload := map[string]any{
        "model": model,
        "input": prompt,
    }
    for k, v := range extra {
        payload[k] = v
    }

    body, err := c.base.PostJSON("/v1/responses", payload, timeout)
    if err != nil {
        return "", err
    }

    text, err := extractText(body)
    if err != nil {
        // Fallback to raw payload when parsing fails.
        return string(body), nil
    }
    if text == "" {
        return string(body), nil
    }
    return text, nil
}

type responseOutput struct {
    Output  []struct {
        Content []struct {
            Type string `json:"type"`
            Text string `json:"text"`
        } `json:"content"`
    } `json:"output"`
    Choices []struct {
        Message struct {
            Content string `json:"content"`
        } `json:"message"`
    } `json:"choices"`
}

func extractText(body []byte) (string, error) {
    var decoded responseOutput
    if err := json.Unmarshal(body, &decoded); err != nil {
        return "", err
    }

    lines := make([]string, 0)
    for _, item := range decoded.Output {
        for _, segment := range item.Content {
            if segment.Type == "output_text" || segment.Type == "text" {
                if segment.Text != "" {
                    lines = append(lines, segment.Text)
                }
            }
        }
    }
    if len(lines) > 0 {
        return stringsJoin(lines, "\n"), nil
    }

    for _, choice := range decoded.Choices {
        if choice.Message.Content != "" {
            lines = append(lines, choice.Message.Content)
        }
    }
    return stringsJoin(lines, "\n"), nil
}

func stringsJoin(parts []string, sep string) string {
    switch len(parts) {
    case 0:
        return ""
    case 1:
        return parts[0]
    default:
        return strings.Join(parts, sep)
    }
}
