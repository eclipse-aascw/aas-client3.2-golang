// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package history_test

// The tests of the packages of the concurrent testing client with a history,
// as test_testing_client_concurrent.py of aas-client3.2-python. The checks of
// the history itself are tested in internal/record.

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/golden"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/concurrent/aasrepository"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/concurrent/history"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/concurrent/submodelrepository"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

var key = history.Key{Kind: "submodel", BaseURL: golden.BaseURL, ID: "urn:example:submodel:1"}

func version(number int) *types.Submodel {
	submodel := types.NewSubmodel(key.ID)
	submodel.SetIDShort(new(fmt.Sprintf("version%d", number)))
	return submodel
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
	if strongest, ok := h.StrongestKept(); ok || strongest != 0 {
		t.Fatalf("expected no guarantee to be kept, but got %v", strongest)
	}
	if h.Expected() != history.Regular {
		t.Fatalf("expected the history to expect %v, but got %v", history.Regular, h.Expected())
	}
}

func shell(submodelIDs ...string) *types.AssetAdministrationShell {
	information := types.NewAssetInformation(types.AssetKindInstance)
	information.SetGlobalAssetID(new("urn:example:asset:1"))
	s := types.NewAssetAdministrationShell("urn:example:aas:1", information)
	for _, submodelID := range submodelIDs {
		s.SetSubmodels(append(s.Submodels(), types.NewReference(types.ReferenceTypesModelReference,
			[]types.IKey{types.NewKey(types.KeyTypesSubmodel, submodelID)})))
	}
	return s
}

// TestPutSubmodelThroughTheShellStopsTrackingTheShell checks that a submodel
// put through the shell, which the server may add to the shell, does not
// make the next read of the shell a violation.
func TestPutSubmodelThroughTheShellStopsTrackingTheShell(t *testing.T) {
	h := history.New(history.Regular)
	created := golden.Respond(t, version(1), http.StatusCreated)
	created.Header.Set("Location", "http://example.com/created")
	s := server(h, golden.NoContent(), created, golden.Respond(t, shell(key.ID), http.StatusOK))
	if err := aasrepository.PutAssetAdministrationShellByID(t.Context(), s, shell().ID(), shell()); err != nil {
		t.Fatal(err)
	}
	if err := aasrepository.PutSubmodelByID(t.Context(), s, shell().ID(), key.ID, version(1)); err != nil {
		t.Fatal(err)
	}
	if _, err := aasrepository.GetAssetAdministrationShellByID(t.Context(), s, shell().ID()); err != nil {
		t.Fatal(err)
	}
	if got := h.Violations(); len(got) != 0 {
		t.Fatalf("expected no violations, but got %v", got)
	}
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

func TestWriteThroughTheShellStopsCheckingTheSubmodel(t *testing.T) {
	// NOTE: An AAS environment serves the submodel at the same base URL
	// through the shell and in the Submodel Repository API.
	var mu sync.Mutex
	var stored []byte
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		switch r.Method {
		case http.MethodPut:
			created := stored == nil
			stored, _ = io.ReadAll(r.Body)
			if created {
				w.Header().Set("Content-Type", "application/json")
				w.Header().Set("Location", r.URL.String())
				w.WriteHeader(http.StatusCreated)
				_, _ = w.Write(stored)
				return
			}
			w.WriteHeader(http.StatusNoContent)
		case http.MethodGet:
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write(stored)
		}
	}))
	defer fake.Close()

	h := history.New(history.Regular)
	s := client.Server{HTTPClient: h.Client(fake.Client()), BaseURL: fake.URL}
	if err := submodelrepository.PutSubmodelByID(t.Context(), s, key.ID, version(1)); err != nil {
		t.Fatal(err)
	}
	if err := aasrepository.PutSubmodelByID(t.Context(), s, "urn:example:aas:1", key.ID, version(2)); err != nil {
		t.Fatal(err)
	}
	if _, err := submodelrepository.GetSubmodelByID(t.Context(), s, key.ID, nil); err != nil {
		t.Fatal(err)
	}
	if got := h.Violations(); len(got) != 0 {
		t.Fatalf("expected no violations, but got %v", got)
	}
}
