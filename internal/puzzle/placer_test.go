package puzzle

import (
	"math/rand"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewPlacer(t *testing.T) {
	grid := NewGrid(10, 10)
	rng := rand.New(rand.NewSource(42))
	placer := NewPlacer(grid, rng)

	assert.NotNil(t, placer)
	assert.Equal(t, grid, placer.grid)
	assert.Equal(t, 100, placer.maxRetries)
}

func TestPlacer_PlaceWord(t *testing.T) {
	t.Run("successful placement", func(t *testing.T) {
		grid := NewGrid(10, 10)
		rng := rand.New(rand.NewSource(42))
		placer := NewPlacer(grid, rng)

		attempt, err := placer.PlaceWord("HELLO")
		assert.NoError(t, err)
		assert.True(t, attempt.Success)
		assert.Equal(t, "HELLO", attempt.Word)
		assert.GreaterOrEqual(t, attempt.Row, 0)
		assert.GreaterOrEqual(t, attempt.Col, 0)
	})

	t.Run("empty word", func(t *testing.T) {
		grid := NewGrid(10, 10)
		rng := rand.New(rand.NewSource(42))
		placer := NewPlacer(grid, rng)

		_, err := placer.PlaceWord("")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "empty word")
	})

	t.Run("word too long for grid", func(t *testing.T) {
		grid := NewGrid(3, 3)
		rng := rand.New(rand.NewSource(42))
		placer := NewPlacer(grid, rng)

		_, err := placer.PlaceWord("VERYLONGWORD")
		assert.Error(t, err)
	})

	t.Run("lowercase conversion", func(t *testing.T) {
		grid := NewGrid(10, 10)
		rng := rand.New(rand.NewSource(42))
		placer := NewPlacer(grid, rng)

		attempt, err := placer.PlaceWord("hello")
		assert.NoError(t, err)
		assert.Equal(t, "HELLO", attempt.Word)
	})
}

func TestPlacer_PlaceWordWithAnswerConstraints(t *testing.T) {
	grid := NewGrid(10, 10)
	rng := rand.New(rand.NewSource(42))

	// Pre-allocate answer
	err := AllocateAnswer(grid, "SECRET")
	assert.NoError(t, err)

	placer := NewPlacer(grid, rng)

	// Should still be able to place words around answer cells
	attempt, err := placer.PlaceWord("HELLO")
	assert.NoError(t, err)
	assert.True(t, attempt.Success)

	// Verify answer cells weren't overwritten
	answerCells := 0
	for r := 0; r < grid.Rows; r++ {
		for c := 0; c < grid.Cols; c++ {
			if grid.Cells[r][c].IsAnswer {
				answerCells++
			}
		}
	}
	assert.Equal(t, 6, answerCells)
}

func TestFillRemaining(t *testing.T) {
	t.Run("fill empty cells", func(t *testing.T) {
		grid := NewGrid(5, 5)
		rng := rand.New(rand.NewSource(42))

		// Place a word
		grid.PlaceWord("CAT", 0, 0, Right)

		FillRemaining(grid, rng)

		// All cells should have letters
		for r := 0; r < grid.Rows; r++ {
			for c := 0; c < grid.Cols; c++ {
				cell := &grid.Cells[r][c]
				assert.NotEqual(t, rune(0), cell.Letter)
				assert.GreaterOrEqual(t, cell.Letter, 'A')
				assert.LessOrEqual(t, cell.Letter, 'Z')
			}
		}
	})

	t.Run("preserve answer cells", func(t *testing.T) {
		grid := NewGrid(5, 5)
		rng := rand.New(rand.NewSource(42))

		// Allocate answer
		AllocateAnswer(grid, "HI")

		// Get answer positions before filling
		answerPositions := make(map[int]rune)
		for r := 0; r < grid.Rows; r++ {
			for c := 0; c < grid.Cols; c++ {
				if grid.Cells[r][c].IsAnswer {
					answerPositions[r*grid.Cols+c] = grid.Cells[r][c].Letter
				}
			}
		}

		FillRemaining(grid, rng)

		// Answer cells should be unchanged
		for pos, letter := range answerPositions {
			r := pos / grid.Cols
			c := pos % grid.Cols
			assert.Equal(t, letter, grid.Cells[r][c].Letter)
			assert.True(t, grid.Cells[r][c].IsAnswer)
		}
	})

	t.Run("preserve placed words", func(t *testing.T) {
		grid := NewGrid(5, 5)
		rng := rand.New(rand.NewSource(42))

		grid.PlaceWord("CAT", 0, 0, Right)

		// Remember word positions
		wordCells := []rune{'C', 'A', 'T'}

		FillRemaining(grid, rng)

		// Word should be preserved
		for i, expected := range wordCells {
			assert.Equal(t, expected, grid.Cells[0][i].Letter)
		}
	})
}
