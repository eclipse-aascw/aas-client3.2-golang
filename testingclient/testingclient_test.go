// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package testingclient_test

import (
	"errors"
	"testing"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient"
)

func TestViolationErrorListsTheViolationsAndTheCause(t *testing.T) {
	err := &testingclient.ViolationError{
		Operation:  "submodelrepository.GetSubmodelByID",
		Violations: []string{"first", "second"},
		Cause:      &client.HTTPError{StatusCode: 500},
	}
	want := "submodelrepository.GetSubmodelByID: first; second (the client returned: " + err.Cause.Error() + ")"
	if err.Error() != want {
		t.Fatalf("expected %q, but got %q", want, err.Error())
	}
	if errors.Unwrap(err) != nil {
		t.Fatal("expected the violation not to unwrap to its cause")
	}
}
