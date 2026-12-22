// Package config holds the settings a tcping run uses. It is types only:
// the command line that fills them in lives in internal/cli.
package config

import (
	"net/netip"
	"net/url"
	"time"

	"github.com/pouriyajamshidi/tcping/v3/dns"
	"github.com/pouriyajamshidi/tcping/v3/nic"
)

// Config holds all user provided settings
type Config struct {
	URL                        string // Full target URL. HTTP(S) targets only, empty otherwise.
	Hostname                   string
	IP                         netip.Addr // Zero when Proxy is set, as the proxy looks the hostname up.
	Port                       uint16
	Protocol                   Protocol
	RetryResolveAfterNFailures uint // Resolve the hostname again each time this many probes fail in a row. 0 means never.
	ProbesBeforeQuit           uint
	Timeout                    time.Duration
	IntervalBetweenProbes      time.Duration
	NetworkInterface           nic.NetworkInterface
	TargetIsIP                 bool           // Flag indicating whether the destination is an IP address (not a hostname).
	NameResolutionDuration     time.Duration  // How long the initial hostname resolution took. Meaningless (and unset) when TargetIsIP.
	ResolveEveryProbe          bool           // Resolve the hostname before every probe, superseding RetryResolveAfterNFailures.
	ShowFailuresOnly           bool           // Only print probe failures.
	SkipTLSVerify              bool           // Do not check the certificate of an https:// target or proxy.
	FullPage                   bool           // Read the whole response body, so the probe times the full download. HTTP(S) targets only.
	Proxy                      *url.URL       // Proxy the TCP and HTTP(S) probes go through. Nil when they connect directly.
	ProxyAddr                  netip.AddrPort // Where the proxy is, looked up once at startup. Zero when Proxy is nil.
	UDPServer                  bool           // Listen on the given address and echo datagrams back instead of probing.
	JSONServer                 bool           // Listen on the given address and print the JSON events posted to it instead of probing.
	Resolver                   *dns.Resolver
}

// Protocol is the protocol a probe speaks, picked from the target the user
// gave us.
type Protocol string

// The protocols tcping can probe with.
const (
	TCP   Protocol = "TCP"
	UDP   Protocol = "UDP"
	HTTP  Protocol = "HTTP"
	HTTPS Protocol = "HTTPS"
)
