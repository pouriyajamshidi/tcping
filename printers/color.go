package printers

import (
	"fmt"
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
		printLightCyan("Probing %s on port %d over %s%s\n", s.Hostname, s.Port, s.ProtocolStr(), viaProxy(s))
		return
	}
	printLightCyan("Probing %s on port %d over %s%s (resolved in %s ms)\n", s.Hostname, s.Port, s.ProtocolStr(), viaProxy(s), s.NameResolutionDurationStr())
}

// PrintNameResolutionDuration prints how long a hostname resolution retry took.
func (p *ColorPrinter) PrintNameResolutionDuration(s *stats.Statistics) {
	printLightCyan("Resolved in %s ms\n", s.NameResolutionDurationStr())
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

	printLightGreen("%s", msg)
	printLightBlue("%s", httpProbeDetails(s, p.cfg.Verbose))
	printLightBlue("%s", udpProbeDetails(s, p.cfg.Verbose))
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

	printRed("%s", msg)
	printLightBlue("%s", httpProbeDetails(s, p.cfg.Verbose))
	printLightBlue("%s", udpProbeDetails(s, p.cfg.Verbose))
}

// PrintStatistics prints the summary of all probe statistics.
func (p *ColorPrinter) PrintStatistics(s *stats.Statistics) {
	var msg strings.Builder
	fprintYellow(&msg, "\n--- %s ", s.Hostname)
	if s.HostnameResolved() {
		fprintYellow(&msg, "(%s) ", s.IPStr())
	}
	fprintYellow(&msg, "TCPing statistics ---\n")

	fprintYellow(&msg,
		"%d %s probes transmitted on port %d | %d received, ",
		s.TotalProbes(),
		s.ProtocolStr(),
		s.Port,
		s.TotalSuccessfulProbes,
	)

	packetLoss := s.PacketLoss()

	switch {
	case packetLoss == 0:
		fprintGreen(&msg, "%.2f%%", packetLoss)
	case packetLoss <= 30:
		fprintLightYellow(&msg, "%.2f%%", packetLoss)
	default:
		fprintRed(&msg, "%.2f%%", packetLoss)
	}

	fprintYellow(&msg, " packet loss\n")

	fprintYellow(&msg, "successful probes:   ")
	fprintGreen(&msg, "%d\n", s.TotalSuccessfulProbes)

	fprintYellow(&msg, "unsuccessful probes: ")
	fprintRed(&msg, "%d\n", s.TotalUnsuccessfulProbes)

	fprintYellow(&msg, "outages:             ")
	fprintRed(&msg, "%d\n", s.TotalOutages)

	fprintYellow(&msg, "last successful probe:   ")
	if s.LastSuccessfulProbe.IsZero() {
		fprintRed(&msg, "Never succeeded\n")
	} else {
		fprintGreen(&msg, "%s\n", s.LastSuccessfulProbeFormatted())
	}

	fprintYellow(&msg, "last unsuccessful probe: ")
	if s.LastUnsuccessfulProbe.IsZero() {
		fprintGreen(&msg, "Never failed\n")
	} else {
		fprintRed(&msg, "%s\n", s.LastUnsuccessfulProbeFormatted())
	}

	fprintYellow(&msg, "total uptime:   ")
	fprintGreen(&msg, "%s\n", s.TotalUptimeDuration())
	fprintYellow(&msg, "total downtime: ")
	fprintRed(&msg, "%s\n", s.TotalDowntimeDuration())

	if s.LongestUptime.Duration != 0 {
		fprintYellow(&msg, "longest consecutive uptime:   ")
		fprintGreen(&msg, "%s ", s.LongestUptimeDuration())
		fprintYellow(&msg, "from ")
		fprintLightBlue(&msg, "%s ", s.LongestUptimeStartTime())
		fprintYellow(&msg, "to ")
		fprintLightBlue(&msg, "%s\n", s.LongestUptimeEndTime())
	}

	if s.LongestDowntime.Duration != 0 {
		fprintYellow(&msg, "longest consecutive downtime: ")
		fprintRed(&msg, "%s ", s.LongestDowntimeDuration())
		fprintYellow(&msg, "from ")
		fprintLightBlue(&msg, "%s ", s.LongestDowntimeStartTime())
		fprintYellow(&msg, "to ")
		fprintLightBlue(&msg, "%s\n", s.LongestDowntimeEndTime())
	}

	if s.HostnameResolved() {
		timeNoun := "time"
		if s.RetriedHostnameLookups != 1 {
			timeNoun = "times"
		}

		fprintYellow(&msg, "retried to resolve hostname: %d %s\n",
			s.RetriedHostnameLookups,
			timeNoun,
		)

		if s.FailedHostnameLookups > 0 {
			timeNoun = "time"
			if s.FailedHostnameLookups != 1 {
				timeNoun = "times"
			}

			fprintYellow(&msg, "failed to resolve hostname: ")
			fprintRed(&msg, "%d %s\n", s.FailedHostnameLookups, timeNoun)
		}

		if len(s.HostnameChanges) > 1 {
			fprintYellow(&msg, "IP address changes:\n")
			for i := 0; i < len(s.HostnameChanges)-1; i++ {
				fprintYellow(&msg, "  from ")
				fprintRed(&msg, "%s", s.HostnameChanges[i].Addr.String())
				fprintYellow(&msg, " to ")
				fprintGreen(&msg, "%s", s.HostnameChanges[i+1].Addr.String())
				fprintYellow(&msg, " at ")
				fprintLightBlue(&msg, "%s ", s.HostnameChanges[i+1].WhenFormatted())
				fprintYellow(&msg, "took ")
				fprintLightBlue(&msg, "%s ms\n", s.HostnameChanges[i+1].DurationStr())
			}
		}
	}

	if s.TotalSuccessfulProbes > 0 {
		fprintYellow(&msg, "rtt ")
		fprintGreen(&msg, "min")
		fprintYellow(&msg, "/")
		fprintCyan(&msg, "avg")
		fprintYellow(&msg, "/")
		fprintRed(&msg, "max")
		fprintYellow(&msg, "/")
		fprintLightBlue(&msg, "stddev: ")
		fprintGreen(&msg, "%.3f", s.RTTResults.Min)
		fprintYellow(&msg, "/")
		fprintCyan(&msg, "%.3f", s.RTTResults.Average)
		fprintYellow(&msg, "/")
		fprintRed(&msg, "%.3f", s.RTTResults.Max)
		fprintYellow(&msg, "/")
		fprintLightBlue(&msg, "%.3f", s.RTTResults.StdDev)
		fprintYellow(&msg, " ms\n")
	}

	fprintYellow(&msg, "%s\n", strings.Repeat("-", 40))
	fprintYellow(&msg, "TCPing started at: %s\n", s.StartTimeFormatted())

	// If the program was not terminated, no need to show the end time
	if !s.EndTime.IsZero() {
		fprintYellow(&msg, "TCPing ended at:   %s\n", s.EndTimeFormatted())
	}

	fprintYellow(&msg, "duration (HH:MM:SS): %s\n\n", s.RuntimeDuration())

	fmt.Print(msg.String())
}

// PrintRetryingToResolve prints a message indicating that the program is retrying to resolve a hostname.
func (p *ColorPrinter) PrintRetryingToResolve(hostname string) {
	printLightYellow("Retrying to resolve %s\n", hostname)
}

// PrintError prints an error message in red. It takes a print verb and then the arguments.
func (p *ColorPrinter) PrintError(format string, args ...any) {
	printRed(format+"\n", args...)
}

// Shutdown prints statistics.
func (p *ColorPrinter) Shutdown(s *stats.Statistics) {
	if !p.cfg.OmitStatistics {
		p.PrintStatistics(s)
	}
}
