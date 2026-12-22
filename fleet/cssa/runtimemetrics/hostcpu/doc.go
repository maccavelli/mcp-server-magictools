// Package hostcpu is the opt-in host CPU sampler (0046 MADR rows C7 and
// C8): host.cpu.utilization, the host's busy share of CPU time between two
// sampler ticks, as one observable gauge on a meter of scope cssa.runtime.
//
// A host registers it explicitly, beside runtimemetrics.Register:
//
//	reg, err := hostcpu.Register(engine)
//
// On Linux, macOS and Windows a reading is gopsutil's cpu.Times(false). Its
// total is the sum of User, Nice, System, Idle, Iowait, Irq, Softirq and
// Steal, and its idle time is Idle plus Iowait. Guest and GuestNice are left
// out, because Linux already counts them in User and Nice. The first reading,
// one whose total has not grown, and one whose idle time went backwards while
// the total grew (iowait can; row C9) are unavailable with reason not_ready,
// and the skipped reading becomes the baseline. A failed read is the
// instrument's collector_error. On any other GOOS the figure is unavailable
// with reason unsupported_os, and gopsutil is not linked.
//
// Importing this package links github.com/shirou/gopsutil/v4/cpu, whose
// package init reads the host's CPU times twice at program start, Times(false)
// and Times(true) (and, on Linux, the HOST_PROC environment variable). On
// macOS it also links github.com/ebitengine/purego/internal/fakecgo, which a
// build with CGO_ENABLED=0 (how releases are built) uses as a stand-in cgo
// runtime: it sets runtime.iscgo through linkname and replaces the runtime's
// _cgo_init, _cgo_thread_start and _cgo_setenv hooks, so threads start through
// pthread and setenv goes through libc. A build with CGO_ENABLED=1 links
// runtime/cgo instead. No cgo toolchain is needed, and the MagicTools binary
// already links the same fakecgo through gopsutil. That is row X1's one
// exception; no other fleet/cssa package links gopsutil (row X8).
package hostcpu
