package tui

import (
	"context"
	"fmt"
	"math"
	"strings"
	"time"

	"iruoy/wordsearch/internal/generate"
	"iruoy/wordsearch/internal/puzzle"

	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/stopwatch"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/harmonica"
)

const (
	generationProgressFPS       = 30
	generationProgressBarWidth  = 48
	generationStopwatchInterval = 100 * time.Millisecond
)

type generationProgressMsg struct {
	progress generate.Progress
}

type generationProgressClosedMsg struct{}

type generationResultMsg struct {
	puzzle *puzzle.Puzzle
	err    error
}

type generationFrameMsg struct{}

type generationProgressModel struct {
	opts      generate.Options
	progress  progress.Model
	stopwatch stopwatch.Model
	spring    harmonica.Spring

	progressChan <-chan generate.Progress
	resultChan   <-chan generationResultMsg
	cancel       context.CancelFunc

	startedAttempts   int
	completedAttempts int
	lastMessage       string

	targetPercent  float64
	displayPercent float64
	velocity       float64

	done      bool
	result    *puzzle.Puzzle
	resultErr error
}

func runGenerationWithProgress(ctx context.Context, opts generate.Options) (*puzzle.Puzzle, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	progressChan := make(chan generate.Progress, progressBufferSize(opts.Attempts))
	resultChan := make(chan generationResultMsg, 1)

	go func() {
		p, err := generate.Run(ctx, opts, progressChan)
		close(progressChan)
		resultChan <- generationResultMsg{puzzle: p, err: err}
		close(resultChan)
	}()

	model := newGenerationProgressModel(opts, progressChan, resultChan, cancel)
	finalModel, err := tea.NewProgram(model).Run()
	if err != nil {
		cancel()
		return nil, err
	}

	final, ok := finalModel.(generationProgressModel)
	if !ok {
		return nil, fmt.Errorf("unexpected generation progress model type %T", finalModel)
	}
	if final.resultErr != nil {
		return nil, final.resultErr
	}
	if final.result == nil {
		return nil, fmt.Errorf("no puzzle generated")
	}
	return final.result, nil
}

func newGenerationProgressModel(
	opts generate.Options,
	progressChan <-chan generate.Progress,
	resultChan <-chan generationResultMsg,
	cancel context.CancelFunc,
) generationProgressModel {
	bar := progress.New(
		progress.WithWidth(generationProgressBarWidth),
		progress.WithDefaultGradient(),
	)

	return generationProgressModel{
		opts:          opts,
		progress:      bar,
		stopwatch:     stopwatch.NewWithInterval(generationStopwatchInterval),
		spring:        harmonica.NewSpring(harmonica.FPS(generationProgressFPS), 18.0, 1.0),
		progressChan:  progressChan,
		resultChan:    resultChan,
		cancel:        cancel,
		lastMessage:   "Starting generation...",
		targetPercent: 0,
	}
}

func (m generationProgressModel) Init() tea.Cmd {
	return tea.Batch(
		m.stopwatch.Init(),
		waitForGenerationProgress(m.progressChan),
		waitForGenerationResult(m.resultChan),
		generationFrameTick(),
	)
}

func (m generationProgressModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	var swCmd tea.Cmd
	m.stopwatch, swCmd = m.stopwatch.Update(msg)
	if swCmd != nil {
		cmds = append(cmds, swCmd)
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			if m.cancel != nil {
				m.cancel()
			}
			m.done = true
			m.resultErr = context.Canceled
			m.lastMessage = "Generation canceled"
			return m, tea.Quit
		}

	case generationProgressMsg:
		m.lastMessage = msg.progress.Message
		if msg.progress.Done {
			m.completedAttempts++
			m.targetPercent = completionFraction(m.completedAttempts, m.opts.Attempts)
		} else {
			m.startedAttempts++
		}
		cmds = append(cmds, waitForGenerationProgress(m.progressChan))

	case generationProgressClosedMsg:
		// No-op. We continue waiting for the final result message.

	case generationResultMsg:
		m.done = true
		m.result = msg.puzzle
		m.resultErr = msg.err
		m.targetPercent = 1
		m.displayPercent = 1
		m.velocity = 0
		if msg.err != nil {
			m.lastMessage = fmt.Sprintf("Generation failed: %v", msg.err)
		} else {
			m.lastMessage = "Generation complete"
		}
		return m, tea.Quit

	case generationFrameMsg:
		if !m.done {
			m.displayPercent, m.velocity = m.spring.Update(m.displayPercent, m.velocity, m.targetPercent)
			if math.Abs(m.displayPercent-m.targetPercent) < 0.001 && math.Abs(m.velocity) < 0.001 {
				m.displayPercent = m.targetPercent
				m.velocity = 0
			}
			cmds = append(cmds, generationFrameTick())
		}
	}

	return m, tea.Batch(cmds...)
}

func (m generationProgressModel) View() string {
	totalAttempts := max(m.opts.Attempts, 1)

	completed := min(m.completedAttempts, totalAttempts)
	running := max(m.startedAttempts - m.completedAttempts, 0)

	status := "Generating puzzle..."
	if m.done {
		if m.resultErr != nil {
			status = "Generation failed"
		} else {
			status = "Generation complete"
		}
	}

	var sb strings.Builder
	fmt.Fprintf(&sb, "%s\n", status)
	fmt.Fprintf(&sb, "%s\n", m.progress.ViewAs(clamp01(m.displayPercent)))
	fmt.Fprintf(&sb, "Stopwatch: %s\n", m.stopwatch.View())
	fmt.Fprintf(&sb, "Attempts: %d/%d complete", completed, totalAttempts)
	if running > 0 && !m.done {
		fmt.Fprintf(&sb, " (%d running)", running)
	}
	fmt.Fprintf(&sb, "\n%s\n", m.lastMessage)
	if !m.done {
		sb.WriteString("Press Ctrl+C to cancel.\n")
	}

	return sb.String()
}

func waitForGenerationProgress(ch <-chan generate.Progress) tea.Cmd {
	return func() tea.Msg {
		p, ok := <-ch
		if !ok {
			return generationProgressClosedMsg{}
		}
		return generationProgressMsg{progress: p}
	}
}

func waitForGenerationResult(ch <-chan generationResultMsg) tea.Cmd {
	return func() tea.Msg {
		res, ok := <-ch
		if !ok {
			return generationResultMsg{err: fmt.Errorf("generation result channel closed")}
		}
		return res
	}
}

func generationFrameTick() tea.Cmd {
	return tea.Tick(time.Second/time.Duration(generationProgressFPS), func(time.Time) tea.Msg {
		return generationFrameMsg{}
	})
}

func completionFraction(completed, total int) float64 {
	if total <= 0 || completed <= 0 {
		return 0
	}
	if completed >= total {
		return 1
	}
	return float64(completed) / float64(total)
}

func progressBufferSize(attempts int) int {
	if attempts <= 0 {
		return 64
	}
	if attempts > math.MaxInt/2 {
		return 4096
	}
	size := attempts * 2
	if size < 64 {
		return 64
	}
	if size > 4096 {
		return 4096
	}
	return size
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}
