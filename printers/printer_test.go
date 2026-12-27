package printers

import (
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

func TestNewPrinter(t *testing.T) {
	tempDir := t.TempDir()

	tests := []struct {
		name        string
		cfg         Config
		wantErr     bool
		expectedErr string
	}{
		{
			name: "JSON Printer Initialization",
			cfg: Config{
				OutputJSON: true,
			},
			wantErr: false,
		},
		{
			name: "SQLite Printer Initialization",
			cfg: Config{
				OutputSQLitePath: ":memory:",
				Target:           "example.com",
				Port:             443,
			},
			wantErr: false,
		},
		{
			name: "CSV Printer Initialization",
			cfg: Config{
				OutputCSVPath: filepath.Join(tempDir, "test.csv"),
			},
			wantErr: false,
		},
		{
			name: "OTLP Printer Initialization",
			cfg: Config{
				OTLPURL: "http://localhost:4318",
			},
			wantErr: false,
		},
		{
			name: "InfluxDB Printer Initialization",
			cfg: Config{
				InfluxDBURL:    "http://localhost:8086",
				InfluxDBOrg:    "home",
				InfluxDBBucket: "tcping",
				InfluxDBToken:  "secret",
			},
			wantErr: false,
		},
		{
			name: "InfluxDB Printer Without A Token",
			cfg: Config{
				InfluxDBURL:    "http://localhost:8086",
				InfluxDBOrg:    "home",
				InfluxDBBucket: "tcping",
			},
			wantErr:     true,
			expectedErr: "InfluxDB needs an API token, give it with -influxdb-token or the INFLUXDB_TOKEN environment variable",
		},
		{
			name: "Plain Printer Initialization",
			cfg: Config{
				NoColor: true,
			},
			wantErr: false,
		},
		{
			name: "Default Color Printer Initialization",
			cfg: Config{
				NoColor: false,
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			printer, err := NewPrinter(tt.cfg)

			if tt.wantErr {
				if err == nil {
					t.Error("NewPrinter() expected an error, got nil")
				} else if err.Error() != tt.expectedErr {
					t.Errorf("NewPrinter() expected error %q, got %q", tt.expectedErr, err.Error())
				}
				return
			}

			if err != nil {
				t.Errorf("NewPrinter() unexpected error: %v", err)
			}

			if printer == nil {
				t.Error("NewPrinter() returned nil printer for valid config")
			}

			switch p := printer.(type) {
			case interface{ done() }:
				t.Cleanup(p.done)
			case *OTLPPrinter:
				t.Cleanup(p.queue.close)
			case *InfluxDBPrinter:
				t.Cleanup(p.queue.close)
			default:
				// Terminal and stdout JSON printers hold no resources to close.
			}
		})
	}
}

func TestHTTPProbeSummary(t *testing.T) {
	tests := []struct {
		name string
		s    *stats.Statistics
		want string
	}{
		{
			name: "tcp probe says nothing",
			s:    &stats.Statistics{Protocol: config.TCP, HTTP: stats.HTTPInfo{StatusCode: 200}},
			want: "",
		},
		{
			name: "http probe shows the status",
			s:    &stats.Statistics{Protocol: config.HTTP, HTTP: stats.HTTPInfo{StatusCode: 200}},
			want: " status=200",
		},
		{
			name: "a probe that never got a response says nothing",
			s:    &stats.Statistics{Protocol: config.HTTPS},
			want: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := httpProbeSummary(tt.s); got != tt.want {
				t.Errorf("httpProbeSummary() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestHTTPProbeDetails(t *testing.T) {
	https := func() *stats.Statistics {
		return &stats.Statistics{
			Protocol: config.HTTPS,
			HTTP: stats.HTTPInfo{
				StatusCode:      200,
				Status:          "200 OK",
				Proto:           "HTTP/2.0",
				TLSVersion:      "TLS 1.3",
				TLSCipherSuite:  "TLS_AES_128_GCM_SHA256",
				CertExpiry:      time.Now().Add(48 * time.Hour),
				ConnectDuration: 10 * time.Millisecond,
				TLSDuration:     5 * time.Millisecond,
				TimeToFirstByte: 20 * time.Millisecond,
			},
		}
	}

	t.Run("off without verbose", func(t *testing.T) {
		s := https()

		if got := httpProbeDetails(s, false); got != "" {
			t.Errorf("httpProbeDetails() without -verbose = %q, want an empty string", got)
		}
	})

	t.Run("off for TCP", func(t *testing.T) {
		s := https()
		s.Protocol = config.TCP

		if got := httpProbeDetails(s, true); got != "" {
			t.Errorf("httpProbeDetails() for a TCP probe = %q, want an empty string", got)
		}
	})

	t.Run("off without a response", func(t *testing.T) {
		s := https()
		s.HTTP.StatusCode = 0

		if got := httpProbeDetails(s, true); got != "" {
			t.Errorf("httpProbeDetails() without a response = %q, want an empty string", got)
		}
	})

	t.Run("https shows everything", func(t *testing.T) {
		got := httpProbeDetails(https(), true)

		for _, want := range []string{
			"HTTP/2.0 200 OK",
			"TLS 1.3 TLS_AES_128_GCM_SHA256",
			"certificate expires ",
			"connect=10.000 ms",
			"tls=5.000 ms",
			"ttfb=20.000 ms",
		} {
			if !strings.Contains(got, want) {
				t.Errorf("httpProbeDetails() = %q, want it to contain %q", got, want)
			}
		}
	})

	t.Run("full page adds the download time and size", func(t *testing.T) {
		s := https()
		s.HTTP.BodyRead = true
		s.HTTP.DownloadDuration = 30 * time.Millisecond
		s.HTTP.BodySize = 48213

		got := httpProbeDetails(s, true)
		want := "ttfb=20.000 ms download=30.000 ms size=48213 bytes\n"

		if !strings.HasSuffix(got, want) {
			t.Errorf("httpProbeDetails() = %q, want it to end with %q", got, want)
		}
	})

	t.Run("no download without full page", func(t *testing.T) {
		got := httpProbeDetails(https(), true)

		if strings.Contains(got, "download=") || strings.Contains(got, "size=") {
			t.Errorf("httpProbeDetails() = %q, want no download time or size", got)
		}
	})

	t.Run("plain http leaves the TLS parts out", func(t *testing.T) {
		s := https()
		s.Protocol = config.HTTP
		s.HTTP.Proto = "HTTP/1.1"
		s.HTTP.TLSVersion = ""
		s.HTTP.TLSCipherSuite = ""
		s.HTTP.CertExpiry = time.Time{}

		got := httpProbeDetails(s, true)

		for _, unwanted := range []string{"TLS", "certificate", "tls="} {
			if strings.Contains(got, unwanted) {
				t.Errorf("httpProbeDetails() = %q, want no %q for a plain HTTP probe", got, unwanted)
			}
		}

		if !strings.Contains(got, "connect=10.000 ms") || !strings.Contains(got, "ttfb=20.000 ms") {
			t.Errorf("httpProbeDetails() = %q, want the connect and first-byte timings", got)
		}
	})
}
