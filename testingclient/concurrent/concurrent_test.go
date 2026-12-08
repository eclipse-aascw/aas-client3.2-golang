// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package concurrent_test

// The tests of the history and the packages of the concurrent testing client,
// as test_testing_client_concurrent.py of aas-client3.2-python.

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/golden"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/concurrent/history"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/concurrent/internal/generator"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/concurrent/submodelrepository"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

var key = history.Key{Kind: "submodel", BaseURL: golden.BaseURL, ID: "urn:example:submodel:1"}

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

// write records a write from started to finished, rejected with 400 if
// rejected; instance is nil for a deletion.
func write(h *history.History, started, finished float64, instance types.IClass, rejected bool) {
	var err error
	if rejected {
		err = &client.HTTPError{StatusCode: http.StatusBadRequest}
	}
	h.Write(key, instance, at(started)).Finish(err, at(finished))
}

// read records a read from started to finished, and gives the violated
// guarantees; instance is nil if the submodel was absent.
func read(h *history.History, started, finished float64, instance types.IClass) []history.Consistency {
	var result []history.Consistency
	for _, violation := range h.CheckRead(key, at(started), at(finished), instance, represent) {
		result = append(result, violation.Consistency)
	}
	return result
}

func assertViolated(t *testing.T, got []history.Consistency, want ...history.Consistency) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Fatalf("expected the violations %v, but got %v", want, got)
	}
}

func assertStrongestKept(t *testing.T, h *history.History, want history.Consistency, wantOK bool) {
	t.Helper()
	if got, ok := h.StrongestKept(); got != want || ok != wantOK {
		t.Fatalf("expected the strongest kept guarantee %v (%v), but got %v (%v)", want, wantOK, got, ok)
	}
}

func TestUnknownStateBeforeTheFirstWrite(t *testing.T) {
	h := history.New(history.Regular)
	write(h, 2, 3, version(1), false)
	assertViolated(t, read(h, 0, 1, version(7)))
}

func TestInventedValue(t *testing.T) {
	h := history.New(history.Regular)
	write(h, 1, 2, version(1), false)
	assertViolated(t, read(h, 3, 4, version(9)), history.NotInvented)
	assertStrongestKept(t, h, 0, false)
}

func TestStaleValue(t *testing.T) {
	h := history.New(history.Regular)
	write(h, 1, 2, version(1), false)
	write(h, 3, 4, version(2), false)
	assertViolated(t, read(h, 5, 6, version(1)), history.Regular)
	assertStrongestKept(t, h, history.NotInvented, true)
}

func TestOverlappingWriteGivesEitherValue(t *testing.T) {
	h := history.New(history.Regular)
	write(h, 1, 2, version(1), false)
	write(h, 3, 6, version(2), false)
	assertViolated(t, read(h, 4, 5, version(1)))
	assertViolated(t, read(h, 4, 5, version(2)))
}

func TestNewOldInversion(t *testing.T) {
	h := history.New(history.Regular)
	write(h, 1, 2, version(1), false)
	write(h, 3, 10, version(2), false)
	assertViolated(t, read(h, 4, 5, version(2)))
	assertViolated(t, read(h, 6, 7, version(1)), history.Atomic)
	assertStrongestKept(t, h, history.Regular, true)
}

func TestNoAtomicViolationAfterAStaleRead(t *testing.T) {
	h := history.New(history.Regular)
	write(h, 1, 2, version(1), false)
	write(h, 3, 4, version(2), false)
	assertViolated(t, read(h, 5, 6, version(1)), history.Regular)
	assertViolated(t, read(h, 7, 8, version(2)))

	var all []history.Consistency
	for _, violation := range h.Violations() {
		all = append(all, violation.Consistency)
	}
	assertViolated(t, all, history.Regular)
}

func TestNoAtomicViolationAfterAnInventedRead(t *testing.T) {
	h := history.New(history.Regular)
	write(h, 1, 2, version(1), false)
	assertViolated(t, read(h, 3, 4, version(9)), history.NotInvented)
	assertViolated(t, read(h, 5, 6, version(1)))
}

func TestRejectedWriteIsInvisible(t *testing.T) {
	h := history.New(history.Regular)
	write(h, 1, 2, version(1), false)
	write(h, 3, 4, version(2), true)
	assertViolated(t, read(h, 3.5, 5, version(2)), history.NotInvented)
	assertViolated(t, read(h, 5, 6, version(1)))
}

func TestDeletion(t *testing.T) {
	h := history.New(history.Regular)
	write(h, 1, 2, version(1), false)
	write(h, 3, 4, nil, false)
	assertViolated(t, read(h, 5, 6, nil))
	assertViolated(t, read(h, 7, 8, version(1)), history.Regular)
}

func TestUntracked(t *testing.T) {
	h := history.New(history.Regular)
	write(h, 1, 2, version(1), false)
	h.Untrack(key)
	assertViolated(t, read(h, 3, 4, version(9)))
}

func TestAllKept(t *testing.T) {
	h := history.New(history.Regular)
	write(h, 1, 2, version(1), false)
	read(h, 3, 4, version(1))
	assertStrongestKept(t, h, history.Atomic, true)
}

// TestWriteFailingOtherwiseStaysPending checks that a write whose outcome is
// unknown, such as after a server error, explains the reads forever.
func TestWriteFailingOtherwiseStaysPending(t *testing.T) {
	h := history.New(history.Regular)
	write(h, 1, 2, version(1), false)
	h.Write(key, version(2), at(3)).Finish(&client.HTTPError{StatusCode: http.StatusInternalServerError}, at(4))
	assertViolated(t, read(h, 5, 6, version(1)))
	assertViolated(t, read(h, 100, 101, version(2)))
}

// TestWrittenInstanceIsTakenAtTheWrite checks that a change of the instance
// after the write does not change the history.
func TestWrittenInstanceIsTakenAtTheWrite(t *testing.T) {
	h := history.New(history.Regular)
	instance := version(1)
	write(h, 1, 2, instance, false)
	instance.SetIDShort(new("changed"))
	assertViolated(t, read(h, 3, 4, version(1)))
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

	h := history.New(history.Regular)
	h.Write(key, withValue, at(1)).Finish(nil, at(2))
	if got := h.CheckRead(key, at(3), at(4), withoutValue, history.Represent(nil)); len(got) != 0 {
		t.Fatalf("expected the read without the values of the blobs to be explained, but got %v", got)
	}
	if got := h.CheckRead(key, at(5), at(6), withoutValue, history.Represent(new(types.ExtentWithBlobValue))); len(got) != 1 {
		t.Fatalf("expected the read with the values of the blobs to be invented, but got %v", got)
	}
	if got := h.CheckRead(key, at(7), at(8), withValue, history.Represent(nil)); len(got) != 0 {
		t.Fatalf("expected the stored blob value to be unchanged, but got %v", got)
	}
}

// server gives a fake server whose *http.Client carries the history.
func server(h *history.History, responses ...golden.Response) client.Server {
	s, _ := golden.NewServer(responses...)
	s.HTTPClient = h.Client(s.HTTPClient)
	return s
}

// violation asserts that err is a violation which mentions text.
func violation(t *testing.T, err error, text string) {
	t.Helper()
	var v *testingclient.ViolationError
	if !errors.As(err, &v) {
		t.Fatalf("expected a violation, but got: %v", err)
	}
	if !strings.Contains(v.Error(), text) {
		t.Fatalf("expected the violation to mention %q, but got: %v", text, v)
	}
}

func TestReadOfWhatWasWritten(t *testing.T) {
	h := history.New(history.Regular)
	s := server(h, golden.NoContent(), golden.Respond(t, version(1), http.StatusOK))
	if err := submodelrepository.PutSubmodelByID(t.Context(), s, key.ID, version(1)); err != nil {
		t.Fatal(err)
	}
	if _, err := submodelrepository.GetSubmodelByID(t.Context(), s, key.ID, nil); err != nil {
		t.Fatal(err)
	}
	if got := h.Violations(); len(got) != 0 {
		t.Fatalf("expected no violations, but got %v", got)
	}
}

func TestReadOfAnInventedSubmodel(t *testing.T) {
	h := history.New(history.Regular)
	s := server(h, golden.NoContent(), golden.Respond(t, version(2), http.StatusOK))
	if err := submodelrepository.PutSubmodelByID(t.Context(), s, key.ID, version(1)); err != nil {
		t.Fatal(err)
	}
	_, err := submodelrepository.GetSubmodelByID(t.Context(), s, key.ID, nil)
	violation(t, err, "nobody wrote")
}

func TestReadOfADeletedSubmodel(t *testing.T) {
	h := history.New(history.Regular)
	s := server(h, golden.NoContent(), golden.NoContent(), golden.Respond(t, version(1), http.StatusOK))
	if err := submodelrepository.PutSubmodelByID(t.Context(), s, key.ID, version(1)); err != nil {
		t.Fatal(err)
	}
	if err := submodelrepository.DeleteSubmodelByID(t.Context(), s, key.ID); err != nil {
		t.Fatal(err)
	}
	_, err := submodelrepository.GetSubmodelByID(t.Context(), s, key.ID, nil)
	violation(t, err, "regular")
}

func TestAtomicViolationsAreOnlyRecordedByDefault(t *testing.T) {
	h := history.New(history.Regular)
	write(h, 1, 2, version(1), false)
	write(h, 3, 10, version(2), false)
	read(h, 4, 5, version(2))
	read(h, 6, 7, version(1))

	var all []history.Consistency
	for _, violation := range h.Violations() {
		all = append(all, violation.Consistency)
	}
	assertViolated(t, all, history.Atomic)
}

func TestElementWritesStopTracking(t *testing.T) {
	h := history.New(history.Regular)
	s := server(h, golden.NoContent(), golden.NoContent(), golden.Respond(t, version(9), http.StatusOK))
	if err := submodelrepository.PutSubmodelByID(t.Context(), s, key.ID, version(1)); err != nil {
		t.Fatal(err)
	}
	if err := submodelrepository.DeleteSubmodelElementByPath(t.Context(), s, key.ID, "speed"); err != nil {
		t.Fatal(err)
	}
	if _, err := submodelrepository.GetSubmodelByID(t.Context(), s, key.ID, nil); err != nil {
		t.Fatal(err)
	}
	if got := h.Violations(); len(got) != 0 {
		t.Fatalf("expected no violations, but got %v", got)
	}
}

func TestWithoutAHistory(t *testing.T) {
	s, _ := golden.NewServer(golden.Respond(t, version(2), http.StatusOK))
	if _, err := submodelrepository.GetSubmodelByID(t.Context(), s, key.ID, nil); err != nil {
		t.Fatal(err)
	}
}

// TestReadWithTheLevelCoreIsNotChecked checks that a read which does not
// compare with the writes is not recorded.
func TestReadWithTheLevelCoreIsNotChecked(t *testing.T) {
	h := history.New(history.Regular)
	s := server(h, golden.NoContent(), golden.Respond(t, version(2), http.StatusOK))
	if err := submodelrepository.PutSubmodelByID(t.Context(), s, key.ID, version(1)); err != nil {
		t.Fatal(err)
	}
	_, err := submodelrepository.GetSubmodelByID(t.Context(), s, key.ID,
		&submodelrepository.GetSubmodelByIDOptions{Level: new(types.LevelCore)})
	if err != nil {
		t.Fatal(err)
	}
}

// register is a submodel repository in memory for a single submodel, which
// serves the requests one after the other, so it is atomic.
type register struct {
	mu     sync.Mutex
	stored []byte
}

func (r *register) ServeHTTP(w http.ResponseWriter, request *http.Request) {
	r.mu.Lock()
	defer r.mu.Unlock()
	switch request.Method {
	case http.MethodPut:
		body, err := io.ReadAll(request.Body)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		r.stored = body
		w.WriteHeader(http.StatusNoContent)
	case http.MethodGet:
		if r.stored == nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"messages": []}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(r.stored)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

// TestConcurrentCallsOfAnAtomicServer writes and reads the submodel from
// several goroutines at once (run with -race), and expects no violation of
// atomicity from a server which serves one request after the other.
func TestConcurrentCallsOfAnAtomicServer(t *testing.T) {
	httpServer := httptest.NewServer(&register{})
	t.Cleanup(httpServer.Close)

	h := history.New(history.Atomic)
	s := client.Server{HTTPClient: h.Client(httpServer.Client()), BaseURL: httpServer.URL}

	var wg sync.WaitGroup
	done := make(chan struct{})
	errs := make(chan error, 100)
	wg.Go(func() {
		defer close(done)
		for number := range 20 {
			if err := submodelrepository.PutSubmodelByID(t.Context(), s, key.ID, version(number)); err != nil {
				errs <- err
				return
			}
		}
	})
	for range 4 {
		wg.Go(func() {
			for {
				select {
				case <-done:
					return
				default:
				}
				if _, err := submodelrepository.GetSubmodelByID(t.Context(), s, key.ID, nil); err != nil &&
					!errors.Is(err, client.ErrNotFound) {
					errs <- err
					return
				}
			}
		})
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}
	if got := h.Violations(); len(got) != 0 {
		t.Fatalf("expected no violations, but got %v", got)
	}
}

// TestTheGeneratedPackagesAreUpToDate checks the packages of the concurrent
// testing client against the generator.
func TestTheGeneratedPackagesAreUpToDate(t *testing.T) {
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Dir(filepath.Dir(wd))
	files, err := generator.Generate(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 12 {
		t.Errorf("expected 12 generated packages, but got %d", len(files))
	}
	for path, want := range files {
		got, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(path)))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, want) {
			t.Errorf("%s is out of date; run go generate ./testingclient/concurrent", path)
		}
	}
}
