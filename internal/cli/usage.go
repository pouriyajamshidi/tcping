package cli

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/pouriyajamshidi/tcping/v3/internal/version"
)

// printAbout writes the version, the author and the repository to w.
func printAbout(w io.Writer) {
	fmt.Fprintf(w, "TCPING version %s\n", version.Current)
	fmt.Fprintln(w, "By Pouriya Jamshidi")
	fmt.Fprintln(w, "https://github.com/pouriyajamshidi/tcping")
}

// helpSections is the order the help lists the flags in, with the ones that
// belong together under one title. The README lists them in the same order.
var helpSections = []struct {
	title string
	flags []string
}{
	{"Probing", []string{
		"-c <n>",
		"-i <seconds>",
		"-t <seconds>",
		"-4",
		"-6",
		"-I <name or IP>",
		"--proxy <URL>",
	}},
	{"Name resolution", []string{
		"-r <n>",
		"--resolve-every-probe",
		"--dns-server <IP>",
		"--dns-timeout <seconds>",
	}},
	{"HTTP(S)", []string{
		"--insecure",
		"--full-page",
	}},
	{"Terminal output", []string{
		"-v",
		"-D",
		"--show-source-address",
		"--failures-only",
		"--no-stats",
		"--no-color",
	}},
	{"Save or send the results (only one of JSON, CSV, sqlite3, OTLP and InfluxDB)", []string{
		"-j",
		"--pretty",
		"--json-url <URL>",
		"--csv <file>",
		"--csv-no-timestamp",
		"--sqlite <file>",
		"--otlp <URL>",
		"--otlp-header <header>",
		"--influxdb <URL>",
		"--influxdb-org <org>",
		"--influxdb-bucket <bucket>",
		"--influxdb-token <token>",
	}},
	{"With --otlp or --influxdb", []string{
		"--stats-interval <seconds>",
		"--send-interval <seconds>",
	}},
	{"With --json-url, --otlp or --influxdb", []string{
		"--max-unsent <n>",
		"--source-label <name>",
	}},
	{"Listen on the given host and port instead of probing", []string{
		"--udp-server",
		"--json-server",
	}},
	{"Other", []string{
		"-h",
		"--version",
		"-u",
		"--completions <shell>",
	}},
}

// printUsage writes how tcping should be run to w.
func printUsage(w io.Writer) {
	printAbout(w)
	fmt.Fprint(w, `
Usage:
  tcping www.example.com 443              probe over TCP
  tcping www.example.com:443              the same, as host:port
  tcping https://www.example.com/health   probe over HTTP(S)
  tcping udp://www.example.com 53         probe over UDP

Flags can go before or after the target.
`)

	for _, section := range helpSections {
		fmt.Fprintf(w, "\n%s:\n", section.title)
		for _, flagAndValue := range section.flags {
			printFlag(w, flagAndValue)
		}
	}

	fmt.Fprint(w, `
Press Enter while probing to see the statistics so far.
The exit status is 0 if at least one probe succeeded, and 1 if none did.
`)
}

// printFlag writes a flag, given as "--csv <file>", and what it does next to
// it. The lines of a longer description line up below each other.
func printFlag(w io.Writer, flagAndValue string) {
	dashedName, _, _ := strings.Cut(flagAndValue, " ")

	// The flag package handles -h on its own, so it is not registered.
	description := "Show this help and exit."
	if dashedName != "-h" {
		description = flag.Lookup(strings.TrimLeft(dashedName, "-")).Usage
	}

	for line := range strings.Lines(description) {
		fmt.Fprintf(w, "  %-26s  %s\n", flagAndValue, strings.TrimSpace(line))
		flagAndValue = ""
	}
}

// usage is what a wrong command line gets. It goes to stderr like the other
// errors and ends the program with a failure. The whole help would push the
// error above it off the screen, so this only says where to find it.
func usage() {
	fmt.Fprintln(os.Stderr, "Run tcping -h for help")
	os.Exit(1)
}

// help is what -h gets. Asking for it is not a mistake, so it goes to stdout,
// where it can be piped into a pager or grep, and ends the program normally.
func help() {
	printUsage(os.Stdout)
	os.Exit(0)
}

// showVersion displays the version and exits
func showVersion() {
	printAbout(os.Stdout)
	os.Exit(0)
}
