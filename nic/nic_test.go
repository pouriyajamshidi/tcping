package nic

import (
	"net/netip"
	"testing"
)

func TestNewNetworkInterface_UnknownNameOrIP(t *testing.T) {
	_, err := NewNetworkInterface("this-interface-does-not-exist", false, false)
	if err == nil {
		t.Fatal("expected an error for an unknown interface name, got nil")
	}
}

func TestNewNetworkInterface_IPNotAssignedToAnyInterface(t *testing.T) {
	_, err := NewNetworkInterface("203.0.113.1", false, false)
	if err == nil {
		t.Fatal("expected an error for an IP not assigned to any local interface, got nil")
	}
}

func TestNewNetworkInterface_Loopback(t *testing.T) {
	ni, err := NewNetworkInterface("127.0.0.1", false, false)
	if err != nil {
		t.Fatalf("NewNetworkInterface(127.0.0.1) error = %v", err)
	}

	if !ni.Use {
		t.Error("Use = false, want true")
	}
	if ni.SourceIPv4 != netip.MustParseAddr("127.0.0.1") {
		t.Errorf("SourceIPv4 = %v, want 127.0.0.1", ni.SourceIPv4)
	}
	if ni.SourceIPv6.IsValid() {
		t.Errorf("SourceIPv6 = %v, want none for an IPv4 literal", ni.SourceIPv6)
	}
}

// An IPv4 address written the IPv6 way is still an IPv4 source address.
func TestNewNetworkInterface_IPv4MappedLiteral(t *testing.T) {
	ni, err := NewNetworkInterface("::ffff:127.0.0.1", false, false)
	if err != nil {
		t.Fatalf("NewNetworkInterface(::ffff:127.0.0.1) error = %v", err)
	}

	if ni.SourceIPv4 != netip.MustParseAddr("127.0.0.1") || ni.SourceIPv6.IsValid() {
		t.Errorf("got IPv4 = %v and IPv6 = %v, want only the IPv4 address 127.0.0.1", ni.SourceIPv4, ni.SourceIPv6)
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
