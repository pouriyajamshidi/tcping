// Package printers holds the places a run's results can go: the terminal,
// with or without color, a JSON, CSV or SQLite file, and the OTLP and
// InfluxDB endpoints. NewPrinter picks one based on the flags given.
package printers

import (
	"fmt"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/pouriyajamshidi/tcping/v3/probe"
	"github.com/pouriyajamshidi/tcping/v3/stats"
)

// NewPrinter creates and returns an appropriate printer based on configuration
func NewPrinter(cfg Config) (probe.Printer, error) {
	switch {
	case cfg.OutputJSON:
		return NewJSONPrinter(cfg)

	case cfg.OutputSQLitePath != "":
		return NewSQLitePrinter(cfg)

	case cfg.OutputCSVPath != "":
		return NewCSVPrinter(cfg)

	case cfg.OTLPURL != "":
		return NewOTLPPrinter(cfg)

	case cfg.InfluxDBURL != "":
		return NewInfluxDBPrinter(cfg)

	default:
		return NewTerminalPrinter(cfg), nil
	}
}

// msOf turns a duration into milliseconds, the unit the rest of tcping
// reports latencies in.
func msOf(d time.Duration) float64 {
	return float64(d) / float64(time.Millisecond)
}

// rttOf widens an RTT to a float64 for the printers that store it as a number.
// Rounding to three decimals, the precision the console printers use, keeps
// the widening from turning 2.1 into 2.0999999046325684.
func rttOf(rtt float32) float64 {
	return math.Round(float64(rtt)*1000) / 1000
}

// packetLossOf does the same for the packet loss, with the two decimals the
// console printers use. Ties go to the even digit because "%.2f" does that too.
//
// The metric printers send the packet loss as it is. On a long run a single
// failed probe can be less than 0.01%, and a dashboard would show it as zero.
func packetLossOf(packetLoss float32) float64 {
	return math.RoundToEven(float64(packetLoss)*100) / 100
}

// viaProxy is the part of the start line that names the proxy the probes go
// through, e.g. " via proxy http://proxy.example.com:3128". It is empty when
// they connect directly.
func viaProxy(s *stats.Statistics) string {
	if s.Proxy == "" {
		return ""
	}

	return " via proxy " + s.Proxy
}

// httpProbeSummary is the short HTTP part of a probe line, e.g. " status=200".
// It is empty for TCP probes and for HTTP probes that never got a response.
func httpProbeSummary(s *stats.Statistics) string {
	if !s.IsHTTP() || !s.HasHTTPResponse() {
		return ""
	}

	return fmt.Sprintf(" status=%d", s.HTTP.StatusCode)
}

// httpProbeDetails is the indented block printed under a probe line when
// verbose is on. It is empty unless this is an HTTP probe that got a
// response. The TLS lines are skipped for plain HTTP.
func httpProbeDetails(s *stats.Statistics, verbose bool) string {
	if !verbose || !s.IsHTTP() || !s.HasHTTPResponse() {
		return ""
	}

	msg := fmt.Sprintf("    %s %s\n", s.HTTP.Proto, s.HTTP.Status)

	if s.HTTP.TLSVersion != "" {
		msg += fmt.Sprintf("    %s %s\n", s.HTTP.TLSVersion, s.HTTP.TLSCipherSuite)
		if s.CertDaysRemaining() < 0 {
			msg += fmt.Sprintf("    certificate expired %s\n", s.CertExpiryStr())
		} else {
			msg += fmt.Sprintf("    certificate expires %s (%d days)\n", s.CertExpiryStr(), s.CertDaysRemaining())
		}
	}

	msg += fmt.Sprintf("    connect=%s ms", stats.FormatMs(s.HTTP.ConnectDuration))
	if s.HTTP.TLSVersion != "" {
		msg += fmt.Sprintf(" tls=%s ms", stats.FormatMs(s.HTTP.TLSDuration))
	}
	msg += fmt.Sprintf(" ttfb=%s ms", stats.FormatMs(s.HTTP.TimeToFirstByte))
	if s.HTTP.BodyRead {
		msg += fmt.Sprintf(" download=%s ms size=%d bytes", stats.FormatMs(s.HTTP.DownloadDuration), s.HTTP.BodySize)
	}
	msg += "\n"

	return msg
}

// probeFailureReason is the part of a failed probe line that says why, e.g.
// " (network unreachable)". A timeout or a refusal is what "No reply" already
// means, and an HTTP status is on the line already, so those add nothing here.
// A 407 is the exception, as its reason says that the proxy sent it.
// UDP still says whether something refused us or nothing answered.
func probeFailureReason(s *stats.Statistics) string {
	if s.HTTP.StatusCode >= http.StatusBadRequest && s.FailureReason == s.HTTP.Status {
		return ""
	}

	switch s.FailureReason {
	case "", stats.FailureTimedOut, stats.FailureRefused:
		return udpProbeFailureReason(s)
	}

	// Only the end is compared, as the certificate can be the proxy's, e.g.
	// "could not connect to the proxy: certificate expired".
	for _, certificate := range []string{stats.FailureCertificateExpired, stats.FailureCertificateWrongName, stats.FailureCertificateUntrusted} {
		if strings.HasSuffix(s.FailureReason, certificate) {
			return fmt.Sprintf(" (%s, --insecure skips this check)", s.FailureReason)
		}
	}

	return fmt.Sprintf(" (%s)", s.FailureReason)
}

// udpProbeFailureReason says what a failed UDP probe actually told us, e.g.
// " (port unreachable)". It is empty for the other probe types.
func udpProbeFailureReason(s *stats.Statistics) string {
	if !s.IsUDP() {
		return ""
	}

	if s.UDP.Rejected {
		return " (port unreachable)"
	}

	// Nothing came back at all. UDP gives us no way to tell an open port
	// that stays quiet from a packet that never arrived.
	return " (port may still be open)"
}

// udpProbeDetails is the indented block printed under a UDP probe line when
// verbose is on. Every probe sends its own number as the payload, so an
// echoed reply names the probe it belongs to and a gap in those numbers is
// exactly which probe was lost.
func udpProbeDetails(s *stats.Statistics, verbose bool) string {
	if !verbose || !s.IsUDP() {
		return ""
	}

	switch {
	case s.UDP.Echoed:
		return fmt.Sprintf("    server echoed back probe %d\n", s.UDP.ProbeNumber)

	case s.UDP.ReplySize > 0:
		return fmt.Sprintf("    reply of %d bytes did not match probe %d\n", s.UDP.ReplySize, s.UDP.ProbeNumber)

	case s.UDP.Rejected:
		return fmt.Sprintf("    probe %d was refused\n", s.UDP.ProbeNumber)

	default:
		return fmt.Sprintf("    probe %d got no reply\n", s.UDP.ProbeNumber)
	}
}
