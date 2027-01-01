package printers

import (
	"sync"
	"time"
)

// Used when the caller did not ask for a limit. At one probe a second that is
// somewhere between a quarter of an hour and a few hours of results, depending
// on the backend and the probe type, and it takes 2 to 5 MB.
const defaultMaxUnsent = 10_000

// sendQueue holds the results a printer has not sent yet and sends them from
// a goroutine of its own, so the probing never waits on the network. A
// result is one item of whatever the backend takes: a line for InfluxDB, a
// metric for OTLP, an event for a JSON stream.
type sendQueue[T any] struct {
	// send sends one batch, reports its own errors, and says whether the
	// batch is worth trying again, which is the case when the backend could
	// not be reached.
	send       func(batch []T) (retry bool)
	printError func(format string, args ...any)

	// How long what is waiting is held before it is sent, unless a full batch
	// is there sooner. Zero sends it as soon as it is added.
	every time.Duration
	// The most results a single send carries, and how many have to be waiting
	// to send them before the interval is over.
	batchSize int
	// The most results held while the backend cannot be reached. Past that
	// the oldest are dropped, so a backend that stays down does not make
	// tcping grow forever.
	maxUnsent int

	mu      sync.Mutex
	pending []T
	dropped int // How many were thrown away since that was last reported.

	// Told about every add, in case that filled a batch or there is no
	// interval to wait for.
	added   chan struct{}
	stop    chan struct{}
	stopped chan struct{}
}

// newSendQueue starts a sendQueue that hands what it is given to send, right
// away when every is zero, and otherwise once per interval or as soon as
// batchSize results are waiting. It sends at most batchSize results at a time
// and holds at most maxUnsent, or defaultMaxUnsent when that is zero.
func newSendQueue[T any](every time.Duration, batchSize, maxUnsent int, send func([]T) bool, printError func(string, ...any)) *sendQueue[T] {
	if maxUnsent <= 0 {
		maxUnsent = defaultMaxUnsent
	}

	// No more than maxUnsent are ever waiting, so a larger batch would never
	// fill up.
	batchSize = min(batchSize, maxUnsent)

	q := &sendQueue[T]{
		send:       send,
		printError: printError,
		every:      every,
		batchSize:  batchSize,
		maxUnsent:  maxUnsent,
		added:      make(chan struct{}, 1),
		stop:       make(chan struct{}),
		stopped:    make(chan struct{}),
	}

	go q.run()

	return q
}

// add puts results in line to be sent. It never waits on the network.
func (q *sendQueue[T]) add(items ...T) {
	q.mu.Lock()
	q.pending = append(q.pending, items...)
	q.trim()
	q.mu.Unlock()

	// One waiting signal is enough, since a flush sends everything.
	select {
	case q.added <- struct{}{}:
	default:
	}
}

// trim drops the oldest results once there are more than the limit, and
// counts them so flush can say so. It must be called with mu held.
func (q *sendQueue[T]) trim() {
	if over := len(q.pending) - q.maxUnsent; over > 0 {
		clear(q.pending[:over])
		q.pending = q.pending[over:]
		q.dropped += over
	}
}

// run sends what is waiting until close is called: as soon as it is added
// when every is zero, and otherwise once per interval or as soon as a batch is
// full, whichever comes first.
func (q *sendQueue[T]) run() {
	defer close(q.stopped)

	if q.every == 0 {
		for {
			select {
			case <-q.stop:
				return

			case <-q.added:
				q.flush()
			}
		}
	}

	ticker := time.NewTicker(q.every)
	defer ticker.Stop()

	// A failed send leaves its batch waiting, so while the backend is down a
	// batch can be full at every add. Only the interval tries again then, or
	// every probe would end in a send and an error.
	failed := false

	for {
		select {
		case <-q.stop:
			return

		case <-ticker.C:
			failed = !q.flush()

		case <-q.added:
			if !failed && q.batchIsFull() {
				failed = !q.flush()
			}
		}
	}
}

// batchIsFull says whether enough results are waiting to send them before the
// interval is over.
func (q *sendQueue[T]) batchIsFull() bool {
	q.mu.Lock()
	defer q.mu.Unlock()

	return len(q.pending) >= q.batchSize
}

// flush sends everything waiting, a batch at a time, and reports whether all
// of it went out. A batch that has to be tried again goes back to the front
// of the line and ends the flush, so a backend that is down is asked once
// per interval, or once per add, rather than over and over. Only run calls
// it, and close once run has ended, so two of them never send at once.
func (q *sendQueue[T]) flush() bool {
	for {
		q.mu.Lock()
		dropped := q.dropped
		q.dropped = 0
		n := min(len(q.pending), q.batchSize)
		// Capped at n, so putting it back below cannot write over what
		// add appended in the meantime.
		batch := q.pending[:n:n]
		q.pending = q.pending[n:]
		if len(q.pending) == 0 {
			q.pending = nil
		}
		q.mu.Unlock()

		if dropped > 0 {
			q.printError("the buffer of unsent results was full, so the %d oldest were dropped", dropped)
		}

		if len(batch) == 0 {
			return true
		}

		if !q.send(batch) {
			continue
		}

		q.mu.Lock()
		q.pending = append(batch, q.pending...)
		q.trim()
		q.mu.Unlock()

		return false
	}
}

// close stops the goroutine and sends what is still waiting, so the last
// probes and the final summary are not lost. Whatever cannot be sent by then
// is reported, since nothing is going to try again.
func (q *sendQueue[T]) close() {
	close(q.stop)
	<-q.stopped

	if q.flush() {
		return
	}

	q.mu.Lock()
	defer q.mu.Unlock()

	q.printError("gave up on %d results that could not be sent", len(q.pending)+q.dropped)
}
