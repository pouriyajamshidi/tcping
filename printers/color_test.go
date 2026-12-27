package printers

import (
	"io"
	"net"
	"net/netip"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/pouriyajamshidi/tcping/v3/config"
	"github.com/pouriyajamshidi/tcping/v3/stats"
)

// captureStdout runs f and returns whatever it wrote to stdout.
func captureStdout(t *testing.T, f func()) string {
	t.Helper()

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe failed: %v", err)
	}

	original := os.Stdout
	os.Stdout = w
	// Escape codes would only get in the way of comparing the output.
	originalColorEnabled := colorEnabled
	colorEnabled = false

	defer func() {
		os.Stdout = original
		colorEnabled = originalColorEnabled
	}()

	f()

	_ = w.Close()
	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("reading captured output failed: %v", err)
	}

	return string(out)
}

// captureColoredStdout runs f with color turned on and returns whatever it
// wrote to stdout, escape codes and all.
func captureColoredStdout(t *testing.T, f func()) string {
	t.Helper()

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe failed: %v", err)
	}

	original := os.Stdout
	os.Stdout = w
	originalColorEnabled := colorEnabled
	colorEnabled = true

	defer func() {
		os.Stdout = original
		colorEnabled = originalColorEnabled
	}()

	f()

	_ = w.Close()
	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("reading captured output failed: %v", err)
	}

	return string(out)
}

func TestColorPrintStart(t *testing.T) {
	t.Run("hostname target reports its resolution time", func(t *testing.T) {
		out := captureStdout(t, func() {
			NewColorPrinter(Config{}).PrintStart(testStats())
		})

		if out != "Probing example.com on port 443 over TCP (resolved in 12.000 ms)\n" {
			t.Errorf("output = %q", out)
		}
	})

	t.Run("IP target has no resolution time", func(t *testing.T) {
		s := testStats()
		s.Hostname = "93.184.216.34"
		s.DestIsIP = true

		out := captureStdout(t, func() {
			NewColorPrinter(Config{}).PrintStart(s)
		})

		if out != "Probing 93.184.216.34 on port 443 over TCP\n" {
			t.Errorf("output = %q", out)
		}
	})
}

func TestColorPrintNameResolutionDuration(t *testing.T) {
	out := captureStdout(t, func() {
		NewColorPrinter(Config{}).PrintNameResolutionDuration(testStats())
	})

	if out != "Resolved in 12.000 ms\n" {
		t.Errorf("output = %q", out)
	}
}

func TestColorPrintProbeSuccess(t *testing.T) {
	out := captureStdout(t, func() {
		NewColorPrinter(Config{}).PrintProbeSuccess(testStats())
	})

	want := "Reply from example.com (93.184.216.34) on port 443 TCP_conn=2 time=3.500 ms\n"
	if out != want {
		t.Errorf("output = %q, want %q", out, want)
	}
}

func TestColorPrintProbeFailure(t *testing.T) {
	out := captureStdout(t, func() {
		NewColorPrinter(Config{}).PrintProbeFailure(testStats())
	})

	want := "No reply from example.com (93.184.216.34) on port 443 TCP_conn=5\n"
	if out != want {
		t.Errorf("output = %q, want %q", out, want)
	}
}

// An IP target has no hostname to put in front of the address.
func TestColorProbeShowsIPTargetOnce(t *testing.T) {
	s := testStats()
	s.Hostname = "93.184.216.34"
	s.DestIsIP = true

	out := captureStdout(t, func() {
		NewColorPrinter(Config{}).PrintProbeSuccess(s)
	})

	wantLines(t, out, "Reply from 93.184.216.34 on port 443")
	wantNoLines(t, out, "(93.184.216.34)")
}

func TestColorProbeTimestampAndSourceAddress(t *testing.T) {
	s := testStats()
	s.LocalAddr = &net.TCPAddr{IP: net.ParseIP("192.168.1.10"), Port: 4321}

	cfg := Config{WithTimestamp: true, WithSourceAddress: true}

	for _, tt := range []struct {
		name  string
		print func(p *ColorPrinter)
	}{
		{"success", func(p *ColorPrinter) { p.PrintProbeSuccess(s) }},
		{"failure", func(p *ColorPrinter) { p.PrintProbeFailure(s) }},
	} {
		t.Run(tt.name, func(t *testing.T) {
			out := captureStdout(t, func() {
				tt.print(NewColorPrinter(cfg))
			})

			wantLines(t, out, "using 192.168.1.10:4321 ", time.Now().Format("2006-01-02"))
		})
	}
}

// An IPv6 link-local address carries a zone ID, e.g. fe80::1%eth0. The
// probe line is built first and then printed, so handing it to a Printf as
// the format string turned that % into "%!e(MISSING)".
func TestColorPrinter_ZoneIDInTargetIsNotTreatedAsAVerb(t *testing.T) {
	s := &stats.Statistics{
		Hostname:                "fe80::1%eth0",
		Port:                    80,
		Protocol:                "TCP",
		OngoingSuccessfulProbes: 1,
	}

	for _, tc := range []struct {
		name  string
		print func(p *ColorPrinter)
	}{
		{"success", func(p *ColorPrinter) { p.PrintProbeSuccess(s) }},
		{"failure", func(p *ColorPrinter) { p.PrintProbeFailure(s) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out := captureStdout(t, func() {
				tc.print(NewColorPrinter(Config{}))
			})

			if strings.Contains(out, "%!") {
				t.Errorf("output has a formatting error in it: %q", out)
			}
			if !strings.Contains(out, "fe80::1%eth0") {
				t.Errorf("output does not contain the target verbatim: %q", out)
			}
		})
	}
}

// Without -I there is no source address to show, so --show-source-address has
// to leave the "using" part out rather than print an empty one.
func TestColorProbeWithoutASourceAddress(t *testing.T) {
	s := &stats.Statistics{
		Hostname:                "example.com",
		Port:                    443,
		Protocol:                "TCP",
		OngoingSuccessfulProbes: 1,
	}

	for _, tc := range []struct {
		name  string
		print func(p *ColorPrinter)
	}{
		{"success", func(p *ColorPrinter) { p.PrintProbeSuccess(s) }},
		{"failure", func(p *ColorPrinter) { p.PrintProbeFailure(s) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out := captureStdout(t, func() {
				tc.print(NewColorPrinter(Config{WithSourceAddress: true}))
			})

			if strings.Contains(out, "using ") {
				t.Errorf("output = %q, want no source address", out)
			}
		})
	}
}

// When the hostname is resolved for every probe, the probe line says how
// long that took instead of taking up a line of its own.
func TestColorProbeShowsResolutionInline(t *testing.T) {
	s := testStats()
	s.ResolvedThisProbe = true

	for _, tt := range []struct {
		name  string
		print func(p *ColorPrinter)
	}{
		{"success", func(p *ColorPrinter) { p.PrintProbeSuccess(s) }},
		{"failure", func(p *ColorPrinter) { p.PrintProbeFailure(s) }},
	} {
		t.Run(tt.name, func(t *testing.T) {
			out := captureStdout(t, func() {
				tt.print(NewColorPrinter(Config{}))
			})

			wantLines(t, out, "(resolved in 12.000 ms)")
		})
	}
}

func TestColorProbeUDPFailureReason(t *testing.T) {
	tests := []struct {
		name     string
		rejected bool
		reason   string
		want     string
	}{
		{"refused", true, stats.FailureRefused, "(port unreachable)"},
		{"silent", false, stats.FailureTimedOut, "(port may still be open)"},
		// The datagram never left, so the port cannot be open as far as we
		// know, and the reason says why instead.
		{"never sent", false, stats.FailureNetworkUnreachable, "(network unreachable)\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := testStats()
			s.Protocol = config.UDP
			s.UDP = stats.UDPInfo{ProbeNumber: 7, Rejected: tt.rejected}
			s.FailureReason = tt.reason

			out := captureStdout(t, func() {
				NewColorPrinter(Config{}).PrintProbeFailure(s)
			})

			wantLines(t, out, "UDP_conn=5 "+tt.want)
		})
	}
}

// Verbose adds an indented block under the probe line, saying which probe a
// reply belongs to.
func TestColorProbeVerboseUDPDetails(t *testing.T) {
	s := testStats()
	s.Protocol = config.UDP
	s.UDP = stats.UDPInfo{ProbeNumber: 7, Echoed: true, ReplySize: 12}

	out := captureStdout(t, func() {
		NewColorPrinter(Config{Verbose: true}).PrintProbeSuccess(s)
	})

	wantLines(t, out, "    server echoed back probe 7\n")
}

func TestColorProbeHTTPStatus(t *testing.T) {
	s := testStats()
	s.Protocol = config.HTTPS
	s.HTTP = stats.HTTPInfo{
		StatusCode:      200,
		Status:          "200 OK",
		Proto:           "HTTP/2.0",
		TLSVersion:      "TLS 1.3",
		TLSCipherSuite:  "TLS_AES_128_GCM_SHA256",
		CertExpiry:      time.Now().Add(48 * time.Hour),
		ConnectDuration: 10 * time.Millisecond,
		TLSDuration:     5 * time.Millisecond,
		TimeToFirstByte: 20 * time.Millisecond,
	}

	t.Run("the probe line carries the status", func(t *testing.T) {
		out := captureStdout(t, func() {
			NewColorPrinter(Config{}).PrintProbeSuccess(s)
		})

		wantLines(t, out, "HTTPS_conn=2 status=200 time=3.500 ms")
		wantNoLines(t, out, "TLS 1.3")
	})

	t.Run("verbose adds the details underneath", func(t *testing.T) {
		out := captureStdout(t, func() {
			NewColorPrinter(Config{Verbose: true}).PrintProbeSuccess(s)
		})

		wantLines(t, out,
			"    HTTP/2.0 200 OK\n",
			"    TLS 1.3 TLS_AES_128_GCM_SHA256\n",
			"connect=10.000 ms",
			"tls=5.000 ms",
			"ttfb=20.000 ms",
		)
	})
}

func TestColorPrintStatistics(t *testing.T) {
	out := captureStdout(t, func() {
		NewColorPrinter(Config{}).PrintStatistics(fullSummaryStats())
	})

	want := `
--- example.com (93.184.216.36) TCPing statistics ---
4 TCP probes sent to port 443, 25.00% failed

succeeded:       3
failed:          1 in 1 outage
last success:    2026-12-25 16:00:04
last failure:    2026-12-25 16:00:03
uptime:          3 seconds
downtime:        1 second
longest uptime:  2 seconds from 2026-12-25 16:00:00 to 2026-12-25 16:00:02
longest outage:  1 second from 2026-12-25 16:00:02 to 2026-12-25 16:00:03
hostname:        retried 2 times, 3 lookups failed
IP changes:      2
  started with   93.184.216.34
  changed to     93.184.216.35 at 2026-12-25 16:00:02, lookup took 9.000 ms
  changed to     93.184.216.36 at 2026-12-25 16:00:03, lookup took 14.210 ms
rtt:             1.000 min / 2.000 avg / 3.000 max / 0.500 stddev ms
started:         2026-12-25 16:00:00
ended:           2026-12-25 16:00:04
duration:        00:00:04

`

	if out != want {
		t.Errorf("summary =\n%s\nwant =\n%s", out, want)
	}
}

// fullSummaryStats is a run that fills in every line of the summary.
func fullSummaryStats() *stats.Statistics {
	start := time.Date(2026, 12, 25, 16, 0, 0, 0, time.Local)
	at := func(seconds int) time.Time { return start.Add(time.Duration(seconds) * time.Second) }

	s := testStats()
	s.IP = netip.MustParseAddr("93.184.216.36")
	s.TotalSuccessfulProbes = 3
	s.TotalUnsuccessfulProbes = 1
	s.TotalOutages = 1
	s.LastSuccessfulProbe = at(4)
	s.LastUnsuccessfulProbe = at(3)
	s.TotalUptime = 3 * time.Second
	s.TotalDowntime = time.Second
	s.LongestUptime = stats.LongestTime{Start: at(0), End: at(2), Duration: 2 * time.Second}
	s.LongestDowntime = stats.LongestTime{Start: at(2), End: at(3), Duration: time.Second}
	s.RetriedHostnameLookups = 2
	s.FailedHostnameLookups = 3
	s.HostnameChanges = []stats.HostnameChange{
		{Addr: netip.MustParseAddr("93.184.216.34"), When: at(0), Duration: 12 * time.Millisecond},
		{Addr: netip.MustParseAddr("93.184.216.35"), When: at(2), Duration: 9 * time.Millisecond},
		{Addr: netip.MustParseAddr("93.184.216.36"), When: at(3), Duration: 14210 * time.Microsecond},
	}
	s.RTTResults = stats.RTTResult{Min: 1, Average: 2, Max: 3, StdDev: 0.5}
	s.StartTime = at(0)
	s.EndTime = at(4)

	return s
}

// A run longer than a day keeps counting the hours instead of starting
// over at 00:00:00.
func TestColorStatisticsDurationPastADay(t *testing.T) {
	s := testStats()
	s.TotalSuccessfulProbes = 1
	s.EndTime = s.StartTime.Add(25 * time.Hour)

	out := captureStdout(t, func() {
		NewColorPrinter(Config{}).PrintStatistics(s)
	})

	wantLines(t, out, "duration:        25:00:00\n")
}

// A run that never succeeded, against an IP, has nothing to say about
// latency, hostname lookups or an end time.
func TestColorStatisticsLeavesOutWhatDidNotHappen(t *testing.T) {
	s := testStats()
	s.Hostname = "93.184.216.34"
	s.DestIsIP = true
	s.TotalSuccessfulProbes = 0
	s.TotalUnsuccessfulProbes = 2
	s.LastUnsuccessfulProbe = time.Now()

	out := captureStdout(t, func() {
		NewColorPrinter(Config{}).PrintStatistics(s)
	})

	wantLines(t, out,
		"--- 93.184.216.34 TCPing statistics ---\n",
		"last success:    never\n",
	)

	wantNoLines(t, out,
		"rtt:",
		"hostname:",
		"IP changes:",
		"longest uptime:",
		"longest outage:",
		"ended:",
	)
}

// Only one lookup was retried, so the line has to read "1 time".
func TestColorStatisticsSingleResolveRetry(t *testing.T) {
	s := testStats()
	s.RetriedHostnameLookups = 1

	out := captureStdout(t, func() {
		NewColorPrinter(Config{}).PrintStatistics(s)
	})

	wantLines(t, out, "hostname:        retried 1 time\n")
}

// No lookup failed, so the summary does not mention failed lookups at all.
func TestColorStatisticsNoFailedLookups(t *testing.T) {
	out := captureStdout(t, func() {
		NewColorPrinter(Config{}).PrintStatistics(testStats())
	})

	wantLines(t, out, "hostname:        retried 0 times\n")
}

// Only one lookup failed, so the line has to read "1 lookup".
func TestColorStatisticsSingleFailedLookup(t *testing.T) {
	s := testStats()
	s.FailedHostnameLookups = 1

	out := captureStdout(t, func() {
		NewColorPrinter(Config{}).PrintStatistics(s)
	})

	wantLines(t, out, "hostname:        retried 0 times, 1 lookup failed\n")
}

// The address the run started with is not a change, so a run that kept it has
// no changes to list.
func TestColorStatisticsNoIPChanges(t *testing.T) {
	s := testStats()
	s.HostnameChanges = []stats.HostnameChange{
		{Addr: netip.MustParseAddr("93.184.216.34"), When: time.Now(), Duration: 12 * time.Millisecond},
	}

	out := captureStdout(t, func() {
		NewColorPrinter(Config{}).PrintStatistics(s)
	})

	wantNoLines(t, out, "IP changes:", "started with")
}

func TestColorSimpleMessages(t *testing.T) {
	s := testStats()
	s.EndedDowntime = 2 * time.Second
	s.EndedUptime = 5 * time.Second

	tests := []struct {
		name  string
		print func(p *ColorPrinter)
		want  string
	}{
		{
			name:  "retry",
			print: func(p *ColorPrinter) { p.PrintRetryingToResolve("example.com") },
			want:  "Retrying to resolve example.com\n",
		},
		{
			name:  "error",
			print: func(p *ColorPrinter) { p.PrintError("could not resolve %s", "example.com") },
			want:  "could not resolve example.com\n",
		},
	}

	t.Run("the probe lines carry the period they ended", func(t *testing.T) {
		failure := captureStdout(t, func() {
			NewColorPrinter(Config{}).PrintProbeFailure(s)
		})
		wantLines(t, failure, "(after 5 seconds of uptime)\n")

		success := captureStdout(t, func() {
			NewColorPrinter(Config{}).PrintProbeSuccess(s)
		})
		wantLines(t, success, "(after 2 seconds of downtime)\n")
	})

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out := captureStdout(t, func() {
				tt.print(NewColorPrinter(Config{}))
			})

			if out != tt.want {
				t.Errorf("output = %q, want %q", out, tt.want)
			}
		})
	}
}

// Shutdown is what prints the summary on exit, so it has to print the same
// thing PrintStatistics does, unless --no-stats says otherwise.
func TestColorShutdownPrintsStatistics(t *testing.T) {
	s := testStats()

	out := captureStdout(t, func() {
		NewColorPrinter(Config{}).Shutdown(s)
	})

	wantLines(t, out, "TCPing statistics ---\n")
}

func TestColorShutdownOmitsStatistics(t *testing.T) {
	s := testStats()

	out := captureStdout(t, func() {
		NewColorPrinter(Config{OmitStatistics: true}).Shutdown(s)
	})

	if out != "" {
		t.Errorf("output = %q, want it to be empty", out)
	}
}

// With --no-color, the printer must not emit any ANSI escape codes even when
// the terminal has color turned on.
func TestColorNoColorEmitsNoEscapeCodes(t *testing.T) {
	s := fullSummaryStats()
	s.EndedDowntime = 2 * time.Second
	s.EndedUptime = 5 * time.Second

	out := captureColoredStdout(t, func() {
		p := NewColorPrinter(Config{NoColor: true, Verbose: true})
		p.PrintStart(s)
		p.PrintNameResolutionDuration(s)
		p.PrintProbeSuccess(s)
		p.PrintProbeFailure(s)
		p.PrintRetryingToResolve("example.com")
		p.PrintError("could not connect")
		p.PrintStatistics(s)
	})

	if out == "" {
		t.Fatal("output is empty, want plain text output")
	}

	if strings.Contains(out, "\033[") {
		t.Errorf("output with NoColor=true contains ANSI escape codes: %q", out)
	}
}

// The color a line comes out in is what tells the user at a glance whether a
// probe answered, so the ones that carry that meaning are checked here. The
// labels in the summary are decoration and are left alone on purpose.
func TestColorProbeLineColors(t *testing.T) {
	for _, tc := range []struct {
		name  string
		want  string
		print func(p *ColorPrinter, s *stats.Statistics)
	}{
		{"reply is light green", lightGreenCode, (*ColorPrinter).PrintProbeSuccess},
		{"no reply is red", redCode, (*ColorPrinter).PrintProbeFailure},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out := captureColoredStdout(t, func() {
				tc.print(NewColorPrinter(Config{}), testStats())
			})

			if !strings.HasPrefix(out, tc.want) {
				t.Errorf("output = %q, want it to start with %q", out, tc.want)
			}
		})
	}
}

func TestColorPacketLossColors(t *testing.T) {
	for _, tc := range []struct {
		name         string
		successful   uint
		unsuccessful uint
		want         string
	}{
		{"no loss is green", 10, 0, greenCode + "0.00%"},
		{"some loss is light yellow", 9, 1, lightYellowCode + "10.00%"},
		{"heavy loss is red", 5, 5, redCode + "50.00%"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := testStats()
			s.TotalSuccessfulProbes = tc.successful
			s.TotalUnsuccessfulProbes = tc.unsuccessful

			out := captureColoredStdout(t, func() {
				NewColorPrinter(Config{}).PrintStatistics(s)
			})

			wantLines(t, out, tc.want+resetCode)
		})
	}
}

func TestColorProbesThatNeverHappenedKeepTheirMeaning(t *testing.T) {
	out := captureColoredStdout(t, func() {
		NewColorPrinter(Config{}).PrintStatistics(testStats())
	})

	wantLines(t,
		out,
		"last success:    "+resetCode+redCode+"never\n"+resetCode,
		"last failure:    "+resetCode+greenCode+"never\n"+resetCode,
	)
}

func TestColorFailedLookupsAreRed(t *testing.T) {
	s := testStats()
	s.FailedHostnameLookups = 3

	out := captureColoredStdout(t, func() {
		NewColorPrinter(Config{}).PrintStatistics(s)
	})

	wantLines(t, out, redCode+"3 lookups failed"+resetCode)
}

func TestColorErrorAndRetryColors(t *testing.T) {
	out := captureColoredStdout(t, func() {
		NewColorPrinter(Config{}).PrintError("could not connect")
	})
	wantLines(t, out, redCode+"could not connect\n"+resetCode)

	out = captureColoredStdout(t, func() {
		NewColorPrinter(Config{}).PrintRetryingToResolve("example.com")
	})
	wantLines(t, out, lightYellowCode+"Retrying to resolve example.com\n"+resetCode)
}

// The summary is built up in memory and printed once, so a colored piece has
// to land in the writer it was given and not on the terminal.
func TestColorPiecesGoToTheGivenWriter(t *testing.T) {
	var msg strings.Builder

	out := captureColoredStdout(t, func() {
		p := NewColorPrinter(Config{})
		p.fprint(&msg, redCode, "%d down", 3)
		p.fprint(&msg, greenCode, "%s", "")
	})

	if out != "" {
		t.Errorf("stdout = %q, want it to be empty", out)
	}
	if want := redCode + "3 down" + resetCode; msg.String() != want {
		t.Errorf("writer got %q, want %q", msg.String(), want)
	}
}
