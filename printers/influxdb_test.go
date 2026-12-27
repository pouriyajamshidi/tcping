package printers

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/pouriyajamshidi/tcping/v3/config"

	"github.com/pouriyajamshidi/tcping/v3/stats"
)

// influxDBTestConfig is a complete configuration, so a test only has to say
// what it wants to be different.
func influxDBTestConfig(url string) Config {
	return Config{
		InfluxDBURL:    url,
		InfluxDBOrg:    "home",
		InfluxDBBucket: "tcping",
		InfluxDBToken:  "secret",
		SourceLabel:    "probe-1",
	}
}

// influxDBTestStats is a probe that succeeded in 3.5ms, which is enough to
// check what a successful probe writes.
func influxDBTestStats() *stats.Statistics {
	return &stats.Statistics{
		Hostname:              "example.com",
		IP:                    netip.MustParseAddr("93.184.216.34"),
		Port:                  443,
		Protocol:              config.TCP,
		LatestRTT:             3.5,
		TotalSuccessfulProbes: 2,
		StartTime:             time.Now(),
	}
}

// influxDBTestPrinter creates an InfluxDBPrinter with a long send interval
// unless the test asked for one, so the background ticker never races with
// manual flushes, and closes its queue when the test ends.
func influxDBTestPrinter(t *testing.T, cfg Config) *InfluxDBPrinter {
	t.Helper()

	if cfg.SendInterval == 0 {
		cfg.SendInterval = time.Hour
	}

	p, err := NewInfluxDBPrinter(cfg)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		captureStderr(t, p.queue.close)
	})

	return p
}

func TestInfluxDBEndpoint(t *testing.T) {
	tests := []struct {
		given string
		want  string
	}{
		{"http://localhost:8086", "http://localhost:8086/api/v2/write?bucket=tcping&org=home&precision=ns"},
		{"http://localhost:8086/", "http://localhost:8086/api/v2/write?bucket=tcping&org=home&precision=ns"},
		{"http://localhost:8086/api/v2/write", "http://localhost:8086/api/v2/write?bucket=tcping&org=home&precision=ns"},
		{"localhost:8086", "http://localhost:8086/api/v2/write?bucket=tcping&org=home&precision=ns"},
	}

	for _, tt := range tests {
		p := influxDBTestPrinter(t, influxDBTestConfig(tt.given))

		if p.endpoint != tt.want {
			t.Errorf("NewInfluxDBPrinter(%q) endpoint = %q, want %q", tt.given, p.endpoint, tt.want)
		}
	}
}

func TestInfluxDBRejectsABadAddress(t *testing.T) {
	for _, address := range []string{"http://local host:8086", "http:///api/v2/write", ""} {
		if p, err := NewInfluxDBPrinter(influxDBTestConfig(address)); err == nil {
			p.queue.close()
			t.Errorf("expected an error for the address %q", address)
		}
	}
}

// Writing without a bucket or a token would only fail later, on the first
// probe, which is far too late to tell the user about it.
func TestInfluxDBNeedsOrgBucketAndToken(t *testing.T) {
	tests := []struct {
		name    string
		missing func(cfg *Config)
	}{
		{"no organization", func(cfg *Config) { cfg.InfluxDBOrg = "" }},
		{"no bucket", func(cfg *Config) { cfg.InfluxDBBucket = "" }},
		{"no token", func(cfg *Config) { cfg.InfluxDBToken = "" }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := influxDBTestConfig("http://localhost:8086")
			tt.missing(&cfg)

			if p, err := NewInfluxDBPrinter(cfg); err == nil {
				p.queue.close()
				t.Errorf("expected an error with %s", tt.name)
			}
		})
	}
}

// influxDBServer records every line it is written, so a test can look at
// what actually went over the wire.
func influxDBServer(t *testing.T, writes *[][]string) *httptest.Server {
	t.Helper()

	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)

		if got := r.Header.Get("Authorization"); got != "Token secret" {
			t.Errorf("Authorization = %q, want %q", got, "Token secret")
		}

		*writes = append(*writes, strings.Split(strings.TrimSpace(string(body)), "\n"))

		w.WriteHeader(http.StatusNoContent)
	}))
}

// Writes go out every few seconds, so every one of them opening a new
// connection would be a lot of wasted handshakes on a long run. A rejection is the case
// to check, because only part of its body is read for the error message.
func TestInfluxDBReusesTheConnection(t *testing.T) {
	var connections atomic.Int32

	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(strings.Repeat("x", 4096)))
	}))
	server.Config.ConnState = func(_ net.Conn, state http.ConnState) {
		if state == http.StateNew {
			connections.Add(1)
		}
	}
	server.Start()
	defer server.Close()

	printer := influxDBTestPrinter(t, influxDBTestConfig(server.URL))

	captureStderr(t, func() {
		for range 3 {
			printer.PrintProbeSuccess(influxDBTestStats())
			printer.queue.flush()
		}
	})

	if got := connections.Load(); got != 1 {
		t.Errorf("3 probes opened %d connections, want 1", got)
	}
}

func TestInfluxDBPrintProbeSuccess(t *testing.T) {
	var writes [][]string

	server := influxDBServer(t, &writes)
	defer server.Close()

	printer := influxDBTestPrinter(t, influxDBTestConfig(server.URL))

	printer.PrintProbeSuccess(influxDBTestStats())
	printer.queue.flush()

	probe := writes[0][0]

	want := "tcping_tcp,source=probe-1,target=example.com,port=443,protocol=TCP " +
		`success=1i,successful_probes=2i,unsuccessful_probes=0i,ip="93.184.216.34",rtt_ms=3.5 `

	if !strings.HasPrefix(probe, want) {
		t.Errorf("probe line = %q, want it to start with %q", probe, want)
	}

	// The line ends with a nanosecond timestamp, which is the only part we
	// cannot spell out here.
	fields := strings.Split(probe, " ")
	if len(fields) != 3 {
		t.Fatalf("probe line has %d space separated parts, want 3: %q", len(fields), probe)
	}

	if len(fields[2]) < 19 {
		t.Errorf("timestamp = %q, want nanoseconds since the epoch", fields[2])
	}
}

// A failed probe has no round trip time, so writing one would be a lie.
func TestInfluxDBPrintProbeFailureHasNoRTT(t *testing.T) {
	var writes [][]string

	server := influxDBServer(t, &writes)
	defer server.Close()

	printer := influxDBTestPrinter(t, influxDBTestConfig(server.URL))

	printer.PrintProbeFailure(influxDBTestStats())
	printer.queue.flush()

	if strings.Contains(writes[0][0], "rtt_ms") {
		t.Errorf("a failed probe should not write an RTT: %q", writes[0][0])
	}
}

// A failed probe says why, as a quoted string field. A quote inside the
// reason would otherwise end the string early and break the line.
func TestInfluxDBPrintProbeFailureSaysWhy(t *testing.T) {
	var writes [][]string

	server := influxDBServer(t, &writes)
	defer server.Close()

	printer := influxDBTestPrinter(t, influxDBTestConfig(server.URL))

	s := influxDBTestStats()
	s.FailureReason = `proxy said "no" \ go away`

	printer.PrintProbeFailure(s)
	printer.queue.flush()

	want := `,reason="proxy said \"no\" \\ go away" `
	if !strings.Contains(writes[0][0], want) {
		t.Errorf("probe line = %q, want it to contain %q", writes[0][0], want)
	}
}

// An HTTP probe writes its own measurement, holding everything the probe
// learned, so a query for HTTP timings does not have to sift TCP probes out.
func TestInfluxDBHTTPProbeWritesItsOwnMeasurement(t *testing.T) {
	var writes [][]string

	server := influxDBServer(t, &writes)
	defer server.Close()

	printer := influxDBTestPrinter(t, influxDBTestConfig(server.URL))

	s := influxDBTestStats()
	s.Protocol = config.HTTPS
	s.HTTP.StatusCode = 200
	s.HTTP.TLSVersion = "TLS 1.3"
	s.HTTP.CertExpiry = time.Now().Add(30 * 24 * time.Hour)
	s.HTTP.ConnectDuration = 12 * time.Millisecond
	s.HTTP.TimeToFirstByte = 40 * time.Millisecond
	s.HTTP.TLSDuration = 20 * time.Millisecond

	printer.PrintProbeSuccess(s)
	printer.queue.flush()

	line := writes[0][0]

	for _, want := range []string{
		"tcping_http,",
		"status_code=200i",
		"connect_ms=12",
		"ttfb_ms=40",
		"tls_handshake_ms=20",
		"certificate_days_remaining=29i",
	} {
		if !strings.Contains(line, want) {
			t.Errorf("HTTP line = %q, want it to contain %q", line, want)
		}
	}

	for _, unwanted := range []string{"download_ms", "page_bytes"} {
		if strings.Contains(line, unwanted) {
			t.Errorf("HTTP line = %q, want no %q without --full-page", line, unwanted)
		}
	}
}

// With --full-page, the download time and the page size go along with the
// other timings. An empty page is still a page, so it is written as 0.
func TestInfluxDBHTTPFullPageWritesTheDownload(t *testing.T) {
	for _, size := range []int64{48213, 0} {
		var writes [][]string

		server := influxDBServer(t, &writes)

		printer := influxDBTestPrinter(t, influxDBTestConfig(server.URL))

		s := influxDBTestStats()
		s.Protocol = config.HTTP
		s.HTTP.StatusCode = 200
		s.HTTP.BodyRead = true
		s.HTTP.DownloadDuration = 30 * time.Millisecond
		s.HTTP.BodySize = size

		printer.PrintProbeSuccess(s)
		printer.queue.flush()
		server.Close()

		line := writes[0][0]

		for _, want := range []string{"download_ms=30", fmt.Sprintf("page_bytes=%di", size)} {
			if !strings.Contains(line, want) {
				t.Errorf("HTTP line = %q, want it to contain %q", line, want)
			}
		}
	}
}

// A UDP probe cannot say much, so the little it does learn has to be kept:
// whether the reply was our own payload coming back and whether the port
// refused us.
func TestInfluxDBUDPProbeWritesWhatItLearned(t *testing.T) {
	var writes [][]string

	server := influxDBServer(t, &writes)
	defer server.Close()

	printer := influxDBTestPrinter(t, influxDBTestConfig(server.URL))

	s := influxDBTestStats()
	s.Protocol = config.UDP
	s.UDP.Echoed = true
	s.UDP.ProbeNumber = 7
	s.UDP.ReplySize = 4

	printer.PrintProbeSuccess(s)
	printer.queue.flush()

	line := writes[0][0]

	for _, want := range []string{
		"tcping_udp,",
		"probe_number=7i",
		"reply_bytes=4i",
		"echoed=true",
		"rejected=false",
	} {
		if !strings.Contains(line, want) {
			t.Errorf("UDP line = %q, want it to contain %q", line, want)
		}
	}
}

// A hostname could hold a comma or a space, which would otherwise split the
// line in the wrong place and be rejected.
func TestInfluxDBEscapesTags(t *testing.T) {
	var writes [][]string

	server := influxDBServer(t, &writes)
	defer server.Close()

	printer := influxDBTestPrinter(t, influxDBTestConfig(server.URL))

	s := influxDBTestStats()
	s.Hostname = "we ird,host=name"

	printer.PrintProbeSuccess(s)
	printer.queue.flush()

	if !strings.Contains(writes[0][0], `target=we\ ird\,host\=name`) {
		t.Errorf("tags were not escaped: %q", writes[0][0])
	}
}

// An InfluxDB that is not there must not stop the probing, and every failed
// write has to be reported, so an outage that lasts is never hidden.
func TestInfluxDBKeepsGoingWhenUnreachable(t *testing.T) {
	printer := influxDBTestPrinter(t, influxDBTestConfig("http://127.0.0.1:1"))

	stderr := captureStderr(t, func() {
		for range 3 {
			printer.PrintProbeSuccess(influxDBTestStats())
			printer.queue.flush()
		}
	})

	if errors := strings.Count(stderr, "InfluxDB Error:"); errors != 3 {
		t.Errorf("3 failed writes printed %d errors, want 3:\n%s", errors, stderr)
	}
}

// A slow InfluxDB is what used to slow the probing down: every probe waited
// for its own write to be answered. Now a probe only puts its lines in line,
// so it is done even while a write is still waiting for an answer.
func TestInfluxDBProbesDoNotWaitOnASlowWrite(t *testing.T) {
	var (
		mu    sync.Mutex
		lines []string
	)

	entered := make(chan struct{}, 1)
	release := make(chan struct{})

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case entered <- struct{}{}:
		default:
		}
		<-release

		body, _ := io.ReadAll(r.Body)

		mu.Lock()
		lines = append(lines, strings.Split(strings.TrimSpace(string(body)), "\n")...)
		mu.Unlock()

		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	cfg := influxDBTestConfig(server.URL)
	cfg.SendInterval = time.Hour

	printer, err := NewInfluxDBPrinter(cfg)
	if err != nil {
		t.Fatal(err)
	}

	printer.PrintProbeSuccess(influxDBTestStats())

	flushed := make(chan struct{})
	go func() {
		printer.queue.flush()
		close(flushed)
	}()
	<-entered

	probed := make(chan struct{})
	go func() {
		printer.PrintProbeSuccess(influxDBTestStats())
		close(probed)
	}()

	select {
	case <-probed:
	case <-time.After(time.Second):
		t.Error("a probe waited on a write that InfluxDB had not answered yet")
	}

	close(release)
	<-probed
	<-flushed
	printer.Shutdown(influxDBTestStats())

	mu.Lock()
	defer mu.Unlock()

	var probes int
	for _, line := range lines {
		if strings.HasPrefix(line, "tcping_tcp,") {
			probes++
		}
	}

	if probes != 2 {
		t.Errorf("InfluxDB got %d probe lines, want 2:\n%s", probes, strings.Join(lines, "\n"))
	}
}

// statusServer answers every write with the next status in the list, and
// with 204 once the list runs out. It records the lines of the writes it
// accepted.
func statusServer(t *testing.T, statuses []int, writes *[][]string) *httptest.Server {
	t.Helper()

	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)

		status := http.StatusNoContent
		if len(statuses) > 0 {
			status, statuses = statuses[0], statuses[1:]
		}

		if status/100 == 2 {
			*writes = append(*writes, strings.Split(strings.TrimSpace(string(body)), "\n"))
		}

		w.WriteHeader(status)
	}))
}

// An InfluxDB that is restarting, or too busy to answer, gets the lines it
// missed once it is back, so the graph has no hole in it.
func TestInfluxDBWritesWhatItMissedOnceBack(t *testing.T) {
	var writes [][]string

	server := statusServer(t, []int{http.StatusServiceUnavailable}, &writes)
	defer server.Close()

	printer := influxDBTestPrinter(t, influxDBTestConfig(server.URL))

	stderr := captureStderr(t, func() {
		printer.PrintProbeFailure(influxDBTestStats())
		printer.queue.flush()
	})

	if !strings.Contains(stderr, "InfluxDB Error: InfluxDB rejected the write with 503 Service Unavailable") {
		t.Errorf("the failed write was not reported:\n%s", stderr)
	}

	printer.PrintProbeSuccess(influxDBTestStats())
	printer.queue.flush()

	if len(writes) != 1 {
		t.Fatalf("got %d writes, want 1", len(writes))
	}

	var probes []string
	for _, line := range writes[0] {
		if strings.HasPrefix(line, "tcping_tcp,") {
			probes = append(probes, line)
		}
	}

	if len(probes) != 2 || !strings.Contains(probes[0], "success=0i") || !strings.Contains(probes[1], "success=1i") {
		t.Errorf("the write should hold the missed probe and then the new one:\n%s", strings.Join(writes[0], "\n"))
	}
}

// A write InfluxDB rejected for what it holds, such as a wrong bucket, would
// be rejected again, so it is reported and not sent a second time.
func TestInfluxDBDoesNotRetryARejectedWrite(t *testing.T) {
	var writes [][]string

	server := statusServer(t, []int{http.StatusBadRequest}, &writes)
	defer server.Close()

	printer := influxDBTestPrinter(t, influxDBTestConfig(server.URL))

	captureStderr(t, func() {
		printer.PrintProbeFailure(influxDBTestStats())
		printer.queue.flush()
	})

	printer.PrintProbeSuccess(influxDBTestStats())
	printer.queue.flush()

	if len(writes) != 1 || len(writes[0]) != 1 || !strings.Contains(writes[0][0], "success=1i") {
		t.Errorf("only the second probe should have been written, got %q", writes)
	}
}

// Lines wait a few seconds before they are written, so the last probes of a
// run are still waiting when it ends, and Shutdown has to write them along
// with the final summary.
func TestInfluxDBShutdownWritesWhatIsWaiting(t *testing.T) {
	var writes [][]string

	server := influxDBServer(t, &writes)
	defer server.Close()

	cfg := influxDBTestConfig(server.URL)
	cfg.SendInterval = time.Hour

	printer, err := NewInfluxDBPrinter(cfg)
	if err != nil {
		t.Fatal(err)
	}

	printer.PrintProbeSuccess(influxDBTestStats())
	printer.PrintProbeFailure(influxDBTestStats())
	printer.Shutdown(influxDBTestStats())

	if len(writes) != 1 {
		t.Fatalf("got %d writes, want 1", len(writes))
	}

	var got []string
	for _, line := range writes[0] {
		measurement, _, _ := strings.Cut(line, ",")
		got = append(got, measurement)
	}

	// The first probe carries a summary of its own, see
	// TestInfluxDBStatisticsRideAlongWithProbes.
	want := []string{"tcping_tcp", "tcping_statistics", "tcping_tcp", "tcping_statistics"}
	if !slices.Equal(got, want) {
		t.Errorf("wrote %v, want %v", got, want)
	}
}

// The run summary has to keep flowing on its own, otherwise a tcping that
// nobody stops never writes one.
func TestInfluxDBStatisticsRideAlongWithProbes(t *testing.T) {
	var writes [][]string

	server := influxDBServer(t, &writes)
	defer server.Close()

	cfg := influxDBTestConfig(server.URL)
	cfg.StatsInterval = 10 * time.Second

	printer := influxDBTestPrinter(t, cfg)

	hasSummary := func(lines []string) bool {
		for _, line := range lines {
			if strings.HasPrefix(line, "tcping_statistics,") {
				return true
			}
		}
		return false
	}

	// The first probe carries a summary, so the metrics show up right away.
	printer.PrintProbeSuccess(influxDBTestStats())
	printer.queue.flush()
	if !hasSummary(writes[0]) {
		t.Error("the first probe should carry the run summary")
	}

	// The next one does not, since the interval has not passed.
	printer.PrintProbeSuccess(influxDBTestStats())
	printer.queue.flush()
	if hasSummary(writes[1]) {
		t.Error("the summary should not be written with every probe")
	}

	// Once it has, it comes along again.
	printer.lastStats = time.Now().Add(-printer.statsInterval)
	printer.PrintProbeSuccess(influxDBTestStats())
	printer.queue.flush()
	if !hasSummary(writes[2]) {
		t.Error("the summary should be written again once the interval passed")
	}
}

// The InfluxDB printer prints nothing after this line, so it is the only
// place the user gets to see which address is being probed.
func TestInfluxDBPrintStartShowsTheIP(t *testing.T) {
	p := influxDBTestPrinter(t, influxDBTestConfig("http://localhost:8086"))

	s := influxDBTestStats()
	s.NameResolutionDuration = 12 * time.Millisecond

	t.Run("hostname target", func(t *testing.T) {
		out := captureStdout(t, func() { p.PrintStart(s) })

		want := "Probing example.com (93.184.216.34) on port 443 over TCP (resolved in 12.000 ms) - sending metrics to: " + p.endpoint + "\n"
		if out != want {
			t.Errorf("output = %q, want %q", out, want)
		}
	})

	t.Run("IP target", func(t *testing.T) {
		ipTarget := influxDBTestStats()
		ipTarget.Hostname = "93.184.216.34"
		ipTarget.DestIsIP = true

		out := captureStdout(t, func() { p.PrintStart(ipTarget) })

		want := "Probing 93.184.216.34 on port 443 over TCP - sending metrics to: " + p.endpoint + "\n"
		if out != want {
			t.Errorf("output = %q, want %q", out, want)
		}
	})
}

// The resolved IP has to stay a field. As a tag it would identify the
// series, so a hostname that resolves somewhere else mid-run would leave
// the old series behind and start a new one.
func TestInfluxDBResolvedIPDoesNotSplitTheSeries(t *testing.T) {
	var writes [][]string

	server := influxDBServer(t, &writes)
	defer server.Close()

	printer := influxDBTestPrinter(t, influxDBTestConfig(server.URL))

	s := influxDBTestStats()
	printer.PrintProbeSuccess(s)
	printer.queue.flush()

	s.IP = netip.MustParseAddr("93.184.216.35")
	printer.PrintProbeSuccess(s)
	printer.queue.flush()

	first, _, _ := strings.Cut(writes[0][0], " ")
	second, _, _ := strings.Cut(writes[1][0], " ")

	if first != second {
		t.Errorf("the address change moved the point to another series:\n%s\n%s", first, second)
	}

	if !strings.Contains(writes[1][0], `ip="93.184.216.35"`) {
		t.Errorf("the new address was not written: %q", writes[1][0])
	}
}

// statisticsTestEpoch is 2026-09-05 12:38:00 UTC in milliseconds, which is
// when statisticsTestStats says its run started. Spelling it out means the
// tests check the arithmetic rather than repeat it.
const statisticsTestEpoch = 1788611880_000

// statisticsTestStats is a run that has been up, gone down and come back, so
// every conditional field of the summary has something to say.
func statisticsTestStats() *stats.Statistics {
	start := time.UnixMilli(statisticsTestEpoch)

	return &stats.Statistics{
		Hostname:                "example.com",
		IP:                      netip.MustParseAddr("93.184.216.34"),
		Port:                    443,
		Protocol:                config.TCP,
		StartTime:               start,
		EndTime:                 start.Add(time.Minute),
		TotalSuccessfulProbes:   39,
		TotalUnsuccessfulProbes: 1,
		LastSuccessfulProbe:     start.Add(40 * time.Second),
		LastUnsuccessfulProbe:   start.Add(20 * time.Second),
		LongestUptime: stats.LongestTime{
			Start:    start,
			End:      start.Add(20 * time.Second),
			Duration: 20 * time.Second,
		},
		LongestDowntime: stats.LongestTime{
			Start:    start.Add(20 * time.Second),
			End:      start.Add(25 * time.Second),
			Duration: 5 * time.Second,
		},
		TotalOutages:           1,
		RetriedHostnameLookups: 3,
		FailedHostnameLookups:  4,
		HostnameChanges: []stats.HostnameChange{
			{Addr: netip.MustParseAddr("93.184.216.34")},
			{Addr: netip.MustParseAddr("93.184.216.35")},
		},
	}
}

// Everything the statistics block prints in the terminal has to be in the
// summary too, otherwise a graph cannot show it.
func TestInfluxDBStatisticsCarryTheWholeSummary(t *testing.T) {
	var writes [][]string

	server := influxDBServer(t, &writes)
	defer server.Close()

	printer := influxDBTestPrinter(t, influxDBTestConfig(server.URL))

	printer.PrintStatistics(statisticsTestStats())
	printer.queue.flush()

	line := writes[0][0]

	want := []string{
		"packet_loss_percent=2.5",
		"uptime_seconds=0",
		"downtime_seconds=0",
		"outages=1i",
		fmt.Sprintf("start_time_ms=%di", statisticsTestEpoch),
		"run_duration_seconds=60",
		"hostname_resolution_retries=3i",
		"hostname_resolution_failures=4i",
		"hostname_changes=1i",
		fmt.Sprintf("last_successful_probe_ms=%di", statisticsTestEpoch+40_000),
		fmt.Sprintf("last_unsuccessful_probe_ms=%di", statisticsTestEpoch+20_000),
		"longest_uptime_seconds=20",
		fmt.Sprintf("longest_uptime_start_ms=%di", statisticsTestEpoch),
		fmt.Sprintf("longest_uptime_end_ms=%di", statisticsTestEpoch+20_000),
		"longest_downtime_seconds=5",
		fmt.Sprintf("longest_downtime_start_ms=%di", statisticsTestEpoch+20_000),
		fmt.Sprintf("longest_downtime_end_ms=%di", statisticsTestEpoch+25_000),
		fmt.Sprintf("end_time_ms=%di", statisticsTestEpoch+60_000),
	}

	for _, field := range want {
		if !strings.Contains(line, field) {
			t.Errorf("the summary is missing %s\ngot: %s", field, line)
		}
	}
}

// A run that has not gone down yet has no streaks and no failed probe, and
// writing zeros for those would claim things that never happened.
func TestInfluxDBStatisticsOmitWhatHasNotHappened(t *testing.T) {
	var writes [][]string

	server := influxDBServer(t, &writes)
	defer server.Close()

	printer := influxDBTestPrinter(t, influxDBTestConfig(server.URL))

	printer.PrintStatistics(influxDBTestStats())
	printer.queue.flush()

	line := writes[0][0]

	for _, field := range []string{
		"last_unsuccessful_probe_ms",
		"longest_uptime_",
		"longest_downtime_",
		"end_time_ms",
	} {
		if strings.Contains(line, field) {
			t.Errorf("the summary should not carry %s yet\ngot: %s", field, line)
		}
	}
}
