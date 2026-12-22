package dns

import (
	"context"
	"net"
	"net/netip"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/pouriyajamshidi/tcping/v3/nic"
)

func TestDNSDialAddress(t *testing.T) {
	tests := []struct {
		name      string
		dnsServer string
		want      string
	}{
		{"empty input", "", ""},
		{"ipv4 with port", "8.8.8.8:53", "8.8.8.8:53"},
		{"ipv4 without port uses default", "8.8.8.8", "8.8.8.8:" + DefaultPort},
		{"ipv6 without port uses default", "2001:4860:4860::8888", "[2001:4860:4860::8888]:" + DefaultPort},
		{"ipv6 with port", "[2001:4860:4860::8888]:53", "[2001:4860:4860::8888]:53"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := getDialAddress(tt.dnsServer)
			if err != nil {
				t.Fatalf("getDialAddress(%q) error = %v", tt.dnsServer, err)
			}
			if got != tt.want {
				t.Errorf("getDialAddress(%q) = %q, want %q", tt.dnsServer, got, tt.want)
			}
		})
	}
}

// A DNS server that is not an IP address used to be dropped without a word,
// so the lookups quietly went to the system DNS instead.
func TestNewResolver_RefusesServerThatIsNotAnIP(t *testing.T) {
	for _, dnsServer := range []string{
		"dns.google",
		"dns.google:53",
		"no.such.server.invalid",
		"[2606:4700:4700::1111]",
		"not-an-address",
	} {
		t.Run(dnsServer, func(t *testing.T) {
			_, err := NewResolver(dnsServer, time.Second, false, false, nic.NetworkInterface{})
			if err == nil {
				t.Fatalf("NewResolver(%q) error = nil, want it refused", dnsServer)
			}
			if !strings.Contains(err.Error(), dnsServer) {
				t.Errorf("NewResolver(%q) error = %q, want it to name the server", dnsServer, err)
			}
		})
	}
}

func TestCreateDNSResolver_Defaults(t *testing.T) {
	resolver := createDNSResolver("", 2*time.Second, nic.NetworkInterface{})
	if !resolver.PreferGo {
		t.Error("expected PreferGo to be true")
	}
	if resolver.Dial == nil {
		t.Fatal("expected Dial to be set")
	}
}

// Spins up a local TCP listener as a stand-in DNS server and checks that
// Dial connects to it regardless of the address it's called with.
func TestCreateDNSResolver_OverridesAddress(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("failed to start listener: %v", err)
	}
	defer ln.Close()

	accepted := make(chan struct{}, 1)
	go func() {
		if conn, err := ln.Accept(); err == nil {
			accepted <- struct{}{}
			_ = conn.Close()
		}
	}()

	resolver := createDNSResolver(ln.Addr().String(), 2*time.Second, nic.NetworkInterface{})

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	conn, err := resolver.Dial(ctx, "tcp", "this-address-should-be-ignored:53")
	if err != nil {
		t.Fatalf("Dial failed: %v", err)
	}
	_ = conn.Close()

	select {
	case <-accepted:
	case <-time.After(2 * time.Second):
		t.Fatal("listener never received a connection: override didn't happen")
	}
}

// When no DNS server is configured, Dial should fall through to whatever
// address it's given.
func TestCreateDNSResolver_NoOverride(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("failed to start listener: %v", err)
	}
	defer ln.Close()

	accepted := make(chan struct{}, 1)
	go func() {
		if conn, err := ln.Accept(); err == nil {
			accepted <- struct{}{}
			_ = conn.Close()
		}
	}()

	resolver := createDNSResolver("", 2*time.Second, nic.NetworkInterface{})

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	conn, err := resolver.Dial(ctx, "tcp", ln.Addr().String())
	if err != nil {
		t.Fatalf("Dial failed: %v", err)
	}
	_ = conn.Close()

	select {
	case <-accepted:
	case <-time.After(2 * time.Second):
		t.Fatal("listener never received a connection")
	}
}

// When a network interface is given, DNS lookups must be dialed from its
// matching-family address, so resolution honors the -I flag the same way
// probes do.
func TestCreateDNSResolver_BindsToSourceIP(t *testing.T) {
	sourceIP := net.ParseIP("127.0.0.1")
	networkInterface := nic.NetworkInterface{Use: true, SourceIPv4: sourceIP}

	t.Run("tcp", func(t *testing.T) {
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatalf("failed to start listener: %v", err)
		}
		defer ln.Close()

		resolver := createDNSResolver("", 2*time.Second, networkInterface)

		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()

		conn, err := resolver.Dial(ctx, "tcp", ln.Addr().String())
		if err != nil {
			t.Fatalf("Dial failed: %v", err)
		}
		defer conn.Close()

		localIP := conn.LocalAddr().(*net.TCPAddr).IP
		if !localIP.Equal(sourceIP) {
			t.Errorf("LocalAddr IP = %v, want %v", localIP, sourceIP)
		}
	})

	t.Run("udp", func(t *testing.T) {
		ln, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.ParseIP("127.0.0.1")})
		if err != nil {
			t.Fatalf("failed to start UDP listener: %v", err)
		}
		defer ln.Close()

		resolver := createDNSResolver("", 2*time.Second, networkInterface)

		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()

		conn, err := resolver.Dial(ctx, "udp", ln.LocalAddr().String())
		if err != nil {
			t.Fatalf("Dial failed: %v", err)
		}
		defer conn.Close()

		localIP := conn.LocalAddr().(*net.UDPAddr).IP
		if !localIP.Equal(sourceIP) {
			t.Errorf("LocalAddr IP = %v, want %v", localIP, sourceIP)
		}
	})
}

// A source IP of one address family must never be forced onto a dial to a
// server of the other family: net.Dialer requires LocalAddr and the remote
// address to match families, so doing so would fail the lookup outright
// instead of falling back to the default route.
func TestCreateDNSResolver_IgnoresMismatchedSourceIPFamily(t *testing.T) {
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("failed to start IPv4 listener: %v", err)
	}
	defer ln.Close()

	ipv6SourceIP := net.ParseIP("::1")
	networkInterface := nic.NetworkInterface{Use: true, SourceIPv6: ipv6SourceIP}
	resolver := createDNSResolver("", 2*time.Second, networkInterface)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	conn, err := resolver.Dial(ctx, "tcp", ln.Addr().String())
	if err != nil {
		t.Fatalf("Dial failed (mismatched-family source IP should have been ignored, not forced): %v", err)
	}
	defer conn.Close()

	localIP := conn.LocalAddr().(*net.TCPAddr).IP
	if localIP.Equal(ipv6SourceIP) {
		t.Errorf("LocalAddr IP = %v, want anything but the mismatched-family source IP", localIP)
	}
}

// When the interface has addresses for both families, DNS lookups should
// bind to whichever one matches the server actually being dialed.
func TestCreateDNSResolver_PicksMatchingFamilyFromDualStackInterface(t *testing.T) {
	networkInterface := nic.NetworkInterface{
		Use:        true,
		SourceIPv4: net.ParseIP("127.0.0.1"),
		SourceIPv6: net.ParseIP("::1"),
	}

	ln, err := net.Listen("tcp6", "[::1]:0")
	if err != nil {
		t.Fatalf("failed to start IPv6 listener: %v", err)
	}
	defer ln.Close()

	resolver := createDNSResolver("", 2*time.Second, networkInterface)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	conn, err := resolver.Dial(ctx, "tcp", ln.Addr().String())
	if err != nil {
		t.Fatalf("Dial failed: %v", err)
	}
	defer conn.Close()

	localIP := conn.LocalAddr().(*net.TCPAddr).IP
	if !localIP.Equal(net.ParseIP("::1")) {
		t.Errorf("LocalAddr IP = %v, want ::1 (the IPv6 source, matching the IPv6 server)", localIP)
	}
}

// blackholeListener returns the address of a UDP socket that reads and
// discards every packet it receives without ever replying, so a lookup
// dialed at it (DNS resolution tries UDP first) reliably hangs until its
// own timeout gives up. A TCP-only listener wouldn't do this: dialing UDP
// at a port nothing is bound to gets an almost-instant ICMP port
// unreachable, which is the opposite of what a hang test needs.
func blackholeListener(t *testing.T) net.Addr {
	t.Helper()

	conn, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.ParseIP("127.0.0.1")})
	if err != nil {
		t.Fatalf("failed to start UDP listener: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	go func() {
		buf := make([]byte, 512)
		for {
			if _, _, err := conn.ReadFrom(buf); err != nil {
				return
			}
			// received and discarded; never reply
		}
	}()

	return conn.LocalAddr()
}

// NewResolver must actually use the timeout it's given, not DefaultTimeout
// regardless of what's passed in.
func TestNewResolver_TimeoutIsConfigurable(t *testing.T) {
	addr := blackholeListener(t)

	r, err := NewResolver(addr.String(), 150*time.Millisecond, false, false, nic.NetworkInterface{})
	if err != nil {
		t.Fatalf("NewResolver() error = %v", err)
	}

	start := time.Now()
	_, err = r.ResolveHostname(context.Background(), "example.com")
	elapsed := time.Since(start)

	if err == nil {
		t.Fatal("ResolveHostname() error = nil, want a timeout error")
	}
	if elapsed > 1500*time.Millisecond {
		t.Errorf("ResolveHostname() took %v, want it to give up close to the configured 150ms timeout, not the 2s default", elapsed)
	}
}

// A timeout of 0 must mean "no deadline", the same as in net.Dialer and in
// the help of the -t flag, not an already-expired context that fails every
// lookup instantly.
func TestNewResolver_ZeroTimeoutMeansNoDeadline(t *testing.T) {
	addr := blackholeListener(t)

	r, err := NewResolver(addr.String(), 0, false, false, nic.NetworkInterface{})
	if err != nil {
		t.Fatalf("NewResolver() error = %v", err)
	}

	done := make(chan struct{})
	go func() {
		_, _ = r.ResolveHostname(context.Background(), "example.com")
		close(done)
	}()

	select {
	case <-done:
		t.Fatal("ResolveHostname() returned almost immediately; a 0 timeout must not create an already-expired context")
	case <-time.After(300 * time.Millisecond):
		// Still running after 300ms with nothing responding - correctly
		// has no deadline instead of failing instantly.
	}
}

// recordingListener returns the address of a UDP socket that never replies,
// and a function that returns the record types (1 for A, 28 for AAAA) of the
// questions it has received so far.
func recordingListener(t *testing.T) (net.Addr, func() []uint16) {
	t.Helper()

	conn, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.ParseIP("127.0.0.1")})
	if err != nil {
		t.Fatalf("failed to start UDP listener: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	var mu sync.Mutex
	var types []uint16

	go func() {
		buf := make([]byte, 512)
		for {
			n, _, err := conn.ReadFrom(buf)
			if err != nil {
				return
			}

			// The question name starts after the 12 byte header and is a
			// list of length-prefixed labels ending with a zero byte. The
			// record type comes right after it.
			i := 12
			for i < n && buf[i] != 0 {
				i += int(buf[i]) + 1
			}
			if i+2 < n {
				mu.Lock()
				types = append(types, uint16(buf[i+1])<<8|uint16(buf[i+2]))
				mu.Unlock()
			}
		}
	}()

	return conn.LocalAddr(), func() []uint16 {
		mu.Lock()
		defer mu.Unlock()
		return slices.Clone(types)
	}
}

// -4 and -6 used to ask for both A and AAAA records and filter afterwards,
// so a slow answer for the family not in use could fail the lookup.
func TestResolveHostname_AsksOnlyForTheFamilyInUse(t *testing.T) {
	const typeA, typeAAAA = 1, 28

	tests := []struct {
		name             string
		useIPv4, useIPv6 bool
		want             []uint16
	}{
		{"-4 asks for A only", true, false, []uint16{typeA}},
		{"-6 asks for AAAA only", false, true, []uint16{typeAAAA}},
		{"neither asks for both", false, false, []uint16{typeA, typeAAAA}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			addr, received := recordingListener(t)

			r, err := NewResolver(addr.String(), 200*time.Millisecond, tt.useIPv4, tt.useIPv6, nic.NetworkInterface{})
			if err != nil {
				t.Fatalf("NewResolver() error = %v", err)
			}

			if _, err := r.ResolveHostname(context.Background(), "example.com"); err == nil {
				t.Fatal("ResolveHostname() error = nil, want a timeout error")
			}

			got := received()
			slices.Sort(got)
			got = slices.Compact(got)
			if !slices.Equal(got, tt.want) {
				t.Errorf("record types asked for = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSelectResolvedIPv4(t *testing.T) {
	var (
		ip1 = netip.MustParseAddr("172.20.10.238")
		ip2 = netip.MustParseAddr("8.8.8.8")
	)

	t.Run("IPv4 Selection", func(t *testing.T) {
		actual, _ := selectRandomIP([]netip.Addr{ip1, ip2}, nic.NetworkInterface{})

		if !actual.IsValid() {
			t.Error("Expected an IP but got invalid address")
		}
		if actual != ip1 && actual != ip2 {
			t.Error("Expected an IP but got invalid address")
		}
	})
}

func TestSelectResolvedIPv6(t *testing.T) {
	var (
		ip1 = netip.MustParseAddr("2001:0db8:85a3:0000:0000:8a2e:0370:7334")
		ip2 = netip.MustParseAddr("2001:4860:4860::8888")
	)

	t.Run("IPv6 Selection", func(t *testing.T) {
		actual, _ := selectRandomIP([]netip.Addr{ip1, ip2}, nic.NetworkInterface{})
		if !actual.IsValid() {
			t.Error("Expected an IP but got invalid address")
		}
		if actual != ip1 && actual != ip2 {
			t.Error("Expected an IP but got invalid address")
		}
	})
}

// addrs turns a list of textual addresses into the slice the filters take,
// so the test cases below stay readable.
func addrs(t *testing.T, in ...string) []netip.Addr {
	t.Helper()

	out := make([]netip.Addr, len(in))
	for i, s := range in {
		addr, err := netip.ParseAddr(s)
		if err != nil {
			t.Fatalf("parsing %q: %v", s, err)
		}
		out[i] = addr
	}
	return out
}

func TestUnmapAddresses(t *testing.T) {
	tests := []struct {
		name string
		in   []string
		want []string
	}{
		{
			name: "an IPv4-mapped address becomes a plain IPv4 one",
			in:   []string{"::ffff:1.2.3.4"},
			want: []string{"1.2.3.4"},
		},
		{
			name: "a real IPv6 address is left alone",
			in:   []string{"2001:db8::1"},
			want: []string{"2001:db8::1"},
		},
		{
			name: "a plain IPv4 address is left alone",
			in:   []string{"1.2.3.4"},
			want: []string{"1.2.3.4"},
		},
		{
			name: "a mixed list keeps its order",
			in:   []string{"2001:db8::1", "::ffff:5.6.7.8", "1.2.3.4"},
			want: []string{"2001:db8::1", "5.6.7.8", "1.2.3.4"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := unmapAddresses(addrs(t, tt.in...))
			want := addrs(t, tt.want...)

			if !slices.Equal(got, want) {
				t.Errorf("unmapAddresses(%v) = %v, want %v", tt.in, got, want)
			}
		})
	}
}

func TestSelectRandomIP(t *testing.T) {
	t.Run("a single address is the one that comes back", func(t *testing.T) {
		want := addrs(t, "1.2.3.4")

		got, err := selectRandomIP(want, nic.NetworkInterface{})
		if err != nil {
			t.Fatalf("selectRandomIP returned an unexpected error: %v", err)
		}

		if got != want[0] {
			t.Errorf("selectRandomIP = %v, want %v", got, want[0])
		}
	})

	t.Run("the choice is always one of the addresses given", func(t *testing.T) {
		in := addrs(t, "1.2.3.4", "5.6.7.8", "2001:db8::1")

		for range 50 {
			got, err := selectRandomIP(in, nic.NetworkInterface{})
			if err != nil {
				t.Fatalf("selectRandomIP returned an unexpected error: %v", err)
			}

			if !slices.Contains(in, got) {
				t.Fatalf("selectRandomIP = %v, which is not one of %v", got, in)
			}
		}
	})

	t.Run("an empty list is an error, not a zero address", func(t *testing.T) {
		if _, err := selectRandomIP(nil, nic.NetworkInterface{}); err == nil {
			t.Error("selectRandomIP(nil) error = nil, want an error")
		}
	})
}

// Go puts the addresses this machine can reach first, so only the first
// one's family is picked from. A machine without IPv6 then never probes an
// IPv6 address, while a hostname with several addresses in that family is
// still spread over all of them.
func TestSelectRandomIP_StaysInOneFamily(t *testing.T) {
	ipv4Only := nic.NetworkInterface{Use: true, SourceIPv4: net.ParseIP("192.0.2.10")}
	ipv6Only := nic.NetworkInterface{Use: true, SourceIPv6: net.ParseIP("2001:db8::10")}
	bothFamilies := nic.NetworkInterface{Use: true, SourceIPv4: net.ParseIP("192.0.2.10"), SourceIPv6: net.ParseIP("2001:db8::10")}

	tests := []struct {
		name             string
		in               []string
		networkInterface nic.NetworkInterface
		want             []string
	}{
		{
			name: "IPv4 first",
			in:   []string{"1.2.3.4", "5.6.7.8", "2001:db8::1", "2001:db8::2"},
			want: []string{"1.2.3.4", "5.6.7.8"},
		},
		{
			name: "IPv6 first",
			in:   []string{"2001:db8::1", "2001:db8::2", "1.2.3.4", "5.6.7.8"},
			want: []string{"2001:db8::1", "2001:db8::2"},
		},
		{
			name:             "an IPv4-only interface picks IPv4 even when IPv6 comes first",
			in:               []string{"2001:db8::1", "1.2.3.4", "5.6.7.8"},
			networkInterface: ipv4Only,
			want:             []string{"1.2.3.4", "5.6.7.8"},
		},
		{
			name:             "an IPv6-only interface picks IPv6 even when IPv4 comes first",
			in:               []string{"1.2.3.4", "2001:db8::1", "2001:db8::2"},
			networkInterface: ipv6Only,
			want:             []string{"2001:db8::1", "2001:db8::2"},
		},
		{
			name:             "an interface with both families goes by the first address",
			in:               []string{"2001:db8::1", "1.2.3.4"},
			networkInterface: bothFamilies,
			want:             []string{"2001:db8::1"},
		},
		{
			name:             "an interface whose family is not in the answers picks from all of them",
			in:               []string{"2001:db8::1", "2001:db8::2"},
			networkInterface: ipv4Only,
			want:             []string{"2001:db8::1", "2001:db8::2"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := addrs(t, tt.in...)
			want := addrs(t, tt.want...)

			seen := map[netip.Addr]bool{}
			for range 200 {
				got, err := selectRandomIP(in, tt.networkInterface)
				if err != nil {
					t.Fatalf("selectRandomIP returned an unexpected error: %v", err)
				}

				if !slices.Contains(want, got) {
					t.Fatalf("selectRandomIP(%v) = %v, want one of %v", in, got, want)
				}
				seen[got] = true
			}

			if len(seen) != len(want) {
				t.Errorf("selectRandomIP(%v) only ever picked %v, want all of %v", in, seen, want)
			}
		})
	}
}
