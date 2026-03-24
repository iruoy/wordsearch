package puzzle

import (
	"fmt"
	"strings"
)

// Cell represents a single cell in the puzzle grid
type Cell struct {
	Letter   rune
	IsPlaced bool // true if this cell contains a word letter
	IsAnswer bool // true if this cell is part of the answer string
}

// Grid represents the puzzle grid
type Grid struct {
	Rows            int
	Cols            int
	Cells           [][]Cell
	AnswerPositions []int
}

// NewGrid creates a new empty grid with the specified dimensions
func NewGrid(rows, cols int) *Grid {
	backing := make([]Cell, rows*cols)
	cells := make([][]Cell, rows)
	for i := range cells {
		start := i * cols
		cells[i] = backing[start : start+cols]
	}
	return &Grid{
		Rows:            rows,
		Cols:            cols,
		Cells:           cells,
		AnswerPositions: nil,
	}
}

func normalizedWordRunes(word string) []rune {
	if word == "" {
		return nil
	}
	return []rune(strings.ToUpper(word))
}

func (g *Grid) canPlaceWordRunes(wordRunes []rune, row, col int, dir Direction) bool {
	if len(wordRunes) == 0 || !g.InBounds(row, col) {
		return false
	}

	dr, dc := dir.Delta()
	lastStep := len(wordRunes) - 1
	lastRow := row + lastStep*dr
	lastCol := col + lastStep*dc
	if !g.InBounds(lastRow, lastCol) {
		return false
	}

	r := row
	c := col
	for _, letter := range wordRunes {
		cell := &g.Cells[r][c]

		// Can't place over answer string cells
		if cell.IsAnswer {
			return false
		}

		// If cell already has a placed letter, it must match
		if cell.IsPlaced && cell.Letter != letter {
			return false
		}

		r += dr
		c += dc
	}

	return true
}

func (g *Grid) placeWordRunes(wordRunes []rune, row, col int, dir Direction) {
	dr, dc := dir.Delta()
	r := row
	c := col
	for _, letter := range wordRunes {
		g.Cells[r][c] = Cell{
			Letter:   letter,
			IsPlaced: true,
			IsAnswer: false,
		}
		r += dr
		c += dc
	}
}

// InBounds checks if the given position is within the grid boundaries
func (g *Grid) InBounds(row, col int) bool {
	return row >= 0 && row < g.Rows && col >= 0 && col < g.Cols
}

// Get returns the cell at the given position
func (g *Grid) Get(row, col int) (*Cell, error) {
	if !g.InBounds(row, col) {
		return nil, fmt.Errorf("position (%d, %d) out of bounds", row, col)
	}
	return &g.Cells[row][col], nil
}

// Set sets the cell at the given position
func (g *Grid) Set(row, col int, cell Cell) error {
	if !g.InBounds(row, col) {
		return fmt.Errorf("position (%d, %d) out of bounds", row, col)
	}
	g.Cells[row][col] = cell
	return nil
}

// CanPlaceWord checks if a word can be placed at the given position and direction
// without conflicting with answer string cells or existing words (unless letters match)
func (g *Grid) CanPlaceWord(word string, row, col int, dir Direction) bool {
	return g.canPlaceWordRunes(normalizedWordRunes(word), row, col, dir)
}

// PlaceWord places a word in the grid at the given position and direction
func (g *Grid) PlaceWord(word string, row, col int, dir Direction) error {
	wordRunes := normalizedWordRunes(word)
	if !g.canPlaceWordRunes(wordRunes, row, col, dir) {
		return fmt.Errorf("cannot place word %q at (%d, %d) direction %s", word, row, col, dir)
	}
	g.placeWordRunes(wordRunes, row, col, dir)
	return nil
}

// String returns a string representation of the grid
func (g *Grid) String() string {
	var sb strings.Builder
	for _, row := range g.Cells {
		for _, cell := range row {
			if cell.Letter == 0 {
				sb.WriteRune('.')
			} else {
				sb.WriteRune(cell.Letter)
			}
			sb.WriteRune(' ')
		}
		sb.WriteRune('\n')
	}
	return sb.String()
}

// ExtractAnswer extracts the answer string by reading answer cells left-to-right, top-to-bottom
func (g *Grid) ExtractAnswer() string {
	var sb strings.Builder
	if len(g.AnswerPositions) > 0 {
		sb.Grow(len(g.AnswerPositions))
		for _, pos := range g.AnswerPositions {
			r := pos / g.Cols
			c := pos % g.Cols
			cell := &g.Cells[r][c]
			if cell.Letter != 0 {
				sb.WriteRune(cell.Letter)
			}
		}
		return sb.String()
	}

	for r := 0; r < g.Rows; r++ {
		for c := 0; c < g.Cols; c++ {
			cell := &g.Cells[r][c]
			if cell.IsAnswer && cell.Letter != 0 {
				sb.WriteRune(cell.Letter)
			}
		}
	}
	return sb.String()
}

// ExtractRemainingLetters extracts letters not used by placed words.
// If answer positions exist, the remaining letters are those positions.
func (g *Grid) ExtractRemainingLetters() string {
	if len(g.AnswerPositions) > 0 {
		return g.ExtractAnswer()
	}

	var sb strings.Builder
	sb.Grow(g.Rows * g.Cols)
	for r := 0; r < g.Rows; r++ {
		for c := 0; c < g.Cols; c++ {
			cell := &g.Cells[r][c]
			if !cell.IsPlaced && cell.Letter != 0 {
				sb.WriteRune(cell.Letter)
			}
		}
	}
	return sb.String()
}

// Clone creates a deep copy of the grid
func (g *Grid) Clone() *Grid {
	clone := NewGrid(g.Rows, g.Cols)
	if len(g.AnswerPositions) > 0 {
		clone.AnswerPositions = append([]int(nil), g.AnswerPositions...)
	}
	for r := 0; r < g.Rows; r++ {
		copy(clone.Cells[r], g.Cells[r])
	}
	return clone
}
