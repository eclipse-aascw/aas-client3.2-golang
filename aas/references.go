// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package aas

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
// Asset Administration Shell.
//
// This is not to be confused with
// [submodelrepository.GetAllSubmodelsReference], which lists a reference for
// each submodel in a repository. Follow the pages with [client.All].
//
// Implements GetAllSubmodelReferences: GET /aas/submodel-refs
func GetAllSubmodelReferences(
	ctx context.Context,
	server client.Server,
	options *GetAllSubmodelReferencesOptions,
) (types.IGetReferencesResult, error) {
	request, err := buildGetAllSubmodelReferences(ctx, server.BaseURL, options)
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
	ctx context.Context, baseURL string, options *GetAllSubmodelReferencesOptions,
) (*http.Request, error) {
	if options == nil {
		options = &GetAllSubmodelReferencesOptions{}
	}
	return jsonbody.NewRequest(
		ctx, http.MethodGet,
		exchange.URL(baseURL, shellPath+"/submodel-refs", query.Page(options.Limit, options.Cursor).Encode()),
		nil,
	)
}

func parseGetAllSubmodelReferences(response *http.Response) (types.IGetReferencesResult, error) {
	if err := exchange.Expect(response, http.StatusOK); err != nil {
		return nil, err
	}
	return jsonbody.ParsePage(response, jsonization.GetReferencesResultFromJsonable)
}

// PostSubmodelReference adds a submodel reference to the Asset
// Administration Shell, and gives it as stored by the server.
//
// Implements PostSubmodelReference: POST /aas/submodel-refs
func PostSubmodelReference(
	ctx context.Context,
	server client.Server,
	submodelReference types.IReference,
) (types.IReference, error) {
	request, err := buildPostSubmodelReference(ctx, server.BaseURL, submodelReference)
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
	ctx context.Context, baseURL string, submodelReference types.IReference,
) (*http.Request, error) {
	if submodelReference == nil {
		return nil, exchange.InvalidArgument("expected a submodel reference, but got nil")
	}
	return jsonbody.NewInstanceRequest(
		ctx, http.MethodPost, exchange.URL(baseURL, shellPath+"/submodel-refs", ""), submodelReference,
	)
}

func parsePostSubmodelReference(response *http.Response) (types.IReference, error) {
	if err := exchange.Expect(response, http.StatusCreated); err != nil {
		return nil, err
	}
	return jsonbody.Parse(response, jsonization.ReferenceFromJsonable)
}

// DeleteSubmodelReference removes the reference to the submodel with the
// given identifier from the Asset Administration Shell. The submodel itself
// is not deleted.
//
// Implements DeleteSubmodelReference: DELETE /aas/submodel-refs/{submodelIdentifier}
func DeleteSubmodelReference(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
) error {
	request, err := buildDeleteSubmodelReference(ctx, server.BaseURL, submodelIdentifier)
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
	ctx context.Context, baseURL string, submodelIdentifier string,
) (*http.Request, error) {
	segment, err := exchange.IDSegment("submodel identifier", submodelIdentifier)
	if err != nil {
		return nil, err
	}
	return jsonbody.NewRequest(
		ctx, http.MethodDelete,
		exchange.URL(baseURL, shellPath+"/submodel-refs/"+segment, ""),
		nil,
	)
}

func parseDeleteSubmodelReference(response *http.Response) error {
	return exchange.Expect(response, http.StatusNoContent)
}
