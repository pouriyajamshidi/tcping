package printers

import (
	"fmt"
	"net/netip"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/pouriyajamshidi/tcping/v3/config"
	"github.com/pouriyajamshidi/tcping/v3/stats"
)

// testStats is a probe against a hostname that succeeded in 3.5 ms.
// Tests change only the fields they care about.
func testStats() *stats.Statistics {
	return &stats.Statistics{
		Hostname:                  "example.com",
		IP:                        netip.MustParseAddr("93.184.216.34"),
		Port:                      443,
		Protocol:                  config.TCP,
		LatestRTT:                 3.5,
		TotalSuccessfulProbes:     2,
		OngoingSuccessfulProbes:   2,
		OngoingUnsuccessfulProbes: 5,
		NameResolutionDuration:    12 * time.Millisecond,
		StartTime:                 time.Now(),
	}
}

// wantLines checks the pieces a test names are all in the output.
func wantLines(t *testing.T, out string, want ...string) {
	t.Helper()

	for _, line := range want {
		if !strings.Contains(out, line) {
			t.Errorf("output = %q, want it to contain %q", out, line)
		}
	}
}

// wantNoLines checks the pieces a test names are absent.
func wantNoLines(t *testing.T, out string, unwanted ...string) {
	t.Helper()

	for _, line := range unwanted {
		if strings.Contains(out, line) {
			t.Errorf("output = %q, want it to leave out %q", out, line)
		}
	}
}

// Every output flag has to end up at its own printer.
func TestNewPrinter(t *testing.T) {
	tests := []struct {
		cfg  Config
		want string
	}{
		{Config{}, "*printers.ColorPrinter"},
		{Config{OutputJSON: true}, "*printers.JSONPrinter"},
		{Config{OutputSQLitePath: ":memory:", Target: "example.com", Port: 443}, "*printers.SQLitePrinter"},
		{Config{OutputCSVPath: filepath.Join(t.TempDir(), "test.csv")}, "*printers.CSVPrinter"},
		{Config{OTLPURL: "http://localhost:4318"}, "*printers.OTLPPrinter"},
		{influxDBTestConfig("http://localhost:8086"), "*printers.InfluxDBPrinter"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			printer, err := NewPrinter(tt.cfg)
			if err != nil {
				t.Fatalf("NewPrinter() failed: %v", err)
			}

			if got := fmt.Sprintf("%T", printer); got != tt.want {
				t.Errorf("NewPrinter() = %s, want %s", got, tt.want)
			}

			switch p := printer.(type) {
			case interface{ done() }:
				p.done()
			case *OTLPPrinter:
				p.queue.close()
			case *InfluxDBPrinter:
				p.queue.close()
			default:
				// Terminal and stdout JSON printers hold no resources to close.
			}
		})
	}
}
