package main

import (
	"context"
	"errors"
	"reflect"
	"testing"
)

// D12: serve frees its console only when it is that console's sole process,
// which is the case when Task Scheduler starts it; a serve sharing a user's
// terminal keeps it.
func TestDetachConsoleOnlyWhenSoleProcess(t *testing.T) {
	cases := []struct {
		name     string
		count    uint64
		countErr error
		want     bool
	}{
		{"sole process", 1, nil, true},
		{"no console", 0, nil, false},
		{"shared with a terminal", 2, nil, false},
		{"count failed", 0, errors.New("no console"), false},
	}
	for _, c := range cases {
		freed := false
		got, _ := detachConsoleIfSole(
			func() (uint64, error) { return c.count, c.countErr },
			func() error { freed = true; return nil },
		)
		if got != c.want || freed != c.want {
			t.Errorf("%s: detached = %t freed = %t, want %t", c.name, got, freed, c.want)
		}
	}
}

// D12: serve detaches before it serves, so the window a task-started serve
// was given closes at start.
func TestServeDetachesConsoleBeforeServing(t *testing.T) {
	origDetach, origServe, origFlag := detachTaskConsoleFn, ServeFunc, serviceEnvFlag
	t.Cleanup(func() { detachTaskConsoleFn, ServeFunc, serviceEnvFlag = origDetach, origServe, origFlag })
	t.Setenv("MCP_SERVICE_MODE", "true") // keeps serve from hijacking this test's stdout
	serviceEnvFlag = nil
	var order []string
	detachTaskConsoleFn = func() { order = append(order, "detach") }
	ServeFunc = func(context.Context, string, string, string, string, bool, bool) error {
		order = append(order, "serve")
		return nil
	}
	if err := serveCmd.RunE(serveCmd, nil); err != nil {
		t.Fatal(err)
	}
	if want := []string{"detach", "serve"}; !reflect.DeepEqual(order, want) {
		t.Fatalf("order = %v, want %v", order, want)
	}
}

func TestDetachConsoleReportsFreeFailure(t *testing.T) {
	boom := errors.New("free failed")
	got, err := detachConsoleIfSole(func() (uint64, error) { return 1, nil }, func() error { return boom })
	if got || !errors.Is(err, boom) {
		t.Fatalf("detached = %t err = %v, want false and the free error", got, err)
	}
}
