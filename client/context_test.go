// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package client_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/submodelrepository"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

func TestCancellingAbortsARequestInFlight(t *testing.T) {
	arrived := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(arrived)
		<-r.Context().Done()
	}))
	defer server.Close()

	ctx, cancel := context.WithCancel(t.Context())
	go func() {
		<-arrived
		cancel()
	}()

	_, err := submodelrepository.GetSubmodelByID(
		ctx, client.Server{BaseURL: server.URL}, "urn:example:submodel:1", nil,
	)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, but got %v", err)
	}
}

func TestCancellingStopsAnIteration(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := requests.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintf(w,
			`{"paging_metadata": {"cursor": "c%d"}, "result": [{"modelType": "Submodel", "id": "urn:%d"}]}`,
			n, n,
		)
	}))
	defer server.Close()

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	pages := client.All(func(cursor *string) (types.IGetSubmodelsResult, error) {
		return submodelrepository.GetAllSubmodels(
			ctx, client.Server{BaseURL: server.URL},
			&submodelrepository.GetAllSubmodelsOptions{Cursor: cursor},
		)
	})

	items := 0
	var err error
	for _, err = range pages {
		if err != nil {
			break
		}
		items++
		if items == 2 {
			cancel()
		}
	}

	if !errors.Is(err, context.Canceled) || items != 2 || requests.Load() != 2 {
		t.Fatalf("expected context.Canceled after 2 items and 2 requests, but got %v after %d and %d",
			err, items, requests.Load())
	}
}
