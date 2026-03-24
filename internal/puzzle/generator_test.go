package puzzle

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewGenerator(t *testing.T) {
	words := []string{"HELLO", "WORLD"}
	gen := NewGenerator(10, 10, words, "SECRET")

	assert.Equal(t, 10, gen.rows)
	assert.Equal(t, 10, gen.cols)
	assert.Equal(t, words, gen.words)
	assert.Equal(t, "SECRET", gen.answer)
	assert.NotNil(t, gen.rng)
}

func TestGenerator_Validate(t *testing.T) {
	tests := []struct {
		name      string
		rows      int
		cols      int
		words     []string
		answer    string
		wantError bool
		errText   string
	}{
		{
			name:      "valid parameters",
			rows:      10,
			cols:      10,
			words:     []string{"HELLO", "WORLD"},
			answer:    "SECRET",
			wantError: false,
		},
		{
			name:      "zero rows",
			rows:      0,
			cols:      10,
			words:     []string{"HELLO"},
			answer:    "",
			wantError: true,
			errText:   "invalid grid dimensions",
		},
		{
			name:      "zero cols",
			rows:      10,
			cols:      0,
			words:     []string{"HELLO"},
			answer:    "",
			wantError: true,
			errText:   "invalid grid dimensions",
		},
		{
			name:      "no words",
			rows:      10,
			cols:      10,
			words:     []string{},
			answer:    "",
			wantError: true,
			errText:   "no words provided",
		},
		{
			name:      "empty word",
			rows:      10,
			cols:      10,
			words:     []string{"HELLO", ""},
			answer:    "",
			wantError: true,
			errText:   "is empty",
		},
		{
			name:      "word too long",
			rows:      5,
			cols:      5,
			words:     []string{"VERYLONGWORD"},
			answer:    "",
			wantError: false,
		},
		{
			name:      "answer too long",
			rows:      5,
			cols:      5,
			words:     []string{"CAT"},
			answer:    "VERYLONGANSWERSTRINGTHATDOESNTFIT",
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gen := NewGenerator(tt.rows, tt.cols, tt.words, tt.answer)
			err := gen.validate()

			if tt.wantError {
				assert.Error(t, err)
				if tt.errText != "" {
					assert.Contains(t, err.Error(), tt.errText)
				}
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestGenerator_Generate(t *testing.T) {
	t.Run("successful generation without answer", func(t *testing.T) {
		gen := NewGenerator(15, 15, []string{"HELLO", "WORLD", "TEST", "CODE"}, "")

		puzzle, err := gen.Generate()
		assert.NoError(t, err)
		assert.NotNil(t, puzzle)

		// Verify all words were placed
		assert.Len(t, puzzle.Placements, 4)

		// Verify grid is fully filled
		for r := 0; r < puzzle.Grid.Rows; r++ {
			for c := 0; c < puzzle.Grid.Cols; c++ {
				assert.NotEqual(t, rune(0), puzzle.Grid.Cells[r][c].Letter)
			}
		}

		// Verify puzzle validates
		err = puzzle.Validate()
		assert.NoError(t, err)
	})

	t.Run("successful generation with answer", func(t *testing.T) {
		gen := NewGenerator(15, 15, []string{"HELLO", "WORLD", "TEST"}, "SECRET")

		puzzle, err := gen.Generate()
		assert.NoError(t, err)
		assert.NotNil(t, puzzle)

		// Verify answer is preserved
		extracted := puzzle.Grid.ExtractAnswer()
		assert.Equal(t, "SECRET", extracted)

		// Verify all words were placed
		assert.Len(t, puzzle.Placements, 3)

		// Verify puzzle validates
		err = puzzle.Validate()
		assert.NoError(t, err)
	})

	t.Run("invalid parameters", func(t *testing.T) {
		gen := NewGenerator(0, 0, []string{}, "")
		_, err := gen.Generate()
		assert.Error(t, err)
	})

	t.Run("large puzzle", func(t *testing.T) {
		words := []string{
			"ALGORITHM", "BINARY", "CODE", "DEBUG", "EXECUTE",
			"FUNCTION", "GIT", "HASH", "ITERATE", "JOIN",
		}
		gen := NewGenerator(20, 20, words, "PROGRAMMING")

		puzzle, err := gen.Generate()
		assert.NoError(t, err)
		assert.NotNil(t, puzzle)
		assert.Len(t, puzzle.Placements, len(words))

		extracted := puzzle.Grid.ExtractAnswer()
		assert.Equal(t, "PROGRAMMING", extracted)
	})
}
