package metric

import (
	"context"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
)

// obsInst is an observable instrument: its callback runs on the engine's
// sampler, in Collect, never at registration and never on a read (row C4).
// An observable counter reports the observed cumulative value from the
// registration's start. A gauge's callback may observe an attribute set as
// unavailable, unsupported_os or not_ready, instead of a value (row C5).
//
// A callback that fails reports no value (row C2): a gauge's last attribute
// sets, or one point with none, are reported unavailable with reason
// collector_error; a sum reports nothing, so its window keeps its last value.
// The failure is reported once, when it starts or its error changes, as a
// WARN log record naming the descriptor, the last success and the error.
type obsInst struct {
	st    *engineState
	d     cssa.Descriptor
	scope cssa.Scope
	gauge bool
	f     func(context.Context, Observer) error
	start time.Time

	mu          sync.Mutex
	lastSets    []cssa.Attributes
	lastSuccess time.Time
	lastErr     string
}

// observation is the Observer one callback run is given.
type observation struct {
	in   *obsInst
	mu   sync.Mutex
	done bool
	pts  map[string]obsPoint
}

// obsPoint is one attribute set's observation: a value, or, on a gauge, the
// reason it is unavailable (row C5).
type obsPoint struct {
	attrs  cssa.Attributes
	v      cssa.Num
	reason string
}

// Reasons an Observer may give for an unavailable gauge point (row C5).
const (
	reasonUnsupportedOS = "unsupported_os"
	reasonNotReady      = "not_ready"
)

func (o *observation) observe(v cssa.Num, attrs []cssa.Attribute) {
	in := o.in
	ok := checkNum(&in.d, v) && !(in.d.Monotonic && (v.I < 0 || v.F < 0))
	o.record(obsPoint{v: v}, ok, attrs)
}

// ObserveUnavailable observes, for attrs, a gauge point that is unavailable
// for reason unsupported_os or not_ready (row C5); anything else is dropped
// and counted invalid.
func (o *observation) ObserveUnavailable(reason string, attrs ...cssa.Attribute) {
	ok := o.in.gauge && (reason == reasonUnsupportedOS || reason == reasonNotReady)
	o.record(obsPoint{reason: reason}, ok, attrs)
}

// record keeps p for attrs when ok and the attributes pass, else counts the
// drop.
func (o *observation) record(p obsPoint, ok bool, attrs []cssa.Attribute) {
	in := o.in
	set, setOK := checkAttrs(&in.d, attrs)
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.done {
		return
	}
	_, seen := o.pts[set.key]
	switch {
	case !ok || !setOK:
		in.st.count(reasonInvalid)
	case !seen && len(o.pts) >= maxSets:
		in.st.count(reasonCardinality)
	default:
		p.attrs = set.attrs
		o.pts[set.key] = p
	}
}

// ObserveInt64 observes an integer value for attrs.
func (o *observation) ObserveInt64(v int64, attrs ...cssa.Attribute) {
	o.observe(cssa.IntNum(v), attrs)
}

// ObserveFloat64 observes a double value for attrs.
func (o *observation) ObserveFloat64(v float64, attrs ...cssa.Attribute) {
	o.observe(cssa.DoubleNum(v), attrs)
}

// run calls the callback, turning a panic into an error.
func (in *obsInst) run(ctx context.Context, o *observation) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("callback panicked: %v", r)
		}
	}()
	return in.f(ctx, o)
}

func (in *obsInst) collect(ctx context.Context, now time.Time, out []cssa.Record) []cssa.Record {
	o := &observation{in: in, pts: map[string]obsPoint{}}
	err := in.run(ctx, o)
	o.mu.Lock()
	o.done = true
	pts := o.pts
	o.mu.Unlock()
	in.mu.Lock()
	defer in.mu.Unlock()
	if err != nil {
		return in.failed(now, err, out)
	}
	in.lastErr, in.lastSuccess, in.lastSets = "", now, nil
	for _, k := range sortedKeys(pts) {
		p := pts[k]
		in.lastSets = append(in.lastSets, p.attrs)
		body := &cssa.MetricBody{DescriptorID: in.d.ID, Attributes: slices.Clone(p.attrs)}
		v := p.v
		switch {
		case in.gauge && p.reason != "":
			body.Gauge = &cssa.GaugePoint{Status: "unavailable", Reason: p.reason}
		case in.gauge:
			body.Gauge = &cssa.GaugePoint{Value: &v}
		default:
			body.StartTime, body.Sum = notAfter(in.start, now), &cssa.SumPoint{Value: v}
		}
		out = append(out, metricRecord(in.scope, now, body))
	}
	return out
}

// failed reports a failed run: no value, and the failure once. in.mu is held.
func (in *obsInst) failed(now time.Time, err error, out []cssa.Record) []cssa.Record {
	if in.gauge {
		sets := in.lastSets
		if len(sets) == 0 {
			sets = []cssa.Attributes{nil}
		}
		for _, a := range sets {
			out = append(out, metricRecord(in.scope, now, &cssa.MetricBody{DescriptorID: in.d.ID, Attributes: slices.Clone(a),
				Gauge: &cssa.GaugePoint{Status: "unavailable", Reason: "collector_error"}}))
		}
	}
	msg := err.Error()
	if msg == in.lastErr {
		return out
	}
	in.lastErr = msg
	last := "never"
	if !in.lastSuccess.IsZero() {
		last = in.lastSuccess.UTC().Format(time.RFC3339Nano)
	}
	return append(out, cssa.Record{Time: now, Scope: in.scope, Kind: cssa.KindLog,
		Attributes: cssa.Attributes{cssa.String("descriptor", string(in.d.ID)), cssa.String("last_success", last)},
		Log: &cssa.LogBody{SeverityNumber: cssa.LevelWarnNumber, SeverityText: cssa.SeverityText(cssa.LevelWarnNumber),
			Body: "metric collector failed: " + string(in.d.ID), Error: &cssa.ErrorInfo{Type: "collector_error", Message: msg}}})
}

type registration struct {
	st   *engineState
	id   cssa.DescriptorID
	in   *obsInst
	once sync.Once
}

// Unregister removes the instrument from the sampler; later calls do nothing.
func (r *registration) Unregister() error {
	r.once.Do(func() { r.st.unbind(r.id, r.in) })
	return nil
}

func (m *Meter) observable(id cssa.DescriptorID, w want, f func(context.Context, Observer) error) (Registration, error) {
	if f == nil {
		return nil, &cssa.Error{Op: opMetric, Code: cssa.CodeInvalidRecord, Err: fmt.Errorf("%w: nil callback for %s", cssa.ErrInvalid, id)}
	}
	d, err := m.descriptor(id, w)
	if err != nil {
		return nil, err
	}
	in := &obsInst{st: m.st, d: d, scope: m.scope, gauge: w.instrument == instGauge, f: f, start: m.st.now()}
	if _, err := m.st.bind(id, false, "observable", func() instrument { return in }); err != nil {
		return nil, err
	}
	return &registration{st: m.st, id: id, in: in}, nil
}

// ObservableCounter registers f to observe a monotonic sum's cumulative
// value on the sampler.
func (m *Meter) ObservableCounter(d cssa.DescriptorID, f func(context.Context, Observer) error) (Registration, error) {
	return m.observable(d, want{instrument: instSum, monotonic: 1}, f)
}

// ObservableUpDownCounter registers f to observe a non-monotonic sum's
// cumulative value on the sampler.
func (m *Meter) ObservableUpDownCounter(d cssa.DescriptorID, f func(context.Context, Observer) error) (Registration, error) {
	return m.observable(d, want{instrument: instSum, monotonic: 0}, f)
}

// ObservableGauge registers f to observe a gauge on the sampler.
func (m *Meter) ObservableGauge(d cssa.DescriptorID, f func(context.Context, Observer) error) (Registration, error) {
	return m.observable(d, want{instrument: instGauge, monotonic: -1}, f)
}
