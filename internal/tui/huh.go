package tui

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"iruoy/wordsearch/internal/generate"

	"github.com/charmbracelet/huh"
)

const (
	defaultRows     = 12
	defaultCols     = 12
	defaultAttempts = 1000
)

// Run handles interactive input (when opts is nil) and renders output using huh.
func Run(opts *generate.Options) error {
	if opts == nil {
		var err error
		opts, err = promptOptions()
		if err != nil {
			if err == huh.ErrUserAborted {
				return nil
			}
			_ = ShowError(err)
			return err
		}
	}

	p, err := runGenerationWithProgress(context.Background(), *opts)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return nil
		}
		_ = ShowError(fmt.Errorf("failed to generate puzzle: %w", err))
		return err
	}

	_, _ = fmt.Fprintln(os.Stdout, formatPuzzleOutput(p))
	return nil
}

// ShowMessage renders a terminal message using huh.
func ShowMessage(title string, description string) error {
	note := huh.NewNote().
		Title(title).
		Description(description).
		Next(true).
		NextLabel("Close")

	if err := huh.Run(note); err != nil && err != huh.ErrUserAborted {
		fmt.Fprintln(os.Stderr, description)
		return err
	}
	return nil
}

// ShowError renders an error using huh.
func ShowError(err error) error {
	if err == nil {
		return nil
	}
	return ShowMessage("Error", err.Error())
}

func promptOptions() (*generate.Options, error) {
	var (
		wordsFile = "words.txt"
		rows      = strconv.Itoa(defaultRows)
		cols      = strconv.Itoa(defaultCols)
		answer    string
		attempts  = strconv.Itoa(defaultAttempts)
	)

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewInput().
				Title("Words file").
				Description("Path to a file with one word per line").
				Value(&wordsFile).
				Placeholder("words.txt").
				Validate(func(v string) error {
					if strings.TrimSpace(v) == "" {
						return fmt.Errorf("words file is required")
					}
					return nil
				}),
			huh.NewInput().
				Title("Rows").
				Value(&rows).
				Validate(validatePositiveInt("rows")),
			huh.NewInput().
				Title("Cols").
				Value(&cols).
				Validate(validatePositiveInt("cols")),
			huh.NewInput().
				Title("Answer (optional)").
				Value(&answer),
			huh.NewInput().
				Title("Attempts").
				Value(&attempts).
				Validate(validatePositiveInt("attempts")),
		).Title("Word Search Generator"),
	).WithShowHelp(false)

	if err := form.Run(); err != nil {
		return nil, err
	}

	return buildOptionsFromValues(wordsFile, rows, cols, answer, attempts)
}

func buildOptionsFromValues(wordsFile, rowsRaw, colsRaw, answer, attemptsRaw string) (*generate.Options, error) {
	wordsFile = strings.TrimSpace(wordsFile)
	if wordsFile == "" {
		return nil, fmt.Errorf("provide a words file")
	}

	rows, err := parsePositiveInt(rowsRaw, defaultRows, "rows")
	if err != nil {
		return nil, err
	}
	cols, err := parsePositiveInt(colsRaw, defaultCols, "cols")
	if err != nil {
		return nil, err
	}
	attempts, err := parsePositiveInt(attemptsRaw, defaultAttempts, "attempts")
	if err != nil {
		return nil, err
	}

	words, err := ReadWordsFromFile(wordsFile)
	if err != nil {
		return nil, fmt.Errorf("reading words file: %w", err)
	}
	if len(words) == 0 {
		return nil, fmt.Errorf("words file is empty")
	}

	opts := &generate.Options{
		Attempts: attempts,
		Rows:     rows,
		Cols:     cols,
		Words:    words,
		Answer:   strings.TrimSpace(answer),
	}
	return opts, nil
}

func validatePositiveInt(label string) func(string) error {
	return func(v string) error {
		_, err := parsePositiveInt(v, 1, label)
		return err
	}
}
