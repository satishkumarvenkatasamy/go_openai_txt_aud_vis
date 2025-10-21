package client

import (
    "encoding/base64"
    "encoding/json"
    "errors"
    "fmt"
    "os"
    "time"
)

// VisionClient covers image generation workflows.
type VisionClient struct {
    base *BaseClient
}

// NewVisionClient constructs a VisionClient instance.
func NewVisionClient(cfg *Config) (*VisionClient, error) {
    base, err := NewBaseClient(cfg)
    if err != nil {
        return nil, err
    }
    return &VisionClient{base: base}, nil
}

// Close releases resources.
func (c *VisionClient) Close() error {
    if c.base == nil {
        return nil
    }
    return c.base.Close()
}

// ImageResult bundles the decoded image payloads alongside the raw response.
type ImageResult struct {
    Images [][]byte
    Raw    map[string]any
}

// GenerateImage creates an image based on the supplied prompt and options.
func (c *VisionClient) GenerateImage(prompt, model, size, responseFormat, outputPath string, extra map[string]any, timeout time.Duration) (*ImageResult, error) {
    if prompt == "" {
        return nil, errors.New("prompt must not be empty")
    }

    modelToUse := model
    if modelToUse == "" {
        modelToUse = "gpt-image-1"
    }
    sizeToUse := size
    if sizeToUse == "" {
        sizeToUse = "1024x1024"
    }
    formatToUse := responseFormat
    if formatToUse == "" {
        formatToUse = "b64_json"
    }

    payload := map[string]any{
        "model":  modelToUse,
        "prompt": prompt,
        "size":   sizeToUse,
    }

    switch formatToUse {
    case "b64_json", "url":
        payload["response_format"] = formatToUse
    case "png", "jpeg", "webp":
        payload["output_format"] = formatToUse
    default:
        return nil, fmt.Errorf("unsupported response format: %s", formatToUse)
    }

    for k, v := range extra {
        payload[k] = v
    }

    body, err := c.base.PostJSON("/v1/images/generations", payload, timeout)
    if err != nil {
        return nil, err
    }

    var raw map[string]any
    if err := json.Unmarshal(body, &raw); err != nil {
        return nil, fmt.Errorf("failed to decode image response: %w", err)
    }

    images := decodeImages(body, formatToUse)
    if outputPath != "" && formatToUse != "url" && len(images) > 0 {
        if err := os.WriteFile(outputPath, images[0], 0o644); err != nil {
            return nil, fmt.Errorf("failed to write image file: %w", err)
        }
    }

    return &ImageResult{Images: images, Raw: raw}, nil
}

type imageResponse struct {
    Data []struct {
        B64JSON string `json:"b64_json"`
        URL     string `json:"url"`
    } `json:"data"`
}

func decodeImages(body []byte, format string) [][]byte {
    var decoded imageResponse
    if err := json.Unmarshal(body, &decoded); err != nil {
        return nil
    }

    images := make([][]byte, 0, len(decoded.Data))
    for _, record := range decoded.Data {
        switch format {
        case "b64_json", "png", "jpeg", "webp":
            if record.B64JSON != "" {
                if bytes, err := base64.StdEncoding.DecodeString(record.B64JSON); err == nil {
                    images = append(images, bytes)
                }
            }
        case "url":
            if record.URL != "" {
                images = append(images, []byte(record.URL))
            }
        }
    }
    return images
}
