package probe

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"net/url"
	"os"
	"slices"
	"sync"
	"syscall"
	"testing"
	"testing/synctest"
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

	// The statistics as they were on each success and failure call, in
	// order.
	probes []stats.Statistics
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
	f.probes = append(f.probes, *s)
}

func (f *fakePrinter) PrintProbeFailure(s *stats.Statistics) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.failureCalls++
	f.probes = append(f.probes, *s)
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
		probes:              f.probes,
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

// With -I we know which address a failed probe went out from. Through a
// proxy, that is the one that reaches the proxy.
func TestHandleProbeFailure_UsesConfiguredInterfaceAddress(t *testing.T) {
	tests := []struct {
		name string
		ip   netip.Addr
		cfg  config.Config
	}{
		{"direct", netip.MustParseAddr("93.184.216.34"), config.Config{}},
		{"through a proxy", netip.Addr{}, config.Config{
			Proxy:     &url.URL{Scheme: "http", Host: "proxy.example.com:3128"},
			ProxyAddr: netip.MustParseAddrPort("192.0.2.1:3128"),
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.cfg.NetworkInterface = nic.NetworkInterface{
				Use:        true,
				SourceIPv4: netip.MustParseAddr("10.0.0.5"),
			}
			p, _ := newTestRunner(nil, tt.cfg)
			p.statistics.IP = tt.ip

			p.handleProbeFailure(time.Now(), Result{}, errConnRefused)

			// The port is not known, so it is left out rather than shown as 0.
			if got := p.statistics.SourceAddr(); got != "10.0.0.5" {
				t.Errorf("SourceAddr() = %q, want 10.0.0.5", got)
			}
		})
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
		{name: "refused on Windows", err: dialErr(syscall.Errno(10061)), want: "connection refused"},
		{name: "reset on Windows", err: getErr(&net.OpError{Op: "read", Err: &os.SyscallError{Syscall: "wsarecv", Err: syscall.Errno(10054)}}), want: "connection reset"},
		{name: "no route to the network on Windows", err: dialErr(syscall.Errno(10051)), want: "network unreachable"},
		{name: "no route to the host on Windows", err: dialErr(syscall.Errno(10065)), want: "host unreachable"},
		{name: "Windows gave up connecting", err: dialErr(syscall.Errno(10060)), want: "timed out"},
		{name: "anything else is unwrapped", err: dialErr(syscall.EINVAL), want: "invalid argument"},
		{
			name: "our own errors stay as they are",
			err:  errors.New("network interface has no source address to reach 192.0.2.1"),
			want: "network interface has no source address to reach 192.0.2.1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := failureReason(tt.err); got != tt.want {
				t.Errorf("failureReason() = %q, want %q", got, tt.want)
			}
		})
	}
}

// --- finalizeStatistics ---------------------------------------------------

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

// The probe made right at the start counts like any other, so -c 1 is one
// probe, not two.
func TestRun_StopsAfterProbesBeforeQuit(t *testing.T) {
	for _, count := range []uint{1, 3} {
		t.Run(fmt.Sprintf("-c %d", count), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				pinger := alwaysSucceeds()
				p, printer := newTestRunner(pinger, config.Config{
					IntervalBetweenProbes: time.Second,
					ProbesBeforeQuit:      count,
				})

				p.Run(t.Context())

				if got := pinger.calls(); got != int(count) {
					t.Errorf("Ping called %d times, want %d", got, count)
				}

				snap := printer.snapshot()
				if snap.startCalls != 1 {
					t.Errorf("PrintStart called %d times, want 1", snap.startCalls)
				}
				if snap.successCalls != int(count) {
					t.Errorf("PrintProbeSuccess called %d times, want %d", snap.successCalls, count)
				}
			})
		})
	}
}

// The first probe goes out right away and the rest on the interval, so a run
// cancelled after 2.5 seconds has probed at 0, 1 and 2 seconds.
func TestRun_ProbesOnTheIntervalUntilCancelled(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		pinger := alwaysSucceeds()
		p, _ := newTestRunner(pinger, config.Config{IntervalBetweenProbes: time.Second})

		ctx, cancel := context.WithTimeout(t.Context(), 2500*time.Millisecond)
		defer cancel()
		p.Run(ctx)

		if got := pinger.calls(); got != 3 {
			t.Errorf("Ping called %d times, want 3", got)
		}
		if got := p.statistics.EndTime.Sub(p.statistics.StartTime); got != 2500*time.Millisecond {
			t.Errorf("the run lasted %v, want it to stop when cancelled after 2.5s", got)
		}
	})
}

// The app closes the channel when stdin ends, which is right away when tcping
// runs without a terminal. The run must go on without spinning on it: a
// spinning loop keeps the fake clock still, so this test would never end.
func TestRun_GoesOnWhenStdinEnds(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		pinger := alwaysSucceeds()
		p, _ := newTestRunner(pinger, config.Config{
			IntervalBetweenProbes: time.Second,
			ProbesBeforeQuit:      3,
		})

		requests := make(chan struct{})
		close(requests)
		p.summaryRequests = requests

		p.Run(t.Context())

		if got := pinger.calls(); got != 3 {
			t.Errorf("Ping called %d times, want 3", got)
		}
	})
}

func TestRun_RecordsHowLongProbesTook(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		pinger := &fakePinger{outcomeFn: func(call int) (Result, error) {
			rtts := []time.Duration{20 * time.Millisecond, 10 * time.Millisecond, 60 * time.Millisecond}
			time.Sleep(rtts[call])
			return Result{}, nil
		}}
		p, _ := newTestRunner(pinger, config.Config{
			IntervalBetweenProbes: time.Second,
			ProbesBeforeQuit:      3,
		})

		p.Run(t.Context())

		s := p.statistics
		if s.LatestRTT != 60 {
			t.Errorf("LatestRTT = %v, want 60", s.LatestRTT)
		}
		if s.RTTResults.Min != 10 || s.RTTResults.Max != 60 || s.RTTResults.Average != 30 {
			t.Errorf("RTTResults = %+v, want Min=10 Max=60 Average=30", s.RTTResults)
		}
	})
}

// A probe goes out every second and takes half a second. The uptime or
// downtime that just ended is reported once, by the probe that ended it, and
// never by the first probe, as nothing is known from before it.
func TestRun_TracksUptimeAndDowntime(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		succeeds := []bool{false, true, true, false, false, true}
		pinger := &fakePinger{outcomeFn: func(call int) (Result, error) {
			time.Sleep(500 * time.Millisecond)

			if !succeeds[call] {
				return Result{}, errConnRefused
			}
			return Result{LocalAddr: &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 12345}}, nil
		}}
		p, printer := newTestRunner(pinger, config.Config{
			IntervalBetweenProbes: time.Second,
			ProbesBeforeQuit:      6,
		})

		p.Run(t.Context())

		type report struct {
			successes, failures        uint // In a row.
			endedUptime, endedDowntime time.Duration
			failureReason, sourceAddr  string
		}

		want := []report{
			{failures: 1, failureReason: "connection refused"},
			{successes: 1, endedDowntime: time.Second, sourceAddr: "127.0.0.1:12345"},
			{successes: 2, sourceAddr: "127.0.0.1:12345"},
			{failures: 1, endedUptime: 2 * time.Second, failureReason: "connection refused"},
			{failures: 2, failureReason: "connection refused"},
			{successes: 1, endedDowntime: 2 * time.Second, sourceAddr: "127.0.0.1:12345"},
		}

		var got []report
		for _, s := range printer.snapshot().probes {
			got = append(got, report{
				successes:     s.OngoingSuccessfulProbes,
				failures:      s.OngoingUnsuccessfulProbes,
				endedUptime:   s.EndedUptime,
				endedDowntime: s.EndedDowntime,
				failureReason: s.FailureReason,
				sourceAddr:    s.SourceAddr(),
			})
		}
		if !slices.Equal(got, want) {
			t.Errorf("the probes reported\n%+v\nwant\n%+v", got, want)
		}

		s := p.statistics
		if s.TotalSuccessfulProbes != 3 || s.TotalUnsuccessfulProbes != 3 || s.TotalOutages != 2 {
			t.Errorf("TotalSuccessfulProbes=%d TotalUnsuccessfulProbes=%d TotalOutages=%d, want 3, 3 and 2",
				s.TotalSuccessfulProbes, s.TotalUnsuccessfulProbes, s.TotalOutages)
		}

		// The last probe brought the target back up, and the half a second it
		// took is uptime too.
		if s.TotalUptime != 2500*time.Millisecond || s.TotalDowntime != 3*time.Second {
			t.Errorf("TotalUptime=%v TotalDowntime=%v, want 2.5s and 3s", s.TotalUptime, s.TotalDowntime)
		}

		if s.LongestUptime.Duration != 2*time.Second || !s.LongestUptime.Start.Equal(s.StartTime.Add(time.Second)) {
			t.Errorf("LongestUptime = %+v, want 2s from the second probe on", s.LongestUptime)
		}
		if s.LongestDowntime.Duration != 2*time.Second || !s.LongestDowntime.Start.Equal(s.StartTime.Add(3*time.Second)) {
			t.Errorf("LongestDowntime = %+v, want 2s from the fourth probe on", s.LongestDowntime)
		}

		if !s.LastSuccessfulProbe.Equal(s.StartTime.Add(5 * time.Second)) {
			t.Errorf("LastSuccessfulProbe = %v, want the start of the last probe", s.LastSuccessfulProbe)
		}
		if !s.LastUnsuccessfulProbe.Equal(s.StartTime.Add(4 * time.Second)) {
			t.Errorf("LastUnsuccessfulProbe = %v, want the start of the fifth probe", s.LastUnsuccessfulProbe)
		}
	})
}

// A target that is still down when the run ends was down until the end.
func TestRun_CountsTheDowntimeItEndsIn(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p, _ := newTestRunner(alwaysFails(), config.Config{IntervalBetweenProbes: time.Second})

		ctx, cancel := context.WithTimeout(t.Context(), 2500*time.Millisecond)
		defer cancel()
		p.Run(ctx)

		s := p.statistics
		if s.TotalDowntime != 2500*time.Millisecond || s.LongestDowntime.Duration != 2500*time.Millisecond {
			t.Errorf("TotalDowntime=%v LongestDowntime=%v, want both 2.5s", s.TotalDowntime, s.LongestDowntime.Duration)
		}
		if s.TotalUptime != 0 {
			t.Errorf("TotalUptime = %v, want 0", s.TotalUptime)
		}
	})
}

// --- hostname lookups ---------------------------------------------------

// Every probe has to go to the address the last lookup gave, not only show
// it. Otherwise the probes keep hitting the old address forever.
func TestRun_LooksTheHostnameUpAgain(t *testing.T) {
	before := netip.MustParseAddr("192.0.2.1")
	after := netip.MustParseAddr("192.0.2.2")

	tests := []struct {
		name        string
		cfg         config.Config
		targetIsIP  bool
		wantIPs     []netip.Addr
		wantRetries int
		wantChanges int // The address the run started with is the first.
	}{
		{
			name:        "-r 1",
			cfg:         config.Config{RetryResolveAfterNFailures: 1},
			wantIPs:     []netip.Addr{before, after, after},
			wantRetries: 2,
			wantChanges: 2,
		},
		{
			name:        "-r 2",
			cfg:         config.Config{RetryResolveAfterNFailures: 2},
			wantIPs:     []netip.Addr{before, before, after, after},
			wantRetries: 1,
			wantChanges: 2,
		},
		{
			name:        "--resolve-every-probe leaves nothing to retry",
			cfg:         config.Config{ResolveEveryProbe: true, RetryResolveAfterNFailures: 1},
			wantIPs:     []netip.Addr{after, after, after},
			wantChanges: 2,
		},
		{
			name:        "-r with an IP target",
			cfg:         config.Config{RetryResolveAfterNFailures: 1},
			targetIsIP:  true,
			wantIPs:     []netip.Addr{before, before, before},
			wantChanges: 1,
		},
		{
			name:        "--resolve-every-probe with an IP target",
			cfg:         config.Config{ResolveEveryProbe: true},
			targetIsIP:  true,
			wantIPs:     []netip.Addr{before, before, before},
			wantChanges: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				tt.cfg.IntervalBetweenProbes = time.Second
				tt.cfg.ProbesBeforeQuit = uint(len(tt.wantIPs))
				tt.cfg.Resolver = newTestResolver(t, "", time.Second)

				pinger := alwaysFails()
				p, printer := newTestRunner(pinger, tt.cfg)
				s := p.statistics
				s.DestIsIP = tt.targetIsIP
				s.IP = before
				s.HostnameChanges = []stats.HostnameChange{{Addr: before}}
				// An IP resolves to itself without touching the network.
				s.Hostname = after.String()

				p.Run(t.Context())

				if got := pinger.ips(); !slices.Equal(got, tt.wantIPs) {
					t.Errorf("probed %v, want %v", got, tt.wantIPs)
				}
				if len(s.HostnameChanges) != tt.wantChanges {
					t.Errorf("HostnameChanges = %+v, want %d of them", s.HostnameChanges, tt.wantChanges)
				}

				snap := printer.snapshot()
				if s.RetriedHostnameLookups != uint(tt.wantRetries) || snap.retryCalls != tt.wantRetries {
					t.Errorf("RetriedHostnameLookups = %d and PrintRetryingToResolve called %d times, want both %d",
						s.RetriedHostnameLookups, snap.retryCalls, tt.wantRetries)
				}
				if tt.wantRetries > 0 && printer.lastRetryTarget != s.Hostname {
					t.Errorf("PrintRetryingToResolve hostname = %q, want %q", printer.lastRetryTarget, s.Hostname)
				}
				if snap.errorCalls != 0 {
					t.Errorf("PrintError called %d times, want 0", snap.errorCalls)
				}

				// How long a lookup took is reported on its own after a retry,
				// and with the probe under --resolve-every-probe.
				if snap.nameResolutionCalls != tt.wantRetries {
					t.Errorf("PrintNameResolutionDuration called %d times, want %d", snap.nameResolutionCalls, tt.wantRetries)
				}
				wantWithProbe := tt.cfg.ResolveEveryProbe && !tt.targetIsIP
				for i, probe := range snap.probes {
					if probe.ResolvedThisProbe != wantWithProbe {
						t.Errorf("probe %d: ResolvedThisProbe = %v, want %v", i+1, probe.ResolvedThisProbe, wantWithProbe)
					}
				}
			})
		})
	}
}

// A failed lookup is counted, so it can reach the outputs and not only the
// terminal. There is no lookup time to report, and the next probe still runs.
func TestRun_CountsFailedLookups(t *testing.T) {
	tests := []struct {
		name       string
		cfg        config.Config
		wantFailed int
	}{
		{"-r", config.Config{RetryResolveAfterNFailures: 1}, 1},
		{"--resolve-every-probe", config.Config{ResolveEveryProbe: true}, 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			tt.cfg.IntervalBetweenProbes = 5 * time.Millisecond
			tt.cfg.ProbesBeforeQuit = 2
			tt.cfg.Resolver = newTestResolver(t, udpBlackhole(t, nil).String(), 100*time.Millisecond)

			pinger := alwaysFails()
			p, printer := newTestRunner(pinger, tt.cfg)
			p.statistics.Hostname = "example.com"

			p.Run(t.Context())

			if got := pinger.calls(); got != 2 {
				t.Errorf("Ping called %d times, want 2 (a failed lookup does not skip the probe)", got)
			}
			if got := p.statistics.FailedHostnameLookups; got != uint(tt.wantFailed) {
				t.Errorf("FailedHostnameLookups = %d, want %d", got, tt.wantFailed)
			}

			snap := printer.snapshot()
			if snap.errorCalls != tt.wantFailed {
				t.Errorf("PrintError called %d times, want %d", snap.errorCalls, tt.wantFailed)
			}
			if snap.nameResolutionCalls != 0 {
				t.Errorf("PrintNameResolutionDuration called %d times, want 0", snap.nameResolutionCalls)
			}
			for i, probe := range snap.probes {
				if probe.ResolvedThisProbe {
					t.Errorf("probe %d: ResolvedThisProbe = true, want false", i+1)
				}
			}
		})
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
		name       string
		cfg        config.Config
		pinger     func() *fakePinger
		wantProbes int
	}{
		{"-r", config.Config{RetryResolveAfterNFailures: 1}, alwaysFails, 1},
		{"--resolve-every-probe", config.Config{ResolveEveryProbe: true}, alwaysSucceeds, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()

			// Wait past one ticker interval before cancelling so ticker.C is
			// already ready when the lookup returns, ensuring Run does not
			// start another probe after a cancelled lookup.
			var cancelOnce sync.Once
			cancelAfterTick := func() {
				cancelOnce.Do(func() {
					time.Sleep(5 * time.Millisecond)
					cancel()
				})
			}

			// No DNS timeout, so only the cancellation can end the lookup.
			tt.cfg.Resolver = newTestResolver(t, udpBlackhole(t, cancelAfterTick).String(), 0)
			tt.cfg.IntervalBetweenProbes = time.Millisecond
			pinger := tt.pinger()
			p, printer := newTestRunner(pinger, tt.cfg)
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
			if got := pinger.calls(); got != tt.wantProbes {
				t.Errorf("Ping called %d times, want %d: a cancelled lookup must not start another probe", got, tt.wantProbes)
			}
		})
	}
}

// --failures-only hides successful probes from the printer, but the probe
// itself must still be counted, otherwise the summary would be wrong.
func TestRun_ShowFailuresOnlyHidesSuccessesButStillCountsThem(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		pinger := &fakePinger{outcomeFn: func(call int) (Result, error) {
			if call == 1 {
				return Result{}, errConnRefused
			}
			return Result{}, nil
		}}
		p, printer := newTestRunner(pinger, config.Config{
			IntervalBetweenProbes: time.Second,
			ProbesBeforeQuit:      3,
			ShowFailuresOnly:      true,
		})

		p.Run(t.Context())

		snap := printer.snapshot()
		if snap.successCalls != 0 || snap.failureCalls != 1 {
			t.Errorf("PrintProbeSuccess called %d times and PrintProbeFailure %d times, want 0 and 1",
				snap.successCalls, snap.failureCalls)
		}
		if p.statistics.TotalSuccessfulProbes != 2 {
			t.Errorf("TotalSuccessfulProbes = %d, want 2", p.statistics.TotalSuccessfulProbes)
		}
	})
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
	if len(s.HostnameChanges) != 1 {
		t.Fatalf("len(HostnameChanges) = %d, want 1", len(s.HostnameChanges))
	}
	if s.HostnameChanges[0].Duration != s.NameResolutionDuration {
		t.Errorf("HostnameChanges[0].Duration = %v, want %v (same resolution)",
			s.HostnameChanges[0].Duration, s.NameResolutionDuration)
	}
}
