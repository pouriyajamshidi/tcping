package nic

import (
	"net"
	"net/netip"
	"testing"
)

func TestNewNetworkInterface_UnknownNameOrIP(t *testing.T) {
	tests := []struct {
		source  string
		wantErr string
	}{
		{"this-interface-does-not-exist", "interface this-interface-does-not-exist was not found"},
		{"203.0.113.1", "IP address 203.0.113.1 is not assigned to any interfaces"},
	}

	for _, tt := range tests {
		_, err := NewNetworkInterface(tt.source, false, false)
		if err == nil || err.Error() != tt.wantErr {
			t.Errorf("NewNetworkInterface(%s) error = %v, want %q", tt.source, err, tt.wantErr)
		}
	}
}

// An IPv4 address written the IPv6 way is still an IPv4 source address.
func TestNewNetworkInterface_IPv4Literal(t *testing.T) {
	want := NetworkInterface{Use: true, SourceIPv4: netip.MustParseAddr("127.0.0.1")}

	for _, source := range []string{"127.0.0.1", "::ffff:127.0.0.1"} {
		got, err := NewNetworkInterface(source, false, false)
		if err != nil {
			t.Errorf("NewNetworkInterface(%s) error = %v", source, err)
			continue
		}
		if got != want {
			t.Errorf("NewNetworkInterface(%s) = %+v, want %+v", source, got, want)
		}
	}
}

// loopbackName returns the name of the loopback interface, which differs
// between operating systems.
func loopbackName(t *testing.T) string {
	t.Helper()

	ifaces, err := net.Interfaces()
	if err != nil {
		t.Fatalf("net.Interfaces() error = %v", err)
	}
	for _, iface := range ifaces {
		if iface.Flags&net.FlagLoopback != 0 {
			return iface.Name
		}
	}

	t.Fatal("no loopback interface found")
	return ""
}

// An interface name gives the addresses of both families, unless -4 or -6
// asks for only one of them.
func TestNewNetworkInterface_ByName(t *testing.T) {
	name := loopbackName(t)

	// Some machines, such as many containers, have no IPv6 at all.
	_, err := NewNetworkInterface("::1", false, false)
	hasIPv6 := err == nil

	tests := []struct {
		name     string
		useIPv4  bool
		useIPv6  bool
		wantIPv4 bool
		wantIPv6 bool
	}{
		{"both families", false, false, true, hasIPv6},
		{"only IPv4", true, false, true, false},
		{"only IPv6", false, true, false, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.useIPv6 && !hasIPv6 {
				t.Skip("the loopback interface has no IPv6 address")
			}

			ni, err := NewNetworkInterface(name, tt.useIPv4, tt.useIPv6)
			if err != nil {
				t.Fatalf("NewNetworkInterface(%s) error = %v", name, err)
			}
			if !ni.Use {
				t.Error("Use = false, want true")
			}
			if ni.SourceIPv4.Is4() != tt.wantIPv4 {
				t.Errorf("SourceIPv4 = %v, want an address: %v", ni.SourceIPv4, tt.wantIPv4)
			}
			if ni.SourceIPv6.Is6() != tt.wantIPv6 {
				t.Errorf("SourceIPv6 = %v, want an address: %v", ni.SourceIPv6, tt.wantIPv6)
			}
		})
	}
}

func TestNetworkInterface_LocalIPFor(t *testing.T) {
	ni := NetworkInterface{
		Use:        true,
		SourceIPv4: netip.MustParseAddr("192.168.1.10"),
		SourceIPv6: netip.MustParseAddr("::1"),
	}

	if got := ni.LocalIPFor(netip.MustParseAddr("93.184.216.34")); got != ni.SourceIPv4 {
		t.Errorf("LocalIPFor(v4 target) = %v, want %v", got, ni.SourceIPv4)
	}
	if got := ni.LocalIPFor(netip.MustParseAddr("::ffff:93.184.216.34")); got != ni.SourceIPv4 {
		t.Errorf("LocalIPFor(v4 target written as v6) = %v, want %v", got, ni.SourceIPv4)
	}
	if got := ni.LocalIPFor(netip.MustParseAddr("2606:2800:220:1:248:1893:25c8:1946")); got != ni.SourceIPv6 {
		t.Errorf("LocalIPFor(v6 target) = %v, want %v", got, ni.SourceIPv6)
	}
}

func TestNetworkInterface_LocalIPFor_MissingFamily(t *testing.T) {
	ni := NetworkInterface{Use: true, SourceIPv4: netip.MustParseAddr("192.168.1.10")}

	if got := ni.LocalIPFor(netip.MustParseAddr("2606:2800:220:1:248:1893:25c8:1946")); got.IsValid() {
		t.Errorf("LocalIPFor(v6 target) = %v, want none (interface has no IPv6 address)", got)
	}
}
