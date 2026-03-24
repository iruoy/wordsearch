# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

This is a Go-based word search puzzle generator with a TUI (Terminal User Interface) and CLI interface. The project follows the [golang-standards/project-layout](https://github.com/golang-standards/project-layout).

## Development Commands

**Run the application:**
```bash
go run ./cmd/wordsearch
```

**Build the binary:**
```bash
go build -o wordsearch ./cmd/wordsearch
```

**Run with example words:**
```bash
go run ./cmd/wordsearch -wordsfile words.txt
```

**Run tests:**
```bash
go test ./...
```

**Run a specific test:**
```bash
go test -run TestName ./...
```

**Format code:**
```bash
go fmt ./...
```

## Code Structure

This project follows the standard Go project layout:

- `/cmd/wordsearch/` - Main application entry point
- `/internal/` - Private application code (not importable by external projects)
  - `/internal/puzzle/` - Core puzzle generation logic (grid, placer, validator, generator)
  - `/internal/worker/` - Worker pool for concurrent puzzle generation
  - `/internal/tui/` - Terminal UI using Bubble Tea framework
- `go.mod` - Go module definition (module: iruoy/wordsearch, Go 1.25.6)
