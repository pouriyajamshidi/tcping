package cli

import (
	"fmt"
	"testing"

	"github.com/pouriyajamshidi/tcping/v3/config"
)

// The targets that are refused are in TestProcessUserInputRejectsBadTargets.
func TestParseTarget(t *testing.T) {
	tests := []struct {
		name         string
		args         []string
		wantHostname string
		wantPort     string
		wantProtocol config.Protocol
		wantURL      string
	}{
		{
			name:         "host and port stays TCP",
			args:         []string{"example.com", "8080"},
			wantHostname: "example.com",
			wantPort:     "8080",
			wantProtocol: config.TCP,
		},
		{
			name:         "host:port stays TCP",
			args:         []string{"example.com:8080"},
			wantHostname: "example.com",
			wantPort:     "8080",
			wantProtocol: config.TCP,
		},
		{
			name:         "IPv6 with brackets and port",
			args:         []string{"[2001:db8::1]:8080"},
			wantHostname: "2001:db8::1",
			wantPort:     "8080",
			wantProtocol: config.TCP,
		},
		{
			name:         "IPv6 with brackets, a zone and a port",
			args:         []string{"[fe80::1%eth0]:22"},
			wantHostname: "fe80::1%eth0",
			wantPort:     "22",
			wantProtocol: config.TCP,
		},
		{
			name:         "bracketed IPv6 and a port argument",
			args:         []string{"[::1]", "80"},
			wantHostname: "::1",
			wantPort:     "80",
			wantProtocol: config.TCP,
		},
		{
			name:         "bare IPv6 and a port argument",
			args:         []string{"2001:db8::1", "80"},
			wantHostname: "2001:db8::1",
			wantPort:     "80",
			wantProtocol: config.TCP,
		},
		{
			name:         "host:port with empty port",
			args:         []string{"example.com:"},
			wantHostname: "example.com",
			wantPort:     "",
			wantProtocol: config.TCP,
		},
		{
			name:         "host:port with empty host",
			args:         []string{":8080"},
			wantHostname: "",
			wantPort:     "8080",
			wantProtocol: config.TCP,
		},
		{
			name:         "empty string argument",
			args:         []string{""},
			wantHostname: "",
			wantPort:     "",
			wantProtocol: config.TCP,
		},
		{
			name:         "http URL defaults to port 80",
			args:         []string{"http://example.com"},
			wantHostname: "example.com",
			wantPort:     "80",
			wantProtocol: config.HTTP,
			wantURL:      "http://example.com",
		},
		{
			name:         "https URL defaults to port 443 and keeps its path",
			args:         []string{"https://example.com/health"},
			wantHostname: "example.com",
			wantPort:     "443",
			wantProtocol: config.HTTPS,
			wantURL:      "https://example.com/health",
		},
		{
			name:         "a port in the URL wins over the default",
			args:         []string{"https://example.com:8443/live"},
			wantHostname: "example.com",
			wantPort:     "8443",
			wantProtocol: config.HTTPS,
			wantURL:      "https://example.com:8443/live",
		},
		{
			name:         "a trailing port argument wins over the URL",
			args:         []string{"https://example.com:8443", "9443"},
			wantHostname: "example.com",
			wantPort:     "9443",
			wantProtocol: config.HTTPS,
			wantURL:      "https://example.com:9443",
		},
		{
			name:         "the default port is left out of the Host header",
			args:         []string{"https://example.com", "443"},
			wantHostname: "example.com",
			wantPort:     "443",
			wantProtocol: config.HTTPS,
			wantURL:      "https://example.com",
		},
		{
			name:         "IPv6 URL",
			args:         []string{"https://[2606:4700::1]:8443/"},
			wantHostname: "2606:4700::1",
			wantPort:     "8443",
			wantProtocol: config.HTTPS,
			wantURL:      "https://[2606:4700::1]:8443/",
		},
		{
			name:         "IPv6 https URL with default port",
			args:         []string{"https://[::1]/"},
			wantHostname: "::1",
			wantPort:     "443",
			wantProtocol: config.HTTPS,
			wantURL:      "https://[::1]/",
		},
		{
			name:         "IPv6 http URL with embedded port overridden by trailing default port",
			args:         []string{"http://[2606:4700::1]:8080/", "80"},
			wantHostname: "2606:4700::1",
			wantPort:     "80",
			wantProtocol: config.HTTP,
			wantURL:      "http://[2606:4700::1]/",
		},
		{
			name:         "udp URL with a port in it",
			args:         []string{"udp://example.com:53"},
			wantHostname: "example.com",
			wantPort:     "53",
			wantProtocol: config.UDP,
		},
		{
			name:         "udp URL with a trailing port argument",
			args:         []string{"udp://example.com", "9999"},
			wantHostname: "example.com",
			wantPort:     "9999",
			wantProtocol: config.UDP,
		},
		{
			name:         "udp has no default port",
			args:         []string{"udp://example.com"},
			wantHostname: "example.com",
			wantPort:     "",
			wantProtocol: config.UDP,
		},
		{
			name:         "tcp URL with a port in it",
			args:         []string{"tcp://example.com:443"},
			wantHostname: "example.com",
			wantPort:     "443",
			wantProtocol: config.TCP,
		},
		{
			name:         "tcp URL with a trailing port argument",
			args:         []string{"tcp://example.com", "8080"},
			wantHostname: "example.com",
			wantPort:     "8080",
			wantProtocol: config.TCP,
		},
		{
			name:         "tcp has no default port",
			args:         []string{"tcp://example.com"},
			wantHostname: "example.com",
			wantPort:     "",
			wantProtocol: config.TCP,
		},
		{
			name:         "IPv6 tcp URL",
			args:         []string{"tcp://[2001:db8::1]:443"},
			wantHostname: "2001:db8::1",
			wantPort:     "443",
			wantProtocol: config.TCP,
		},
		{
			name:         "IPv6 udp URL with a trailing port argument",
			args:         []string{"udp://[::1]", "18081"},
			wantHostname: "::1",
			wantPort:     "18081",
			wantProtocol: config.UDP,
		},
		{
			name:         "IPv6 tcp URL with a zone",
			args:         []string{"tcp://[fe80::1%25eth0]:53"},
			wantHostname: "fe80::1%eth0",
			wantPort:     "53",
			wantProtocol: config.TCP,
		},
		{
			name:         "IPv4 tcp URL with a port in it",
			args:         []string{"tcp://192.168.1.1:443"},
			wantHostname: "192.168.1.1",
			wantPort:     "443",
			wantProtocol: config.TCP,
		},
		{
			name:         "http URL in upper case",
			args:         []string{"HTTP://example.com/Health"},
			wantHostname: "example.com",
			wantPort:     "80",
			wantProtocol: config.HTTP,
			wantURL:      "http://example.com/Health",
		},
		{
			name:         "https URL in mixed case with a port argument",
			args:         []string{"Https://example.com", "8443"},
			wantHostname: "example.com",
			wantPort:     "8443",
			wantProtocol: config.HTTPS,
			wantURL:      "https://example.com:8443",
		},
		{
			name:         "tcp URL in mixed case",
			args:         []string{"Tcp://example.com:80"},
			wantHostname: "example.com",
			wantPort:     "80",
			wantProtocol: config.TCP,
		},
		{
			name:         "udp URL in upper case",
			args:         []string{"UDP://example.com", "53"},
			wantHostname: "example.com",
			wantPort:     "53",
			wantProtocol: config.UDP,
		},
		{
			name:         "colons in the login, path and query are left alone",
			args:         []string{"http://user:a:b@example.com:8080/a@::1?q=::1#::1"},
			wantHostname: "example.com",
			wantPort:     "8080",
			wantProtocol: config.HTTP,
			wantURL:      "http://user:a%3Ab@example.com:8080/a@::1?q=::1#::1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseTarget(tt.args)
			if err != nil {
				t.Fatalf("parseTarget(%v) returned an unexpected error: %v", tt.args, err)
			}

			if got.hostname != tt.wantHostname || got.port != tt.wantPort ||
				got.protocol != tt.wantProtocol || got.url != tt.wantURL {
				t.Errorf("parseTarget(%v) = (%q, %q, %q, %q), want (%q, %q, %q, %q)",
					tt.args, got.hostname, got.port, got.protocol, got.url,
					tt.wantHostname, tt.wantPort, tt.wantProtocol, tt.wantURL)
			}
		})
	}
}

func TestParseTarget_IPv6WithoutBrackets(t *testing.T) {
	hosts := []string{
		"::1",
		"::1:53",
		"::1:18081", // Too long for an address, so only the part before the port is one.
		"fe80::1%eth0",
		"user:pass@::1",
		"::1/path",
	}

	for _, scheme := range []string{"tcp", "udp", "http", "https"} {
		for _, host := range hosts {
			rawURL := scheme + "://" + host
			t.Run(rawURL, func(t *testing.T) {
				want := fmt.Sprintf(`invalid URL %q, an IPv6 address needs brackets, like "%s://[::1]" or "%s://[::1]:53"`, rawURL, scheme, scheme)

				_, err := parseTarget([]string{rawURL, "18081"})
				if err == nil || err.Error() != want {
					t.Errorf("parseTarget(%q) error = %v, want %s", rawURL, err, want)
				}
			})
		}
	}
}

func TestConvertAndValidatePort(t *testing.T) {
	tests := []struct {
		name    string
		port    string
		want    uint16
		wantErr bool
	}{
		{
			name: "lowest valid port",
			port: "1",
			want: 1,
		},
		{
			name: "highest valid port",
			port: "65535",
			want: 65535,
		},
		{
			name:    "zero is not a usable port",
			port:    "0",
			wantErr: true,
		},
		{
			name:    "one past the highest port",
			port:    "65536",
			wantErr: true,
		},
		{
			name:    "negative",
			port:    "-1",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := convertAndValidatePort(tt.port)

			if tt.wantErr {
				if err == nil {
					t.Fatalf("convertAndValidatePort(%q) = %d, want an error", tt.port, got)
				}
				return
			}

			if err != nil {
				t.Fatalf("convertAndValidatePort(%q) returned an unexpected error: %v", tt.port, err)
			}

			if got != tt.want {
				t.Errorf("convertAndValidatePort(%q) = %d, want %d", tt.port, got, tt.want)
			}
		})
	}
}
