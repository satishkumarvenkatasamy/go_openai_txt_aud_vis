package main

import (
    "encoding/json"
    "errors"
    "flag"
    "fmt"
    "os"
    "path/filepath"
    "strings"

    clientpkg "github.com/satishkumar/openai_txt_aud_vis/go/internal/client"
)

func main() {
    mode := flag.String("mode", "", "Mode to run: text, vision, or audio")
    model := flag.String("model", "", "Model identifier for the selected mode")
    prompt := flag.String("prompt", "", "Prompt for text and vision requests")
    size := flag.String("size", "1024x1024", "Image size when using vision mode")
    responseFormat := flag.String("response-format", "b64_json", "Vision response format (b64_json, url, png, jpeg, webp)")
    outputPath := flag.String("output-path", "", "Optional file path to save generated assets")
    text := flag.String("text", "", "Text input for audio speech synthesis")
    audioPath := flag.String("audio-path", "", "Audio file path for transcription")
    voice := flag.String("voice", "alloy", "Voice preset for text-to-speech")
    audioFormat := flag.String("audio-format", "mp3", "Audio format for text-to-speech")

    flag.Parse()

    if *mode == "" {
        exitWithError(errors.New("--mode is required"))
    }

    switch strings.ToLower(*mode) {
    case "text":
        if err := runText(*model, *prompt); err != nil {
            exitWithError(err)
        }
    case "vision":
        if err := runVision(*model, *prompt, *size, *responseFormat, *outputPath); err != nil {
            exitWithError(err)
        }
    case "audio":
        if err := runAudio(*model, *text, *audioPath, *voice, *audioFormat, *outputPath); err != nil {
            exitWithError(err)
        }
    default:
        exitWithError(fmt.Errorf("unsupported mode: %s", *mode))
    }
}

func runText(model, prompt string) error {
    if strings.TrimSpace(prompt) == "" {
        return errors.New("--prompt is required for text mode")
    }
    modelToUse := model
    if modelToUse == "" {
        modelToUse = "gpt-4o"
    }

    textClient, err := clientpkg.NewTextClient(nil)
    if err != nil {
        return err
    }
    defer textClient.Close()

    answer, err := textClient.GenerateText(modelToUse, prompt, nil, 0)
    if err != nil {
        return err
    }

    fmt.Println("Answer is:")
    fmt.Println(answer)
    return nil
}

func runVision(model, prompt, size, responseFormat, outputPath string) error {
    if strings.TrimSpace(prompt) == "" {
        return errors.New("--prompt is required for vision mode")
    }
    modelToUse := model
    if modelToUse == "" {
        modelToUse = "gpt-image-1"
    }

    visionClient, err := clientpkg.NewVisionClient(nil)
    if err != nil {
        return err
    }
    defer visionClient.Close()

    result, err := visionClient.GenerateImage(prompt, modelToUse, size, responseFormat, outputPath, nil, 0)
    if err != nil {
        return err
    }

    if len(result.Images) > 0 {
        if responseFormat == "url" {
            fmt.Printf("Received %d image URL(s)\n", len(result.Images))
            for _, urlBytes := range result.Images {
                fmt.Println(string(urlBytes))
            }
        } else if outputPath != "" {
            // File already written by client.
            fmt.Printf("Saved generated image to %s\n", resolvedPath(outputPath))
        } else {
            fmt.Printf("Received %d image payload(s) in-memory\n", len(result.Images))
        }
    } else {
        fmt.Println("Received response dictionary:")
        printJSON(result.Raw)
    }

    return nil
}

func runAudio(model, textValue, audioPath, voice, audioFormat, outputPath string) error {
    audioClient, err := clientpkg.NewAudioClient(nil)
    if err != nil {
        return err
    }
    defer audioClient.Close()

    if strings.TrimSpace(audioPath) != "" {
        modelToUse := model
        if modelToUse == "" {
            modelToUse = "gpt-4o-transcribe"
        }
        resp, err := audioClient.Transcribe(audioPath, modelToUse, nil, 0)
        if err != nil {
            return err
        }
        if text, ok := resp["text"].(string); ok && text != "" {
            fmt.Println("Transcription result:")
            fmt.Println(text)
        } else {
            fmt.Println("Transcription response:")
            printJSON(resp)
        }
        return nil
    }

    if strings.TrimSpace(textValue) != "" {
        modelToUse := model
        if modelToUse == "" {
            modelToUse = "gpt-4o-mini-tts"
        }
        format := audioFormat
        if format == "" {
            format = "mp3"
        }

        targetPath := outputPath
        if strings.TrimSpace(targetPath) == "" {
            targetPath = fmt.Sprintf("speech_output.%s", format)
            audioBytes, err := audioClient.GenerateSpeech(textValue, modelToUse, voice, format, "", nil, 0)
            if err != nil {
                return err
            }
            if err := os.WriteFile(targetPath, audioBytes, 0o644); err != nil {
                return fmt.Errorf("failed to write audio file: %w", err)
            }
            fmt.Printf("Saved generated speech to %s\n", resolvedPath(targetPath))
            return nil
        }

        if _, err := audioClient.GenerateSpeech(textValue, modelToUse, voice, format, targetPath, nil, 0); err != nil {
            return err
        }
        fmt.Printf("Saved generated speech to %s\n", resolvedPath(targetPath))
        return nil
    }

    return errors.New("provide either --audio-path (for transcription) or --text (for speech synthesis) in audio mode")
}

func printJSON(data any) {
    bytes, err := json.MarshalIndent(data, "", "  ")
    if err != nil {
        fmt.Println(data)
        return
    }
    fmt.Println(string(bytes))
}

func exitWithError(err error) {
    fmt.Fprintln(os.Stderr, "Error:", err)
    os.Exit(1)
}

func resolvedPath(path string) string {
    if filepath.IsAbs(path) {
        return path
    }
    abs, err := filepath.Abs(path)
    if err != nil {
        return path
    }
    return abs
}
