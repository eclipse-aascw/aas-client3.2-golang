// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package aasregistry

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

// GetAllSubmodelDescriptorsThroughSuperpathOptions are the optional
// parameters of [GetAllSubmodelDescriptorsThroughSuperpath].
type GetAllSubmodelDescriptorsThroughSuperpathOptions struct {
	// Limit is the maximum number of the submodel descriptors in the page.
	Limit *int

	// Cursor is where to continue the listing from.
	Cursor *string
}

// GetAllSubmodelDescriptorsThroughSuperpath lists a page of the submodel
// descriptors in the descriptor of the Asset Administration Shell.
//
// Follow the pages with [client.All].
//
// Implements GetAllSubmodelDescriptorsThroughSuperpath: GET /shell-descriptors/{aasIdentifier}/submodel-descriptors
func GetAllSubmodelDescriptorsThroughSuperpath(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	options *GetAllSubmodelDescriptorsThroughSuperpathOptions,
) (types.IGetSubmodelDescriptorsResult, error) {
	request, err := buildGetAllSubmodelDescriptorsThroughSuperpath(ctx, server.BaseURL, aasIdentifier, options)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseGetAllSubmodelDescriptorsThroughSuperpath(response)
}

func buildGetAllSubmodelDescriptorsThroughSuperpath(
	ctx context.Context, baseURL string, aasIdentifier string, options *GetAllSubmodelDescriptorsThroughSuperpathOptions,
) (*http.Request, error) {
	if options == nil {
		options = &GetAllSubmodelDescriptorsThroughSuperpathOptions{}
	}
	path, err := submodelDescriptorsPath(aasIdentifier)
	if err != nil {
		return nil, err
	}
	return jsonbody.NewRequest(
		ctx, http.MethodGet,
		exchange.URL(baseURL, path, query.Page(options.Limit, options.Cursor).Encode()),
		nil,
	)
}

func parseGetAllSubmodelDescriptorsThroughSuperpath(response *http.Response) (types.IGetSubmodelDescriptorsResult, error) {
	if err := exchange.Expect(response, http.StatusOK); err != nil {
		return nil, err
	}
	return jsonbody.ParsePage(response, jsonization.GetSubmodelDescriptorsResultFromJsonable)
}

// PostSubmodelDescriptorThroughSuperpath adds a new submodel descriptor to
// the descriptor of the Asset Administration Shell, and gives it as stored by
// the server.
//
// Implements PostSubmodelDescriptor-ThroughSuperpath: POST /shell-descriptors/{aasIdentifier}/submodel-descriptors
func PostSubmodelDescriptorThroughSuperpath(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelDescriptor types.ISubmodelDescriptor,
) (types.ISubmodelDescriptor, error) {
	request, err := buildPostSubmodelDescriptorThroughSuperpath(ctx, server.BaseURL, aasIdentifier, submodelDescriptor)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parsePostSubmodelDescriptorThroughSuperpath(response)
}

func buildPostSubmodelDescriptorThroughSuperpath(
	ctx context.Context, baseURL string, aasIdentifier string, submodelDescriptor types.ISubmodelDescriptor,
) (*http.Request, error) {
	if submodelDescriptor == nil {
		return nil, exchange.InvalidArgument("expected a submodel descriptor, but got nil")
	}
	path, err := submodelDescriptorsPath(aasIdentifier)
	if err != nil {
		return nil, err
	}
	return jsonbody.NewDescriptorRequest(
		ctx, http.MethodPost, exchange.URL(baseURL, path, ""), submodelDescriptor,
	)
}

func parsePostSubmodelDescriptorThroughSuperpath(response *http.Response) (types.ISubmodelDescriptor, error) {
	if err := exchange.Expect(response, http.StatusCreated); err != nil {
		return nil, err
	}
	return jsonbody.Parse(response, jsonization.SubmodelDescriptorFromJsonable)
}

// GetSubmodelDescriptorByIDThroughSuperpath gets the submodel descriptor with
// the given identifier in the descriptor of the Asset Administration Shell.
//
// Implements GetSubmodelDescriptorByIdThroughSuperpath: GET /shell-descriptors/{aasIdentifier}/submodel-descriptors/{submodelIdentifier}
func GetSubmodelDescriptorByIDThroughSuperpath(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelIdentifier string,
) (types.ISubmodelDescriptor, error) {
	request, err := buildGetSubmodelDescriptorByIDThroughSuperpath(ctx, server.BaseURL, aasIdentifier, submodelIdentifier)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseGetSubmodelDescriptorByIDThroughSuperpath(response)
}

func buildGetSubmodelDescriptorByIDThroughSuperpath(
	ctx context.Context, baseURL string, aasIdentifier string, submodelIdentifier string,
) (*http.Request, error) {
	path, err := submodelDescriptorPath(aasIdentifier, submodelIdentifier)
	if err != nil {
		return nil, err
	}
	return jsonbody.NewRequest(ctx, http.MethodGet, exchange.URL(baseURL, path, ""), nil)
}

func parseGetSubmodelDescriptorByIDThroughSuperpath(response *http.Response) (types.ISubmodelDescriptor, error) {
	if err := exchange.Expect(response, http.StatusOK); err != nil {
		return nil, err
	}
	return jsonbody.Parse(response, jsonization.SubmodelDescriptorFromJsonable)
}

// PutSubmodelDescriptorByIDThroughSuperpath creates or replaces the submodel
// descriptor with the given identifier in the descriptor of the Asset
// Administration Shell.
//
// The server responds with the descriptor if it created it, but the function
// does not parse it, since it is the one which was sent.
//
// Implements PutSubmodelDescriptorByIdThroughSuperpath: PUT /shell-descriptors/{aasIdentifier}/submodel-descriptors/{submodelIdentifier}
func PutSubmodelDescriptorByIDThroughSuperpath(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelIdentifier string,
	submodelDescriptor types.ISubmodelDescriptor,
) error {
	request, err := buildPutSubmodelDescriptorByIDThroughSuperpath(ctx, server.BaseURL, aasIdentifier, submodelIdentifier, submodelDescriptor)
	if err != nil {
		return err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return err
	}

	return parsePutSubmodelDescriptorByIDThroughSuperpath(response)
}

func buildPutSubmodelDescriptorByIDThroughSuperpath(
	ctx context.Context, baseURL string, aasIdentifier string, submodelIdentifier string, submodelDescriptor types.ISubmodelDescriptor,
) (*http.Request, error) {
	if submodelDescriptor == nil {
		return nil, exchange.InvalidArgument("expected a submodel descriptor, but got nil")
	}
	path, err := submodelDescriptorPath(aasIdentifier, submodelIdentifier)
	if err != nil {
		return nil, err
	}
	return jsonbody.NewDescriptorRequest(
		ctx, http.MethodPut, exchange.URL(baseURL, path, ""), submodelDescriptor,
	)
}

func parsePutSubmodelDescriptorByIDThroughSuperpath(response *http.Response) error {
	return exchange.Expect(response, http.StatusCreated, http.StatusNoContent)
}

// DeleteSubmodelDescriptorByIDThroughSuperpath deletes the submodel
// descriptor with the given identifier in the descriptor of the Asset
// Administration Shell.
//
// Implements DeleteSubmodelDescriptorByIdThroughSuperpath: DELETE /shell-descriptors/{aasIdentifier}/submodel-descriptors/{submodelIdentifier}
func DeleteSubmodelDescriptorByIDThroughSuperpath(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelIdentifier string,
) error {
	request, err := buildDeleteSubmodelDescriptorByIDThroughSuperpath(ctx, server.BaseURL, aasIdentifier, submodelIdentifier)
	if err != nil {
		return err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return err
	}

	return parseDeleteSubmodelDescriptorByIDThroughSuperpath(response)
}

func buildDeleteSubmodelDescriptorByIDThroughSuperpath(
	ctx context.Context, baseURL string, aasIdentifier string, submodelIdentifier string,
) (*http.Request, error) {
	path, err := submodelDescriptorPath(aasIdentifier, submodelIdentifier)
	if err != nil {
		return nil, err
	}
	return jsonbody.NewRequest(ctx, http.MethodDelete, exchange.URL(baseURL, path, ""), nil)
}

func parseDeleteSubmodelDescriptorByIDThroughSuperpath(response *http.Response) error {
	return exchange.Expect(response, http.StatusNoContent)
}
