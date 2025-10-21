> Go translation now lives under go/, mirroring the Python feature set via Resty-based clients
  and a CLI.

  - go/internal/client/base.go:33 adds BaseClient with API-key resolution (env vars or ~/
  openai.key), Resty client bootstrap, and shared JSON/multipart POST helpers with per-call
  timeouts.
  - go/internal/client/text.go:33, audio.go:35, vision.go:41 implement text generation, audio
  transcription/tts (with optional file output), and image generation with base64 decoding or
  URL passthrough.
  - go/cmd/openai-cli/main.go:15 provides a flag-driven CLI that routes --mode text|vision|
  audio requests to the new helpers, matching the Python workflow semantics.
  - go/go.mod:1 tracks the Go module (github.com/go-resty/resty/v2 dependency); README.md:93
  documents the relocated Java project and the new Go build/run commands.

  Did not run formatting or builds because Go toolchain (gofmt, go) isn’t available; no go.sum
  generated.

  Next steps:

  1. Install Go 1.21+, run go mod tidy and go build ./go/cmd/openai-cli to verify compilation.
  2. Optionally run gofmt -w go once the toolchain is present.
  3. Add unit tests around the Go clients if you need automated coverage.

