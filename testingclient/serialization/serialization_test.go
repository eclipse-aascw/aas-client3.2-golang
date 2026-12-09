// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package serialization_test

import (
	"errors"
	"net/http"
	"testing"

	"github.com/eclipse-aascw/aas-client3.2-golang/internal/golden"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/serialization"
)

func TestSerializationInTheRequestedFormat(t *testing.T) {
	respond := func(contentType string) (*testingclient.ViolationError, error) {
		server, _ := golden.NewServer(golden.Response{
			StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {contentType}}, Body: []byte("{}"),
		})
		download, err := serialization.GenerateSerializationByIDs(t.Context(), server,
			&serialization.GenerateSerializationByIDsOptions{SerializationFormat: new(serialization.FormatJSON)})
		if err == nil {
			_ = download.Close()
		}
		var v *testingclient.ViolationError
		errors.As(err, &v)
		return v, err
	}

	if _, err := respond("application/json; charset=utf-8"); err != nil {
		t.Fatal(err)
	}
	if v, err := respond("application/xml"); v == nil {
		t.Fatalf("expected a violation, but got: %v", err)
	}
}
