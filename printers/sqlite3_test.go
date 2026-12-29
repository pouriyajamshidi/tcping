//go:build !windows

package printers

import (
	"fmt"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"zombiezen.com/go/sqlite"
	"zombiezen.com/go/sqlite/sqlitex"

	"github.com/pouriyajamshidi/tcping/v3/config"
	"github.com/pouriyajamshidi/tcping/v3/dns"
	"github.com/pouriyajamshidi/tcping/v3/nic"
	"github.com/pouriyajamshidi/tcping/v3/stats"
)

func TestSanitizeTableName(t *testing.T) {
	name := sanitizeTableName("example.com-1", "443")
	if !regexp.MustCompile(`^example_com_1_443__[0-9]{4}_[0-9]{2}_[0-9]{2}_[0-9]{2}_[0-9]{2}_[0-9]{2}$`).MatchString(name) {
		t.Fatalf("unexpected table name %q", name)
	}

	name = sanitizeTableName("1.2.3.4", "443")
	if name[0] != '_' {
		t.Fatalf("table name %q should be prefixed when target starts with a number", name)
	}
}

func TestNewSQLitePrinterConfiguresSQLite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "results")

	printer, err := NewSQLitePrinter(Config{Target: "example.com", Port: 443, OutputSQLitePath: path})
	if err != nil {
		t.Fatal(err)
	}
	defer printer.done()

	// The .db ending is added when it was left out.
	if _, err := os.Stat(path + ".db"); err != nil {
		t.Errorf("the database is not where it should be: %v", err)
	}

	var journalMode, synchronous, busyTimeout string
	err = sqlitex.Execute(printer.conn,
		"SELECT (SELECT journal_mode FROM pragma_journal_mode), (SELECT synchronous FROM pragma_synchronous), (SELECT timeout FROM pragma_busy_timeout)",
		&sqlitex.ExecOptions{
			ResultFunc: func(stmt *sqlite.Stmt) error {
				journalMode = stmt.ColumnText(0)
				synchronous = stmt.ColumnText(1)
				busyTimeout = stmt.ColumnText(2)
				return nil
			},
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	if journalMode != "wal" {
		t.Errorf("journal_mode = %q, want wal", journalMode)
	}
	if synchronous != "1" {
		t.Errorf("synchronous = %q, want 1 (NORMAL)", synchronous)
	}
	if busyTimeout != "5000" {
		t.Errorf("busy_timeout = %q, want 5000", busyTimeout)
	}
}

// sqliteTestPrinter is a printer writing to an in-memory database, along with a
// query helper for reading back the single row a test just wrote.
func sqliteTestPrinter(t *testing.T, cfg Config) *SQLitePrinter {
	t.Helper()

	cfg.OutputSQLitePath = ":memory:"
	if cfg.Target == "" {
		cfg.Target = "example.com"
	}
	if cfg.Port == 0 {
		cfg.Port = 443
	}

	printer, err := NewSQLitePrinter(cfg)
	if err != nil {
		t.Fatalf("NewSQLitePrinter failed: %v", err)
	}
	t.Cleanup(printer.done)

	return printer
}

// queryRow runs a one-row query and hands each column back as text, see
// queryRows.
func queryRow(t *testing.T, printer *SQLitePrinter, query string) []string {
	t.Helper()

	rows := queryRows(t, printer.conn, query)
	if len(rows) != 1 {
		t.Fatalf("query %q returned %d rows, want exactly 1", query, len(rows))
	}

	return rows[0]
}

// queryRows runs a query and hands each column back as text, with "null" for
// the columns SQLite stored as NULL. Reading everything as text keeps the
// assertions in the tests readable.
func queryRows(t *testing.T, conn *sqlite.Conn, query string) [][]string {
	t.Helper()

	var rows [][]string

	err := sqlitex.Execute(conn, query, &sqlitex.ExecOptions{
		ResultFunc: func(stmt *sqlite.Stmt) error {
			row := make([]string, stmt.ColumnCount())
			for i := range row {
				if stmt.ColumnType(i) == sqlite.TypeNull {
					row[i] = "null"
					continue
				}
				row[i] = stmt.ColumnText(i)
			}
			rows = append(rows, row)
			return nil
		},
	})
	if err != nil {
		t.Fatalf("query %q failed: %v", query, err)
	}

	return rows
}

// A TCP probe, and one that nothing answered, leave all of these NULL.
func TestSQLiteHTTPProbeColumns(t *testing.T) {
	tests := []struct {
		name     string
		protocol config.Protocol
		http     stats.HTTPInfo
		want     []string
	}{
		{
			name:     "https",
			protocol: config.HTTPS,
			http: stats.HTTPInfo{
				StatusCode:     200,
				Proto:          "HTTP/2.0",
				TLSVersion:     "TLS 1.3",
				TLSCipherSuite: "TLS_AES_128_GCM_SHA256",
				CertExpiry:     time.Date(2030, 1, 2, 3, 4, 5, 0, time.UTC),
				// Kept to three decimals, not cut to whole milliseconds.
				ConnectDuration: 1234500 * time.Nanosecond,
				TLSDuration:     34 * time.Millisecond,
				TimeToFirstByte: 500 * time.Microsecond,
			},
			want: []string{"200", "HTTP/2.0", "TLS 1.3", "TLS_AES_128_GCM_SHA256", "2030-01-02", "1.235", "34.0", "0.5", "null", "null"},
		},
		{
			name:     "plain http has no TLS values",
			protocol: config.HTTP,
			http: stats.HTTPInfo{
				StatusCode:      200,
				Proto:           "HTTP/1.1",
				ConnectDuration: 12 * time.Millisecond,
				TimeToFirstByte: 56 * time.Millisecond,
			},
			want: []string{"200", "HTTP/1.1", "null", "null", "null", "12.0", "null", "56.0", "null", "null"},
		},
		{
			name:     "full page",
			protocol: config.HTTP,
			http: stats.HTTPInfo{
				StatusCode:       200,
				Proto:            "HTTP/1.1",
				BodyRead:         true,
				DownloadDuration: 78 * time.Millisecond,
				BodySize:         48213,
			},
			want: []string{"200", "HTTP/1.1", "null", "null", "null", "0.0", "null", "0.0", "78.0", "48213"},
		},
		{
			name:     "an empty page is still a page",
			protocol: config.HTTP,
			http: stats.HTTPInfo{
				StatusCode:       200,
				Proto:            "HTTP/1.1",
				BodyRead:         true,
				DownloadDuration: 78 * time.Millisecond,
			},
			want: []string{"200", "HTTP/1.1", "null", "null", "null", "0.0", "null", "0.0", "78.0", "0"},
		},
		{
			name:     "nothing answered",
			protocol: config.HTTPS,
			want:     []string{"null", "null", "null", "null", "null", "null", "null", "null", "null", "null"},
		},
		{
			name:     "tcp",
			protocol: config.TCP,
			want:     []string{"null", "null", "null", "null", "null", "null", "null", "null", "null", "null"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			printer := sqliteTestPrinter(t, Config{})

			probeStats := testStats()
			probeStats.Protocol = tt.protocol
			probeStats.HTTP = tt.http

			if probeStats.IsHTTP() && !probeStats.HasHTTPResponse() {
				printer.PrintProbeFailure(probeStats)
			} else {
				printer.PrintProbeSuccess(probeStats)
			}

			got := queryRow(t, printer, fmt.Sprintf(
				`SELECT status_code, http_version, tls_version, tls_cipher_suite,
				        certificate_expiry, connect_ms, tls_handshake_ms, ttfb_ms,
				        download_ms, page_bytes
				 FROM %s`, printer.probeTableName))

			if !slices.Equal(got, tt.want) {
				t.Errorf("columns = %q, want %q", got, tt.want)
			}
		})
	}
}

// The words for every UDP result are checked in the stats package.
func TestSQLiteUDPProbeColumns(t *testing.T) {
	printer := sqliteTestPrinter(t, Config{})

	probeStats := testStats()
	printer.PrintProbeSuccess(probeStats)

	probeStats.Protocol = config.UDP
	probeStats.UDP = stats.UDPInfo{Echoed: true, ReplySize: 8, ProbeNumber: 3}
	printer.PrintProbeSuccess(probeStats)

	probeStats.UDP = stats.UDPInfo{Rejected: true, ProbeNumber: 4}
	printer.PrintProbeFailure(probeStats)

	got := queryRows(t, printer.conn, fmt.Sprintf(
		`SELECT protocol, udp_probe_number, udp_result FROM %s ORDER BY rowid`, printer.probeTableName))

	want := [][]string{
		{"TCP", "null", "null"},
		{"UDP", "3", "echoed"},
		{"UDP", "4", "port unreachable"},
	}
	if !slices.EqualFunc(got, want, slices.Equal) {
		t.Errorf("rows = %q, want %q", got, want)
	}
}

func TestSQLiteTimestampAndSourceAddressFollowTheConfig(t *testing.T) {
	t.Run("left empty unless asked for", func(t *testing.T) {
		printer := sqliteTestPrinter(t, Config{})

		probeStats := testStats()
		probeStats.LocalAddr = &net.TCPAddr{IP: net.ParseIP("10.0.0.1"), Port: 12345}

		printer.PrintProbeSuccess(probeStats)

		got := queryRow(t, printer, fmt.Sprintf(
			`SELECT timestamp, source_address FROM %s`, printer.probeTableName))

		if got[0] != "" || got[1] != "" {
			t.Errorf("timestamp = %q and source_address = %q, want both empty", got[0], got[1])
		}
	})

	t.Run("written when asked for", func(t *testing.T) {
		printer := sqliteTestPrinter(t, Config{WithTimestamp: true, WithSourceAddress: true})

		probeStats := testStats()
		probeStats.LocalAddr = &net.TCPAddr{IP: net.ParseIP("10.0.0.1"), Port: 12345}

		printer.PrintProbeSuccess(probeStats)

		got := queryRow(t, printer, fmt.Sprintf(
			`SELECT timestamp, source_address FROM %s`, printer.probeTableName))

		if got[0] == "" {
			t.Error("timestamp is empty, want the probe time")
		}
		if got[1] != "10.0.0.1:12345" {
			t.Errorf("source_address = %q, want 10.0.0.1:12345", got[1])
		}
	})
}

func TestSQLitePrintStatisticsRow(t *testing.T) {
	printer := sqliteTestPrinter(t, Config{})

	// PrintStatistics reports to the terminal as well as the database.
	captureStdout(t, func() { printer.PrintStatistics(fullSummaryStats()) })

	got := queryRow(t, printer, fmt.Sprintf(
		`SELECT hostname, ip_address, port, protocol, total_duration,
		        total_uptime, total_downtime, outages, total_packets,
		        total_successful_packets, total_unsuccessful_packets,
		        total_packet_loss_percent, longest_uptime, longest_downtime,
		        hostname_resolve_retries, hostname_resolve_failures,
		        hostname_changes, last_successful_probe, last_unsuccessful_probe,
		        longest_consecutive_uptime_start, longest_consecutive_uptime_end,
		        longest_consecutive_downtime_start, longest_consecutive_downtime_end,
		        latency_min, latency_avg, latency_max, latency_stddev,
		        start_time, end_time
		 FROM %s`, printer.statsTableName))

	want := []string{
		"example.com", "93.184.216.36", "443", "TCP", "00:00:04",
		"3 seconds", "1 second", "1", "4",
		"3", "1",
		"25.0", "2 seconds", "1 second",
		"2", "3",
		"from 93.184.216.34 to 93.184.216.35 at 2026-12-25 16:00:02 took 9.000 ms\n" +
			"from 93.184.216.35 to 93.184.216.36 at 2026-12-25 16:00:03 took 14.210 ms\n",
		"2026-12-25 16:00:04", "2026-12-25 16:00:03",
		"2026-12-25 16:00:00", "2026-12-25 16:00:02",
		"2026-12-25 16:00:02", "2026-12-25 16:00:03",
		"1.0", "2.0", "3.0", "0.5",
		"2026-12-25 16:00:00", "2026-12-25 16:00:04",
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("column %d = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestSQLiteStatisticsKeepOneRowAcrossEnterPresses(t *testing.T) {
	printer := sqliteTestPrinter(t, Config{})

	// Pressing Enter prints the statistics mid-run, and the exit prints
	// them again. Only the latest numbers should be in the table.
	probeStats := testStats()
	probeStats.TotalSuccessfulProbes = 3
	captureStdout(t, func() { printer.PrintStatistics(probeStats) })

	probeStats.TotalSuccessfulProbes = 5
	captureStdout(t, func() { printer.PrintStatistics(probeStats) })

	// queryRow fails if there is more than one row.
	got := queryRow(t, printer, fmt.Sprintf(
		`SELECT total_successful_packets FROM %s`, printer.statsTableName))

	if got[0] != "5" {
		t.Errorf("total_successful_packets = %q, want 5 from the latest call", got[0])
	}
}

// When the database refuses a write, the user has to hear about every row
// that was lost, and must not be told that the statistics were saved. The
// statistics of the last Enter press are better than none, so they stay.
func TestSQLiteReportsFailedWrites(t *testing.T) {
	printer := sqliteTestPrinter(t, Config{})

	probeStats := testStats()
	probeStats.TotalSuccessfulProbes = 3
	captureStdout(t, func() { printer.PrintStatistics(probeStats) })

	for _, table := range []string{printer.probeTableName, printer.statsTableName} {
		trigger := fmt.Sprintf("CREATE TRIGGER %[1]s_full BEFORE INSERT ON %[1]s BEGIN SELECT RAISE(ABORT, 'disk is full'); END;", table)
		if err := sqlitex.Execute(printer.conn, trigger, nil); err != nil {
			t.Fatal(err)
		}
	}

	stderr := captureStderr(t, func() {
		printer.PrintProbeSuccess(probeStats)
		printer.PrintProbeFailure(probeStats)
	})
	if got := strings.Count(stderr, "SQLite Error: Failed writing probe data"); got != 2 {
		t.Errorf("reported %d errors for 2 lost probes:\n%s", got, stderr)
	}

	probeStats.TotalSuccessfulProbes = 5

	var stdout string
	stderr = captureStderr(t, func() {
		stdout = captureStdout(t, func() { printer.PrintStatistics(probeStats) })
	})
	if !strings.Contains(stderr, "SQLite Error: Failed writing statistics") {
		t.Errorf("nothing was said about the lost statistics, stderr = %q", stderr)
	}
	if strings.Contains(stdout, "saved") {
		t.Errorf("the statistics were lost, but the user was told:\n%s", stdout)
	}

	got := queryRow(t, printer, fmt.Sprintf(
		`SELECT total_successful_packets FROM %s`, printer.statsTableName))
	if got[0] != "3" {
		t.Errorf("total_successful_packets = %q, want the 3 that was saved before", got[0])
	}
}

func TestSQLiteStatisticsLeaveOutWhatDidNotHappen(t *testing.T) {
	printer := sqliteTestPrinter(t, Config{})

	// A run where every probe failed: there is no latency to summarize and
	// no uptime streak to point at.
	probeStats := testStats()
	probeStats.OngoingSuccessfulProbes = 0
	probeStats.TotalSuccessfulProbes = 0
	probeStats.TotalUnsuccessfulProbes = 5

	captureStdout(t, func() { printer.PrintStatistics(probeStats) })

	got := queryRow(t, printer, fmt.Sprintf(
		`SELECT latency_min, latency_avg, latency_max, latency_stddev,
		        longest_consecutive_uptime_start, last_successful_probe,
		        end_time, longest_uptime
		 FROM %s`, printer.statsTableName))

	// The latency columns must be NULL rather than zero, which would read
	// as a very fast target.
	for i := range 4 {
		if got[i] != "null" {
			t.Errorf("latency column %d = %q, want null without a successful probe", i, got[i])
		}
	}

	for i := 4; i < 7; i++ {
		if got[i] != "" {
			t.Errorf("column %d = %q, want it empty for something that never happened", i, got[i])
		}
	}

	// Same wording as the total uptime, so the two columns agree.
	if got[7] != "0 seconds" {
		t.Errorf("longest_uptime = %q, want %q", got[7], "0 seconds")
	}
}

// openSQLite opens the database a run left behind, the way the user would.
func openSQLite(t *testing.T, path string) *sqlite.Conn {
	t.Helper()

	conn, err := sqlite.OpenConn(path, sqlite.OpenReadOnly)
	if err != nil {
		t.Fatalf("failed to open the database: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	return conn
}

// The rows are what a run leaves behind for later, so they have to add up the
// same way the summary does. Only a failed probe says why it failed, and it
// has no latency. Both are NULL otherwise, rather than empty or a zero that
// would drag an average down.
func TestRunTranscript_SQLiteRows(t *testing.T) {
	path := filepath.Join(t.TempDir(), "run.db")

	printer, err := NewSQLitePrinter(Config{Target: "example.com", Port: 443, OutputSQLitePath: path})
	if err != nil {
		t.Fatalf("NewSQLitePrinter() failed: %v", err)
	}

	out := scriptedRun{printer: printer, outcomes: upDownUp}.run(t)

	wantOut := fmt.Sprintf("Probing example.com (93.184.216.34) on port 443 over TCP (resolved in 12.000 ms) - saving the results to: %s\n"+
		"\nProbe and statistics data for \"example.com\" have been saved to the table %q and %q, respectively\n",
		path, printer.probeTableName, printer.statsTableName)
	if out != wantOut {
		t.Errorf("transcript =\n%s\nwant =\n%s", out, wantOut)
	}

	// A second Close is what tells us the first one already happened.
	if err := printer.conn.Close(); err == nil {
		t.Error("the connection is still open after the run")
	}

	conn := openSQLite(t, path)

	got := queryRows(t, conn, fmt.Sprintf(
		`SELECT reachable, hostname, ip_address, port, protocol, latency, typeof(latency),
		        ongoing_successful_probes, ongoing_unsuccessful_probes,
		        failure_reason, ended_uptime, ended_downtime
		 FROM %s ORDER BY rowid`, printer.probeTableName))

	want := [][]string{
		{"1", "example.com", "93.184.216.34", "443", "TCP", "2.1", "real", "1", "0", "null", "null", "null"},
		{"1", "example.com", "93.184.216.34", "443", "TCP", "2.1", "real", "2", "0", "null", "null", "null"},
		{"0", "example.com", "93.184.216.34", "443", "TCP", "null", "null", "0", "1", "connection refused", "2 seconds", "null"},
		{"0", "example.com", "93.184.216.34", "443", "TCP", "null", "null", "0", "2", "connection refused", "null", "null"},
		{"1", "example.com", "93.184.216.34", "443", "TCP", "2.1", "real", "1", "0", "null", "null", "2 seconds"},
		{"1", "example.com", "93.184.216.34", "443", "TCP", "2.1", "real", "2", "0", "null", "null", "null"},
	}
	if !slices.EqualFunc(got, want, slices.Equal) {
		t.Errorf("rows = %q\nwant = %q", got, want)
	}

	got = queryRows(t, conn, fmt.Sprintf("SELECT total_uptime, total_downtime, outages, total_packet_loss_percent FROM %s", printer.statsTableName))
	want = [][]string{{"3 seconds", "2 seconds", "1", "33.33"}}
	if !slices.EqualFunc(got, want, slices.Equal) {
		t.Errorf("statistics = %q, want %q", got, want)
	}
}

// With --resolve-every-probe, the time each lookup took goes into the probe's
// row, the same way the terminal printers put it on the probe line, instead
// of a "Resolved in" line on the terminal for every probe. The lookup that -r
// makes belongs to no probe, so that one is reported on the terminal.
func TestRunTranscript_SQLiteResolvedInColumn(t *testing.T) {
	// A literal IP is looked up without asking a DNS server.
	resolver, err := dns.NewResolver("", time.Second, false, false, nic.NetworkInterface{})
	if err != nil {
		t.Fatalf("dns.NewResolver() failed: %v", err)
	}

	path := filepath.Join(t.TempDir(), "run.db")

	printer, err := NewSQLitePrinter(Config{Target: "127.0.0.1", Port: 443, OutputSQLitePath: path})
	if err != nil {
		t.Fatalf("NewSQLitePrinter() failed: %v", err)
	}

	out := scriptedRun{printer: printer, hostname: "127.0.0.1", outcomes: []bool{true, false}, resolver: resolver}.run(t)

	wantNoLines(t, out, "Resolved in")

	got := queryRows(t, openSQLite(t, path), fmt.Sprintf("SELECT resolved_in_ms FROM %s", printer.probeTableName))
	want := [][]string{{"0.0"}, {"0.0"}}
	if !slices.EqualFunc(got, want, slices.Equal) {
		t.Errorf("resolved_in_ms = %q, want %q", got, want)
	}

	printer = sqliteTestPrinter(t, Config{Target: "127.0.0.1"})

	out = scriptedRun{printer: printer, hostname: "127.0.0.1", outcomes: upDownUp, resolver: resolver, retryResolveAfter: 2}.run(t)

	wantLines(t, out, "Retrying to resolve 127.0.0.1\nResolved in 0.000 ms\n")
}
