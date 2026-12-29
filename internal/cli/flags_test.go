package cli

import (
	"flag"
	"math"
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestSecondsToDuration(t *testing.T) {
	tests := []struct {
		name    string
		seconds float64
		want    time.Duration
	}{
		{
			name:    "fraction of a second",
			seconds: 0.5,
			want:    500 * time.Millisecond,
		},
		{
			name:    "fraction that is not exact in binary floating point",
			seconds: 0.3,
			want:    300 * time.Millisecond,
		},
		{
			name:    "sub-millisecond is kept, not floored to zero",
			seconds: 0.0005,
			want:    500 * time.Microsecond,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := secondsToDuration(tt.seconds); got != tt.want {
				t.Errorf("secondsToDuration(%v) = %v, want %v", tt.seconds, got, tt.want)
			}
		})
	}
}

// useTestFlagSet swaps flag.CommandLine for a fresh set with tcping's flags
// registered, so permuteArgs can tell which of them take a value. The original
// set is put back when the test ends.
func useTestFlagSet(t *testing.T) {
	t.Helper()

	oldCommandLine := flag.CommandLine
	t.Cleanup(func() {
		flag.CommandLine = oldCommandLine
	})

	flag.CommandLine = flag.NewFlagSet("test", flag.ContinueOnError)
	registerFlags()
}

func TestPermuteArgs(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want []string
	}{
		{
			name: "flags after the target are moved in front of it",
			args: []string{"example.com", "443", "-4", "-c", "5"},
			want: []string{"-4", "-c", "5", "example.com", "443"},
		},
		{
			name: "flags already in front are left where they are",
			args: []string{"-4", "-c", "5", "example.com", "443"},
			want: []string{"-4", "-c", "5", "example.com", "443"},
		},
		{
			name: "flags on both sides of the target are gathered up",
			args: []string{"-4", "example.com", "-c", "5", "443"},
			want: []string{"-4", "-c", "5", "example.com", "443"},
		},
		{
			name: "the order of the flags themselves is kept",
			args: []string{"example.com", "443", "-c", "5", "-i", "0.5", "-D"},
			want: []string{"-c", "5", "-i", "0.5", "-D", "example.com", "443"},
		},
		{
			name: "a long flag written with two dashes still takes its value",
			args: []string{"example.com", "53", "--dns-server", "1.1.1.1"},
			want: []string{"--dns-server", "1.1.1.1", "example.com", "53"},
		},
		{
			name: "-c=5 is one argument, so it is left for flag.Parse to split",
			args: []string{"example.com", "443", "-c=5"},
			want: []string{"-c=5", "example.com", "443"},
		},
		{
			name: "an unknown flag is passed through for flag.Parse to reject",
			args: []string{"example.com", "443", "-nope"},
			want: []string{"-nope", "example.com", "443"},
		},
		{
			name: "negative numbers for long flags are kept as values",
			args: []string{"example.com", "443", "--dns-timeout", "-1", "--send-interval", "-1", "--max-unsent", "-1"},
			want: []string{"--dns-timeout", "-1", "--send-interval", "-1", "--max-unsent", "-1", "example.com", "443"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			useTestFlagSet(t)

			args := slices.Clone(tt.args)
			if err := permuteArgs(args); err != nil {
				t.Fatalf("permuteArgs(%q) returned an unexpected error: %v", tt.args, err)
			}

			if !slices.Equal(args, tt.want) {
				t.Errorf("permuteArgs(%q) = %q, want %q", tt.args, args, tt.want)
			}
		})
	}
}

func TestPermuteArgsRejectsAFlagWithoutItsValue(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{
			name: "nothing follows the flag",
			args: []string{"example.com", "443", "-c"},
			want: "-c option requires a value",
		},
		{
			name: "a flag with an inline value follows it",
			args: []string{"-c", "-t=5", "example.com", "443"},
			want: "-c option requires a value",
		},
		{
			name: "a help flag follows it",
			args: []string{"-c", "--help", "example.com", "443"},
			want: "-c option requires a value",
		},
		{
			name: "a long flag with nothing after it",
			args: []string{"example.com", "53", "--dns-server"},
			want: "--dns-server option requires a value",
		},
		{
			name: "a long flag typed with one dash",
			args: []string{"example.com", "53", "-dns-server"},
			want: "--dns-server option requires a value",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			useTestFlagSet(t)

			err := permuteArgs(slices.Clone(tt.args))
			if err == nil {
				t.Fatalf("permuteArgs(%q) returned nil, want an error", tt.args)
			}

			if err.Error() != tt.want {
				t.Errorf("permuteArgs(%q) error = %q, want %q", tt.args, err.Error(), tt.want)
			}
		})
	}
}

func TestValidateRejectsFlagsThatDoNotGoTogether(t *testing.T) {
	tests := []struct {
		name  string
		flags flags
		want  string
	}{
		{
			name:  "pretty without JSON",
			flags: flags{prettyJSON: true, intervalBetweenProbes: 1},
			want:  "--pretty has no effect without -j or --json-url",
		},
		{
			name:  "omitting statistics that go to a database",
			flags: flags{omitStatistics: true, SQLitePath: "out.db", intervalBetweenProbes: 1},
			want:  "--no-stats has no effect",
		},
		{
			name:  "omitting statistics that go to a CSV file",
			flags: flags{omitStatistics: true, CSVPath: "out.csv", intervalBetweenProbes: 1},
			want:  "--no-stats has no effect",
		},
		{
			name:  "omitting statistics that go to an OTLP endpoint",
			flags: flags{omitStatistics: true, otlpURL: "http://localhost:4318", statsInterval: 10, intervalBetweenProbes: 1},
			want:  "--no-stats has no effect",
		},
		{
			name:  "omitting statistics that go to InfluxDB",
			flags: flags{omitStatistics: true, influxDBURL: "http://localhost:8086", statsInterval: 10, intervalBetweenProbes: 1},
			want:  "--no-stats has no effect",
		},
		{
			name:  "two output destinations",
			flags: flags{CSVPath: "out.csv", otlpURL: "http://localhost:4318", statsInterval: 10, intervalBetweenProbes: 1},
			want:  "only one of -j/--json-url, --sqlite, --csv, --otlp and --influxdb can be used",
		},
		{
			name:  "JSON output alongside a database",
			flags: flags{outputJSON: true, SQLitePath: "out.db", intervalBetweenProbes: 1},
			want:  "only one of -j/--json-url, --sqlite, --csv, --otlp and --influxdb can be used",
		},
		{
			name:  "JSON URL with an IPv6 address without brackets",
			flags: flags{jsonURL: "http://::1:8000/tcping", maxUnsent: 10_000, intervalBetweenProbes: 1},
			want:  `invalid URL "http://::1:8000/tcping", an IPv6 address needs brackets, like "http://[::1]"`,
		},
		{
			name:  "OTLP URL with an IPv6 address without brackets",
			flags: flags{otlpURL: "https://2001:db8::1", statsInterval: 10, sendInterval: 5, maxUnsent: 10_000, intervalBetweenProbes: 1},
			want:  `invalid URL "https://2001:db8::1", an IPv6 address needs brackets, like "https://[::1]"`,
		},
		{
			name:  "InfluxDB address with neither a scheme nor brackets",
			flags: flags{influxDBURL: "::1:8086", statsInterval: 10, sendInterval: 5, maxUnsent: 10_000, intervalBetweenProbes: 1},
			want:  `invalid URL "http://::1:8086", an IPv6 address needs brackets, like "http://[::1]"`,
		},
		{
			name:  "HTTP proxy with a login and an IPv6 address without brackets",
			flags: flags{proxy: "http://user:pass@::1:3128", intervalBetweenProbes: 1},
			want:  `invalid URL "http://user:pass@::1:3128", an IPv6 address needs brackets, like "http://[::1]"`,
		},
		{
			name:  "proxy with a zone that is not escaped",
			flags: flags{proxy: "socks5://[fe80::1%eth0]:1080", intervalBetweenProbes: 1},
			want:  `the % before the zone is written %25 in a URL, like "socks5://[fe80::1%25eth0]"`,
		},
		{
			name:  "UDP server and JSON server at once",
			flags: flags{udpServer: true, jsonServer: true, intervalBetweenProbes: 1},
			want:  "only one of --udp-server and --json-server can be used",
		},
		{
			name:  "a UDP echo server behind a proxy",
			flags: flags{proxy: "http://proxy.example.com:3128", udpServer: true, intervalBetweenProbes: 1},
			want:  "--proxy has no effect with --udp-server or --json-server",
		},
		{
			name:  "a JSON server behind a proxy",
			flags: flags{proxy: "http://proxy.example.com:3128", jsonServer: true, intervalBetweenProbes: 1},
			want:  "--proxy has no effect with --udp-server or --json-server",
		},
		{
			name:  "retrying the lookup through a proxy",
			flags: flags{proxy: "http://proxy.example.com:3128", retryHostnameResolveAfterNFailures: 3, intervalBetweenProbes: 1},
			want:  "-r does not work with --proxy",
		},
		{
			name:  "a lookup before every probe through a proxy",
			flags: flags{proxy: "http://proxy.example.com:3128", resolveEveryProbe: true, intervalBetweenProbes: 1},
			want:  "--resolve-every-probe does not work with --proxy",
		},
		{
			name:  "a zero probe interval, which would panic the ticker",
			flags: flags{intervalBetweenProbes: 0},
			want:  "interval between probes should be more than 0 and at most 86400 seconds (one day)",
		},
		{
			name:  "a negative probe interval",
			flags: flags{intervalBetweenProbes: -1},
			want:  "interval between probes should be more than 0 and at most 86400 seconds (one day)",
		},
		{
			name:  "a zero statistics interval with an OTLP URL",
			flags: flags{otlpURL: "http://localhost:4318", statsInterval: 0, intervalBetweenProbes: 1},
			want:  "statistics interval should be more than 0 and at most 86400 seconds (one day)",
		},
		{
			name:  "a zero statistics interval with an InfluxDB URL",
			flags: flags{influxDBURL: "http://localhost:8086", statsInterval: 0, intervalBetweenProbes: 1},
			want:  "statistics interval should be more than 0 and at most 86400 seconds (one day)",
		},
		{
			name:  "a zero send interval with an OTLP URL",
			flags: flags{otlpURL: "http://localhost:4318", statsInterval: 10, sendInterval: 0, intervalBetweenProbes: 1},
			want:  "send interval should be more than 0 and at most 86400 seconds (one day)",
		},
		{
			name:  "a negative send interval with an InfluxDB URL",
			flags: flags{influxDBURL: "http://localhost:8086", statsInterval: 10, sendInterval: -1, intervalBetweenProbes: 1},
			want:  "send interval should be more than 0 and at most 86400 seconds (one day)",
		},
		{
			name:  "keeping zero unsent results with a JSON URL",
			flags: flags{jsonURL: "http://localhost:8000", maxUnsent: 0, intervalBetweenProbes: 1},
			want:  "the number of unsent results to keep should be more than 0",
		},
		{
			name:  "keeping a negative number of unsent results with an OTLP URL",
			flags: flags{otlpURL: "http://localhost:4318", statsInterval: 10, sendInterval: 5, maxUnsent: -1, intervalBetweenProbes: 1},
			want:  "the number of unsent results to keep should be more than 0",
		},
		{
			name:  "a negative DNS timeout",
			flags: flags{dnsTimeout: -1, intervalBetweenProbes: 1},
			want:  "DNS timeout should be between 0 and 86400 seconds (one day)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.flags.validate()
			if err == nil {
				t.Fatalf("validate() returned nil, want error containing %q", tt.want)
			}

			if !strings.Contains(err.Error(), tt.want) {
				t.Errorf("validate() error = %q, want substring %q", err.Error(), tt.want)
			}
		})
	}
}

// The flag package accepts NaN and Inf as numbers. They have to be refused like
// a number that is too big, as neither of them is a time to wait.
func TestValidateRejectsTimesThatAreTooBig(t *testing.T) {
	tests := []struct {
		name string
		set  func(f *flags, seconds float64)
		want string
	}{
		{
			name: "timeout",
			set:  func(f *flags, seconds float64) { f.timeout = seconds },
			want: "timeout should be between 0 and 86400 seconds (one day)",
		},
		{
			name: "DNS timeout",
			set:  func(f *flags, seconds float64) { f.dnsTimeout = seconds },
			want: "DNS timeout should be between 0 and 86400 seconds (one day)",
		},
		{
			name: "interval between probes",
			set:  func(f *flags, seconds float64) { f.intervalBetweenProbes = seconds },
			want: "interval between probes should be more than 0 and at most 86400 seconds (one day)",
		},
		{
			name: "statistics interval",
			set:  func(f *flags, seconds float64) { f.statsInterval = seconds },
			want: "statistics interval should be more than 0 and at most 86400 seconds (one day)",
		},
		{
			name: "send interval",
			set:  func(f *flags, seconds float64) { f.sendInterval = seconds },
			want: "send interval should be more than 0 and at most 86400 seconds (one day)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := flags{otlpURL: "http://localhost:4318", statsInterval: 10, sendInterval: 5, maxUnsent: 10_000, intervalBetweenProbes: 1}

			for _, seconds := range []float64{86401, 10_000_000_000, 1e300, math.Inf(1), math.NaN()} {
				tt.set(&f, seconds)
				if err := f.validate(); err == nil || err.Error() != tt.want {
					t.Errorf("validate() with %v seconds = %v, want %q", seconds, err, tt.want)
				}
			}

			tt.set(&f, 86400)
			if err := f.validate(); err != nil {
				t.Errorf("validate() with one day returned an unexpected error: %v", err)
			}
		})
	}
}

func TestValidateAcceptsFlagsThatGoTogether(t *testing.T) {
	tests := []struct {
		name  string
		flags flags
	}{
		{
			name:  "a fraction of a second between probes",
			flags: flags{intervalBetweenProbes: 0.1},
		},
		{
			name:  "one IP version",
			flags: flags{useIPv4: true, intervalBetweenProbes: 1},
		},
		{
			name:  "pretty alongside JSON",
			flags: flags{outputJSON: true, prettyJSON: true, intervalBetweenProbes: 1},
		},
		{
			name:  "pretty alongside a JSON URL",
			flags: flags{jsonURL: "http://localhost:8000", prettyJSON: true, maxUnsent: 10_000, intervalBetweenProbes: 1},
		},
		{
			name:  "JSON output sent to a URL",
			flags: flags{outputJSON: true, jsonURL: "http://localhost:8000", maxUnsent: 10_000, intervalBetweenProbes: 1},
		},
		{
			name:  "JSON URL with an IPv6 address in brackets",
			flags: flags{jsonURL: "http://[::1]:8000/tcping", maxUnsent: 10_000, intervalBetweenProbes: 1},
		},
		{
			name:  "OTLP URL with an IPv6 address and a zone",
			flags: flags{otlpURL: "http://[fe80::1%25eth0]:4318", statsInterval: 10, sendInterval: 5, maxUnsent: 10_000, intervalBetweenProbes: 1},
		},
		{
			name:  "InfluxDB address without a scheme",
			flags: flags{influxDBURL: "[::1]:8086", statsInterval: 10, sendInterval: 5, maxUnsent: 10_000, intervalBetweenProbes: 1},
		},
		{
			name:  "OTLP address with an IPv4 address and a port",
			flags: flags{otlpURL: "192.168.1.1:4318", statsInterval: 10, sendInterval: 5, maxUnsent: 10_000, intervalBetweenProbes: 1},
		},
		{
			name:  "SOCKS proxy with an IPv6 address in brackets",
			flags: flags{proxy: "socks5://user:pass@[2001:db8::1]:1080", intervalBetweenProbes: 1},
		},
		{
			name:  "omitting statistics on terminal output",
			flags: flags{omitStatistics: true, intervalBetweenProbes: 1},
		},
		{
			name:  "zeros in the sending flags without a server to send to",
			flags: flags{statsInterval: 0, sendInterval: 0, maxUnsent: 0, intervalBetweenProbes: 1},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.flags.validate(); err != nil {
				t.Errorf("validate() returned an unexpected error: %v", err)
			}
		})
	}
}

// The InfluxDB token and the OTLP header can come from the environment, to stay
// out of the shell history. A flag still wins.
func TestNewPrinterConfigReadsSecretsFromTheEnvironment(t *testing.T) {
	t.Setenv("INFLUXDB_TOKEN", "env-token")
	t.Setenv("OTLP_HEADER", "X-Key: env")

	tests := []struct {
		name       string
		flags      flags
		wantToken  string
		wantHeader string
	}{
		{
			name:       "no flags",
			wantToken:  "env-token",
			wantHeader: "X-Key: env",
		},
		{
			name:       "the flags are given too",
			flags:      flags{influxDBToken: "flag-token", otlpHeader: "X-Key: flag"},
			wantToken:  "flag-token",
			wantHeader: "X-Key: flag",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.flags.newPrinterConfig("example.com", 443)
			if got.InfluxDBToken != tt.wantToken || got.OTLPHeader != tt.wantHeader {
				t.Errorf("got token %q and header %q, want %q and %q",
					got.InfluxDBToken, got.OTLPHeader, tt.wantToken, tt.wantHeader)
			}
		})
	}
}

// Results that leave the machine say which one they came from. A plain -j run
// must not put the hostname in its output.
func TestNewPrinterConfigSourceLabel(t *testing.T) {
	hostname, err := os.Hostname()
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name  string
		flags flags
		want  string
	}{
		{name: "only -j", flags: flags{outputJSON: true}, want: ""},
		{name: "JSON URL", flags: flags{jsonURL: "http://localhost:8000"}, want: hostname},
		{name: "OTLP", flags: flags{otlpURL: "http://localhost:4318"}, want: hostname},
		{name: "InfluxDB", flags: flags{influxDBURL: "http://localhost:8086"}, want: hostname},
		{name: "a label of its own", flags: flags{jsonURL: "http://localhost:8000", sourceLabel: "office"}, want: "office"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.flags.newPrinterConfig("example.com", 443).SourceLabel; got != tt.want {
				t.Errorf("SourceLabel = %q, want %q", got, tt.want)
			}
		})
	}
}
