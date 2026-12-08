// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package description_test

import (
	"errors"
	"net/http"
	"testing"

	"github.com/eclipse-aascw/aas-client3.2-golang/internal/golden"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/description"
)

const profiles = `{"profiles": ["https://admin-shell.io/aas/API/3/2/SubmodelRepositoryServiceSpecification/SSP-001"]}`

func TestGetSelfDescription(t *testing.T) {
	server, _ := golden.NewServer(golden.JSON(http.StatusOK, []byte(profiles)))
	if _, err := description.GetSelfDescription(t.Context(), server); err != nil {
		t.Fatal(err)
	}

	server, _ = golden.NewServer(golden.JSON(http.StatusOK, []byte(`{"profiles": []}`)))
	var v *testingclient.ViolationError
	if _, err := description.GetSelfDescription(t.Context(), server); !errors.As(err, &v) {
		t.Fatalf("expected a violation of the verification, but got: %v", err)
	}
}

func TestGetSelfDescriptionProfiles(t *testing.T) {
	server, _ := golden.NewServer(golden.JSON(http.StatusOK, []byte(profiles)))
	got, err := description.GetSelfDescriptionProfiles(t.Context(), server)
	if err != nil || len(got) != 1 {
		t.Fatalf("expected the profile, but got %v and %v", got, err)
	}
}
