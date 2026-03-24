package puzzle

import (
	"fmt"
	"strings"
)

// Placement represents a word placed in the grid
type Placement struct {
	Word      string
	Row       int
	Col       int
	Direction Direction
}

// Puzzle represents a complete word search puzzle
type Puzzle struct {
	Grid       *Grid
	Words      []string
	Answer     string
	Remaining  string
	Placements []Placement
}

// NewPuzzle creates a new puzzle with the given dimensions
func NewPuzzle(rows, cols int, words []string, answer string) *Puzzle {
	return &Puzzle{
		Grid:       NewGrid(rows, cols),
		Words:      words,
		Answer:     normalizeAnswer(answer),
		Remaining:  "",
		Placements: make([]Placement, 0),
	}
}

// AddPlacement records a word placement
func (p *Puzzle) AddPlacement(word string, row, col int, dir Direction) {
	p.Placements = append(p.Placements, Placement{
		Word:      word,
		Row:       row,
		Col:       col,
		Direction: dir,
	})
}

// Validate checks if the puzzle is valid
func (p *Puzzle) Validate() error {
	// Check all words were placed
	if len(p.Placements) != len(p.Words) {
		return fmt.Errorf("not all words were placed: %d/%d", len(p.Placements), len(p.Words))
	}

	// Check all grid cells are filled
	for r := 0; r < p.Grid.Rows; r++ {
		for c := 0; c < p.Grid.Cols; c++ {
			if p.Grid.Cells[r][c].Letter == 0 {
				return fmt.Errorf("empty cell at (%d, %d)", r, c)
			}
		}
	}

	// If answer string provided, verify it matches
	if p.Answer != "" {
		extracted := p.Grid.ExtractRemainingLetters()
		if extracted != p.Answer {
			return fmt.Errorf("answer mismatch: expected %q, got %q", p.Answer, extracted)
		}
	}

	return nil
}

// String returns a string representation of the puzzle
func (p *Puzzle) String() string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "Raster: %dx%d\n", p.Grid.Rows, p.Grid.Cols)
	fmt.Fprintf(&sb, "Words: %d\n", len(p.Words))
	fmt.Fprintf(&sb, "Words used: %d\n", len(p.Placements))
	remaining := p.Remaining
	if remaining == "" && p.Grid != nil {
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

func normalizeAnswer(answer string) string {
	if strings.TrimSpace(answer) == "" {
		return ""
	}
	answer = strings.ToUpper(answer)
	answer = strings.ReplaceAll(answer, " ", "")
	return answer
}
