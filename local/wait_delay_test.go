package local

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	executor "github.com/justusperillieux/executor"
)

// TestWaitDelayHelper is a fixture process for the WaitDelay test, not a test.
// In "parent" mode it starts a child that inherits its output pipes and then
// exits successfully without waiting; the child keeps the pipes open until the
// test releases it.
func TestWaitDelayHelper(t *testing.T) {
	mode := os.Getenv("EXECUTOR_WAIT_DELAY_HELPER")
	if mode == "" {
		return
	}
	release := os.Getenv("EXECUTOR_PIPE_RELEASE")
	if mode == "child" {
		// Keep the inherited output pipes open until the test explicitly
		// releases this fixture. The deadline bounds cleanup even after an
		// assertion fails.
		deadline := time.Now().Add(15 * time.Second)
		for time.Now().Before(deadline) {
			if _, err := os.Stat(release); err == nil {
				_ = os.WriteFile(release+".closed", nil, 0o600)
				os.Exit(0)
			}
			time.Sleep(10 * time.Millisecond)
		}
		os.Exit(0)
	}
	child := exec.Command(os.Args[0], "-test.run=^TestWaitDelayHelper$")
	child.Env = []string{"EXECUTOR_WAIT_DELAY_HELPER=child", "EXECUTOR_PIPE_RELEASE=" + release}
	child.Stdout = os.Stdout
	child.Stderr = os.Stderr
	if err := child.Start(); err != nil {
		os.Exit(9)
	}
	_, _ = fmt.Fprintln(os.Stdout, "parent-output")
	// Deliberately exit without waiting for the child that owns the inherited
	// descriptors. The parent's successful exit must not hide the pipe timeout.
	os.Exit(0)
}

// FR-EXEC-18
func TestWaitDelayReturnsInheritedPipeTimeoutWithRetainedResult(t *testing.T) {
	t.Parallel()
	release := filepath.Join(t.TempDir(), "release")
	t.Cleanup(func() {
		if err := os.WriteFile(release, nil, 0o600); err != nil {
			t.Error(err)
			return
		}
		// Wait for acknowledgement before TempDir removes the release file.
		// Otherwise the orphan could miss it and outlive the test.
		deadline := time.Now().Add(processTestTimeout)
		for time.Now().Before(deadline) {
			if _, err := os.Stat(release + ".closed"); err == nil {
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Error("inherited-pipe fixture did not acknowledge cleanup")
	})
	command := executor.Command{
		Path:      os.Args[0],
		Args:      []string{"-test.run=^TestWaitDelayHelper$"},
		ClearEnv:  true,
		Env:       map[string]string{"EXECUTOR_WAIT_DELAY_HELPER": "parent", "EXECUTOR_PIPE_RELEASE": release},
		WaitDelay: 50 * time.Millisecond,
	}
	process, err := New().Start(context.Background(), command)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), processTestTimeout)
	defer cancel()
	result, err := process.Wait(ctx)
	var exit *executor.ExitError
	if !errors.Is(err, exec.ErrWaitDelay) || !errors.As(err, &exit) {
		t.Fatalf("Wait() = (%+v, %v), want inherited-pipe timeout wrapped in ExitError", result, err)
	}
	if result.ExitCode != 0 || string(result.Stdout) != "parent-output\n" || result.FinishedAt.Before(result.StartedAt) {
		t.Fatalf("lost successful parent result: %+v", result)
	}
	if _, err := os.Stat(release); !os.IsNotExist(err) {
		t.Fatal("fixture released its pipes before the bounded wait was established")
	}
	repeated, repeatedErr := process.Wait(ctx)
	if !errors.Is(repeatedErr, exec.ErrWaitDelay) || repeated.ExitCode != result.ExitCode || string(repeated.Stdout) != string(result.Stdout) {
		t.Fatalf("repeat Wait() = (%+v, %v), want retained outcome", repeated, repeatedErr)
	}
}
