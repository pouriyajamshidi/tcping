package probe

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"net"
	"net/netip"
	"net/url"
	"os"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/pouriyajamshidi/tcping/v3/config"
	"github.com/pouriyajamshidi/tcping/v3/dns"
	"github.com/pouriyajamshidi/tcping/v3/nic"
	"github.com/pouriyajamshidi/tcping/v3/stats"
)

// fakePinger returns a scripted result for each call to Ping, driven by
// outcomeFn. Calls are counted, and every IP it was called with is
// recorded, so tests can assert how many probes ran and what they targeted.
type fakePinger struct {
	mu        sync.Mutex
	callCount int
	ipsCalled []netip.Addr
	outcomeFn func(call int) (Result, error)
}

func (f *fakePinger) Ping(_ context.Context, ip netip.Addr) (Result, error) {
	f.mu.Lock()
	call := f.callCount
	f.callCount++
	f.ipsCalled = append(f.ipsCalled, ip)
	f.mu.Unlock()

	return f.outcomeFn(call)
}

func (f *fakePinger) calls() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.callCount
}

func (f *fakePinger) ips() []netip.Addr {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]netip.Addr(nil), f.ipsCalled...)
}

// alwaysSucceeds is a convenience fakePinger that succeeds on every call.
func alwaysSucceeds() *fakePinger {
	return &fakePinger{outcomeFn: func(int) (Result, error) {
		return Result{LocalAddr: &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 12345}}, nil
	}}
}

// alwaysFails is a convenience fakePinger that fails on every call.
func alwaysFails() *fakePinger {
	return &fakePinger{outcomeFn: func(int) (Result, error) {
		return Result{}, errConnRefused
	}}
}

var errConnRefused = &net.OpError{Op: "dial", Err: &os.SyscallError{Syscall: "connect", Err: syscall.ECONNREFUSED}}

// fakePrinter implements printers.Printer and records how many times the
// methods tests care about were called, so tests can assert on the
// printer's involvement without depending on any concrete printer.
type fakePrinter struct {
	mu sync.Mutex

	startCalls          int
	nameResolutionCalls int
	successCalls        int
	failureCalls        int
	retryCalls          int
	errorCalls          int
	lastRetryTarget     string

	// The ended downtime seen on the success calls, which is where a
	// printer now learns of it.
	endedDowntimes []time.Duration
}

func (f *fakePrinter) PrintStart(*stats.Statistics) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.startCalls++
}

func (f *fakePrinter) PrintNameResolutionDuration(*stats.Statistics) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.nameResolutionCalls++
}

func (f *fakePrinter) PrintProbeSuccess(s *stats.Statistics) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.successCalls++

	if s.EndedDowntime != 0 {
		f.endedDowntimes = append(f.endedDowntimes, s.EndedDowntime)
	}
}

func (f *fakePrinter) PrintProbeFailure(*stats.Statistics) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.failureCalls++
}

func (f *fakePrinter) PrintStatistics(*stats.Statistics) {}

func (f *fakePrinter) PrintRetryingToResolve(hostname string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.retryCalls++
	f.lastRetryTarget = hostname
}

func (f *fakePrinter) PrintError(string, ...any) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.errorCalls++
}

func (f *fakePrinter) Shutdown(*stats.Statistics) {}

func (f *fakePrinter) snapshot() fakePrinter {
	f.mu.Lock()
	defer f.mu.Unlock()
	return fakePrinter{
		startCalls:          f.startCalls,
		nameResolutionCalls: f.nameResolutionCalls,
		successCalls:        f.successCalls,
		failureCalls:        f.failureCalls,
		retryCalls:          f.retryCalls,
		errorCalls:          f.errorCalls,
		endedDowntimes:      f.endedDowntimes,
	}
}

// newTestRunner builds a Runner wired up with the given pinger and a fresh
// fakePrinter/Statistics pair, ready for either the unit-level handle*
// tests or a full Run.
func newTestRunner(pinger Pinger, cfg config.Config) (*Runner, *fakePrinter) {
	printer := &fakePrinter{}
	p := &Runner{
		pinger:     pinger,
		printer:    printer,
		config:     cfg,
		statistics: &stats.Statistics{},
	}
	return p, printer
}

// newTestResolver builds a dns.Resolver for tests, failing the test if the
// DNS server is refused.
func newTestResolver(t *testing.T, dnsServer string, timeout time.Duration) *dns.Resolver {
	t.Helper()

	r, err := dns.NewResolver(dnsServer, timeout, false, false, nic.NetworkInterface{})
	if err != nil {
		t.Fatalf("dns.NewResolver(%q) error = %v", dnsServer, err)
	}

	return r
}

// --- handleProbeFailure -------------------------------------------------

func TestHandleProbeFailure_FirstFailureRecordsCounters(t *testing.T) {
	p, _ := newTestRunner(nil, config.Config{})
	now := time.Now()

	p.handleProbeFailure(now, Result{}, errConnRefused)

	s := p.statistics
	if s.TotalUnsuccessfulProbes != 1 || s.OngoingUnsuccessfulProbes != 1 {
		t.Fatalf("got TotalUnsuccessfulProbes=%d OngoingUnsuccessfulProbes=%d, want all 1",
			s.TotalUnsuccessfulProbes, s.OngoingUnsuccessfulProbes)
	}
	if !s.LastProbeHadFailed {
		t.Error("LastProbeHadFailed = false, want true")
	}
	if !s.StartOfDowntime.Equal(now) {
		t.Errorf("StartOfDowntime = %v, want %v", s.StartOfDowntime, now)
	}
	if !s.LastUnsuccessfulProbe.Equal(now) {
		t.Errorf("LastUnsuccessfulProbe = %v, want %v", s.LastUnsuccessfulProbe, now)
	}
}

func TestHandleProbeFailure_EndsOngoingUptimeStreak(t *testing.T) {
	p, _ := newTestRunner(nil, config.Config{})
	start := time.Now()
	p.statistics.StartOfUptime = start
	p.statistics.OngoingSuccessfulProbes = 5

	failAt := start.Add(100 * time.Millisecond)
	p.handleProbeFailure(failAt, Result{}, errConnRefused)

	s := p.statistics
	if s.OngoingSuccessfulProbes != 0 {
		t.Errorf("OngoingSuccessfulProbes = %d, want 0", s.OngoingSuccessfulProbes)
	}
	if s.TotalUptime != 100*time.Millisecond || s.EndedUptime != 100*time.Millisecond {
		t.Errorf("TotalUptime=%v EndedUptime=%v, want both 100ms", s.TotalUptime, s.EndedUptime)
	}
	if s.LongestUptime.Duration != 100*time.Millisecond || !s.LongestUptime.Start.Equal(start) {
		t.Errorf("LongestUptime = %+v, want Duration=100ms Start=%v", s.LongestUptime, start)
	}
}

// The very first probe ever has no prior uptime streak to report (the
// target's status before this point was simply unknown), so failing on it
// must not report a bogus "after 0s of uptime" (or worse, garbage) period.
func TestHandleProbeFailure_FirstEverFailureDoesNotPrintUptime(t *testing.T) {
	p, _ := newTestRunner(nil, config.Config{})

	p.handleProbeFailure(time.Now(), Result{}, errConnRefused)

	if p.statistics.EndedUptime != 0 {
		t.Errorf("EndedUptime = %v, want 0 (no uptime streak ever started)", p.statistics.EndedUptime)
	}
}

// Consecutive failures are the same, single downtime streak - the
// "after X of uptime" period should only ever be reported once, at the moment
// uptime ends, not repeated on every subsequent failed probe.
func TestHandleProbeFailure_ConsecutiveFailuresDoNotReprintUptime(t *testing.T) {
	p, _ := newTestRunner(nil, config.Config{})
	start := time.Now()
	p.statistics.StartOfUptime = start

	p.handleProbeFailure(start.Add(50*time.Millisecond), Result{}, errConnRefused)
	if p.statistics.EndedUptime == 0 {
		t.Error("EndedUptime = 0 on the failure that ended the uptime, want it filled in")
	}

	// Run returns these to zero before every probe, so the second failure
	// starts from a clean slate the way a real one does.
	p.statistics.EndedUptime = 0

	p.handleProbeFailure(start.Add(100*time.Millisecond), Result{}, errConnRefused)
	if p.statistics.EndedUptime != 0 {
		t.Errorf("EndedUptime = %v on a second consecutive failure, want 0", p.statistics.EndedUptime)
	}
}

func TestHandleProbeFailure_ConsecutiveFailuresDoNotDoubleCountDowntime(t *testing.T) {
	p, _ := newTestRunner(nil, config.Config{})
	first := time.Now()
	second := first.Add(50 * time.Millisecond)

	p.handleProbeFailure(first, Result{}, errConnRefused)
	p.handleProbeFailure(second, Result{}, errConnRefused)

	s := p.statistics
	if s.OngoingUnsuccessfulProbes != 2 {
		t.Errorf("OngoingUnsuccessfulProbes = %d, want 2", s.OngoingUnsuccessfulProbes)
	}
	// StartOfDowntime should stay pinned to the first failure in the streak.
	if !s.StartOfDowntime.Equal(first) {
		t.Errorf("StartOfDowntime = %v, want %v (unchanged after 2nd failure)", s.StartOfDowntime, first)
	}
}

func TestHandleProbeFailure_UsesConfiguredInterfaceAddress(t *testing.T) {
	sourceIP := net.IPv4(10, 0, 0, 5)
	cfg := config.Config{
		NetworkInterface: nic.NetworkInterface{
			Use:        true,
			SourceIPv4: sourceIP,
		},
	}
	p, _ := newTestRunner(nil, cfg)
	p.statistics.IP = netip.MustParseAddr("93.184.216.34") // an IPv4 target

	p.handleProbeFailure(time.Now(), Result{}, errConnRefused)

	// The port is not known, so it is left out rather than shown as 0.
	if got := p.statistics.SourceAddr(); got != "10.0.0.5" {
		t.Errorf("SourceAddr() = %q, want 10.0.0.5", got)
	}
}

func TestHandleProbeFailure_ForgetsTheLastSourceAddress(t *testing.T) {
	p, _ := newTestRunner(nil, config.Config{})
	p.handleProbeSuccess(time.Now(), time.Millisecond, Result{
		LocalAddr: &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 4321},
	})

	p.handleProbeFailure(time.Now(), Result{}, errConnRefused)

	if got := p.statistics.SourceAddr(); got != "" {
		t.Errorf("SourceAddr() = %q after a failed probe, want empty", got)
	}
}

// Each case is shaped like what Go really hands back for that failure, as
// seen against badssl.com, a machine without IPv6 and closed ports.
func TestFailureReason(t *testing.T) {
	dialErr := func(err error) error {
		return &net.OpError{Op: "dial", Net: "tcp", Err: &os.SyscallError{Syscall: "connect", Err: err}}
	}
	getErr := func(err error) error {
		return &url.Error{Op: "Get", URL: "https://example.com", Err: err}
	}

	tests := []struct {
		name string
		err  error
		want string
	}{
		{
			name: "expired certificate",
			err:  getErr(&tls.CertificateVerificationError{Err: x509.CertificateInvalidError{Reason: x509.Expired}}),
			want: "certificate expired",
		},
		{
			name: "certificate for another name",
			err:  getErr(&tls.CertificateVerificationError{Err: x509.HostnameError{Certificate: &x509.Certificate{}, Host: "example.com"}}),
			want: "certificate not valid for this name",
		},
		{
			name: "self-signed certificate",
			err:  getErr(&tls.CertificateVerificationError{Err: x509.UnknownAuthorityError{}}),
			want: "certificate not trusted",
		},
		{name: "refused", err: dialErr(syscall.ECONNREFUSED), want: "connection refused"},
		{name: "reset", err: getErr(&net.OpError{Op: "read", Err: &os.SyscallError{Syscall: "read", Err: syscall.ECONNRESET}}), want: "connection reset"},
		{name: "no route to the network", err: dialErr(syscall.ENETUNREACH), want: "network unreachable"},
		{name: "no route to the host", err: dialErr(syscall.EHOSTUNREACH), want: "host unreachable"},
		{name: "HTTP client timeout", err: getErr(context.DeadlineExceeded), want: "timed out"},
		{name: "anything else is unwrapped", err: dialErr(syscall.EINVAL), want: "invalid argument"},
		{
			name: "our own errors stay as they are",
			err:  errors.New("network interface has no source address to reach 192.0.2.1"),
			want: "network interface has no source address to reach 192.0.2.1",
		},
		{name: "an HTTP status", err: errors.New("404 Not Found"), want: "404 Not Found"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := failureReason(tt.err); got != tt.want {
				t.Errorf("failureReason() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestHandleProbeFailure_KeepsTheReasonUntilASuccess(t *testing.T) {
	p, _ := newTestRunner(nil, config.Config{})

	p.handleProbeFailure(time.Now(), Result{}, errConnRefused)
	if got := p.statistics.FailureReason; got != "connection refused" {
		t.Errorf("FailureReason = %q after a refused probe, want %q", got, "connection refused")
	}

	p.handleProbeSuccess(time.Now(), time.Millisecond, Result{})
	if got := p.statistics.FailureReason; got != "" {
		t.Errorf("FailureReason = %q after a successful probe, want empty", got)
	}
}

// --- handleProbeSuccess --------------------------------------------------

func TestHandleProbeSuccess_RecordsRTTAndCounters(t *testing.T) {
	p, _ := newTestRunner(nil, config.Config{})
	now := time.Now()
	localAddr := &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 4321}

	p.handleProbeSuccess(now, 15*time.Millisecond, Result{LocalAddr: localAddr})

	s := p.statistics
	if s.LatestRTT != 15 {
		t.Errorf("LatestRTT = %v, want 15", s.LatestRTT)
	}
	if s.TotalSuccessfulProbes == 0 {
		t.Error("TotalSuccessfulProbes = 0, want at least 1")
	}
	if s.RTTResults.Min != 15 || s.RTTResults.Max != 15 || s.RTTResults.Average != 15 {
		t.Errorf("RTTResults = %+v, want Min=Max=Average=15", s.RTTResults)
	}
	if s.LocalAddr != localAddr {
		t.Errorf("LocalAddr = %v, want %v", s.LocalAddr, localAddr)
	}
	if s.TotalSuccessfulProbes != 1 || s.OngoingSuccessfulProbes != 1 {
		t.Errorf("got TotalSuccessfulProbes=%d OngoingSuccessfulProbes=%d, want all 1",
			s.TotalSuccessfulProbes, s.OngoingSuccessfulProbes)
	}
	if !s.StartOfUptime.Equal(now) {
		t.Errorf("StartOfUptime = %v, want %v", s.StartOfUptime, now)
	}
}

func TestHandleProbeSuccess_EndsOngoingDowntimeStreak(t *testing.T) {
	p, _ := newTestRunner(nil, config.Config{})
	start := time.Now()
	p.statistics.LastProbeHadFailed = true
	p.statistics.StartOfDowntime = start
	p.statistics.OngoingUnsuccessfulProbes = 3

	upAt := start.Add(50 * time.Millisecond)
	p.handleProbeSuccess(upAt, time.Millisecond, Result{})

	s := p.statistics
	if s.LastProbeHadFailed {
		t.Error("LastProbeHadFailed = true, want false")
	}
	if s.TotalDowntime != 50*time.Millisecond || s.EndedDowntime != 50*time.Millisecond {
		t.Errorf("TotalDowntime=%v EndedDowntime=%v, want both 50ms", s.TotalDowntime, s.EndedDowntime)
	}
	if s.LongestDowntime.Duration != 50*time.Millisecond {
		t.Errorf("LongestDowntime.Duration = %v, want 50ms", s.LongestDowntime.Duration)
	}
	if !s.StartOfUptime.Equal(upAt) {
		t.Errorf("StartOfUptime = %v, want %v", s.StartOfUptime, upAt)
	}
}

func TestHandleProbeSuccess_OngoingUptimeDoesNotReprintDowntime(t *testing.T) {
	p, _ := newTestRunner(nil, config.Config{})
	start := time.Now()
	p.statistics.StartOfUptime = start

	p.handleProbeSuccess(start.Add(time.Millisecond), time.Millisecond, Result{})
	p.handleProbeSuccess(start.Add(2*time.Millisecond), time.Millisecond, Result{})

	if p.statistics.EndedDowntime != 0 {
		t.Errorf("EndedDowntime = %v, want 0 (never went down)", p.statistics.EndedDowntime)
	}

	if p.statistics.OngoingSuccessfulProbes != 2 {
		t.Errorf("OngoingSuccessfulProbes = %d, want 2", p.statistics.OngoingSuccessfulProbes)
	}
}

// --- finalizeStatistics ---------------------------------------------------

func TestFinalizeStatistics_WhileDownAccruesRemainingDowntime(t *testing.T) {
	p, _ := newTestRunner(nil, config.Config{})
	p.statistics.LastProbeHadFailed = true
	p.statistics.StartOfDowntime = time.Now().Add(-50 * time.Millisecond)

	p.finalizeStatistics()

	s := p.statistics
	if s.EndTime.IsZero() {
		t.Fatal("EndTime was not set")
	}
	if s.TotalDowntime < 50*time.Millisecond {
		t.Errorf("TotalDowntime = %v, want at least 50ms", s.TotalDowntime)
	}
	if s.LongestDowntime.Duration != s.TotalDowntime {
		t.Errorf("LongestDowntime.Duration = %v, want %v", s.LongestDowntime.Duration, s.TotalDowntime)
	}
}

func TestFinalizeStatistics_WhileUpAccruesRemainingUptime(t *testing.T) {
	p, _ := newTestRunner(nil, config.Config{})
	p.statistics.StartOfUptime = time.Now().Add(-50 * time.Millisecond)

	p.finalizeStatistics()

	s := p.statistics
	if s.TotalUptime < 50*time.Millisecond {
		t.Errorf("TotalUptime = %v, want at least 50ms", s.TotalUptime)
	}
	if s.LongestUptime.Duration != s.TotalUptime {
		t.Errorf("LongestUptime.Duration = %v, want %v", s.LongestUptime.Duration, s.TotalUptime)
	}
}

func TestFinalizeStatistics_NoProbesYetIsANoop(t *testing.T) {
	p, _ := newTestRunner(nil, config.Config{})
	p.statistics.StartTime = time.Now()

	p.finalizeStatistics()

	s := p.statistics
	if s.TotalUptime != 0 || s.TotalDowntime != 0 {
		t.Errorf("TotalUptime=%v TotalDowntime=%v, want both 0 when no probe ever ran", s.TotalUptime, s.TotalDowntime)
	}
	if s.EndTime.Before(s.StartTime) {
		t.Errorf("EndTime = %v, want it not to be before StartTime = %v", s.EndTime, s.StartTime)
	}
}

// --- Run -----------------------------------------------------------------

func TestRun_StopsAfterProbesBeforeQuit(t *testing.T) {
	pinger := alwaysSucceeds()
	cfg := config.Config{
		IntervalBetweenProbes: 5 * time.Millisecond,
		ProbesBeforeQuit:      3,
	}
	p, printer := newTestRunner(pinger, cfg)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	p.Run(ctx)

	if got := pinger.calls(); got != 3 {
		t.Errorf("Ping called %d times, want 3", got)
	}
	if p.statistics.TotalSuccessfulProbes != 3 {
		t.Errorf("TotalSuccessfulProbes = %d, want 3", p.statistics.TotalSuccessfulProbes)
	}

	snap := printer.snapshot()
	if snap.startCalls != 1 {
		t.Errorf("PrintStart called %d times, want 1", snap.startCalls)
	}
	if snap.nameResolutionCalls != 0 {
		t.Errorf("PrintNameResolutionDuration called %d times, want 0 (no retry-resolve happened)", snap.nameResolutionCalls)
	}
	if snap.successCalls != 3 {
		t.Errorf("PrintProbeSuccess called %d times, want 3", snap.successCalls)
	}
}

// PrintNameResolutionDuration is only about retry-resolve (PrintStart and the
// probes report the other lookups), so a successful retry must print it and
// update Statistics.NameResolutionDuration.
func TestRun_PrintsNameResolutionDurationOnSuccessfulRetryResolve(t *testing.T) {
	pinger := alwaysFails()
	cfg := config.Config{
		IntervalBetweenProbes:      5 * time.Millisecond,
		ProbesBeforeQuit:           2,
		RetryResolveAfterNFailures: 1,
		// A literal IP resolves without touching the network.
		Resolver: newTestResolver(t, "", time.Second),
	}
	p, printer := newTestRunner(pinger, cfg)
	p.statistics.Hostname = "127.0.0.1"

	p.Run(context.Background())

	if got := printer.snapshot().nameResolutionCalls; got != 1 {
		t.Errorf("PrintNameResolutionDuration called %d times, want 1", got)
	}
	if p.statistics.NameResolutionDuration < 0 {
		t.Errorf("NameResolutionDuration = %v, want >= 0", p.statistics.NameResolutionDuration)
	}
}

// A failed retry-resolve has no successful resolution to report a duration
// for - PrintError already covers it.
func TestRun_DoesNotPrintNameResolutionDurationOnFailedRetryResolve(t *testing.T) {
	// A UDP socket that reads and discards every packet without ever
	// replying, so a lookup against it reliably times out instead of
	// racily depending on real network/DNS behavior.
	blackhole, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.ParseIP("127.0.0.1")})
	if err != nil {
		t.Fatalf("failed to start UDP listener: %v", err)
	}
	defer blackhole.Close()
	go func() {
		buf := make([]byte, 512)
		for {
			if _, _, err := blackhole.ReadFrom(buf); err != nil {
				return
			}
		}
	}()

	pinger := alwaysFails()
	cfg := config.Config{
		IntervalBetweenProbes:      5 * time.Millisecond,
		ProbesBeforeQuit:           2,
		RetryResolveAfterNFailures: 1,
		Resolver:                   newTestResolver(t, blackhole.LocalAddr().String(), 200*time.Millisecond),
	}
	p, printer := newTestRunner(pinger, cfg)
	p.statistics.Hostname = "example.com"

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	p.Run(ctx)

	snap := printer.snapshot()
	if snap.nameResolutionCalls != 0 {
		t.Errorf("PrintNameResolutionDuration called %d times, want 0 (retry-resolve failed)", snap.nameResolutionCalls)
	}
	if snap.errorCalls != 1 {
		t.Errorf("PrintError called %d times, want 1", snap.errorCalls)
	}
	if p.statistics.FailedHostnameLookups != 1 {
		t.Errorf("FailedHostnameLookups = %d, want 1", p.statistics.FailedHostnameLookups)
	}
}

// A failed lookup before a probe is counted, so it can reach the outputs
// and not only the terminal. The probe still runs against the old address.
func TestRun_ResolveEveryProbe_CountsFailedLookups(t *testing.T) {
	// A UDP socket that reads and discards every packet without ever
	// replying, so every lookup against it times out.
	blackhole, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.ParseIP("127.0.0.1")})
	if err != nil {
		t.Fatalf("failed to start UDP listener: %v", err)
	}
	defer blackhole.Close()
	go func() {
		buf := make([]byte, 512)
		for {
			if _, _, err := blackhole.ReadFrom(buf); err != nil {
				return
			}
		}
	}()

	pinger := alwaysSucceeds()
	cfg := config.Config{
		IntervalBetweenProbes: 5 * time.Millisecond,
		ProbesBeforeQuit:      2,
		ResolveEveryProbe:     true,
		Resolver:              newTestResolver(t, blackhole.LocalAddr().String(), 200*time.Millisecond),
	}
	p, printer := newTestRunner(pinger, cfg)
	p.statistics.Hostname = "example.com"

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	p.Run(ctx)

	if p.statistics.FailedHostnameLookups != 2 {
		t.Errorf("FailedHostnameLookups = %d, want 2 (one per probe)", p.statistics.FailedHostnameLookups)
	}
	if got := pinger.calls(); got != 2 {
		t.Errorf("Ping called %d times, want 2 (a failed lookup does not skip the probe)", got)
	}
	if got := printer.snapshot().errorCalls; got != 2 {
		t.Errorf("PrintError called %d times, want 2", got)
	}
}

func TestRun_StopsOnContextCancellation(t *testing.T) {
	pinger := alwaysSucceeds()
	cfg := config.Config{
		IntervalBetweenProbes: 5 * time.Millisecond,
		// ProbesBeforeQuit left at 0: run until ctx is done.
	}
	p, _ := newTestRunner(pinger, cfg)

	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Millisecond)
	defer cancel()

	done := make(chan struct{})
	go func() {
		p.Run(ctx)
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Run() did not return after its context was cancelled")
	}

	if pinger.calls() == 0 {
		t.Error("Ping was never called before the context expired")
	}
	if !p.statistics.EndTime.After(p.statistics.StartTime) {
		t.Error("finalizeStatistics does not appear to have run: EndTime is not after StartTime")
	}
}

func TestRun_TracksDowntimeThenRecovery(t *testing.T) {
	pinger := &fakePinger{outcomeFn: func(call int) (Result, error) {
		if call < 2 {
			return Result{}, errConnRefused
		}
		return Result{}, nil
	}}
	cfg := config.Config{
		IntervalBetweenProbes: 5 * time.Millisecond,
		ProbesBeforeQuit:      3,
	}
	p, printer := newTestRunner(pinger, cfg)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	p.Run(ctx)

	s := p.statistics
	if s.TotalUnsuccessfulProbes != 2 || s.TotalSuccessfulProbes != 1 {
		t.Errorf("TotalUnsuccessfulProbes=%d TotalSuccessfulProbes=%d, want 2 and 1", s.TotalUnsuccessfulProbes, s.TotalSuccessfulProbes)
	}
	if s.LastProbeHadFailed {
		t.Error("LastProbeHadFailed = true, want false after recovering")
	}
	if s.TotalDowntime <= 0 {
		t.Error("TotalDowntime should be greater than 0 after two failed probes")
	}

	snap := printer.snapshot()
	if snap.failureCalls != 2 {
		t.Errorf("PrintProbeFailure called %d times, want 2", snap.failureCalls)
	}
	// The probe that recovered is the one that carries the outage's length.
	if len(snap.endedDowntimes) != 1 {
		t.Errorf("%d probes carried an ended downtime, want 1", len(snap.endedDowntimes))
	}
}

func TestRun_RetriesHostnameResolutionAfterNFailures(t *testing.T) {
	pinger := alwaysFails()
	cfg := config.Config{
		IntervalBetweenProbes:      5 * time.Millisecond,
		ProbesBeforeQuit:           3,
		RetryResolveAfterNFailures: 2,
		// A literal IP resolves without touching the network.
		Resolver: newTestResolver(t, "", time.Second),
	}
	p, printer := newTestRunner(pinger, cfg)
	p.statistics.Hostname = "127.0.0.1"

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	p.Run(ctx)

	if p.statistics.RetriedHostnameLookups != 1 {
		t.Errorf("RetriedHostnameLookups = %d, want 1", p.statistics.RetriedHostnameLookups)
	}
	if p.statistics.ResolvedThisProbe {
		t.Error("ResolvedThisProbe = true, want false (failure-triggered retry, not ResolveEveryProbe)")
	}

	snap := printer.snapshot()
	if snap.retryCalls != 1 {
		t.Errorf("PrintRetryingToResolve called %d times, want 1", snap.retryCalls)
	}
	if snap.errorCalls != 0 {
		t.Errorf("PrintError called %d times, want 0 (resolving a literal IP should not fail)", snap.errorCalls)
	}
	if printer.lastRetryTarget != "127.0.0.1" {
		t.Errorf("PrintRetryingToResolve hostname = %q, want %q", printer.lastRetryTarget, "127.0.0.1")
	}
}

// --- ResolveEveryProbe ------------------------------------------------

func TestRun_ResolveEveryProbe_ResolvesBeforeEachProbe(t *testing.T) {
	pinger := alwaysSucceeds()
	cfg := config.Config{
		IntervalBetweenProbes: 5 * time.Millisecond,
		ProbesBeforeQuit:      3,
		ResolveEveryProbe:     true,
		// A literal IP resolves without touching the network.
		Resolver: newTestResolver(t, "", time.Second),
	}
	p, printer := newTestRunner(pinger, cfg)
	p.statistics.Hostname = "127.0.0.1"

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	p.Run(ctx)

	if p.statistics.RetriedHostnameLookups != 0 {
		t.Errorf("RetriedHostnameLookups = %d, want 0 (a lookup before every probe is not a retry)", p.statistics.RetriedHostnameLookups)
	}
	if !p.statistics.ResolvedThisProbe {
		t.Error("ResolvedThisProbe = false, want true (so the printers report the lookup time with the probe)")
	}

	snap := printer.snapshot()
	if snap.nameResolutionCalls != 0 {
		t.Errorf("PrintNameResolutionDuration called %d times, want 0 (the probe reports the lookup time)", snap.nameResolutionCalls)
	}
	if snap.retryCalls != 0 {
		t.Errorf("PrintRetryingToResolve called %d times, want 0 (this isn't a failure-triggered retry)", snap.retryCalls)
	}
}

// Resolving a literal IP target is a meaningless no-op, so it must be
// skipped entirely rather than printing a stream of "resolved in 0.000 ms".
func TestRun_ResolveEveryProbe_SkippedForLiteralIPTarget(t *testing.T) {
	pinger := alwaysSucceeds()
	cfg := config.Config{
		IntervalBetweenProbes: 5 * time.Millisecond,
		ProbesBeforeQuit:      2,
		ResolveEveryProbe:     true,
		Resolver:              newTestResolver(t, "", time.Second),
	}
	p, printer := newTestRunner(pinger, cfg)
	p.statistics.DestIsIP = true

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	p.Run(ctx)

	if p.statistics.RetriedHostnameLookups != 0 {
		t.Errorf("RetriedHostnameLookups = %d, want 0 (target is a literal IP)", p.statistics.RetriedHostnameLookups)
	}
	if got := printer.snapshot().nameResolutionCalls; got != 0 {
		t.Errorf("PrintNameResolutionDuration called %d times, want 0", got)
	}
}

// ResolveEveryProbe supersedes the failure-threshold retry entirely - it
// must not also trigger the RetryResolveAfterNFailures path.
func TestRun_ResolveEveryProbe_TakesPrecedenceOverRetryResolve(t *testing.T) {
	pinger := alwaysFails()
	cfg := config.Config{
		IntervalBetweenProbes:      5 * time.Millisecond,
		ProbesBeforeQuit:           2,
		ResolveEveryProbe:          true,
		RetryResolveAfterNFailures: 1,
		Resolver:                   newTestResolver(t, "", time.Second),
	}
	p, printer := newTestRunner(pinger, cfg)
	p.statistics.Hostname = "127.0.0.1"

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	p.Run(ctx)

	if p.statistics.RetriedHostnameLookups != 0 {
		t.Errorf("RetriedHostnameLookups = %d, want 0 (the -r retry must not run)", p.statistics.RetriedHostnameLookups)
	}
	if got := printer.snapshot().retryCalls; got != 0 {
		t.Errorf("PrintRetryingToResolve called %d times, want 0 (ResolveEveryProbe takes precedence)", got)
	}
}

// A literal IP target has no hostname to look up again, however many probes
// fail.
func TestRun_RetryResolve_SkippedForLiteralIPTarget(t *testing.T) {
	pinger := alwaysFails()
	cfg := config.Config{
		IntervalBetweenProbes:      5 * time.Millisecond,
		ProbesBeforeQuit:           3,
		RetryResolveAfterNFailures: 1,
		Resolver:                   newTestResolver(t, "", time.Second),
	}
	p, printer := newTestRunner(pinger, cfg)
	p.statistics.Hostname = "127.0.0.1"
	p.statistics.DestIsIP = true

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	p.Run(ctx)

	if p.statistics.RetriedHostnameLookups != 0 {
		t.Errorf("RetriedHostnameLookups = %d, want 0 (target is a literal IP)", p.statistics.RetriedHostnameLookups)
	}
	if got := printer.snapshot().retryCalls; got != 0 {
		t.Errorf("PrintRetryingToResolve called %d times, want 0 (target is a literal IP)", got)
	}
}

// A retry-resolve that changes the target IP (including to a different
// address family) must actually change what gets dialed on the next probe,
// not just what gets displayed - otherwise every probe after the first
// keeps hitting the original, possibly now-stale, address forever.
func TestRun_RetryResolveChangesTheActualDialTarget(t *testing.T) {
	pinger := alwaysFails()
	cfg := config.Config{
		IntervalBetweenProbes:      5 * time.Millisecond,
		ProbesBeforeQuit:           3,
		RetryResolveAfterNFailures: 1,
		// Literal IPs resolve without touching the network.
		Resolver: newTestResolver(t, "", time.Second),
	}
	p, _ := newTestRunner(pinger, cfg)
	p.statistics.IP = netip.MustParseAddr("192.0.2.1")
	p.statistics.Hostname = "192.0.2.2" // what retry-resolve will "resolve" to

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	p.Run(ctx)

	ips := pinger.ips()
	if len(ips) != 3 {
		t.Fatalf("Ping was called %d times, want 3", len(ips))
	}

	want := netip.MustParseAddr("192.0.2.1")
	if ips[0] != want {
		t.Errorf("ips[0] = %v, want %v (the original target, before any retry)", ips[0], want)
	}

	want = netip.MustParseAddr("192.0.2.2")
	for i, ip := range ips[1:] {
		if ip != want {
			t.Errorf("ips[%d] = %v, want %v (the retry-resolved target)", i+1, ip, want)
		}
	}
}

// --- Run: immediate first probe ----------------------------------------

func TestRun_ProbesImmediatelyWithoutWaitingForFirstTick(t *testing.T) {
	pinger := alwaysSucceeds()
	cfg := config.Config{
		// Much longer than the context timeout below, so a
		// probe can only have happened via the initial, un-ticked call.
		IntervalBetweenProbes: 500 * time.Millisecond,
	}
	p, _ := newTestRunner(pinger, cfg)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	p.Run(ctx)

	if got := pinger.calls(); got != 1 {
		t.Errorf("Ping called %d times, want exactly 1 (the immediate, pre-tick probe)", got)
	}
}

// The immediate initial probe reuses the exact same runProbe body as every
// ticked probe, so it counts toward ProbesBeforeQuit like any other: a
// threshold of 1 now runs exactly one probe.
func TestRun_ProbesBeforeQuitOfOneRunsOneProbe(t *testing.T) {
	pinger := alwaysSucceeds()
	cfg := config.Config{
		IntervalBetweenProbes: 5 * time.Millisecond,
		ProbesBeforeQuit:      1,
	}
	p, _ := newTestRunner(pinger, cfg)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	p.Run(ctx)

	if got := pinger.calls(); got != 1 {
		t.Errorf("Ping called %d times, want exactly 1", got)
	}
}

// --- cancelled probes ---------------------------------------------------

// TestRun_CancelledProbeIsNotAFailure covers hitting Ctrl+C while a probe
// is in flight. The probe returns an error because we cancelled it, but it
// must not be counted as a failure, or the run reports packet loss and a
// downtime that never happened.
func TestRun_CancelledProbeIsNotAFailure(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())

	pinger := &fakePinger{outcomeFn: func(call int) (Result, error) {
		if call == 0 {
			return Result{LocalAddr: &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)}}, nil
		}

		// The second probe is the one the user interrupts.
		cancel()
		return Result{}, ctx.Err()
	}}

	p, printer := newTestRunner(pinger, config.Config{
		IntervalBetweenProbes: time.Millisecond,
	})

	p.Run(ctx)

	s := p.statistics

	if s.TotalUnsuccessfulProbes != 0 {
		t.Errorf("TotalUnsuccessfulProbes = %d, want 0: a cancelled probe is not a failure", s.TotalUnsuccessfulProbes)
	}

	if s.TotalSuccessfulProbes != 1 {
		t.Errorf("TotalSuccessfulProbes = %d, want 1", s.TotalSuccessfulProbes)
	}

	if got := s.PacketLoss(); got != 0 {
		t.Errorf("PacketLoss() = %v, want 0", got)
	}

	if s.LongestDowntime.Duration != 0 {
		t.Errorf("LongestDowntime = %v, want 0: no downtime ever happened", s.LongestDowntime.Duration)
	}

	if got := printer.snapshot().failureCalls; got != 0 {
		t.Errorf("PrintProbeFailure was called %d times, want 0", got)
	}
}

// TestRun_CancelledLookupIsNotAFailure covers hitting Ctrl+C while a hostname
// lookup is in flight. The run must stop right away instead of waiting for
// the DNS server, and the lookup must not be reported as a failed one.
func TestRun_CancelledLookupIsNotAFailure(t *testing.T) {
	tests := []struct {
		name string
		cfg  config.Config
	}{
		{"-r", config.Config{RetryResolveAfterNFailures: 1}},
		{"--resolve-every-probe", config.Config{ResolveEveryProbe: true}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()

			// A DNS server that never replies. The user interrupts as soon as
			// the lookup reaches it.
			blackhole, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.ParseIP("127.0.0.1")})
			if err != nil {
				t.Fatalf("failed to start UDP listener: %v", err)
			}
			defer blackhole.Close()
			go func() {
				buf := make([]byte, 512)
				for {
					if _, _, err := blackhole.ReadFrom(buf); err != nil {
						return
					}
					cancel()
				}
			}()

			// No DNS timeout, so only the cancellation can end the lookup.
			tt.cfg.Resolver = newTestResolver(t, blackhole.LocalAddr().String(), 0)
			tt.cfg.IntervalBetweenProbes = time.Millisecond
			p, printer := newTestRunner(alwaysFails(), tt.cfg)
			p.statistics.Hostname = "example.com"

			done := make(chan struct{})
			go func() {
				p.Run(ctx)
				close(done)
			}()

			select {
			case <-done:
			case <-time.After(2 * time.Second):
				t.Fatal("Run() did not return after its context was cancelled during a lookup")
			}

			if got := p.statistics.FailedHostnameLookups; got != 0 {
				t.Errorf("FailedHostnameLookups = %d, want 0: a cancelled lookup is not a failure", got)
			}
			if got := printer.snapshot().errorCalls; got != 0 {
				t.Errorf("PrintError called %d times, want 0", got)
			}
		})
	}
}

// TestRun_RealFailureStillCounts makes sure the cancellation check above
// only skips probes we cancelled, not genuine failures.
func TestRun_RealFailureStillCounts(t *testing.T) {
	ctx := t.Context()

	p, printer := newTestRunner(alwaysFails(), config.Config{
		IntervalBetweenProbes: time.Millisecond,
		ProbesBeforeQuit:      2,
	})

	p.Run(ctx)

	s := p.statistics

	if s.TotalUnsuccessfulProbes != 2 {
		t.Errorf("TotalUnsuccessfulProbes = %d, want 2", s.TotalUnsuccessfulProbes)
	}

	if got := printer.snapshot().failureCalls; got != 2 {
		t.Errorf("PrintProbeFailure was called %d times, want 2", got)
	}
}

// -failures-only hides successful probes from the printer, but the
// probe itself must still be counted, otherwise the summary would be wrong.
func TestRun_ShowFailuresOnlyHidesSuccessesButStillCountsThem(t *testing.T) {
	pinger := alwaysSucceeds()
	cfg := config.Config{
		IntervalBetweenProbes: 5 * time.Millisecond,
		ProbesBeforeQuit:      3,
		ShowFailuresOnly:      true,
	}
	p, printer := newTestRunner(pinger, cfg)

	p.Run(context.Background())

	if got := printer.snapshot().successCalls; got != 0 {
		t.Errorf("PrintProbeSuccess called %d times, want 0", got)
	}
	if p.statistics.TotalSuccessfulProbes != 3 {
		t.Errorf("TotalSuccessfulProbes = %d, want 3", p.statistics.TotalSuccessfulProbes)
	}
}

// Failures are the whole point of -failures-only, so they keep printing.
func TestRun_ShowFailuresOnlyStillPrintsFailures(t *testing.T) {
	pinger := alwaysFails()
	cfg := config.Config{
		IntervalBetweenProbes: 5 * time.Millisecond,
		ProbesBeforeQuit:      2,
		ShowFailuresOnly:      true,
	}
	p, printer := newTestRunner(pinger, cfg)

	p.Run(context.Background())

	if got := printer.snapshot().failureCalls; got != 2 {
		t.Errorf("PrintProbeFailure called %d times, want 2", got)
	}
}

// resolveHostname must record how long the lookup took, both on Statistics
// and on the HostnameChange entry it appends when the address changes.
func TestResolveHostname_RecordsDuration(t *testing.T) {
	cfg := config.Config{
		// A literal IP resolves without touching the network.
		Resolver: newTestResolver(t, "", time.Second),
	}
	p, _ := newTestRunner(nil, cfg)
	p.statistics.Hostname = "127.0.0.1"

	if !p.resolveHostname(context.Background()) {
		t.Fatal("resolveHostname() = false, want true")
	}

	s := p.statistics
	if s.NameResolutionDuration < 0 {
		t.Errorf("NameResolutionDuration = %v, want >= 0", s.NameResolutionDuration)
	}
	if len(s.HostnameChanges) != 1 {
		t.Fatalf("len(HostnameChanges) = %d, want 1", len(s.HostnameChanges))
	}
	if s.HostnameChanges[0].Duration != s.NameResolutionDuration {
		t.Errorf("HostnameChanges[0].Duration = %v, want %v (same resolution)",
			s.HostnameChanges[0].Duration, s.NameResolutionDuration)
	}
}

// A resolution that does not change the address must still update
// NameResolutionDuration, without appending a redundant HostnameChange.
func TestResolveHostname_SameAddressUpdatesDurationOnly(t *testing.T) {
	cfg := config.Config{
		Resolver: newTestResolver(t, "", time.Second),
	}
	p, _ := newTestRunner(nil, cfg)
	p.statistics.Hostname = "127.0.0.1"
	p.statistics.HostnameChanges = []stats.HostnameChange{
		{Addr: netip.MustParseAddr("127.0.0.1")},
	}

	if !p.resolveHostname(context.Background()) {
		t.Fatal("resolveHostname() = false, want true")
	}

	s := p.statistics
	if len(s.HostnameChanges) != 1 {
		t.Errorf("len(HostnameChanges) = %d, want 1 (no new entry for an unchanged address)", len(s.HostnameChanges))
	}
	if s.NameResolutionDuration < 0 {
		t.Errorf("NameResolutionDuration = %v, want >= 0", s.NameResolutionDuration)
	}
}
