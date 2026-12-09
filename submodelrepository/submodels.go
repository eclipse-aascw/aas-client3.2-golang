// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package submodelrepository

import (
	"context"
	"net/http"
	"time"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/exchange"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/jsonbody"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/metadata"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/query"
	"github.com/eclipse-aascw/aas-core3.2-golang/jsonization"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// GetAllSubmodelsOptions are the optional parameters of [GetAllSubmodels].
type GetAllSubmodelsOptions struct {
	// SemanticID selects only the submodels with this semantic ID or
	// supplemental semantic ID.
	SemanticID types.IReference

	// IDShort selects only the submodels with this ID-short.
	IDShort *string

	// CreatedFrom selects only the submodels created at or after this time.
	CreatedFrom *time.Time

	// UpdatedFrom selects only the submodels updated at or after this time.
	UpdatedFrom *time.Time

	// Limit is the maximum number of the submodels in the page.
	Limit *int

	// Cursor is where to continue the listing from.
	Cursor *string

	// Level is the depth of the returned submodels.
	Level *types.Level

	// Extent tells whether the values of the blobs are included.
	Extent *types.Extent
}

// GetAllSubmodels lists a page of the submodels in the repository.
//
// Follow the pages with [client.All].
//
// Implements GetAllSubmodels: GET /submodels
func GetAllSubmodels(
	ctx context.Context,
	server client.Server,
	options *GetAllSubmodelsOptions,
) (types.IGetSubmodelsResult, error) {
	request, err := buildGetAllSubmodels(ctx, server.BaseURL, options)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseGetAllSubmodels(response)
}

func buildGetAllSubmodels(
	ctx context.Context, baseURL string, options *GetAllSubmodelsOptions,
) (*http.Request, error) {
	if options == nil {
		options = &GetAllSubmodelsOptions{}
	}

	q, err := submodelsQuery(
		options.SemanticID, options.IDShort, options.CreatedFrom, options.UpdatedFrom,
		options.Limit, options.Cursor,
	)
	if err != nil {
		return nil, err
	}

	modifiers, err := query.Modifiers(options.Level, options.Extent)
	if err != nil {
		return nil, err
	}

	return jsonbody.NewRequest(
		ctx, http.MethodGet,
		exchange.URL(baseURL, "/submodels", append(q, modifiers...).Encode()),
		nil,
	)
}

func parseGetAllSubmodels(response *http.Response) (types.IGetSubmodelsResult, error) {
	if err := exchange.Expect(response, http.StatusOK); err != nil {
		return nil, err
	}
	return jsonbody.ParsePage(response, jsonization.GetSubmodelsResultFromJsonable)
}

// PostSubmodel creates a new submodel in the repository, and gives it as
// stored by the server.
//
// Implements PostSubmodel: POST /submodels
func PostSubmodel(
	ctx context.Context,
	server client.Server,
	submodel types.ISubmodel,
) (types.ISubmodel, error) {
	request, err := buildPostSubmodel(ctx, server.BaseURL, submodel)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parsePostSubmodel(response)
}

func buildPostSubmodel(
	ctx context.Context, baseURL string, submodel types.ISubmodel,
) (*http.Request, error) {
	if submodel == nil {
		return nil, exchange.InvalidArgument("expected a submodel, but got nil")
	}
	return jsonbody.NewInstanceRequest(
		ctx, http.MethodPost, exchange.URL(baseURL, "/submodels", ""), submodel,
	)
}

func parsePostSubmodel(response *http.Response) (types.ISubmodel, error) {
	if err := exchange.Expect(response, http.StatusCreated); err != nil {
		return nil, err
	}
	return jsonbody.Parse(response, jsonization.SubmodelFromJsonable)
}

// GetAllSubmodelsMetadataOptions are the optional parameters of
// [GetAllSubmodelsMetadata].
type GetAllSubmodelsMetadataOptions struct {
	// SemanticID selects only the submodels with this semantic ID or
	// supplemental semantic ID.
	SemanticID types.IReference

	// IDShort selects only the submodels with this ID-short.
	IDShort *string

	// CreatedFrom selects only the submodels created at or after this time.
	CreatedFrom *time.Time

	// UpdatedFrom selects only the submodels updated at or after this time.
	UpdatedFrom *time.Time

	// Limit is the maximum number of the submodels in the page.
	Limit *int

	// Cursor is where to continue the listing from.
	Cursor *string
}

// GetAllSubmodelsMetadata lists a page of the metadata of the submodels in
// the repository.
//
// Implements GetAllSubmodels-Metadata: GET /submodels/$metadata
func GetAllSubmodelsMetadata(
	ctx context.Context,
	server client.Server,
	options *GetAllSubmodelsMetadataOptions,
) (types.IGetSubmodelsMetadataResult, error) {
	request, err := buildGetAllSubmodelsMetadata(ctx, server.BaseURL, options)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseGetAllSubmodelsMetadata(response)
}

func buildGetAllSubmodelsMetadata(
	ctx context.Context, baseURL string, options *GetAllSubmodelsMetadataOptions,
) (*http.Request, error) {
	if options == nil {
		options = &GetAllSubmodelsMetadataOptions{}
	}

	q, err := submodelsQuery(
		options.SemanticID, options.IDShort, options.CreatedFrom, options.UpdatedFrom,
		options.Limit, options.Cursor,
	)
	if err != nil {
		return nil, err
	}

	return jsonbody.NewRequest(
		ctx, http.MethodGet, exchange.URL(baseURL, "/submodels/$metadata", q.Encode()), nil,
	)
}

func parseGetAllSubmodelsMetadata(response *http.Response) (types.IGetSubmodelsMetadataResult, error) {
	if err := exchange.Expect(response, http.StatusOK); err != nil {
		return nil, err
	}
	return metadata.ParsePage(response, jsonization.GetSubmodelsMetadataResultFromJsonable)
}

// GetAllSubmodelsReferenceOptions are the optional parameters of
// [GetAllSubmodelsReference].
type GetAllSubmodelsReferenceOptions struct {
	// SemanticID selects only the submodels with this semantic ID or
	// supplemental semantic ID.
	SemanticID types.IReference

	// IDShort selects only the submodels with this ID-short.
	IDShort *string

	// CreatedFrom selects only the submodels created at or after this time.
	CreatedFrom *time.Time

	// UpdatedFrom selects only the submodels updated at or after this time.
	UpdatedFrom *time.Time

	// Limit is the maximum number of the references in the page.
	Limit *int

	// Cursor is where to continue the listing from.
	Cursor *string
}

// GetAllSubmodelsReference lists a page of the references to the submodels
// in the repository.
//
// This is not to be confused with aasrepository.GetAllSubmodelReferences,
// which lists the submodel references of an Asset Administration Shell.
//
// Implements GetAllSubmodels-Reference: GET /submodels/$reference
func GetAllSubmodelsReference(
	ctx context.Context,
	server client.Server,
	options *GetAllSubmodelsReferenceOptions,
) (types.IGetReferencesResult, error) {
	request, err := buildGetAllSubmodelsReference(ctx, server.BaseURL, options)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseGetAllSubmodelsReference(response)
}

func buildGetAllSubmodelsReference(
	ctx context.Context, baseURL string, options *GetAllSubmodelsReferenceOptions,
) (*http.Request, error) {
	if options == nil {
		options = &GetAllSubmodelsReferenceOptions{}
	}

	q, err := submodelsQuery(
		options.SemanticID, options.IDShort, options.CreatedFrom, options.UpdatedFrom,
		options.Limit, options.Cursor,
	)
	if err != nil {
		return nil, err
	}

	return jsonbody.NewRequest(
		ctx, http.MethodGet, exchange.URL(baseURL, "/submodels/$reference", q.Encode()), nil,
	)
}

func parseGetAllSubmodelsReference(response *http.Response) (types.IGetReferencesResult, error) {
	if err := exchange.Expect(response, http.StatusOK); err != nil {
		return nil, err
	}
	return jsonbody.ParsePage(response, jsonization.GetReferencesResultFromJsonable)
}

// GetAllSubmodelsValueOnlyOptions are the optional parameters of
// [GetAllSubmodelsValueOnly].
type GetAllSubmodelsValueOnlyOptions struct {
	// SemanticID selects only the submodels with this semantic ID or
	// supplemental semantic ID.
	SemanticID types.IReference

	// IDShort selects only the submodels with this ID-short.
	IDShort *string

	// CreatedFrom selects only the submodels created at or after this time.
	CreatedFrom *time.Time

	// UpdatedFrom selects only the submodels updated at or after this time.
	UpdatedFrom *time.Time

	// Limit is the maximum number of the submodels in the page.
	Limit *int

	// Cursor is where to continue the listing from.
	Cursor *string

	// Level is the depth of the returned values.
	Level *types.Level

	// Extent tells whether the values of the blobs are included.
	Extent *types.Extent
}

// GetAllSubmodelsValueOnly lists a page of the values of the submodels in the
// repository.
//
// Each item of the page is the ValueOnly serialization of a submodel, a JSON
// object keyed by the ID-shorts of its elements. The ValueOnly serialization
// carries no identifier, so the items can not be told apart by their
// submodels; filter by IDShort or SemanticID to narrow the page down.
//
// Implements GetAllSubmodels-ValueOnly: GET /submodels/$value
func GetAllSubmodelsValueOnly(
	ctx context.Context,
	server client.Server,
	options *GetAllSubmodelsValueOnlyOptions,
) (types.IGetSubmodelsValueResult, error) {
	request, err := buildGetAllSubmodelsValueOnly(ctx, server.BaseURL, options)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseGetAllSubmodelsValueOnly(response)
}

func buildGetAllSubmodelsValueOnly(
	ctx context.Context, baseURL string, options *GetAllSubmodelsValueOnlyOptions,
) (*http.Request, error) {
	if options == nil {
		options = &GetAllSubmodelsValueOnlyOptions{}
	}

	q, err := submodelsQuery(
		options.SemanticID, options.IDShort, options.CreatedFrom, options.UpdatedFrom,
		options.Limit, options.Cursor,
	)
	if err != nil {
		return nil, err
	}

	modifiers, err := query.Modifiers(options.Level, options.Extent)
	if err != nil {
		return nil, err
	}

	return jsonbody.NewRequest(
		ctx, http.MethodGet,
		exchange.URL(baseURL, "/submodels/$value", append(q, modifiers...).Encode()),
		nil,
	)
}

func parseGetAllSubmodelsValueOnly(response *http.Response) (types.IGetSubmodelsValueResult, error) {
	if err := exchange.Expect(response, http.StatusOK); err != nil {
		return nil, err
	}
	return jsonbody.ParsePage(response, jsonization.GetSubmodelsValueResultFromJsonable)
}

// GetAllSubmodelsPathOptions are the optional parameters of
// [GetAllSubmodelsPath].
type GetAllSubmodelsPathOptions struct {
	// SemanticID selects only the submodels with this semantic ID or
	// supplemental semantic ID.
	SemanticID types.IReference

	// IDShort selects only the submodels with this ID-short.
	IDShort *string

	// CreatedFrom selects only the submodels created at or after this time.
	CreatedFrom *time.Time

	// UpdatedFrom selects only the submodels updated at or after this time.
	UpdatedFrom *time.Time

	// Limit is the maximum number of the paths, not of the submodels, in the
	// page.
	Limit *int

	// Cursor is where to continue the listing from.
	Cursor *string

	// Level is the depth of the returned paths.
	Level *types.Level
}

// GetAllSubmodelsPath lists a page of the ID-short paths of the elements of
// the submodels in the repository.
//
// Part 2 gives a single flat page of paths for all the matching submodels.
// The paths carry no identifier of their submodels, so filter by IDShort or
// SemanticID, or get the paths of a single submodel with
// [GetSubmodelByIDPath].
//
// Implements GetAllSubmodels-Path: GET /submodels/$path
func GetAllSubmodelsPath(
	ctx context.Context,
	server client.Server,
	options *GetAllSubmodelsPathOptions,
) (types.IGetPathItemsResult, error) {
	request, err := buildGetAllSubmodelsPath(ctx, server.BaseURL, options)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseGetAllSubmodelsPath(response)
}

func buildGetAllSubmodelsPath(
	ctx context.Context, baseURL string, options *GetAllSubmodelsPathOptions,
) (*http.Request, error) {
	if options == nil {
		options = &GetAllSubmodelsPathOptions{}
	}

	q, err := submodelsQuery(
		options.SemanticID, options.IDShort, options.CreatedFrom, options.UpdatedFrom,
		options.Limit, options.Cursor,
	)
	if err != nil {
		return nil, err
	}

	modifiers, err := query.Modifiers(options.Level, nil)
	if err != nil {
		return nil, err
	}

	return jsonbody.NewRequest(
		ctx, http.MethodGet,
		exchange.URL(baseURL, "/submodels/$path", append(q, modifiers...).Encode()),
		nil,
	)
}

func parseGetAllSubmodelsPath(response *http.Response) (types.IGetPathItemsResult, error) {
	if err := exchange.Expect(response, http.StatusOK); err != nil {
		return nil, err
	}
	return jsonbody.ParsePage(response, jsonization.GetPathItemsResultFromJsonable)
}

// GetAllSubmodelsRecentChangesOptions are the optional parameters of
// [GetAllSubmodelsRecentChanges].
type GetAllSubmodelsRecentChangesOptions struct {
	// SemanticID selects only the submodels with this semantic ID or
	// supplemental semantic ID.
	SemanticID types.IReference

	// IDShort selects only the submodels with this ID-short.
	IDShort *string

	// CreatedFrom selects the submodels created at or after this time; it is
	// combined with UpdatedFrom by "or".
	CreatedFrom *time.Time

	// UpdatedFrom selects the submodels updated at or after this time; it is
	// combined with CreatedFrom by "or".
	UpdatedFrom *time.Time

	// Limit is the maximum number of the changes in the page.
	Limit *int

	// Cursor is where to continue the listing from.
	Cursor *string
}

// GetAllSubmodelsRecentChanges lists a page of the changes of the submodels
// in the repository.
//
// A change gives only the identifier of a submodel, its semantic IDs, and
// when it was created and last updated; get the submodels themselves with
// [GetSubmodelByID].
//
// The filters are combined with "and", except CreatedFrom and UpdatedFrom,
// which are combined with "or": a submodel is listed if it was created at or
// after CreatedFrom, or updated at or after UpdatedFrom. The times are
// createdAt and updatedAt of the administrative information as the users
// wrote them; the servers do not set them, so a submodel without them is not
// listed. The operation is experimental in Part 2 V3.2.
//
// Implements GetAllSubmodelsRecentChanges: GET /submodels/$recent-changes
func GetAllSubmodelsRecentChanges(
	ctx context.Context,
	server client.Server,
	options *GetAllSubmodelsRecentChangesOptions,
) (types.IGetAllSubmodelsRecentChangesResult, error) {
	request, err := buildGetAllSubmodelsRecentChanges(ctx, server.BaseURL, options)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseGetAllSubmodelsRecentChanges(response)
}

func buildGetAllSubmodelsRecentChanges(
	ctx context.Context, baseURL string, options *GetAllSubmodelsRecentChangesOptions,
) (*http.Request, error) {
	if options == nil {
		options = &GetAllSubmodelsRecentChangesOptions{}
	}

	q, err := submodelsQuery(
		options.SemanticID, options.IDShort, options.CreatedFrom, options.UpdatedFrom,
		options.Limit, options.Cursor,
	)
	if err != nil {
		return nil, err
	}

	return jsonbody.NewRequest(
		ctx, http.MethodGet, exchange.URL(baseURL, "/submodels/$recent-changes", q.Encode()), nil,
	)
}

func parseGetAllSubmodelsRecentChanges(
	response *http.Response,
) (types.IGetAllSubmodelsRecentChangesResult, error) {
	if err := exchange.Expect(response, http.StatusOK); err != nil {
		return nil, err
	}
	return jsonbody.ParsePage(response, jsonization.GetAllSubmodelsRecentChangesResultFromJsonable)
}
