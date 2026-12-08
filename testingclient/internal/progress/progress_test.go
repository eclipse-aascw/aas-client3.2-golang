// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package progress

import (
	"net/http"
	"testing"
)

func TestExplain(t *testing.T) {
	for _, aCase := range []struct {
		last, next Observation
		want       string
	}{
		{Observation{Stage: Running}, Observation{Stage: Finished, Outcome: "Completed"}, ""},
		{Observation{Stage: Finished, Outcome: "Completed"}, Observation{Stage: Running},
			"the progress went back from FINISHED to RUNNING"},
		{Observation{Stage: Finished, Outcome: "Completed"}, Observation{Stage: Finished, Outcome: "Failed"},
			`the outcome of the finished request changed from "Completed" to "Failed"`},
		{Observation{Stage: Finished, Outcome: "Completed"}, Observation{Stage: Finished}, ""},
		{Observation{Stage: Gone}, Observation{Stage: Finished}, ""},
		{Observation{Stage: Gone}, Observation{Stage: Finished, Outcome: Succeeded},
			"the progress went back from GONE to FINISHED"},
		{Observation{Stage: Gone}, Observation{Stage: Running}, "the progress went back from GONE to RUNNING"},
	} {
		if got := Explain(aCase.last, aCase.next); got != aCase.want {
			t.Errorf("Explain(%v, %v): expected %q, but got %q", aCase.last, aCase.next, aCase.want, got)
		}
	}
}

func TestObserveKeepsTheOutcome(t *testing.T) {
	httpClient := &http.Client{}
	key := KeyOf("bulk", "http://example.com", "handle")
	Observe(httpClient, key, Observation{Stage: Finished, Outcome: Succeeded})
	// The status of a finished bulk operation does not tell the outcome.
	Observe(httpClient, key, Observation{Stage: Finished})
	if explanation := Observe(httpClient, key, Observation{Stage: Finished, Outcome: Failed}); explanation == "" {
		t.Fatal("expected the changed outcome to be detected")
	}
}

func TestObserveStatusRedirectAfterTheResultIsGone(t *testing.T) {
	httpClient := &http.Client{}
	key := KeyOf("bulk", "http://example.com", "handle")
	for _, observation := range []Observation{
		{Stage: Finished},                     // the status redirects
		{Stage: Finished, Outcome: Succeeded}, // the result
		{Stage: Gone},                         // the result is removed
		{Stage: Finished},                     // the status still redirects
	} {
		if explanation := Observe(httpClient, key, observation); explanation != "" {
			t.Fatalf("expected %v to be accepted, but got: %s", observation, explanation)
		}
	}
	// The result is still gone, and must not come back.
	if explanation := Observe(httpClient, key, Observation{Stage: Finished, Outcome: Succeeded}); explanation == "" {
		t.Fatal("expected the result which came back to be detected")
	}
}

func TestSettleOnce(t *testing.T) {
	httpClient := &http.Client{}
	key := KeyOf("bulk", "http://example.com", "handle")
	checked := 0
	Submit(httpClient, key, Effect{
		Succeeded: func() (string, error) { checked++; return "", nil },
		Failed:    func() (string, error) { return "unexpected", nil },
	})
	if _, err := Settle(httpClient, key, Observation{Stage: Running}); err != nil || checked != 0 {
		t.Fatalf("expected no check without the outcome, got %d and %v", checked, err)
	}
	for range 2 {
		if explanation, err := Settle(httpClient, key, Observation{Stage: Finished, Outcome: Succeeded}); explanation != "" || err != nil {
			t.Fatalf("expected no violation, but got %q and %v", explanation, err)
		}
	}
	if checked != 1 {
		t.Fatalf("expected the effect to be checked once, but it was checked %d times", checked)
	}
}
