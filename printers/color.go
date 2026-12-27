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

	fprintYellow(&msg, "%d %s probes sent to port %d, ",
		s.TotalProbes(),
		s.ProtocolStr(),
		s.Port,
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

	fprintYellow(&msg, " failed\n\n")

	fprintYellow(&msg, "succeeded:       ")
	fprintGreen(&msg, "%d\n", s.TotalSuccessfulProbes)

	fprintYellow(&msg, "failed:          ")
	fprintRed(&msg, "%d", s.TotalUnsuccessfulProbes)
	if s.TotalOutages > 0 {
		outageNoun := "outage"
		if s.TotalOutages != 1 {
			outageNoun = "outages"
		}

		fprintYellow(&msg, " in ")
		fprintRed(&msg, "%d", s.TotalOutages)
		fprintYellow(&msg, " %s", outageNoun)
	}
	msg.WriteString("\n")

	fprintYellow(&msg, "last success:    ")
	if s.LastSuccessfulProbe.IsZero() {
		fprintRed(&msg, "never\n")
	} else {
		fprintGreen(&msg, "%s\n", s.LastSuccessfulProbeFormatted())
	}

	fprintYellow(&msg, "last failure:    ")
	if s.LastUnsuccessfulProbe.IsZero() {
		fprintGreen(&msg, "never\n")
	} else {
		fprintRed(&msg, "%s\n", s.LastUnsuccessfulProbeFormatted())
	}

	fprintYellow(&msg, "uptime:          ")
	fprintGreen(&msg, "%s\n", s.TotalUptimeDuration())
	fprintYellow(&msg, "downtime:        ")
	fprintRed(&msg, "%s\n", s.TotalDowntimeDuration())

	if s.LongestUptime.Duration != 0 {
		fprintYellow(&msg, "longest uptime:  ")
		fprintGreen(&msg, "%s ", s.LongestUptimeDuration())
		fprintYellow(&msg, "from ")
		fprintLightBlue(&msg, "%s ", s.LongestUptimeStartTime())
		fprintYellow(&msg, "to ")
		fprintLightBlue(&msg, "%s\n", s.LongestUptimeEndTime())
	}

	if s.LongestDowntime.Duration != 0 {
		fprintYellow(&msg, "longest outage:  ")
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

		fprintYellow(&msg, "hostname:        retried %d %s", s.RetriedHostnameLookups, timeNoun)

		if s.FailedHostnameLookups > 0 {
			lookupNoun := "lookup"
			if s.FailedHostnameLookups != 1 {
				lookupNoun = "lookups"
			}

			fprintYellow(&msg, ", ")
			fprintRed(&msg, "%d %s failed", s.FailedHostnameLookups, lookupNoun)
		}
		msg.WriteString("\n")

		if len(s.HostnameChanges) > 1 {
			fprintYellow(&msg, "IP changes:      %d\n", len(s.HostnameChanges)-1)
			fprintYellow(&msg, "  started with   ")
			fprintGreen(&msg, "%s\n", s.HostnameChanges[0].Addr.String())

			for _, change := range s.HostnameChanges[1:] {
				fprintYellow(&msg, "  changed to     ")
				fprintGreen(&msg, "%s ", change.Addr.String())
				fprintYellow(&msg, "at ")
				fprintLightBlue(&msg, "%s", change.WhenFormatted())
				fprintYellow(&msg, ", lookup took ")
				fprintLightBlue(&msg, "%s", change.DurationStr())
				fprintYellow(&msg, " ms\n")
			}
		}
	}

	if s.TotalSuccessfulProbes > 0 {
		fprintYellow(&msg, "rtt:             ")
		fprintGreen(&msg, "%.3f min", s.RTTResults.Min)
		fprintYellow(&msg, " / ")
		fprintCyan(&msg, "%.3f avg", s.RTTResults.Average)
		fprintYellow(&msg, " / ")
		fprintRed(&msg, "%.3f max", s.RTTResults.Max)
		fprintYellow(&msg, " / ")
		fprintLightBlue(&msg, "%.3f stddev", s.RTTResults.StdDev)
		fprintYellow(&msg, " ms\n")
	}

	fprintYellow(&msg, "started:         %s\n", s.StartTimeFormatted())

	// If the program was not terminated, no need to show the end time
	if !s.EndTime.IsZero() {
		fprintYellow(&msg, "ended:           %s\n", s.EndTimeFormatted())
	}

	fprintYellow(&msg, "duration:        %s\n\n", s.RuntimeDuration())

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
