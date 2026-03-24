package puzzle

import (
	"fmt"
	"math/rand"
)

// PlacementAttempt represents a single attempt to place a word
type PlacementAttempt struct {
	Word      string
	Row       int
	Col       int
	Direction Direction
	Success   bool
}

// Placer handles word placement in the grid
type Placer struct {
	grid       *Grid
	maxRetries int
	rng        *rand.Rand
}

// NewPlacer creates a new placer with the given grid
func NewPlacer(grid *Grid, rng *rand.Rand) *Placer {
	if rng == nil {
		rng = rand.New(rand.NewSource(rand.Int63()))
	}
	return &Placer{
		grid:       grid,
		maxRetries: 100,
		rng:        rng,
	}
}

// PlaceWord attempts to place a word in the grid
// It tries random positions and directions up to maxRetries times
func (p *Placer) PlaceWord(word string) (*PlacementAttempt, error) {
	wordRunes := normalizedWordRunes(word)
	if len(wordRunes) == 0 {
		return nil, fmt.Errorf("empty word")
	}
	word = string(wordRunes)

	if len(wordRunes) > p.grid.Rows && len(wordRunes) > p.grid.Cols {
		return &PlacementAttempt{
			Word:    word,
			Success: false,
		}, fmt.Errorf("failed to place word %q after %d attempts", word, p.maxRetries)
	}

	for attempt := 0; attempt < p.maxRetries; attempt++ {
		// Try a random position
		row := p.rng.Intn(p.grid.Rows)
		col := p.rng.Intn(p.grid.Cols)

		// Shuffle directions for variety
		shuffledDirs := p.shuffleDirections()

		for _, dir := range shuffledDirs {
			if p.grid.canPlaceWordRunes(wordRunes, row, col, dir) {
				p.grid.placeWordRunes(wordRunes, row, col, dir)
				return &PlacementAttempt{
					Word:      word,
					Row:       row,
					Col:       col,
					Direction: dir,
					Success:   true,
				}, nil
			}
		}
	}

	return &PlacementAttempt{
		Word:    word,
		Success: false,
	}, fmt.Errorf("failed to place word %q after %d attempts", word, p.maxRetries)
}

// shuffleDirections randomly shuffles directions
func (p *Placer) shuffleDirections() [directionCount]Direction {
	shuffled := baseDirections

	p.rng.Shuffle(len(shuffled), func(i, j int) {
		shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
	})

	return shuffled
}

// FillRemaining fills all empty cells with random letters
// If answer cells exist, they keep their letters; only truly empty cells are filled
func FillRemaining(grid *Grid, rng *rand.Rand) {
	if rng == nil {
		rng = rand.New(rand.NewSource(rand.Int63()))
	}

	for r := 0; r < grid.Rows; r++ {
		for c := 0; c < grid.Cols; c++ {
			cell := &grid.Cells[r][c]
			if cell.Letter == 0 {
				// Generate random letter A-Z
				cell.Letter = rune('A' + rng.Intn(26))
			}
		}
	}
}
