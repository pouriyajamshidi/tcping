package printers

import (
	"fmt"
	"net/netip"
	"path/filepath"
	"strconv"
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
		{Config{}, "*printers.TerminalPrinter"},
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

// The terminal and the CSV print the packet loss with "%.2f", so the number in
// the JSON and sqlite3 outputs has to be rounded to the same one. One failure
// in 32 probes is 3.125%, which is right between two of them.
func TestPacketLossOfMatchesTheTerminal(t *testing.T) {
	for _, tt := range []struct {
		failed, total uint
		want          string
	}{
		{0, 6, "0.00"},
		{1, 3, "33.33"},
		{2, 3, "66.67"},
		{1, 32, "3.12"},
		{3, 32, "9.38"},
		{6, 6, "100.00"},
	} {
		s := testStats()
		s.TotalSuccessfulProbes = tt.total - tt.failed
		s.TotalUnsuccessfulProbes = tt.failed

		if got := fmt.Sprintf("%.2f", s.PacketLoss()); got != tt.want {
			t.Errorf("%d of %d: the terminal says %s, want %s", tt.failed, tt.total, got, tt.want)
		}

		want, _ := strconv.ParseFloat(tt.want, 64)
		if got := packetLossOf(s.PacketLoss()); got != want {
			t.Errorf("%d of %d: packetLossOf() = %v, want %v", tt.failed, tt.total, got, want)
		}
	}
}

// One failed probe on a long run rounds to zero, and a dashboard has to show
// that there was one.
func TestMetricsDoNotRoundThePacketLoss(t *testing.T) {
	s := testStats()
	s.TotalSuccessfulProbes = 99_999
	s.TotalUnsuccessfulProbes = 1

	influxDB := influxDBTestPrinter(t, influxDBTestConfig("http://localhost:8086"))
	wantLines(t, influxDB.statisticsLines(s)[0], fmt.Sprintf("packet_loss_percent=%g,", s.PacketLoss()))

	otlp := otlpTestPrinter(t, Config{OTLPURL: "http://localhost:4318"})
	loss := otlp.statisticsMetrics(s)[0]
	if got := loss.Gauge.DataPoints[0].Value; loss.Name != "tcping_packet_loss_percent" || float32(got) != s.PacketLoss() {
		t.Errorf("%s = %v, want tcping_packet_loss_percent = %v", loss.Name, got, s.PacketLoss())
	}
}
