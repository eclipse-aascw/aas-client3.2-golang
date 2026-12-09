// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package livetests

import (
	"fmt"
	"runtime"
	"slices"
	"sync"
	"testing"
)

// expectFailureOn runs check, which is expected to fail against targets due
// to a known bug of the server, explained in note with a link to its issue.
//
// Against the other targets, check runs as usual, so a known bug of one server
// does not hide a regression of another. Against targets, the failures of
// check are only logged, and the test fails if check passes: the bug is
// fixed, and the mark should be removed. This is the counterpart of
// expected_failure_on of aas-client3.2-python, whose unexpected successes fail
// the run as well.
func expectFailureOn(t *testing.T, note string, targets []string, check func(t testing.TB)) {
	t.Helper()
	if !slices.Contains(targets, target()) {
		check(t)
		return
	}

	recorder := &failureRecorder{TB: t}
	done := make(chan struct{})
	go func() {
		defer close(done)
		check(recorder)
	}()
	<-done

	if !recorder.Failed() {
		t.Fatalf(
			"Expected a failure against %s due to a known bug, but the check passed; "+
				"remove the mark if the bug is fixed: %s",
			target(), note,
		)
	}
	t.Logf("Expected failure against %s (%s): %v", target(), note, recorder.messages)
}

// failureRecorder records the failures of a check instead of failing the
// test. Everything else, such as the cleanups, goes to the test.
type failureRecorder struct {
	testing.TB

	mu       sync.Mutex
	failed   bool
	messages []string
}

func (r *failureRecorder) record(message string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.failed = true
	if message != "" {
		r.messages = append(r.messages, message)
	}
}

func (r *failureRecorder) Fail()                             { r.record("") }
func (r *failureRecorder) Error(args ...any)                 { r.record(fmt.Sprint(args...)) }
func (r *failureRecorder) Errorf(format string, args ...any) { r.record(fmt.Sprintf(format, args...)) }

func (r *failureRecorder) FailNow() {
	r.record("")
	runtime.Goexit()
}

func (r *failureRecorder) Fatal(args ...any) {
	r.record(fmt.Sprint(args...))
	runtime.Goexit()
}

func (r *failureRecorder) Fatalf(format string, args ...any) {
	r.record(fmt.Sprintf(format, args...))
	runtime.Goexit()
}

func (r *failureRecorder) Failed() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.failed
}

// TestExpectFailureOn checks the helper itself, without a server.
func TestExpectFailureOn(t *testing.T) {
	t.Setenv(targetVariable, "some-target")

	recorder := &failureRecorder{TB: t}
	done := make(chan struct{})
	go func() {
		defer close(done)
		recorder.Fatalf("boom %d", 1)
		t.Error("Fatalf must stop the check")
	}()
	<-done
	if !recorder.Failed() || len(recorder.messages) != 1 || recorder.messages[0] != "boom 1" {
		t.Fatalf("Expected the recorded failure, got %v", recorder.messages)
	}

	expectFailureOn(t, "a known bug", []string{"some-target"}, func(t testing.TB) {
		t.Fatal("the known bug")
	})

	ran := false
	expectFailureOn(t, "a bug of another target", []string{"other-target"}, func(t testing.TB) {
		ran = true
	})
	if !ran {
		t.Fatal("Expected the check to run against the other target")
	}
}
