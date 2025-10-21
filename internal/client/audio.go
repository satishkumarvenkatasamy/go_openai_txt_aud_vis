package client

import (
    "encoding/json"
    "errors"
    "fmt"
    "os"
    "strings"
    "time"
)

// AudioClient handles speech synthesis and audio transcription calls.
type AudioClient struct {
    base *BaseClient
}

// NewAudioClient constructs an AudioClient.
func NewAudioClient(cfg *Config) (*AudioClient, error) {
    base, err := NewBaseClient(cfg)
    if err != nil {
        return nil, err
    }
    return &AudioClient{base: base}, nil
}

// Close releases resources.
func (c *AudioClient) Close() error {
    if c.base == nil {
        return nil
    }
    return c.base.Close()
}

// Transcribe uploads audio for transcription and returns the decoded JSON response.
func (c *AudioClient) Transcribe(audioPath, model string, extra map[string]any, timeout time.Duration) (map[string]any, error) {
    if audioPath == "" {
        return nil, errors.New("audioPath must not be empty")
    }
    if _, err := os.Stat(audioPath); err != nil {
        return nil, fmt.Errorf("audio file not found: %w", err)
    }
    modelToUse := model
    if modelToUse == "" {
        modelToUse = "gpt-4o-transcribe"
    }

    fields := map[string]string{"model": modelToUse}
    for k, v := range extra {
        if v == nil {
            continue
        }
        fields[k] = fmt.Sprint(v)
    }

    files := map[string]string{"file": audioPath}
    body, err := c.base.PostMultipart("/v1/audio/transcriptions", fields, files, timeout)
    if err != nil {
        return nil, err
    }

    var decoded map[string]any
    if err := json.Unmarshal(body, &decoded); err != nil {
        return nil, fmt.Errorf("failed to decode transcription response: %w", err)
    }
    return decoded, nil
}

// GenerateSpeech converts text to speech and optionally writes it to disk.
func (c *AudioClient) GenerateSpeech(text, model, voice, format, outputPath string, extra map[string]any, timeout time.Duration) ([]byte, error) {
    if strings.TrimSpace(text) == "" {
        return nil, errors.New("text must not be empty")
    }
    modelToUse := model
    if modelToUse == "" {
        modelToUse = "gpt-4o-mini-tts"
    }
    voiceToUse := voice
    if voiceToUse == "" {
        voiceToUse = "alloy"
    }
    formatToUse := format
    if formatToUse == "" {
        formatToUse = "mp3"
    }

    payload := map[string]any{
        "model":  modelToUse,
        "input":  text,
        "voice":  voiceToUse,
        "format": formatToUse,
    }
    for k, v := range extra {
        payload[k] = v
    }

    body, err := c.base.PostJSON("/v1/audio/speech", payload, timeout)
    if err != nil {
        return nil, err
    }

    if outputPath != "" {
        if err := os.WriteFile(outputPath, body, 0o644); err != nil {
            return nil, fmt.Errorf("failed to write audio file: %w", err)
        }
    }
    return body, nil
}
