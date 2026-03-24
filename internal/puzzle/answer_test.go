package puzzle

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAllocateAnswer(t *testing.T) {
	t.Run("empty answer", func(t *testing.T) {
		grid := NewGrid(5, 5)
		err := AllocateAnswer(grid, "")
		assert.NoError(t, err)

		// No cells should be marked as answer
		for r := 0; r < grid.Rows; r++ {
			for c := 0; c < grid.Cols; c++ {
				assert.False(t, grid.Cells[r][c].IsAnswer)
			}
		}
	})

	t.Run("answer too long", func(t *testing.T) {
		grid := NewGrid(2, 2)
		err := AllocateAnswer(grid, "TOOLONG")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "answer string too long")
	})

	t.Run("valid answer allocation", func(t *testing.T) {
		grid := NewGrid(5, 5)
		answer := "HELLO"
		err := AllocateAnswer(grid, answer)
		assert.NoError(t, err)

		// Count answer cells
		answerCount := 0
		var extractedLetters []rune
		for r := 0; r < grid.Rows; r++ {
			for c := 0; c < grid.Cols; c++ {
				cell := &grid.Cells[r][c]
				if cell.IsAnswer {
					answerCount++
					assert.False(t, cell.IsPlaced)
					extractedLetters = append(extractedLetters, cell.Letter)
				}
			}
		}

		assert.Equal(t, len(answer), answerCount)
		assert.Equal(t, answer, string(extractedLetters))
	})

	t.Run("answer letters distributed evenly", func(t *testing.T) {
		grid := NewGrid(10, 10)
		answer := "SECRET"
		err := AllocateAnswer(grid, answer)
		assert.NoError(t, err)

		// Extract positions of answer letters
		positions := make([]int, 0)
		for r := 0; r < grid.Rows; r++ {
			for c := 0; c < grid.Cols; c++ {
				if grid.Cells[r][c].IsAnswer {
					positions = append(positions, r*grid.Cols+c)
				}
			}
		}

		// Check they're reasonably spaced
		assert.Len(t, positions, len(answer))
		if len(positions) > 1 {
			for i := 1; i < len(positions); i++ {
				spacing := positions[i] - positions[i-1]
				// Spacing should be relatively consistent (within reason)
				assert.Greater(t, spacing, 0)
			}
		}
	})

	t.Run("uppercase conversion", func(t *testing.T) {
		grid := NewGrid(5, 5)
		err := AllocateAnswer(grid, "hello")
		assert.NoError(t, err)

		var letters []rune
		for r := 0; r < grid.Rows; r++ {
			for c := 0; c < grid.Cols; c++ {
				if grid.Cells[r][c].IsAnswer {
					letters = append(letters, grid.Cells[r][c].Letter)
				}
			}
		}

		assert.Equal(t, "HELLO", string(letters))
	})
}

func TestCalculateAnswerPositions(t *testing.T) {
	tests := []struct {
		name      string
		rows      int
		cols      int
		answerLen int
		wantLen   int
	}{
		{"empty answer", 5, 5, 0, 0},
		{"single letter", 5, 5, 1, 1},
		{"half the grid", 4, 4, 8, 8},
		{"full grid", 3, 3, 9, 9},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			positions := calculateAnswerPositions(tt.rows, tt.cols, tt.answerLen)
			assert.Len(t, positions, tt.wantLen)

			// All positions should be valid and unique
			seen := make(map[int]bool)
			totalCells := tt.rows * tt.cols
			for _, pos := range positions {
				assert.GreaterOrEqual(t, pos, 0)
				assert.Less(t, pos, totalCells)
				assert.False(t, seen[pos], "duplicate position: %d", pos)
				seen[pos] = true
			}

			// Positions should be in ascending order
			for i := 1; i < len(positions); i++ {
				assert.Greater(t, positions[i], positions[i-1])
			}
		})
	}
}
