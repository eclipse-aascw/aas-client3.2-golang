// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package check

import (
	"testing"

	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

func TestRedirectsToTheBulkResult(t *testing.T) {
	for _, tc := range []struct {
		location string
		want     bool
	}{
		{"/bulk/result/some%2Fhandle", true},
		{"https://example.com/api/v3.2/bulk/result/some%2Fhandle", true},
		{"/bulk/result/other", false},
		{"/bulk/result/some/handle", false},
		{"/bulk/status/some%2Fhandle", false},
		{"", false},
	} {
		if got := RedirectsToTheBulkResult(tc.location, "some/handle"); got != tc.want {
			t.Errorf("%q: expected %v, but got %v", tc.location, tc.want, got)
		}
	}
}

func TestSameAssetLinks(t *testing.T) {
	link := func(name string, value string, semanticID string) types.ISpecificAssetID {
		l := types.NewSpecificAssetID(name, value)
		if semanticID != "" {
			l.SetSemanticID(types.NewReference(types.ReferenceTypesExternalReference,
				[]types.IKey{types.NewKey(types.KeyTypesGlobalReference, semanticID)}))
		}
		return l
	}

	sent := []types.ISpecificAssetID{link("globalAssetId", "a", ""), link("serial", "1", "urn:x")}
	if !SameAssetLinks(sent, []types.ISpecificAssetID{link("serial", "1", ""), link("globalAssetId", "a", "")}) {
		t.Error("expected the links to be the same regardless of the order and of the semantic IDs")
	}
	if SameAssetLinks(sent, []types.ISpecificAssetID{link("globalAssetId", "a", "")}) {
		t.Error("expected a lost link to differ")
	}
	if SameAssetLinks(sent, []types.ISpecificAssetID{link("globalAssetId", "a", ""), link("serial", "2", "")}) {
		t.Error("expected another value to differ")
	}
}
