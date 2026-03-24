package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestSplitArg(t *testing.T) {
	tests := []struct {
		name    string
		arg     string
		wantKey string
		wantVal string
		wantHas bool
	}{
		{name: "long with equals", arg: "--rows=10", wantKey: "--rows", wantVal: "10", wantHas: true},
		{name: "long without equals", arg: "--rows", wantKey: "--rows"},
		{name: "not an option", arg: "rows", wantKey: "rows"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotKey, gotVal, gotHas := splitArg(tt.arg)
			if gotKey != tt.wantKey || gotVal != tt.wantVal || gotHas != tt.wantHas {
				t.Fatalf("splitArg(%q) = (%q, %q, %v), want (%q, %q, %v)", tt.arg, gotKey, gotVal, gotHas, tt.wantKey, tt.wantVal, tt.wantHas)
			}
		})
	}
}

func TestParsePositiveInt(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		want    int
		wantErr bool
	}{
		{name: "valid", raw: "5", want: 5},
		{name: "zero", raw: "0", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parsePositiveInt(tt.raw, "rows")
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

func TestParseArgs_SpecialCases(t *testing.T) {
	tests := []struct {
		name         string
		args         []string
		wantShowHelp bool
		wantErr      string
	}{
		{name: "no args", args: nil},
		{name: "help", args: []string{"--help"}, wantShowHelp: true},
		{name: "missing value", args: []string{"--rows"}, wantErr: "missing value"},
		{name: "invalid rows", args: []string{"--rows", "0"}, wantErr: "rows"},
		{name: "unknown option", args: []string{"--unknown", "1"}, wantErr: "unknown option"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts, showUsage, err := parseArgs(tt.args)
			if tt.wantErr != "" {
				if err == nil {
					t.Fatalf("parseArgs(%v) error = nil, want %q", tt.args, tt.wantErr)
				}
				if !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("parseArgs(%v) error = %q, want substring %q", tt.args, err.Error(), tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("parseArgs(%v) unexpected error: %v", tt.args, err)
			}
			if showUsage != tt.wantShowHelp {
				t.Fatalf("parseArgs(%v) showUsage = %v, want %v", tt.args, showUsage, tt.wantShowHelp)
			}
			if opts != nil {
				t.Fatalf("parseArgs(%v) opts = %#v, want nil", tt.args, opts)
			}
		})
	}
}

func TestParseArgs_WithFileAndOptions(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "words.txt")
	err := os.WriteFile(path, []byte("HELLO\nWORLD\n"), 0o644)
	if err != nil {
		t.Fatalf("write words file: %v", err)
	}

	opts, showUsage, err := parseArgs([]string{
		"--file", path,
		"--rows", "10",
		"--cols", "11",
		"--attempts", "5",
		"--answer", "SECRET",
	})
	if err != nil {
		t.Fatalf("parseArgs unexpected error: %v", err)
	}
	if showUsage {
		t.Fatal("showUsage = true, want false")
	}
	if opts == nil {
		t.Fatal("opts = nil, want non-nil")
	}
	if opts.Rows != 10 || opts.Cols != 11 || opts.Attempts != 5 || opts.Answer != "SECRET" {
		t.Fatalf("unexpected opts: %+v", *opts)
	}
	if want := []string{"HELLO", "WORLD"}; !reflect.DeepEqual(opts.Words, want) {
		t.Fatalf("opts.Words = %#v, want %#v", opts.Words, want)
	}
}

func TestParseArgs_EmptyWordsFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "words.txt")
	err := os.WriteFile(path, []byte("# comment\n\n"), 0o644)
	if err != nil {
		t.Fatalf("write words file: %v", err)
	}

	_, _, parseErr := parseArgs([]string{"--file", path})
	if parseErr == nil {
		t.Fatal("parseArgs error = nil, want error")
	}
	if !strings.Contains(parseErr.Error(), "words file is empty") {
		t.Fatalf("parseArgs error = %q, want words file is empty", parseErr.Error())
	}
}

func TestUsageText(t *testing.T) {
	text := usageText()
	for _, want := range []string{"Usage:", "--file, -f", "wordsearch - generate word search puzzles"} {
		if !strings.Contains(text, want) {
			t.Fatalf("usageText missing %q", want)
		}
	}
}
