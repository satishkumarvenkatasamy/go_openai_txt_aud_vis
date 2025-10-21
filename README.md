# go_openai_txt_aud_vis

## Overview

This repository hosts a small Go codebase that exercises the OpenAI Responses, Images, and Audio APIs. It was created to evaluate how **AI Recruiter 2.0** can infer knowledge graphs and call graphs from Go projects: the code intentionally keeps the surface area compact but representative, with clear dependencies between packages.

The repo includes:
- A flag-driven CLI in `cmd/openai-cli` that exposes text, vision, and audio workflows via a single binary.
- Reusable clients under `internal/client` that wrap the OpenAI HTTP endpoints using the Resty HTTP library.
- A minimal `go.mod` that pins Go 1.21 and the Resty dependency.

## Repository Layout

- `cmd/openai-cli/main.go` – entry point for the CLI; routes `--mode text|vision|audio` requests to the relevant client helpers.
- `internal/client/base.go` – shared HTTP wiring, API key resolution, and JSON/multipart helpers.
- `internal/client/text.go` – responses endpoint wrapper that coalesces text output.
- `internal/client/vision.go` – image generation wrapper with base64 decoding and optional file output.
- `internal/client/audio.go` – speech synthesis and transcription helpers.

The structure makes it straightforward to trace relationships between the CLI layer and the underlying clients when building automated code comprehension tools.

## Prerequisites

- Go 1.21 or newer.
- An OpenAI API key exported as `OPENAI_API_KEY`. Optionally set `OPENAI_API_KEY_PATH` to point at a file that stores the key (defaults to `~/openai.key`).

## Getting Started

Fetch dependencies and verify the module compiles:

```bash
go mod tidy
go build ./cmd/openai-cli
```

You can also run the CLI without building by using `go run`.

## Usage

All workflows are accessed through a single binary. The CLI requires the `--mode` flag to choose among text, vision, or audio flows. A few common examples:

### Text generation

```bash
go run ./cmd/openai-cli --mode text --model gpt-4o --prompt "Summarize the repo purpose."
```

`--model` is optional; it defaults to `gpt-4o` when omitted.

### Image generation (vision)

```bash
go run ./cmd/openai-cli \
  --mode vision \
  --prompt "A diagram showing knowledge graphs." \
  --size 1024x1024 \
  --response-format b64_json \
  --output-path output.png
```

- `--response-format url` returns signed URLs instead of base64 payloads.
- When `--output-path` is provided and the format is not `url`, the first image is written to disk.

### Audio workflows

Text-to-speech:

```bash
go run ./cmd/openai-cli \
  --mode audio \
  --text "This project helps AI Recruiter 2.0." \
  --voice alloy \
  --audio-format mp3 \
  --output-path speech.mp3
```

Audio transcription:

```bash
go run ./cmd/openai-cli \
  --mode audio \
  --audio-path path/to/input.wav
```

Provide either `--text` (for speech synthesis) or `--audio-path` (for transcription). Supplying both is not required.

## Configuration Notes

- All clients share the same base HTTP configuration defined in `internal/client/base.go`.
- Requests default to `https://api.openai.com` with a 200s timeout; override via the `Config` struct if you embed these clients elsewhere.
- The CLI does not persist state; it prints results to stdout and reports errors on stderr.

## For Graph Builders

- The CLI (`cmd/openai-cli/main.go`) depends directly on the three client types in `internal/client`.
- Each client embeds the shared `BaseClient`, giving a clear, single-level call graph that is ideal for automated analysis.
- The code uses standard library types plus `github.com/go-resty/resty/v2`, keeping the dependency graph simple for evaluation tooling.

## Next Steps

1. Install the Go toolchain (if not already present) and run `go test ./...` once tests are added.
2. Extend the CLI or clients with additional endpoints to broaden the graph for future experiments.
3. Add CI automation so AI Recruiter 2.0 can inspect build pipelines alongside source relationships.

