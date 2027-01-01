package printers

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/pouriyajamshidi/tcping/v3/config"
	"github.com/pouriyajamshidi/tcping/v3/dns"
	"github.com/pouriyajamshidi/tcping/v3/nic"
	"github.com/pouriyajamshidi/tcping/v3/probe"
	"github.com/pouriyajamshidi/tcping/v3/stats"
)

// These tests replay a whole run through the real Runner and a real printer
// and check what it produced. The per-method tests elsewhere in this package
// cannot see a line that is right on its own but wrong for the run it appeared
// in, which is how the totals and the uptime and downtime reports drifted
// apart from what actually happened.

// scriptedPinger answers each probe from a fixed list of outcomes, so a run
// can be replayed without touching the network. after runs once the outcome
// at that index has been handed out, which is where a test presses "Enter".
type scriptedPinger struct {
	outcomes []bool
	next     int
	after    func(probeIndex int)
}

func (p *scriptedPinger) Ping(context.Context, netip.Addr) (probe.Result, error) {
	index := p.next
	p.next++

	if p.after != nil {
		defer p.after(index)
	}

	// The round trip time every reply reports. It is also one that turns
	// into 2.0999999046325684 when an output forgets to round it.
	time.Sleep(2100 * time.Microsecond)

	if index < len(p.outcomes) && p.outcomes[index] {
		return probe.Result{}, nil
	}

	return probe.Result{}, errors.New("connection refused")
}

// scriptedRun is one replayed run: which probes succeed, where their results
// go, and after how many probes the user presses "Enter" for a mid-run
// summary. Zero means they never do.
type scriptedRun struct {
	printer           probe.Printer
	hostname          string // example.com when not given.
	targetIsIP        bool
	outcomes          []bool
	showFailuresOnly  bool
	enterAfter        int
	protocol          config.Protocol // TCP when not given.
	proxy             *url.URL
	resolver          *dns.Resolver // When given, looks the hostname up before every probe, unless retryResolveAfter is set.
	retryResolveAfter uint          // -r: looks the hostname up again after every that many failures in a row.
}

// run probes once per entry in outcomes and returns everything that reached
// the terminal, including the summary printed on the way out. The probes go
// out a second apart on a fake clock, so it takes no real time and every
// duration in the output is exact. Only the run itself uses that clock: a
// printer's own goroutines and the final summary stay outside of it, since
// the fake clock stands still while something waits on the network.
func (r scriptedRun) run(t *testing.T) string {
	t.Helper()

	protocol := r.protocol
	if protocol == "" {
		protocol = config.TCP
	}

	hostname := r.hostname
	if hostname == "" {
		hostname = "example.com"
	}

	cfg := config.Config{
		Hostname:                   hostname,
		IP:                         netip.MustParseAddr("93.184.216.34"),
		TargetIsIP:                 r.targetIsIP,
		Port:                       443,
		Protocol:                   protocol,
		Proxy:                      r.proxy,
		NameResolutionDuration:     12 * time.Millisecond,
		IntervalBetweenProbes:      time.Second,
		ProbesBeforeQuit:           uint(len(r.outcomes)),
		ShowFailuresOnly:           r.showFailuresOnly,
		Resolver:                   r.resolver,
		ResolveEveryProbe:          r.resolver != nil && r.retryResolveAfter == 0,
		RetryResolveAfterNFailures: r.retryResolveAfter,
	}

	// Through a proxy, the proxy looks the hostname up, so there is no
	// address and no lookup time, the same as internal/cli leaves them.
	if r.proxy != nil {
		cfg.IP = netip.Addr{}
		cfg.NameResolutionDuration = 0
	}

	return captureStdout(t, func() {
		var s *stats.Statistics

		synctest.Test(t, func(*testing.T) {
			requests := make(chan struct{}, 1)

			pinger := &scriptedPinger{outcomes: r.outcomes}
			if r.enterAfter > 0 {
				pinger.after = func(index int) {
					if index+1 == r.enterAfter {
						requests <- struct{}{}
					}
				}
			}

			s = stats.NewStatistics(cfg)
			probe.NewRunner(pinger, r.printer, cfg, s, requests).Run(context.Background())
		})

		r.printer.Shutdown(s)
	})
}

var timestampPattern = regexp.MustCompile(`\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}`)

// maskTimes replaces the dates, which come out differently in every time
// zone, so the rest of a transcript can be compared as plain text.
func maskTimes(out string) string {
	return timestampPattern.ReplaceAllString(out, "<time>")
}

// probeLines is the part of a transcript before the first summary.
func probeLines(out string) string {
	lines, _, _ := strings.Cut(out, "\n---")

	return lines
}

// upDownUp is a run that is up, goes down for two probes, then comes back.
var upDownUp = []bool{true, true, false, false, true, true}

// The uptime that a failure ends, and the downtime that a success ends, are
// reported on the probe line that ended them and nowhere else. Reporting them
// on a line of their own used to repeat a period from an earlier cycle, so a
// recovery claimed an uptime that had ended minutes ago.
func TestRunTranscript_UpDownUp(t *testing.T) {
	out := scriptedRun{printer: NewTerminalPrinter(Config{NoColor: true}), outcomes: upDownUp}.run(t)

	want := `Probing example.com on port 443 over TCP (resolved in 12.000 ms)
Reply from example.com (93.184.216.34) on port 443 TCP_conn=1 time=2.100 ms
Reply from example.com (93.184.216.34) on port 443 TCP_conn=2 time=2.100 ms
No reply from example.com (93.184.216.34) on port 443 TCP_conn=1 (after 2 seconds of uptime)
No reply from example.com (93.184.216.34) on port 443 TCP_conn=2
Reply from example.com (93.184.216.34) on port 443 TCP_conn=1 time=2.100 ms (after 2 seconds of downtime)
Reply from example.com (93.184.216.34) on port 443 TCP_conn=2 time=2.100 ms

--- example.com (93.184.216.34) TCPing statistics ---
6 TCP probes sent to port 443, 33.33% failed

succeeded:         4
failed:            2 in 1 outage
last success:      <time>
last failure:      <time>
uptime:            3 seconds
downtime:          2 seconds
longest uptime:    2 seconds from <time> to <time>
longest downtime:  2 seconds from <time> to <time>
name resolution:   retried 0 times
rtt:               2.100 min / 2.100 avg / 2.100 max / 0.000 stddev ms
started:           <time>
ended:             <time>
duration:          00:00:05

`

	if got := maskTimes(out); got != want {
		t.Errorf("transcript =\n%s\nwant =\n%s", got, want)
	}
}

// An IP target has no hostname to put in front of the address and no lookups
// to report, and a run that never got an answer has no latency or uptime.
func TestRunTranscript_IPTargetThatNeverAnswered(t *testing.T) {
	out := scriptedRun{printer: NewTerminalPrinter(Config{NoColor: true}), hostname: "93.184.216.34", targetIsIP: true, outcomes: []bool{false, false}}.run(t)

	want := `Probing 93.184.216.34 on port 443 over TCP
No reply from 93.184.216.34 on port 443 TCP_conn=1
No reply from 93.184.216.34 on port 443 TCP_conn=2

--- 93.184.216.34 TCPing statistics ---
2 TCP probes sent to port 443, 100.00% failed

succeeded:         0
failed:            2 in 1 outage
last success:      never
last failure:      <time>
uptime:            0 seconds
downtime:          1 second
longest downtime:  1 second from <time> to <time>
started:           <time>
ended:             <time>
duration:          00:00:01

`

	if got := maskTimes(out); got != want {
		t.Errorf("transcript =\n%s\nwant =\n%s", got, want)
	}
}

// A summary with more downtime than its longest downtime is not a bug, it is a
// run with more than one outage. The count is what says so, and it has to
// cover an opening failure, which starts a downtime before anything was up.
func TestRunTranscript_OutageCount(t *testing.T) {
	out := scriptedRun{
		printer:  NewTerminalPrinter(Config{NoColor: true}),
		outcomes: []bool{false, true, true, false, false, true},
	}.run(t)

	wantLines(t, out,
		"failed:            3 in 2 outages\n",
	)
}

// A run that never fails is up for its whole length, so its summary cannot
// report no uptime at all. It used to, because uptime was only added to the
// total once it ended.
func TestRunTranscript_SummaryOfARunThatNeverFailed(t *testing.T) {
	out := scriptedRun{printer: NewTerminalPrinter(Config{NoColor: true}), outcomes: []bool{true, true, true, true}}.run(t)

	wantLines(t, out,
		"4 TCP probes sent to port 443, 0.00% failed\n",
		"\nfailed:            0\n",
		"\nlast failure:      never\n",
		"\nuptime:            3 seconds\n",
		"\ndowntime:          0 seconds\n",
		"\nlongest uptime:    3 seconds from ",
	)
	wantNoLines(t, out, "longest downtime:")
}

// Pressing "Enter" mid-run has to report the run as it stands, not as if it
// had never started. The summary used to leave out the uptime it was in the
// middle of, and to work out its duration from an end time it did not have
// yet, which always printed the same nonsense value.
func TestRunTranscript_MidRunSummary(t *testing.T) {
	out := scriptedRun{
		printer:    NewTerminalPrinter(Config{NoColor: true}),
		outcomes:   []bool{true, true, true, true, true, true},
		enterAfter: 3,
	}.run(t)

	// Everything up to the first "duration:" is the mid-run summary
	// and the probe lines before it. The final summary follows.
	midRun, final, found := strings.Cut(out, "\nduration:")
	if !found {
		t.Fatalf("no summary in the output:\n%s", out)
	}

	wantLines(t, midRun, "\nuptime:            2 seconds\n", "\nlongest uptime:    2 seconds from ")
	wantLines(t, final, "\nuptime:            5 seconds\n", "\nended:             ")

	// The run has not ended, so it has no end time to report.
	if strings.Contains(midRun, "\nended:") {
		t.Errorf("mid-run summary claims the run has ended:\n%s", midRun)
	}

	// The duration used to come out of a zero end time, which always printed
	// 00:12:43.
	var durations []string
	for _, match := range regexp.MustCompile(`\nduration: +(\S+)`).FindAllStringSubmatch(out, -1) {
		durations = append(durations, match[1])
	}

	if want := []string{"00:00:02", "00:00:05"}; !slices.Equal(durations, want) {
		t.Errorf("durations = %v, want %v:\n%s", durations, want, out)
	}
}

// --failures-only means failures only: the successful probes are not printed,
// and neither is the outage they ended, since it is the success line that
// carries it.
func TestRunTranscript_ShowFailuresOnly(t *testing.T) {
	out := scriptedRun{
		printer:          NewTerminalPrinter(Config{NoColor: true}),
		outcomes:         []bool{true, false, true, true},
		showFailuresOnly: true,
	}.run(t)

	want := strings.Join([]string{
		"Probing example.com on port 443 over TCP (resolved in 12.000 ms)",
		"No reply from example.com (93.184.216.34) on port 443 TCP_conn=1 (after 1 second of uptime)",
	}, "\n") + "\n"

	if got := probeLines(out); got != want {
		t.Errorf("transcript =\n%s\nwant =\n%s", got, want)
	}
}

// Through a proxy, the connect time and the source address are those of the
// connection to the proxy, so the run has to say which proxy that was. The
// proxy URL can carry a password, which must never reach the output. The
// proxy looks the hostname up, so no address or lookup time of our own shows
// up anywhere, not even as an empty pair of brackets.
func TestRunTranscript_ThroughAProxy(t *testing.T) {
	proxy, _ := url.Parse("http://user:secret@proxy.example.com:3128")

	out := scriptedRun{
		printer:  NewTerminalPrinter(Config{NoColor: true}),
		outcomes: []bool{true},
		protocol: config.HTTPS,
		proxy:    proxy,
	}.run(t)

	want := strings.Join([]string{
		"Probing example.com on port 443 over HTTPS via proxy http://proxy.example.com:3128",
		"Reply from example.com on port 443 HTTPS_conn=1 time=2.100 ms",
	}, "\n") + "\n"

	if got := probeLines(out); got != want {
		t.Errorf("transcript =\n%s\nwant =\n%s", got, want)
	}

	wantLines(t, out, "\n--- example.com TCPing statistics ---\n")
	wantNoLines(t, out, "()", "resolve", "\nname resolution:", "IP changes:", "user", "secret")
}

// The JSON output is read by other programs, so the run has to come through
// as the same sequence of events the terminal shows as lines.
func TestRunTranscript_JSONEvents(t *testing.T) {
	// The printer picks up stdout when it is created, so it has to be created
	// after the capturing has started.
	out := captureStdout(t, func() {
		scriptedRun{
			printer:    jsonTestPrinter(t, Config{}),
			outcomes:   upDownUp,
			enterAfter: 4,
		}.run(t)
	})

	// "Enter" is pressed after the fourth probe. The probe that ended each
	// period is the one that reports its length, and every failed probe says
	// why. A refusal is left off the terminal line, but a program reading the
	// JSON gets it too.
	want := `{"type":"start","data":{"hostname":"example.com","port":443,"protocol":"TCP","nameResolutionDurationMs":"12.000"}}
{"type":"probe","data":{"hostname":"example.com","ipAddress":"93.184.216.34","port":443,"protocol":"TCP","success":true,"latency":2.1,"connections":1}}
{"type":"probe","data":{"hostname":"example.com","ipAddress":"93.184.216.34","port":443,"protocol":"TCP","success":true,"latency":2.1,"connections":2}}
{"type":"probe","data":{"hostname":"example.com","ipAddress":"93.184.216.34","port":443,"protocol":"TCP","success":false,"connections":1,"endedUptime":"2 seconds","reason":"connection refused"}}
{"type":"probe","data":{"hostname":"example.com","ipAddress":"93.184.216.34","port":443,"protocol":"TCP","success":false,"connections":2,"reason":"connection refused"}}
{"type":"statistics","data":{"hostname":"example.com","ipAddress":"93.184.216.34","port":443,"protocol":"TCP",` +
		`"totalProbes":4,"successfulProbes":2,"unsuccessfulProbes":2,"outages":1,"packetLossPercent":50,"lastSuccessfulProbe":"<time>","lastUnsuccessfulProbe":"<time>",` +
		`"totalUptime":"2 seconds","totalDowntime":"1 second","longestUptime":"2 seconds","longestDowntime":"1 second","latencyMin":2.1,"latencyAvg":2.1,"latencyMax":2.1,"latencyStdDev":0,` +
		`"startTime":"<time>","duration":"00:00:03"}}
{"type":"probe","data":{"hostname":"example.com","ipAddress":"93.184.216.34","port":443,"protocol":"TCP","success":true,"latency":2.1,"connections":1,"endedDowntime":"2 seconds"}}
{"type":"probe","data":{"hostname":"example.com","ipAddress":"93.184.216.34","port":443,"protocol":"TCP","success":true,"latency":2.1,"connections":2}}
{"type":"statistics","data":{"hostname":"example.com","ipAddress":"93.184.216.34","port":443,"protocol":"TCP",` +
		`"totalProbes":6,"successfulProbes":4,"unsuccessfulProbes":2,"outages":1,"packetLossPercent":33.33,"lastSuccessfulProbe":"<time>","lastUnsuccessfulProbe":"<time>",` +
		`"totalUptime":"3 seconds","totalDowntime":"2 seconds","longestUptime":"2 seconds","longestDowntime":"2 seconds","latencyMin":2.1,"latencyAvg":2.1,"latencyMax":2.1,"latencyStdDev":0,` +
		`"startTime":"<time>","endTime":"<time>","duration":"00:00:05"}}
`

	if got := maskTimes(out); got != want {
		t.Errorf("events =\n%s\nwant =\n%s", got, want)
	}
}

// The IP is already in its own field, so repeating it as the hostname would
// only be noise. A run that never got an answer has no latency or uptime to
// report, and leaves them out rather than sending zeros.
func TestRunTranscript_JSONIPTargetThatNeverAnswered(t *testing.T) {
	out := captureStdout(t, func() {
		scriptedRun{
			printer:    jsonTestPrinter(t, Config{}),
			hostname:   "93.184.216.34",
			targetIsIP: true,
			outcomes:   []bool{false},
		}.run(t)
	})

	want := `{"type":"start","data":{"hostname":"93.184.216.34","port":443,"protocol":"TCP"}}
{"type":"probe","data":{"ipAddress":"93.184.216.34","port":443,"protocol":"TCP","success":false,"connections":1,"reason":"connection refused"}}
{"type":"statistics","data":{"ipAddress":"93.184.216.34","port":443,"protocol":"TCP",` +
		`"totalProbes":1,"successfulProbes":0,"unsuccessfulProbes":1,"outages":1,"packetLossPercent":100,"lastUnsuccessfulProbe":"<time>",` +
		`"totalUptime":"0 seconds","totalDowntime":"2.100 ms","longestDowntime":"2.100 ms",` +
		`"startTime":"<time>","endTime":"<time>","duration":"00:00:00"}}
`

	if got := maskTimes(out); got != want {
		t.Errorf("events =\n%s\nwant =\n%s", got, want)
	}
}

// Events from several runs can land in one place, so every probe has to say
// which protocol it used. A failed HTTP probe looks the same as a failed TCP
// one without it.
func TestRunTranscript_JSONProbeProtocol(t *testing.T) {
	for _, protocol := range []config.Protocol{config.TCP, config.HTTP, config.HTTPS, config.UDP} {
		t.Run(string(protocol), func(t *testing.T) {
			out := captureStdout(t, func() {
				scriptedRun{
					printer:  jsonTestPrinter(t, Config{}),
					outcomes: []bool{true, false},
					protocol: protocol,
				}.run(t)
			})

			wantLines(t, out,
				`{"type":"probe","data":{"hostname":"example.com","ipAddress":"93.184.216.34","port":443,"protocol":"`+string(protocol)+`","success":true,`,
				`{"type":"probe","data":{"hostname":"example.com","ipAddress":"93.184.216.34","port":443,"protocol":"`+string(protocol)+`","success":false,`,
			)
		})
	}
}

// Through a proxy there is no address of our own to report, so the JSON
// leaves the field out rather than sending an empty one.
func TestRunTranscript_JSONThroughAProxy(t *testing.T) {
	proxy, _ := url.Parse("http://proxy.example.com:3128")

	out := captureStdout(t, func() {
		scriptedRun{
			printer:  jsonTestPrinter(t, Config{}),
			outcomes: []bool{true, false},
			protocol: config.HTTPS,
			proxy:    proxy,
		}.run(t)
	})

	wantLines(t, out, `"hostname":"example.com"`, `"proxy":"http://proxy.example.com:3128"`)
	wantNoLines(t, out, "ipAddress", "nameResolution", "hostnameResolveRetries")
}

// columnOf is one named column of a CSV, header row included, so a test can
// name a column instead of counting to it.
func columnOf(t *testing.T, rows [][]string, name string) []string {
	t.Helper()

	index := slices.Index(rows[0], name)
	if index < 0 {
		t.Fatalf("no %q column in %v", name, rows[0])
	}

	values := make([]string, len(rows))
	for i, row := range rows {
		values[i] = row[index]
	}

	return values
}

// The CSV rows are what a run leaves behind for later, so they have to add up
// the same way the summary does.
func TestRunTranscript_CSVRows(t *testing.T) {
	path := filepath.Join(t.TempDir(), "run.csv")

	printer, err := NewCSVPrinter(Config{OutputCSVPath: path, CSVNoTimestamp: true})
	if err != nil {
		t.Fatalf("NewCSVPrinter() failed: %v", err)
	}

	out := scriptedRun{printer: printer, outcomes: upDownUp}.run(t)

	statsPath := strings.TrimSuffix(path, ".csv") + "_stats.csv"

	wantOut := "Probing example.com (93.184.216.34) on port 443 over TCP (resolved in 12.000 ms) - saving the results to: " + path +
		"\n\nStatistics have been saved to: " + statsPath + "\n"
	if out != wantOut {
		t.Errorf("transcript =\n%s\nwant =\n%s", out, wantOut)
	}

	// The ended uptime sits on the first failure and the ended downtime on
	// the recovery. Only the failed probes say why they failed.
	wantRows := [][]string{
		{"Reachable", "Hostname", "IP", "Port", "Connection", "Latency(ms)", "Failure Reason", "Ended Uptime", "Ended Downtime"},
		{"true", "example.com", "93.184.216.34", "443", "1", "2.100", "", "", ""},
		{"true", "example.com", "93.184.216.34", "443", "2", "2.100", "", "", ""},
		{"false", "example.com", "93.184.216.34", "443", "1", "", "connection refused", "2 seconds", ""},
		{"false", "example.com", "93.184.216.34", "443", "2", "", "connection refused", "", ""},
		{"true", "example.com", "93.184.216.34", "443", "1", "2.100", "", "", "2 seconds"},
		{"true", "example.com", "93.184.216.34", "443", "2", "2.100", "", "", ""},
	}
	if rows := readCSV(t, path); !slices.EqualFunc(rows, wantRows, slices.Equal) {
		t.Errorf("rows = %q\nwant = %q", rows, wantRows)
	}

	statistics := map[string]string{}
	for _, row := range readCSV(t, statsPath) {
		statistics[row[0]] = row[1]
	}

	for name, want := range map[string]string{"Total Uptime": "3 seconds", "Total Downtime": "2 seconds", "Outages": "1"} {
		if statistics[name] != want {
			t.Errorf("statistic %q = %q, want %q", name, statistics[name], want)
		}
	}
}

// With --resolve-every-probe, the time each lookup took goes into the probe's
// row, the same way the terminal printers put it on the probe line, instead
// of a "Resolved in" line on the terminal for every probe. The lookup that -r
// makes belongs to no probe, so that one is reported on the terminal.
func TestRunTranscript_CSVResolvedInColumn(t *testing.T) {
	// A literal IP is looked up without asking a DNS server.
	resolver, err := dns.NewResolver("", time.Second, false, false, nic.NetworkInterface{})
	if err != nil {
		t.Fatalf("dns.NewResolver() failed: %v", err)
	}

	path := filepath.Join(t.TempDir(), "run.csv")

	printer, err := NewCSVPrinter(Config{OutputCSVPath: path, CSVNoTimestamp: true, ResolveEveryProbe: true})
	if err != nil {
		t.Fatalf("NewCSVPrinter() failed: %v", err)
	}

	out := scriptedRun{printer: printer, hostname: "127.0.0.1", outcomes: upDownUp, resolver: resolver}.run(t)

	wantNoLines(t, out, "Resolved in")

	want := []string{"Resolved In(ms)", "0.000", "0.000", "0.000", "0.000", "0.000", "0.000"}
	if got := columnOf(t, readCSV(t, path), "Resolved In(ms)"); !slices.Equal(got, want) {
		t.Errorf("Resolved In(ms) column = %q, want %q", got, want)
	}

	printer, err = NewCSVPrinter(Config{OutputCSVPath: path, CSVNoTimestamp: true})
	if err != nil {
		t.Fatalf("NewCSVPrinter() failed: %v", err)
	}

	out = scriptedRun{printer: printer, hostname: "127.0.0.1", outcomes: upDownUp, resolver: resolver, retryResolveAfter: 2}.run(t)

	wantLines(t, out, "Retrying to resolve 127.0.0.1\nResolved in 0.000 ms\n")
}

// The terminal shows the time each lookup took on the probe line with
// --resolve-every-probe, and on a line of its own with -r.
func TestRunTranscript_ResolvedIn(t *testing.T) {
	// A literal IP is looked up without asking a DNS server.
	resolver, err := dns.NewResolver("", time.Second, false, false, nic.NetworkInterface{})
	if err != nil {
		t.Fatalf("dns.NewResolver() failed: %v", err)
	}

	everyProbe := scriptedRun{printer: NewTerminalPrinter(Config{NoColor: true}), hostname: "127.0.0.1", outcomes: []bool{true, false, true}, resolver: resolver}.run(t)

	want := strings.Join([]string{
		"Probing 127.0.0.1 on port 443 over TCP (resolved in 12.000 ms)",
		"Reply from 127.0.0.1 (127.0.0.1) on port 443 TCP_conn=1 time=2.100 ms (resolved in 0.000 ms)",
		"No reply from 127.0.0.1 (127.0.0.1) on port 443 TCP_conn=1 (resolved in 0.000 ms) (after 1 second of uptime)",
		"Reply from 127.0.0.1 (127.0.0.1) on port 443 TCP_conn=1 time=2.100 ms (resolved in 0.000 ms) (after 1 second of downtime)",
	}, "\n") + "\n"

	if got := probeLines(everyProbe); got != want {
		t.Errorf("transcript =\n%s\nwant =\n%s", got, want)
	}

	retry := scriptedRun{printer: NewTerminalPrinter(Config{NoColor: true}), hostname: "127.0.0.1", outcomes: []bool{false, true}, resolver: resolver, retryResolveAfter: 1}.run(t)

	want = strings.Join([]string{
		"Probing 127.0.0.1 on port 443 over TCP (resolved in 12.000 ms)",
		"No reply from 127.0.0.1 (93.184.216.34) on port 443 TCP_conn=1",
		"Retrying to resolve 127.0.0.1",
		"Resolved in 0.000 ms",
		"Reply from 127.0.0.1 (127.0.0.1) on port 443 TCP_conn=1 time=2.100 ms (after 1 second of downtime)",
	}, "\n") + "\n"

	if got := probeLines(retry); got != want {
		t.Errorf("transcript =\n%s\nwant =\n%s", got, want)
	}
}

// The outputs meant for programs carry the time of every lookup, whether it
// was made for a probe or by -r.
func TestRunTranscript_LookupTimeReachesEveryOutput(t *testing.T) {
	// A literal IP is looked up without asking a DNS server.
	resolver, err := dns.NewResolver("", time.Second, false, false, nic.NetworkInterface{})
	if err != nil {
		t.Fatalf("dns.NewResolver() failed: %v", err)
	}

	// Each one runs and returns everything that was printed or sent.
	outputs := []struct {
		name       string
		everyProbe string
		retry      string
		run        func(t *testing.T, r scriptedRun) string
	}{
		{
			name:       "JSON",
			everyProbe: `"success":(true|false),[^\n]*"nameResolutionDurationMs":"0.000"`,
			retry:      `{"type":"retry","data":{"hostname":"127.0.0.1"}}\n{"type":"nameResolution","data":{"durationMs":"0.000"}}\n`,
			run: func(t *testing.T, r scriptedRun) string {
				return captureStdout(t, func() {
					r.printer = jsonTestPrinter(t, Config{})
					r.run(t)
				})
			},
		},
		{
			name:       "OTLP",
			everyProbe: `tcping_name_resolution_milliseconds`,
			retry:      `tcping_name_resolution_milliseconds`,
			run: func(t *testing.T, r scriptedRun) string {
				var payloads []otlpPayload
				server := otlpStatusServer(t, nil, &payloads)
				defer server.Close()

				printer, err := NewOTLPPrinter(Config{OTLPURL: server.URL})
				if err != nil {
					t.Fatal(err)
				}
				r.printer = printer
				r.run(t)

				return fmt.Sprintf("%+v", payloads)
			},
		},
		{
			name:       "InfluxDB",
			everyProbe: `tcping_name_resolution,[^\n]* duration_ms=`,
			retry:      `tcping_name_resolution,[^\n]* duration_ms=`,
			run: func(t *testing.T, r scriptedRun) string {
				var writes [][]string
				server := influxDBServer(t, &writes)
				defer server.Close()

				printer, err := NewInfluxDBPrinter(influxDBTestConfig(server.URL))
				if err != nil {
					t.Fatal(err)
				}
				r.printer = printer
				r.run(t)

				return strings.Join(slices.Concat(writes...), "\n")
			},
		},
	}

	for _, output := range outputs {
		t.Run(output.name, func(t *testing.T) {
			out := output.run(t, scriptedRun{hostname: "127.0.0.1", outcomes: upDownUp, resolver: resolver})
			if got := len(regexp.MustCompile(output.everyProbe).FindAllString(out, -1)); got != len(upDownUp) {
				t.Errorf("--resolve-every-probe reported %d lookup times, want one for each of the %d probes:\n%s", got, len(upDownUp), out)
			}

			out = output.run(t, scriptedRun{hostname: "127.0.0.1", outcomes: upDownUp, resolver: resolver, retryResolveAfter: 2})
			if got := len(regexp.MustCompile(output.retry).FindAllString(out, -1)); got != 1 {
				t.Errorf("-r reported %d lookup times, want 1:\n%s", got, out)
			}
		})
	}
}

// failingResolver is a resolver whose lookups always fail, since the DNS
// server it asks answers every question with "no such host".
func failingResolver(t *testing.T) *dns.Resolver {
	t.Helper()

	server, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.ParseIP("127.0.0.1")})
	if err != nil {
		t.Fatalf("failed to start the DNS server: %v", err)
	}
	t.Cleanup(func() { _ = server.Close() })

	go func() {
		buf := make([]byte, 512)
		for {
			n, client, err := server.ReadFrom(buf)
			if err != nil {
				return
			}

			// The answer is the question with two bits of its header
			// changed: this is an answer, and there is no such host.
			buf[2] |= 0x80
			buf[3] = 3
			_, _ = server.WriteTo(buf[:n], client)
		}
	}()

	resolver, err := dns.NewResolver(server.LocalAddr().String(), 5*time.Second, false, false, nic.NetworkInterface{})
	if err != nil {
		t.Fatalf("dns.NewResolver() failed: %v", err)
	}

	// The net package sets itself up on the first lookup, and that must not
	// happen on the fake clock of a run, which later lookups cannot share.
	if _, err := resolver.ResolveHostname(t.Context(), "example.com"); err == nil {
		t.Fatal("the lookup of example.com worked, want it to fail")
	}

	return resolver
}

// A failed name lookup has nothing to do with where the results go, so it
// must not show up as "InfluxDB Error: lookup example.com: no such host". The
// prefix is only for errors from InfluxDB, the OTLP endpoint, the CSV files
// or the database themselves.
func TestRunTranscript_LookupErrorIsNotBlamedOnTheOutput(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	tests := []struct {
		name       string
		newPrinter func() (probe.Printer, error)
	}{
		{"InfluxDB", func() (probe.Printer, error) {
			return NewInfluxDBPrinter(influxDBTestConfig(server.URL))
		}},
		{"OTLP", func() (probe.Printer, error) {
			return NewOTLPPrinter(Config{OTLPURL: server.URL})
		}},
		{"CSV", func() (probe.Printer, error) {
			return NewCSVPrinter(Config{OutputCSVPath: filepath.Join(t.TempDir(), "run.csv"), CSVNoTimestamp: true})
		}},
		{"SQLite", func() (probe.Printer, error) {
			return NewSQLitePrinter(Config{Target: "example.com", Port: 443, OutputSQLitePath: ":memory:"})
		}},
	}

	resolver := failingResolver(t)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			printer, err := tt.newPrinter()
			if err != nil {
				t.Skipf("no %s printer here: %v", tt.name, err)
			}

			stderr := captureStderr(t, func() {
				scriptedRun{printer: printer, outcomes: []bool{true}, resolver: resolver}.run(t)
			})

			lookups := 0
			for line := range strings.Lines(stderr) {
				if !strings.Contains(line, "lookup example.com") {
					continue
				}

				lookups++
				if !strings.HasPrefix(line, "lookup example.com") {
					t.Errorf("the failed lookup was printed as %q", line)
				}
			}

			if lookups != 1 {
				t.Errorf("printed %d failed lookups, want 1:\n%s", lookups, stderr)
			}
		})
	}
}

// -r 3 looks the hostname up again after every 3 failures in a row, as its
// help says, not after every failure once there have been 3. A reply starts
// the count over.
func TestRunTranscript_RetryResolveAfterEveryNFailures(t *testing.T) {
	out := scriptedRun{
		printer:           NewTerminalPrinter(Config{NoColor: true}),
		outcomes:          []bool{false, false, false, false, false, false, false, true, false, false, false, true},
		resolver:          failingResolver(t),
		retryResolveAfter: 3,
	}.run(t)

	var got []string
	for line := range strings.Lines(probeLines(out)) {
		switch {
		case strings.HasPrefix(line, "No reply"):
			got = append(got, "no reply")
		case strings.HasPrefix(line, "Reply"):
			got = append(got, "reply")
		case strings.HasPrefix(line, "Retrying to resolve example.com"):
			got = append(got, "retry")
		case strings.HasPrefix(line, "lookup example.com"):
			got = append(got, "lookup failed")
		default:
			// The "Probing" line at the top.
		}
	}

	want := []string{
		"no reply", "no reply", "no reply", "retry", "lookup failed",
		"no reply", "no reply", "no reply", "retry", "lookup failed",
		"no reply",
		"reply",
		"no reply", "no reply", "no reply", "retry", "lookup failed",
		"reply",
	}

	if !slices.Equal(got, want) {
		t.Errorf("transcript =\n%s\nwant the lines to go %v", probeLines(out), want)
	}
}

// The lookup that -r makes is for the probes after it, so the last probe of a
// -c run makes none, even when it is the nth failure.
func TestRunTranscript_NoRetryResolveAfterTheLastProbe(t *testing.T) {
	out := scriptedRun{
		printer:           NewTerminalPrinter(Config{NoColor: true}),
		outcomes:          []bool{false, false, false},
		resolver:          failingResolver(t),
		retryResolveAfter: 3,
	}.run(t)

	wantNoLines(t, out, "Retrying to resolve", "lookup example.com")
}

// With --full-page, the time on the probe line has to cover the whole
// download, and -v has to say how long the download took and how big it was.
// Without it, the time stops at the server's answer. This runs the real HTTP
// probe against a server that sends half of the page and then holds back the
// rest.
func TestRunTranscript_FullPage(t *testing.T) {
	run := func(t *testing.T, fullPage bool, holdBack func(r *http.Request)) string {
		t.Helper()

		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(strings.Repeat("a", 1000)))
			w.(http.Flusher).Flush()

			holdBack(r)
			_, _ = w.Write([]byte(strings.Repeat("b", 1000)))
		}))
		t.Cleanup(srv.Close)

		u, _ := url.Parse(srv.URL)
		addrPort := netip.MustParseAddrPort(u.Host)

		cfg := config.Config{
			URL:                   srv.URL,
			Hostname:              addrPort.Addr().String(),
			IP:                    addrPort.Addr(),
			TargetIsIP:            true,
			Port:                  addrPort.Port(),
			Protocol:              config.HTTP,
			Timeout:               5 * time.Second,
			FullPage:              fullPage,
			IntervalBetweenProbes: 20 * time.Millisecond,
			ProbesBeforeQuit:      1,
		}

		printer := NewTerminalPrinter(Config{NoColor: true, Verbose: true})
		s := stats.NewStatistics(cfg)
		runner := probe.NewRunner(probe.NewHTTPing(cfg), printer, cfg, s, nil)

		return captureStdout(t, func() {
			runner.Run(context.Background())
		})
	}

	msOf := func(t *testing.T, out, pattern string) float64 {
		t.Helper()

		m := regexp.MustCompile(pattern + `=([\d.]+) ms`).FindStringSubmatch(out)
		if m == nil {
			t.Fatalf("no %s= in the output:\n%s", pattern, out)
		}

		ms, err := strconv.ParseFloat(m[1], 64)
		if err != nil {
			t.Fatalf("could not read %s= from %q: %v", pattern, m[0], err)
		}

		return ms
	}

	t.Run("full page", func(t *testing.T) {
		out := run(t, true, func(*http.Request) { time.Sleep(100 * time.Millisecond) })

		wantLines(t, out,
			"HTTP_conn=1 status=200 time=",
			"    HTTP/1.1 200 OK\n",
			" ms size=2000 bytes\n",
		)

		if ms := msOf(t, out, "time"); ms < 100 {
			t.Errorf("time=%v ms, want it to cover the 100ms the body took:\n%s", ms, out)
		}
		// The server starts its 100ms wait a moment before the client sees the
		// first byte, so the download can come out slightly under 100ms.
		if ms := msOf(t, out, "download"); ms < 50 {
			t.Errorf("download=%v ms, want it to cover the 100ms the body took:\n%s", ms, out)
		}
	})

	t.Run("first byte only", func(t *testing.T) {
		// The rest never comes, so a probe that waited for it would fail.
		out := run(t, false, func(r *http.Request) { <-r.Context().Done() })

		wantLines(t, out, "HTTP_conn=1 status=200 time=", "    HTTP/1.1 200 OK\n")
		wantNoLines(t, out, "download=", "size=")
	})
}

// A failed probe says why when "No reply" alone would hide it, such as a
// certificate the probe does not trust. A refusal and an HTTP status say
// enough on their own, so they add nothing. These run the real probes
// against local servers.
func TestRunTranscript_FailureReason(t *testing.T) {
	run := func(t *testing.T, cfg config.Config, newPinger func(config.Config) probe.Pinger) string {
		t.Helper()

		cfg.Hostname = cfg.IP.String()
		cfg.TargetIsIP = true
		cfg.Timeout = 5 * time.Second
		// Only the page that never finishes downloading should run into it.
		if cfg.FullPage {
			cfg.Timeout = 500 * time.Millisecond
		}
		cfg.IntervalBetweenProbes = 20 * time.Millisecond
		cfg.ProbesBeforeQuit = 1

		pinger := newPinger(cfg)
		s := stats.NewStatistics(cfg)
		runner := probe.NewRunner(pinger, NewTerminalPrinter(Config{NoColor: true}), cfg, s, nil)

		return probeLines(captureStdout(t, func() {
			runner.Run(context.Background())
		}))
	}

	newHTTPing := func(cfg config.Config) probe.Pinger { return probe.NewHTTPing(cfg) }
	newTcping := func(cfg config.Config) probe.Pinger { return probe.NewTcping(cfg) }

	httpConfig := func(t *testing.T, srv *httptest.Server, protocol config.Protocol) config.Config {
		t.Helper()

		u, _ := url.Parse(srv.URL)
		addrPort := netip.MustParseAddrPort(u.Host)

		return config.Config{URL: srv.URL, IP: addrPort.Addr(), Port: addrPort.Port(), Protocol: protocol}
	}

	t.Run("a certificate the probe does not trust", func(t *testing.T) {
		srv := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
		t.Cleanup(srv.Close)

		cfg := httpConfig(t, srv, config.HTTPS)
		out := run(t, cfg, newHTTPing)

		wantLines(t, out, "HTTPS_conn=1 (certificate not trusted, --insecure skips this check)\n")
	})

	t.Run("a page that takes too long to download", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte("a"))
			w.(http.Flusher).Flush()
			<-r.Context().Done()
		}))
		t.Cleanup(srv.Close)

		cfg := httpConfig(t, srv, config.HTTP)
		cfg.FullPage = true
		out := run(t, cfg, newHTTPing)

		wantLines(t, out, "HTTP_conn=1 status=200 (page download failed: timed out)\n")
	})

	t.Run("an HTTP status says it already", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusNotFound)
		}))
		t.Cleanup(srv.Close)

		cfg := httpConfig(t, srv, config.HTTP)
		out := run(t, cfg, newHTTPing)

		wantLines(t, out, "HTTP_conn=1 status=404\n")
	})

	t.Run("a login the proxy wants is not the target's status", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusProxyAuthRequired)
		}))
		t.Cleanup(srv.Close)

		cfg := httpConfig(t, srv, config.HTTP)
		cfg.Proxy, _ = url.Parse(srv.URL)
		cfg.ProxyAddr = netip.AddrPortFrom(cfg.IP, cfg.Port)
		out := run(t, cfg, newHTTPing)

		wantLines(t, out, "HTTP_conn=1 status=407 (the proxy answered 407 Proxy Authentication Required)\n")
	})

	t.Run("a refusal is what no reply means", func(t *testing.T) {
		listener, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		addrPort := netip.MustParseAddrPort(listener.Addr().String())
		_ = listener.Close()

		cfg := config.Config{IP: addrPort.Addr(), Port: addrPort.Port(), Protocol: config.TCP}
		out := run(t, cfg, newTcping)

		wantLines(t, out, "TCP_conn=1\n")

		// The same refusal by a proxy is not the target's, so it is named.
		cfg.Proxy = &url.URL{Scheme: "http", Host: addrPort.String()}
		cfg.ProxyAddr = addrPort
		out = run(t, cfg, newTcping)

		wantLines(t, out, "TCP_conn=1 (could not connect to the proxy: connection refused)\n")
	})

	t.Run("a proxy certificate the probe does not trust", func(t *testing.T) {
		srv := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
		t.Cleanup(srv.Close)

		addrPort := netip.MustParseAddrPort(srv.Listener.Addr().String())
		cfg := config.Config{
			IP:        addrPort.Addr(),
			Port:      addrPort.Port(),
			Protocol:  config.TCP,
			Proxy:     &url.URL{Scheme: "https", Host: addrPort.String()},
			ProxyAddr: addrPort,
		}
		out := run(t, cfg, newTcping)

		wantLines(t, out, "TCP_conn=1 (could not connect to the proxy: certificate not trusted, --insecure skips this check)\n")
	})
}

// With -I, a probe that never connected still has a source address, but no
// port to go with it. It used to show port 0.
func TestRunTranscript_SourceAddressOfAFailedProbe(t *testing.T) {
	cfg := config.Config{
		Hostname:              "example.com",
		IP:                    netip.MustParseAddr("93.184.216.34"),
		Port:                  443,
		Protocol:              config.TCP,
		IntervalBetweenProbes: 20 * time.Millisecond,
		ProbesBeforeQuit:      1,
		NetworkInterface:      nic.NetworkInterface{Use: true, SourceIPv4: netip.MustParseAddr("10.0.0.5")},
	}
	printer := NewTerminalPrinter(Config{NoColor: true, WithSourceAddress: true})
	pinger := &scriptedPinger{outcomes: []bool{false}}
	runner := probe.NewRunner(pinger, printer, cfg, stats.NewStatistics(cfg), nil)

	out := captureStdout(t, func() {
		runner.Run(context.Background())
	})

	wantLines(t, out, "on port 443 using 10.0.0.5 TCP_conn=1")
}
