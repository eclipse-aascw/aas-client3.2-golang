// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package conceptdescriptionrepository_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/golden"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/conceptdescriptionrepository"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

const cdID = "urn:example:cd:1"

func server(responses ...golden.Response) client.Server {
	s, _ := golden.NewServer(responses...)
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

func reference(value string) types.IReference {
	return types.NewReference(
		types.ReferenceTypesExternalReference,
		[]types.IKey{types.NewKey(types.KeyTypesGlobalReference, value)},
	)
}

var (
	isCaseOf          = reference("urn:example:case:1")
	dataSpecification = reference("https://admin-shell.io/DataSpecificationTemplates/DataSpecificationIec61360/3")
)

func exampleConceptDescription(
	id string, idShort string, cases []types.IReference, specification types.IReference,
) *types.ConceptDescription {
	cd := types.NewConceptDescription(id)
	cd.SetIDShort(new(idShort))
	cd.SetIsCaseOf(cases)
	if specification != nil {
		content := types.NewDataSpecificationIEC61360([]types.ILangStringPreferredNameTypeIEC61360{
			types.NewLangStringPreferredNameTypeIEC61360("en", "Something"),
		})
		content.SetDefinition([]types.ILangStringDefinitionTypeIEC61360{
			types.NewLangStringDefinitionTypeIEC61360("en", "Something to test with"),
		})
		cd.SetEmbeddedDataSpecifications([]types.IEmbeddedDataSpecification{
			types.NewEmbeddedDataSpecification(specification, content),
		})
	}
	return cd
}

func page(t *testing.T, cds ...types.IConceptDescription) golden.Response {
	p := types.NewGetConceptDescriptionsResult(types.NewPagingMetadata())
	p.SetResult(cds)
	return golden.Respond(t, p, 200)
}

func TestGetAllConceptDescriptionsConformant(t *testing.T) {
	got, err := conceptdescriptionrepository.GetAllConceptDescriptions(t.Context(), server(page(t,
		exampleConceptDescription(cdID, "someConceptDescription",
			[]types.IReference{reference("urn:other"), isCaseOf}, dataSpecification),
	)), &conceptdescriptionrepository.GetAllConceptDescriptionsOptions{
		IDShort:              new("someConceptDescription"),
		IsCaseOf:             isCaseOf,
		DataSpecificationRef: dataSpecification,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Result()) != 1 {
		t.Fatalf("expected 1 concept description, but got %d", len(got.Result()))
	}
}

func TestGetAllConceptDescriptionsOtherIDShort(t *testing.T) {
	_, err := conceptdescriptionrepository.GetAllConceptDescriptions(t.Context(),
		server(page(t, exampleConceptDescription(cdID, "another", nil, nil))),
		&conceptdescriptionrepository.GetAllConceptDescriptionsOptions{IDShort: new("someConceptDescription")})
	violation(t, err, "ID-short")
}

func TestGetAllConceptDescriptionsOtherIsCaseOf(t *testing.T) {
	_, err := conceptdescriptionrepository.GetAllConceptDescriptions(t.Context(),
		server(page(t, exampleConceptDescription(cdID, "x", []types.IReference{reference("urn:other")}, nil))),
		&conceptdescriptionrepository.GetAllConceptDescriptionsOptions{IsCaseOf: isCaseOf})
	violation(t, err, "case of")
}

func TestGetAllConceptDescriptionsWithoutTheDataSpecification(t *testing.T) {
	_, err := conceptdescriptionrepository.GetAllConceptDescriptions(t.Context(),
		server(page(t, exampleConceptDescription(cdID, "x", nil, nil))),
		&conceptdescriptionrepository.GetAllConceptDescriptionsOptions{DataSpecificationRef: dataSpecification})
	violation(t, err, "data specification")
}

func TestGetAllConceptDescriptionsPageExceedsTheLimit(t *testing.T) {
	_, err := conceptdescriptionrepository.GetAllConceptDescriptions(t.Context(), server(page(t,
		exampleConceptDescription("urn:example:cd:1", "x", nil, nil),
		exampleConceptDescription("urn:example:cd:2", "x", nil, nil),
	)), &conceptdescriptionrepository.GetAllConceptDescriptionsOptions{Limit: new(1)})
	violation(t, err, "more than the limit")
}

func TestGetConceptDescriptionByIDWrongConceptDescription(t *testing.T) {
	_, err := conceptdescriptionrepository.GetConceptDescriptionByID(t.Context(), server(golden.Respond(t,
		exampleConceptDescription("urn:example:cd:other", "x", nil, nil), 200,
	)), cdID)
	violation(t, err, "instead of the requested")
}

func TestPutConceptDescriptionByIDIdentifierMustMatch(t *testing.T) {
	s, transport := golden.NewServer()
	err := conceptdescriptionrepository.PutConceptDescriptionByID(
		t.Context(), s, "urn:example:cd:other", exampleConceptDescription(cdID, "x", nil, nil))
	violation(t, err, "precondition")
	if len(transport.Exchanges()) != 0 {
		t.Fatal("expected no request after a violated precondition")
	}
}
