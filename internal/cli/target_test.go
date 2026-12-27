package cli

import (
	"fmt"
	"testing"

	"github.com/pouriyajamshidi/tcping/v3/config"
)

func TestParseHostPortArgs(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		wantHost string
		wantPort string
		wantErr  bool
	}{
		{
			name:     "traditional format: host port",
			args:     []string{"example.com", "8080"},
			wantHost: "example.com",
			wantPort: "8080",
		},
		{
			name:     "host:port format",
			args:     []string{"example.com:8080"},
			wantHost: "example.com",
			wantPort: "8080",
		},
		{
			name:     "IPv4:port format",
			args:     []string{"192.168.1.1:443"},
			wantHost: "192.168.1.1",
			wantPort: "443",
		},
		{
			name:     "IPv6 with brackets and port",
			args:     []string{"[2001:db8::1]:8080"},
			wantHost: "2001:db8::1",
			wantPort: "8080",
		},
		{
			name:    "IPv6 without brackets and port is ambiguous",
			args:    []string{"2001:db8::1:8080"},
			wantErr: true,
		},
		{
			name:     "localhost:port format",
			args:     []string{"localhost:80"},
			wantHost: "localhost",
			wantPort: "80",
		},
		{
			name:     "IPv6 localhost with brackets",
			args:     []string{"[::1]:22"},
			wantHost: "::1",
			wantPort: "22",
		},
		{
			name:    "IPv6 localhost without brackets is ambiguous",
			args:    []string{"::1:22"},
			wantErr: true,
		},
		{
			name:    "IPv6 without brackets and a port too long to be part of it",
			args:    []string{"::1:18081"},
			wantErr: true,
		},
		{
			name:     "IPv6 with brackets, a zone and a port",
			args:     []string{"[fe80::1%eth0]:22"},
			wantHost: "fe80::1%eth0",
			wantPort: "22",
		},
		{
			name:     "a URL with a scheme we do not handle",
			args:     []string{"ftp://example.com:21"},
			wantHost: "ftp://example.com:21",
			wantPort: "",
		},
		{
			name:     "single argument without colon",
			args:     []string{"example.com"},
			wantHost: "example.com",
			wantPort: "",
		},
		{
			name:    "host:port and a port argument",
			args:    []string{"example.com:443", "80"},
			wantErr: true,
		},
		{
			name:    "bracketed IPv6 with a port and a port argument",
			args:    []string{"[::1]:443", "80"},
			wantErr: true,
		},
		{
			name:     "bracketed IPv6 and a port argument",
			args:     []string{"[::1]", "80"},
			wantHost: "::1",
			wantPort: "80",
		},
		{
			name:     "bare IPv6 and a port argument",
			args:     []string{"2001:db8::1", "80"},
			wantHost: "2001:db8::1",
			wantPort: "80",
		},
		{
			name:     "empty string argument",
			args:     []string{""},
			wantHost: "",
			wantPort: "",
		},
		{
			name:     "host:port with empty port",
			args:     []string{"example.com:"},
			wantHost: "example.com",
			wantPort: "",
		},
		{
			name:     "host:port with empty host",
			args:     []string{":8080"},
			wantHost: "",
			wantPort: "8080",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotHost, gotPort, err := parseHostPortArgs(tt.args)
			if (err != nil) != tt.wantErr {
				t.Fatalf("parseHostPortArgs(%v) error = %v, wantErr %v", tt.args, err, tt.wantErr)
			}
			if gotHost != tt.wantHost || gotPort != tt.wantPort {
				t.Errorf("parseHostPortArgs(%v) = (%q, %q), want (%q, %q)",
					tt.args, gotHost, gotPort, tt.wantHost, tt.wantPort)
			}
		})
	}
}

func TestParseTarget(t *testing.T) {
	tests := []struct {
		name         string
		args         []string
		wantHostname string
		wantPort     string
		wantProtocol config.Protocol
		wantURL      string
		wantErr      bool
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
			name:         "https URL defaults to port 443",
			args:         []string{"https://example.com"},
			wantHostname: "example.com",
			wantPort:     "443",
			wantProtocol: config.HTTPS,
			wantURL:      "https://example.com",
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
			name:         "the path is kept",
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
			name:         "IPv6 http URL with default port",
			args:         []string{"http://[2606:4700::1]/"},
			wantHostname: "2606:4700::1",
			wantPort:     "80",
			wantProtocol: config.HTTP,
			wantURL:      "http://[2606:4700::1]/",
		},
		{
			name:         "IPv6 https URL with trailing default port",
			args:         []string{"https://[::1]/", "443"},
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
			name:         "colons in the login, path and query are left alone",
			args:         []string{"http://user:a:b@example.com:8080/a@::1?q=::1#::1"},
			wantHostname: "example.com",
			wantPort:     "8080",
			wantProtocol: config.HTTP,
			wantURL:      "http://user:a%3Ab@example.com:8080/a@::1?q=::1#::1",
		},
		{
			name:    "a URL without a host is rejected",
			args:    []string{"https://"},
			wantErr: true,
		},
		{
			name:    "a third argument is rejected",
			args:    []string{"example.com", "443", "444"},
			wantErr: true,
		},
		{
			name:    "a third argument after a URL is rejected",
			args:    []string{"https://example.com", "443", "444"},
			wantErr: true,
		},
		{
			name: "no arguments at all",
			args: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseTarget(tt.args)

			if (err != nil) != tt.wantErr {
				t.Fatalf("parseTarget(%v) error = %v, wantErr %v", tt.args, err, tt.wantErr)
			}
			if tt.wantErr {
				return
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
			name: "a common port",
			port: "443",
			want: 443,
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
		{
			name:    "not a number",
			port:    "http",
			wantErr: true,
		},
		{
			name:    "empty",
			port:    "",
			wantErr: true,
		},
		{
			name:    "decimal",
			port:    "443.0",
			wantErr: true,
		},
		{
			name:    "surrounding whitespace is not trimmed for us",
			port:    " 443",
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
