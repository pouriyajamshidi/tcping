package printers

import (
	"fmt"
	"strings"

	"github.com/pouriyajamshidi/tcping/v3/stats"
)

// PlainPrinter provides functionality for printing messages in plain text (colorless).
type PlainPrinter struct {
	cfg Config
}

// NewPlainPrinter creates a new PlainPrinter instance.
func NewPlainPrinter(cfg Config) *PlainPrinter {
	return &PlainPrinter{cfg: cfg}
}

// PrintStart prints the first message to indicate the target's address and port.
func (p *PlainPrinter) PrintStart(s *stats.Statistics) {
	if !s.HostnameResolved() {
		fmt.Printf("Probing %s on port %d over %s%s\n", s.Hostname, s.Port, s.ProtocolStr(), viaProxy(s))
		return
	}
	fmt.Printf("Probing %s on port %d over %s%s (resolved in %s ms)\n", s.Hostname, s.Port, s.ProtocolStr(), viaProxy(s), s.NameResolutionDurationStr())
}

// PrintNameResolutionDuration prints how long a hostname resolution retry took.
func (p *PlainPrinter) PrintNameResolutionDuration(s *stats.Statistics) {
	fmt.Printf("Resolved in %s ms\n", s.NameResolutionDurationStr())
}

// PrintProbeSuccess prints a message when there is a successful probe response.
func (p *PlainPrinter) PrintProbeSuccess(s *stats.Statistics) {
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
	msg += httpProbeDetails(s, p.cfg.Verbose)
	msg += udpProbeDetails(s, p.cfg.Verbose)

	fmt.Print(msg)
}

// PrintProbeFailure prints a message the probe has failed.
func (p *PlainPrinter) PrintProbeFailure(s *stats.Statistics) {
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
	msg += httpProbeDetails(s, p.cfg.Verbose)
	msg += udpProbeDetails(s, p.cfg.Verbose)

	fmt.Print(msg)
}

// PrintStatistics prints the summary of all probe statistics.
func (p *PlainPrinter) PrintStatistics(s *stats.Statistics) {
	var msg strings.Builder
	fmt.Fprintf(&msg, "\n--- %s ", s.Hostname)
	if s.HostnameResolved() {
		fmt.Fprintf(&msg, "(%s) ", s.IP)
	}
	msg.WriteString("TCPing statistics ---\n")

	fmt.Fprintf(&msg, "%d %s probes sent to port %d, %.2f%% failed\n\n",
		s.TotalProbes(),
		s.ProtocolStr(),
		s.Port,
		s.PacketLoss(),
	)

	fmt.Fprintf(&msg, "succeeded:       %d\n", s.TotalSuccessfulProbes)

	fmt.Fprintf(&msg, "failed:          %d", s.TotalUnsuccessfulProbes)
	if s.TotalOutages > 0 {
		outageNoun := "outage"
		if s.TotalOutages != 1 {
			outageNoun = "outages"
		}

		fmt.Fprintf(&msg, " in %d %s", s.TotalOutages, outageNoun)
	}
	msg.WriteString("\n")

	msg.WriteString("last success:    ")
	if s.LastSuccessfulProbe.IsZero() {
		msg.WriteString("never\n")
	} else {
		fmt.Fprintf(&msg, "%s\n", s.LastSuccessfulProbeFormatted())
	}

	msg.WriteString("last failure:    ")
	if s.LastUnsuccessfulProbe.IsZero() {
		msg.WriteString("never\n")
	} else {
		fmt.Fprintf(&msg, "%s\n", s.LastUnsuccessfulProbeFormatted())
	}

	fmt.Fprintf(&msg, "uptime:          %s\n", s.TotalUptimeDuration())
	fmt.Fprintf(&msg, "downtime:        %s\n", s.TotalDowntimeDuration())

	if s.LongestUptime.Duration != 0 {
		fmt.Fprintf(&msg, "longest uptime:  %s ", s.LongestUptimeDuration())
		fmt.Fprintf(&msg, "from %s ", s.LongestUptimeStartTime())
		fmt.Fprintf(&msg, "to %s\n", s.LongestUptimeEndTime())
	}

	if s.LongestDowntime.Duration != 0 {
		fmt.Fprintf(&msg, "longest outage:  %s ", s.LongestDowntimeDuration())
		fmt.Fprintf(&msg, "from %s ", s.LongestDowntimeStartTime())
		fmt.Fprintf(&msg, "to %s\n", s.LongestDowntimeEndTime())
	}

	if s.HostnameResolved() {
		timeNoun := "time"
		if s.RetriedHostnameLookups != 1 {
			timeNoun = "times"
		}

		fmt.Fprintf(&msg, "hostname:        retried %d %s", s.RetriedHostnameLookups, timeNoun)

		if s.FailedHostnameLookups > 0 {
			lookupNoun := "lookup"
			if s.FailedHostnameLookups != 1 {
				lookupNoun = "lookups"
			}

			fmt.Fprintf(&msg, ", %d %s failed", s.FailedHostnameLookups, lookupNoun)
		}
		msg.WriteString("\n")

		if len(s.HostnameChanges) > 1 {
			fmt.Fprintf(&msg, "IP changes:      %d\n", len(s.HostnameChanges)-1)
			fmt.Fprintf(&msg, "  started with   %s\n", s.HostnameChanges[0].Addr.String())

			for _, change := range s.HostnameChanges[1:] {
				fmt.Fprintf(&msg, "  changed to     %s ", change.Addr.String())
				fmt.Fprintf(&msg, "at %s, ", change.WhenFormatted())
				fmt.Fprintf(&msg, "lookup took %s ms\n", change.DurationStr())
			}
		}
	}

	if s.TotalSuccessfulProbes > 0 {
		fmt.Fprintf(&msg, "rtt:             %.3f min / %.3f avg / %.3f max / %.3f stddev ms\n",
			s.RTTResults.Min,
			s.RTTResults.Average,
			s.RTTResults.Max,
			s.RTTResults.StdDev,
		)
	}

	fmt.Fprintf(&msg, "started:         %s\n", s.StartTimeFormatted())

	// If the program was not terminated, no need to show the end time
	if !s.EndTime.IsZero() {
		fmt.Fprintf(&msg, "ended:           %s\n", s.EndTimeFormatted())
	}

	fmt.Fprintf(&msg, "duration:        %s\n\n", s.RuntimeDuration())

	fmt.Print(msg.String())
}

// PrintRetryingToResolve prints a message indicating that the program is retrying to resolve a hostname.
func (p *PlainPrinter) PrintRetryingToResolve(hostname string) {
	fmt.Printf("Retrying to resolve %s\n", hostname)
}

// PrintError prints an error message. It takes a print verb and then the arguments.
func (p *PlainPrinter) PrintError(format string, args ...any) {
	fmt.Printf(format+"\n", args...)
}

// Shutdown prints statistics.
func (p *PlainPrinter) Shutdown(s *stats.Statistics) {
	if !p.cfg.OmitStatistics {
		p.PrintStatistics(s)
	}
}
