package puzzle

import (
	"fmt"
)

// AllocateAnswer pre-allocates answer string letters in the grid
// This ensures that when non-word cells are read left-to-right, top-to-bottom,
// they spell out the answer string
func AllocateAnswer(grid *Grid, answer string) error {
	if answer == "" {
		return nil
	}

	answer = normalizeAnswer(answer)
	if answer == "" {
		return nil
	}
	answerRunes := []rune(answer)
	totalCells := grid.Rows * grid.Cols

	if len(answerRunes) > totalCells {
		return fmt.Errorf("answer string too long: %d letters, only %d cells available", len(answerRunes), totalCells)
	}

	// Calculate positions to evenly distribute answer letters
	positions := calculateAnswerPositions(grid.Rows, grid.Cols, len(answerRunes))
	grid.AnswerPositions = positions

	// Place answer letters at calculated positions
	for i, pos := range positions {
		row := pos / grid.Cols
		col := pos % grid.Cols

		grid.Cells[row][col] = Cell{
			Letter:   answerRunes[i],
			IsPlaced: false,
			IsAnswer: true,
		}
	}

	return nil
}

// calculateAnswerPositions returns cell positions (as linear indices) for answer letters
// distributed evenly across the grid
func calculateAnswerPositions(rows, cols, answerLen int) []int {
	totalCells := rows * cols
	if answerLen == 0 || answerLen > totalCells {
		return nil
	}

	positions := make([]int, answerLen)

	for i := range answerLen {
		positions[i] = i * totalCells / answerLen
	}

	return positions
}
