package printers

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/pouriyajamshidi/tcping/v3/stats"
)

const (
	colTimestamp     string = "Timestamp"
	colStatus        string = "Reachable"
	colHostname      string = "Hostname"
	colIP            string = "IP"
	colPort          string = "Port"
	colSourceAddress string = "Source Address"
	colConnection    string = "Connection"
	colLatency       string = "Latency(ms)"
	colFailureReason string = "Failure Reason" // Empty on a successful probe.
	colEndedUptime   string = "Ended Uptime"
	colEndedDowntime string = "Ended Downtime"
	colResolvedIn    string = "Resolved In(ms)" // Only with --resolve-every-probe.
)

// endedPeriods are the two values saying how long the target had been up, or
// down, when this probe ended it. Both are empty on a probe that ended
// neither, which is most of them.
func endedPeriods(s *stats.Statistics) []string {
	uptime := ""
	if s.EndedUptime != 0 {
		uptime = stats.FormatDuration(s.EndedUptime)
	}

	downtime := ""
	if s.EndedDowntime != 0 {
		downtime = stats.FormatDuration(s.EndedDowntime)
	}

	return []string{uptime, downtime}
}

// resolvedIn is how long the lookup made right before this probe took. It is
// empty when that lookup failed or the target is an IP address.
func resolvedIn(s *stats.Statistics) string {
	if !s.ResolvedThisProbe {
		return ""
	}

	return stats.FormatMs(s.NameResolutionDuration)
}

// Extra columns written for HTTP(S) targets only, so a TCP run keeps the
// same CSV shape it has always had.
const (
	colStatusCode  string = "Status Code"
	colHTTPVersion string = "HTTP Version"
	colTLSVersion  string = "TLS Version"
	colCertExpiry  string = "Certificate Expiry"
	colConnectTime string = "Connect(ms)"
	colTLSTime     string = "TLS Handshake(ms)"
	colTTFB        string = "TTFB(ms)"
	colDownload    string = "Download(ms)"     // Empty without --full-page.
	colPageSize    string = "Page Size(bytes)" // Empty without --full-page.
)

// httpColumns are the HTTP(S) header names in the order httpRecord fills them.
var httpColumns = []string{
	colStatusCode,
	colHTTPVersion,
	colTLSVersion,
	colCertExpiry,
	colConnectTime,
	colTLSTime,
	colTTFB,
	colDownload,
	colPageSize,
}

// httpRecord returns the HTTP(S) values for one probe, in httpColumns order.
// A probe that got no response leaves them all empty.
func httpRecord(s *stats.Statistics) []string {
	if !s.HasHTTPResponse() {
		return make([]string, len(httpColumns))
	}

	tlsTime := ""
	if s.HTTP.TLSVersion != "" {
		tlsTime = stats.FormatMs(s.HTTP.TLSDuration)
	}

	download, pageSize := "", ""
	if s.HTTP.BodyRead {
		download = stats.FormatMs(s.HTTP.DownloadDuration)
		pageSize = strconv.FormatInt(s.HTTP.BodySize, 10)
	}

	return []string{
		strconv.Itoa(s.HTTP.StatusCode),
		s.HTTP.Proto,
		s.HTTP.TLSVersion,
		s.CertExpiryStr(),
		stats.FormatMs(s.HTTP.ConnectDuration),
		tlsTime,
		stats.FormatMs(s.HTTP.TimeToFirstByte),
		download,
		pageSize,
	}
}

// Extra columns written for UDP targets only, for the same reason: a TCP run
// keeps the CSV shape it has always had.
const (
	colUDPProbeNumber string = "UDP Probe"
	colUDPResult      string = "UDP Result"
)

const (
	filePermission os.FileMode = 0644
	fileFlag       int         = os.O_CREATE | os.O_WRONLY | os.O_TRUNC
)

// CSVPrinter is responsible for writing probe results and statistics to CSV files.
type CSVPrinter struct {
	probeWriter *csv.Writer
	statsWriter *csv.Writer
	probeFile   *os.File
	statsFile   *os.File
	cfg         Config
}

// addDateAndCSVExtension builds the name of a CSV file from what the user
// gave to --csv, adding the date and time unless noTimestamp is set, and the
// "_stats" suffix for the statistics file.
func addDateAndCSVExtension(filename string, withStatsExt, noTimestamp bool, now time.Time) string {
	// Only a real ".csv" ending is replaced. Anything else is part of the
	// name, so "example.com" does not turn into "example.csv".
	base := strings.TrimSuffix(filename, ".csv")

	if !noTimestamp {
		// Only the timestamp is ours to shape. A space in the path the user
		// gave has to stay, or the file lands in a folder that does not exist.
		base += "_" + now.Format("2006-01-02_15-04-05")
	}

	if withStatsExt {
		return base + "_stats.csv"
	}

	return base + ".csv"
}

// NewCSVPrinter initializes a CSVPrinter instance from the printer config.
// When cfg.CSVNoTimestamp is true, cfg.OutputCSVPath is used as-is (plus a
// "_stats" suffix for the stats file) instead of getting a date/time suffix,
// so repeated runs overwrite the same file rather than creating a new one
// each time.
func NewCSVPrinter(cfg Config) (*CSVPrinter, error) {
	filePath, noTimestamp := cfg.OutputCSVPath, cfg.CSVNoTimestamp
	now := time.Now()

	probeFilename := addDateAndCSVExtension(filePath, false, noTimestamp, now)

	probeFile, err := os.OpenFile(probeFilename, fileFlag, filePermission)
	if err != nil {
		return nil, fmt.Errorf("error creating the probe CSV file %s: %w", probeFilename, err)
	}

	statsFilename := addDateAndCSVExtension(filePath, true, noTimestamp, now)

	statsFile, err := os.OpenFile(statsFilename, fileFlag, filePermission)
	if err != nil {
		_ = probeFile.Close()
		return nil, fmt.Errorf("error creating the stats CSV file %s: %w", statsFilename, err)
	}

	return &CSVPrinter{
		probeWriter: csv.NewWriter(probeFile),
		statsWriter: csv.NewWriter(statsFile),
		probeFile:   probeFile,
		statsFile:   statsFile,
		cfg:         cfg,
	}, nil
}

// done flushes the buffer of writers and closes the probe and stats files.
func (p *CSVPrinter) done() {
	p.probeWriter.Flush()
	if err := p.probeWriter.Error(); err != nil {
		p.printCSVError("failed to flush %s: %v", p.probeFile.Name(), err)
	}
	if err := p.probeFile.Close(); err != nil {
		p.printCSVError("failed to close %s: %v", p.probeFile.Name(), err)
	}

	p.statsWriter.Flush()
	if err := p.statsWriter.Error(); err != nil {
		p.printCSVError("failed to flush %s: %v", p.statsFile.Name(), err)
	}
	if err := p.statsFile.Close(); err != nil {
		p.printCSVError("failed to close %s: %v", p.statsFile.Name(), err)
	}
}

func (p *CSVPrinter) writeProbeHeader(s *stats.Statistics) error {
	var headers []string

	if p.cfg.WithTimestamp {
		headers = append(headers, colTimestamp)
	}

	headers = append(headers, colStatus, colHostname, colIP, colPort)

	if p.cfg.WithSourceAddress {
		headers = append(headers, colSourceAddress)
	}

	headers = append(headers, colConnection, colLatency, colFailureReason, colEndedUptime, colEndedDowntime)

	if p.cfg.ResolveEveryProbe {
		headers = append(headers, colResolvedIn)
	}

	if s.IsHTTP() {
		headers = append(headers, httpColumns...)
	}

	if s.IsUDP() {
		headers = append(headers, colUDPProbeNumber, colUDPResult)
	}

	if err := p.probeWriter.Write(headers); err != nil {
		return fmt.Errorf("failed to write headers: %w", err)
	}

	p.probeWriter.Flush()
	return p.probeWriter.Error()
}

func (p *CSVPrinter) writeStatsHeader() error {
	headers := []string{"Statistic", "Value"}

	if err := p.statsWriter.Write(headers); err != nil {
		return fmt.Errorf("failed to write statistics headers: %w", err)
	}

	p.statsWriter.Flush()
	return p.statsWriter.Error()
}

// PrintStart logs the beginning of a TCPing session.
func (p *CSVPrinter) PrintStart(s *stats.Statistics) {
	if err := p.writeProbeHeader(s); err != nil {
		p.printCSVError("%v", err)
	}
	if err := p.writeStatsHeader(); err != nil {
		p.printCSVError("%v", err)
	}

	if !s.HostnameResolved() {
		fmt.Printf("Probing %s on port %d over %s%s - saving the results to: %s\n", s.Hostname, s.Port, s.Protocol, viaProxy(s), p.probeFile.Name())
		return
	}
	fmt.Printf("Probing %s (%s) on port %d over %s%s (resolved in %s ms) - saving the results to: %s\n",
		s.Hostname, s.IPStr(), s.Port, s.Protocol, viaProxy(s), stats.FormatMs(s.NameResolutionDuration), p.probeFile.Name())
}

// PrintNameResolutionDuration prints how long a hostname resolution retry took.
func (p *CSVPrinter) PrintNameResolutionDuration(s *stats.Statistics) {
	fmt.Printf("Resolved in %s ms\n", stats.FormatMs(s.NameResolutionDuration))
}

func (p *CSVPrinter) writeProbe(s *stats.Statistics, succeeded bool) {
	status := "false"
	connections := strconv.Itoa(int(s.OngoingUnsuccessfulProbes))
	latency := ""
	failureReason := s.FailureReason
	if succeeded {
		status = "true"
		connections = strconv.Itoa(int(s.OngoingSuccessfulProbes))
		latency = fmt.Sprintf("%.3f", s.LatestRTT)
		failureReason = ""
	}

	var record []string

	if p.cfg.WithTimestamp {
		record = append(record, time.Now().Format(time.DateTime))
	}

	record = append(record, status, s.Hostname, s.IPStr(), strconv.Itoa(int(s.Port)))

	// Always write the column when the header has one, even if the address
	// is empty, otherwise the row is short and every later column shifts.
	if p.cfg.WithSourceAddress {
		record = append(record, s.SourceAddr())
	}

	record = append(record, connections, latency, failureReason)
	record = append(record, endedPeriods(s)...)

	if p.cfg.ResolveEveryProbe {
		record = append(record, resolvedIn(s))
	}

	if s.IsHTTP() {
		record = append(record, httpRecord(s)...)
	}

	if s.IsUDP() {
		record = append(record, strconv.FormatUint(s.UDP.ProbeNumber, 10), s.UDPResultStr())
	}

	if err := p.probeWriter.Write(record); err != nil {
		p.printCSVError("failed to write probe record: %v", err)
		return
	}

	p.probeWriter.Flush()
	if err := p.probeWriter.Error(); err != nil {
		p.printCSVError("failed to flush probe record: %v", err)
	}
}

// PrintProbeSuccess logs a successful probe to the CSV file.
func (p *CSVPrinter) PrintProbeSuccess(s *stats.Statistics) {
	p.writeProbe(s, true)
}

// PrintProbeFailure logs a failed probe attempt to the CSV file.
func (p *CSVPrinter) PrintProbeFailure(s *stats.Statistics) {
	p.writeProbe(s, false)
}

// PrintStatistics logs TCPing statistics to a CSV file.
func (p *CSVPrinter) PrintStatistics(s *stats.Statistics) {
	longestUptimeStart, longestUptimeEnd := "", ""
	if s.LongestUptime.Duration != 0 {
		longestUptimeStart = s.LongestUptime.Start.Format(time.DateTime)
		longestUptimeEnd = s.LongestUptime.End.Format(time.DateTime)
	}

	longestDowntimeStart, longestDowntimeEnd := "", ""
	if s.LongestDowntime.Duration != 0 {
		longestDowntimeStart = s.LongestDowntime.Start.Format(time.DateTime)
		longestDowntimeEnd = s.LongestDowntime.End.Format(time.DateTime)
	}

	changes := "0"
	if len(s.HostnameChanges) > 1 {
		parts := make([]string, len(s.HostnameChanges)-1)
		for i := range parts {
			parts[i] = fmt.Sprintf("from %s to %s at %s took %s ms",
				s.HostnameChanges[i].Addr.String(),
				s.HostnameChanges[i+1].Addr.String(),
				s.HostnameChanges[i+1].When.Format(time.DateTime),
				stats.FormatMs(s.HostnameChanges[i+1].Duration),
			)
		}
		changes = strings.Join(parts, " - ")
	}

	lastSuccessful := ""
	if !s.LastSuccessfulProbe.IsZero() {
		lastSuccessful = s.LastSuccessfulProbe.Format(time.DateTime)
	}

	lastUnsuccessful := ""
	if !s.LastUnsuccessfulProbe.IsZero() {
		lastUnsuccessful = s.LastUnsuccessfulProbe.Format(time.DateTime)
	}

	latencyMin, latencyAvg, latencyMax, latencyStdDev := "", "", "", ""
	if s.TotalSuccessfulProbes > 0 {
		latencyMin = fmt.Sprintf("%.3f", s.RTTResults.Min)
		latencyAvg = fmt.Sprintf("%.3f", s.RTTResults.Average)
		latencyMax = fmt.Sprintf("%.3f", s.RTTResults.Max)
		latencyStdDev = fmt.Sprintf("%.3f", s.RTTResults.StdDev)
	}

	endTime := ""
	if !s.EndTime.IsZero() {
		endTime = s.EndTime.Format(time.DateTime)
	}

	statistics := [][]string{
		{"IP Address", s.IPStr()},
	}

	if !s.DestIsIP {
		statistics = append(statistics, []string{"Hostname", s.Hostname})
	}

	statistics = append(statistics,
		[]string{"Port", strconv.Itoa(int(s.Port))},
		[]string{"Protocol", string(s.Protocol)},
		[]string{"Total Duration", s.RuntimeDuration()},
		[]string{"Total Uptime", stats.FormatDuration(s.TotalUptime)},
		[]string{"Total Downtime", stats.FormatDuration(s.TotalDowntime)},
		[]string{"Total Packets", strconv.Itoa(int(s.TotalProbes()))},
		[]string{"Total Successful Packets", strconv.Itoa(int(s.TotalSuccessfulProbes))},
		[]string{"Total Unsuccessful Packets", strconv.Itoa(int(s.TotalUnsuccessfulProbes))},
		[]string{"Outages", strconv.Itoa(int(s.TotalOutages))},
		[]string{"Total Packet Loss Percentage", fmt.Sprintf("%.2f", s.PacketLoss())},
		[]string{"Longest Uptime", stats.FormatDuration(s.LongestUptime.Duration)},
		[]string{"Longest Consecutive Uptime Start", longestUptimeStart},
		[]string{"Longest Consecutive Uptime End", longestUptimeEnd},
		[]string{"Longest Downtime", stats.FormatDuration(s.LongestDowntime.Duration)},
		[]string{"Longest Consecutive Downtime Start", longestDowntimeStart},
		[]string{"Longest Consecutive Downtime End", longestDowntimeEnd},
	)

	if s.RetriedHostnameLookups > 0 {
		statistics = append(statistics, []string{"Hostname Resolve Retries", strconv.Itoa(int(s.RetriedHostnameLookups))})
	}

	if s.FailedHostnameLookups > 0 {
		statistics = append(statistics, []string{"Hostname Resolve Failures", strconv.Itoa(int(s.FailedHostnameLookups))})
	}

	statistics = append(statistics,
		[]string{"Hostname Changes", changes},
		[]string{"Last Successful Probe", lastSuccessful},
		[]string{"Last Unsuccessful Probe", lastUnsuccessful},
		[]string{"Latency Min", latencyMin},
		[]string{"Latency Avg", latencyAvg},
		[]string{"Latency Max", latencyMax},
		[]string{"Latency StdDev", latencyStdDev},
		[]string{"Start Timestamp", s.StartTime.Format(time.DateTime)},
		[]string{"End Timestamp", endTime},
	)

	// Pressing Enter mid-run asks for the statistics too, so the file is
	// started over every time and only ever holds the newest block.
	if _, err := p.statsFile.Seek(0, io.SeekStart); err != nil {
		p.printCSVError("failed to rewind %s: %v", p.statsFile.Name(), err)
		return
	}
	if err := p.statsFile.Truncate(0); err != nil {
		p.printCSVError("failed to empty %s: %v", p.statsFile.Name(), err)
		return
	}
	if err := p.writeStatsHeader(); err != nil {
		p.printCSVError("%v", err)
		return
	}

	for _, record := range statistics {
		if err := p.statsWriter.Write(record); err != nil {
			p.printCSVError("failed to write statistics record: %v", err)
			return
		}
	}

	p.statsWriter.Flush()
	if err := p.statsWriter.Error(); err != nil {
		p.printCSVError("failed to flush %s: %v", p.statsFile.Name(), err)
		return
	}

	fmt.Printf("\nStatistics have been saved to: %s\n", p.statsFile.Name())
}

// PrintRetryingToResolve logs an attempt to resolve a hostname.
func (p *CSVPrinter) PrintRetryingToResolve(hostname string) {
	fmt.Printf("Retrying to resolve %s\n", hostname)
}

// PrintError logs an error message to stderr, without the CSV Error prefix,
// since the errors given to it, such as a failed name lookup, are not about
// the CSV files.
func (p *CSVPrinter) PrintError(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
}

// printCSVError logs an error from writing the CSV files to stderr.
func (p *CSVPrinter) printCSVError(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "CSV Error: "+format+"\n", args...)
}

// Shutdown prints statistics and calls done() to flush and close the CSV
// files.
func (p *CSVPrinter) Shutdown(s *stats.Statistics) {
	p.PrintStatistics(s)
	p.done()
}
