package puzzle

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGrid_InBounds_Get_Set(t *testing.T) {
	grid := NewGrid(2, 2)

	assert.True(t, grid.InBounds(0, 0))
	assert.True(t, grid.InBounds(1, 1))
	assert.False(t, grid.InBounds(-1, 0))
	assert.False(t, grid.InBounds(0, -1))
	assert.False(t, grid.InBounds(2, 0))
	assert.False(t, grid.InBounds(0, 2))

	_, err := grid.Get(2, 0)
	assert.Error(t, err)

	err = grid.Set(0, 2, Cell{Letter: 'A'})
	assert.Error(t, err)

	cell := Cell{Letter: 'Z', IsPlaced: true}
	assert.NoError(t, grid.Set(1, 1, cell))

	got, err := grid.Get(1, 1)
	assert.NoError(t, err)
	assert.Equal(t, cell, *got)
}

func TestGrid_CanPlaceWord_AnswerCellBlocks(t *testing.T) {
	grid := NewGrid(3, 3)
	grid.Cells[1][1] = Cell{Letter: 'X', IsAnswer: true}

	ok := grid.CanPlaceWord("CAT", 1, 0, Right)
	assert.False(t, ok)
}

func TestGrid_CanPlaceWord_OverlapRules(t *testing.T) {
	grid := NewGrid(3, 3)
	assert.NoError(t, grid.PlaceWord("CAT", 0, 0, Right))

	assert.True(t, grid.CanPlaceWord("CAT", 0, 0, Right))
	assert.False(t, grid.CanPlaceWord("CAR", 0, 0, Right))
}

func TestGrid_PlaceWord_FailsOnConflict(t *testing.T) {
	grid := NewGrid(3, 3)
	assert.NoError(t, grid.PlaceWord("CAT", 0, 0, Right))

	err := grid.PlaceWord("CAR", 0, 0, Right)
	assert.Error(t, err)
}

func TestGrid_ExtractAnswer_UsesPositions(t *testing.T) {
	grid := NewGrid(2, 2)
	grid.Cells[0][0] = Cell{Letter: 'A'}
	grid.Cells[0][1] = Cell{Letter: 'B'}
	grid.Cells[1][0] = Cell{Letter: 'C'}
	grid.Cells[1][1] = Cell{Letter: 'D'}
	grid.AnswerPositions = []int{3, 0}

	assert.Equal(t, "DA", grid.ExtractAnswer())
}

func TestGrid_ExtractRemainingLetters_NoPositions(t *testing.T) {
	grid := NewGrid(2, 2)
	grid.Cells[0][0] = Cell{Letter: 'H', IsPlaced: true}
	grid.Cells[0][1] = Cell{Letter: 'I', IsPlaced: true}
	grid.Cells[1][0] = Cell{Letter: 'X'}
	grid.Cells[1][1] = Cell{Letter: 'Y'}

	assert.Equal(t, "XY", grid.ExtractRemainingLetters())
}

func TestGrid_ExtractRemainingLetters_WithPositions(t *testing.T) {
	grid := NewGrid(2, 2)
	grid.Cells[0][0] = Cell{Letter: 'A'}
	grid.Cells[0][1] = Cell{Letter: 'B'}
	grid.Cells[1][0] = Cell{Letter: 'C'}
	grid.Cells[1][1] = Cell{Letter: 'D'}
	grid.AnswerPositions = []int{1, 2}

	assert.Equal(t, "BC", grid.ExtractRemainingLetters())
}

func TestGrid_Clone(t *testing.T) {
	grid := NewGrid(2, 2)
	grid.Cells[0][0] = Cell{Letter: 'Q', IsPlaced: true}
	grid.AnswerPositions = []int{0, 3}

	clone := grid.Clone()
	assert.Equal(t, grid, clone)

	clone.Cells[0][0] = Cell{Letter: 'Z'}
	clone.AnswerPositions[0] = 2

	assert.Equal(t, 'Q', grid.Cells[0][0].Letter)
	assert.Equal(t, 0, grid.AnswerPositions[0])
}
