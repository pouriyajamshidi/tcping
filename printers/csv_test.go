package printers

import (
	"encoding/csv"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/pouriyajamshidi/tcping/v3/config"
	"github.com/pouriyajamshidi/tcping/v3/stats"
)

func TestAddDateAndCSVExtension(t *testing.T) {
	now := time.Date(2026, 1, 2, 15, 4, 5, 0, time.UTC)

	tests := []struct {
		filename    string
		noTimestamp bool
		wantProbes  string
		wantStats   string
	}{
		{"results", false, "results_2026-01-02_15-04-05.csv", "results_2026-01-02_15-04-05_stats.csv"},
		{"results.csv", false, "results_2026-01-02_15-04-05.csv", "results_2026-01-02_15-04-05_stats.csv"},
		{"example.com", false, "example.com_2026-01-02_15-04-05.csv", "example.com_2026-01-02_15-04-05_stats.csv"},
		{"my runs/results", false, "my runs/results_2026-01-02_15-04-05.csv", "my runs/results_2026-01-02_15-04-05_stats.csv"},
		{"results", true, "results.csv", "results_stats.csv"},
		{"results.csv", true, "results.csv", "results_stats.csv"},
	}

	for _, tt := range tests {
		if got := addDateAndCSVExtension(tt.filename, false, tt.noTimestamp, now); got != tt.wantProbes {
			t.Errorf("probe file for %q = %q, want %q", tt.filename, got, tt.wantProbes)
		}
		if got := addDateAndCSVExtension(tt.filename, true, tt.noTimestamp, now); got != tt.wantStats {
			t.Errorf("stats file for %q = %q, want %q", tt.filename, got, tt.wantStats)
		}
	}
}

// Without --csv-no-timestamp, every run gets files of its own instead of
// writing over the ones of the run before.
func TestCSVFilesAreNamedAfterTheTimeByDefault(t *testing.T) {
	dir := t.TempDir()

	p, err := NewCSVPrinter(Config{OutputCSVPath: filepath.Join(dir, "run.csv")})
	if err != nil {
		t.Fatalf("NewCSVPrinter failed: %v", err)
	}
	defer p.done()

	for _, pattern := range []string{
		"run_????-??-??_??-??-??.csv",
		"run_????-??-??_??-??-??_stats.csv",
	} {
		if files, _ := filepath.Glob(filepath.Join(dir, pattern)); len(files) != 1 {
			t.Errorf("found %q for %s, want one file", files, pattern)
		}
	}
}

// A failed probe usually has no source address to report, and a failed lookup
// has no lookup time. Those columns are still in the header, so the row has to
// carry an empty value for them, otherwise every column after them shifts left
// by one.
func TestCSVOptionalColumns(t *testing.T) {
	p := csvTestPrinter(t, Config{WithTimestamp: true, WithSourceAddress: true, ResolveEveryProbe: true})

	s := testStats()
	p.PrintStart(s)
	s.LocalAddr = &net.TCPAddr{IP: net.ParseIP("192.168.1.10"), Port: 4321}
	s.ResolvedThisProbe = true
	p.PrintProbeSuccess(s)
	s.LocalAddr = nil
	s.ResolvedThisProbe = false
	p.PrintProbeFailure(s)

	rows := readCSV(t, p.probeFile.Name())

	for _, row := range rows[1:] {
		if _, err := time.Parse(time.DateTime, row[0]); err != nil {
			t.Errorf("row %q does not start with the time of the probe: %v", row, err)
		}
		row[0] = "<time>"
	}

	want := [][]string{
		{"Timestamp", "Reachable", "Hostname", "IP", "Port", "Source Address", "Connection", "Latency(ms)", "Failure Reason", "Ended Uptime", "Ended Downtime", "Resolved In(ms)"},
		{"<time>", "true", "example.com", "93.184.216.34", "443", "192.168.1.10:4321", "2", "3.500", "", "", "", "12.000"},
		{"<time>", "false", "example.com", "93.184.216.34", "443", "", "5", "", "", "", "", ""},
	}
	if !slices.EqualFunc(rows, want, slices.Equal) {
		t.Errorf("rows = %q\nwant = %q", rows, want)
	}
}

// csvTestPrinter is a CSV printer writing into a temporary directory.
func csvTestPrinter(t *testing.T, cfg Config) *CSVPrinter {
	t.Helper()

	cfg.OutputCSVPath = filepath.Join(t.TempDir(), "results.csv")
	cfg.CSVNoTimestamp = true

	p, err := NewCSVPrinter(cfg)
	if err != nil {
		t.Fatalf("NewCSVPrinter failed: %v", err)
	}
	t.Cleanup(func() {
		_ = p.probeFile.Close()
		_ = p.statsFile.Close()
	})

	return p
}

// readCSV reads one of the printer's files back.
func readCSV(t *testing.T, path string) [][]string {
	t.Helper()

	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("opening %s: %v", path, err)
	}
	defer f.Close()

	// This fails on a row that is not as wide as the header, since its values
	// would end up under the wrong names.
	records, err := csv.NewReader(f).ReadAll()
	if err != nil {
		t.Fatalf("reading %s: %v", path, err)
	}

	return records
}

func TestCSVHTTPProbeColumns(t *testing.T) {
	tests := []struct {
		name string
		http stats.HTTPInfo
		want []string
	}{
		{
			name: "https",
			http: stats.HTTPInfo{
				StatusCode:      200,
				Proto:           "HTTP/2.0",
				TLSVersion:      "TLS 1.3",
				CertExpiry:      time.Date(2030, 1, 2, 3, 4, 5, 0, time.UTC),
				ConnectDuration: 12 * time.Millisecond,
				TLSDuration:     34 * time.Millisecond,
				TimeToFirstByte: 56 * time.Millisecond,
			},
			want: []string{"200", "HTTP/2.0", "TLS 1.3", "2030-01-02", "12.000", "34.000", "56.000", "", ""},
		},
		{
			name: "plain http has no TLS values",
			http: stats.HTTPInfo{
				StatusCode:      200,
				Proto:           "HTTP/1.1",
				ConnectDuration: 12 * time.Millisecond,
				TimeToFirstByte: 56 * time.Millisecond,
			},
			want: []string{"200", "HTTP/1.1", "", "", "12.000", "", "56.000", "", ""},
		},
		{
			name: "full page",
			http: stats.HTTPInfo{
				StatusCode:       200,
				Proto:            "HTTP/1.1",
				BodyRead:         true,
				DownloadDuration: 78 * time.Millisecond,
				BodySize:         48213,
			},
			want: []string{"200", "HTTP/1.1", "", "", "0.000", "", "0.000", "78.000", "48213"},
		},
		{
			name: "an empty page is still a page",
			http: stats.HTTPInfo{
				StatusCode:       200,
				Proto:            "HTTP/1.1",
				BodyRead:         true,
				DownloadDuration: 78 * time.Millisecond,
			},
			want: []string{"200", "HTTP/1.1", "", "", "0.000", "", "0.000", "78.000", "0"},
		},
		{
			name: "nothing answered",
			want: []string{"", "", "", "", "", "", "", "", ""},
		},
	}

	wantHeader := []string{"Status Code", "HTTP Version", "TLS Version", "Certificate Expiry", "Connect(ms)", "TLS Handshake(ms)", "TTFB(ms)", "Download(ms)", "Page Size(bytes)"}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := csvTestPrinter(t, Config{})

			probeStats := testStats()
			probeStats.Protocol = config.HTTPS
			probeStats.HTTP = tt.http

			p.PrintStart(probeStats)
			if probeStats.HasHTTPResponse() {
				p.PrintProbeSuccess(probeStats)
			} else {
				p.PrintProbeFailure(probeStats)
			}

			// The HTTP columns come after the 9 that every run has.
			records := readCSV(t, p.probeFile.Name())
			if got := records[0][9:]; !slices.Equal(got, wantHeader) {
				t.Errorf("header = %q, want %q", got, wantHeader)
			}
			if got := records[1][9:]; !slices.Equal(got, tt.want) {
				t.Errorf("values = %q, want %q", got, tt.want)
			}
		})
	}
}

// The words for every UDP result are checked in the stats package.
func TestCSVUDPProbeColumns(t *testing.T) {
	p := csvTestPrinter(t, Config{})

	probeStats := testStats()
	probeStats.Protocol = config.UDP
	probeStats.UDP = stats.UDPInfo{Echoed: true, ReplySize: 8, ProbeNumber: 3}
	p.PrintStart(probeStats)
	p.PrintProbeSuccess(probeStats)

	probeStats.UDP = stats.UDPInfo{Rejected: true, ProbeNumber: 4}
	p.PrintProbeFailure(probeStats)

	// The UDP columns come after the 9 that every run has.
	records := readCSV(t, p.probeFile.Name())
	for i, want := range [][]string{
		{"UDP Probe", "UDP Result"},
		{"3", "echoed"},
		{"4", "port unreachable"},
	} {
		if got := records[i][9:]; !slices.Equal(got, want) {
			t.Errorf("row %d = %q, want %q", i, got, want)
		}
	}
}

// statsRows turns the statistics file into a name/value map, since it is
// written as one "Statistic,Value" pair per line.
func statsRows(t *testing.T, p *CSVPrinter) map[string]string {
	t.Helper()

	records := readCSV(t, p.statsFile.Name())

	if len(records) == 0 || records[0][0] != "Statistic" {
		t.Fatalf("the statistics file does not start with its header: %q", records)
	}

	rows := make(map[string]string, len(records))
	for _, record := range records[1:] {
		rows[record[0]] = record[1]
	}

	return rows
}

func TestCSVStatisticsFile(t *testing.T) {
	p := csvTestPrinter(t, Config{})

	// PrintStatistics reports to the terminal as well as the file.
	captureStdout(t, func() { p.PrintStatistics(fullSummaryStats()) })

	want := [][]string{
		{"Statistic", "Value"},
		{"IP Address", "93.184.216.36"},
		{"Hostname", "example.com"},
		{"Port", "443"},
		{"Protocol", "TCP"},
		{"Total Duration", "00:00:04"},
		{"Total Uptime", "3 seconds"},
		{"Total Downtime", "1 second"},
		{"Total Packets", "4"},
		{"Total Successful Packets", "3"},
		{"Total Unsuccessful Packets", "1"},
		{"Outages", "1"},
		{"Total Packet Loss Percentage", "25.00"},
		{"Longest Uptime", "2 seconds"},
		{"Longest Consecutive Uptime Start", "2026-12-25 16:00:00"},
		{"Longest Consecutive Uptime End", "2026-12-25 16:00:02"},
		{"Longest Downtime", "1 second"},
		{"Longest Consecutive Downtime Start", "2026-12-25 16:00:02"},
		{"Longest Consecutive Downtime End", "2026-12-25 16:00:03"},
		{"Hostname Resolve Retries", "2"},
		{"Hostname Resolve Failures", "3"},
		{"Hostname Changes", "from 93.184.216.34 to 93.184.216.35 at 2026-12-25 16:00:02 took 9.000 ms - from 93.184.216.35 to 93.184.216.36 at 2026-12-25 16:00:03 took 14.210 ms"},
		{"Last Successful Probe", "2026-12-25 16:00:04"},
		{"Last Unsuccessful Probe", "2026-12-25 16:00:03"},
		{"Latency Min", "1.000"},
		{"Latency Avg", "2.000"},
		{"Latency Max", "3.000"},
		{"Latency StdDev", "0.500"},
		{"Start Timestamp", "2026-12-25 16:00:00"},
		{"End Timestamp", "2026-12-25 16:00:04"},
	}
	if rows := readCSV(t, p.statsFile.Name()); !slices.EqualFunc(rows, want, slices.Equal) {
		t.Errorf("rows = %q\nwant = %q", rows, want)
	}
}

func TestCSVStatisticsLeaveOutWhatDidNotHappen(t *testing.T) {
	p := csvTestPrinter(t, Config{})

	// A run where every probe failed, and against a literal IP so there is
	// no hostname to report either.
	probeStats := testStats()
	probeStats.DestIsIP = true
	probeStats.OngoingSuccessfulProbes = 0
	probeStats.TotalSuccessfulProbes = 0
	probeStats.TotalUnsuccessfulProbes = 5

	p.PrintStart(probeStats)
	captureStdout(t, func() { p.PrintStatistics(probeStats) })

	rows := statsRows(t, p)

	if _, ok := rows["Hostname"]; ok {
		t.Error("the statistics name a hostname for an IP target")
	}

	if _, ok := rows["Hostname Resolve Retries"]; ok {
		t.Error("the statistics report resolve retries with none recorded")
	}

	if _, ok := rows["Hostname Resolve Failures"]; ok {
		t.Error("the statistics report resolve failures with none recorded")
	}

	// Without a successful probe there is no latency to summarize, and a
	// zero would read as a very fast target.
	for _, name := range []string{"Latency Min", "Latency Avg", "Latency Max", "Latency StdDev"} {
		if rows[name] != "" {
			t.Errorf("statistic %q = %q, want it empty without a successful probe", name, rows[name])
		}
	}

	for _, name := range []string{"Last Successful Probe", "End Timestamp", "Longest Consecutive Uptime Start"} {
		if rows[name] != "" {
			t.Errorf("statistic %q = %q, want it empty for something that never happened", name, rows[name])
		}
	}

	// Same wording as the total uptime, so the two rows agree.
	if rows["Longest Uptime"] != "0 seconds" {
		t.Errorf("statistic %q = %q, want %q", "Longest Uptime", rows["Longest Uptime"], "0 seconds")
	}
	if rows["Hostname Changes"] != "0" {
		t.Errorf("statistic %q = %q, want 0", "Hostname Changes", rows["Hostname Changes"])
	}
}

// Pressing Enter prints the statistics mid-run. The file must still end up
// with a single block, the final one, not one block per Enter press.
func TestCSVStatisticsFileHoldsOnlyTheNewestBlock(t *testing.T) {
	p := csvTestPrinter(t, Config{})

	probeStats := testStats()
	p.PrintStart(probeStats)

	probeStats.TotalSuccessfulProbes = 1
	probeStats.TotalUptime = 59*time.Minute + 59*time.Second
	captureStdout(t, func() { p.PrintStatistics(probeStats) })

	// This block is shorter, so the end of the old one must not stick out.
	probeStats.TotalSuccessfulProbes = 5
	probeStats.TotalUptime = time.Hour
	captureStdout(t, func() { p.Shutdown(probeStats) })

	seen := map[string]bool{}
	for _, record := range readCSV(t, p.statsFile.Name()) {
		if seen[record[0]] {
			t.Errorf("the statistics file has more than one %q row", record[0])
		}
		seen[record[0]] = true
	}

	rows := statsRows(t, p)
	if rows["Total Successful Packets"] != "5" {
		t.Errorf("Total Successful Packets = %q, want the final 5", rows["Total Successful Packets"])
	}
}

// When the files cannot be written to, say because the disk is full, the user
// has to hear about every row that was lost, and must not be told that the
// statistics were saved.
func TestCSVReportsFailedWrites(t *testing.T) {
	p := csvTestPrinter(t, Config{})
	probeStats := testStats()
	p.PrintStart(probeStats)

	// Writing to a closed file always fails.
	_ = p.probeFile.Close()
	_ = p.statsFile.Close()

	stderr := captureStderr(t, func() {
		p.PrintProbeSuccess(probeStats)
		p.PrintProbeFailure(probeStats)
	})
	if got := strings.Count(stderr, "CSV Error: "); got != 2 {
		t.Errorf("reported %d errors for 2 lost probes:\n%s", got, stderr)
	}

	var stdout string
	stderr = captureStderr(t, func() {
		stdout = captureStdout(t, func() { p.PrintStatistics(probeStats) })
	})
	if !strings.Contains(stderr, "CSV Error: ") {
		t.Errorf("nothing was said about the lost statistics, stderr = %q", stderr)
	}
	if strings.Contains(stdout, "saved") {
		t.Errorf("the statistics were lost, but the user was told:\n%s", stdout)
	}
}

// limitFileSize stops this process from writing past limit bytes in any file,
// the way a full disk does: the bytes that still fit are written, the rest is
// refused. The limit "unlimited" frees the space again.
func limitFileSize(t *testing.T, limit string) {
	t.Helper()

	out, err := exec.Command("prlimit", "--pid", strconv.Itoa(os.Getpid()), "--fsize="+limit+":").CombinedOutput()
	if err != nil {
		t.Fatalf("setting the file size limit to %s failed: %v\n%s", limit, err, out)
	}
}

// Once there is space again, the rows have to reach the file without a
// restart, and the half row the full disk took must not be left in it.
func TestCSVKeepsWritingAfterAFailedWrite(t *testing.T) {
	if _, err := exec.LookPath("prlimit"); err != nil {
		t.Skip("prlimit is needed to make a write fail halfway")
	}

	// The limit counts for the whole process, and "go test" has a log file of
	// its own open in this one. So the test runs again in a child process.
	if os.Getenv("TCPING_TEST_FULL_DISK") == "" {
		cmd := exec.Command(os.Args[0], "-test.run=^"+t.Name()+"$")
		cmd.Env = append(os.Environ(), "TCPING_TEST_FULL_DISK=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		return
	}

	header := "Reachable,Hostname,IP,Port,Connection,Latency(ms),Failure Reason,Ended Uptime,Ended Downtime\n"
	row := func(connection string) string {
		return "true,example.com,93.184.216.34,443," + connection + ",3.500,,,\n"
	}

	tests := []struct {
		name string
		// fits is what the disk has room for. It ends in the middle of a row.
		fits       string
		wantErrors int
		wantFull   string
		wantAfter  string
	}{
		// The probe header, the statistics header, all 4 probes and the
		// statistics are lost.
		{"full from the start", header[:5], 7, "", header + row("5") + row("6")},
		// Probes 2, 3 and 4 and the statistics are lost.
		{"full during the run", header + row("1") + row("2")[:20], 4, header + row("1"), header + row("1") + row("5") + row("6")},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := csvTestPrinter(t, Config{})
			probeStats := testStats()

			t.Cleanup(func() { limitFileSize(t, "unlimited") })
			limitFileSize(t, strconv.Itoa(len(tt.fits)))

			var stdout string
			stderr := captureStderr(t, func() {
				stdout = captureStdout(t, func() {
					p.PrintStart(probeStats)
					for i := range 4 {
						probeStats.OngoingSuccessfulProbes = uint(i + 1)
						p.PrintProbeSuccess(probeStats)
					}
					p.PrintStatistics(probeStats)
				})
			})
			if got := strings.Count(stderr, "CSV Error: "); got != tt.wantErrors {
				t.Errorf("reported %d errors, want %d:\n%s", got, tt.wantErrors, stderr)
			}
			if strings.Contains(stdout, "saved") {
				t.Errorf("the statistics were lost, but the user was told:\n%s", stdout)
			}
			if got, _ := os.ReadFile(p.probeFile.Name()); string(got) != tt.wantFull {
				t.Errorf("probe file while full =\n%s\nwant =\n%s", got, tt.wantFull)
			}

			limitFileSize(t, "unlimited")

			stderr = captureStderr(t, func() {
				stdout = captureStdout(t, func() {
					for i := 4; i < 6; i++ {
						probeStats.OngoingSuccessfulProbes = uint(i + 1)
						p.PrintProbeSuccess(probeStats)
					}
					p.Shutdown(probeStats)
				})
			})
			if stderr != "" {
				t.Errorf("errors were reported after the recovery:\n%s", stderr)
			}
			if !strings.Contains(stdout, "Statistics have been saved to: "+p.statsFile.Name()) {
				t.Errorf("the user was not told about the saved statistics, stdout = %q", stdout)
			}
			if got, _ := os.ReadFile(p.probeFile.Name()); string(got) != tt.wantAfter {
				t.Errorf("probe file after the recovery =\n%s\nwant =\n%s", got, tt.wantAfter)
			}
			if got := statsRows(t, p)["Hostname"]; got != "example.com" {
				t.Errorf("statistic Hostname = %q, want example.com", got)
			}
		})
	}
}
