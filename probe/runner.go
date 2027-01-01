// Package probe runs the probe loop. It holds the TCP, HTTP and UDP probes
// and the Runner that repeats one of them, records what came back in the
// statistics and hands each result to a Printer.
package probe

import (
	"context"
	"crypto/x509"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"net/url"
	"os"
	"syscall"
	"time"

	"github.com/pouriyajamshidi/tcping/v3/config"
	"github.com/pouriyajamshidi/tcping/v3/nic"
	"github.com/pouriyajamshidi/tcping/v3/stats"
)

// sourceAddr picks the local address one probe to ip goes out from. It is
// zero without a network interface (-I), which lets the OS choose. With one,
// it is the interface's address in ip's address family. If the interface has
// no address of that family the probe fails here, so it does not dial out of
// some other interface. The port is left 0 for the OS to pick.
func sourceAddr(networkInterface nic.NetworkInterface, ip netip.Addr) (netip.AddrPort, error) {
	if !networkInterface.Use {
		return netip.AddrPort{}, nil
	}

	localIP := networkInterface.LocalIPFor(ip)
	if !localIP.IsValid() {
		return netip.AddrPort{}, fmt.Errorf("network interface has no source address to reach %s", ip)
	}

	return netip.AddrPortFrom(localIP, 0), nil
}

// Runner runs the probe loop: it probes on an interval, keeps the
// statistics up to date and hands each result to a printer.
type Runner struct {
	pinger     Pinger
	printer    Printer
	config     config.Config
	statistics *stats.Statistics

	// Asks for the statistics to be printed mid-run. Reading them here,
	// between probes, is what keeps them from being read while a probe is
	// busy updating them. Nil when nobody can make the request.
	summaryRequests <-chan struct{}
}

// NewRunner wires up a runner. summaryRequests may be nil; when it is not,
// the statistics are printed every time it yields a value (see
// summaryRequests in internal/app).
func NewRunner(pinger Pinger, printer Printer, cfg config.Config, statistics *stats.Statistics, summaryRequests <-chan struct{}) *Runner {
	pr := Runner{
		pinger:          pinger,
		printer:         printer,
		config:          cfg,
		statistics:      statistics,
		summaryRequests: summaryRequests,
	}

	return &pr
}

// Result is what a single probe learned. The fields a probe type does not
// fill in are left zero.
type Result struct {
	LocalAddr net.Addr

	// Filled in by HTTP probes only, left zero by the others. Shared with
	// Statistics so the result can be handed to the printers as one value.
	stats.HTTPInfo

	// Filled in by UDP probes only, left zero by the others.
	stats.UDPInfo
}

// Pinger is a single probe of one kind, TCP, UDP or HTTP.
type Pinger interface {
	Ping(ctx context.Context, ip netip.Addr) (Result, error)
}

// resolveHostname resolves the target's hostname again, recording how long
// it took and appending a HostnameChange when the address actually changed.
// It prints the error on failure, and reports whether the resolution
// succeeded. Printing how long it took is up to the caller.
func (p *Runner) resolveHostname(ctx context.Context) bool {
	s := p.statistics

	start := time.Now()
	newIP, err := p.config.Resolver.ResolveHostname(ctx, s.Hostname)
	duration := time.Since(start)

	// A lookup we cancelled ourselves, when the user hits Ctrl+C while it is
	// in flight, is not a failed lookup.
	if err != nil && ctx.Err() != nil {
		return false
	}

	if err != nil {
		s.FailedHostnameLookups++
		p.printer.PrintError("%s", err.Error())
		return false
	}

	s.IP = newIP
	s.NameResolutionDuration = duration

	if len(s.HostnameChanges) == 0 || s.HostnameChanges[len(s.HostnameChanges)-1].Addr != newIP {
		s.HostnameChanges = append(s.HostnameChanges, stats.HostnameChange{
			Addr:     newIP,
			When:     time.Now(),
			Duration: duration,
		})
	}

	return true
}

// Windows has its own numbers for these errors, and Go does not treat them as
// equal to syscall.ECONNREFUSED and the like. No other system uses numbers
// this high, so they are safe to check for everywhere.
const (
	windowsNetworkUnreachable = syscall.Errno(10051)
	windowsReset              = syscall.Errno(10054)
	windowsTimedOut           = syscall.Errno(10060)
	windowsRefused            = syscall.Errno(10061)
	windowsHostUnreachable    = syscall.Errno(10065)
)

// failureReason says in a few words why a probe failed. Go's errors repeat
// what the probe line already says, such as the URL and the addresses, so the
// common ones become one of the stats.Failure words, and anything else is
// unwrapped down to the part that is not already on the line.
func failureReason(err error) string {
	var invalidCert x509.CertificateInvalidError
	var wrongName x509.HostnameError
	var unknownAuthority x509.UnknownAuthorityError
	var netErr net.Error

	switch {
	case errors.As(err, &invalidCert) && invalidCert.Reason == x509.Expired:
		return stats.FailureCertificateExpired
	case errors.As(err, &wrongName):
		return stats.FailureCertificateWrongName
	case errors.As(err, &unknownAuthority):
		return stats.FailureCertificateUntrusted
	case errors.Is(err, syscall.ECONNREFUSED), errors.Is(err, windowsRefused):
		return stats.FailureRefused
	case errors.Is(err, syscall.ECONNRESET), errors.Is(err, windowsReset):
		return stats.FailureReset
	case errors.Is(err, syscall.ENETUNREACH), errors.Is(err, windowsNetworkUnreachable):
		return stats.FailureNetworkUnreachable
	case errors.Is(err, syscall.EHOSTUNREACH), errors.Is(err, windowsHostUnreachable):
		return stats.FailureHostUnreachable
	case errors.As(err, &netErr) && netErr.Timeout(), errors.Is(err, windowsTimedOut):
		return stats.FailureTimedOut
	}

	for {
		var urlErr *url.Error
		var opErr *net.OpError
		var syscallErr *os.SyscallError

		switch {
		case errors.As(err, &urlErr):
			err = urlErr.Err
		case errors.As(err, &opErr):
			err = opErr.Err
		case errors.As(err, &syscallErr):
			err = syscallErr.Err
		default:
			return err.Error()
		}
	}
}

// handleProbeFailure records a failed probe and why it failed. When it is the
// one that took the target from up to down, it fills in
// Statistics.EndedUptime so the printers can report the uptime that just
// ended along with the probe.
func (p *Runner) handleProbeFailure(pingTime time.Time, probeResult Result, err error) {
	s := p.statistics

	s.FailureReason = failureReason(err)

	// A 4xx or 5xx is a failed probe that still came with a response, so
	// keep it around for the printers. It is zero when nothing answered.
	s.HTTP = probeResult.HTTPInfo

	// A failed UDP probe still tells us whether we were refused or simply
	// never answered, which is the whole difference for UDP.
	s.UDP = probeResult.UDPInfo

	s.OngoingSuccessfulProbes = 0
	s.OngoingUnsuccessfulProbes++
	s.TotalUnsuccessfulProbes++
	s.LastUnsuccessfulProbe = pingTime

	// Mostly nil, as a failed probe rarely got as far as a connection. With
	// -I we still know which address it went out from, but not which port.
	s.LocalAddr = probeResult.LocalAddr
	if s.LocalAddr == nil && p.config.NetworkInterface.Use {
		// Through a proxy, the probes connect to the proxy rather than the
		// target.
		connectIP := s.IP
		if p.config.Proxy != nil {
			connectIP = p.config.ProxyAddr.Addr()
		}

		localIP := p.config.NetworkInterface.LocalIPFor(connectIP)
		if localIP.IsValid() {
			s.LocalAddr = &net.IPAddr{IP: localIP.AsSlice()}
		}
	}

	if s.LastProbeHadFailed {
		return
	}

	// UP -> DOWN
	s.LastProbeHadFailed = true
	s.StartOfDowntime = pingTime
	s.TotalOutages++

	// Nothing to report on the very first probe: the target was never up.
	if s.StartOfUptime.IsZero() {
		return
	}

	uptimeDuration := pingTime.Sub(s.StartOfUptime)
	s.EndedUptime = uptimeDuration
	s.TotalUptime += uptimeDuration

	stats.SetLongestDuration(
		s.StartOfUptime,
		uptimeDuration,
		&s.LongestUptime,
	)
}

// handleProbeSuccess records a successful probe. When it is the one that
// brought the target back up, it fills in Statistics.EndedDowntime so the
// printers can report the outage that just ended along with the probe.
func (p *Runner) handleProbeSuccess(pingTime time.Time, rtt time.Duration, probeResult Result) {
	s := p.statistics

	rttMs := stats.DurationToMilliseconds(rtt)

	s.LatestRTT = rttMs
	s.LocalAddr = probeResult.LocalAddr
	s.HTTP = probeResult.HTTPInfo
	s.UDP = probeResult.UDPInfo
	s.FailureReason = ""

	s.TotalSuccessfulProbes++
	s.OngoingSuccessfulProbes++
	s.OngoingUnsuccessfulProbes = 0
	s.LastSuccessfulProbe = pingTime

	s.RTTResults.Update(rttMs, s.TotalSuccessfulProbes)

	if s.LastProbeHadFailed {
		// DOWN -> UP
		s.LastProbeHadFailed = false

		downtimeDuration := pingTime.Sub(s.StartOfDowntime)

		s.TotalDowntime += downtimeDuration
		s.EndedDowntime = downtimeDuration

		stats.SetLongestDuration(
			s.StartOfDowntime,
			downtimeDuration,
			&s.LongestDowntime,
		)

		s.StartOfUptime = pingTime
	}

	if s.StartOfUptime.IsZero() {
		s.StartOfUptime = pingTime
	}
}

func (p *Runner) finalizeStatistics() {
	p.statistics.EndTime = time.Now()
	p.statistics.CloseOpenPeriod(p.statistics.EndTime)
}

// Run runs the probe loop until ctx is cancelled or the configured
// number of probes is reached.
func (p *Runner) Run(ctx context.Context) {
	ticker := time.NewTicker(p.config.IntervalBetweenProbes)
	defer ticker.Stop()

	p.statistics.StartTime = time.Now()
	p.printer.PrintStart(p.statistics)

	// Whichever way the loop ends, the statistics are closed off for the
	// final summary.
	defer p.finalizeStatistics()

	var probeCount uint

	// runProbe performs a single probe, prints its result, retries hostname
	// resolution if configured to, and reports whether the loop should stop
	// (ProbesBeforeQuit reached or ctx cancelled).
	runProbe := func() (done bool) {
		p.statistics.ResolvedThisProbe = false

		// Only the probe that ends an uptime or a downtime reports it, so
		// clear them here and let this probe set its own.
		p.statistics.EndedUptime = 0
		p.statistics.EndedDowntime = 0

		// Resolve the hostname fresh before this probe when requested,
		// so it always dials whatever the hostname currently points to
		// (e.g. DNS round-robin or a frequently-changing record) rather
		// than waiting for a failure streak to trigger a retry.
		if p.config.ResolveEveryProbe && !p.statistics.DestIsIP {
			// The probe reports how long this took.
			p.statistics.ResolvedThisProbe = p.resolveHostname(ctx)
			if ctx.Err() != nil {
				return true
			}
		}

		pingTime := time.Now()

		// Read the target IP fresh on every probe (not just once at
		// startup), so a hostname-retry-resolve that changes it - possibly
		// even to a different address family - actually takes effect on
		// the next probe.
		probeResult, err := p.pinger.Ping(ctx, p.statistics.IP)
		rtt := time.Since(pingTime)

		// A probe that only failed because we cancelled it ourselves, when
		// the user hits Ctrl+C while it is in flight, is not a failed probe.
		// Counting it would report a failure, a packet loss and a downtime
		// that never happened.
		if err != nil && ctx.Err() != nil {
			return true
		}

		if err != nil {
			p.handleProbeFailure(pingTime, probeResult, err)
			p.printer.PrintProbeFailure(p.statistics)
		} else {
			p.handleProbeSuccess(pingTime, rtt, probeResult)

			// The probe is still counted, we just do not report it.
			if !p.config.ShowFailuresOnly {
				p.printer.PrintProbeSuccess(p.statistics)
			}
		}

		if p.config.ProbesBeforeQuit > 0 {
			probeCount++

			if probeCount >= p.config.ProbesBeforeQuit {
				return true
			}
		}

		failures := p.statistics.OngoingUnsuccessfulProbes
		retryAfter := p.config.RetryResolveAfterNFailures
		if retryAfter > 0 && !p.config.ResolveEveryProbe && !p.statistics.DestIsIP &&
			failures > 0 && failures%retryAfter == 0 {
			p.statistics.RetriedHostnameLookups++

			p.printer.PrintRetryingToResolve(p.statistics.Hostname)

			if p.resolveHostname(ctx) {
				p.printer.PrintNameResolutionDuration(p.statistics)
			}
		}

		return ctx.Err() != nil
	}

	// Probe immediately instead of waiting for the ticker's first tick.
	if runProbe() {
		return
	}

	for {
		select {
		case <-ctx.Done():
			return

		case _, ok := <-p.summaryRequests:
			if !ok {
				// stdin is gone, so stop waiting on it. A nil channel
				// never fires again, unlike a closed one.
				p.summaryRequests = nil
				continue
			}

			// The run is still going, so the uptime or downtime it is in
			// the middle of has not been added to the totals yet.
			p.printer.PrintStatistics(p.statistics.SummaryNow())

		case <-ticker.C:
			if runProbe() {
				return
			}
		}
	}
}
