// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package aasrepository

import (
	"context"
	"net/http"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/exchange"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/jsonbody"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/query"
	"github.com/eclipse-aascw/aas-core3.2-golang/jsonization"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// GetAllSubmodelReferencesOptions are the optional parameters of
// [GetAllSubmodelReferences].
type GetAllSubmodelReferencesOptions struct {
	// Limit is the maximum number of the references in the page.
	Limit *int

	// Cursor is where to continue the listing from.
	Cursor *string
}

// GetAllSubmodelReferences lists a page of the submodel references of the
// Asset Administration Shell with the given identifier.
//
// This is not to be confused with
// submodelrepository.GetAllSubmodelsReference, which lists a reference for
// each submodel in a repository. Follow the pages with [client.All].
//
// Implements GetAllSubmodelReferences_AasRepository: GET /shells/{aasIdentifier}/submodel-refs
func GetAllSubmodelReferences(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	options *GetAllSubmodelReferencesOptions,
) (types.IGetReferencesResult, error) {
	request, err := buildGetAllSubmodelReferences(ctx, server.BaseURL, aasIdentifier, options)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseGetAllSubmodelReferences(response)
}

func buildGetAllSubmodelReferences(
	ctx context.Context,
	baseURL string,
	aasIdentifier string,
	options *GetAllSubmodelReferencesOptions,
) (*http.Request, error) {
	if options == nil {
		options = &GetAllSubmodelReferencesOptions{}
	}
	path, err := shellPath(aasIdentifier)
	if err != nil {
		return nil, err
	}
	return jsonbody.NewRequest(ctx, http.MethodGet, exchange.URL(baseURL, path+"/submodel-refs", query.Page(options.Limit, options.Cursor).Encode()), nil)
}

func parseGetAllSubmodelReferences(response *http.Response) (types.IGetReferencesResult, error) {
	if err := exchange.Expect(response, http.StatusOK); err != nil {
		return nil, err
	}
	return jsonbody.ParsePage(response, jsonization.GetReferencesResultFromJsonable)
}

// PostSubmodelReference adds a submodel reference to the Asset
// Administration Shell with the given identifier, and gives it as stored by
// the server.
//
// Implements PostSubmodelReference_AasRepository: POST /shells/{aasIdentifier}/submodel-refs
func PostSubmodelReference(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelReference types.IReference,
) (types.IReference, error) {
	request, err := buildPostSubmodelReference(ctx, server.BaseURL, aasIdentifier, submodelReference)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parsePostSubmodelReference(response)
}

func buildPostSubmodelReference(
	ctx context.Context,
	baseURL string,
	aasIdentifier string,
	submodelReference types.IReference,
) (*http.Request, error) {
	if submodelReference == nil {
		return nil, exchange.InvalidArgument("expected a submodel reference, but got nil")
	}
	path, err := shellPath(aasIdentifier)
	if err != nil {
		return nil, err
	}
	return jsonbody.NewInstanceRequest(ctx, http.MethodPost, exchange.URL(baseURL, path+"/submodel-refs", ""), submodelReference)
}

func parsePostSubmodelReference(response *http.Response) (types.IReference, error) {
	if err := exchange.Expect(response, http.StatusCreated); err != nil {
		return nil, err
	}
	return jsonbody.Parse(response, jsonization.ReferenceFromJsonable)
}

// DeleteSubmodelReference removes the reference to the submodel from the
// Asset Administration Shell; the submodel itself is not deleted.
//
// Implements DeleteSubmodelReference_AasRepository: DELETE /shells/{aasIdentifier}/submodel-refs/{submodelIdentifier}
func DeleteSubmodelReference(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelIdentifier string,
) error {
	request, err := buildDeleteSubmodelReference(ctx, server.BaseURL, aasIdentifier, submodelIdentifier)
	if err != nil {
		return err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return err
	}

	return parseDeleteSubmodelReference(response)
}

func buildDeleteSubmodelReference(
	ctx context.Context,
	baseURL string,
	aasIdentifier string,
	submodelIdentifier string,
) (*http.Request, error) {
	path, err := shellPath(aasIdentifier)
	if err != nil {
		return nil, err
	}
	segment, err := exchange.IDSegment("submodel identifier", submodelIdentifier)
	if err != nil {
		return nil, err
	}
	return jsonbody.NewRequest(ctx, http.MethodDelete, exchange.URL(baseURL, path+"/submodel-refs/"+segment, ""), nil)
}

func parseDeleteSubmodelReference(response *http.Response) error {
	return exchange.Expect(response, http.StatusNoContent)
}
