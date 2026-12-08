// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package record

// The tests of the history, as test_testing_client_concurrent.py of
// aas-client3.2-python.

import (
	"fmt"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

var key = Key{Kind: "submodel", BaseURL: "http://example.com/api", ID: "urn:example:submodel:1"}

func version(number int) *types.Submodel {
	submodel := types.NewSubmodel(key.ID)
	submodel.SetIDShort(new(fmt.Sprintf("version%d", number)))
	return submodel
}

// represent compares the submodels by their ID-shorts.
func represent(canonical any) string {
	idShort, _ := canonical.(map[string]any)["idShort"].(string)
	return idShort
}

// at gives the point in time of the clock of a test.
func at(seconds float64) time.Time {
	return time.Unix(0, 0).Add(time.Duration(seconds * float64(time.Second)))
}

// record records a write from started to finished, rejected with 400 if
// rejected; instance is nil for a deletion.
func record(h *History, started, finished float64, instance types.IClass, rejected bool) {
	var err error
	if rejected {
		err = &client.HTTPError{StatusCode: http.StatusBadRequest}
	}
	h.Write(key, instance, at(started)).Finish(err, at(finished))
}

// observe records a read from started to finished, and gives the violated
// guarantees; instance is nil if the submodel was absent.
func observe(h *History, started, finished float64, instance types.IClass) []Consistency {
	var result []Consistency
	for _, violation := range h.CheckRead(key, at(started), at(finished), instance, represent) {
		result = append(result, violation.Consistency)
	}
	return result
}

func assertViolated(t *testing.T, got []Consistency, want ...Consistency) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Fatalf("expected the violations %v, but got %v", want, got)
	}
}

func assertStrongestKept(t *testing.T, h *History, want Consistency, wantOK bool) {
	t.Helper()
	if got, ok := h.StrongestKept(); got != want || ok != wantOK {
		t.Fatalf("expected the strongest kept guarantee %v (%v), but got %v (%v)", want, wantOK, got, ok)
	}
}

func TestUnknownStateBeforeTheFirstWrite(t *testing.T) {
	h := New(Regular)
	record(h, 2, 3, version(1), false)
	assertViolated(t, observe(h, 0, 1, version(7)))
}

func TestInventedValue(t *testing.T) {
	h := New(Regular)
	record(h, 1, 2, version(1), false)
	assertViolated(t, observe(h, 3, 4, version(9)), NotInvented)
	assertStrongestKept(t, h, 0, false)
}

func TestStaleValue(t *testing.T) {
	h := New(Regular)
	record(h, 1, 2, version(1), false)
	record(h, 3, 4, version(2), false)
	assertViolated(t, observe(h, 5, 6, version(1)), Regular)
	assertStrongestKept(t, h, NotInvented, true)
}

func TestOverlappingWriteGivesEitherValue(t *testing.T) {
	h := New(Regular)
	record(h, 1, 2, version(1), false)
	record(h, 3, 6, version(2), false)
	assertViolated(t, observe(h, 4, 5, version(1)))
	assertViolated(t, observe(h, 4, 5, version(2)))
}

func TestNewOldInversion(t *testing.T) {
	h := New(Regular)
	record(h, 1, 2, version(1), false)
	record(h, 3, 10, version(2), false)
	assertViolated(t, observe(h, 4, 5, version(2)))
	assertViolated(t, observe(h, 6, 7, version(1)), Atomic)
	assertStrongestKept(t, h, Regular, true)
}

func TestNoAtomicViolationAfterAStaleRead(t *testing.T) {
	h := New(Regular)
	record(h, 1, 2, version(1), false)
	record(h, 3, 4, version(2), false)
	assertViolated(t, observe(h, 5, 6, version(1)), Regular)
	assertViolated(t, observe(h, 7, 8, version(2)))

	var all []Consistency
	for _, violation := range h.Violations() {
		all = append(all, violation.Consistency)
	}
	assertViolated(t, all, Regular)
}

func TestNoAtomicViolationAfterAnInventedRead(t *testing.T) {
	h := New(Regular)
	record(h, 1, 2, version(1), false)
	assertViolated(t, observe(h, 3, 4, version(9)), NotInvented)
	assertViolated(t, observe(h, 5, 6, version(1)))
}

func TestRejectedWriteIsInvisible(t *testing.T) {
	h := New(Regular)
	record(h, 1, 2, version(1), false)
	record(h, 3, 4, version(2), true)
	assertViolated(t, observe(h, 3.5, 5, version(2)), NotInvented)
	assertViolated(t, observe(h, 5, 6, version(1)))
}

func TestDeletion(t *testing.T) {
	h := New(Regular)
	record(h, 1, 2, version(1), false)
	record(h, 3, 4, nil, false)
	assertViolated(t, observe(h, 5, 6, nil))
	assertViolated(t, observe(h, 7, 8, version(1)), Regular)
}

func TestUntracked(t *testing.T) {
	h := New(Regular)
	record(h, 1, 2, version(1), false)
	h.Untrack(key)
	assertViolated(t, observe(h, 3, 4, version(9)))
}

func TestAllKept(t *testing.T) {
	h := New(Regular)
	record(h, 1, 2, version(1), false)
	observe(h, 3, 4, version(1))
	assertStrongestKept(t, h, Atomic, true)
}

// TestWriteFailingOtherwiseStaysPending checks that a write whose outcome is
// unknown, such as after a server error, explains the reads forever.
func TestWriteFailingOtherwiseStaysPending(t *testing.T) {
	h := New(Regular)
	record(h, 1, 2, version(1), false)
	h.Write(key, version(2), at(3)).Finish(&client.HTTPError{StatusCode: http.StatusInternalServerError}, at(4))
	assertViolated(t, observe(h, 5, 6, version(1)))
	assertViolated(t, observe(h, 100, 101, version(2)))
}

// TestWrittenInstanceIsTakenAtTheWrite checks that a change of the instance
// after the write does not change the history.
func TestWrittenInstanceIsTakenAtTheWrite(t *testing.T) {
	h := New(Regular)
	instance := version(1)
	record(h, 1, 2, instance, false)
	instance.SetIDShort(new("changed"))
	assertViolated(t, observe(h, 3, 4, version(1)))
}

func TestRepresentOmitsTheValuesOfTheBlobs(t *testing.T) {
	blob := types.NewBlob()
	blob.SetIDShort(new("data"))
	blob.SetValue([]byte("secret"))
	withValue := version(1)
	withValue.SetSubmodelElements([]types.ISubmodelElement{blob})

	withoutValue := version(1)
	empty := types.NewBlob()
	empty.SetIDShort(new("data"))
	withoutValue.SetSubmodelElements([]types.ISubmodelElement{empty})

	h := New(Regular)
	h.Write(key, withValue, at(1)).Finish(nil, at(2))
	if got := h.CheckRead(key, at(3), at(4), withoutValue, Represent(nil)); len(got) != 0 {
		t.Fatalf("expected the read without the values of the blobs to be explained, but got %v", got)
	}
	if got := h.CheckRead(key, at(5), at(6), withoutValue, Represent(new(types.ExtentWithBlobValue))); len(got) != 1 {
		t.Fatalf("expected the read with the values of the blobs to be invented, but got %v", got)
	}
	if got := h.CheckRead(key, at(7), at(8), withValue, Represent(nil)); len(got) != 0 {
		t.Fatalf("expected the stored blob value to be unchanged, but got %v", got)
	}
}

func TestAtomicViolationsAreOnlyRecordedByDefault(t *testing.T) {
	h := New(Regular)
	record(h, 1, 2, version(1), false)
	record(h, 3, 10, version(2), false)
	observe(h, 4, 5, version(2))
	observe(h, 6, 7, version(1))

	var all []Consistency
	for _, violation := range h.Violations() {
		all = append(all, violation.Consistency)
	}
	assertViolated(t, all, Atomic)
}
