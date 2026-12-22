package printers

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/pouriyajamshidi/tcping/v3/stats"
)

// JSONPrinter writes one JSON event per line, for piping a run into
// another program.
type JSONPrinter struct {
	encoder *json.Encoder
	// Where the events go when an address was given. Nil when they are
	// printed.
	stream *jsonStreamWriter
	cfg    Config
}

// NewJSONPrinter creates a JSON printer writing to the destination in cfg:
// an HTTP server when one was given, the terminal otherwise.
func NewJSONPrinter(cfg Config) (*JSONPrinter, error) {
	var writer io.Writer = os.Stdout

	var stream *jsonStreamWriter
	if cfg.JSONURL != "" {
		var err error

		stream, err = newJSONStreamWriter(cfg.JSONURL)
		if err != nil {
			return nil, err
		}

		writer = stream
	}

	encoder := json.NewEncoder(writer)

	if cfg.PrettyJSON {
		encoder.SetIndent("", "\t")
	}

	return &JSONPrinter{encoder: encoder, stream: stream, cfg: cfg}, nil
}

// jsonEvent is the envelope every event comes in. The source names the
// machine that did the probing, so that a collector taking events from
// several of them can tell whose run it is looking at. It is on every event
// rather than only on the first, because each one is read on its own.
type jsonEvent struct {
	Type   string `json:"type"`
	Source string `json:"source,omitempty"`
	Data   any    `json:"data,omitempty"`
}

type jsonStart struct {
	Hostname               string `json:"hostname"`
	Port                   uint16 `json:"port"`
	Protocol               string `json:"protocol"`
	Proxy                  string `json:"proxy,omitempty"`
	NameResolutionDuration string `json:"nameResolutionDurationMs,omitempty"`
}

type jsonProbe struct {
	Hostname    string  `json:"hostname,omitempty"`
	IP          string  `json:"ipAddress,omitempty"`
	Port        uint16  `json:"port"`
	Success     bool    `json:"success"`
	Latency     float32 `json:"latency,omitempty"`
	Source      string  `json:"sourceAddress,omitempty"`
	Connections uint    `json:"connections"`
	// How long the target had been up, or down, when this probe ended it.
	// Left out of every probe that ended neither, which is most of them.
	EndedUptime   string `json:"endedUptime,omitempty"`
	EndedDowntime string `json:"endedDowntime,omitempty"`
	// Only with --resolve-every-probe.
	NameResolutionDuration string `json:"nameResolutionDurationMs,omitempty"`
	// Why the probe failed, e.g. "certificate expired". Left out of every
	// successful probe.
	Reason    string    `json:"reason,omitempty"`
	Timestamp string    `json:"timestamp,omitempty"`
	HTTP      *jsonHTTP `json:"http,omitempty"`
	UDP       *jsonUDP  `json:"udp,omitempty"`
}

// jsonUDP is attached to a probe only when the target is UDP, so the output
// of the other probe types is unchanged. It is what tells a reply apart from
// a refusal and from silence, which for UDP is the whole story.
type jsonUDP struct {
	ProbeNumber uint64 `json:"probeNumber"`
	Rejected    bool   `json:"rejected"`
	Echoed      bool   `json:"echoed"`
	ReplyBytes  int    `json:"replyBytes"`
}

func newJSONUDP(s *stats.Statistics) *jsonUDP {
	if !s.IsUDP() {
		return nil
	}

	return &jsonUDP{
		ProbeNumber: s.UDP.ProbeNumber,
		Rejected:    s.UDP.Rejected,
		Echoed:      s.UDP.Echoed,
		ReplyBytes:  s.UDP.ReplySize,
	}
}

// jsonHTTP is attached to a probe only when the target is HTTP(S) and the
// server actually responded, so TCP output is unchanged.
type jsonHTTP struct {
	StatusCode     int    `json:"statusCode"`
	Status         string `json:"status"`
	Version        string `json:"version"`
	TLSVersion     string `json:"tlsVersion,omitempty"`
	TLSCipherSuite string `json:"tlsCipherSuite,omitempty"`
	CertExpiry     string `json:"certificateExpiry,omitempty"`
	ConnectMs      string `json:"connectMs"`
	TLSMs          string `json:"tlsHandshakeMs,omitempty"`
	TTFBMs         string `json:"timeToFirstByteMs"`

	// Only with --full-page. The size is a pointer so an empty page still
	// says 0 instead of leaving the field out.
	DownloadMs string `json:"downloadMs,omitempty"`
	PageBytes  *int64 `json:"pageBytes,omitempty"`
}

func newJSONHTTP(s *stats.Statistics) *jsonHTTP {
	if !s.IsHTTP() || !s.HasHTTPResponse() {
		return nil
	}

	h := &jsonHTTP{
		StatusCode: s.HTTP.StatusCode,
		Status:     s.HTTP.Status,
		Version:    s.HTTP.Proto,
		ConnectMs:  s.ConnectDurationStr(),
		TTFBMs:     s.TimeToFirstByteStr(),
	}

	if s.HTTP.TLSVersion != "" {
		h.TLSVersion = s.HTTP.TLSVersion
		h.TLSCipherSuite = s.HTTP.TLSCipherSuite
		h.CertExpiry = s.CertExpiryStr()
		h.TLSMs = s.TLSDurationStr()
	}

	if s.HTTP.BodyRead {
		h.DownloadMs = s.DownloadDurationStr()
		pageBytes := s.HTTP.BodySize
		h.PageBytes = &pageBytes
	}

	return h
}

type jsonRetry struct {
	Hostname string `json:"hostname"`
}

type jsonNameResolution struct {
	DurationMs string `json:"durationMs"`
}

type jsonError struct {
	Message string `json:"message"`
}

type jsonHostnameChange struct {
	Addr       string `json:"addr"`
	When       string `json:"when"`
	DurationMs string `json:"durationMs"`
}

type jsonStatistics struct {
	Hostname                string               `json:"hostname,omitempty"`
	IP                      string               `json:"ipAddress,omitempty"`
	Port                    uint16               `json:"port"`
	Protocol                string               `json:"protocol"`
	TotalProbes             uint                 `json:"totalProbes"`
	SuccessfulProbes        uint                 `json:"successfulProbes"`
	UnsuccessfulProbes      uint                 `json:"unsuccessfulProbes"`
	Outages                 uint                 `json:"outages"`
	PacketLoss              float32              `json:"packetLossPercent"`
	LastSuccessfulProbe     string               `json:"lastSuccessfulProbe,omitempty"`
	LastUnsuccessfulProbe   string               `json:"lastUnsuccessfulProbe,omitempty"`
	TotalUptime             string               `json:"totalUptime"`
	TotalDowntime           string               `json:"totalDowntime"`
	LongestUptime           string               `json:"longestUptime,omitempty"`
	LongestDowntime         string               `json:"longestDowntime,omitempty"`
	HostnameResolveRetries  uint                 `json:"hostnameResolveRetries,omitempty"`
	HostnameResolveFailures uint                 `json:"hostnameResolveFailures,omitempty"`
	HostnameChanges         []jsonHostnameChange `json:"hostnameChanges,omitempty"`
	LatencyMin              float32              `json:"latencyMin,omitempty"`
	LatencyAvg              float32              `json:"latencyAvg,omitempty"`
	LatencyMax              float32              `json:"latencyMax,omitempty"`
	LatencyStdDev           float32              `json:"latencyStdDev,omitempty"`
	StartTime               string               `json:"startTime"`
	EndTime                 string               `json:"endTime,omitempty"`
	Duration                string               `json:"duration"`
}

func (p *JSONPrinter) encode(event string, data any) {
	_ = p.encoder.Encode(jsonEvent{
		Type:   event,
		Source: p.cfg.SourceLabel,
		Data:   data,
	})
}

// PrintStart emits the event that opens a run.
func (p *JSONPrinter) PrintStart(s *stats.Statistics) {
	start := jsonStart{
		Hostname: s.Hostname,
		Port:     s.Port,
		Protocol: s.ProtocolStr(),
		Proxy:    s.Proxy,
	}
	if s.HostnameResolved() {
		start.NameResolutionDuration = s.NameResolutionDurationStr()
	}
	p.encode("start", start)
}

// PrintNameResolutionDuration emits how long a hostname resolution retry
// took.
func (p *JSONPrinter) PrintNameResolutionDuration(s *stats.Statistics) {
	p.encode("nameResolution", jsonNameResolution{
		DurationMs: s.NameResolutionDurationStr(),
	})
}

// PrintProbeSuccess emits a successful probe.
func (p *JSONPrinter) PrintProbeSuccess(s *stats.Statistics) {
	hostname := s.Hostname
	if s.DestIsIP {
		hostname = ""
	}

	data := jsonProbe{
		Hostname:    hostname,
		IP:          s.IPStr(),
		Port:        s.Port,
		Success:     true,
		Latency:     float32(rttOf(s.LatestRTT)),
		Connections: s.OngoingSuccessfulProbes,
		HTTP:        newJSONHTTP(s),
		UDP:         newJSONUDP(s),
	}

	if s.EndedDowntime != 0 {
		data.EndedDowntime = s.EndedDowntimeDuration()
	}

	if s.ResolvedThisProbe {
		data.NameResolutionDuration = s.NameResolutionDurationStr()
	}

	if p.cfg.WithTimestamp {
		data.Timestamp = s.CurrentTimestamp()
	}

	if p.cfg.WithSourceAddress && s.SourceAddr() != "" {
		data.Source = s.SourceAddr()
	}

	p.encode("probe", data)
}

// PrintProbeFailure emits a failed probe.
func (p *JSONPrinter) PrintProbeFailure(s *stats.Statistics) {
	hostname := s.Hostname
	if s.DestIsIP {
		hostname = ""
	}

	data := jsonProbe{
		Hostname:    hostname,
		IP:          s.IPStr(),
		Port:        s.Port,
		Success:     false,
		Connections: s.OngoingUnsuccessfulProbes,
		Reason:      s.FailureReason,
		HTTP:        newJSONHTTP(s),
		UDP:         newJSONUDP(s),
	}

	if s.EndedUptime != 0 {
		data.EndedUptime = s.EndedUptimeDuration()
	}

	if s.ResolvedThisProbe {
		data.NameResolutionDuration = s.NameResolutionDurationStr()
	}

	if p.cfg.WithTimestamp {
		data.Timestamp = s.CurrentTimestamp()
	}

	if p.cfg.WithSourceAddress && s.SourceAddr() != "" {
		data.Source = s.SourceAddr()
	}

	p.encode("probe", data)
}

// PrintStatistics emits the summary of the run so far.
func (p *JSONPrinter) PrintStatistics(s *stats.Statistics) {
	hostname := s.Hostname
	if s.DestIsIP {
		hostname = ""
	}

	data := jsonStatistics{
		Hostname:           hostname,
		IP:                 s.IPStr(),
		Port:               s.Port,
		Protocol:           s.ProtocolStr(),
		TotalProbes:        s.TotalProbes(),
		SuccessfulProbes:   s.TotalSuccessfulProbes,
		UnsuccessfulProbes: s.TotalUnsuccessfulProbes,
		Outages:            s.TotalOutages,
		PacketLoss:         s.PacketLoss(),
		TotalUptime:        s.TotalUptimeDuration(),
		TotalDowntime:      s.TotalDowntimeDuration(),
		StartTime:          s.StartTimeFormatted(),
		Duration:           s.RuntimeDuration(),
	}

	if !s.LastSuccessfulProbe.IsZero() {
		data.LastSuccessfulProbe = s.LastSuccessfulProbeFormatted()
	}

	if !s.LastUnsuccessfulProbe.IsZero() {
		data.LastUnsuccessfulProbe = s.LastUnsuccessfulProbeFormatted()
	}

	if s.LongestUptime.Duration != 0 {
		data.LongestUptime = s.LongestUptimeDuration()
	}

	if s.LongestDowntime.Duration != 0 {
		data.LongestDowntime = s.LongestDowntimeDuration()
	}

	if s.HostnameResolved() {
		data.HostnameResolveRetries = s.RetriedHostnameLookups
		data.HostnameResolveFailures = s.FailedHostnameLookups

		if len(s.HostnameChanges) > 1 {
			for _, change := range s.HostnameChanges {
				data.HostnameChanges = append(data.HostnameChanges, jsonHostnameChange{
					Addr:       change.Addr.String(),
					When:       change.WhenFormatted(),
					DurationMs: change.DurationStr(),
				})
			}
		}
	}

	if s.TotalSuccessfulProbes > 0 {
		data.LatencyMin = s.RTTResults.Min
		data.LatencyAvg = s.RTTResults.Average
		data.LatencyMax = s.RTTResults.Max
		data.LatencyStdDev = s.RTTResults.StdDev
	}

	if !s.EndTime.IsZero() {
		data.EndTime = s.EndTimeFormatted()
	}

	p.encode("statistics", data)
}

// PrintRetryingToResolve emits the hostname being looked up again.
func (p *JSONPrinter) PrintRetryingToResolve(hostname string) {
	p.encode("retry", jsonRetry{
		Hostname: hostname,
	})
}

// PrintError emits an error as an event, so it stays in the same stream.
func (p *JSONPrinter) PrintError(format string, args ...any) {
	p.encode("error", jsonError{
		Message: fmt.Sprintf(format, args...),
	})
}

// Shutdown prints statistics, and when the events are streamed, POSTs every
// event still waiting. Statistics are already finalized by
// finalizeStatistics by the time this runs. It does not exit the program -
// that decision belongs to the caller, not the printer.
func (p *JSONPrinter) Shutdown(s *stats.Statistics) {
	if !p.cfg.OmitStatistics {
		p.PrintStatistics(s)
	}

	if p.stream != nil {
		p.stream.close()
	}
}
