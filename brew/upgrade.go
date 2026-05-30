package brew

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os/exec"
	"sync"

	tea "github.com/charmbracelet/bubbletea"
)

// LineMsg carries a single line of brew output plus the Cmd to read the next one.
// The model must return Next from Update to keep the stream flowing.
type LineMsg struct {
	Line string
	Next tea.Cmd
}

// ExitMsg signals the brew process has finished.
type ExitMsg struct{ Err error }

// Upgrade starts `brew upgrade [pkg]`, merges stdout+stderr, and returns the
// first streaming Cmd. Each LineMsg.Next continues the stream; ExitMsg ends it.
func Upgrade(ctx context.Context, pkg string, dryRun bool) tea.Cmd {
	return func() tea.Msg {
		args := []string{"upgrade"}
		if dryRun {
			args = append(args, "--dry-run")
		}
		if pkg != "" {
			args = append(args, pkg)
		}

		cmd := exec.CommandContext(ctx, "brew", args...)

		stdout, err := cmd.StdoutPipe()
		if err != nil {
			return ExitMsg{Err: fmt.Errorf("stdout pipe: %w", err)}
		}
		stderr, err := cmd.StderrPipe()
		if err != nil {
			return ExitMsg{Err: fmt.Errorf("stderr pipe: %w", err)}
		}

		if err := cmd.Start(); err != nil {
			return ExitMsg{Err: fmt.Errorf("brew upgrade: %w", err)}
		}

		// Merge stdout and stderr into one channel concurrently.
		// Both pipes must be drained to prevent the child from blocking.
		lines := make(chan string, 64)
		var wg sync.WaitGroup
		wg.Add(2)
		scanTo := func(r io.Reader) {
			defer wg.Done()
			sc := bufio.NewScanner(r)
			for sc.Scan() {
				lines <- sc.Text()
			}
		}
		go scanTo(stdout)
		go scanTo(stderr)
		go func() {
			wg.Wait()
			close(lines)
		}()

		// Return the first line immediately; each subsequent LineMsg carries Next.
		return readLine(lines, cmd)
	}
}

// readLine reads one line from the channel and returns the appropriate Msg.
// If the channel is closed it waits for the process and returns ExitMsg.
func readLine(lines <-chan string, cmd *exec.Cmd) tea.Msg {
	line, ok := <-lines
	if !ok {
		return ExitMsg{Err: cmd.Wait()}
	}
	return LineMsg{
		Line: line,
		Next: func() tea.Msg { return readLine(lines, cmd) },
	}
}
