package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"iruoy/wordsearch/internal/generate"
	"iruoy/wordsearch/internal/tui"
)

const (
	defaultRows     = 12
	defaultCols     = 12
	defaultAttempts = 1000
)

const usage = `wordsearch - generate word search puzzles

Usage:
  wordsearch --file words.txt [options]

Options:
  --file, -f        Path to file containing words (one per line)
  --rows, -r        Number of rows in the grid (default: 12)
  --cols, -c        Number of columns in the grid (default: 12)
  --answer, -a      Answer string to hide in the puzzle
  --attempts, -t    Number of attempts to run (default: 1000)
  --help, -h        Show this help message`

func main() {
	opts, showUsage, err := parseArgs(os.Args[1:])
	if err != nil {
		_ = tui.ShowError(fmt.Errorf("%v\n\n%s", err, usageText()))
		os.Exit(1)
	}
	if showUsage {
		_ = tui.ShowMessage("wordsearch", usageText())
		return
	}
	if err := tui.Run(opts); err != nil {
		os.Exit(1)
	}
}

func parseArgs(args []string) (*generate.Options, bool, error) {
	if len(args) == 0 {
		return nil, false, nil
	}

	type config struct {
		wordsFile string
		rows      int
		cols      int
		answer    string
		attempts  int
	}

	cfg := config{
		rows:     defaultRows,
		cols:     defaultCols,
		attempts: defaultAttempts,
	}

	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "-h" || arg == "--help" {
			return nil, true, nil
		}

		key, value, hasValue := splitArg(arg)
		if !hasValue {
			if i+1 >= len(args) {
				return nil, false, fmt.Errorf("missing value for %s", arg)
			}
			value = args[i+1]
			i++
		}

		switch key {
		case "--file", "-f":
			cfg.wordsFile = value
		case "--rows", "-r":
			v, err := parsePositiveInt(value, "rows")
			if err != nil {
				return nil, false, err
			}
			cfg.rows = v
		case "--cols", "-c":
			v, err := parsePositiveInt(value, "cols")
			if err != nil {
				return nil, false, err
			}
			cfg.cols = v
		case "--answer", "-a":
			cfg.answer = value
		case "--attempts", "-t":
			v, err := parsePositiveInt(value, "attempts")
			if err != nil {
				return nil, false, err
			}
			cfg.attempts = v
		default:
			return nil, false, fmt.Errorf("unknown option %s", key)
		}
	}

	if cfg.wordsFile == "" {
		return nil, false, nil
	}

	words, err := tui.ReadWordsFromFile(cfg.wordsFile)
	if err != nil {
		return nil, false, fmt.Errorf("reading words file: %w", err)
	}
	if len(words) == 0 {
		return nil, false, fmt.Errorf("words file is empty")
	}

	opts := generate.Options{
		Attempts: cfg.attempts,
		Rows:     cfg.rows,
		Cols:     cfg.cols,
		Words:    words,
		Answer:   cfg.answer,
	}
	return &opts, false, nil
}

func splitArg(arg string) (string, string, bool) {
	if strings.HasPrefix(arg, "--") || strings.HasPrefix(arg, "-") {
		if before, after, ok := strings.Cut(arg, "="); ok {
			return before, after, true
		}
		return arg, "", false
	}
	return arg, "", false
}

func parsePositiveInt(raw string, label string) (int, error) {
	value, err := strconv.Atoi(raw)
	if err != nil || value <= 0 {
		return 0, fmt.Errorf("%s must be a positive integer", label)
	}
	return value, nil
}

func usageText() string {
	return usage
}
