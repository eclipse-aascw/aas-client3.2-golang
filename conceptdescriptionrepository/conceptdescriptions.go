// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package conceptdescriptionrepository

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

// GetAllConceptDescriptionsOptions are the optional parameters of
// [GetAllConceptDescriptions].
type GetAllConceptDescriptionsOptions struct {
	// IDShort selects only the concept descriptions with this ID-short.
	IDShort *string

	// IsCaseOf selects only the concept descriptions with this reference
	// among their isCaseOf.
	IsCaseOf types.IReference

	// DataSpecificationRef selects only the concept descriptions with an
	// embedded data specification of this reference.
	DataSpecificationRef types.IReference

	// CreatedFrom selects only the concept descriptions created at or after
	// this time.
	CreatedFrom *time.Time

	// UpdatedFrom selects only the concept descriptions updated at or after
	// this time.
	UpdatedFrom *time.Time

	// Limit is the maximum number of the concept descriptions in the page.
	Limit *int

	// Cursor is where to continue the listing from.
	Cursor *string
}

// GetAllConceptDescriptions lists a page of the concept descriptions in the
// repository.
//
// The function also implements GetAllConceptDescriptionsByIdShort,
// GetAllConceptDescriptionsByIsCaseOf and
// GetAllConceptDescriptionsByDataSpecificationReference of Part 2, which
// differ only in the filter; the OpenAPI makes them a single operation. The
// filters are combined with "and". The references are serialized to JSON and
// encoded in base64url, as the prose of Part 2 requires.
//
// Follow the pages with [client.All].
//
// Implements GetAllConceptDescriptions: GET /concept-descriptions
func GetAllConceptDescriptions(
	ctx context.Context,
	server client.Server,
	options *GetAllConceptDescriptionsOptions,
) (types.IGetConceptDescriptionsResult, error) {
	request, err := buildGetAllConceptDescriptions(ctx, server.BaseURL, options)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseGetAllConceptDescriptions(response)
}

func buildGetAllConceptDescriptions(
	ctx context.Context, baseURL string, options *GetAllConceptDescriptionsOptions,
) (*http.Request, error) {
	if options == nil {
		options = &GetAllConceptDescriptionsOptions{}
	}

	var q query.Query

	if options.IDShort != nil {
		q.Add("idShort", *options.IDShort)
	}

	if options.IsCaseOf != nil {
		encoded, err := query.EncodeInstance(options.IsCaseOf)
		if err != nil {
			return nil, err
		}
		q.Add("isCaseOf", encoded)
	}

	if options.DataSpecificationRef != nil {
		encoded, err := query.EncodeInstance(options.DataSpecificationRef)
		if err != nil {
			return nil, err
		}
		q.Add("dataSpecificationRef", encoded)
	}

	q = append(q, query.TimeRange(options.CreatedFrom, options.UpdatedFrom)...)
	q = append(q, query.Page(options.Limit, options.Cursor)...)

	return jsonbody.NewRequest(
		ctx, http.MethodGet, exchange.URL(baseURL, "/concept-descriptions", q.Encode()), nil,
	)
}

func parseGetAllConceptDescriptions(
	response *http.Response,
) (types.IGetConceptDescriptionsResult, error) {
	if err := exchange.Expect(response, http.StatusOK); err != nil {
		return nil, err
	}
	return jsonbody.ParsePage(response, jsonization.GetConceptDescriptionsResultFromJsonable)
}

// PostConceptDescription creates a new concept description in the
// repository, and gives it as stored by the server.
//
// Implements PostConceptDescription: POST /concept-descriptions
func PostConceptDescription(
	ctx context.Context,
	server client.Server,
	conceptDescription types.IConceptDescription,
) (types.IConceptDescription, error) {
	request, err := buildPostConceptDescription(ctx, server.BaseURL, conceptDescription)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parsePostConceptDescription(response)
}

func buildPostConceptDescription(
	ctx context.Context, baseURL string, conceptDescription types.IConceptDescription,
) (*http.Request, error) {
	if conceptDescription == nil {
		return nil, exchange.InvalidArgument("expected a concept description, but got nil")
	}
	return jsonbody.NewInstanceRequest(
		ctx, http.MethodPost, exchange.URL(baseURL, "/concept-descriptions", ""), conceptDescription,
	)
}

func parsePostConceptDescription(response *http.Response) (types.IConceptDescription, error) {
	if err := exchange.Expect(response, http.StatusCreated); err != nil {
		return nil, err
	}
	return jsonbody.Parse(response, jsonization.ConceptDescriptionFromJsonable)
}

// GetAllConceptDescriptionsRecentChangesOptions are the optional parameters
// of [GetAllConceptDescriptionsRecentChanges].
type GetAllConceptDescriptionsRecentChangesOptions struct {
	// CreatedFrom selects the concept descriptions created at or after this
	// time; it is combined with UpdatedFrom by "or".
	CreatedFrom *time.Time

	// UpdatedFrom selects the concept descriptions updated at or after this
	// time; it is combined with CreatedFrom by "or".
	UpdatedFrom *time.Time

	// Limit is the maximum number of the changes in the page.
	Limit *int

	// Cursor is where to continue the listing from.
	Cursor *string
}

// GetAllConceptDescriptionsRecentChanges lists a page of the changes of the
// concept descriptions in the repository.
//
// A change gives only the identifier of a concept description, and when it
// was created and last updated; get the concept descriptions themselves with
// [GetConceptDescriptionByID].
//
// A concept description is listed if it was created at or after
// CreatedFrom, or updated at or after UpdatedFrom. The times are createdAt
// and updatedAt of the administrative information as the users wrote them;
// the servers do not set them, so a concept description without them is not
// listed. The operation is experimental in Part 2 V3.2.
//
// Implements GetAllConceptDescriptionsRecentChanges: GET /concept-descriptions/$recent-changes
func GetAllConceptDescriptionsRecentChanges(
	ctx context.Context,
	server client.Server,
	options *GetAllConceptDescriptionsRecentChangesOptions,
) (types.IGetAllConceptDescriptionsRecentChangesResult, error) {
	request, err := buildGetAllConceptDescriptionsRecentChanges(ctx, server.BaseURL, options)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseGetAllConceptDescriptionsRecentChanges(response)
}

func buildGetAllConceptDescriptionsRecentChanges(
	ctx context.Context, baseURL string, options *GetAllConceptDescriptionsRecentChangesOptions,
) (*http.Request, error) {
	if options == nil {
		options = &GetAllConceptDescriptionsRecentChangesOptions{}
	}

	q := query.TimeRange(options.CreatedFrom, options.UpdatedFrom)
	q = append(q, query.Page(options.Limit, options.Cursor)...)

	return jsonbody.NewRequest(
		ctx, http.MethodGet,
		exchange.URL(baseURL, "/concept-descriptions/$recent-changes", q.Encode()),
		nil,
	)
}

func parseGetAllConceptDescriptionsRecentChanges(
	response *http.Response,
) (types.IGetAllConceptDescriptionsRecentChangesResult, error) {
	if err := exchange.Expect(response, http.StatusOK); err != nil {
		return nil, err
	}
	return jsonbody.ParsePage(
		response, jsonization.GetAllConceptDescriptionsRecentChangesResultFromJsonable,
	)
}
