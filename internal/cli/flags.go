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
				return fmt.Errorf("%s option requires a value", withDashes(option))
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

// withDashes puts one dash before the name of a short flag and two before a
// long one, like the help writes them.
func withDashes(name string) string {
	if len(name) == 1 {
		return "-" + name
	}

	return "--" + name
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

	flag.BoolVar(&f.useIPv4, "4", false, "Only use IPv4.")

	flag.BoolVar(&f.useIPv6, "6", false, "Only use IPv6.")

	flag.UintVar(&f.probesBeforeQuit,
		"c",
		0,
		"Stop after <n> probes. No limit by default.")

	flag.Float64Var(&f.intervalBetweenProbes,
		"i",
		1,
		`Time between probes. Decimals like 0.5 work.
		Default: 1`)

	flag.Float64Var(&f.timeout,
		"t",
		1,
		`Time to wait for a response. 0 means no limit.
		Default: 1, or 3 for an http(s):// target`)

	flag.BoolVar(&f.showTimestamp,
		"D",
		false,
		"Show a timestamp for each probe.")

	flag.UintVar(&f.retryHostnameResolveAfterNFailures,
		"r",
		0,
		`Look the hostname up again after <n> failed
		probes in a row. Not with --proxy.`)

	flag.BoolVar(&f.resolveEveryProbe,
		"resolve-every-probe",
		false,
		`Look the hostname up before every probe.
		Overrides -r. Not with --proxy.`)

	flag.StringVar(&f.customDNSServer,
		"dns-server",
		"",
		`DNS server to use instead of the system's, e.g.
		1.1.1.1, 1.1.1.1:53 or [2606:4700:4700::1111]:53`)

	flag.Float64Var(&f.dnsTimeout,
		"dns-timeout",
		dns.DefaultTimeout.Seconds(),
		`Time to wait for a DNS answer. 0 means no limit.
		Default: 2`)

	flag.StringVar(&f.interfaceName,
		"I",
		"",
		`Send the probes and the DNS lookups from this
		network interface or IP address.`)

	flag.BoolVar(&f.showSourceAddress,
		"show-source-address",
		false,
		"Show the source address and port of each probe.")

	flag.BoolVar(&f.showFailuresOnly,
		"failures-only",
		false,
		`Show only the failed probes. The statistics
		still count all of them.`)

	flag.BoolVar(&f.omitStatistics,
		"no-stats",
		false,
		`Do not show the statistics at the end. Pressing
		Enter still shows them.`)

	flag.BoolVar(&f.verbose,
		"v",
		false,
		`Show more about each probe. For HTTP(S): version,
		TLS, certificate and timings. For UDP: the probe
		number. Nothing more for TCP.`)

	flag.BoolVar(&f.skipTLSVerify,
		"insecure",
		false,
		`Do not check the certificate of an https://
		target or proxy, e.g. when it is self-signed.`)

	flag.BoolVar(&f.fullPage,
		"full-page",
		false,
		`Time the download of the whole page, not only the
		first answer. A big page may need a longer -t.`)

	flag.StringVar(&f.proxy,
		"proxy",
		"",
		`Send TCP and HTTP(S) probes through a proxy, e.g.
		socks5://user:password@127.0.0.1:1080. Works with
		http://, https://, socks5:// and socks5h://.`)

	flag.BoolVar(&f.udpServer,
		"udp-server",
		false,
		`Send every UDP packet back, so that udp:// probes
		to this machine get a reply.`)

	flag.BoolVar(&f.jsonServer,
		"json-server",
		false,
		`Print the JSON events that another tcping sends
		here with --json-url.`)

	flag.BoolVar(&f.noColor, "no-color", false, "Do not color the output.")

	flag.BoolVar(&f.outputJSON,
		"j",
		false,
		"Print the results as JSON.")

	flag.BoolVar(&f.prettyJSON,
		"pretty",
		false,
		"Indent the JSON. Needs -j or --json-url.")

	flag.StringVar(&f.jsonURL,
		"json-url",
		"",
		`Send each JSON event to an HTTP server instead of
		printing it. Works without -j.`)

	flag.StringVar(&f.CSVPath,
		"csv",
		"",
		`Save the probes to a CSV file, and the statistics
		to a second one ending in _stats. Both names get
		the date and time added.`)

	flag.BoolVar(&f.csvNoTimestamp,
		"csv-no-timestamp",
		false,
		`Do not add the date and time to the --csv names.
		The next run then overwrites the files.`)

	flag.StringVar(&f.otlpURL,
		"otlp",
		"",
		`Send metrics to an OTLP HTTP endpoint, e.g.
		http://localhost:4318`)

	flag.StringVar(&f.otlpHeader,
		"otlp-header",
		"",
		`HTTP header to send along, e.g.
		"Authorization: Bearer <token>". Can be set in
		OTLP_HEADER, to stay out of the shell history.`)

	flag.StringVar(&f.influxDBURL,
		"influxdb",
		"",
		`Send metrics to an InfluxDB v2 or v3 server, e.g.
		http://localhost:8086`)

	flag.StringVar(&f.influxDBOrg,
		"influxdb-org",
		"",
		"Organization to write to. Needed by --influxdb.")

	flag.StringVar(&f.influxDBBucket,
		"influxdb-bucket",
		"",
		"Bucket to write to. Needed by --influxdb.")

	flag.StringVar(&f.influxDBToken,
		"influxdb-token",
		"",
		`API token. Needed by --influxdb. Can be set in
		INFLUXDB_TOKEN, to stay out of the shell history.`)

	flag.Float64Var(&f.statsInterval,
		"stats-interval",
		10,
		"How often to send the statistics. Default: 10")

	flag.Float64Var(&f.sendInterval,
		"send-interval",
		5,
		`The longest to wait before sending the results.
		A full batch is sent sooner. Default: 5`)

	flag.IntVar(&f.maxUnsent,
		"max-unsent",
		10_000,
		`How many results to keep while the server is down.
		The oldest are dropped first. Default: 10000`)

	flag.StringVar(&f.sourceLabel,
		"source-label",
		"",
		`Name of this machine in the results, to tell
		several apart. Also works with -j.
		Default: the hostname, or none with only -j`)

	flag.StringVar(&f.SQLitePath,
		"sqlite",
		"",
		`Save the results to an sqlite3 database.
		Not available on Windows.`)

	flag.BoolVar(&f.showVer, "version", false, "Show the version and exit.")

	flag.BoolVar(&f.checkUpdates, "u", false, "Check for updates and exit.")

	flag.StringVar(&f.completionsShell,
		"completions",
		"",
		`Print the completion script for bash, zsh, fish or
		powershell and exit.`)

	return &f
}

// oneDay is the most seconds a timeout or an interval can have. A number that
// is far too big does not fit in a time.Duration and can turn negative.
const oneDay = 86400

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

	// The time checks below ask if the value is allowed, not if it is wrong.
	// The flag package accepts NaN, which is neither below 0 nor above a day.

	// Probing is driven by a time.Ticker, which panics on a zero or
	// negative interval.
	if !(secondsToDuration(f.intervalBetweenProbes) > 0 && f.intervalBetweenProbes <= oneDay) {
		return errors.New("interval between probes should be more than 0 and at most 86400 seconds (one day)")
	}

	if (f.otlpURL != "" || f.influxDBURL != "") && !(secondsToDuration(f.statsInterval) > 0 && f.statsInterval <= oneDay) {
		return errors.New("statistics interval should be more than 0 and at most 86400 seconds (one day)")
	}

	if (f.otlpURL != "" || f.influxDBURL != "") && !(secondsToDuration(f.sendInterval) > 0 && f.sendInterval <= oneDay) {
		return errors.New("send interval should be more than 0 and at most 86400 seconds (one day)")
	}

	if (f.jsonURL != "" || f.otlpURL != "" || f.influxDBURL != "") && f.maxUnsent <= 0 {
		return errors.New("the number of unsent results to keep should be more than 0")
	}

	// A negative timeout is a deadline that has already passed, so every
	// probe or lookup would fail before it was even sent.
	if !(f.timeout >= 0 && f.timeout <= oneDay) {
		return errors.New("timeout should be between 0 and 86400 seconds (one day)")
	}

	if !(f.dnsTimeout >= 0 && f.dnsTimeout <= oneDay) {
		return errors.New("DNS timeout should be between 0 and 86400 seconds (one day)")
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
