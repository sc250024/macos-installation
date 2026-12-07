package interrupt

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"syscall"
	"testing"
	"time"
)

const (
	// stubbornEnv is set for the run of the test binary that plays a command
	// which does not stop when it is interrupted.
	stubbornEnv = "MACOS_INSTALL_TEST_STUBBORN_COMMAND"
	// stubbornInterrupted is printed by that command once its context is cancelled.
	stubbornInterrupted = "interrupted"
	// stubbornLifetime is how long that command lives when nothing kills it.
	stubbornLifetime = 30 * time.Second
	// stubbornReady is printed by that command once it catches signals.
	stubbornReady = "ready"
)

// --- Helpers ---

// assertKilledBy fails the test unless err, which waiting for a process
// returned, says that the process was killed by the signal want.
func assertKilledBy(t *testing.T, err error, want syscall.Signal) {
	t.Helper()

	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		t.Fatalf("the command ended with %v, want it killed by %v", err, want)
	}

	status, ok := exitErr.Sys().(syscall.WaitStatus)
	if !ok {
		t.Fatalf("the command ended with %v, which does not say how", err)
	}

	if !status.Signaled() || status.Signal() != want {
		t.Errorf("the command ended with %v, want it killed by %v", err, want)
	}
}

// awaitLine reads lines until it finds want, and fails the test when the
// output ends before that.
func awaitLine(t *testing.T, lines *bufio.Scanner, want string) {
	t.Helper()

	for lines.Scan() {
		if lines.Text() == want {
			return
		}
	}

	t.Fatalf("the command ended without printing %q: %v", want, lines.Err())
}

// runStubbornCommand catches signals as a command does, and then carries on
// regardless of its context being cancelled. It never returns: unless a signal
// kills the process, it exits normally after stubbornLifetime.
func runStubbornCommand() {
	ctx, stop := Context(context.Background())

	fmt.Println(stubbornReady)

	<-ctx.Done()

	fmt.Println(stubbornInterrupted)

	time.Sleep(stubbornLifetime)
	stop()
	os.Exit(0)
}

// --- Tests ---

func TestContext_CancelledBySignal(t *testing.T) {
	ctx, stop := Context(t.Context())
	defer stop()

	if err := ctx.Err(); err != nil {
		t.Fatalf("the context is cancelled before any signal: %v", err)
	}

	process, err := os.FindProcess(os.Getpid())
	if err != nil {
		t.Fatalf("find own process: %v", err)
	}

	// The signal only reaches this test binary, where Context has caught it.
	if err := process.Signal(os.Interrupt); err != nil {
		t.Fatalf("send interrupt: %v", err)
	}

	select {
	case <-ctx.Done():
	case <-time.After(10 * time.Second):
		t.Fatal("the context was not cancelled by an interrupt")
	}

	if !errors.Is(ctx.Err(), context.Canceled) {
		t.Errorf("context error = %v, want %v", ctx.Err(), context.Canceled)
	}
}

func TestContext_SecondSignalEndsTheProcess(t *testing.T) {
	// The test runs itself a second time, as a command that does not stop.
	if os.Getenv(stubbornEnv) != "" {
		runStubbornCommand()
	}

	command := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestContext_SecondSignalEndsTheProcess$")

	command.Env = append(os.Environ(), stubbornEnv+"=1")

	stdout, err := command.StdoutPipe()
	if err != nil {
		t.Fatalf("connect to the command: %v", err)
	}

	if err := command.Start(); err != nil {
		t.Fatalf("start the command: %v", err)
	}

	lines := bufio.NewScanner(stdout)

	awaitLine(t, lines, stubbornReady)

	if err := command.Process.Signal(os.Interrupt); err != nil {
		t.Fatalf("send the first interrupt: %v", err)
	}

	// The first interrupt only cancels the context. The command lives on.
	awaitLine(t, lines, stubbornInterrupted)

	exited := make(chan error, 1)

	go func() { exited <- command.Wait() }()

	// The interrupt is repeated, as a user would, because the command may
	// announce the first one a moment before it stops catching signals.
	for {
		_ = command.Process.Signal(os.Interrupt)

		select {
		case err := <-exited:
			assertKilledBy(t, err, syscall.SIGINT)

			return
		case <-time.After(10 * time.Millisecond):
		}
	}
}

func TestContext_CancelledByStop(t *testing.T) {
	ctx, stop := Context(t.Context())

	stop()

	if !errors.Is(ctx.Err(), context.Canceled) {
		t.Errorf("context error = %v, want %v", ctx.Err(), context.Canceled)
	}
}

func TestContext_CancelledWithParent(t *testing.T) {
	parent, cancel := context.WithCancel(t.Context())

	ctx, stop := Context(parent)
	defer stop()

	cancel()

	select {
	case <-ctx.Done():
	case <-time.After(10 * time.Second):
		t.Fatal("the context was not cancelled along with its parent")
	}
}
