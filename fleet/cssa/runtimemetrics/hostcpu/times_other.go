//go:build !linux && !darwin && !windows

package hostcpu

// readHost is unsupported off Linux, macOS and Windows (row C3), and links
// no gopsutil (row X8).
func readHost() (reading, error) { return reading{}, errUnsupported }
