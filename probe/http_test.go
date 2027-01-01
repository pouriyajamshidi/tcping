package probe

import (
	"context"
	"crypto/tls"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/pouriyajamshidi/tcping/v3/config"
	"github.com/pouriyajamshidi/tcping/v3/nic"
)

// httpingFor builds an HTTPing aimed at srv, the way config would for the
// URL the server is listening on.
func httpingFor(t *testing.T, srv *httptest.Server, path string) (HTTPing, netip.Addr) {
	t.Helper()

	u, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatalf("could not parse the test server URL %q: %v", srv.URL, err)
	}

	addrPort, err := netip.ParseAddrPort(u.Host)
	if err != nil {
		t.Fatalf("could not parse the test server address %q: %v", u.Host, err)
	}

	return HTTPing{
		timeout:       5 * time.Second,
		port:          addrPort.Port(),
		url:           srv.URL + path,
		skipTLSVerify: true,
	}, addrPort.Addr()
}

func TestNewHTTPing_UsesConfig(t *testing.T) {
	cfg := config.Config{
		Hostname:      "example.com",
		URL:           "https://example.com/health",
		Port:          8443,
		Timeout:       3 * time.Second,
		SkipTLSVerify: true,
		FullPage:      true,
		Proxy:         &url.URL{Scheme: "http", Host: "proxy.example.com:3128"},
		ProxyAddr:     netip.MustParseAddrPort("192.0.2.1:3128"),
		NetworkInterface: nic.NetworkInterface{
			Use: true,
		},
	}

	h := NewHTTPing(cfg)

	if h.url != cfg.URL || h.port != cfg.Port ||
		h.timeout != cfg.Timeout || !h.skipTLSVerify || !h.fullPage || !h.networkInterface.Use ||
		h.proxy != cfg.Proxy || h.proxyAddr != cfg.ProxyAddr {
		t.Errorf("NewHTTPing(%+v) did not carry the config over: %+v", cfg, h)
	}
}

func TestHTTPing_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("hello"))
	}))
	t.Cleanup(srv.Close)

	h, ip := httpingFor(t, srv, "/")

	result, err := h.Ping(context.Background(), ip)
	if err != nil {
		t.Fatalf("Ping() error = %v, want no error", err)
	}

	if result.StatusCode != http.StatusOK {
		t.Errorf("StatusCode = %d, want %d", result.StatusCode, http.StatusOK)
	}

	if result.Status != "200 OK" {
		t.Errorf("Status = %q, want %q", result.Status, "200 OK")
	}

	if result.Proto != "HTTP/1.1" {
		t.Errorf("Proto = %q, want %q", result.Proto, "HTTP/1.1")
	}

	if result.LocalAddr == nil {
		t.Error("LocalAddr is nil, want the address the probe was sourced from")
	}

	if result.ConnectDuration == 0 || result.TimeToFirstByte == 0 {
		t.Errorf("ConnectDuration = %v and TimeToFirstByte = %v, want both to be measured",
			result.ConnectDuration, result.TimeToFirstByte)
	}

	if result.TLSVersion != "" {
		t.Errorf("TLSVersion = %q for a plain HTTP probe, want an empty string", result.TLSVersion)
	}
}

// A probe times how long the server took to answer, not how long the page
// takes to download, so a slow body must not hold it up.
func TestHTTPing_DoesNotWaitForTheBody(t *testing.T) {
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("start of a big page"))
		w.(http.Flusher).Flush()

		// The rest of the body only comes once the test is over.
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))
	t.Cleanup(srv.Close)
	t.Cleanup(func() { close(release) })

	h, ip := httpingFor(t, srv, "/")
	h.timeout = 2 * time.Second

	start := time.Now()
	_, err := h.Ping(context.Background(), ip)
	elapsed := time.Since(start)

	if err != nil {
		t.Fatalf("Ping() error = %v, want no error", err)
	}
	if elapsed > time.Second {
		t.Errorf("Ping() took %v, want it to return once the headers are in", elapsed)
	}
}

// With --full-page the probe reads the whole body, so a slow body is part of
// the time, and the download is timed and counted on its own.
func TestHTTPing_FullPageWaitsForTheBody(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("start of a big page, "))
		w.(http.Flusher).Flush()

		time.Sleep(100 * time.Millisecond)
		_, _ = w.Write([]byte("and the rest of it"))
	}))
	t.Cleanup(srv.Close)

	h, ip := httpingFor(t, srv, "/")
	h.fullPage = true

	start := time.Now()
	result, err := h.Ping(context.Background(), ip)
	elapsed := time.Since(start)

	if err != nil {
		t.Fatalf("Ping() error = %v, want no error", err)
	}
	if elapsed < 100*time.Millisecond {
		t.Errorf("Ping() took %v, want it to wait for the whole body", elapsed)
	}
	if !result.BodyRead {
		t.Error("BodyRead = false, want true")
	}
	if want := int64(len("start of a big page, and the rest of it")); result.BodySize != want {
		t.Errorf("BodySize = %d, want %d", result.BodySize, want)
	}
	// The server starts its 100ms wait a moment before the client sees the
	// first byte, so only the two together are sure to cover it.
	if result.DownloadDuration <= 0 || result.TimeToFirstByte+result.DownloadDuration < 100*time.Millisecond {
		t.Errorf("TimeToFirstByte = %v and DownloadDuration = %v, want them to cover the 100ms the body took",
			result.TimeToFirstByte, result.DownloadDuration)
	}
}

// A page that does not finish within the timeout is a failed probe, and
// says nothing about a download that never ended.
func TestHTTPing_FullPageTimesOut(t *testing.T) {
	t.Parallel()

	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("start of a big page"))
		w.(http.Flusher).Flush()

		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))
	t.Cleanup(srv.Close)
	t.Cleanup(func() { close(release) })

	h, ip := httpingFor(t, srv, "/")
	h.fullPage = true
	h.timeout = 300 * time.Millisecond

	result, err := h.Ping(context.Background(), ip)
	if err == nil {
		t.Fatal("Ping() error = nil, want the timeout to fail the probe")
	}
	if result.StatusCode != http.StatusOK {
		t.Errorf("StatusCode = %d, want %d even though the body never finished", result.StatusCode, http.StatusOK)
	}
	if result.BodyRead || result.BodySize != 0 || result.DownloadDuration != 0 {
		t.Errorf("BodyRead = %v, BodySize = %d, DownloadDuration = %v, want them all zero",
			result.BodyRead, result.BodySize, result.DownloadDuration)
	}
}

// TestHTTPing_ErrorStatusFails covers the rule that a reachable host serving
// 4xx or 5xx is a failed probe, while its response is still handed back so
// the printers can say which status it was.
func TestHTTPing_ErrorStatusFails(t *testing.T) {
	tests := []struct {
		status int
		want   string
	}{
		{http.StatusNotFound, "404 Not Found"},
		{http.StatusServiceUnavailable, "503 Service Unavailable"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tt.status)
			}))
			t.Cleanup(srv.Close)

			h, ip := httpingFor(t, srv, "/")

			result, err := h.Ping(context.Background(), ip)

			if err == nil || err.Error() != tt.want {
				t.Errorf("Ping() error = %v, want %q", err, tt.want)
			}

			if result.StatusCode != tt.status {
				t.Errorf("StatusCode = %d, want %d even when the probe fails", result.StatusCode, tt.status)
			}
		})
	}
}

// TestHTTPing_DoesNotFollowRedirects makes sure a redirect is reported as it
// is. Following it would dial a host the runner never resolved.
func TestHTTPing_DoesNotFollowRedirects(t *testing.T) {
	var hits int

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if r.URL.Path == "/" {
			http.Redirect(w, r, "/moved", http.StatusMovedPermanently)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)

	h, ip := httpingFor(t, srv, "/")

	result, err := h.Ping(context.Background(), ip)
	if err != nil {
		t.Fatalf("Ping() error = %v, want no error", err)
	}

	if result.StatusCode != http.StatusMovedPermanently {
		t.Errorf("StatusCode = %d, want %d", result.StatusCode, http.StatusMovedPermanently)
	}

	if hits != 1 {
		t.Errorf("the server was hit %d times, want 1: the redirect must not be followed", hits)
	}
}

// TestHTTPing_TLS checks that an HTTPS probe reports the TLS details, and
// that the handshake is timed separately from the TCP connect.
func TestHTTPing_TLS(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	t.Cleanup(srv.Close)

	h, ip := httpingFor(t, srv, "/")

	result, err := h.Ping(context.Background(), ip)
	if err != nil {
		t.Fatalf("Ping() error = %v, want no error", err)
	}

	if result.TLSVersion == "" || result.TLSCipherSuite == "" {
		t.Errorf("TLSVersion = %q and TLSCipherSuite = %q, want both to be set",
			result.TLSVersion, result.TLSCipherSuite)
	}

	if result.CertExpiry.IsZero() {
		t.Error("CertExpiry is zero, want the leaf certificate's expiry")
	}

	if result.TLSDuration == 0 {
		t.Error("TLSDuration is zero, want the handshake to be timed")
	}
}

// TestHTTPing_SkipTLSVerify covers the --insecure flag: the test server's
// certificate is self-signed, so the probe only gets through with it on.
func TestHTTPing_SkipTLSVerify(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	t.Cleanup(srv.Close)

	h, ip := httpingFor(t, srv, "/")
	h.skipTLSVerify = false

	if _, err := h.Ping(context.Background(), ip); err == nil {
		t.Error("Ping() with certificate checking on succeeded, want a verification error")
	}

	h.skipTLSVerify = true

	if _, err := h.Ping(context.Background(), ip); err != nil {
		t.Errorf("Ping() with --insecure error = %v, want no error", err)
	}
}

// TestHTTPing_DialsTheGivenIP is the whole point of the custom transport:
// the address comes from the runner, not from resolving the URL's hostname.
// The URL below points at a name that cannot resolve, so the probe can only
// work if the given IP is what gets dialed.
func TestHTTPing_DialsTheGivenIP(t *testing.T) {
	var gotHost string

	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		gotHost = r.Host
	}))
	t.Cleanup(srv.Close)

	_, ip := httpingFor(t, srv, "/")

	u, _ := url.Parse(srv.URL)
	addrPort, _ := netip.ParseAddrPort(u.Host)

	h := HTTPing{
		timeout: 5 * time.Second,
		port:    addrPort.Port(),
		url:     "http://does-not-resolve.invalid/",
	}

	result, err := h.Ping(context.Background(), ip)
	if err != nil {
		t.Fatalf("Ping() error = %v, want the probe to reach the server at the given IP", err)
	}

	if result.StatusCode != http.StatusOK {
		t.Errorf("StatusCode = %d, want %d", result.StatusCode, http.StatusOK)
	}

	if gotHost != "does-not-resolve.invalid" {
		t.Errorf("the server saw Host %q, want the URL's hostname to be kept", gotHost)
	}
}

// TestHTTPing_ThroughProxy covers a plain http:// target behind a proxy. The
// request goes to the proxy with the hostname in it, and the proxy is what
// gets dialed: nothing listens on the IP handed to the probe, and the proxy's
// hostname does not resolve, so the probe can only succeed by dialing the
// proxy address looked up at startup.
func TestHTTPing_ThroughProxy(t *testing.T) {
	requests := make(chan string, 1)

	proxy := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		requests <- r.RequestURI
	}))
	t.Cleanup(proxy.Close)

	h := HTTPing{
		timeout:   5 * time.Second,
		port:      reservedButClosedPort(t),
		url:       "http://does-not-resolve.invalid/health",
		proxy:     &url.URL{Scheme: "http", Host: "proxy.does-not-resolve.invalid:3128"},
		proxyAddr: netip.MustParseAddrPort(proxy.Listener.Addr().String()),
	}

	result, err := h.Ping(context.Background(), netip.MustParseAddr("127.0.0.1"))
	if err != nil {
		t.Fatalf("Ping() error = %v, want the probe to go through the proxy", err)
	}

	if got := <-requests; got != "http://does-not-resolve.invalid/health" {
		t.Errorf("the proxy was asked for %q, want the target URL with its hostname", got)
	}

	if result.StatusCode != http.StatusOK {
		t.Errorf("StatusCode = %d, want %d", result.StatusCode, http.StatusOK)
	}

	if result.LocalAddr == nil {
		t.Error("LocalAddr is nil, want the address the connection to the proxy came from")
	}
}

// TestHTTPing_ThroughProxyTLS covers an https:// target behind a proxy. The
// proxy is asked to CONNECT to the hostname, not to an IP, and the TLS
// handshake runs with the target through the tunnel it opens.
func TestHTTPing_ThroughProxyTLS(t *testing.T) {
	target := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	t.Cleanup(target.Close)

	connects := make(chan string, 1)

	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		connects <- r.Host

		// The hostname does not resolve, so the tunnel goes to the test
		// server whatever it was asked for.
		upstream, err := net.Dial("tcp", target.Listener.Addr().String())
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}

		client, _, err := http.NewResponseController(w).Hijack()
		if err != nil {
			_ = upstream.Close()
			return
		}

		_, _ = client.Write([]byte("HTTP/1.1 200 Connection established\r\n\r\n"))

		go func() {
			_, _ = io.Copy(upstream, client)
			_ = upstream.Close()
		}()
		_, _ = io.Copy(client, upstream)
		_ = client.Close()
	}))
	t.Cleanup(proxy.Close)

	proxyURL, _ := url.Parse(proxy.URL)

	h := HTTPing{
		timeout:       5 * time.Second,
		port:          443,
		url:           "https://does-not-resolve.invalid/",
		skipTLSVerify: true,
		proxy:         proxyURL,
		proxyAddr:     netip.MustParseAddrPort(proxy.Listener.Addr().String()),
	}

	result, err := h.Ping(context.Background(), netip.MustParseAddr("127.0.0.1"))
	if err != nil {
		t.Fatalf("Ping() error = %v, want the probe to go through the proxy", err)
	}

	if got := <-connects; got != "does-not-resolve.invalid:443" {
		t.Errorf("the proxy was asked to CONNECT to %q, want the target's hostname and port", got)
	}

	if result.TLSVersion == "" {
		t.Error("TLSVersion is empty, want the TLS details of the target behind the proxy")
	}
}

// The TLS session with an https:// proxy asks for the proxy by name, so its
// certificate is checked against the proxy's hostname rather than the
// target's.
func TestHTTPing_ThroughHTTPSProxyAsksForTheProxyByName(t *testing.T) {
	serverNames := make(chan string, 1)

	proxy := httptest.NewUnstartedServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	proxy.TLS = &tls.Config{
		GetConfigForClient: func(hello *tls.ClientHelloInfo) (*tls.Config, error) {
			serverNames <- hello.ServerName
			return nil, nil
		},
	}
	proxy.StartTLS()
	t.Cleanup(proxy.Close)

	proxyAddr := netip.MustParseAddrPort(proxy.Listener.Addr().String())

	h := HTTPing{
		timeout:   5 * time.Second,
		port:      443,
		url:       "https://example.com/",
		proxy:     &url.URL{Scheme: "https", Host: net.JoinHostPort("localhost", strconv.Itoa(int(proxyAddr.Port())))},
		proxyAddr: proxyAddr,
	}

	// The test certificate is not trusted, so the probe itself fails. What
	// matters is the name it asked for on the way.
	_, _ = h.Ping(context.Background(), netip.Addr{})

	select {
	case got := <-serverNames:
		if got != "localhost" {
			t.Errorf("the proxy was asked for %q, want localhost", got)
		}
	default:
		t.Fatal("the probe never started a TLS session with the proxy")
	}
}

// TestHTTPing_ThroughSOCKS5Proxy covers an http:// target behind a SOCKS5
// proxy. The proxy gets the hostname as it is, and the request runs with
// the target through the tunnel it opens. Neither the target nor the
// proxy's hostname resolves here, so the probe can only succeed by dialing
// the proxy address looked up at startup.
func TestHTTPing_ThroughSOCKS5Proxy(t *testing.T) {
	target := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	t.Cleanup(target.Close)

	for _, scheme := range []string{"socks5", "socks5h"} {
		t.Run(scheme, func(t *testing.T) {
			l, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatalf("fake SOCKS5 proxy: %v", err)
			}
			t.Cleanup(func() { _ = l.Close() })

			requests := make(chan socks5Request, 1)

			go func() {
				conn, err := l.Accept()
				if err != nil {
					return
				}
				defer conn.Close()

				requests <- serveSOCKS5(conn, false, 0)

				// The hostname does not resolve, so the tunnel goes to the
				// test server whatever it was asked for.
				upstream, err := net.Dial("tcp", target.Listener.Addr().String())
				if err != nil {
					return
				}
				defer upstream.Close()

				go func() { _, _ = io.Copy(upstream, conn) }()
				_, _ = io.Copy(conn, upstream)
			}()

			h := HTTPing{
				timeout:   5 * time.Second,
				port:      reservedButClosedPort(t),
				url:       "http://does-not-resolve.invalid/health",
				proxy:     &url.URL{Scheme: scheme, Host: "proxy.does-not-resolve.invalid:1080"},
				proxyAddr: netip.MustParseAddrPort(l.Addr().String()),
			}

			result, err := h.Ping(context.Background(), netip.MustParseAddr("127.0.0.1"))
			if err != nil {
				t.Fatalf("Ping() error = %v, want the probe to go through the proxy", err)
			}

			want := socks5Request{addressType: 3, host: "does-not-resolve.invalid", port: 80}
			if got := <-requests; got != want {
				t.Errorf("the proxy was asked for %+v, want %+v", got, want)
			}

			if result.StatusCode != http.StatusOK {
				t.Errorf("StatusCode = %d, want %d", result.StatusCode, http.StatusOK)
			}

			if result.LocalAddr == nil {
				t.Error("LocalAddr is nil, want the address the connection to the proxy came from")
			}
		})
	}
}

// A failure that comes from the proxy has to name it, or the target gets the
// blame.
func TestHTTPing_NamesTheProxyThatFailed(t *testing.T) {
	down := netip.AddrPortFrom(netip.MustParseAddr("127.0.0.1"), reservedButClosedPort(t))
	// One each, as a fake proxy serves a single probe.
	httpWantsLogin, _ := fakeHTTPProxy(t, "407 Proxy Authentication Required")
	httpsWantsLogin, _ := fakeHTTPProxy(t, "407 Proxy Authentication Required")
	socksWantsLogin, _ := fakeSOCKS5Proxy(t, true, 0)
	socksRefuses, _ := fakeSOCKS5Proxy(t, false, 5)

	untrusted := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	t.Cleanup(untrusted.Close)

	tests := []struct {
		name      string
		scheme    string
		proxyAddr netip.AddrPort
		target    string
		want      string
	}{
		{"down, http target", "http", down, "http://example.com", "could not connect to the proxy: connection refused"},
		{"down, https target", "http", down, "https://example.com", "could not connect to the proxy: connection refused"},
		{"https proxy down", "https", down, "https://example.com", "could not connect to the proxy: connection refused"},
		{"socks5 proxy down", "socks5", down, "https://example.com", "could not connect to the proxy: connection refused"},
		{"untrusted certificate", "https", netip.MustParseAddrPort(untrusted.Listener.Addr().String()), "https://example.com", "could not connect to the proxy: certificate not trusted"},
		{"TLS that never answers", "https", silentProxy(t), "https://example.com", "could not connect to the proxy: timed out"},
		{"login, http target", "http", httpWantsLogin, "http://example.com", "the proxy answered 407 Proxy Authentication Required"},
		{"login, https target", "http", httpsWantsLogin, "https://example.com", "the proxy answered 407 Proxy Authentication Required"},
		{"socks5 login", "socks5", socksWantsLogin, "http://example.com", "the SOCKS5 proxy could not connect: no acceptable authentication methods"},
		{"socks5 target refused", "socks5", socksRefuses, "http://example.com", "the SOCKS5 proxy could not connect: connection refused"},
		// The proxy may be waiting for the target here, so it gets no blame.
		{"never answers", "http", silentProxy(t), "https://example.com", "timed out"},
		{"socks5 never answers", "socks5", silentProxy(t), "https://example.com", "timed out"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// Only the proxies that never answer should run into it.
			timeout := 5 * time.Second
			if strings.HasSuffix(tt.want, "timed out") {
				timeout = 200 * time.Millisecond
			}

			h := HTTPing{
				timeout:   timeout,
				url:       tt.target,
				proxy:     &url.URL{Scheme: tt.scheme, Host: tt.proxyAddr.String()},
				proxyAddr: tt.proxyAddr,
			}

			_, err := h.Ping(context.Background(), netip.Addr{})
			if err == nil {
				t.Fatal("Ping() error = nil, want the probe to fail")
			}
			if got := failureReason(err); got != tt.want {
				t.Errorf("failureReason() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestHTTPing_ConnectionRefused(t *testing.T) {
	port := reservedButClosedPort(t)

	h := HTTPing{
		timeout: 2 * time.Second,
		port:    port,
		url:     "http://127.0.0.1/",
	}

	result, err := h.Ping(context.Background(), netip.MustParseAddr("127.0.0.1"))
	if err == nil {
		t.Fatal("Ping() to a closed port succeeded, want an error")
	}

	if result.StatusCode != 0 {
		t.Errorf("StatusCode = %d, want 0 when nothing answered", result.StatusCode)
	}
}

func TestHTTPing_CancelledContext(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	t.Cleanup(srv.Close)

	h, ip := httpingFor(t, srv, "/")

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := h.Ping(ctx, ip); err == nil {
		t.Error("Ping() with a cancelled context succeeded, want an error")
	}
}

func TestHTTPing_InterfaceWithMatchingFamily(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	t.Cleanup(srv.Close)

	h, ip := httpingFor(t, srv, "/")
	h.networkInterface = nic.NetworkInterface{Use: true, SourceIPv4: netip.MustParseAddr("127.0.0.1")}

	result, err := h.Ping(context.Background(), ip)
	if err != nil {
		t.Fatalf("Ping() error = %v, want nil", err)
	}

	localIP := result.LocalAddr.(*net.TCPAddr).IP
	if !localIP.Equal(net.ParseIP("127.0.0.1")) {
		t.Errorf("LocalAddr IP = %v, want 127.0.0.1", localIP)
	}

	// The OS would pick 127.0.0.1 without being told to. An address this
	// machine does not have only fails when the probe really binds to it.
	h.networkInterface.SourceIPv4 = netip.MustParseAddr("192.0.2.1")
	if _, err := h.Ping(context.Background(), ip); err == nil {
		t.Error("Ping() error = nil, want it to fail from an address we do not have")
	}
}

// TestHTTPing_InterfaceWithoutMatchingFamily mirrors the TCP probe: when
// -I names an interface that has no address of the target's family, the
// probe fails instead of going out of some other interface.
func TestHTTPing_InterfaceWithoutMatchingFamily(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	t.Cleanup(srv.Close)

	h, ip := httpingFor(t, srv, "/")
	// IPv6 only, while the test server listens on IPv4.
	h.networkInterface = nic.NetworkInterface{Use: true, SourceIPv6: netip.MustParseAddr("::1")}

	if _, err := h.Ping(context.Background(), ip); err == nil {
		t.Error("Ping() succeeded, want it to fail when the interface has no address of the target's family")
	}
}
