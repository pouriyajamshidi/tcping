package printers

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"time"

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

		stream, err = newJSONStreamWriter(cfg.JSONURL, cfg.MaxUnsent)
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

// jsonEvent is the outer object of every event. The source names the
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

// The latency is a pointer so a 0 is still printed. It is only left out when
// the probe failed.
type jsonProbe struct {
	Hostname    string   `json:"hostname,omitempty"`
	IP          string   `json:"ipAddress,omitempty"`
	Port        uint16   `json:"port"`
	Protocol    string   `json:"protocol"`
	Success     bool     `json:"success"`
	Latency     *float64 `json:"latency,omitempty"`
	Source      string   `json:"sourceAddress,omitempty"`
	Connections uint     `json:"connections"`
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
		ConnectMs:  stats.FormatMs(s.HTTP.ConnectDuration),
		TTFBMs:     stats.FormatMs(s.HTTP.TimeToFirstByte),
	}

	if s.HTTP.TLSVersion != "" {
		h.TLSVersion = s.HTTP.TLSVersion
		h.TLSCipherSuite = s.HTTP.TLSCipherSuite
		h.CertExpiry = s.CertExpiryStr()
		h.TLSMs = stats.FormatMs(s.HTTP.TLSDuration)
	}

	if s.HTTP.BodyRead {
		h.DownloadMs = stats.FormatMs(s.HTTP.DownloadDuration)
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

// The latencies are pointers so a 0 is still printed. They are only left out
// when there was no reply at all.
type jsonStatistics struct {
	Hostname                string               `json:"hostname,omitempty"`
	IP                      string               `json:"ipAddress,omitempty"`
	Port                    uint16               `json:"port"`
	Protocol                string               `json:"protocol"`
	TotalProbes             uint                 `json:"totalProbes"`
	SuccessfulProbes        uint                 `json:"successfulProbes"`
	UnsuccessfulProbes      uint                 `json:"unsuccessfulProbes"`
	Outages                 uint                 `json:"outages"`
	PacketLoss              float64              `json:"packetLossPercent"`
	LastSuccessfulProbe     string               `json:"lastSuccessfulProbe,omitempty"`
	LastUnsuccessfulProbe   string               `json:"lastUnsuccessfulProbe,omitempty"`
	TotalUptime             string               `json:"totalUptime"`
	TotalDowntime           string               `json:"totalDowntime"`
	LongestUptime           string               `json:"longestUptime,omitempty"`
	LongestDowntime         string               `json:"longestDowntime,omitempty"`
	HostnameResolveRetries  uint                 `json:"hostnameResolveRetries,omitempty"`
	HostnameResolveFailures uint                 `json:"hostnameResolveFailures,omitempty"`
	HostnameChanges         []jsonHostnameChange `json:"hostnameChanges,omitempty"`
	LatencyMin              *float64             `json:"latencyMin,omitempty"`
	LatencyAvg              *float64             `json:"latencyAvg,omitempty"`
	LatencyMax              *float64             `json:"latencyMax,omitempty"`
	LatencyStdDev           *float64             `json:"latencyStdDev,omitempty"`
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
		Protocol: string(s.Protocol),
		Proxy:    s.Proxy,
	}
	if s.HostnameResolved() {
		start.NameResolutionDuration = stats.FormatMs(s.NameResolutionDuration)
	}
	p.encode("start", start)
}

// PrintNameResolutionDuration emits how long a hostname resolution retry
// took.
func (p *JSONPrinter) PrintNameResolutionDuration(s *stats.Statistics) {
	p.encode("nameResolution", jsonNameResolution{
		DurationMs: stats.FormatMs(s.NameResolutionDuration),
	})
}

// PrintProbeSuccess emits a successful probe.
func (p *JSONPrinter) PrintProbeSuccess(s *stats.Statistics) {
	p.printProbe(s, true)
}

// PrintProbeFailure emits a failed probe.
func (p *JSONPrinter) PrintProbeFailure(s *stats.Statistics) {
	p.printProbe(s, false)
}

func (p *JSONPrinter) printProbe(s *stats.Statistics, succeeded bool) {
	hostname := s.Hostname
	if s.DestIsIP {
		hostname = ""
	}

	data := jsonProbe{
		Hostname: hostname,
		IP:       s.IPStr(),
		Port:     s.Port,
		Protocol: string(s.Protocol),
		Success:  succeeded,
		HTTP:     newJSONHTTP(s),
		UDP:      newJSONUDP(s),
	}

	if succeeded {
		data.Latency = new(rttOf(s.LatestRTT))
		data.Connections = s.OngoingSuccessfulProbes
		if s.EndedDowntime != 0 {
			data.EndedDowntime = stats.FormatDuration(s.EndedDowntime)
		}
	} else {
		data.Connections = s.OngoingUnsuccessfulProbes
		data.Reason = s.FailureReason
		if s.EndedUptime != 0 {
			data.EndedUptime = stats.FormatDuration(s.EndedUptime)
		}
	}

	if s.ResolvedThisProbe {
		data.NameResolutionDuration = stats.FormatMs(s.NameResolutionDuration)
	}

	if p.cfg.WithTimestamp {
		data.Timestamp = time.Now().Format(time.DateTime)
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
		Protocol:           string(s.Protocol),
		TotalProbes:        s.TotalProbes(),
		SuccessfulProbes:   s.TotalSuccessfulProbes,
		UnsuccessfulProbes: s.TotalUnsuccessfulProbes,
		Outages:            s.TotalOutages,
		PacketLoss:         packetLossOf(s.PacketLoss()),
		TotalUptime:        stats.FormatDuration(s.TotalUptime),
		TotalDowntime:      stats.FormatDuration(s.TotalDowntime),
		StartTime:          s.StartTime.Format(time.DateTime),
		Duration:           s.RuntimeDuration(),
	}

	if !s.LastSuccessfulProbe.IsZero() {
		data.LastSuccessfulProbe = s.LastSuccessfulProbe.Format(time.DateTime)
	}

	if !s.LastUnsuccessfulProbe.IsZero() {
		data.LastUnsuccessfulProbe = s.LastUnsuccessfulProbe.Format(time.DateTime)
	}

	if s.LongestUptime.Duration != 0 {
		data.LongestUptime = stats.FormatDuration(s.LongestUptime.Duration)
	}

	if s.LongestDowntime.Duration != 0 {
		data.LongestDowntime = stats.FormatDuration(s.LongestDowntime.Duration)
	}

	if s.HostnameResolved() {
		data.HostnameResolveRetries = s.RetriedHostnameLookups
		data.HostnameResolveFailures = s.FailedHostnameLookups

		if len(s.HostnameChanges) > 1 {
			for _, change := range s.HostnameChanges {
				data.HostnameChanges = append(data.HostnameChanges, jsonHostnameChange{
					Addr:       change.Addr.String(),
					When:       change.When.Format(time.DateTime),
					DurationMs: stats.FormatMs(change.Duration),
				})
			}
		}
	}

	if s.TotalSuccessfulProbes > 0 {
		data.LatencyMin = new(rttOf(s.RTTResults.Min))
		data.LatencyAvg = new(rttOf(s.RTTResults.Average))
		data.LatencyMax = new(rttOf(s.RTTResults.Max))
		data.LatencyStdDev = new(rttOf(s.RTTResults.StdDev))
	}

	if !s.EndTime.IsZero() {
		data.EndTime = s.EndTime.Format(time.DateTime)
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
// event still waiting.
func (p *JSONPrinter) Shutdown(s *stats.Statistics) {
	if !p.cfg.OmitStatistics {
		p.PrintStatistics(s)
	}

	if p.stream != nil {
		p.stream.close()
	}
}
