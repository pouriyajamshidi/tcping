package probe

import (
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptrace"
	"net/netip"
	"net/url"
	"sync/atomic"
	"time"

	"github.com/pouriyajamshidi/tcping/v3/internal/version"

	"github.com/pouriyajamshidi/tcping/v3/config"
	"github.com/pouriyajamshidi/tcping/v3/nic"
)

// HTTPing probes an HTTP(S) endpoint. It is a TCP probe with the rest of the
// request on top, so a probe only succeeds when the server answers with a
// status code below 400.
type HTTPing struct {
	networkInterface nic.NetworkInterface
	timeout          time.Duration
	port             uint16
	url              string         // full target URL, e.g. https://example.com/health
	skipTLSVerify    bool           // do not check the server certificate
	fullPage         bool           // read the whole body, so the probe times the download too
	proxy            *url.URL       // nil when the probe connects directly
	proxyAddr        netip.AddrPort // where the proxy is, zero without one
}

// NewHTTPing creates an HTTP(S) probe for the target in cfg.
func NewHTTPing(cfg config.Config) HTTPing {
	return HTTPing{
		networkInterface: cfg.NetworkInterface,
		timeout:          cfg.Timeout,
		port:             cfg.Port,
		url:              cfg.URL,
		skipTLSVerify:    cfg.SkipTLSVerify,
		fullPage:         cfg.FullPage,
		proxy:            cfg.Proxy,
		proxyAddr:        cfg.ProxyAddr,
	}
}

// transport dials connectTo instead of letting the HTTP client resolve the
// URL's hostname again, so the runner decides which address we probe and -r
// and --resolve-every-probe keep working. Through a proxy, connectTo is the
// proxy's address, and the proxy connects to the hostname on its own.
// Keep-alives are off so every probe opens a real connection, which is what
// we are timing.
func (h HTTPing) transport(d net.Dialer, connectTo netip.AddrPort) *http.Transport {
	return &http.Transport{
		Proxy:             http.ProxyURL(h.proxy),
		DisableKeepAlives: true,
		// Go only tries HTTP/2 on its own when the transport is left alone,
		// and ours is not, so ask for it. Otherwise we would always report
		// HTTP/1.1 even where the server speaks HTTP/2.
		ForceAttemptHTTP2: true,
		DialContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
			// Not DialTCP: it does not report ConnectStart and ConnectDone,
			// which is where the connect time in the output comes from.
			return d.DialContext(ctx, network, connectTo.String())
		},
		// No ServerName: Go takes it from the URL for the target, and from
		// the proxy URL for an https:// proxy. Setting one here would be
		// used for both, and check the proxy's certificate against the
		// target's hostname.
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: h.skipTLSVerify,
		},
		TLSHandshakeTimeout: h.timeout,
		// Go's own error for a proxy that turns down a CONNECT is only the
		// text of the status, which reads as if the target sent it.
		OnProxyConnectResponse: func(_ context.Context, _ *url.URL, _ *http.Request, resp *http.Response) error {
			if resp.StatusCode != http.StatusOK {
				return fmt.Errorf("the proxy answered %s", resp.Status)
			}
			return nil
		},
	}
}

// Ping sends one GET to the target URL, sourcing the connection from the
// configured network interface when there is one.
func (h HTTPing) Ping(ctx context.Context, ip netip.Addr) (Result, error) {
	// Through a proxy, the connection goes to the proxy, so -I has to pick a
	// source address that can reach the proxy rather than the target.
	connectTo := netip.AddrPortFrom(ip, h.port)
	if h.proxy != nil {
		connectTo = h.proxyAddr
	}

	source, err := sourceAddr(h.networkInterface, connectTo.Addr())
	if err != nil {
		return Result{}, err
	}

	d := net.Dialer{Timeout: h.timeout}
	if source.IsValid() {
		d.LocalAddr = net.TCPAddrFromAddrPort(source)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, h.url, nil)
	if err != nil {
		return Result{}, err
	}

	var result Result
	var connectStart, tlsStart, firstByte time.Time
	start := time.Now()

	// Whether we got as far as the proxy, with its TLS handshake done if it
	// is an https:// one. Atomic, as a dial can outlive a request that timed
	// out.
	var proxyReached atomic.Bool

	// Whether an HTTP proxy let us through to an https:// target. From then
	// on, we cannot tell which of the two hung up.
	var tunnelOpen atomic.Bool

	// These timings are what an HTTP probe can tell us that a plain TCP
	// connect cannot: where the time went.
	trace := &httptrace.ClientTrace{
		GotConn:      func(info httptrace.GotConnInfo) { result.LocalAddr = info.Conn.LocalAddr() },
		ConnectStart: func(string, string) { connectStart = time.Now() },
		ConnectDone: func(_, _ string, err error) {
			if err == nil {
				result.ConnectDuration = time.Since(connectStart)
				if h.proxy != nil && h.proxy.Scheme != "https" {
					proxyReached.Store(true)
				}
			}
		},
		TLSHandshakeStart: func() {
			tlsStart = time.Now()
			// The first handshake with an https:// proxy is the proxy's own.
			if proxyReached.Load() {
				tunnelOpen.Store(true)
			}
		},
		TLSHandshakeDone: func(_ tls.ConnectionState, err error) {
			if err == nil {
				result.TLSDuration = time.Since(tlsStart)
				proxyReached.Store(true)
			}
		},
		GotFirstResponseByte: func() {
			firstByte = time.Now()
			result.TimeToFirstByte = firstByte.Sub(start)
		},
	}
	req = req.WithContext(httptrace.WithClientTrace(req.Context(), trace))
	req.Header.Set("User-Agent", version.UserAgent)

	client := &http.Client{
		Timeout:   h.timeout,
		Transport: h.transport(d, connectTo),
		// A redirect is still an answer, and following it would dial a host
		// we never resolved, so report the 3xx as it is.
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	resp, err := client.Do(req)
	if err != nil {
		switch {
		case h.proxy == nil:
			return Result{}, err
		case !proxyReached.Load():
			return Result{}, proxyConnectError(err)
		case h.proxy.Scheme == "socks5" || h.proxy.Scheme == "socks5h":
			return Result{}, socks5Error(err)
		case !tunnelOpen.Load():
			return Result{}, proxyHangUpError(err)
		}
		return Result{}, err
	}
	// Without --full-page the body is left unread. On a big page the probe
	// would otherwise time the download, or run into the timeout, instead of
	// how long the server took to answer. Keep-alives are off, so there is
	// no connection to save by draining it.
	defer resp.Body.Close()

	result.StatusCode = resp.StatusCode
	result.Status = resp.Status
	result.Proto = resp.Proto

	if resp.TLS != nil {
		result.TLSVersion = tls.VersionName(resp.TLS.Version)
		result.TLSCipherSuite = tls.CipherSuiteName(resp.TLS.CipherSuite)

		if len(resp.TLS.PeerCertificates) > 0 {
			result.CertExpiry = resp.TLS.PeerCertificates[0].NotAfter
		}
	}

	// Only a proxy asks for a login with a 407, so this is not the target's
	// answer.
	if h.proxy != nil && resp.StatusCode == http.StatusProxyAuthRequired {
		return result, fmt.Errorf("the proxy answered %s", resp.Status)
	}

	// An HTTP error is a failed probe: the host answers but is not serving.
	// The result is still returned so callers can report which status it was.
	if resp.StatusCode >= http.StatusBadRequest {
		return result, fmt.Errorf("%s", resp.Status)
	}

	// The client timeout covers reading the body too, so a page that is too
	// slow to download fails the probe.
	if h.fullPage {
		size, err := io.Copy(io.Discard, resp.Body)
		if err != nil {
			// Not wrapped, so a timeout here keeps saying it was the
			// download that timed out rather than the request.
			return result, fmt.Errorf("page download failed: %s", failureReason(err))
		}

		result.BodyRead = true
		result.BodySize = size
		result.DownloadDuration = time.Since(firstByte)
	}

	return result, nil
}
