package generate

import (
	"context"
	"strings"
	"testing"
)

func TestRun_Success(t *testing.T) {
	opts := Options{
		Attempts: 1,
		Rows:     5,
		Cols:     5,
		Words:    []string{"A"},
		Answer:   "",
	}

	puzz, err := Run(context.Background(), opts, nil)
	if err != nil {
		t.Fatalf("Run unexpected error: %v", err)
	}
	if puzz == nil {
		t.Fatal("Run returned nil puzzle")
	}
	if got := len(puzz.Placements); got != 1 {
		t.Fatalf("len(Placements) = %d, want 1", got)
	}
}

func TestRun_AllAttemptsFail(t *testing.T) {
	opts := Options{
		Attempts: 2,
		Rows:     0,
		Cols:     5,
		Words:    []string{"A"},
		Answer:   "",
	}

	_, err := Run(context.Background(), opts, nil)
	if err == nil {
		t.Fatal("Run error = nil, want error")
	}
	if !strings.Contains(err.Error(), "all attempts failed") {
		t.Fatalf("error = %q, want substring %q", err.Error(), "all attempts failed")
	}
}

func TestRun_ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	opts := Options{
		Attempts: 1,
		Rows:     5,
		Cols:     5,
		Words:    []string{"A"},
		Answer:   "",
	}

	_, err := Run(ctx, opts, nil)
	if err == nil {
		t.Fatal("Run error = nil, want error")
	}
	if !strings.Contains(err.Error(), "no puzzle generated") {
		t.Fatalf("error = %q, want substring %q", err.Error(), "no puzzle generated")
	}
}
