package dns

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"reflect"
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
		{"ipv4 with port", "8.8.8.8:5353", "8.8.8.8:5353"},
		{"ipv4 without port uses default", "8.8.8.8", "8.8.8.8:" + DefaultPort},
		{"ipv6 without port uses default", "2001:4860:4860::8888", "[2001:4860:4860::8888]:" + DefaultPort},
		{"ipv6 with port", "[2001:4860:4860::8888]:5353", "[2001:4860:4860::8888]:5353"},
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
		"[2606:4700:4700::1111]",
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

func TestGetDialAddress_RejectsInvalidPort(t *testing.T) {
	for _, dnsServer := range []string{
		"1.1.1.1:",
		"1.1.1.1:abc",
		"1.1.1.1:0",
		"1.1.1.1:65536",
		"1.1.1.1:-1",
		"[2606:4700:4700::1111]:0",
	} {
		t.Run(dnsServer, func(t *testing.T) {
			_, err := getDialAddress(dnsServer)
			if err == nil {
				t.Fatalf("getDialAddress(%q) error = nil, want an error", dnsServer)
			}
			if !strings.Contains(err.Error(), dnsServer) {
				t.Errorf("getDialAddress(%q) error = %q, want it to name the server", dnsServer, err)
			}
		})
	}
}

// With -I, lookups must leave from the interface's address of the same family
// as the DNS server. When there is none they must be left unbound, since
// net.Dialer refuses to mix families. A DNS server on this machine, like
// systemd-resolved on 127.0.0.53, cannot be reached from the address of a
// physical interface, so that one is left unbound too.
func TestLocalAddrForDial(t *testing.T) {
	ipv4 := netip.MustParseAddr("192.0.2.10")
	ipv6 := netip.MustParseAddr("2001:db8::10")

	ipv4Only := nic.NetworkInterface{Use: true, SourceIPv4: ipv4}
	ipv6Only := nic.NetworkInterface{Use: true, SourceIPv6: ipv6}
	bothFamilies := nic.NetworkInterface{Use: true, SourceIPv4: ipv4, SourceIPv6: ipv6}

	tests := []struct {
		name             string
		network          string
		server           string
		networkInterface nic.NetworkInterface
		want             net.Addr
	}{
		{"IPv4 server over UDP", "udp", "8.8.8.8:53", bothFamilies, &net.UDPAddr{IP: ipv4.AsSlice()}},
		{"IPv4 server over TCP", "tcp", "8.8.8.8:53", bothFamilies, &net.TCPAddr{IP: ipv4.AsSlice()}},
		{"IPv6 server", "udp", "[2001:4860:4860::8888]:53", bothFamilies, &net.UDPAddr{IP: ipv6.AsSlice()}},
		{"IPv6 server from an IPv4-only interface", "udp", "[2001:4860:4860::8888]:53", ipv4Only, nil},
		{"IPv4 server from an IPv6-only interface", "udp", "8.8.8.8:53", ipv6Only, nil},
		{"IPv4 server on this machine", "udp", "127.0.0.53:53", bothFamilies, nil},
		{"IPv6 server on this machine", "udp", "[::1]:53", bothFamilies, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := localAddrForDial(tt.network, tt.server, tt.networkInterface)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("localAddrForDial(%q, %q) = %v, want %v", tt.network, tt.server, got, tt.want)
			}
		})
	}
}

// No machine has the source address used here, so the dial has to fail, and
// the error shows which address it tried to leave from.
func TestCreateDNSResolver_BindsToSourceIP(t *testing.T) {
	networkInterface := nic.NetworkInterface{Use: true, SourceIPv4: netip.MustParseAddr("192.0.2.10")}
	resolver := createDNSResolver("", 2*time.Second, networkInterface)

	conn, err := resolver.Dial(context.Background(), "udp", "192.0.2.1:53")
	if err == nil {
		_ = conn.Close()
		t.Fatal("Dial() error = nil, want it to fail on a source address this machine does not have")
	}
	if !strings.Contains(err.Error(), "192.0.2.10") {
		t.Errorf("Dial() error = %q, want it to name the source address 192.0.2.10", err)
	}
}

// NewResolver must actually use the timeout it's given, not DefaultTimeout
// regardless of what's passed in.
func TestNewResolver_TimeoutIsConfigurable(t *testing.T) {
	// Nothing reads from this socket, so the lookup never gets an answer.
	server, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.ParseIP("127.0.0.1")})
	if err != nil {
		t.Fatalf("failed to start UDP listener: %v", err)
	}
	defer server.Close()

	r, err := NewResolver(server.LocalAddr().String(), 20*time.Millisecond, false, false, nic.NetworkInterface{})
	if err != nil {
		t.Fatalf("NewResolver() error = %v", err)
	}

	start := time.Now()
	_, err = r.ResolveHostname(context.Background(), "example.com")
	elapsed := time.Since(start)

	var dnsErr *net.DNSError
	if !errors.As(err, &dnsErr) || !dnsErr.IsTimeout {
		t.Fatalf("ResolveHostname() error = %v, want a timeout error", err)
	}
	if elapsed > 1500*time.Millisecond {
		t.Errorf("ResolveHostname() took %v, want it to give up close to the configured 20ms timeout, not the 2s default", elapsed)
	}
}

// A timeout of 0 must mean "no deadline", the same as in net.Dialer and in
// the help of the -t flag, not an already-expired context that fails every
// lookup instantly.
func TestNewResolver_ZeroTimeoutMeansNoDeadline(t *testing.T) {
	addr, _ := fakeDNSServer(t)

	r, err := NewResolver(addr.String(), 0, false, false, nic.NetworkInterface{})
	if err != nil {
		t.Fatalf("NewResolver() error = %v", err)
	}

	if _, err := r.ResolveHostname(context.Background(), "example.com"); err != nil {
		t.Errorf("ResolveHostname() error = %v, want an answer", err)
	}
}

const typeA, typeAAAA = 1, 28

// fakeDNSServer answers every A question with 192.0.2.1 and every AAAA
// question with 2001:db8::1. It returns its address, and a function that
// returns the record types of the questions it has received so far.
func fakeDNSServer(t *testing.T) (net.Addr, func() []uint16) {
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
			n, client, err := conn.ReadFrom(buf)
			if err != nil {
				return
			}

			// The question name starts after the 12 byte header and is a
			// list of length-prefixed labels ending with a zero byte. The
			// record type and the class come right after it, 2 bytes each.
			i := 12
			for i < n && buf[i] != 0 {
				i += int(buf[i]) + 1
			}
			if i+5 > n {
				continue
			}
			recordType := uint16(buf[i+1])<<8 | uint16(buf[i+2])

			mu.Lock()
			types = append(types, recordType)
			mu.Unlock()

			ip := netip.MustParseAddr("192.0.2.1").AsSlice()
			if recordType == typeAAAA {
				ip = netip.MustParseAddr("2001:db8::1").AsSlice()
			}

			// Same ID, flags for a normal answer, one question, one answer.
			reply := []byte{buf[0], buf[1], 0x81, 0x80, 0, 1, 0, 1, 0, 0, 0, 0}
			reply = append(reply, buf[12:i+5]...)
			// The name (a pointer to the one in the question), the type, the
			// class, a TTL of 60 seconds, and the address with its length.
			reply = append(reply, 0xc0, 12, buf[i+1], buf[i+2], 0, 1, 0, 0, 0, 60, 0, byte(len(ip)))
			reply = append(reply, ip...)
			_, _ = conn.WriteTo(reply, client)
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
	tests := []struct {
		name             string
		useIPv4, useIPv6 bool
		want             []uint16
		wantIPs          []string
	}{
		{"-4 asks for A only", true, false, []uint16{typeA}, []string{"192.0.2.1"}},
		{"-6 asks for AAAA only", false, true, []uint16{typeAAAA}, []string{"2001:db8::1"}},
		{"neither asks for both", false, false, []uint16{typeA, typeAAAA}, []string{"192.0.2.1", "2001:db8::1"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			addr, received := fakeDNSServer(t)

			r, err := NewResolver(addr.String(), 10*time.Second, tt.useIPv4, tt.useIPv6, nic.NetworkInterface{})
			if err != nil {
				t.Fatalf("NewResolver() error = %v", err)
			}

			ip, err := r.ResolveHostname(context.Background(), "example.com")
			if err != nil {
				t.Fatalf("ResolveHostname() error = %v", err)
			}
			if !slices.Contains(tt.wantIPs, ip.String()) {
				t.Errorf("ResolveHostname() = %v, want one of %v", ip, tt.wantIPs)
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

// Go hands over IPv4 addresses from the hosts file as IPv4-mapped IPv6 ones,
// like ::ffff:127.0.0.1. They must come out as plain IPv4.
func TestResolveHostname_HostsFileGivesPlainIPv4(t *testing.T) {
	addr, _ := fakeDNSServer(t)

	r, err := NewResolver(addr.String(), 10*time.Second, true, false, nic.NetworkInterface{})
	if err != nil {
		t.Fatalf("NewResolver() error = %v", err)
	}

	ip, err := r.ResolveHostname(context.Background(), "localhost")
	if err != nil {
		t.Fatalf("ResolveHostname() error = %v", err)
	}
	if !ip.Is4() {
		t.Errorf("ResolveHostname() = %v, want a plain IPv4 address", ip)
	}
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

func TestSelectRandomIP_EmptyListIsAnError(t *testing.T) {
	if _, err := selectRandomIP(nil, nic.NetworkInterface{}); err == nil {
		t.Error("selectRandomIP(nil) error = nil, want an error")
	}
}

// Go puts the addresses this machine can reach first, so only the first
// one's family is picked from. A machine without IPv6 then never probes an
// IPv6 address, while a hostname with several addresses in that family is
// still spread over all of them.
func TestSelectRandomIP_StaysInOneFamily(t *testing.T) {
	ipv4Only := nic.NetworkInterface{Use: true, SourceIPv4: netip.MustParseAddr("192.0.2.10")}
	ipv6Only := nic.NetworkInterface{Use: true, SourceIPv6: netip.MustParseAddr("2001:db8::10")}
	bothFamilies := nic.NetworkInterface{Use: true, SourceIPv4: netip.MustParseAddr("192.0.2.10"), SourceIPv6: netip.MustParseAddr("2001:db8::10")}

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
