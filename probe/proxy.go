package probe

import (
	"bufio"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"syscall"

	"github.com/pouriyajamshidi/tcping/v3/internal/version"
	"github.com/pouriyajamshidi/tcping/v3/stats"
)

// proxyConnectError says that the probe never got as far as the proxy, so the
// failure tells nothing about the target. It is not wrapped, so a refusal or
// a timeout here is not reported as if it came from the target.
func proxyConnectError(err error) error {
	return fmt.Errorf("could not connect to the proxy: %s", failureReason(err))
}

// proxyHangUpError names the proxy when it closed the connection instead of
// answering, which is a bare "EOF" or "connection reset" otherwise. Any other
// error comes back as it is.
func proxyHangUpError(err error) error {
	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) ||
		errors.Is(err, syscall.EPIPE) || failureReason(err) == stats.FailureReset ||
		// Go's HTTP client says this when the proxy was quicker to hang up
		// than we were to send the request. It has no error value to check.
		strings.HasSuffix(err.Error(), "server closed idle connection") {
		return errors.New("the proxy closed the connection")
	}

	return err
}

// socks5Error names the proxy in an error from Go's own SOCKS5 client, which
// HTTP probes use. Any other error comes back as it is. So does a timeout, as
// the proxy may have been waiting for the target.
func socks5Error(err error) error {
	var opErr *net.OpError
	if !errors.As(err, &opErr) || opErr.Op != "socks connect" || opErr.Timeout() {
		return err
	}

	if hangUp := proxyHangUpError(opErr); hangUp != error(opErr) {
		return hangUp
	}

	// Go puts "unknown error" in front of the reasons it does know.
	reason := strings.TrimPrefix(failureReason(opErr), "unknown error ")

	return fmt.Errorf("the SOCKS5 proxy could not connect: %s", reason)
}

// httpConnect asks an HTTP proxy to open a connection to target, which is
// what a CONNECT request is for. Any answer but a 2xx means it did not.
func httpConnect(conn net.Conn, target string, user *url.Userinfo) error {
	req := &http.Request{
		Method: http.MethodConnect,
		URL:    &url.URL{Opaque: target},
		Host:   target,
		Header: http.Header{"User-Agent": {version.UserAgent}},
	}

	if user != nil {
		password, _ := user.Password()
		credentials := base64.StdEncoding.EncodeToString([]byte(user.Username() + ":" + password))
		req.Header.Set("Proxy-Authorization", "Basic "+credentials)
	}

	if err := req.Write(conn); err != nil {
		return err
	}

	resp, err := http.ReadResponse(bufio.NewReader(conn), req)
	if err != nil {
		return err
	}
	_ = resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return fmt.Errorf("the proxy answered %s", resp.Status)
	}

	return nil
}

// socks5Connect asks a SOCKS5 proxy to open a connection to host:port, the
// way RFC 1928 describes it. When the proxy URL has a user, the proxy may
// ask for that login (RFC 1929) or let us in without one. A hostname is
// handed to the proxy as it is, so the proxy looks it up on its own.
func socks5Connect(conn net.Conn, host string, port uint16, user *url.Userinfo) error {
	// The greeting is the version and the login methods we offer, with
	// their count in front. 0x00 is no login, 0x02 a username and a
	// password.
	greeting := []byte{5, 1, 0x00}
	if user != nil {
		greeting = []byte{5, 2, 0x00, 0x02}
	}

	if _, err := conn.Write(greeting); err != nil {
		return err
	}

	// The proxy answers with the method it picked.
	reply := make([]byte, 2)
	if _, err := io.ReadFull(conn, reply); err != nil {
		return err
	}
	accepted := reply[1] == 0x00 || (reply[1] == 0x02 && user != nil)
	if reply[0] != 5 || !accepted {
		return errors.New("the SOCKS5 proxy does not accept our login methods")
	}

	if reply[1] == 0x02 {
		password, _ := user.Password()
		if len(user.Username()) > 255 || len(password) > 255 {
			return errors.New("the SOCKS5 username and password can be 255 bytes at most")
		}

		login := []byte{1, byte(len(user.Username()))}
		login = append(login, user.Username()...)
		login = append(login, byte(len(password)))
		login = append(login, password...)

		if _, err := conn.Write(login); err != nil {
			return err
		}
		if _, err := io.ReadFull(conn, reply); err != nil {
			return err
		}
		if reply[1] != 0 {
			return errors.New("the SOCKS5 proxy refused the login")
		}
	}

	// The request is the version, CONNECT, a reserved byte, then the address
	// with its type in front: 1 for IPv4, 4 for IPv6, 3 for a hostname.
	request := []byte{5, 1, 0}

	ip, err := netip.ParseAddr(host)
	switch {
	case err == nil && ip.Is4():
		request = append(request, 1)
		request = append(request, ip.AsSlice()...)
	case err == nil:
		request = append(request, 4)
		request = append(request, ip.AsSlice()...)
	case len(host) > 255:
		return errors.New("the hostname is too long for a SOCKS5 proxy")
	default:
		request = append(request, 3, byte(len(host)))
		request = append(request, host...)
	}

	request = binary.BigEndian.AppendUint16(request, port)

	if _, err := conn.Write(request); err != nil {
		return err
	}

	// The reply starts with the version and the result. The address the
	// proxy connected from follows, but we hang up straight away, so it is
	// left unread.
	header := make([]byte, 2)
	if _, err := io.ReadFull(conn, header); err != nil {
		return err
	}
	if header[1] != 0 {
		return fmt.Errorf("the SOCKS5 proxy could not connect, reply code %d", header[1])
	}

	return nil
}
