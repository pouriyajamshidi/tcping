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

func TestTerminalProbeTimestampAndSourceAddress(t *testing.T) {
	s := testStats()
	s.LocalAddr = &net.TCPAddr{IP: net.ParseIP("192.168.1.10"), Port: 4321}

	cfg := Config{WithTimestamp: true, WithSourceAddress: true}

	out := captureStdout(t, func() {
		NewTerminalPrinter(cfg).PrintProbeSuccess(s)
	})

	wantLines(t, out, "using 192.168.1.10:4321 ", time.Now().Format("2006-01-02"))
}

// An IPv6 link-local address carries a zone ID, e.g. fe80::1%eth0. The
// probe line is built first and then printed, so handing it to a Printf as
// the format string turned that % into "%!e(MISSING)".
func TestTerminalPrinter_ZoneIDInTargetIsNotTreatedAsAVerb(t *testing.T) {
	s := testStats()
	s.Hostname = "fe80::1%eth0"
	s.DestIsIP = true

	out := captureStdout(t, func() {
		NewTerminalPrinter(Config{}).PrintProbeSuccess(s)
	})

	if want := "Reply from fe80::1%eth0 on port 443 TCP_conn=2 time=3.500 ms\n"; out != want {
		t.Errorf("output = %q, want %q", out, want)
	}
}

// A probe that never connected, without -I, has no source address, so
// --show-source-address has to leave the "using" part out rather than print
// an empty one.
func TestTerminalProbeWithoutASourceAddress(t *testing.T) {
	out := captureStdout(t, func() {
		NewTerminalPrinter(Config{WithSourceAddress: true}).PrintProbeFailure(testStats())
	})

	if want := "No reply from example.com (93.184.216.34) on port 443 TCP_conn=5\n"; out != want {
		t.Errorf("output = %q, want %q", out, want)
	}
}

func TestTerminalProbeUDPFailureReason(t *testing.T) {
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
				NewTerminalPrinter(Config{}).PrintProbeFailure(s)
			})

			wantLines(t, out, "UDP_conn=5 "+tt.want)
		})
	}
}

// Verbose adds an indented block under the probe line, saying which probe a
// reply belongs to.
func TestTerminalProbeVerboseUDPDetails(t *testing.T) {
	tests := []struct {
		name  string
		udp   stats.UDPInfo
		print func(p *TerminalPrinter, s *stats.Statistics)
		want  string
	}{
		{"echoed", stats.UDPInfo{ProbeNumber: 7, Echoed: true, ReplySize: 12}, (*TerminalPrinter).PrintProbeSuccess, "    server echoed back probe 7\n"},
		{"some other reply", stats.UDPInfo{ProbeNumber: 7, ReplySize: 12}, (*TerminalPrinter).PrintProbeSuccess, "    reply of 12 bytes did not match probe 7\n"},
		{"refused", stats.UDPInfo{ProbeNumber: 7, Rejected: true}, (*TerminalPrinter).PrintProbeFailure, "    probe 7 was refused\n"},
		{"silent", stats.UDPInfo{ProbeNumber: 7}, (*TerminalPrinter).PrintProbeFailure, "    probe 7 got no reply\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := testStats()
			s.Protocol = config.UDP
			s.UDP = tt.udp

			out := captureStdout(t, func() {
				tt.print(NewTerminalPrinter(Config{Verbose: true}), s)
			})

			if _, details, _ := strings.Cut(out, "\n"); details != tt.want {
				t.Errorf("details = %q, want %q", details, tt.want)
			}
		})
	}
}

// The status goes on the probe line whenever the server answered, and
// verbose adds what else the probe learned underneath. TestRunTranscript_FullPage
// covers the download time and the page size.
func TestTerminalProbeHTTPDetails(t *testing.T) {
	answer := stats.HTTPInfo{
		StatusCode:      200,
		Status:          "200 OK",
		Proto:           "HTTP/2.0",
		TLSVersion:      "TLS 1.3",
		TLSCipherSuite:  "TLS_AES_128_GCM_SHA256",
		CertExpiry:      time.Now().Add(49 * time.Hour),
		ConnectDuration: 10 * time.Millisecond,
		TLSDuration:     5 * time.Millisecond,
		TimeToFirstByte: 20 * time.Millisecond,
	}

	expired := answer
	expired.CertExpiry = time.Now().Add(-time.Hour)

	plainAnswer := stats.HTTPInfo{
		StatusCode:      200,
		Status:          "200 OK",
		Proto:           "HTTP/1.1",
		ConnectDuration: 10 * time.Millisecond,
		TimeToFirstByte: 20 * time.Millisecond,
	}

	unavailable := plainAnswer
	unavailable.StatusCode = 503
	unavailable.Status = "503 Service Unavailable"

	const reply = "Reply from example.com (93.184.216.34) on port 443 "
	const noReply = "No reply from example.com (93.184.216.34) on port 443 "

	tests := []struct {
		name     string
		protocol config.Protocol
		http     stats.HTTPInfo
		reason   string // Why the probe failed. Empty when it did not.
		verbose  bool
		want     string
	}{
		{
			name:     "https with verbose",
			protocol: config.HTTPS,
			http:     answer,
			verbose:  true,
			want: reply + "HTTPS_conn=2 status=200 time=3.500 ms\n" +
				"    HTTP/2.0 200 OK\n" +
				"    TLS 1.3 TLS_AES_128_GCM_SHA256\n" +
				"    certificate expires " + answer.CertExpiry.Format("2006-01-02") + " (2 days)\n" +
				"    connect=10.000 ms tls=5.000 ms ttfb=20.000 ms\n",
		},
		{
			name:     "a certificate that expired an hour ago",
			protocol: config.HTTPS,
			http:     expired,
			verbose:  true,
			want: reply + "HTTPS_conn=2 status=200 time=3.500 ms\n" +
				"    HTTP/2.0 200 OK\n" +
				"    TLS 1.3 TLS_AES_128_GCM_SHA256\n" +
				"    certificate expired " + expired.CertExpiry.Format("2006-01-02") + "\n" +
				"    connect=10.000 ms tls=5.000 ms ttfb=20.000 ms\n",
		},
		{
			name:     "https without verbose",
			protocol: config.HTTPS,
			http:     answer,
			want:     reply + "HTTPS_conn=2 status=200 time=3.500 ms\n",
		},
		{
			name:     "plain http has no TLS parts",
			protocol: config.HTTP,
			http:     plainAnswer,
			verbose:  true,
			want: reply + "HTTP_conn=2 status=200 time=3.500 ms\n" +
				"    HTTP/1.1 200 OK\n" +
				"    connect=10.000 ms ttfb=20.000 ms\n",
		},
		{
			name:     "an error status is still an answer",
			protocol: config.HTTP,
			http:     unavailable,
			reason:   unavailable.Status,
			verbose:  true,
			want: noReply + "HTTP_conn=5 status=503\n" +
				"    HTTP/1.1 503 Service Unavailable\n" +
				"    connect=10.000 ms ttfb=20.000 ms\n",
		},
		{
			name:     "nothing answered",
			protocol: config.HTTPS,
			reason:   stats.FailureTimedOut,
			verbose:  true,
			want:     noReply + "HTTPS_conn=5\n",
		},
		{
			name:     "a tcp probe never shows any of it",
			protocol: config.TCP,
			http:     answer,
			verbose:  true,
			want:     reply + "TCP_conn=2 time=3.500 ms\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := testStats()
			s.Protocol = tt.protocol
			s.HTTP = tt.http
			s.FailureReason = tt.reason

			out := captureStdout(t, func() {
				p := NewTerminalPrinter(Config{Verbose: tt.verbose})
				if tt.reason == "" {
					p.PrintProbeSuccess(s)
				} else {
					p.PrintProbeFailure(s)
				}
			})

			if out != tt.want {
				t.Errorf("output =\n%s\nwant =\n%s", out, tt.want)
			}
		})
	}
}

func TestTerminalPrintStatistics(t *testing.T) {
	out := captureStdout(t, func() {
		NewTerminalPrinter(Config{}).PrintStatistics(fullSummaryStats())
	})

	want := `
--- example.com (93.184.216.36) TCPing statistics ---
4 TCP probes sent to port 443, 25.00% failed

succeeded:         3
failed:            1 in 1 outage
last success:      2026-12-25 16:00:04
last failure:      2026-12-25 16:00:03
uptime:            3 seconds
downtime:          1 second
longest uptime:    2 seconds from 2026-12-25 16:00:00 to 2026-12-25 16:00:02
longest downtime:  1 second from 2026-12-25 16:00:02 to 2026-12-25 16:00:03
hostname:          retried 2 times, 3 lookups failed
IP changes:        2
  started with     93.184.216.34
  changed to       93.184.216.35 at 2026-12-25 16:00:02, lookup took 9.000 ms
  changed to       93.184.216.36 at 2026-12-25 16:00:03, lookup took 14.210 ms
rtt:               1.000 min / 2.000 avg / 3.000 max / 0.500 stddev ms
started:           2026-12-25 16:00:00
ended:             2026-12-25 16:00:04
duration:          00:00:04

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

// Only one lookup was retried and only one failed, so the line has to read
// "1 time" and "1 lookup".
func TestTerminalStatisticsSingleRetryAndFailedLookup(t *testing.T) {
	s := testStats()
	s.RetriedHostnameLookups = 1
	s.FailedHostnameLookups = 1

	out := captureStdout(t, func() {
		NewTerminalPrinter(Config{}).PrintStatistics(s)
	})

	wantLines(t, out, "hostname:          retried 1 time, 1 lookup failed\n")
}

// With --no-stats, exiting prints no summary at all.
func TestTerminalShutdownOmitsStatistics(t *testing.T) {
	out := captureStdout(t, func() {
		NewTerminalPrinter(Config{OmitStatistics: true}).Shutdown(testStats())
	})

	if out != "" {
		t.Errorf("output = %q, want it to be empty", out)
	}
}

// With --no-color, the printer must not emit any ANSI escape codes even when
// the terminal has color turned on.
func TestTerminalNoColorEmitsNoEscapeCodes(t *testing.T) {
	s := fullSummaryStats()
	s.EndedDowntime = 2 * time.Second
	s.EndedUptime = 5 * time.Second

	out := captureColoredStdout(t, func() {
		p := NewTerminalPrinter(Config{NoColor: true, Verbose: true})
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
// labels in the summary are decoration and are left alone on purpose. A TCP
// probe has no details to print under its line, so no escape codes for them
// may follow it either.
func TestColorProbeLineColors(t *testing.T) {
	for _, tc := range []struct {
		name  string
		print func(p *TerminalPrinter, s *stats.Statistics)
		want  string
	}{
		{
			"reply is light green",
			(*TerminalPrinter).PrintProbeSuccess,
			lightGreenCode + "Reply from example.com (93.184.216.34) on port 443 TCP_conn=2 time=3.500 ms\n" + resetCode,
		},
		{
			"no reply is red",
			(*TerminalPrinter).PrintProbeFailure,
			redCode + "No reply from example.com (93.184.216.34) on port 443 TCP_conn=5\n" + resetCode,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out := captureColoredStdout(t, func() {
				tc.print(NewTerminalPrinter(Config{}), testStats())
			})

			if out != tc.want {
				t.Errorf("output = %q, want %q", out, tc.want)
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
				NewTerminalPrinter(Config{}).PrintStatistics(s)
			})

			wantLines(t, out, tc.want+resetCode)
		})
	}
}

func TestColorProbesThatNeverHappenedKeepTheirMeaning(t *testing.T) {
	out := captureColoredStdout(t, func() {
		NewTerminalPrinter(Config{}).PrintStatistics(testStats())
	})

	wantLines(t,
		out,
		"last success:      "+resetCode+redCode+"never\n"+resetCode,
		"last failure:      "+resetCode+greenCode+"never\n"+resetCode,
	)
}

func TestColorFailedLookupsAreRed(t *testing.T) {
	s := testStats()
	s.FailedHostnameLookups = 3

	out := captureColoredStdout(t, func() {
		NewTerminalPrinter(Config{}).PrintStatistics(s)
	})

	wantLines(t, out, redCode+"3 lookups failed"+resetCode)
}

func TestColorErrorAndRetryColors(t *testing.T) {
	out := captureColoredStdout(t, func() {
		NewTerminalPrinter(Config{}).PrintError("could not connect")
	})
	wantLines(t, out, redCode+"could not connect\n"+resetCode)

	out = captureColoredStdout(t, func() {
		NewTerminalPrinter(Config{}).PrintRetryingToResolve("example.com")
	})
	wantLines(t, out, lightYellowCode+"Retrying to resolve example.com\n"+resetCode)
}
