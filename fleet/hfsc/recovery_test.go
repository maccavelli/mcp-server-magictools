package hfsc

import (
	"context"
	"errors"
	"io"
	"path/filepath"
	"testing"
)

type crashPanic struct{}

// TestRecoveryAtEachCommitStep (row S7, fault-injected): a crash before step
// 3, between 3 and 4, between 4 and 5, and between 5 and 6 recovers as the
// row decides when the instance is opened again.
func TestRecoveryAtEachCommitStep(t *testing.T) {
	cases := []struct {
		step      string
		wantState State
		wantErr   error
	}{
		{"reserved", "", ErrUncertain},     // before 3: staging deleted, uncertain
		{"journaled", StateAborted, nil},   // 3-4: rolled back
		{"linked", StateCommitted, nil},    // 4-5: completed from the journal
		{"published", StateCommitted, nil}, // 5-6: receipt served
	}
	for _, tc := range cases {
		t.Run(tc.step, func(t *testing.T) {
			s, env := newTestStore(t, func(e *storeEnv) {
				e.hooks.step = func(name string) error {
					if name == tc.step {
						panic(crashPanic{})
					}
					return nil
				}
			})
			spec := textSpec(t)
			u, err := s.Create(context.Background(), spec)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := u.Write([]byte("crash-test content")); err != nil {
				t.Fatal(err)
			}
			func() {
				defer func() {
					if r := recover(); r == nil {
						t.Fatal("the planted crash did not fire")
					} else if _, ok := r.(crashPanic); !ok {
						panic(r)
					}
				}()
				_, _ = u.Commit(context.Background())
			}()
			id := s.instID
			crash(s)
			env.hooks.step = nil
			checkRecovered(t, reopen(t, env, id), spec.OperationKey, tc.wantState, tc.wantErr)
		})
	}
}

func checkRecovered(t *testing.T, s *Store, op OperationKey, wantState State, wantErr error) {
	t.Helper()
	if names := listDir(t, filepath.Join(s.instDir, "staging")); len(names) != 0 {
		t.Errorf("staging after recovery: %v", names)
	}
	st, err := s.Status(context.Background(), op)
	if wantErr != nil {
		if !errors.Is(err, wantErr) {
			t.Fatalf("Status = %+v, %v; want %v", st, err, wantErr)
		}
		return
	}
	if err != nil {
		t.Fatalf("Status: %v", err)
	}
	if st.State != wantState {
		t.Fatalf("state = %q, want %q", st.State, wantState)
	}
	if wantState != StateCommitted {
		if n := s.Usage(); n.Objects != 0 || n.Publications != 0 || n.Committed != 0 {
			t.Errorf("usage after rollback = %+v", n)
		}
		return
	}
	if st.Receipt == nil {
		t.Fatal("committed without a receipt")
	}
	o, err := s.Open(context.Background(), st.Receipt.Publication.ID)
	if err != nil {
		t.Fatalf("Open after recovery: %v", err)
	}
	defer o.Close()
	if b, err := io.ReadAll(o); err != nil || string(b) != "crash-test content" {
		t.Errorf("content after recovery = %q, %v", b, err)
	}
}
