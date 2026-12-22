package printers

import (
	"fmt"
	"os"
	"strings"

	"github.com/pouriyajamshidi/tcping/v3/stats"
)

// ColorPrinter provides functionality for printing colored messages.
type ColorPrinter struct {
	cfg Config
}

// NewColorPrinter creates a new ColorPrinter instance.
func NewColorPrinter(cfg Config) *ColorPrinter {
	return &ColorPrinter{cfg: cfg}
}

// PrintStart prints the first message to indicate the target's address and port.
func (p *ColorPrinter) PrintStart(s *stats.Statistics) {
	if !s.HostnameResolved() {
		printLightCyan(os.Stdout, "Probing %s on port %d over %s%s\n", s.Hostname, s.Port, s.ProtocolStr(), viaProxy(s))
		return
	}
	printLightCyan(os.Stdout, "Probing %s on port %d over %s%s (resolved in %s ms)\n", s.Hostname, s.Port, s.ProtocolStr(), viaProxy(s), s.NameResolutionDurationStr())
}

// PrintNameResolutionDuration prints how long a hostname resolution retry took.
func (p *ColorPrinter) PrintNameResolutionDuration(s *stats.Statistics) {
	printLightCyan(os.Stdout, "Resolved in %s ms\n", s.NameResolutionDurationStr())
}

// PrintProbeSuccess prints a message when there is a successful probe response.
func (p *ColorPrinter) PrintProbeSuccess(s *stats.Statistics) {
	msg := "Reply from "

	if p.cfg.WithTimestamp {
		msg = fmt.Sprintf("%s %s", s.CurrentTimestamp(), msg)
	}

	target := s.Hostname
	if s.HostnameResolved() {
		target = fmt.Sprintf("%s (%s)", s.Hostname, s.IPStr())
	}

	msg += fmt.Sprintf("%s on port %d ", target, s.Port)

	if p.cfg.WithSourceAddress && s.SourceAddr() != "" {
		msg += fmt.Sprintf("using %s ", s.SourceAddr())
	}

	msg += fmt.Sprintf("%s_conn=%d", s.ProtocolStr(), s.OngoingSuccessfulProbes)
	msg += httpProbeSummary(s)
	msg += fmt.Sprintf(" time=%s ms", s.RTTStr())

	if s.ResolvedThisProbe {
		msg += fmt.Sprintf(" (resolved in %s ms)", s.NameResolutionDurationStr())
	}

	if s.EndedDowntime != 0 {
		msg += fmt.Sprintf(" (after %s of downtime)", s.EndedDowntimeDuration())
	}
	msg += "\n"

	printLightGreen(os.Stdout, "%s", msg)
	printLightBlue(os.Stdout, "%s", httpProbeDetails(s, p.cfg.Verbose))
	printLightBlue(os.Stdout, "%s", udpProbeDetails(s, p.cfg.Verbose))
}

// PrintProbeFailure prints a message the probe has failed.
func (p *ColorPrinter) PrintProbeFailure(s *stats.Statistics) {
	msg := "No reply from "

	if p.cfg.WithTimestamp {
		msg = fmt.Sprintf("%s %s", s.CurrentTimestamp(), msg)
	}

	target := s.Hostname
	if s.HostnameResolved() {
		target = fmt.Sprintf("%s (%s)", s.Hostname, s.IPStr())
	}

	msg += fmt.Sprintf("%s on port %d ", target, s.Port)

	if p.cfg.WithSourceAddress && s.SourceAddr() != "" {
		msg += fmt.Sprintf("using %s ", s.SourceAddr())
	}

	msg += fmt.Sprintf("%s_conn=%d", s.ProtocolStr(), s.OngoingUnsuccessfulProbes)
	msg += httpProbeSummary(s)
	msg += probeFailureReason(s)

	if s.ResolvedThisProbe {
		msg += fmt.Sprintf(" (resolved in %s ms)", s.NameResolutionDurationStr())
	}

	if s.EndedUptime != 0 {
		msg += fmt.Sprintf(" (after %s of uptime)", s.EndedUptimeDuration())
	}
	msg += "\n"

	printRed(os.Stdout, "%s", msg)
	printLightBlue(os.Stdout, "%s", httpProbeDetails(s, p.cfg.Verbose))
	printLightBlue(os.Stdout, "%s", udpProbeDetails(s, p.cfg.Verbose))
}

// PrintStatistics prints the summary of all probe statistics.
func (p *ColorPrinter) PrintStatistics(s *stats.Statistics) {
	var msg strings.Builder
	printYellow(&msg, "\n--- %s ", s.Hostname)
	if s.HostnameResolved() {
		printYellow(&msg, "(%s) ", s.IPStr())
	}
	printYellow(&msg, "TCPing statistics ---\n")

	printYellow(&msg,
		"%d %s probes transmitted on port %d | %d received, ",
		s.TotalProbes(),
		s.ProtocolStr(),
		s.Port,
		s.TotalSuccessfulProbes,
	)

	packetLoss := s.PacketLoss()

	switch {
	case packetLoss == 0:
		printGreen(&msg, "%.2f%%", packetLoss)
	case packetLoss <= 30:
		printLightYellow(&msg, "%.2f%%", packetLoss)
	default:
		printRed(&msg, "%.2f%%", packetLoss)
	}

	printYellow(&msg, " packet loss\n")

	printYellow(&msg, "successful probes:   ")
	printGreen(&msg, "%d\n", s.TotalSuccessfulProbes)

	printYellow(&msg, "unsuccessful probes: ")
	printRed(&msg, "%d\n", s.TotalUnsuccessfulProbes)

	printYellow(&msg, "outages:             ")
	printRed(&msg, "%d\n", s.TotalOutages)

	printYellow(&msg, "last successful probe:   ")
	if s.LastSuccessfulProbe.IsZero() {
		printRed(&msg, "Never succeeded\n")
	} else {
		printGreen(&msg, "%s\n", s.LastSuccessfulProbeFormatted())
	}

	printYellow(&msg, "last unsuccessful probe: ")
	if s.LastUnsuccessfulProbe.IsZero() {
		printGreen(&msg, "Never failed\n")
	} else {
		printRed(&msg, "%s\n", s.LastUnsuccessfulProbeFormatted())
	}

	printYellow(&msg, "total uptime:   ")
	printGreen(&msg, "%s\n", s.TotalUptimeDuration())
	printYellow(&msg, "total downtime: ")
	printRed(&msg, "%s\n", s.TotalDowntimeDuration())

	if s.LongestUptime.Duration != 0 {
		printYellow(&msg, "longest consecutive uptime:   ")
		printGreen(&msg, "%s ", s.LongestUptimeDuration())
		printYellow(&msg, "from ")
		printLightBlue(&msg, "%s ", s.LongestUptimeStartTime())
		printYellow(&msg, "to ")
		printLightBlue(&msg, "%s\n", s.LongestUptimeEndTime())
	}

	if s.LongestDowntime.Duration != 0 {
		printYellow(&msg, "longest consecutive downtime: ")
		printRed(&msg, "%s ", s.LongestDowntimeDuration())
		printYellow(&msg, "from ")
		printLightBlue(&msg, "%s ", s.LongestDowntimeStartTime())
		printYellow(&msg, "to ")
		printLightBlue(&msg, "%s\n", s.LongestDowntimeEndTime())
	}

	if s.HostnameResolved() {
		timeNoun := "time"
		if s.RetriedHostnameLookups != 1 {
			timeNoun = "times"
		}

		printYellow(&msg, "retried to resolve hostname: %d %s\n",
			s.RetriedHostnameLookups,
			timeNoun,
		)

		if s.FailedHostnameLookups > 0 {
			timeNoun = "time"
			if s.FailedHostnameLookups != 1 {
				timeNoun = "times"
			}

			printYellow(&msg, "failed to resolve hostname: ")
			printRed(&msg, "%d %s\n", s.FailedHostnameLookups, timeNoun)
		}

		if len(s.HostnameChanges) > 1 {
			printYellow(&msg, "IP address changes:\n")
			for i := 0; i < len(s.HostnameChanges)-1; i++ {
				printYellow(&msg, "  from ")
				printRed(&msg, "%s", s.HostnameChanges[i].Addr.String())
				printYellow(&msg, " to ")
				printGreen(&msg, "%s", s.HostnameChanges[i+1].Addr.String())
				printYellow(&msg, " at ")
				printLightBlue(&msg, "%s ", s.HostnameChanges[i+1].WhenFormatted())
				printYellow(&msg, "took ")
				printLightBlue(&msg, "%s ms\n", s.HostnameChanges[i+1].DurationStr())
			}
		}
	}

	if s.TotalSuccessfulProbes > 0 {
		printYellow(&msg, "rtt ")
		printGreen(&msg, "min")
		printYellow(&msg, "/")
		printCyan(&msg, "avg")
		printYellow(&msg, "/")
		printRed(&msg, "max")
		printYellow(&msg, "/")
		printLightBlue(&msg, "stddev: ")
		printGreen(&msg, "%.3f", s.RTTResults.Min)
		printYellow(&msg, "/")
		printCyan(&msg, "%.3f", s.RTTResults.Average)
		printYellow(&msg, "/")
		printRed(&msg, "%.3f", s.RTTResults.Max)
		printYellow(&msg, "/")
		printLightBlue(&msg, "%.3f", s.RTTResults.StdDev)
		printYellow(&msg, " ms\n")
	}

	printYellow(&msg, "%s\n", strings.Repeat("-", 40))
	printYellow(&msg, "TCPing started at: %s\n", s.StartTimeFormatted())

	// If the program was not terminated, no need to show the end time
	if !s.EndTime.IsZero() {
		printYellow(&msg, "TCPing ended at:   %s\n", s.EndTimeFormatted())
	}

	printYellow(&msg, "duration (HH:MM:SS): %s\n\n", s.RuntimeDuration())

	fmt.Print(msg.String())
}

// PrintRetryingToResolve prints a message indicating that the program is retrying to resolve a hostname.
func (p *ColorPrinter) PrintRetryingToResolve(hostname string) {
	printLightYellow(os.Stdout, "Retrying to resolve %s\n", hostname)
}

// PrintError prints an error message in red. It takes a print verb and then the arguments.
func (p *ColorPrinter) PrintError(format string, args ...any) {
	printRed(os.Stdout, format+"\n", args...)
}

// Shutdown prints statistics.
func (p *ColorPrinter) Shutdown(s *stats.Statistics) {
	if !p.cfg.OmitStatistics {
		p.PrintStatistics(s)
	}
}
