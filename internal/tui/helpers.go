package tui

import (
	"fmt"
	"strconv"
	"strings"

	"iruoy/wordsearch/internal/puzzle"
)

func parsePositiveInt(raw string, fallback int, label string) (int, error) {
	if strings.TrimSpace(raw) == "" {
		return fallback, nil
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value <= 0 {
		return 0, fmt.Errorf("%s must be a positive integer", label)
	}
	return value, nil
}

func formatPuzzleOutput(p *puzzle.Puzzle) string {
	if p == nil {
		return ""
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, "Raster: %dx%d\n", p.Grid.Rows, p.Grid.Cols)
	fmt.Fprintf(&sb, "Words: %d\n", len(p.Words))
	remaining := p.Remaining
	if remaining == "" {
		remaining = p.Grid.ExtractRemainingLetters()
	}
	fmt.Fprintf(&sb, "Remaining: %s\n", remaining)
	sb.WriteString("\n")
	sb.WriteString(p.Grid.String())
	sb.WriteString("\nPlacements:\n")
	for _, pl := range p.Placements {
		fmt.Fprintf(&sb, "  %s at (%d, %d) %s\n", pl.Word, pl.Row, pl.Col, pl.Direction)
	}
	return sb.String()
}
