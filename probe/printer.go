package probe

import "github.com/pouriyajamshidi/tcping/v3/stats"

// Printer defines a set of methods that any printer implementation must provide.
// Printers are responsible for outputting information, but should not modify data or perform calculations.
type Printer interface {
	// PrintStart prints the first message to indicate the target's address and port.
	// This message is printed only once, at the very beginning.
	PrintStart(s *stats.Statistics)

	// PrintNameResolutionDuration should report how long the hostname
	// lookup that just finished took. It is only called after a lookup made
	// by -r. The lookup made at startup is reported by PrintStart, and the
	// ones made by --resolve-every-probe are reported with their probe.
	PrintNameResolutionDuration(s *stats.Statistics)

	// PrintProbeSuccess should print a message after each successful probe.
	// When the probe ended an outage, Statistics.EndedDowntime says how
	// long it lasted, and reporting that is part of reporting the probe.
	// So is the time the hostname lookup took, when
	// Statistics.ResolvedThisProbe says there was one for this probe.
	PrintProbeSuccess(s *stats.Statistics)

	// PrintProbeFailure should print a message after each failed probe.
	// When the probe ended a run of successes, Statistics.EndedUptime says
	// how long they lasted, and reporting that is part of reporting the
	// probe. So is the time the hostname lookup took, the same as in
	// PrintProbeSuccess.
	PrintProbeFailure(s *stats.Statistics)

	// PrintStatistics should print all the statistics.
	// This is called on exit and when a user hits the "Enter" key.
	PrintStatistics(s *stats.Statistics)

	// PrintRetryingToResolve should print a message with the hostname
	// it is trying to resolve an IP for.
	// This is only called when the -r flag is provided.
	PrintRetryingToResolve(hostname string)

	// PrintError should report an error message. It takes a print verb and then the arguments.
	PrintError(format string, args ...any)

	// Shutdown prints statistics and releases any resources the printer
	// holds (e.g. closing files). Statistics must already be finalized
	// (see Runner.finalizeStatistics) by the time this is called. It does
	// not exit the program - callers decide that for themselves.
	Shutdown(s *stats.Statistics)
}
