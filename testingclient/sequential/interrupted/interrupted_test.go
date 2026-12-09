// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package interrupted

// The test of TestOldOrNew of test_testing_client_contracts.py of
// aas-client3.2-python, and of a cut request against a fake server.

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/snapshot"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

func submodel(elements ...types.ISubmodelElement) types.ISubmodel {
	s := types.NewSubmodel("urn:example:submodel:1")
	s.SetSubmodelElements(elements)
	return s
}

func property(idShort string, value string) *types.Property {
	p := types.NewProperty(types.DataTypeDefXSDInt)
	p.SetIDShort(&idShort)
	p.SetValue(&value)
	return p
}

func TestOldOrNew(t *testing.T) {
	old := submodel(property("speed", "1"))
	next := submodel(property("speed", "2"))
	mix := submodel(property("speed", "2"), property("torque", "3"))
	state := func(s types.ISubmodel) snapshot.State[types.ISubmodel] {
		return snapshot.State[types.ISubmodel]{Value: s, Exists: s != nil}
	}

	for _, aCase := range []struct {
		name          string
		before, after types.ISubmodel
		want          bool
	}{
		{"old", old, old, true},
		{"new", old, next, true},
		{"still absent", nil, nil, true},
		{"a mix", old, mix, false},
		{"gone", old, nil, false},
	} {
		if got := oldOrNew(state(aCase.before), state(aCase.after), next); got != aCase.want {
			t.Errorf("%s: expected %t, but got %t", aCase.name, aCase.want, got)
		}
	}

	bytesState := func(content string) snapshot.State[[]byte] {
		return snapshot.State[[]byte]{Value: []byte(content), Exists: true}
	}
	if !oldOrNew(bytesState("old"), bytesState("new"), []byte("new")) {
		t.Error("expected the new content to be accepted")
	}
	if oldOrNew(bytesState("old"), bytesState("ne"), []byte("new")) {
		t.Error("expected a part of the new content to be detected")
	}
}

// fakeRepository serves a submodel, and stores the body which arrives
// completely; it stores part instead of an incomplete body, unless part is
// "".
//
// The read after the cut request waits until the server handled it, so the
// test needs no time to settle.
type fakeRepository struct {
	mu     sync.Mutex
	stored string
	part   string
	reads  int
	put    chan struct{} // closed once the cut request was handled
}

func (f *fakeRepository) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		f.mu.Lock()
		f.reads++
		afterThePut := f.reads > 1
		f.mu.Unlock()
		if afterThePut {
			<-f.put
		}
		f.mu.Lock()
		defer f.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, f.stored)
	case http.MethodPut:
		defer close(f.put)
		f.mu.Lock()
		defer f.mu.Unlock()
		body, err := io.ReadAll(r.Body)
		switch {
		case err == nil:
			f.stored = string(body)
		case f.part != "":
			f.stored = f.part
		}
	}
}

func TestPutSubmodelByIDAgainstAFakeServer(t *testing.T) {
	next := submodel(property("speed", "2"), property("torque", "3"))
	var settle time.Duration
	const stored = `{"id": "urn:example:submodel:1", "modelType": "Submodel", "submodelElements": [` +
		`{"idShort": "speed", "modelType": "Property", "valueType": "xs:int", "value": "%s"}]}`

	for _, aCase := range []struct {
		name     string
		part     string
		fraction float64
		wantOK   bool
	}{
		{"nothing stored", "", 0.5, true},
		{"the whole body stored", "", 1, true},
		{"a part stored", fmt.Sprintf(stored, "2"), 0.9, false},
	} {
		t.Run(aCase.name, func(t *testing.T) {
			httpServer := httptest.NewServer(&fakeRepository{
				stored: fmt.Sprintf(stored, "1"), part: aCase.part, put: make(chan struct{}),
			})
			defer httpServer.Close()

			err := PutSubmodelByID(t.Context(), client.Server{BaseURL: httpServer.URL}, "urn:example:submodel:1", next,
				aCase.fraction, &Options{Settle: &settle})
			var v *testingclient.ViolationError
			if aCase.wantOK && err != nil {
				t.Fatal(err)
			}
			if !aCase.wantOK && !errors.As(err, &v) {
				t.Fatalf("expected a violation, but got: %v", err)
			}
		})
	}
}

func TestFractionOutOfRange(t *testing.T) {
	var v *testingclient.ViolationError
	err := PutSubmodelByID(t.Context(), client.Server{BaseURL: "http://127.0.0.1:1"}, "urn:a", submodel(), -0.1, nil)
	if !errors.As(err, &v) || !strings.Contains(v.Error(), "precondition") {
		t.Fatalf("expected a violated precondition, but got: %v", err)
	}
}
