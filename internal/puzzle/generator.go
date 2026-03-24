package puzzle

import (
	"fmt"
	"math/rand"
	"runtime"
	"sort"
	"sync"
)

// Generator orchestrates puzzle generation
type Generator struct {
	rows   int
	cols   int
	words  []string
	answer string
	rng    *rand.Rand
}

type candidate struct {
	selected []string
	attempts []PlacementAttempt
	included []bool
	count    int
}

// NewGenerator creates a new puzzle generator
func NewGenerator(rows, cols int, words []string, answer string) *Generator {
	return &Generator{
		rows:   rows,
		cols:   cols,
		words:  words,
		answer: answer,
		rng:    rand.New(rand.NewSource(rand.Int63())),
	}
}

// Generate creates a complete word search puzzle
func (g *Generator) Generate() (*Puzzle, error) {
	// Validate inputs
	if err := g.validate(); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	// Create new puzzle
	puzzle := NewPuzzle(g.rows, g.cols, g.words, g.answer)

	// Step 1: Pre-allocate answer string positions
	if g.answer != "" {
		if err := AllocateAnswer(puzzle.Grid, g.answer); err != nil {
			return nil, fmt.Errorf("failed to allocate answer: %w", err)
		}
	}

	// Step 2: Select and place the most words possible
	selectedWords, attempts, err := g.selectPlaceableWords(puzzle.Grid)
	if err != nil {
		return nil, fmt.Errorf("failed to place words: %w", err)
	}
	puzzle.Words = selectedWords

	// Record placements
	for _, attempt := range attempts {
		if err := puzzle.Grid.PlaceWord(attempt.Word, attempt.Row, attempt.Col, attempt.Direction); err != nil {
			return nil, fmt.Errorf("failed to apply placement for word %q: %w", attempt.Word, err)
		}
		puzzle.AddPlacement(attempt.Word, attempt.Row, attempt.Col, attempt.Direction)
	}

	// Step 3: Fill remaining cells with random letters
	FillRemaining(puzzle.Grid, g.rng)

	// Step 4: Solve remaining letters
	puzzle.Remaining = puzzle.Grid.ExtractRemainingLetters()

	// Step 5: Validate final puzzle
	if err := puzzle.Validate(); err != nil {
		return nil, fmt.Errorf("puzzle validation failed: %w", err)
	}

	return puzzle, nil
}

// selectPlaceableWords chooses a large subset of words that can be placed.
// It maximizes the count of placed words, and for ties prefers earlier (more popular)
// words by input order.
func (g *Generator) selectPlaceableWords(grid *Grid) ([]string, []PlacementAttempt, error) {
	n := len(g.words)
	if n == 0 {
		return nil, nil, fmt.Errorf("no words provided")
	}
	best := candidate{
		selected: []string{},
		attempts: nil,
		included: make([]bool, n),
		count:    0,
	}

	strategies := g.buildOrderingStrategies(n)
	candidates := g.evaluateStrategies(grid, strategies)
	for _, cand := range candidates {
		if g.betterCandidate(cand, best) {
			best = cand
		}
	}

	return best.selected, best.attempts, nil
}

func (g *Generator) evaluateStrategies(grid *Grid, strategies [][]int) []candidate {
	candidates := make([]candidate, len(strategies))
	if len(strategies) == 0 {
		return candidates
	}

	seeds := make([]int64, len(strategies))
	for i := range seeds {
		seeds[i] = g.rng.Int63()
	}

	eval := func(idx int) {
		clone := grid.Clone()
		placer := NewPlacer(clone, rand.New(rand.NewSource(seeds[idx])))
		selected, attempts, included := g.placeMaxWordsWithOrder(placer, strategies[idx])
		candidates[idx] = candidate{
			selected: selected,
			attempts: attempts,
			included: included,
			count:    len(attempts),
		}
	}

	workers := min(len(strategies), runtime.GOMAXPROCS(0))
	if workers <= 1 {
		for i := range strategies {
			eval(i)
		}
		return candidates
	}

	jobs := make(chan int)
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for idx := range jobs {
				eval(idx)
			}
		})
	}

	for i := range strategies {
		jobs <- i
	}
	close(jobs)
	wg.Wait()

	return candidates
}

func (g *Generator) buildOrderingStrategies(n int) [][]int {
	base := make([]int, n)
	for i := range n {
		base[i] = i
	}

	// Popularity order (as-is)
	orders := [][]int{append([]int(nil), base...)}

	// Length-descending (stable by popularity)
	lengthDesc := append([]int(nil), base...)
	sort.SliceStable(lengthDesc, func(i, j int) bool {
		return len(g.words[lengthDesc[i]]) > len(g.words[lengthDesc[j]])
	})
	orders = append(orders, lengthDesc)

	// Length-ascending (stable by popularity)
	lengthAsc := append([]int(nil), base...)
	sort.SliceStable(lengthAsc, func(i, j int) bool {
		return len(g.words[lengthAsc[i]]) < len(g.words[lengthAsc[j]])
	})
	orders = append(orders, lengthAsc)

	// A couple random shuffles to explore other orderings
	for i := 0; i < 2; i++ {
		shuffled := append([]int(nil), base...)
		g.rng.Shuffle(len(shuffled), func(a, b int) {
			shuffled[a], shuffled[b] = shuffled[b], shuffled[a]
		})
		orders = append(orders, shuffled)
	}

	return orders
}

func (g *Generator) placeMaxWordsWithOrder(placer *Placer, order []int) ([]string, []PlacementAttempt, []bool) {
	selected := make([]string, 0, len(order))
	attempts := make([]PlacementAttempt, 0, len(order))
	included := make([]bool, len(g.words))

	for _, idx := range order {
		word := g.words[idx]
		attempt, err := placer.PlaceWord(word)
		if err != nil || attempt == nil || !attempt.Success {
			continue
		}
		selected = append(selected, word)
		attempts = append(attempts, *attempt)
		included[idx] = true
	}

	return selected, attempts, included
}

func (g *Generator) betterCandidate(a, b candidate) bool {
	if a.count > b.count {
		return true
	}
	if a.count < b.count {
		return false
	}

	for i := 0; i < len(a.included) && i < len(b.included); i++ {
		if a.included[i] == b.included[i] {
			continue
		}
		return a.included[i]
	}

	return false
}

// validate checks if generation parameters are valid
func (g *Generator) validate() error {
	if g.rows <= 0 || g.cols <= 0 {
		return fmt.Errorf("invalid grid dimensions: %dx%d", g.rows, g.cols)
	}

	if len(g.words) == 0 {
		return fmt.Errorf("no words provided")
	}

	// Check for empty or invalid words
	filtered := make([]string, 0, len(g.words))
	for i, word := range g.words {
		if len(word) == 0 {
			return fmt.Errorf("word %d is empty", i)
		}
		if len(word) > g.rows && len(word) > g.cols {
			continue
		}
		filtered = append(filtered, word)
	}

	g.words = filtered

	// If answer provided, check capacity
	if normalizeAnswer(g.answer) != "" {
		totalCells := g.rows * g.cols
		answerLen := len([]rune(normalizeAnswer(g.answer)))
		if answerLen > totalCells {
			return fmt.Errorf("answer too long for grid: %d letters, %d cells", answerLen, totalCells)
		}
	}

	return nil
}
