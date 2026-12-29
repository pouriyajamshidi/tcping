package cli

import (
	"errors"
	"fmt"
	"net"
	"net/netip"
	"net/url"
	"strconv"
	"strings"

	"github.com/pouriyajamshidi/tcping/v3/config"
)

// convertAndValidatePort validates and returns the TCP/UDP port
func convertAndValidatePort(port string) (uint16, error) {
	parsedPort, err := strconv.ParseUint(port, 10, 16)
	if err != nil {
		return 0, fmt.Errorf("invalid port number %q", port)
	}

	if parsedPort == 0 {
		return 0, errors.New("port should be in 1..65535 range")
	}

	return uint16(parsedPort), nil
}

// isBareIPv6 reports whether host is an IPv6 address without brackets, with or
// without a port after it.
func isBareIPv6(host string) bool {
	ip, _ := netip.ParseAddr(host)
	ipBeforePort, _ := netip.ParseAddr(host[:max(strings.LastIndex(host, ":"), 0)])
	return ip.Is6() || ipBeforePort.Is6()
}

// parseHostPortArgs handles both "host port" and "host:port" formats
func parseHostPortArgs(args []string) (host string, port string, err error) {
	if len(args) == 1 {
		// We have `host:port`
		if h, p, err := net.SplitHostPort(args[0]); err == nil {
			return h, p, nil
		}
		if isBareIPv6(args[0]) {
			return "", "", fmt.Errorf("no port found in %q, an IPv6 address needs brackets before a port, like \"[::1]:53\"", args[0])
		}
		return args[0], "", nil
	}

	// We were given `host port`, so the host should not carry a port too.
	if _, _, err := net.SplitHostPort(args[0]); err == nil {
		return "", "", fmt.Errorf("%q already has a port, give either host:port or host port", args[0])
	}

	// Brackets are only needed when the port follows the IPv6 address, but
	// they are harmless here.
	host = args[0]
	if strings.HasPrefix(host, "[") && strings.HasSuffix(host, "]") {
		host = host[1 : len(host)-1]
	}

	return host, args[1], nil
}

// probeTarget is what the user asked us to probe, extracted from the
// positional arguments.
type probeTarget struct {
	hostname string
	port     string
	protocol config.Protocol
	url      string // Full URL, HTTP(S) targets only.
}

// schemeProtocol reports the protocol implied by a URL scheme, in upper or
// lower case, and whether it is one we handle at all.
func schemeProtocol(scheme string) (config.Protocol, bool) {
	switch strings.ToLower(scheme) {
	case "http":
		return config.HTTP, true
	case "https":
		return config.HTTPS, true
	case "udp":
		return config.UDP, true
	case "tcp":
		return config.TCP, true
	default:
		return "", false
	}
}

func defaultPort(protocol config.Protocol) string {
	if protocol == config.HTTPS {
		return "443"
	}
	return "80"
}

// checkIPv6URL refuses a URL whose host is an IPv6 address without brackets, as
// url.Parse can take the last part of the address for a port. It also refuses
// a zone that starts with a plain %.
func checkIPv6URL(rawURL string) error {
	// The login, path and query can have colons too, so leave them out.
	scheme, host, _ := strings.Cut(rawURL, "://")
	if i := strings.IndexAny(host, "/?#"); i != -1 {
		host = host[:i]
	}
	host = host[strings.LastIndex(host, "@")+1:]

	if isBareIPv6(host) {
		return fmt.Errorf("invalid URL %q, an IPv6 address needs brackets, like \"%s://[::1]\" or \"%s://[::1]:53\"", rawURL, scheme, scheme)
	}

	if strings.HasPrefix(host, "[") && strings.Contains(host, "%") && !strings.Contains(host, "%25") {
		return fmt.Errorf("invalid URL %q, the %% before the zone is written %%25 in a URL, like \"%s://[fe80::1%%25eth0]\"", rawURL, scheme)
	}

	return nil
}

// parseTarget picks the protocol from the user input: an
// http:// or https:// prefix means an HTTP probe, a udp:// one means a UDP
// probe, and a tcp:// one or no prefix at all is the plain TCP probe tcping
// has always done. Any other prefix is refused. HTTP gets a default port (80
// or 443) but it can still be overridden by the URL's own port or a trailing
// port argument. TCP and UDP have no default port.
func parseTarget(args []string) (probeTarget, error) {
	if len(args) == 0 {
		return probeTarget{}, nil
	}

	if len(args) > 2 {
		return probeTarget{}, fmt.Errorf("unexpected argument %q, give only the host and the port", args[2])
	}

	scheme, _, isURL := strings.Cut(args[0], "://")
	if !isURL {
		host, port, err := parseHostPortArgs(args)
		if err != nil {
			return probeTarget{}, err
		}
		return probeTarget{hostname: host, port: port, protocol: config.TCP}, nil
	}

	protocol, supported := schemeProtocol(scheme)
	if !supported {
		return probeTarget{}, fmt.Errorf("%q is not supported, use tcp://, udp://, http:// or https://, or leave it out", scheme+"://")
	}

	if err := checkIPv6URL(args[0]); err != nil {
		return probeTarget{}, err
	}

	u, err := url.Parse(args[0])
	if err != nil || u.Hostname() == "" {
		return probeTarget{}, fmt.Errorf("invalid URL %q", args[0])
	}

	target := probeTarget{
		hostname: u.Hostname(),
		port:     u.Port(),
		protocol: protocol,
	}

	// A trailing port argument wins over the one embedded in the URL.
	if len(args) > 1 {
		target.port = args[1]
	}

	// TCP and UDP have no URL to request, just a host and a port to probe,
	// so there is nothing left to build here.
	if protocol == config.TCP || protocol == config.UDP {
		return target, nil
	}

	if target.port == "" {
		target.port = defaultPort(protocol)
	}

	// Rebuild the host so the Host header matches the port we will dial,
	// while still omitting the port when it is the scheme's default, as some
	// virtual hosts only match the bare name. IPv6 literals still need
	// brackets when the port is omitted.
	if target.port == defaultPort(protocol) {
		if strings.Contains(target.hostname, ":") {
			u.Host = "[" + target.hostname + "]"
		} else {
			u.Host = target.hostname
		}
	} else {
		u.Host = net.JoinHostPort(target.hostname, target.port)
	}

	target.url = u.String()

	return target, nil
}
