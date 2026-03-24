package generate

import (
	"context"
	"fmt"
	"runtime"
	"sync"

	"iruoy/wordsearch/internal/puzzle"
)

// Options configures puzzle generation.
type Options struct {
	Attempts int
	Rows     int
	Cols     int
	Words    []string
	Answer   string
}

// Progress represents progress information from an attempt.
type Progress struct {
	Attempt int
	Done    bool
	Message string
}

type result struct {
	puzzle *puzzle.Puzzle
	err    error
}

// Run starts concurrent puzzle generation and returns the best successful puzzle.
func Run(ctx context.Context, opts Options, progressChan chan<- Progress) (*puzzle.Puzzle, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	workers := max(opts.Attempts, 1)
	workers = min(workers, runtime.GOMAXPROCS(0))

	resultChan := make(chan result, workers)
	attemptChan := make(chan int)
	var wg sync.WaitGroup

	for i := 0; i < workers; i++ {
		wg.Go(func() {
			for {
				select {
				case <-ctx.Done():
					return
				case attemptID, ok := <-attemptChan:
					if !ok {
						return
					}
					runAttempt(ctx, attemptID, opts, resultChan, progressChan)
				}
			}
		})
	}

	go func() {
		defer close(attemptChan)
		for i := 0; i < opts.Attempts; i++ {
			select {
			case <-ctx.Done():
				return
			case attemptChan <- i + 1:
			}
		}
	}()

	go func() {
		wg.Wait()
		close(resultChan)
	}()

	var bestPuzzle *puzzle.Puzzle
	bestWordCount := -1
	var lastError error
	targetWordCount := len(opts.Words)

	for res := range resultChan {
		if res.err == nil && res.puzzle != nil {
			wordCount := len(res.puzzle.Placements)
			if wordCount > bestWordCount {
				bestWordCount = wordCount
				bestPuzzle = res.puzzle
				if targetWordCount > 0 && wordCount >= targetWordCount {
					cancel()
				}
			}
			continue
		}
		if res.err != nil {
			lastError = res.err
		}
	}

	if bestPuzzle != nil {
		return bestPuzzle, nil
	}
	if lastError != nil {
		return nil, fmt.Errorf("all attempts failed: %w", lastError)
	}
	return nil, fmt.Errorf("no puzzle generated")
}

func runAttempt(ctx context.Context, attempt int, opts Options, resultChan chan<- result, progressChan chan<- Progress) {
	select {
	case <-ctx.Done():
		return
	default:
	}

	if progressChan != nil {
		select {
		case progressChan <- Progress{
			Attempt: attempt,
			Done:    false,
			Message: fmt.Sprintf("Attempt %d/%d started", attempt, opts.Attempts),
		}:
		case <-ctx.Done():
			return
		}
	}

	gen := puzzle.NewGenerator(opts.Rows, opts.Cols, opts.Words, opts.Answer)
	puzz, err := gen.Generate()

	if progressChan != nil {
		select {
		case progressChan <- Progress{
			Attempt: attempt,
			Done:    true,
			Message: fmt.Sprintf("Attempt %d/%d completed", attempt, opts.Attempts),
		}:
		case <-ctx.Done():
			return
		}
	}

	select {
	case resultChan <- result{
		puzzle: puzz,
		err:    err,
	}:
	case <-ctx.Done():
	}
}
