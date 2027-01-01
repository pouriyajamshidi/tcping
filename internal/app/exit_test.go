package app

import (
	"bufio"
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// argsEnv holds the command line the child test process should run tcping
// with, one argument per line. It is empty in the parent.
const argsEnv = "TCPING_TEST_ARGS"

// TestMain turns the test binary into tcping itself when argsEnv is set. Run
// ends the program through os.Exit, so a child process is the only way to see
// the status it leaves with.
func TestMain(m *testing.M) {
	if args := os.Getenv(argsEnv); args != "" {
		os.Args = append([]string{"tcping"}, strings.Split(args, "\n")...)
		Run()
		os.Exit(0)
	}

	m.Run()
}

// tcpingCommand is tcping with args, ready to be started in a child process.
// It is killed when it has not ended after a while, so a run that should have
// stopped fails the test instead of hanging it.
func tcpingCommand(t *testing.T, args ...string) *exec.Cmd {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	t.Cleanup(cancel)

	cmd := exec.CommandContext(ctx, os.Args[0])
	// With -race, a program that exits with 0 sleeps for a second first.
	// Turn that off in the child.
	cmd.Env = append(os.Environ(), argsEnv+"="+strings.Join(args, "\n"), "GORACE=atexit_sleep_ms=0")

	return cmd
}

// runTcping runs tcping with args until it ends, and returns what it printed
// and the status it left with.
func runTcping(t *testing.T, args ...string) (output string, exitCode int) {
	t.Helper()

	out, err := tcpingCommand(t, args...).CombinedOutput()

	var exitErr *exec.ExitError
	if err != nil && !errors.As(err, &exitErr) {
		t.Fatalf("running tcping in a subprocess: %v", err)
	}

	if exitErr != nil {
		return string(out), exitErr.ExitCode()
	}
	return string(out), 0
}

func TestExitStatus(t *testing.T) {
	open, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer open.Close()

	closed, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	closedAddr := closed.Addr().String()
	_ = closed.Close()

	// A TCP probe of this one would succeed, only an HTTP probe sees the
	// error.
	failing := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer failing.Close()

	// And here only a UDP probe gets an answer.
	echo, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer echo.Close()
	go func() {
		buf := make([]byte, 100)
		for {
			n, peer, err := echo.ReadFrom(buf)
			if err != nil {
				return
			}
			_, _ = echo.WriteTo(buf[:n], peer)
		}
	}()

	tests := []struct {
		name     string
		target   string
		want     int
		wantLine string
	}{
		{"the probe succeeds", open.Addr().String(), 0, "succeeded:         1\n"},
		{"no probe succeeds", closedAddr, 1, "succeeded:         0\n"},
		{"the HTTP probe gets an error", failing.URL, 1, "succeeded:         0\n"},
		{"the UDP probe succeeds", "udp://" + echo.LocalAddr().String(), 0, "succeeded:         1\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, code := runTcping(t, "-c", "1", "--no-color", tt.target)

			if code != tt.want {
				t.Errorf("exit status %d, want %d. Output:\n%s", code, tt.want, out)
			}

			if !strings.Contains(out, tt.wantLine) {
				t.Errorf("output does not contain %q:\n%s", tt.wantLine, out)
			}
		})
	}
}

// When the results have nowhere to go, or a server cannot get its port, the
// run has to end right there with the reason.
func TestRunFailsToStart(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing", "results")

	// Each server is given a port that only its own protocol has in use, so
	// starting the wrong one would work.
	usedTCP, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer usedTCP.Close()

	usedUDP, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer usedUDP.Close()

	tests := []struct {
		name string
		args []string
		want string
	}{
		{"CSV file", []string{"--csv", missing, "-c", "1", "127.0.0.1", "1"}, "Failed to create printer: error creating the probe CSV file " + missing},
		{"SQLite database", []string{"--sqlite", missing, "-c", "1", "127.0.0.1", "1"}, "Failed to create printer: error creating the database "},
		{"JSON server", []string{"--json-server", usedTCP.Addr().String()}, "Failed to listen on " + usedTCP.Addr().String()},
		{"UDP server", []string{"--udp-server", usedUDP.LocalAddr().String()}, "Failed to listen on " + usedUDP.LocalAddr().String()},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.name == "SQLite database" && runtime.GOOS == "windows" {
				t.Skip("there is no SQLite output on Windows")
			}

			out, code := runTcping(t, tt.args...)

			if code != 1 {
				t.Errorf("exit status %d, want 1", code)
			}

			if !strings.HasPrefix(out, tt.want) {
				t.Errorf("output = %q, want it to start with %q", out, tt.want)
			}
		})
	}
}

// Ctrl+C is how most runs end. It has to stop the run, still print the
// statistics, and not count as a failure.
func TestCtrlCStopsTheRun(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("a process cannot be sent a Ctrl+C on Windows")
	}

	open, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer open.Close()

	// A port that was free a moment ago, for the server to take.
	free, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	freeAddr := free.LocalAddr().String()
	_ = free.Close()

	tests := []struct {
		name    string
		args    []string
		running string // the start of the line that says it is up and running
		want    string
	}{
		{"probing", []string{"--no-color", open.Addr().String()}, "Reply from ", "--- 127.0.0.1 TCPing statistics ---\n"},
		{"UDP server", []string{"--udp-server", freeAddr}, "Listening for UDP probes on ", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := tcpingCommand(t, tt.args...)

			stdout, err := cmd.StdoutPipe()
			if err != nil {
				t.Fatal(err)
			}
			if err := cmd.Start(); err != nil {
				t.Fatalf("running tcping in a subprocess: %v", err)
			}

			printed := bufio.NewReader(stdout)
			for line := ""; !strings.HasPrefix(line, tt.running); {
				if line, err = printed.ReadString('\n'); err != nil {
					t.Fatalf("it never printed %q: %v", tt.running, err)
				}
			}

			if err := cmd.Process.Signal(os.Interrupt); err != nil {
				t.Fatalf("sending Ctrl+C: %v", err)
			}

			rest, _ := io.ReadAll(printed)
			if err := cmd.Wait(); err != nil {
				t.Errorf("ended with %v, want exit status 0", err)
			}

			if !strings.Contains(string(rest), tt.want) {
				t.Errorf("output after Ctrl+C does not contain %q:\n%s", tt.want, rest)
			}
		})
	}
}
