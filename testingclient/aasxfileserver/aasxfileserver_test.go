// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package aasxfileserver_test

import (
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/eclipse-aascw/aas-client3.2-golang/internal/golden"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/aasxfileserver"
)

func violation(t *testing.T, err error, text string) {
	t.Helper()
	var v *testingclient.ViolationError
	if !errors.As(err, &v) || !strings.Contains(v.Error(), text) {
		t.Fatalf("expected a violation which mentions %q, but got: %v", text, err)
	}
}

func TestDownloadOfAnotherMediaType(t *testing.T) {
	server, _ := golden.NewServer(golden.Response{
		StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {"application/zip"}}, Body: []byte("PK"),
	})
	_, err := aasxfileserver.GetAASXByPackageID(t.Context(), server, "package-1")
	violation(t, err, aasxfileserver.ContentType)
}

func TestPostedPackageListsOtherShells(t *testing.T) {
	server, _ := golden.NewServer(golden.JSON(http.StatusCreated, []byte(
		`{"packageId": "package-1", "aasIds": ["urn:example:aas:other"]}`,
	)))
	_, err := aasxfileserver.PostAASXPackage(t.Context(), server, strings.NewReader("PK"),
		&aasxfileserver.PostAASXPackageOptions{AASIDs: []string{"urn:example:aas:1"}})
	violation(t, err, "must list the shells")
}
