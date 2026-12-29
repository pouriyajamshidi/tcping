package stats

import (
	"testing"
	"time"
)

func TestFormatMs(t *testing.T) {
	tests := []struct {
		d    time.Duration
		want string
	}{
		{0, "0.000"},
		{1734 * time.Microsecond, "1.734"},
		{3200 * time.Microsecond, "3.200"},
	}

	for _, tt := range tests {
		if got := FormatMs(tt.d); got != tt.want {
			t.Errorf("FormatMs(%v) = %q, want %q", tt.d, got, tt.want)
		}
	}
}

func TestRTTResultUpdate(t *testing.T) {
	var r RTTResult

	samples := []float32{15.5, 10.0, 20.0, 30.0, 1.1, 2.2, 3.3, 4.4}

	for i, s := range samples {
		r.Update(s, uint(i+1)) //nolint:gosec // i+1 is always positive and small
	}

	if r.Min != 1.1 {
		t.Errorf("Min = %v, want 1.1", r.Min)
	}
	if r.Max != 30 {
		t.Errorf("Max = %v, want 30", r.Max)
	}
	if got, want := r.Average, float32(10.8125); got < want-0.0001 || got > want+0.0001 {
		t.Errorf("Average = %v, want %v", got, want)
	}

	// The same number ping would print for these samples, which is the
	// deviation over the whole population and not over a sample of it.
	if got, want := r.StdDev, float32(9.625933); got < want-0.001 || got > want+0.001 {
		t.Errorf("StdDev = %v, want %v", got, want)
	}
}

// Probes that all take the same time have nothing to deviate by, and that
// has to come out as an exact zero rather than as rounding noise. Checked
// after every sample, so a run of a single probe is covered too.
func TestRTTResultUpdate_IdenticalSamplesHaveNoDeviation(t *testing.T) {
	var r RTTResult

	for i := 1; i <= 5; i++ {
		r.Update(7.5, uint(i)) //nolint:gosec // i is always positive and small

		if r.Min != 7.5 || r.Max != 7.5 || r.Average != 7.5 {
			t.Errorf("after %d samples: RTTResult = %+v, want Min=Max=Average=7.5", i, r)
		}
		if r.StdDev != 0 {
			t.Errorf("after %d samples: StdDev = %v, want 0", i, r.StdDev)
		}
	}
}

// A long run has to keep tracking the latency. With a float32 average each
// late sample moved it by less than a float32 can hold, so it got stuck.
// At 10 ms that takes millions of probes. A large average that changes by
// very little gets there much sooner, so here it would never leave 1000.
func TestRTTResultUpdate_LongRun(t *testing.T) {
	var r RTTResult

	const half = 200_000
	for i := uint(1); i <= 2*half; i++ {
		rtt := float32(1000)
		if i > half {
			rtt = 1001
		}
		r.Update(rtt, i)
	}

	if got, want := r.Average, float32(1000.5); got < want-0.001 || got > want+0.001 {
		t.Errorf("Average = %v, want %v", got, want)
	}
	// A float32 sum of squares is off by only 0.000003 this early on.
	if got, want := r.StdDev, float32(0.5); got < want-0.000001 || got > want+0.000001 {
		t.Errorf("StdDev = %v, want %v", got, want)
	}
}

// A shorter outage that comes later must not take the place of the longest one.
func TestSetLongestDuration_KeepsTheLongest(t *testing.T) {
	start := time.Date(2026, 9, 2, 10, 48, 20, 0, time.UTC)

	var got LongestTime
	SetLongestDuration(start, 3*time.Second, &got)
	SetLongestDuration(start.Add(time.Minute), 8*time.Second, &got)
	SetLongestDuration(start.Add(2*time.Minute), 5*time.Second, &got)

	want := LongestTime{
		Start:    start.Add(time.Minute),
		End:      start.Add(time.Minute + 8*time.Second),
		Duration: 8 * time.Second,
	}
	if got != want {
		t.Errorf("longest = %+v, want %+v", got, want)
	}
}

// TestRuntimeDuration_AgreesWithUptime guards the mismatch where a 6.6
// second run reported "00:00:06" next to a "7 seconds" uptime, because
// RuntimeDuration truncated while FormatDuration rounded.
func TestRuntimeDuration_AgreesWithUptime(t *testing.T) {
	tests := []struct {
		name        string
		elapsed     time.Duration
		wantRuntime string
		wantUptime  string
	}{
		{"rounds down", 6200 * time.Millisecond, "00:00:06", "6 seconds"},
		{"half rounds up", 6500 * time.Millisecond, "00:00:07", "7 seconds"},
		{"rounds up", 6600 * time.Millisecond, "00:00:07", "7 seconds"},
		{"just under a minute", 59700 * time.Millisecond, "00:01:00", "1 minute"},
		{"past a day", 25*time.Hour + 2*time.Minute + 3*time.Second, "25:02:03", "25 hours 2 minutes 3 seconds"},
	}

	start := time.Date(2026, 9, 2, 10, 48, 20, 0, time.UTC)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &Statistics{StartTime: start, EndTime: start.Add(tt.elapsed)}

			if got := s.RuntimeDuration(); got != tt.wantRuntime {
				t.Errorf("RuntimeDuration() = %q, want %q", got, tt.wantRuntime)
			}

			if got := FormatDuration(tt.elapsed); got != tt.wantUptime {
				t.Errorf("FormatDuration(%v) = %q, want %q", tt.elapsed, got, tt.wantUptime)
			}
		})
	}
}

// TestFormatDuration_NoSixtySeconds makes sure the seconds part never
// carries over, which used to print 1m59.7s as "1 minute 60 seconds".
func TestFormatDuration_NoSixtySeconds(t *testing.T) {
	tests := []struct {
		d    time.Duration
		want string
	}{
		{119700 * time.Millisecond, "2 minutes"},
		{3599700 * time.Millisecond, "1 hour"},
	}

	for _, tt := range tests {
		if got := FormatDuration(tt.d); got != tt.want {
			t.Errorf("FormatDuration(%v) = %q, want %q", tt.d, got, tt.want)
		}
	}
}

// TestFormatDuration_UnitPerPart makes sure every part gets its own
// singular or plural and the zero parts are left out. It used to print
// "2 minutes 1 seconds" and "2 hours 0 minutes 0 seconds".
func TestFormatDuration_UnitPerPart(t *testing.T) {
	tests := []struct {
		d    time.Duration
		want string
	}{
		{90 * time.Second, "1 minute 30 seconds"},
		{2*time.Minute + time.Second, "2 minutes 1 second"},
		{time.Hour + time.Minute + 5*time.Second, "1 hour 1 minute 5 seconds"},
		{2 * time.Hour, "2 hours"},
		{time.Hour + 5*time.Second, "1 hour 5 seconds"},
		{2*time.Hour + 3*time.Minute, "2 hours 3 minutes"},
	}

	for _, tt := range tests {
		if got := FormatDuration(tt.d); got != tt.want {
			t.Errorf("FormatDuration(%v) = %q, want %q", tt.d, got, tt.want)
		}
	}
}

// TestFormatDuration_SubSecond guards against reporting a gap that really
// happened as "0 seconds", which is what a Ctrl+C in the middle of a probe
// used to produce on the "longest downtime" line.
func TestFormatDuration_SubSecond(t *testing.T) {
	tests := []struct {
		d    time.Duration
		want string
	}{
		{0, "0 seconds"},
		{40 * time.Millisecond, "40.000 ms"},
		{300 * time.Millisecond, "0.3 seconds"},
		{892 * time.Millisecond, "0.9 seconds"},
		{999 * time.Millisecond, "1.0 seconds"},
		{time.Second, "1 second"},
	}

	for _, tt := range tests {
		if got := FormatDuration(tt.d); got != tt.want {
			t.Errorf("FormatDuration(%v) = %q, want %q", tt.d, got, tt.want)
		}
	}
}

func TestCertHelpers(t *testing.T) {
	s := &Statistics{}

	if got := s.CertExpiryStr(); got != "" {
		t.Errorf("CertExpiryStr() with no certificate = %q, want an empty string", got)
	}

	if got := s.CertDaysRemaining(); got != 0 {
		t.Errorf("CertDaysRemaining() with no certificate = %d, want 0", got)
	}

	s.HTTP.CertExpiry = time.Date(2030, 1, 2, 3, 4, 5, 0, time.UTC)

	if got, want := s.CertExpiryStr(), "2030-01-02"; got != want {
		t.Errorf("CertExpiryStr() = %q, want %q", got, want)
	}

	tests := []struct {
		left time.Duration
		want int
	}{
		{10*24*time.Hour + time.Hour, 10},
		{5 * time.Hour, 0},
		{-time.Hour, -1},
		{-25 * time.Hour, -2},
	}

	for _, tt := range tests {
		s.HTTP.CertExpiry = time.Now().Add(tt.left)

		if got := s.CertDaysRemaining(); got != tt.want {
			t.Errorf("CertDaysRemaining() with %v left = %d, want %d", tt.left, got, tt.want)
		}
	}
}

func TestUDPResultStr(t *testing.T) {
	tests := []struct {
		name string
		udp  UDPInfo
		want string
	}{
		{name: "an echo beats a plain reply", udp: UDPInfo{Echoed: true, ReplySize: 8}, want: "echoed"},
		{name: "a reply that is not our payload", udp: UDPInfo{ReplySize: 40}, want: "replied"},
		{name: "an ICMP refusal", udp: UDPInfo{Rejected: true}, want: "port unreachable"},
		{name: "silence", udp: UDPInfo{}, want: "no reply"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := (&Statistics{UDP: tt.udp}).UDPResultStr(); got != tt.want {
				t.Errorf("UDPResultStr = %q, want %q", got, tt.want)
			}
		})
	}
}
