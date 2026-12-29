package cli

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/pouriyajamshidi/tcping/v3/internal/version"
)

// printAbout writes the version, the author and the repository to w.
func printAbout(w io.Writer) {
	fmt.Fprintf(w, "TCPING version %s\n", version.Current)
	fmt.Fprintln(w, "By Pouriya Jamshidi")
	fmt.Fprintln(w, "https://github.com/pouriyajamshidi/tcping")
}

// printUsage writes how tcping should be run to w.
func printUsage(w io.Writer) {
	fmt.Fprintln(w)
	printAbout(w)
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Try running tcping like:")
	fmt.Fprintln(w, "tcping www.example.com 443")
	fmt.Fprintln(w, "Or use the <hostname/ip:port> format:")
	fmt.Fprintln(w, "tcping www.example.com:443")
	fmt.Fprintln(w, "Or probe over HTTP(S) by giving a URL:")
	fmt.Fprintln(w, "tcping https://www.example.com/health")
	fmt.Fprintln(w, "Or probe over UDP:")
	fmt.Fprintln(w, "tcping udp://www.example.com 53")
	fmt.Fprint(w, "\n[optional flags]\n")

	flag.VisitAll(func(f *flag.Flag) {
		flagName := f.Name
		if len(f.Name) > 1 {
			flagName = "-" + flagName
		}

		fmt.Fprintf(w, "  -%s : %s\n", flagName, f.Usage)
	})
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
