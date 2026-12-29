package printers

import (
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/pouriyajamshidi/tcping/v3/stats"
)

// TerminalPrinter writes probe results and statistics to the terminal, with color
// unless it is disabled by --no-color or the terminal environment.
type TerminalPrinter struct {
	cfg   Config
	color bool
}

// NewTerminalPrinter creates a new TerminalPrinter instance.
func NewTerminalPrinter(cfg Config) *TerminalPrinter {
	return &TerminalPrinter{
		cfg:   cfg,
		color: !cfg.NoColor && colorEnabled,
	}
}

func (p *TerminalPrinter) print(c ansi, format string, args ...any) {
	c.fprint(os.Stdout, p.color, format, args...)
}

func (p *TerminalPrinter) fprint(w io.Writer, c ansi, format string, args ...any) {
	c.fprint(w, p.color, format, args...)
}

// PrintStart prints the first message to indicate the target's address and port.
func (p *TerminalPrinter) PrintStart(s *stats.Statistics) {
	if !s.HostnameResolved() {
		p.print(lightCyanCode, "Probing %s on port %d over %s%s\n", s.Hostname, s.Port, s.Protocol, viaProxy(s))
		return
	}
	p.print(lightCyanCode, "Probing %s on port %d over %s%s (resolved in %s ms)\n", s.Hostname, s.Port, s.Protocol, viaProxy(s), stats.FormatMs(s.NameResolutionDuration))
}

// PrintNameResolutionDuration prints how long a hostname resolution retry took.
func (p *TerminalPrinter) PrintNameResolutionDuration(s *stats.Statistics) {
	p.print(lightCyanCode, "Resolved in %s ms\n", stats.FormatMs(s.NameResolutionDuration))
}

// PrintProbeSuccess prints a message when there is a successful probe response.
func (p *TerminalPrinter) PrintProbeSuccess(s *stats.Statistics) {
	p.printProbe(s, true)
}

// PrintProbeFailure prints a message when the probe has failed.
func (p *TerminalPrinter) PrintProbeFailure(s *stats.Statistics) {
	p.printProbe(s, false)
}

func (p *TerminalPrinter) printProbe(s *stats.Statistics, succeeded bool) {
	var msg strings.Builder

	if p.cfg.WithTimestamp {
		msg.WriteString(time.Now().Format(time.DateTime))
		msg.WriteByte(' ')
	}

	if succeeded {
		msg.WriteString("Reply from ")
	} else {
		msg.WriteString("No reply from ")
	}

	target := s.Hostname
	if s.HostnameResolved() {
		target = fmt.Sprintf("%s (%s)", s.Hostname, s.IPStr())
	}

	fmt.Fprintf(&msg, "%s on port %d ", target, s.Port)

	if p.cfg.WithSourceAddress && s.SourceAddr() != "" {
		fmt.Fprintf(&msg, "using %s ", s.SourceAddr())
	}

	if succeeded {
		fmt.Fprintf(&msg, "%s_conn=%d", s.Protocol, s.OngoingSuccessfulProbes)
		msg.WriteString(httpProbeSummary(s))
		fmt.Fprintf(&msg, " time=%.3f ms", s.LatestRTT)
	} else {
		fmt.Fprintf(&msg, "%s_conn=%d", s.Protocol, s.OngoingUnsuccessfulProbes)
		msg.WriteString(httpProbeSummary(s))
		msg.WriteString(probeFailureReason(s))
	}

	if s.ResolvedThisProbe {
		fmt.Fprintf(&msg, " (resolved in %s ms)", stats.FormatMs(s.NameResolutionDuration))
	}

	if succeeded && s.EndedDowntime != 0 {
		fmt.Fprintf(&msg, " (after %s of downtime)", stats.FormatDuration(s.EndedDowntime))
	} else if !succeeded && s.EndedUptime != 0 {
		fmt.Fprintf(&msg, " (after %s of uptime)", stats.FormatDuration(s.EndedUptime))
	}
	msg.WriteByte('\n')

	lineColor := ansi(redCode)
	if succeeded {
		lineColor = lightGreenCode
	}

	p.print(lineColor, "%s", msg.String())
	p.print(lightBlueCode, "%s", httpProbeDetails(s, p.cfg.Verbose))
	p.print(lightBlueCode, "%s", udpProbeDetails(s, p.cfg.Verbose))
}

// PrintStatistics prints the summary of all probe statistics.
func (p *TerminalPrinter) PrintStatistics(s *stats.Statistics) {
	var msg strings.Builder
	p.fprint(&msg, yellowCode, "\n--- %s ", s.Hostname)
	if s.HostnameResolved() {
		p.fprint(&msg, yellowCode, "(%s) ", s.IPStr())
	}
	p.fprint(&msg, yellowCode, "TCPing statistics ---\n")

	p.fprint(&msg, yellowCode, "%d %s probes sent to port %d, ",
		s.TotalProbes(),
		s.Protocol,
		s.Port,
	)

	packetLoss := s.PacketLoss()

	switch {
	case packetLoss == 0:
		p.fprint(&msg, greenCode, "%.2f%%", packetLoss)
	case packetLoss <= 30:
		p.fprint(&msg, lightYellowCode, "%.2f%%", packetLoss)
	default:
		p.fprint(&msg, redCode, "%.2f%%", packetLoss)
	}

	p.fprint(&msg, yellowCode, " failed\n\n")

	p.fprint(&msg, yellowCode, "succeeded:         ")
	p.fprint(&msg, greenCode, "%d\n", s.TotalSuccessfulProbes)

	p.fprint(&msg, yellowCode, "failed:            ")
	p.fprint(&msg, redCode, "%d", s.TotalUnsuccessfulProbes)
	if s.TotalOutages > 0 {
		outageNoun := "outage"
		if s.TotalOutages != 1 {
			outageNoun = "outages"
		}

		p.fprint(&msg, yellowCode, " in ")
		p.fprint(&msg, redCode, "%d", s.TotalOutages)
		p.fprint(&msg, yellowCode, " %s", outageNoun)
	}
	msg.WriteString("\n")

	p.fprint(&msg, yellowCode, "last success:      ")
	if s.LastSuccessfulProbe.IsZero() {
		p.fprint(&msg, redCode, "never\n")
	} else {
		p.fprint(&msg, greenCode, "%s\n", s.LastSuccessfulProbe.Format(time.DateTime))
	}

	p.fprint(&msg, yellowCode, "last failure:      ")
	if s.LastUnsuccessfulProbe.IsZero() {
		p.fprint(&msg, greenCode, "never\n")
	} else {
		p.fprint(&msg, redCode, "%s\n", s.LastUnsuccessfulProbe.Format(time.DateTime))
	}

	p.fprint(&msg, yellowCode, "uptime:            ")
	p.fprint(&msg, greenCode, "%s\n", stats.FormatDuration(s.TotalUptime))
	p.fprint(&msg, yellowCode, "downtime:          ")
	p.fprint(&msg, redCode, "%s\n", stats.FormatDuration(s.TotalDowntime))

	if s.LongestUptime.Duration != 0 {
		p.fprint(&msg, yellowCode, "longest uptime:    ")
		p.fprint(&msg, greenCode, "%s ", stats.FormatDuration(s.LongestUptime.Duration))
		p.fprint(&msg, yellowCode, "from ")
		p.fprint(&msg, lightBlueCode, "%s ", s.LongestUptime.Start.Format(time.DateTime))
		p.fprint(&msg, yellowCode, "to ")
		p.fprint(&msg, lightBlueCode, "%s\n", s.LongestUptime.End.Format(time.DateTime))
	}

	if s.LongestDowntime.Duration != 0 {
		p.fprint(&msg, yellowCode, "longest downtime:  ")
		p.fprint(&msg, redCode, "%s ", stats.FormatDuration(s.LongestDowntime.Duration))
		p.fprint(&msg, yellowCode, "from ")
		p.fprint(&msg, lightBlueCode, "%s ", s.LongestDowntime.Start.Format(time.DateTime))
		p.fprint(&msg, yellowCode, "to ")
		p.fprint(&msg, lightBlueCode, "%s\n", s.LongestDowntime.End.Format(time.DateTime))
	}

	if s.HostnameResolved() {
		timeNoun := "time"
		if s.RetriedHostnameLookups != 1 {
			timeNoun = "times"
		}

		p.fprint(&msg, yellowCode, "hostname:          retried %d %s", s.RetriedHostnameLookups, timeNoun)

		if s.FailedHostnameLookups > 0 {
			lookupNoun := "lookup"
			if s.FailedHostnameLookups != 1 {
				lookupNoun = "lookups"
			}

			p.fprint(&msg, yellowCode, ", ")
			p.fprint(&msg, redCode, "%d %s failed", s.FailedHostnameLookups, lookupNoun)
		}
		msg.WriteString("\n")

		if len(s.HostnameChanges) > 1 {
			p.fprint(&msg, yellowCode, "IP changes:        %d\n", len(s.HostnameChanges)-1)
			p.fprint(&msg, yellowCode, "  started with     ")
			p.fprint(&msg, greenCode, "%s\n", s.HostnameChanges[0].Addr.String())

			for _, change := range s.HostnameChanges[1:] {
				p.fprint(&msg, yellowCode, "  changed to       ")
				p.fprint(&msg, greenCode, "%s ", change.Addr.String())
				p.fprint(&msg, yellowCode, "at ")
				p.fprint(&msg, lightBlueCode, "%s", change.When.Format(time.DateTime))
				p.fprint(&msg, yellowCode, ", lookup took ")
				p.fprint(&msg, lightBlueCode, "%s", stats.FormatMs(change.Duration))
				p.fprint(&msg, yellowCode, " ms\n")
			}
		}
	}

	if s.TotalSuccessfulProbes > 0 {
		p.fprint(&msg, yellowCode, "rtt:               ")
		p.fprint(&msg, greenCode, "%.3f min", s.RTTResults.Min)
		p.fprint(&msg, yellowCode, " / ")
		p.fprint(&msg, cyanCode, "%.3f avg", s.RTTResults.Average)
		p.fprint(&msg, yellowCode, " / ")
		p.fprint(&msg, redCode, "%.3f max", s.RTTResults.Max)
		p.fprint(&msg, yellowCode, " / ")
		p.fprint(&msg, lightBlueCode, "%.3f stddev", s.RTTResults.StdDev)
		p.fprint(&msg, yellowCode, " ms\n")
	}

	p.fprint(&msg, yellowCode, "started:           %s\n", s.StartTime.Format(time.DateTime))

	// If the program was not terminated, no need to show the end time
	if !s.EndTime.IsZero() {
		p.fprint(&msg, yellowCode, "ended:             %s\n", s.EndTime.Format(time.DateTime))
	}

	p.fprint(&msg, yellowCode, "duration:          %s\n\n", s.RuntimeDuration())

	fmt.Print(msg.String())
}

// PrintRetryingToResolve prints a message indicating that the program is retrying to resolve a hostname.
func (p *TerminalPrinter) PrintRetryingToResolve(hostname string) {
	p.print(lightYellowCode, "Retrying to resolve %s\n", hostname)
}

// PrintError prints an error message in red. It takes a print verb and then the arguments.
func (p *TerminalPrinter) PrintError(format string, args ...any) {
	p.print(redCode, format+"\n", args...)
}

// Shutdown prints statistics.
func (p *TerminalPrinter) Shutdown(s *stats.Statistics) {
	if !p.cfg.OmitStatistics {
		p.PrintStatistics(s)
	}
}
