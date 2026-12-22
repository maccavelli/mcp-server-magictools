package cssa

import (
	"context"
	"sync"
	"time"
)

// sinkBatch is the most records one Write carries.
const sinkBatch = 256

// reserveShare is the share of a sink queue reserved for ERROR and FATAL
// records, in percent (section 8, "Logs, events, spans"; row P1).
const reserveShare = 10

// sinkWorker runs one sink on its own goroutine behind a bounded queue, so a
// stalled sink never blocks another sink or the caller (row L4). The worker
// alone writes and closes its sink, so no Write starts after Close, and
// Close runs once the worker has written its last batch (row X2).
type sinkWorker struct {
	e        *Engine
	s        Sink
	capacity int
	reserve  int

	mu          sync.Mutex
	q           []Record
	stopped     bool
	abandoned   bool
	started     bool
	dropped     int64
	byKey       map[string]int64
	cancelWrite context.CancelFunc

	wake     chan struct{}
	done     chan struct{}
	closeErr error // set by the worker before done closes
}

func newSinkWorker(e *Engine, s Sink) *sinkWorker {
	c := e.sizes.SinkQueue
	return &sinkWorker{e: e, s: s, capacity: c, reserve: max(1, c*reserveShare/100),
		byKey: map[string]int64{}, wake: make(chan struct{}, 1), done: make(chan struct{})}
}

// dropKey names a drop by kind, and by severity for a log record.
func dropKey(r *Record) string {
	if r.Log != nil {
		return string(r.Kind) + "/" + SeverityText(r.Log.SeverityNumber)
	}
	return string(r.Kind)
}

// enqueue never blocks. A non-error record is refused once the queue
// reaches its reserved share; an error-class record only when it is full.
func (w *sinkWorker) enqueue(r Record, errClass bool) {
	w.mu.Lock()
	n := len(w.q)
	if w.stopped || n >= w.capacity || (!errClass && n >= w.capacity-w.reserve) {
		w.dropped++
		w.byKey[dropKey(&r)]++
		w.mu.Unlock()
		return
	}
	w.q = append(w.q, r)
	w.mu.Unlock()
	w.signal()
}

func (w *sinkWorker) signal() {
	select {
	case w.wake <- struct{}{}:
	default:
	}
}

// dropLocked counts recs as dropped. w.mu is held.
func (w *sinkWorker) dropLocked(recs []Record) {
	w.dropped += int64(len(recs))
	for i := range recs {
		w.byKey[dropKey(&recs[i])]++
	}
}

func (w *sinkWorker) stats() (int, int, int64, map[string]int64) {
	w.mu.Lock()
	defer w.mu.Unlock()
	m := make(map[string]int64, len(w.byKey))
	for k, v := range w.byKey {
		m[k] = v
	}
	return len(w.q), w.capacity, w.dropped, m
}

func (w *sinkWorker) start() {
	w.mu.Lock()
	if w.started {
		w.mu.Unlock()
		return
	}
	w.started = true
	w.mu.Unlock()
	w.e.workers.Add(1)
	go w.run()
}

// next takes the next batch, or reports that the worker is to exit: its
// queue drained after close, or abandoned.
func (w *sinkWorker) next() ([]Record, context.Context, bool) {
	for {
		w.mu.Lock()
		if w.abandoned || (len(w.q) == 0 && w.stopped) {
			w.mu.Unlock()
			return nil, nil, false
		}
		if len(w.q) == 0 {
			w.mu.Unlock()
			<-w.wake
			continue
		}
		n := min(len(w.q), sinkBatch)
		batch := append([]Record(nil), w.q[:n]...)
		w.q = w.q[n:]
		ctx, cancel := context.WithTimeout(context.Background(), w.e.sizes.SinkDeadline)
		w.cancelWrite = cancel
		w.mu.Unlock()
		return batch, ctx, true
	}
}

func (w *sinkWorker) run() {
	defer w.e.workers.Done()
	defer close(w.done)
	defer w.closeSink()
	for {
		batch, ctx, ok := w.next()
		if !ok {
			return
		}
		err := w.s.Write(ctx, batch)
		w.mu.Lock()
		w.cancelWrite()
		w.cancelWrite = nil
		if err != nil {
			w.dropLocked(batch)
		}
		w.mu.Unlock()
	}
}

// closeSink closes the sink on the worker's goroutine, after its last write.
func (w *sinkWorker) closeSink() {
	ctx, cancel := context.WithTimeout(context.Background(), w.e.sizes.SinkDeadline)
	defer cancel()
	w.closeErr = w.s.Close(ctx)
}

// close stops admission to the sink and waits, within ctx, for its worker to
// drain the queue and close the sink. When ctx ends first, the sink is
// abandoned: the queue is dropped and counted, an in-flight write's context
// is cancelled, and the worker closes the sink when that write returns.
func (w *sinkWorker) close(ctx context.Context) error {
	w.start()
	w.mu.Lock()
	w.stopped = true
	w.mu.Unlock()
	w.signal()
	select {
	case <-w.done:
		return w.closeErr
	case <-ctx.Done():
	}
	w.mu.Lock()
	select {
	case <-w.done:
		w.mu.Unlock()
		return w.closeErr
	default:
	}
	w.abandoned = true
	n := len(w.q)
	w.dropLocked(w.q)
	w.q = nil
	if w.cancelWrite != nil {
		w.cancelWrite()
	}
	w.mu.Unlock()
	w.signal()
	return fail("shutdown", ErrUnavailable, "sink %s did not drain before the deadline: %d queued records dropped; it closes after its last write returns", w.s.Name(), n)
}

type realClock struct{}

func (realClock) Now() time.Time { return time.Now() }

func (realClock) NewTimer(d time.Duration) Timer { return realTimer{time.NewTimer(d)} }

type realTimer struct{ t *time.Timer }

func (t realTimer) C() <-chan time.Time        { return t.t.C }
func (t realTimer) Stop() bool                 { return t.t.Stop() }
func (t realTimer) Reset(d time.Duration) bool { return t.t.Reset(d) }
