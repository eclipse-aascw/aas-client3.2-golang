// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package submodelregistry

import (
	"context"
	"net/http"
	"time"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/exchange"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/jsonbody"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/query"
	"github.com/eclipse-aascw/aas-core3.2-golang/jsonization"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// GetAllSubmodelDescriptorsOptions are the optional parameters of
// [GetAllSubmodelDescriptors].
type GetAllSubmodelDescriptorsOptions struct {
	// CreatedFrom selects only the descriptors created at or after this time.
	CreatedFrom *time.Time

	// UpdatedFrom selects only the descriptors updated at or after this time.
	UpdatedFrom *time.Time

	// Limit is the maximum number of the descriptors in the page.
	Limit *int

	// Cursor is where to continue the listing from.
	Cursor *string
}

// GetAllSubmodelDescriptors lists a page of the submodel descriptors in the
// registry.
//
// Follow the pages with [client.All].
//
// Implements GetAllSubmodelDescriptors: GET /submodel-descriptors
func GetAllSubmodelDescriptors(
	ctx context.Context,
	server client.Server,
	options *GetAllSubmodelDescriptorsOptions,
) (types.IGetSubmodelDescriptorsResult, error) {
	request, err := buildGetAllSubmodelDescriptors(ctx, server.BaseURL, options)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseGetAllSubmodelDescriptors(response)
}

func buildGetAllSubmodelDescriptors(
	ctx context.Context, baseURL string, options *GetAllSubmodelDescriptorsOptions,
) (*http.Request, error) {
	if options == nil {
		options = &GetAllSubmodelDescriptorsOptions{}
	}
	q := query.TimeRange(options.CreatedFrom, options.UpdatedFrom)
	q = append(q, query.Page(options.Limit, options.Cursor)...)
	return jsonbody.NewRequest(
		ctx, http.MethodGet, exchange.URL(baseURL, "/submodel-descriptors", q.Encode()), nil,
	)
}

func parseGetAllSubmodelDescriptors(response *http.Response) (types.IGetSubmodelDescriptorsResult, error) {
	if err := exchange.Expect(response, http.StatusOK); err != nil {
		return nil, err
	}
	return jsonbody.ParsePage(response, jsonization.GetSubmodelDescriptorsResultFromJsonable)
}

// PostSubmodelDescriptor registers a submodel with a new descriptor, and
// gives it as stored by the server.
//
// Implements PostSubmodelDescriptor: POST /submodel-descriptors
func PostSubmodelDescriptor(
	ctx context.Context,
	server client.Server,
	submodelDescriptor types.ISubmodelDescriptor,
) (types.ISubmodelDescriptor, error) {
	request, err := buildPostSubmodelDescriptor(ctx, server.BaseURL, submodelDescriptor)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parsePostSubmodelDescriptor(response)
}

func buildPostSubmodelDescriptor(
	ctx context.Context, baseURL string, submodelDescriptor types.ISubmodelDescriptor,
) (*http.Request, error) {
	if submodelDescriptor == nil {
		return nil, exchange.InvalidArgument("expected a submodel descriptor, but got nil")
	}
	return jsonbody.NewDescriptorRequest(
		ctx, http.MethodPost, exchange.URL(baseURL, "/submodel-descriptors", ""), submodelDescriptor,
	)
}

func parsePostSubmodelDescriptor(response *http.Response) (types.ISubmodelDescriptor, error) {
	if err := exchange.Expect(response, http.StatusCreated); err != nil {
		return nil, err
	}
	return jsonbody.Parse(response, jsonization.SubmodelDescriptorFromJsonable)
}

// GetSubmodelDescriptorByID gets the submodel descriptor with the given
// identifier.
//
// Implements GetSubmodelDescriptorById: GET /submodel-descriptors/{submodelIdentifier}
func GetSubmodelDescriptorByID(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
) (types.ISubmodelDescriptor, error) {
	request, err := buildGetSubmodelDescriptorByID(ctx, server.BaseURL, submodelIdentifier)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseGetSubmodelDescriptorByID(response)
}

func buildGetSubmodelDescriptorByID(
	ctx context.Context, baseURL string, submodelIdentifier string,
) (*http.Request, error) {
	path, err := submodelDescriptorPath(submodelIdentifier)
	if err != nil {
		return nil, err
	}
	return jsonbody.NewRequest(ctx, http.MethodGet, exchange.URL(baseURL, path, ""), nil)
}

func parseGetSubmodelDescriptorByID(response *http.Response) (types.ISubmodelDescriptor, error) {
	if err := exchange.Expect(response, http.StatusOK); err != nil {
		return nil, err
	}
	return jsonbody.Parse(response, jsonization.SubmodelDescriptorFromJsonable)
}

// PutSubmodelDescriptorByID creates or replaces the submodel descriptor with
// the given identifier.
//
// The server responds with the descriptor if it created it, but the function
// does not parse it, since it is the one which was sent.
//
// Implements PutSubmodelDescriptorById: PUT /submodel-descriptors/{submodelIdentifier}
func PutSubmodelDescriptorByID(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	submodelDescriptor types.ISubmodelDescriptor,
) error {
	request, err := buildPutSubmodelDescriptorByID(ctx, server.BaseURL, submodelIdentifier, submodelDescriptor)
	if err != nil {
		return err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return err
	}

	return parsePutSubmodelDescriptorByID(response)
}

func buildPutSubmodelDescriptorByID(
	ctx context.Context, baseURL string, submodelIdentifier string, submodelDescriptor types.ISubmodelDescriptor,
) (*http.Request, error) {
	if submodelDescriptor == nil {
		return nil, exchange.InvalidArgument("expected a submodel descriptor, but got nil")
	}
	path, err := submodelDescriptorPath(submodelIdentifier)
	if err != nil {
		return nil, err
	}
	return jsonbody.NewDescriptorRequest(
		ctx, http.MethodPut, exchange.URL(baseURL, path, ""), submodelDescriptor,
	)
}

func parsePutSubmodelDescriptorByID(response *http.Response) error {
	return exchange.Expect(response, http.StatusCreated, http.StatusNoContent)
}

// DeleteSubmodelDescriptorByID de-registers the submodel with the given
// identifier by deleting its descriptor.
//
// Implements DeleteSubmodelDescriptorById: DELETE /submodel-descriptors/{submodelIdentifier}
func DeleteSubmodelDescriptorByID(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
) error {
	request, err := buildDeleteSubmodelDescriptorByID(ctx, server.BaseURL, submodelIdentifier)
	if err != nil {
		return err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return err
	}

	return parseDeleteSubmodelDescriptorByID(response)
}

func buildDeleteSubmodelDescriptorByID(
	ctx context.Context, baseURL string, submodelIdentifier string,
) (*http.Request, error) {
	path, err := submodelDescriptorPath(submodelIdentifier)
	if err != nil {
		return nil, err
	}
	return jsonbody.NewRequest(ctx, http.MethodDelete, exchange.URL(baseURL, path, ""), nil)
}

func parseDeleteSubmodelDescriptorByID(response *http.Response) error {
	return exchange.Expect(response, http.StatusNoContent)
}
