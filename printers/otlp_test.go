package printers

import (
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net"
	"net/http"
	"net/http/httptest"
	"regexp"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/pouriyajamshidi/tcping/v3/config"
	"github.com/pouriyajamshidi/tcping/v3/stats"
)

// otlpTestPrinter creates an OTLPPrinter with a long send interval unless the
// test asked for one, so the background ticker never races with manual flushes,
// and closes its queue when the test ends.
func otlpTestPrinter(t *testing.T, cfg Config) *OTLPPrinter {
	t.Helper()

	if cfg.SendInterval == 0 {
		cfg.SendInterval = time.Hour
	}

	p, err := NewOTLPPrinter(cfg)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		captureStderr(t, p.queue.close)
	})

	return p
}

// otlpServer records the last payload sent to it, so a test can look at what
// actually went over the wire.
func otlpServer(t *testing.T, got *otlpPayload) *httptest.Server {
	t.Helper()

	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(body, got); err != nil {
			t.Errorf("the OTLP endpoint received invalid JSON: %v", err)
		}
		w.WriteHeader(http.StatusOK)
	}))
}

func TestOTLPEndpoint(t *testing.T) {
	tests := []struct {
		given string
		want  string
	}{
		{"http://localhost:4318", "http://localhost:4318/v1/metrics"},
		{"http://localhost:4318/", "http://localhost:4318/v1/metrics"},
		{"http://localhost:4318/v1/metrics", "http://localhost:4318/v1/metrics"},
		{"localhost:4318", "http://localhost:4318/v1/metrics"},
	}

	for _, tt := range tests {
		p := otlpTestPrinter(t, Config{OTLPURL: tt.given})

		if p.endpoint != tt.want {
			t.Errorf("NewOTLPPrinter(%q) endpoint = %q, want %q", tt.given, p.endpoint, tt.want)
		}
	}
}

func TestOTLPRejectsABadAddress(t *testing.T) {
	for _, address := range []string{"http://local host:4318", "http:///v1/metrics", ""} {
		if p, err := NewOTLPPrinter(Config{OTLPURL: address}); err == nil {
			p.queue.close()
			t.Errorf("expected an error for the address %q", address)
		}
	}
}

// Hosted backends each want their token in a header of their own choosing,
// so the header given has to arrive as it was written.
func TestOTLPSendsTheGivenHeader(t *testing.T) {
	var got string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Header.Get("X-Honeycomb-Team")
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	printer := otlpTestPrinter(t, Config{OTLPURL: server.URL, OTLPHeader: "X-Honeycomb-Team: secret: with colon"})
	printer.PrintProbeSuccess(testStats())
	printer.queue.flush()

	if got != "secret: with colon" {
		t.Errorf("X-Honeycomb-Team = %q, want %q", got, "secret: with colon")
	}
}

// Any 2xx means the metrics got through. Collectors and hosted backends do not
// all answer with 200, and a 202 or 204 must not be reported as a rejection.
func TestOTLPAcceptsAny2xx(t *testing.T) {
	var payloads []otlpPayload

	server := otlpStatusServer(t, []int{http.StatusAccepted, http.StatusNoContent}, &payloads)
	defer server.Close()

	printer := otlpTestPrinter(t, Config{OTLPURL: server.URL})

	stderr := captureStderr(t, func() {
		for range 2 {
			printer.PrintProbeSuccess(testStats())
			printer.queue.flush()
		}
	})

	if stderr != "" {
		t.Errorf("complained about an answer that is fine:\n%s", stderr)
	}

	if len(payloads) != 2 {
		t.Errorf("got %d sends, want 2", len(payloads))
	}
}

// Sends go out every few seconds, so every one of them opening a new
// connection would be a lot of wasted handshakes on a long run.
func TestOTLPReusesTheConnection(t *testing.T) {
	var connections atomic.Int32

	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"partialSuccess":{}}`))
	}))
	server.Config.ConnState = func(_ net.Conn, state http.ConnState) {
		if state == http.StateNew {
			connections.Add(1)
		}
	}
	server.Start()
	defer server.Close()

	printer := otlpTestPrinter(t, Config{OTLPURL: server.URL})

	for range 3 {
		printer.PrintProbeSuccess(testStats())
		printer.queue.flush()
	}

	if got := connections.Load(); got != 1 {
		t.Errorf("3 probes opened %d connections, want 1", got)
	}
}

func TestOTLPRejectsABadHeader(t *testing.T) {
	for _, header := range []string{"no colon here", ": no name"} {
		if p, err := NewOTLPPrinter(Config{OTLPURL: "http://localhost:4318", OTLPHeader: header}); err == nil {
			p.queue.close()
			t.Errorf("expected an error for the header %q", header)
		}
	}
}

// This is the JSON as the endpoint gets it. The names in it are set by OTLP,
// and the endpoint ignores the ones it does not know.
//
// Several machines can send to the same endpoint, so every data point has to
// say which one it came from. It has to be on the point itself, not on the
// resource, or Prometheus would not have it as a label. The resolved IP has to
// stay off all of them but tcping_target_address. As a label it would identify
// the series, so a hostname that resolves somewhere else mid-run would leave
// the old series behind and start a new one.
func TestOTLPPayload(t *testing.T) {
	var got, contentType string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		got = string(body)
		contentType = r.Header.Get("Content-Type")
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	printer := otlpTestPrinter(t, Config{OTLPURL: server.URL, SourceLabel: "probe-1"})
	// Leaves out the summary that the first probe carries.
	printer.lastStats = time.Now()
	printer.PrintProbeSuccess(testStats())
	printer.queue.flush()

	got = regexp.MustCompile(`UnixNano":"\d{19}"`).ReplaceAllString(got, `UnixNano":"<time>"`)

	const labels = `{"key":"source","value":{"stringValue":"probe-1"}},{"key":"target","value":{"stringValue":"example.com"}},` +
		`{"key":"port","value":{"stringValue":"443"}},{"key":"protocol","value":{"stringValue":"TCP"}}`

	want := strings.Join([]string{
		`{"resourceMetrics":[{"resource":{"attributes":[{"key":"service.name","value":{"stringValue":"tcping"}}]},"scopeMetrics":[{"metrics":[`,
		`{"name":"tcping_probe_success","gauge":{"dataPoints":[{"asDouble":1,"timeUnixNano":"<time>","attributes":[` + labels + `]}]}},`,
		`{"name":"tcping_target_address","gauge":{"dataPoints":[{"asDouble":1,"timeUnixNano":"<time>","attributes":[` + labels + `,{"key":"ip","value":{"stringValue":"93.184.216.34"}}]}]}},`,
		`{"name":"tcping_probes_total","sum":{"dataPoints":[`,
		`{"asDouble":2,"startTimeUnixNano":"<time>","timeUnixNano":"<time>","attributes":[` + labels + `,{"key":"result","value":{"stringValue":"success"}}]},`,
		`{"asDouble":0,"startTimeUnixNano":"<time>","timeUnixNano":"<time>","attributes":[` + labels + `,{"key":"result","value":{"stringValue":"failure"}}]}`,
		`],"aggregationTemporality":2,"isMonotonic":true}},`,
		`{"name":"tcping_probe_rtt_milliseconds","unit":"ms","gauge":{"dataPoints":[{"asDouble":3.5,"timeUnixNano":"<time>","attributes":[` + labels + `]}]}}`,
		`]}]}]}`,
	}, "")

	if got != want {
		t.Errorf("payload =\n%s\nwant =\n%s", got, want)
	}

	if contentType != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", contentType)
	}
}

// This is a whole run as the endpoint gets it. The metrics wait a few seconds
// before they are sent, so the last ones are still waiting when the run ends,
// and Shutdown has to send them along with the final summary.
func TestRunTranscript_OTLPMetrics(t *testing.T) {
	var payloads []otlpPayload

	server := otlpStatusServer(t, nil, &payloads)
	defer server.Close()

	printer, err := NewOTLPPrinter(Config{OTLPURL: server.URL, SendInterval: time.Hour})
	if err != nil {
		t.Fatal(err)
	}

	out := scriptedRun{printer: printer, outcomes: upDownUp}.run(t)

	wantOut := "Probing example.com (93.184.216.34) on port 443 over TCP (resolved in 12.000 ms) - sending metrics to: " + printer.endpoint + "\n"
	if out != wantOut {
		t.Errorf("transcript = %q, want %q", out, wantOut)
	}

	if len(payloads) != 1 {
		t.Fatalf("got %d sends, want 1", len(payloads))
	}

	tests := []struct {
		metric string
		want   []float64
	}{
		{"tcping_probe_success", []float64{1, 1, 0, 0, 1, 1}},
		// The successful probes so far, then the failed ones.
		{"tcping_probes_total", []float64{1, 0, 2, 0, 2, 1, 2, 2, 3, 2, 4, 2}},
		// A failed probe has no round trip time, so sending one would be a lie.
		{"tcping_probe_rtt_milliseconds", []float64{2.1, 2.1, 2.1, 2.1}},
		{"tcping_last_uptime_seconds", []float64{2}},
		{"tcping_last_downtime_seconds", []float64{2}},
		// The summary the first probe carries, see
		// TestOTLPStatisticsRideAlongWithProbes, and the final one.
		{"tcping_outages_total", []float64{0, 1}},
		// Both count the uptime the run is in the middle of.
		{"tcping_uptime_seconds_total", []float64{0.0021, 3.0021}},
	}

	for _, tt := range tests {
		if got := otlpValues(tt.metric, payloads...); !slices.Equal(got, tt.want) {
			t.Errorf("%s = %v, want %v", tt.metric, got, tt.want)
		}
	}
}

// otlpValues is every value of one metric in the payloads, in the order they
// were sent.
func otlpValues(metric string, payloads ...otlpPayload) []float64 {
	var values []float64

	for _, p := range payloads {
		for _, m := range p.ResourceMetrics[0].ScopeMetrics[0].Metrics {
			if m.Name != metric {
				continue
			}

			var points []otlpPoint
			if m.Gauge != nil {
				points = m.Gauge.DataPoints
			}
			if m.Sum != nil {
				points = m.Sum.DataPoints
			}

			for _, point := range points {
				values = append(values, point.Value)
			}
		}
	}

	return values
}

// A UDP probe cannot say much, so the little it does learn has to be sent:
// whether the reply was our own payload coming back and whether the port
// refused us.
func TestOTLPUDPProbeSendsWhatItLearned(t *testing.T) {
	var got otlpPayload

	server := otlpServer(t, &got)
	defer server.Close()

	printer := otlpTestPrinter(t, Config{OTLPURL: server.URL})

	s := testStats()
	s.Protocol = config.UDP
	s.UDP.Echoed = true
	s.UDP.ReplySize = 4

	printer.PrintProbeSuccess(s)
	printer.queue.flush()

	found := map[string]float64{}
	for _, m := range got.ResourceMetrics[0].ScopeMetrics[0].Metrics {
		if m.Gauge != nil {
			found[m.Name] = m.Gauge.DataPoints[0].Value
		}
	}

	if found["tcping_udp_reply_echoed"] != 1 {
		t.Errorf("tcping_udp_reply_echoed = %v, want 1", found["tcping_udp_reply_echoed"])
	}

	if found["tcping_udp_port_unreachable"] != 0 {
		t.Errorf("tcping_udp_port_unreachable = %v, want 0", found["tcping_udp_port_unreachable"])
	}

	if found["tcping_udp_reply_bytes"] != 4 {
		t.Errorf("tcping_udp_reply_bytes = %v, want 4", found["tcping_udp_reply_bytes"])
	}
}

// An HTTP(S) probe sends the timings it learned, and nothing it did not. An
// empty page is still a page, so its size is sent as 0.
func TestOTLPHTTPProbeSendsWhatItLearned(t *testing.T) {
	tests := []struct {
		name string
		http stats.HTTPInfo
		want map[string]float64
	}{
		{
			name: "https",
			http: stats.HTTPInfo{
				StatusCode:      200,
				TLSVersion:      "TLS 1.3",
				CertExpiry:      time.Now().Add(49 * time.Hour),
				ConnectDuration: 12 * time.Millisecond,
				TLSDuration:     20 * time.Millisecond,
				TimeToFirstByte: 40 * time.Millisecond,
			},
			want: map[string]float64{
				"tcping_http_status_code":                     200,
				"tcping_http_connect_milliseconds":            12,
				"tcping_http_time_to_first_byte_milliseconds": 40,
				"tcping_http_tls_handshake_milliseconds":      20,
				"tcping_certificate_days_remaining":           2,
			},
		},
		{
			name: "http with --full-page",
			http: stats.HTTPInfo{StatusCode: 200, BodyRead: true, DownloadDuration: 30 * time.Millisecond, BodySize: 48213},
			want: map[string]float64{
				"tcping_http_status_code":                     200,
				"tcping_http_connect_milliseconds":            0,
				"tcping_http_time_to_first_byte_milliseconds": 0,
				"tcping_http_download_milliseconds":           30,
				"tcping_http_page_bytes":                      48213,
			},
		},
		{
			name: "http with --full-page and an empty page",
			http: stats.HTTPInfo{StatusCode: 200, BodyRead: true, DownloadDuration: 30 * time.Millisecond},
			want: map[string]float64{
				"tcping_http_status_code":                     200,
				"tcping_http_connect_milliseconds":            0,
				"tcping_http_time_to_first_byte_milliseconds": 0,
				"tcping_http_download_milliseconds":           30,
				"tcping_http_page_bytes":                      0,
			},
		},
		{
			name: "nothing answered",
			want: map[string]float64{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got otlpPayload

			server := otlpServer(t, &got)
			defer server.Close()

			printer := otlpTestPrinter(t, Config{OTLPURL: server.URL})

			s := testStats()
			s.Protocol = config.HTTPS
			s.HTTP = tt.http

			if s.HasHTTPResponse() {
				printer.PrintProbeSuccess(s)
			} else {
				printer.PrintProbeFailure(s)
			}
			printer.queue.flush()

			found := map[string]float64{}
			for _, m := range got.ResourceMetrics[0].ScopeMetrics[0].Metrics {
				if strings.HasPrefix(m.Name, "tcping_http_") || strings.HasPrefix(m.Name, "tcping_certificate_") {
					found[m.Name] = m.Gauge.DataPoints[0].Value
				}
			}

			if !maps.Equal(found, tt.want) {
				t.Errorf("sent %v, want %v", found, tt.want)
			}
		})
	}
}

// An OTLP endpoint that is not there must not stop the probing, and every
// failed send has to be reported, so an outage that lasts is never hidden.
// The metrics are kept for later, until the run ends.
func TestOTLPKeepsGoingWhenUnreachable(t *testing.T) {
	printer, err := NewOTLPPrinter(Config{OTLPURL: "http://127.0.0.1:1", SendInterval: time.Hour})
	if err != nil {
		t.Fatal(err)
	}

	var waiting int

	stderr := captureStderr(t, func() {
		for range 3 {
			printer.PrintProbeSuccess(testStats())
			printer.queue.flush()
		}
		waiting = len(printer.queue.pending)
		printer.queue.close()
	})

	if errors := strings.Count(stderr, "OTLP Error: could not reach the endpoint: "); errors != 4 {
		t.Errorf("4 failed sends printed %d errors, want 4:\n%s", errors, stderr)
	}

	wantLines(t, stderr, fmt.Sprintf("OTLP Error: gave up on %d results that could not be sent\n", waiting))
}

// otlpStatusServer answers every send with the next status in the list, and
// with 200 once the list runs out. It records the payloads it accepted.
func otlpStatusServer(t *testing.T, statuses []int, payloads *[]otlpPayload) *httptest.Server {
	t.Helper()

	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var got otlpPayload
		body, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(body, &got); err != nil {
			t.Errorf("the OTLP endpoint received invalid JSON: %v", err)
		}

		status := http.StatusOK
		if len(statuses) > 0 {
			status, statuses = statuses[0], statuses[1:]
		}

		if status/100 == 2 {
			*payloads = append(*payloads, got)
		}

		w.WriteHeader(status)
	}))
}

// An endpoint that is restarting, or too busy to answer, gets the metrics it
// missed once it is back, so the graph has no hole in it.
func TestOTLPSendsWhatItMissedOnceBack(t *testing.T) {
	var payloads []otlpPayload

	server := otlpStatusServer(t, []int{http.StatusServiceUnavailable, http.StatusTooManyRequests}, &payloads)
	defer server.Close()

	printer := otlpTestPrinter(t, Config{OTLPURL: server.URL})

	stderr := captureStderr(t, func() {
		printer.PrintProbeFailure(testStats())
		printer.queue.flush()
		printer.queue.flush()
	})

	wantLines(t, stderr,
		"OTLP Error: the OTLP endpoint rejected the metrics with 503 Service Unavailable\n",
		"OTLP Error: the OTLP endpoint rejected the metrics with 429 Too Many Requests\n",
	)

	printer.PrintProbeSuccess(testStats())
	printer.queue.flush()

	if len(payloads) != 1 {
		t.Fatalf("got %d sends, want 1", len(payloads))
	}

	if got, want := otlpValues("tcping_probe_success", payloads...), []float64{0, 1}; !slices.Equal(got, want) {
		t.Errorf("the send should hold the missed probe and then the new one, got %v, want %v", got, want)
	}
}

// Metrics the endpoint rejected for what they hold would be rejected again,
// so they are reported and not sent a second time.
func TestOTLPDoesNotRetryARejectedSend(t *testing.T) {
	var payloads []otlpPayload

	server := otlpStatusServer(t, []int{http.StatusBadRequest}, &payloads)
	defer server.Close()

	printer := otlpTestPrinter(t, Config{OTLPURL: server.URL})

	stderr := captureStderr(t, func() {
		printer.PrintProbeFailure(testStats())
		printer.queue.flush()
	})

	wantLines(t, stderr, "OTLP Error: the OTLP endpoint rejected the metrics with 400 Bad Request\n")

	printer.PrintProbeSuccess(testStats())
	printer.queue.flush()

	if got, want := otlpValues("tcping_probe_success", payloads...), []float64{1}; !slices.Equal(got, want) {
		t.Errorf("only the second probe should have been sent, got %v, want %v", got, want)
	}
}

// The run summary has to keep flowing on its own, otherwise a tcping that
// nobody stops never reports one.
func TestOTLPStatisticsRideAlongWithProbes(t *testing.T) {
	var payloads []otlpPayload

	server := otlpStatusServer(t, nil, &payloads)
	defer server.Close()

	printer := otlpTestPrinter(t, Config{
		OTLPURL:       server.URL,
		StatsInterval: time.Hour,
	})

	hasSummary := func(p otlpPayload) bool {
		for _, m := range p.ResourceMetrics[0].ScopeMetrics[0].Metrics {
			if m.Name == "tcping_packet_loss_percent" {
				return true
			}
		}
		return false
	}

	// The first probe carries a summary, so the metrics show up right away.
	printer.PrintProbeSuccess(testStats())
	printer.queue.flush()
	if !hasSummary(payloads[0]) {
		t.Error("the first probe should carry the run summary")
	}

	// The next one does not, since the interval has not passed. It is far
	// past the default one, so this is the interval that was asked for.
	printer.lastStats = time.Now().Add(-59 * time.Minute)
	printer.PrintProbeSuccess(testStats())
	printer.queue.flush()
	if hasSummary(payloads[1]) {
		t.Error("the summary should not be sent with every probe")
	}

	// Once it has, it comes along again.
	printer.lastStats = time.Now().Add(-time.Hour)
	printer.PrintProbeSuccess(testStats())
	printer.queue.flush()
	if !hasSummary(payloads[2]) {
		t.Error("the summary should be sent again once the interval passed")
	}
}

func TestOTLPPrintStartForAnIPTarget(t *testing.T) {
	p := otlpTestPrinter(t, Config{OTLPURL: "http://localhost:4318"})

	s := testStats()
	s.Hostname = "93.184.216.34"
	s.DestIsIP = true

	out := captureStdout(t, func() { p.PrintStart(s) })

	want := "Probing 93.184.216.34 on port 443 over TCP - sending metrics to: " + p.endpoint + "\n"
	if out != want {
		t.Errorf("output = %q, want %q", out, want)
	}
}

// Everything the statistics block prints in the terminal has to be in the
// summary too, otherwise a graph cannot show it.
func TestOTLPStatisticsCarryTheWholeSummary(t *testing.T) {
	var got otlpPayload

	server := otlpServer(t, &got)
	defer server.Close()

	printer := otlpTestPrinter(t, Config{OTLPURL: server.URL, SourceLabel: "probe-1"})
	printer.PrintStatistics(statisticsTestStats())
	printer.queue.flush()

	values := map[string]float64{}

	for _, m := range got.ResourceMetrics[0].ScopeMetrics[0].Metrics {
		if m.Name == "tcping_rtt_milliseconds" {
			continue
		}
		if m.Gauge != nil {
			values[m.Name] = m.Gauge.DataPoints[0].Value
		}
		if m.Sum != nil {
			values[m.Name] = m.Sum.DataPoints[0].Value
		}
	}

	want := map[string]float64{
		"tcping_packet_loss_percent":                  2.5,
		"tcping_start_time_milliseconds":              statisticsTestEpoch,
		"tcping_run_duration_seconds":                 60,
		"tcping_uptime_seconds_total":                 55,
		"tcping_downtime_seconds_total":               5,
		"tcping_outages_total":                        1,
		"tcping_hostname_resolution_retries_total":    3,
		"tcping_hostname_resolution_failures_total":   4,
		"tcping_hostname_changes_total":               1,
		"tcping_last_successful_probe_milliseconds":   statisticsTestEpoch + 40_000,
		"tcping_last_unsuccessful_probe_milliseconds": statisticsTestEpoch + 20_000,
		"tcping_longest_uptime_seconds":               20,
		"tcping_longest_uptime_start_milliseconds":    statisticsTestEpoch,
		"tcping_longest_uptime_end_milliseconds":      statisticsTestEpoch + 20_000,
		"tcping_longest_downtime_seconds":             5,
		"tcping_longest_downtime_start_milliseconds":  statisticsTestEpoch + 20_000,
		"tcping_longest_downtime_end_milliseconds":    statisticsTestEpoch + 25_000,
		"tcping_end_time_milliseconds":                statisticsTestEpoch + 60_000,
	}

	if !maps.Equal(values, want) {
		t.Errorf("the summary = %v\nwant = %v", values, want)
	}

	// The four latencies share a name and are told apart by a label.
	var latencies []string
	for _, m := range got.ResourceMetrics[0].ScopeMetrics[0].Metrics {
		if m.Name == "tcping_rtt_milliseconds" {
			point := m.Gauge.DataPoints[0]
			last := point.Attributes[len(point.Attributes)-1]
			latencies = append(latencies, fmt.Sprintf("%s %s %v", last.Key, last.Value.String, point.Value))
		}
	}

	if want := []string{"stat min 1.1", "stat avg 2.1", "stat max 9", "stat stddev 0.75"}; !slices.Equal(latencies, want) {
		t.Errorf("latencies = %q, want %q", latencies, want)
	}
}

// A run that has not gone down yet has no streaks and no failed probe, and
// sending zeros for those would claim things that never happened.
func TestOTLPStatisticsOmitWhatHasNotHappened(t *testing.T) {
	var got otlpPayload

	server := otlpServer(t, &got)
	defer server.Close()

	printer := otlpTestPrinter(t, Config{OTLPURL: server.URL, SourceLabel: "probe-1"})
	printer.PrintStatistics(testStats())
	printer.queue.flush()

	for _, m := range got.ResourceMetrics[0].ScopeMetrics[0].Metrics {
		switch m.Name {
		case "tcping_last_unsuccessful_probe_milliseconds",
			"tcping_longest_uptime_seconds",
			"tcping_longest_downtime_seconds",
			"tcping_end_time_milliseconds":
			t.Errorf("the summary should not carry %s yet", m.Name)

		default:
			// every other metric is expected in the summary
		}
	}
}
