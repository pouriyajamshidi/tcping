package cli

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/pouriyajamshidi/tcping/v3/dns"
	"github.com/pouriyajamshidi/tcping/v3/printers"
)

// flagsRequiringValue inspects every flag registered on flag.CommandLine and
// returns the set of flag names that expect a value on the command line
// (i.e. anything that isn't a bool flag). Derived directly from the flag
// definitions, so it can never drift out of sync when a flag is added,
// renamed, or removed.
func flagsRequiringValue() map[string]bool {
	flagsWithValues := map[string]bool{}

	flag.VisitAll(func(f *flag.Flag) {
		// Flags created via flag.Bool implement this interface, it's the
		// same check the flag package uses internally to decide whether a
		// flag needs a following argument.
		if bf, ok := f.Value.(interface{ IsBoolFlag() bool }); ok && bf.IsBoolFlag() {
			return
		}

		flagsWithValues[f.Name] = true
	})

	return flagsWithValues
}

// isKnownFlag reports whether arg names a registered flag or a help flag.
// Used by permuteArgs so negative values like -1 stay as flag values while a
// missing value followed by another flag like "-c -4" is still rejected.
func isKnownFlag(arg string) bool {
	if !strings.HasPrefix(arg, "-") {
		return false
	}

	name := strings.TrimPrefix(arg, "-")
	name = strings.TrimPrefix(name, "-")
	name, _, _ = strings.Cut(name, "=")

	if name == "h" || name == "help" {
		return true
	}

	return flag.Lookup(name) != nil
}

// permuteArgs moves the flags in args ahead of everything else, so that
// `tcping example.com 443 -4 -c 5` works as well as `tcping -4 -c 5
// example.com 443`. Go's flag package stops looking for flags at the first
// argument that is not one, so without this the -4 and the -c would be
// ignored.
//
// In memory of Takaya, you will be missed my friend.
func permuteArgs(args []string) error {
	flagsWithValues := flagsRequiringValue()

	flagArgs := make([]string, 0, len(args))
	nonFlagArgs := make([]string, 0, len(args))

	for i := 0; i < len(args); i++ {
		arg := args[i]

		if !strings.HasPrefix(arg, "-") {
			nonFlagArgs = append(nonFlagArgs, arg)
			continue
		}

		option := strings.TrimLeft(arg, "-")

		if flagsWithValues[option] {
			if i+1 >= len(args) || isKnownFlag(args[i+1]) {
				return fmt.Errorf("-%s option requires a value", option)
			}

			flagArgs = append(flagArgs, arg, args[i+1])

			i++
			continue
		}

		// bool flags
		flagArgs = append(flagArgs, arg)
	}

	copy(args, append(flagArgs, nonFlagArgs...))
	return nil
}

// flags holds the raw values flag.Parse fills in, before they are turned
// into a config.Config and a printers.Config.
type flags struct {
	useIPv4 bool
	useIPv6 bool

	probesBeforeQuit                   uint
	intervalBetweenProbes              float64
	timeout                            float64
	retryHostnameResolveAfterNFailures uint
	resolveEveryProbe                  bool

	customDNSServer string
	dnsTimeout      float64
	interfaceName   string

	showTimestamp     bool
	showSourceAddress bool
	showFailuresOnly  bool
	omitStatistics    bool
	verbose           bool
	noColor           bool

	skipTLSVerify bool
	fullPage      bool
	proxy         string
	udpServer     bool
	jsonServer    bool

	outputJSON bool
	prettyJSON bool
	jsonURL    string

	CSVPath        string
	csvNoTimestamp bool
	SQLitePath     string

	otlpURL    string
	otlpHeader string

	influxDBURL    string
	influxDBOrg    string
	influxDBBucket string
	influxDBToken  string

	statsInterval float64
	sendInterval  float64
	maxUnsent     int

	sourceLabel string

	showVer          bool
	checkUpdates     bool
	completionsShell string
}

// registerFlags declares every command line flag and returns the struct that
// flag.Parse will fill in.
func registerFlags() *flags {
	var f flags

	flag.BoolVar(&f.useIPv4, "4", false, "Only use IPv4 to initiate probes.")

	flag.BoolVar(&f.useIPv6, "6", false, "Only use IPv6 to initiate probes.")

	flag.UintVar(&f.probesBeforeQuit,
		"c",
		0,
		`Stop after <n> probes, regardless of the result.
		By default, no limit will be applied.`)

	flag.Float64Var(&f.intervalBetweenProbes,
		"i",
		1,
		`Interval between probes.
		Real number allowed with dot as a decimal separator.
		The default value is one second`)

	flag.Float64Var(&f.timeout,
		"t",
		1,
		`Time to wait for a response in seconds.
		Real number allowed.
		0 means infinite timeout.
		The default is 1 second, or 3 seconds for an http(s):// target.`)

	flag.BoolVar(&f.showTimestamp,
		"D",
		false,
		"Show a timestamp for each probe in the output.")

	flag.UintVar(&f.retryHostnameResolveAfterNFailures,
		"r",
		0,
		`Retry resolving target's hostname after <n> number of failed probes.
		e.g. -r 10 to retry after 10 failed probes.`)

	flag.BoolVar(&f.resolveEveryProbe,
		"resolve-every-probe",
		false,
		`Resolve the target's hostname before every single probe instead of
		only at startup (and after failures, if -r is set). Has no effect
		when the target is already an IP address. Takes precedence over -r.`)

	flag.StringVar(&f.customDNSServer,
		"dns-server",
		"",
		`Custom DNS server IP to use. Defaults to the system-wide server.
		IP and port combination is allowed: 1.1.1.1:53
		An IPv6 address needs brackets then: [2606:4700:4700::1111]:53`)

	flag.Float64Var(&f.dnsTimeout,
		"dns-timeout",
		dns.DefaultTimeout.Seconds(),
		`Time to wait for a DNS response in seconds.
		Real number allowed.
		0 means infinite timeout.`)

	flag.StringVar(&f.interfaceName,
		"I",
		"",
		"Use a specific interface name or IP address to initiate the probes.")

	flag.BoolVar(&f.showSourceAddress,
		"show-source-address",
		false,
		"Show source address and port used for probes.")

	flag.BoolVar(&f.showFailuresOnly,
		"failures-only",
		false,
		"Show only the failed probes.")

	flag.BoolVar(&f.omitStatistics,
		"no-stats",
		false,
		`Do not show the statistics at program exit. Only applicable to terminal output.
		Pressing enter still shows the statistics.`)

	flag.BoolVar(&f.verbose,
		"v",
		false,
		`Show all the details an HTTP(S) probe collects: the HTTP version,
		the TLS version and cipher, the certificate expiry and the
		connect/TLS/first-byte timings, plus the download time and size
		with -full-page. For a UDP target, shows the number of
		the probe and whether the reply carried it back, so a lost probe can
		be told apart from the rest. No effect on other targets.`)

	flag.BoolVar(&f.skipTLSVerify,
		"insecure",
		false,
		`Do not check the server certificate when probing an https:// target,
		nor the certificate of an https:// proxy. Useful for self-signed or
		expired certificates.`)

	flag.BoolVar(&f.fullPage,
		"full-page",
		false,
		`Download the whole page of an http(s):// target, so the time covers
		the full download and not only the server's answer. The images,
		scripts and other files the page links to are not fetched. A big
		page may need a longer -t.`)

	flag.StringVar(&f.proxy,
		"proxy",
		"",
		`Send TCP and HTTP(S) probes through a proxy, e.g.
		http://proxy.example.com:3128 or socks5://127.0.0.1:1080. The
		http://, https://, socks5:// and socks5h:// schemes work. A login
		goes in the URL, e.g. socks5://user:password@127.0.0.1:1080. The
		proxy connects to the target's hostname on its own. The HTTPS_PROXY,
		HTTP_PROXY and NO_PROXY environment variables are not used.`)

	flag.BoolVar(&f.udpServer,
		"udp-server",
		false,
		`Do not probe. Listen on the given host and port and echo every UDP
		datagram back to its sender, so a UDP probe pointed at this machine
		gets a reply and can tell that its packet arrived.`)

	flag.BoolVar(&f.jsonServer,
		"json-server",
		false,
		`Do not probe. Listen on the given host and port and print every JSON
		event posted to it, so a tcping using -json-url elsewhere has
		somewhere to send its run.`)

	flag.BoolVar(&f.noColor, "no-color", false, "Do not colorize output.")

	flag.BoolVar(&f.outputJSON,
		"j",
		false,
		"Output in JSON format.")

	flag.BoolVar(&f.prettyJSON,
		"pretty",
		false,
		`Prettify the JSON output.
		No effect without the '-j' or '-json-url' flag.`)

	flag.StringVar(&f.jsonURL,
		"json-url",
		"",
		`Send the JSON output to an HTTP server instead of printing it,
		one POST per event, e.g. http://localhost:8000/tcping
		Turns on JSON output on its own, so '-j' is not needed.`)

	flag.StringVar(&f.CSVPath,
		"csv",
		"",
		`Path and file name to store the output in a CSV file.
		The stats will be automatically saved with the same name and '_stats' suffix.`)

	flag.BoolVar(&f.csvNoTimestamp,
		"csv-no-timestamp",
		false,
		`Use the CSV filename given via -csv as it is, without a date/time
		suffix. Repeated runs will then overwrite the same file instead of
		creating a new one.`)

	flag.StringVar(&f.otlpURL,
		"otlp",
		"",
		`Send the results to an OTLP HTTP endpoint, such as Grafana Alloy or
		the OpenTelemetry Collector, as metrics instead of printing them,
		e.g. http://localhost:4318`)

	flag.StringVar(&f.otlpHeader,
		"otlp-header",
		"",
		`Extra HTTP header to send to the -otlp endpoint, as "Name: value",
		e.g. "Authorization: Bearer <token>". Most hosted backends need one.
		Can also be given in the OTLP_HEADER environment variable, which
		keeps it out of the shell history.`)

	flag.StringVar(&f.influxDBURL,
		"influxdb",
		"",
		`Send the results to an InfluxDB v2 or v3 server as metrics instead
		of printing them, e.g. http://localhost:8086`)

	flag.StringVar(&f.influxDBOrg,
		"influxdb-org",
		"",
		`InfluxDB organization to write to. Required with the -influxdb flag.`)

	flag.StringVar(&f.influxDBBucket,
		"influxdb-bucket",
		"",
		`InfluxDB bucket to write to. Required with the -influxdb flag.`)

	flag.StringVar(&f.influxDBToken,
		"influxdb-token",
		"",
		`InfluxDB API token. Required with the -influxdb flag.
		Can also be given in the INFLUXDB_TOKEN environment variable, which
		keeps it out of the shell history.`)

	flag.Float64Var(&f.statsInterval,
		"stats-interval",
		10,
		`How often to send the statistics to OTLP or InfluxDB, in seconds.
		They are sent along with the next probe, so a longer probe interval
		delays them. No effect without the -otlp or -influxdb flag.`)

	flag.Float64Var(&f.sendInterval,
		"send-interval",
		5,
		`How often to send the results to OTLP or InfluxDB, in seconds.
		Everything since the last send goes out together. No effect without
		the -otlp or -influxdb flag.`)

	flag.IntVar(&f.maxUnsent,
		"max-unsent",
		10_000,
		`How many results to keep while the server they are sent to is down.
		Past that the oldest are dropped. A probe is about one result, or 4
		and more with -otlp. Each 10,000 take about 5 MB of memory. Raise it
		with a long -send-interval, since everything between two sends has to
		fit. No effect without the -json-url, -otlp or -influxdb flag.`)

	flag.StringVar(&f.sourceLabel,
		"source-label",
		"",
		`Name this machine in the JSON events and in the metrics sent to
		OTLP or InfluxDB, so that several machines probing the same target
		can be told apart. Results that are sent elsewhere carry the
		machine's hostname when this is not given. No effect without the
		-j, -json-url, -otlp or -influxdb flag.`)

	flag.StringVar(&f.SQLitePath,
		"sqlite",
		"",
		"Path and file name to store the output in a sqlite3 database.")

	flag.BoolVar(&f.showVer, "version", false, "Show version and exit.")

	flag.BoolVar(&f.checkUpdates, "u", false, "Check for updates and exit.")

	flag.StringVar(&f.completionsShell,
		"completions",
		"",
		`Print the completion script for a shell and exit.
		One of bash, zsh, fish or powershell.`)

	return &f
}

// secondsToDuration returns the corresponding duration from seconds expressed with a float.
func secondsToDuration(seconds float64) time.Duration {
	return time.Duration(seconds * float64(time.Second))
}

// validate rejects flag combinations and values that do not make sense.
func (f *flags) validate() error {
	if f.useIPv4 && f.useIPv6 {
		return errors.New("only one IP version can be specified")
	}

	if f.prettyJSON && !f.outputJSON && f.jsonURL == "" {
		return errors.New("--pretty has no effect without -j or --json-url")
	}

	// The file and metric printers always write their final record, so
	// there are no statistics to omit.
	if f.omitStatistics && (f.SQLitePath != "" || f.CSVPath != "" || f.otlpURL != "" || f.influxDBURL != "") {
		return errors.New("--no-stats has no effect when the output goes to a file, a database or a metrics endpoint")
	}

	// Only one printer runs, so a second destination would be left out
	// without a word.
	destinations := 0
	for _, used := range []bool{
		f.outputJSON || f.jsonURL != "",
		f.SQLitePath != "",
		f.CSVPath != "",
		f.otlpURL != "",
		f.influxDBURL != "",
	} {
		if used {
			destinations++
		}
	}
	if destinations > 1 {
		return errors.New("only one of -j/--json-url, --sqlite, --csv, --otlp and --influxdb can be used")
	}

	// All but the proxy work without a scheme too.
	for _, address := range []string{f.proxy, f.jsonURL, f.otlpURL, f.influxDBURL} {
		if !strings.Contains(address, "://") {
			address = "http://" + address
		}
		if err := checkIPv6URL(address); err != nil {
			return err
		}
	}

	// Both of them take over the target as the address to listen on, so
	// only one of them can have it.
	if f.udpServer && f.jsonServer {
		return errors.New("only one of --udp-server and --json-server can be used")
	}

	// Neither of them probes, so there is nothing to send through a proxy.
	if f.proxy != "" && (f.udpServer || f.jsonServer) {
		return errors.New("--proxy has no effect with --udp-server or --json-server")
	}

	// The proxy looks the hostname up, so there is nothing for us to look up
	// again.
	if f.proxy != "" && f.retryHostnameResolveAfterNFailures > 0 {
		return errors.New("-r does not work with --proxy, as the proxy looks the hostname up")
	}

	if f.proxy != "" && f.resolveEveryProbe {
		return errors.New("--resolve-every-probe does not work with --proxy, as the proxy looks the hostname up")
	}

	// Probing is driven by a time.Ticker, which panics on a zero or
	// negative interval.
	if secondsToDuration(f.intervalBetweenProbes) <= 0 {
		return errors.New("interval between probes should be more than 0 seconds")
	}

	if (f.otlpURL != "" || f.influxDBURL != "") && secondsToDuration(f.statsInterval) <= 0 {
		return errors.New("statistics interval should be more than 0 seconds")
	}

	if (f.otlpURL != "" || f.influxDBURL != "") && secondsToDuration(f.sendInterval) <= 0 {
		return errors.New("send interval should be more than 0 seconds")
	}

	if (f.jsonURL != "" || f.otlpURL != "" || f.influxDBURL != "") && f.maxUnsent <= 0 {
		return errors.New("the number of unsent results to keep should be more than 0")
	}

	// A negative timeout is a deadline that has already passed, so every
	// probe or lookup would fail before it was even sent.
	if f.timeout < 0 {
		return errors.New("timeout should be 0 or more seconds")
	}

	if f.dnsTimeout < 0 {
		return errors.New("DNS timeout should be 0 or more seconds")
	}

	return nil
}

// newPrinterConfig collects everything the printers need out of the flags.
func (f *flags) newPrinterConfig(target string, port uint16) printers.Config {
	// The flag wins, but the environment variable is still accepted so the
	// token or header can be kept out of the shell history.
	influxDBToken := f.influxDBToken
	if influxDBToken == "" {
		influxDBToken = os.Getenv("INFLUXDB_TOKEN")
	}

	otlpHeader := f.otlpHeader
	if otlpHeader == "" {
		otlpHeader = os.Getenv("OTLP_HEADER")
	}

	// Without this, several machines probing the same target would all
	// look alike: the same series in the metrics, and events a collector
	// cannot tell apart. Only results that leave the machine get the
	// hostname by default, so a plain -j run does not put it in output
	// that never went anywhere.
	sourceLabel := f.sourceLabel
	if sourceLabel == "" && (f.jsonURL != "" || f.otlpURL != "" || f.influxDBURL != "") {
		hostname, err := os.Hostname()
		if err != nil {
			hostname = "unknown"
		}
		sourceLabel = hostname
	}

	return printers.Config{
		Target: target,
		Port:   port,
		// An address to send the events to is a JSON destination, so it
		// picks the JSON printer without -j having to be given as well.
		OutputJSON:        f.outputJSON || f.jsonURL != "",
		PrettyJSON:        f.prettyJSON,
		JSONURL:           f.jsonURL,
		NoColor:           f.noColor,
		WithTimestamp:     f.showTimestamp,
		WithSourceAddress: f.showSourceAddress,
		OmitStatistics:    f.omitStatistics,
		Verbose:           f.verbose,
		OutputSQLitePath:  f.SQLitePath,
		OutputCSVPath:     f.CSVPath,
		CSVNoTimestamp:    f.csvNoTimestamp,
		ResolveEveryProbe: f.resolveEveryProbe,
		OTLPURL:           f.otlpURL,
		OTLPHeader:        otlpHeader,

		InfluxDBURL:    f.influxDBURL,
		InfluxDBOrg:    f.influxDBOrg,
		InfluxDBBucket: f.influxDBBucket,
		InfluxDBToken:  influxDBToken,

		StatsInterval: secondsToDuration(f.statsInterval),
		SendInterval:  secondsToDuration(f.sendInterval),
		MaxUnsent:     f.maxUnsent,
		SourceLabel:   sourceLabel,
	}
}
