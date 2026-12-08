// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package conceptdescriptionrepository

import (
	"context"
	"net/http"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/exchange"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/jsonbody"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/signed"
	"github.com/eclipse-aascw/aas-core3.2-golang/jsonization"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// GetConceptDescriptionByID gets the concept description with the given
// identifier.
//
// Implements GetConceptDescriptionById: GET /concept-descriptions/{cdIdentifier}
func GetConceptDescriptionByID(
	ctx context.Context,
	server client.Server,
	cdIdentifier string,
) (types.IConceptDescription, error) {
	request, err := buildGetConceptDescriptionByID(ctx, server.BaseURL, cdIdentifier)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseGetConceptDescriptionByID(response)
}

func buildGetConceptDescriptionByID(
	ctx context.Context, baseURL string, cdIdentifier string,
) (*http.Request, error) {
	path, err := conceptDescriptionPath(cdIdentifier)
	if err != nil {
		return nil, err
	}
	return jsonbody.NewRequest(
		ctx, http.MethodGet, exchange.URL(baseURL, path, ""), nil,
	)
}

func parseGetConceptDescriptionByID(response *http.Response) (types.IConceptDescription, error) {
	if err := exchange.Expect(response, http.StatusOK); err != nil {
		return nil, err
	}
	return jsonbody.Parse(response, jsonization.ConceptDescriptionFromJsonable)
}

// PutConceptDescriptionByID creates or replaces the concept description with
// the given identifier.
//
// The server responds with 201 if it created the concept description, and
// with 204 if it replaced an existing one; the client accepts both, and does
// not parse the concept description, since it is the one the users sent.
//
// Implements PutConceptDescriptionById: PUT /concept-descriptions/{cdIdentifier}
func PutConceptDescriptionByID(
	ctx context.Context,
	server client.Server,
	cdIdentifier string,
	conceptDescription types.IConceptDescription,
) error {
	request, err := buildPutConceptDescriptionByID(ctx, server.BaseURL, cdIdentifier, conceptDescription)
	if err != nil {
		return err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return err
	}

	return parsePutConceptDescriptionByID(response)
}

func buildPutConceptDescriptionByID(
	ctx context.Context,
	baseURL string,
	cdIdentifier string,
	conceptDescription types.IConceptDescription,
) (*http.Request, error) {
	if conceptDescription == nil {
		return nil, exchange.InvalidArgument("expected a concept description, but got nil")
	}
	path, err := conceptDescriptionPath(cdIdentifier)
	if err != nil {
		return nil, err
	}
	return jsonbody.NewInstanceRequest(
		ctx, http.MethodPut, exchange.URL(baseURL, path, ""),
		conceptDescription,
	)
}

func parsePutConceptDescriptionByID(response *http.Response) error {
	return exchange.Expect(response, http.StatusCreated, http.StatusNoContent)
}

// DeleteConceptDescriptionByID deletes the concept description with the
// given identifier.
//
// Implements DeleteConceptDescriptionById: DELETE /concept-descriptions/{cdIdentifier}
func DeleteConceptDescriptionByID(
	ctx context.Context,
	server client.Server,
	cdIdentifier string,
) error {
	request, err := buildDeleteConceptDescriptionByID(ctx, server.BaseURL, cdIdentifier)
	if err != nil {
		return err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return err
	}

	return parseDeleteConceptDescriptionByID(response)
}

func buildDeleteConceptDescriptionByID(
	ctx context.Context, baseURL string, cdIdentifier string,
) (*http.Request, error) {
	path, err := conceptDescriptionPath(cdIdentifier)
	if err != nil {
		return nil, err
	}
	return jsonbody.NewRequest(
		ctx, http.MethodDelete, exchange.URL(baseURL, path, ""), nil,
	)
}

func parseDeleteConceptDescriptionByID(response *http.Response) error {
	return exchange.Expect(response, http.StatusNoContent)
}

// GetConceptDescriptionByIDSigned gets the concept description with the
// given identifier, signed by the server.
//
// The concept description is the payload of a JSON Web Signature (JWS,
// RFC 7515) in the compact serialization, signed with RS256, with the
// certificate chain of the signing key in the header x5c. The client does not
// verify the signature, since only the users know which certificates they
// trust. Verify it with a JWS library, and parse the verified payload with
// jsonization.ConceptDescriptionFromJsonable.
//
// Implements GetConceptDescriptionByIdSigned: GET /concept-descriptions/{cdIdentifier}/$signed
func GetConceptDescriptionByIDSigned(
	ctx context.Context,
	server client.Server,
	cdIdentifier string,
) (string, error) {
	request, err := buildGetConceptDescriptionByIDSigned(ctx, server.BaseURL, cdIdentifier)
	if err != nil {
		return "", err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return "", err
	}

	return parseGetConceptDescriptionByIDSigned(response)
}

func buildGetConceptDescriptionByIDSigned(
	ctx context.Context, baseURL string, cdIdentifier string,
) (*http.Request, error) {
	path, err := conceptDescriptionPath(cdIdentifier)
	if err != nil {
		return nil, err
	}
	return signed.NewRequest(
		ctx, exchange.URL(baseURL, path+"/$signed", ""),
	)
}

func parseGetConceptDescriptionByIDSigned(response *http.Response) (string, error) {
	return signed.Parse(response)
}
