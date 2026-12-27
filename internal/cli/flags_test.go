package cli

import (
	"flag"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestFlagsRequiringValue(t *testing.T) {
	useTestFlagSet(t)

	fv := flagsRequiringValue()

	wantValue := []string{
		"c", "i", "t", "r", "dns-server", "dns-timeout", "I", "proxy",
		"json-url", "csv", "otlp", "otlp-header",
		"influxdb", "influxdb-org", "influxdb-bucket", "influxdb-token",
		"stats-interval", "send-interval", "max-unsent", "source-label",
		"sqlite", "completions",
	}
	for _, name := range wantValue {
		if !fv[name] {
			t.Errorf("expected %q to require a value", name)
		}
	}

	wantBool := []string{
		"4", "6", "D", "resolve-every-probe", "show-source-address",
		"failures-only", "no-stats", "v", "insecure", "full-page",
		"udp-server", "json-server", "no-color", "j", "pretty",
		"csv-no-timestamp", "version", "u",
	}
	for _, name := range wantBool {
		if fv[name] {
			t.Errorf("expected %q to be a bool flag", name)
		}
	}
}

func TestSecondsToDuration(t *testing.T) {
	tests := []struct {
		name    string
		seconds float64
		want    time.Duration
	}{
		{
			name:    "whole second",
			seconds: 1,
			want:    time.Second,
		},
		{
			name:    "zero",
			seconds: 0,
			want:    0,
		},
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
			name:    "more than a second",
			seconds: 2.5,
			want:    2500 * time.Millisecond,
		},
		{
			name:    "one millisecond",
			seconds: 0.001,
			want:    time.Millisecond,
		},
		{
			name:    "sub-millisecond is kept, not floored to zero",
			seconds: 0.0005,
			want:    500 * time.Microsecond,
		},
		{
			name:    "sub-millisecond part of a larger value is kept",
			seconds: 1.0005,
			want:    time.Second + 500*time.Microsecond,
		},
		{
			name:    "microsecond",
			seconds: 0.000001,
			want:    time.Microsecond,
		},
		{
			name:    "an hour",
			seconds: 3600,
			want:    time.Hour,
		},
		{
			name:    "negative",
			seconds: -1,
			want:    -time.Second,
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
			name: "the order of the positional arguments is kept",
			args: []string{"-4", "example.com", "443"},
			want: []string{"-4", "example.com", "443"},
		},
		{
			name: "nothing but positional arguments",
			args: []string{"example.com", "443"},
			want: []string{"example.com", "443"},
		},
		{
			name: "nothing but flags",
			args: []string{"-4", "-D"},
			want: []string{"-4", "-D"},
		},
		{
			name: "no arguments at all",
			args: []string{},
			want: []string{},
		},
		{
			name: "the host:port form is a single positional argument",
			args: []string{"example.com:443", "-c", "5"},
			want: []string{"-c", "5", "example.com:443"},
		},
		{
			name: "a long flag written with two dashes still takes its value",
			args: []string{"example.com", "53", "--dns-server", "1.1.1.1"},
			want: []string{"--dns-server", "1.1.1.1", "example.com", "53"},
		},
		{
			name: "a bool flag does not swallow the argument after it",
			args: []string{"-4", "example.com", "-D", "443"},
			want: []string{"-4", "-D", "example.com", "443"},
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
			name: "a value that looks like a hostname is still a value",
			args: []string{"-csv", "out.csv", "example.com", "443"},
			want: []string{"-csv", "out.csv", "example.com", "443"},
		},
		{
			name: "a negative number is kept as the value of a flag",
			args: []string{"example.com", "443", "-t", "-1"},
			want: []string{"-t", "-1", "example.com", "443"},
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
			name: "another flag follows it",
			args: []string{"-c", "-4", "example.com", "443"},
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
			want: "-dns-server option requires a value",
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
			name:  "both IP versions at once",
			flags: flags{useIPv4: true, useIPv6: true, intervalBetweenProbes: 1},
			want:  "only one IP version can be specified",
		},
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
			name:  "SOCKS proxy with an IPv6 address without brackets",
			flags: flags{proxy: "socks5://2001:db8::1", intervalBetweenProbes: 1},
			want:  `invalid URL "socks5://2001:db8::1", an IPv6 address needs brackets, like "socks5://[::1]"`,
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
			want:  "interval between probes should be more than 0 seconds",
		},
		{
			name:  "a negative probe interval",
			flags: flags{intervalBetweenProbes: -1},
			want:  "interval between probes should be more than 0 seconds",
		},
		{
			name:  "a zero statistics interval with an OTLP URL",
			flags: flags{otlpURL: "http://localhost:4318", statsInterval: 0, intervalBetweenProbes: 1},
			want:  "statistics interval should be more than 0 seconds",
		},
		{
			name:  "a zero statistics interval with an InfluxDB URL",
			flags: flags{influxDBURL: "http://localhost:8086", statsInterval: 0, intervalBetweenProbes: 1},
			want:  "statistics interval should be more than 0 seconds",
		},
		{
			name:  "a zero send interval with an OTLP URL",
			flags: flags{otlpURL: "http://localhost:4318", statsInterval: 10, sendInterval: 0, intervalBetweenProbes: 1},
			want:  "send interval should be more than 0 seconds",
		},
		{
			name:  "a negative send interval with an InfluxDB URL",
			flags: flags{influxDBURL: "http://localhost:8086", statsInterval: 10, sendInterval: -1, intervalBetweenProbes: 1},
			want:  "send interval should be more than 0 seconds",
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
			name:  "a negative timeout",
			flags: flags{timeout: -1, intervalBetweenProbes: 1},
			want:  "timeout should be 0 or more seconds",
		},
		{
			name:  "a negative DNS timeout",
			flags: flags{dnsTimeout: -1, intervalBetweenProbes: 1},
			want:  "DNS timeout should be 0 or more seconds",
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

func TestValidateAcceptsFlagsThatGoTogether(t *testing.T) {
	tests := []struct {
		name  string
		flags flags
	}{
		{
			name:  "nothing but a probe interval",
			flags: flags{intervalBetweenProbes: 1},
		},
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
			name:  "HTTP proxy with a hostname and a port",
			flags: flags{proxy: "http://proxy.example.com:3128", intervalBetweenProbes: 1},
		},
		{
			name:  "omitting statistics on terminal output",
			flags: flags{omitStatistics: true, intervalBetweenProbes: 1},
		},
		{
			name:  "a statistics interval of zero without an OTLP or InfluxDB URL",
			flags: flags{statsInterval: 0, intervalBetweenProbes: 1},
		},
		{
			name:  "a send interval of zero without an OTLP or InfluxDB URL",
			flags: flags{sendInterval: 0, intervalBetweenProbes: 1},
		},
		{
			name:  "keeping zero unsent results without a server to send to",
			flags: flags{maxUnsent: 0, intervalBetweenProbes: 1},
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
