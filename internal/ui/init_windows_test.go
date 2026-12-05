//go:build windows

package ui

import (
	"errors"
	"testing"

	"golang.org/x/sys/windows"
)

// TestEnableVirtualTerminalHandles pins 0029 R10 to R12 with fake console calls: a handle that is not a console is
// skipped, and every SetConsoleMode error is returned, joined when both handles fail.
func TestEnableVirtualTerminalHandles(t *testing.T) {
	const (
		out = windows.Handle(1)
		er  = windows.Handle(2)
	)
	errOut := errors.New("set stdout refused")
	errErr := errors.New("set stderr refused")
	want := uint32(windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING | windows.ENABLE_PROCESSED_OUTPUT |
		windows.ENABLE_WRAP_AT_EOL_OUTPUT)

	cases := []struct {
		name     string
		getFails bool
		setErrs  map[windows.Handle]error
		wantErrs []error
		wantSets int
	}{
		{name: "not a console", getFails: true, wantSets: 0},
		{name: "set fails on stdout", setErrs: map[windows.Handle]error{out: errOut}, wantErrs: []error{errOut}, wantSets: 2},
		{name: "set fails on stderr", setErrs: map[windows.Handle]error{er: errErr}, wantErrs: []error{errErr}, wantSets: 2},
		{
			name:     "set fails on both",
			setErrs:  map[windows.Handle]error{out: errOut, er: errErr},
			wantErrs: []error{errOut, errErr},
			wantSets: 2,
		},
		{name: "all succeed", wantSets: 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			get := func(_ windows.Handle, mode *uint32) error {
				if tc.getFails {
					return errors.New("not a console")
				}
				*mode = 0
				return nil
			}
			sets := 0
			set := func(h windows.Handle, mode uint32) error {
				sets++
				if mode&want != want {
					t.Errorf("handle %d: mode %#x lacks the flags %#x", h, mode, want)
				}
				return tc.setErrs[h]
			}

			err := enableVirtualTerminal([]windows.Handle{out, er}, get, set)

			if sets != tc.wantSets {
				t.Errorf("SetConsoleMode called %d times, want %d", sets, tc.wantSets)
			}
			if len(tc.wantErrs) == 0 && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
			if len(tc.wantErrs) > 0 && err == nil {
				t.Fatal("the SetConsoleMode error was dropped")
			}
			for _, w := range tc.wantErrs {
				if !errors.Is(err, w) {
					t.Errorf("error %v does not carry %v", err, w)
				}
			}
		})
	}
}
