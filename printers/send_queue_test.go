package printers

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/pouriyajamshidi/tcping/v3/probe"
)

// queueRecorder is a backend for a sendQueue that keeps every batch it was
// sent and every error the queue printed.
type queueRecorder struct {
	mu      sync.Mutex
	batches [][]int
	errors  []string
	// How many sends were tried, the failed ones included.
	attempts int
	// How many sends in a row fail with a "try again" before they work.
	failures int
}

func (r *queueRecorder) send(batch []int) bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.attempts++

	if r.failures > 0 {
		r.failures--
		return true
	}

	r.batches = append(r.batches, slices.Clone(batch))

	return false
}

func (r *queueRecorder) printError(format string, args ...any) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.errors = append(r.errors, fmt.Sprintf(format, args...))
}

func (r *queueRecorder) sent() []int {
	r.mu.Lock()
	defer r.mu.Unlock()

	return slices.Concat(r.batches...)
}

func (r *queueRecorder) tried() int {
	r.mu.Lock()
	defer r.mu.Unlock()

	return r.attempts
}

// This is the whole point of the queue: a backend that takes its time must
// not hold up the probe that hands it the next results.
func TestSendQueueAddDoesNotWaitOnASend(t *testing.T) {
	entered := make(chan struct{}, 1)
	release := make(chan struct{})

	q := newSendQueue(time.Hour, 1000, 0, func([]int) bool {
		select {
		case entered <- struct{}{}:
		default:
		}
		<-release
		return false
	}, func(string, ...any) {})

	q.add(1)

	flushed := make(chan struct{})
	go func() {
		q.flush()
		close(flushed)
	}()
	<-entered

	added := make(chan struct{})
	go func() {
		q.add(2)
		close(added)
	}()

	select {
	case <-added:
	case <-time.After(time.Second):
		t.Error("add waited on a send that was still going")
	}

	close(release)
	<-flushed
	q.close()
}

// With no interval, what is added goes out right away, which is what keeps
// a JSON stream live.
func TestSendQueueWithNoIntervalSendsRightAway(t *testing.T) {
	sent := make(chan []int, 1)

	q := newSendQueue(0, 1, 0, func(batch []int) bool {
		sent <- slices.Clone(batch)
		return false
	}, func(string, ...any) {})

	q.add(7)

	select {
	case got := <-sent:
		if !slices.Equal(got, []int{7}) {
			t.Errorf("sent %v, want [7]", got)
		}
	case <-time.After(time.Second):
		t.Error("nothing was sent without a flush being asked for")
	}

	q.close()
}

// A backend that was down for a while gets everything once it is back, in
// the order it happened.
func TestSendQueueTriesAgainAfterAFailure(t *testing.T) {
	r := &queueRecorder{failures: 1}
	q := newSendQueue(time.Hour, 1000, 0, r.send, r.printError)
	defer q.close()

	q.add(1, 2)
	if q.flush() {
		t.Fatal("flush said everything went out, but the send failed")
	}

	q.add(3)
	if !q.flush() {
		t.Fatal("flush said something was left, but the send worked")
	}

	if got, want := r.sent(), []int{1, 2, 3}; !slices.Equal(got, want) {
		t.Errorf("sent %v, want %v", got, want)
	}
}

// A backend that stays down must not make the queue grow forever, and losing
// results is never done quietly.
func TestSendQueueDropsTheOldestWhenFull(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := &queueRecorder{failures: 1}
		q := newSendQueue(time.Hour, 1000, 3, r.send, r.printError)

		for i := range 5 {
			q.add(i)
			synctest.Wait()
		}
		q.close()

		// 0 and 1 are the oldest, so the rest starts at 2.
		if got, want := r.sent(), []int{2, 3, 4}; !slices.Equal(got, want) {
			t.Errorf("sent %v, want %v", got, want)
		}

		want := []string{"the buffer of unsent results was full, so the 2 oldest were dropped"}
		if !slices.Equal(r.errors, want) {
			t.Errorf("errors = %q, want %q", r.errors, want)
		}
	})
}

// A queue that filled up while the backend was down goes out in requests of
// a sane size, not in one huge one.
func TestSendQueueSendsInBatches(t *testing.T) {
	r := &queueRecorder{}
	q := newSendQueue(time.Hour, 1000, 0, r.send, r.printError)

	q.add(make([]int, 2*1000+1)...)
	q.close()

	var sizes []int
	for _, batch := range r.batches {
		sizes = append(sizes, len(batch))
	}

	if want := []int{1000, 1000, 1}; !slices.Equal(sizes, want) {
		t.Errorf("batch sizes = %v, want %v", sizes, want)
	}
}

// Waiting for the interval with a full batch in line would only fill the
// buffer and drop results a working backend could have taken. Time stands
// still in here unless the test sleeps, so what is sent without a sleep did
// not come from the interval.
func TestSendQueueSendsAFullBatchRightAway(t *testing.T) {
	tests := []struct {
		name      string
		batchSize int
		maxUnsent int
	}{
		{name: "full batch", batchSize: 3, maxUnsent: 100},
		{name: "buffer smaller than a batch", batchSize: 1000, maxUnsent: 3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				r := &queueRecorder{}
				q := newSendQueue(5*time.Second, tt.batchSize, tt.maxUnsent, r.send, r.printError)
				defer q.close()

				q.add(1)
				q.add(2)
				synctest.Wait()
				if got := r.sent(); len(got) != 0 {
					t.Errorf("sent %v before the batch was full", got)
				}

				q.add(3)
				synctest.Wait()
				if got, want := r.sent(), []int{1, 2, 3}; !slices.Equal(got, want) {
					t.Errorf("sent %v once the batch was full, want %v", got, want)
				}

				// The next one is alone again, so it waits for the interval.
				q.add(4)
				time.Sleep(5*time.Second - time.Nanosecond)
				synctest.Wait()
				if got, want := r.sent(), []int{1, 2, 3}; !slices.Equal(got, want) {
					t.Errorf("sent %v before the interval was over, want %v", got, want)
				}

				time.Sleep(time.Nanosecond)
				synctest.Wait()
				if got, want := r.sent(), []int{1, 2, 3, 4}; !slices.Equal(got, want) {
					t.Errorf("sent %v after the interval, want %v", got, want)
				}

				if len(r.errors) != 0 {
					t.Errorf("unexpected errors: %q", r.errors)
				}
			})
		})
	}
}

// A batch is always full while the backend is down. Trying again at every add
// would mean a send and an error per probe.
func TestSendQueueWaitsForTheIntervalAfterAFailure(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := &queueRecorder{failures: 3}
		q := newSendQueue(5*time.Second, 2, 0, r.send, r.printError)
		defer q.close()

		var added []int
		add := func(n int) {
			for range n {
				added = append(added, len(added))
				q.add(len(added) - 1)
				synctest.Wait()
			}
		}

		// The first full batch fails, and so do the next two intervals.
		for i := range 3 {
			add(10)
			if got, want := r.tried(), i+1; got != want {
				t.Fatalf("tried %d sends after %d intervals, want %d", got, i, want)
			}

			time.Sleep(5 * time.Second)
			synctest.Wait()
		}

		// The third interval worked, which sends everything in order.
		if got := r.sent(); !slices.Equal(got, added) {
			t.Errorf("sent %v once the backend was back, want %v", got, added)
		}

		// From here on a full batch does not wait for the interval again.
		add(2)
		if got := r.sent(); !slices.Equal(got, added) {
			t.Errorf("sent %v after the next full batch, want %v", got, added)
		}
	})
}

// A batch that fills up while a send is still going has nobody waiting for it
// at that moment, and must not be left until the interval.
func TestSendQueueSendsWhatFilledUpDuringASend(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := &queueRecorder{}
		release := make(chan struct{})
		q := newSendQueue(time.Hour, 2, 0, func(batch []int) bool {
			<-release
			return r.send(batch)
		}, r.printError)
		defer q.close()

		q.add(1, 2)
		synctest.Wait()
		q.add(3)
		q.add(4)
		close(release)
		synctest.Wait()

		if got, want := r.sent(), []int{1, 2, 3, 4}; !slices.Equal(got, want) {
			t.Errorf("sent %v, want %v", got, want)
		}
	})
}

// The same with adds landing at any point of a send, also right when it ends.
// With a batch of one, anything still waiting is a wakeup that got lost.
func TestSendQueueNeverMissesAFullBatch(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := &queueRecorder{}
		q := newSendQueue(time.Hour, 1, 0, r.send, r.printError)
		defer q.close()

		for i := range 10_000 {
			go q.add(i)
			go q.add(i)
			synctest.Wait()

			if got, want := r.tried(), 2*(i+1); got != want {
				t.Fatalf("%d results were sent without waiting for the interval, want %d", got, want)
			}
		}
	})
}

// The last probes and the final summary are still waiting when tcping exits,
// so closing has to send them.
func TestSendQueueCloseSendsWhatIsLeft(t *testing.T) {
	r := &queueRecorder{}
	q := newSendQueue(time.Hour, 1000, 0, r.send, r.printError)

	q.add(1, 2)
	q.close()

	if got, want := r.sent(), []int{1, 2}; !slices.Equal(got, want) {
		t.Errorf("sent %v, want %v", got, want)
	}

	if len(r.errors) != 0 {
		t.Errorf("unexpected errors: %q", r.errors)
	}
}

// Nothing tries again after close, so what it could not send is lost, and
// that has to be said.
func TestSendQueueCloseReportsWhatIsLost(t *testing.T) {
	r := &queueRecorder{failures: 1}
	q := newSendQueue(time.Hour, 1000, 0, r.send, r.printError)

	q.add(1, 2)
	q.close()

	want := []string{"gave up on 2 results that could not be sent"}
	if !slices.Equal(r.errors, want) {
		t.Errorf("errors = %q, want %q", r.errors, want)
	}
}

// Nothing here flushes by hand, so a send can only come from the interval
// the caller asked for. The default is far longer than the wait.
func TestSendIntervalIsUsed(t *testing.T) {
	tests := []struct {
		name       string
		newPrinter func(url string) (probe.Printer, error)
	}{
		{
			name: "InfluxDB",
			newPrinter: func(url string) (probe.Printer, error) {
				cfg := influxDBTestConfig(url)
				cfg.SendInterval = 10 * time.Millisecond
				return NewInfluxDBPrinter(cfg)
			},
		},
		{
			name: "OTLP",
			newPrinter: func(url string) (probe.Printer, error) {
				return NewOTLPPrinter(Config{OTLPURL: url, SendInterval: 10 * time.Millisecond})
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sent := make(chan struct{}, 100)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				sent <- struct{}{}
				w.WriteHeader(http.StatusNoContent)
			}))
			defer server.Close()

			printer, err := tt.newPrinter(server.URL)
			if err != nil {
				t.Fatal(err)
			}
			defer printer.Shutdown(testStats())

			printer.PrintProbeSuccess(testStats())

			select {
			case <-sent:
			case <-time.After(3 * time.Second):
				t.Error("nothing was sent within the interval")
			}
		})
	}
}

// probeCounter stands in for the server of a printer. It counts the requests
// it got and the probes in the ones it took.
type probeCounter struct {
	mu       sync.Mutex
	marker   string // What is in a request exactly once per probe.
	down     bool
	requests int
	probes   int
}

func (c *probeCounter) RoundTrip(req *http.Request) (*http.Response, error) {
	body, err := io.ReadAll(req.Body)
	if err != nil {
		return nil, err
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	c.requests++
	if c.down {
		return nil, errors.New("the server is down")
	}
	c.probes += strings.Count(string(body), c.marker)

	return &http.Response{StatusCode: http.StatusNoContent, Body: http.NoBody}, nil
}

func (c *probeCounter) setDown(down bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.down = down
}

func (c *probeCounter) counts() (requests, probes int) {
	c.mu.Lock()
	defer c.mu.Unlock()

	return c.requests, c.probes
}

// The printers that wait for an interval have to send a full batch before it
// is over, and still ask a server that is down only once per interval.
func TestFullBatchIsSentBeforeTheInterval(t *testing.T) {
	const (
		interval = 5 * time.Second
		// Room for everything the test sends, so nothing is dropped.
		maxUnsent = 100_000
	)

	tests := []struct {
		name       string
		marker     string
		aBatch     int // Enough probes to fill a batch.
		newPrinter func(t *testing.T, server *probeCounter) probe.Printer
	}{
		{
			name:   "InfluxDB",
			marker: "tcping_tcp,",
			aBatch: 1000,
			newPrinter: func(t *testing.T, server *probeCounter) probe.Printer {
				cfg := influxDBTestConfig("http://localhost:8086")
				cfg.SendInterval = interval
				cfg.MaxUnsent = maxUnsent
				p, err := NewInfluxDBPrinter(cfg)
				if err != nil {
					t.Fatal(err)
				}
				p.client.Transport = server
				return p
			},
		},
		{
			name:   "OTLP",
			marker: `"tcping_probe_success"`,
			aBatch: 250,
			newPrinter: func(t *testing.T, server *probeCounter) probe.Printer {
				p, err := NewOTLPPrinter(Config{OTLPURL: "http://localhost:4318", SendInterval: interval, MaxUnsent: maxUnsent})
				if err != nil {
					t.Fatal(err)
				}
				p.client.Transport = server
				return p
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stderr := captureStderr(t, func() {
				synctest.Test(t, func(t *testing.T) {
					server := &probeCounter{marker: tt.marker}
					printer := tt.newPrinter(t, server)

					probed := 0
					probeTimes := func(n int) {
						for range n {
							printer.PrintProbeSuccess(testStats())
							probed++
							synctest.Wait()
						}
					}

					probeTimes(1)
					if requests, _ := server.counts(); requests != 0 {
						t.Error("a single probe was sent before the interval was over")
					}

					time.Sleep(interval)
					synctest.Wait()
					if _, probes := server.counts(); probes != probed {
						t.Errorf("%d probes were sent after the interval, want %d", probes, probed)
					}

					probeTimes(tt.aBatch)
					if _, probes := server.counts(); probes <= 1 {
						t.Error("a full batch waited for the interval")
					}

					server.setDown(true)
					before, _ := server.counts()
					probeTimes(tt.aBatch)
					for i := range 2 {
						probeTimes(100)
						if requests, _ := server.counts(); requests != before+i+1 {
							t.Errorf("a server that is down got %d requests after %d intervals, want %d", requests-before, i, i+1)
						}

						if i == 1 {
							server.setDown(false)
						}
						time.Sleep(interval)
						synctest.Wait()
					}
					if _, probes := server.counts(); probes != probed {
						t.Errorf("%d probes were sent once the server was back, want %d", probes, probed)
					}

					probeTimes(1)
					printer.Shutdown(testStats())
					if _, probes := server.counts(); probes != probed {
						t.Errorf("%d probes were sent after the exit, want %d", probes, probed)
					}
				})
			})

			if got := strings.Count(stderr, "the server is down"); got != 2 {
				t.Errorf("%d errors were printed, want one for each of the 2 failed sends: %q", got, stderr)
			}
		})
	}
}

func TestSendIntervalDefault(t *testing.T) {
	influxDB, err := NewInfluxDBPrinter(influxDBTestConfig("http://localhost:8086"))
	if err != nil {
		t.Fatal(err)
	}
	defer influxDB.queue.close()

	otlp, err := NewOTLPPrinter(Config{OTLPURL: "http://localhost:4318"})
	if err != nil {
		t.Fatal(err)
	}
	defer otlp.queue.close()

	if influxDB.queue.every != 5*time.Second {
		t.Errorf("InfluxDB sends every %s, want 5s", influxDB.queue.every)
	}

	if otlp.queue.every != 5*time.Second {
		t.Errorf("OTLP sends every %s, want 5s", otlp.queue.every)
	}
}

// The limit the caller asked for has to reach the queue of every printer that
// sends over the network, and leaving it out has to give the default.
func TestMaxUnsentIsUsed(t *testing.T) {
	tests := []struct {
		maxUnsent int
		want      int
	}{
		{maxUnsent: 0, want: 10_000},
		{maxUnsent: 50, want: 50},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprint(tt.maxUnsent), func(t *testing.T) {
			influxDBConfig := influxDBTestConfig("http://localhost:8086")
			influxDBConfig.MaxUnsent = tt.maxUnsent
			influxDB, err := NewInfluxDBPrinter(influxDBConfig)
			if err != nil {
				t.Fatal(err)
			}
			defer influxDB.queue.close()

			otlp, err := NewOTLPPrinter(Config{OTLPURL: "http://localhost:4318", MaxUnsent: tt.maxUnsent})
			if err != nil {
				t.Fatal(err)
			}
			defer otlp.queue.close()

			jsonPrinter, err := NewJSONPrinter(Config{JSONURL: "http://localhost:8000", MaxUnsent: tt.maxUnsent})
			if err != nil {
				t.Fatal(err)
			}
			defer jsonPrinter.stream.queue.close()

			if influxDB.queue.maxUnsent != tt.want {
				t.Errorf("InfluxDB keeps %d results, want %d", influxDB.queue.maxUnsent, tt.want)
			}

			if otlp.queue.maxUnsent != tt.want {
				t.Errorf("OTLP keeps %d results, want %d", otlp.queue.maxUnsent, tt.want)
			}

			if jsonPrinter.stream.queue.maxUnsent != tt.want {
				t.Errorf("JSON keeps %d results, want %d", jsonPrinter.stream.queue.maxUnsent, tt.want)
			}
		})
	}
}
