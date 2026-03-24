package puzzle

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewPuzzle(t *testing.T) {
	words := []string{"CAT", "DOG"}
	answer := "secret"
	puzzle := NewPuzzle(10, 10, words, answer)

	assert.Equal(t, 10, puzzle.Grid.Rows)
	assert.Equal(t, 10, puzzle.Grid.Cols)
	assert.Equal(t, words, puzzle.Words)
	assert.Equal(t, "SECRET", puzzle.Answer)
	assert.Empty(t, puzzle.Placements)
}

func TestPuzzle_AddPlacement(t *testing.T) {
	puzzle := NewPuzzle(10, 10, []string{"CAT"}, "")
	assert.Empty(t, puzzle.Placements)

	puzzle.AddPlacement("CAT", 0, 0, Right)
	assert.Len(t, puzzle.Placements, 1)
	assert.Equal(t, "CAT", puzzle.Placements[0].Word)
	assert.Equal(t, 0, puzzle.Placements[0].Row)
	assert.Equal(t, 0, puzzle.Placements[0].Col)
	assert.Equal(t, Right, puzzle.Placements[0].Direction)
}

func TestPuzzle_Validate(t *testing.T) {
	t.Run("not all words placed", func(t *testing.T) {
		puzzle := NewPuzzle(5, 5, []string{"CAT", "DOG"}, "")
		puzzle.AddPlacement("CAT", 0, 0, Right)
		err := puzzle.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "not all words were placed")
	})

	t.Run("empty cells", func(t *testing.T) {
		puzzle := NewPuzzle(3, 3, []string{"CAT"}, "")
		puzzle.Grid.PlaceWord("CAT", 0, 0, Right)
		puzzle.AddPlacement("CAT", 0, 0, Right)
		err := puzzle.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "empty cell")
	})

	t.Run("answer mismatch", func(t *testing.T) {
		puzzle := NewPuzzle(3, 3, []string{"CAT"}, "HELLO")
		puzzle.Grid.PlaceWord("CAT", 0, 0, Right)
		puzzle.AddPlacement("CAT", 0, 0, Right)

		// Fill remaining cells with wrong letters
		for r := range 3 {
			for c := range 3 {
				if puzzle.Grid.Cells[r][c].Letter == 0 {
					puzzle.Grid.Cells[r][c].Letter = 'X'
				}
			}
		}

		err := puzzle.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "answer mismatch")
	})

	t.Run("valid puzzle", func(t *testing.T) {
		puzzle := NewPuzzle(3, 3, []string{"CAT"}, "ANSWER")
		puzzle.Grid.PlaceWord("CAT", 0, 0, Right)
		puzzle.AddPlacement("CAT", 0, 0, Right)

		// Fill remaining cells with answer letters and mark them as answer cells
		answerRunes := []rune("ANSWER")
		idx := 0
		for r := range 3 {
			for c := 0; c < 3; c++ {
				if puzzle.Grid.Cells[r][c].Letter == 0 {
					if idx < len(answerRunes) {
						puzzle.Grid.Cells[r][c] = Cell{
							Letter:   answerRunes[idx],
							IsPlaced: false,
							IsAnswer: true,
						}
						idx++
					}
				}
			}
		}

		err := puzzle.Validate()
		assert.NoError(t, err)
	})
}

func TestPuzzle_String(t *testing.T) {
	puzzle := NewPuzzle(5, 5, []string{"CAT"}, "SECRET")
	puzzle.AddPlacement("CAT", 0, 0, Right)

	str := puzzle.String()
	assert.Contains(t, str, "Raster")
	assert.Contains(t, str, "CAT")
	assert.Contains(t, str, "Placements")
}
