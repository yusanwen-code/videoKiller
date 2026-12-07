[English](README.md) | [中文](README.zh.md)

# Video Deduper

A smart desktop tool for finding and cleaning up duplicate videos. Built with Go + Wails v3 + React + TypeScript + SQLite.

## Features

- **Directory scanning** — recursively scan folders for video files and extract metadata (duration, resolution, bitrate, codec, FPS).
- **Perceptual hashing** — generate pHash fingerprints from video frames to detect near-duplicate content across different resolutions/encodings.
- **Duplicate grouping** — cluster duplicate videos into groups with similarity scores.
- **Smart recommendations** — recommend which copies to delete based on quality, file size, codec, and resolution; prefer keeping the best version.
- **Soft delete** — move videos to a local `.video-deduper-trash` folder instead of permanent deletion; restore or empty trash at any time.
- **SQLite storage** — all scan history, fingerprints, groups, and settings are stored locally.

## Tech Stack

| Layer | Technology |
|-------|------------|
| Backend | Go 1.22+ |
| Desktop shell | Wails v3 (alpha.6) |
| Frontend | React 18 + TypeScript + Vite |
| Styling | Tailwind CSS + Headless UI |
| State | Zustand |
| Dependency injection | Google Wire |
| ORM / DB | GORM + SQLite |
| Code generation | GORM-Gen |

## Requirements

- [Go](https://go.dev/dl/) 1.22+
- [Node.js](https://nodejs.org/) + npm
- [ffmpeg](https://ffmpeg.org/download.html) / ffprobe — used for video metadata extraction, frame extraction, and thumbnail generation

On macOS you can install ffmpeg with Homebrew:

```bash
brew install ffmpeg
```

## Build

```bash
# Full production build (frontend + Go binary)
./build.sh

# Run the built binary
./run.sh
```

The compiled binary is written to `bin/video-deduper`.

## Development

On a fresh checkout, install the frontend dependencies and build the assets once. The Go app embeds `frontend/dist`, so this also prepares the checkout for the Go tests below.

```bash
(cd frontend && npm ci && npm run build)
```

Then run the frontend dev server and the desktop app in separate terminals:

```bash
# Terminal 1 — frontend dev server
./dev-frontend.sh
# Opens http://localhost:34115

# Terminal 2 — Go backend with embedded frontend assets
./dev-backend.sh
```

The Vite server previews the UI in a browser without Wails Go bindings. To test changes inside the desktop app, rebuild the frontend with `(cd frontend && npm run build)` and restart `./dev-backend.sh`.

### Useful commands

```bash
# Run Go tests
go test ./...

# Run a single test
go test -run TestName ./internal/matcher

# Regenerate Wire DI code
wire ./wire

# Regenerate GORM-Gen query code
go run ./tools/gen

# Type-check frontend
cd frontend && npm run lint
```

## Project Structure

```
videoKiller/
├── cmd/deduper/          # Go application entry point
├── frontend/             # React + TypeScript frontend
├── internal/
│   ├── api/              # Wails binding surface
│   ├── service/          # Business logic orchestration
│   ├── storage/          # GORM repositories + SQLite
│   ├── scanner/          # Directory scanning + metadata extraction
│   ├── fingerprint/      # Frame extraction + pHash generation
│   ├── matcher/          # Fingerprint comparison + duplicate clustering
│   ├── recommender/      # Delete/recommendation scoring
│   ├── models/           # GORM entities and DTOs
│   ├── interfaces/       # All service/repository interfaces
│   └── utils/            # Utility functions
├── wire/                 # Wire DI configuration
├── tools/gen/            # GORM-Gen code generator
├── build.sh              # Full production build
├── dev-backend.sh        # Run backend only
├── dev-frontend.sh       # Run frontend dev server
└── run.sh                # Run production binary
```

This project follows a strict **single-file protocol**: one exported function, method, struct, or interface per Go file, with file names in lowercase snake_case. See `video_deduper_tech_spec_v4.md` for the full specification.

## License

MIT
