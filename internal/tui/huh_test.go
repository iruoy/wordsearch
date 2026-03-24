package tui

import (
	"iruoy/wordsearch/internal/puzzle"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestParsePositiveInt(t *testing.T) {
	tests := []struct {
		name     string
		raw      string
		fallback int
		want     int
		wantErr  bool
	}{
		{name: "empty uses fallback", raw: "", fallback: 12, want: 12},
		{name: "valid", raw: "5", fallback: 12, want: 5},
		{name: "invalid", raw: "0", fallback: 12, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parsePositiveInt(tt.raw, tt.fallback, "rows")
			if tt.wantErr {
				if err == nil {
					t.Fatalf("parsePositiveInt(%q) error = nil, want error", tt.raw)
				}
				return
			}
			if err != nil {
				t.Fatalf("parsePositiveInt(%q) unexpected error: %v", tt.raw, err)
			}
			if got != tt.want {
				t.Fatalf("parsePositiveInt(%q) = %d, want %d", tt.raw, got, tt.want)
			}
		})
	}
}

func TestBuildOptionsFromValues_Defaults(t *testing.T) {
	dir := t.TempDir()
	wordsPath := filepath.Join(dir, "words.txt")
	err := os.WriteFile(wordsPath, []byte("HELLO\n#comment\nWORLD\n\n"), 0o644)
	if err != nil {
		t.Fatalf("write words file: %v", err)
	}

	opts, err := buildOptionsFromValues(wordsPath, "", "", "", "")
	if err != nil {
		t.Fatalf("buildOptionsFromValues unexpected error: %v", err)
	}
	if opts.Rows != 12 || opts.Cols != 12 || opts.Attempts != 1000 || opts.Answer != "" {
		t.Fatalf("unexpected opts: %+v", *opts)
	}
	if want := []string{"HELLO", "WORLD"}; !reflect.DeepEqual(opts.Words, want) {
		t.Fatalf("opts.Words = %#v, want %#v", opts.Words, want)
	}
}

func TestBuildOptionsFromValues_ReadError(t *testing.T) {
	_, err := buildOptionsFromValues("does-not-exist.txt", "12", "12", "", "1000")
	if err == nil {
		t.Fatal("buildOptionsFromValues error = nil, want error")
	}
	if !strings.Contains(err.Error(), "reading words file") {
		t.Fatalf("error = %q, want substring %q", err.Error(), "reading words file")
	}
}

func TestFormatPuzzleOutput(t *testing.T) {
	p := puzzle.NewPuzzle(2, 2, []string{"HI"}, "")
	if err := p.Grid.PlaceWord("HI", 0, 0, puzzle.Right); err != nil {
		t.Fatalf("PlaceWord: %v", err)
	}
	p.AddPlacement("HI", 0, 0, puzzle.Right)

	output := formatPuzzleOutput(p)
	for _, want := range []string{"Raster: 2x2", "Placements:", "HI at (0, 0) Right"} {
		if !strings.Contains(output, want) {
			t.Fatalf("output missing %q:\n%s", want, output)
		}
	}
}
