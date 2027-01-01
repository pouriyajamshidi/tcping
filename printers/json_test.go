package printers

import (
	"encoding/json"
	"io"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/pouriyajamshidi/tcping/v3/config"

	"github.com/pouriyajamshidi/tcping/v3/stats"
)

// jsonTestPrinter creates a printer for a test, failing the test if the
// config it was given is not one a printer can be built from.
func jsonTestPrinter(t *testing.T, cfg Config) *JSONPrinter {
	t.Helper()

	p, err := NewJSONPrinter(cfg)
	if err != nil {
		t.Fatalf("could not create the JSON printer: %v", err)
	}

	return p
}

// jsonEvents runs f and returns everything the printer wrote, decoded.
func jsonEvents(t *testing.T, cfg Config, f func(p *JSONPrinter)) []map[string]any {
	t.Helper()

	out := captureStdout(t, func() {
		f(jsonTestPrinter(t, cfg))
	})

	var events []map[string]any

	decoder := json.NewDecoder(strings.NewReader(out))
	for {
		var event map[string]any

		err := decoder.Decode(&event)
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("output is not valid JSON: %v", err)
		}

		events = append(events, event)
	}

	return events
}

// printOneJSONEvent runs f, which must print exactly one event, and returns its
// type and its data fields.
func printOneJSONEvent(t *testing.T, cfg Config, f func(p *JSONPrinter)) (string, map[string]any) {
	t.Helper()

	events := jsonEvents(t, cfg, f)
	if len(events) != 1 {
		t.Fatalf("printed %d events, want 1", len(events))
	}

	eventType, ok := events[0]["type"].(string)
	if !ok {
		t.Fatalf("event type is %T, want string", events[0]["type"])
	}

	data, ok := events[0]["data"].(map[string]any)
	if !ok {
		data = map[string]any{}
	}

	return eventType, data
}

// wantFields checks the fields a test names and leaves the rest alone.
func wantFields(t *testing.T, data map[string]any, want map[string]any) {
	t.Helper()

	for key, wantValue := range want {
		got, ok := data[key]
		if !ok {
			t.Errorf("field %q is missing, want %v", key, wantValue)
			continue
		}
		if got != wantValue {
			t.Errorf("field %q = %v, want %v", key, got, wantValue)
		}
	}
}

// wantNoFields checks that the fields a test names were left out entirely,
// which is how the JSON output stays quiet about things that do not apply.
func wantNoFields(t *testing.T, data map[string]any, keys ...string) {
	t.Helper()

	for _, key := range keys {
		if got, ok := data[key]; ok {
			t.Errorf("field %q = %v, want it to be left out", key, got)
		}
	}
}

func TestJSONProbeTimestampAndSourceAddress(t *testing.T) {
	s := testStats()
	s.LocalAddr = &net.TCPAddr{IP: net.ParseIP("192.168.1.10"), Port: 4321}

	cfg := Config{WithTimestamp: true, WithSourceAddress: true}

	_, data := printOneJSONEvent(t, cfg, func(p *JSONPrinter) {
		p.PrintProbeSuccess(s)
	})

	wantFields(t, data, map[string]any{"sourceAddress": "192.168.1.10:4321"})

	if _, ok := data["timestamp"]; !ok {
		t.Error("field \"timestamp\" is missing")
	}
}

// On Windows, where the clock moves in bigger steps, a fast reply can take
// 0 ms. That is still a latency, so it is only left out when the probe failed.
func TestJSONProbeKeepsZeroLatency(t *testing.T) {
	s := testStats()
	s.LatestRTT = 0

	_, data := printOneJSONEvent(t, Config{}, func(p *JSONPrinter) {
		p.PrintProbeSuccess(s)
	})

	wantFields(t, data, map[string]any{
		"success": true,
		"latency": float64(0),
	})

	_, data = printOneJSONEvent(t, Config{}, func(p *JSONPrinter) {
		p.PrintProbeFailure(s)
	})

	wantFields(t, data, map[string]any{"success": false})
	wantNoFields(t, data, "latency")
}

func TestJSONProbeUDPDetails(t *testing.T) {
	s := testStats()
	s.Protocol = config.UDP
	s.UDP = stats.UDPInfo{ProbeNumber: 7, Echoed: true, ReplySize: 12}

	_, data := printOneJSONEvent(t, Config{}, func(p *JSONPrinter) {
		p.PrintProbeSuccess(s)
	})

	udp, ok := data["udp"].(map[string]any)
	if !ok {
		t.Fatalf("field \"udp\" is missing from %v", data)
	}

	wantFields(t, udp, map[string]any{
		"probeNumber": float64(7),
		"rejected":    false,
		"echoed":      true,
		"replyBytes":  float64(12),
	})
}

func TestJSONProbeHTTPDetails(t *testing.T) {
	https := func() *stats.Statistics {
		s := testStats()
		s.Protocol = config.HTTPS
		s.HTTP = stats.HTTPInfo{
			StatusCode:      200,
			Status:          "200 OK",
			Proto:           "HTTP/2.0",
			TLSVersion:      "TLS 1.3",
			TLSCipherSuite:  "TLS_AES_128_GCM_SHA256",
			CertExpiry:      time.Date(2030, 1, 2, 3, 4, 5, 0, time.UTC),
			ConnectDuration: 10 * time.Millisecond,
			TLSDuration:     5 * time.Millisecond,
			TimeToFirstByte: 20 * time.Millisecond,
		}
		return s
	}

	t.Run("https reports the TLS details too", func(t *testing.T) {
		_, data := printOneJSONEvent(t, Config{}, func(p *JSONPrinter) {
			p.PrintProbeSuccess(https())
		})

		httpData, ok := data["http"].(map[string]any)
		if !ok {
			t.Fatalf("field \"http\" is missing from %v", data)
		}

		wantFields(t, httpData, map[string]any{
			"statusCode":        float64(200),
			"status":            "200 OK",
			"version":           "HTTP/2.0",
			"tlsVersion":        "TLS 1.3",
			"tlsCipherSuite":    "TLS_AES_128_GCM_SHA256",
			"certificateExpiry": "2030-01-02",
			"connectMs":         "10.000",
			"tlsHandshakeMs":    "5.000",
			"timeToFirstByteMs": "20.000",
		})

		wantNoFields(t, httpData, "downloadMs", "pageBytes")
	})

	t.Run("full page adds the download time and page size", func(t *testing.T) {
		for _, size := range []int64{48213, 0} {
			s := https()
			s.HTTP.BodyRead = true
			s.HTTP.DownloadDuration = 30 * time.Millisecond
			s.HTTP.BodySize = size

			_, data := printOneJSONEvent(t, Config{}, func(p *JSONPrinter) {
				p.PrintProbeSuccess(s)
			})

			httpData, ok := data["http"].(map[string]any)
			if !ok {
				t.Fatalf("field \"http\" is missing from %v", data)
			}

			wantFields(t, httpData, map[string]any{
				"downloadMs": "30.000",
				"pageBytes":  float64(size),
			})
		}
	})

	t.Run("plain http has no TLS details", func(t *testing.T) {
		s := https()
		s.Protocol = config.HTTP
		s.HTTP.TLSVersion = ""
		s.HTTP.TLSCipherSuite = ""
		s.HTTP.CertExpiry = time.Time{}

		_, data := printOneJSONEvent(t, Config{}, func(p *JSONPrinter) {
			p.PrintProbeSuccess(s)
		})

		httpData, ok := data["http"].(map[string]any)
		if !ok {
			t.Fatalf("field \"http\" is missing from %v", data)
		}

		wantNoFields(t, httpData, "tlsVersion", "tlsCipherSuite", "certificateExpiry", "tlsHandshakeMs")
	})

	t.Run("a probe that got no response has no http block", func(t *testing.T) {
		s := https()
		s.HTTP.StatusCode = 0

		_, data := printOneJSONEvent(t, Config{}, func(p *JSONPrinter) {
			p.PrintProbeFailure(s)
		})

		wantNoFields(t, data, "http")
	})
}

// Printed with --pretty, so this shows the shape of an indented event too.
func TestJSONPrintStatistics(t *testing.T) {
	out := captureStdout(t, func() {
		jsonTestPrinter(t, Config{PrettyJSON: true}).PrintStatistics(fullSummaryStats())
	})

	want := `{
	"type": "statistics",
	"data": {
		"hostname": "example.com",
		"ipAddress": "93.184.216.36",
		"port": 443,
		"protocol": "TCP",
		"totalProbes": 4,
		"successfulProbes": 3,
		"unsuccessfulProbes": 1,
		"outages": 1,
		"packetLossPercent": 25,
		"lastSuccessfulProbe": "2026-12-25 16:00:04",
		"lastUnsuccessfulProbe": "2026-12-25 16:00:03",
		"totalUptime": "3 seconds",
		"totalDowntime": "1 second",
		"longestUptime": "2 seconds",
		"longestDowntime": "1 second",
		"hostnameResolveRetries": 2,
		"hostnameResolveFailures": 3,
		"hostnameChanges": [
			{
				"addr": "93.184.216.34",
				"when": "2026-12-25 16:00:00",
				"durationMs": "12.000"
			},
			{
				"addr": "93.184.216.35",
				"when": "2026-12-25 16:00:02",
				"durationMs": "9.000"
			},
			{
				"addr": "93.184.216.36",
				"when": "2026-12-25 16:00:03",
				"durationMs": "14.210"
			}
		],
		"latencyMin": 1,
		"latencyAvg": 2,
		"latencyMax": 3,
		"latencyStdDev": 0.5,
		"startTime": "2026-12-25 16:00:00",
		"endTime": "2026-12-25 16:00:04",
		"duration": "00:00:04"
	}
}
`

	if out != want {
		t.Errorf("event =\n%s\nwant =\n%s", out, want)
	}
}

// A single reply has no deviation, and on Windows, where the clock moves in
// bigger steps, a fast reply can take 0 ms. That is still a latency, so it is
// only left out when there was no reply at all.
func TestJSONStatisticsKeepZeroLatencies(t *testing.T) {
	s := testStats()
	s.RTTResults = stats.RTTResult{}

	s.TotalSuccessfulProbes = 1
	_, data := printOneJSONEvent(t, Config{}, func(p *JSONPrinter) {
		p.PrintStatistics(s)
	})

	wantFields(t, data, map[string]any{
		"latencyMin":    float64(0),
		"latencyAvg":    float64(0),
		"latencyMax":    float64(0),
		"latencyStdDev": float64(0),
	})

	s.TotalSuccessfulProbes = 0
	_, data = printOneJSONEvent(t, Config{}, func(p *JSONPrinter) {
		p.PrintStatistics(s)
	})

	wantNoFields(t, data, "latencyMin", "latencyAvg", "latencyMax", "latencyStdDev")
}

func TestJSONPrintError(t *testing.T) {
	eventType, data := printOneJSONEvent(t, Config{}, func(p *JSONPrinter) {
		p.PrintError("could not resolve %s", "example.com")
	})

	if eventType != "error" {
		t.Errorf("event type = %q, want %q", eventType, "error")
	}

	wantFields(t, data, map[string]any{"message": "could not resolve example.com"})
}

// A collector taking events from several machines has each one on its own,
// so the name of the machine that probed has to be on every event rather
// than only on the one that opened the run.
func TestJSONEventsCarryTheSourceLabel(t *testing.T) {
	s := testStats()

	events := jsonEvents(t, Config{SourceLabel: "paris"}, func(p *JSONPrinter) {
		p.PrintStart(s)
		p.PrintProbeSuccess(s)
		p.PrintProbeFailure(s)
		p.PrintStatistics(s)
		p.PrintError("no route to host")
	})

	if len(events) != 5 {
		t.Fatalf("printed %d events, want 5", len(events))
	}

	for _, event := range events {
		if event["source"] != "paris" {
			t.Errorf("the %v event carries source %v, want paris", event["type"], event["source"])
		}
	}
}

// With --no-stats, exiting emits no event at all.
func TestJSONShutdownOmitsStatistics(t *testing.T) {
	events := jsonEvents(t, Config{OmitStatistics: true}, func(p *JSONPrinter) {
		p.Shutdown(testStats())
	})

	if len(events) != 0 {
		t.Errorf("printed %d events, want 0", len(events))
	}
}
