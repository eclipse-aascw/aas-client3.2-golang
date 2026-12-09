// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

// Package description implements the operation of the Description API of
// Part 2.
//
// Every service gives its description at /description, relative to its base
// URL, so the functions take the server of whichever service is to be
// described. [GetSelfDescription] implements the operation, and
// [GetSelfDescriptionProfiles] implements the same operation, but keeps the
// proprietary profiles.
//
// For example:
//
//	server := client.Server{BaseURL: "https://example.com/api/v3.2"}
//
//	profiles, err := description.GetSelfDescriptionProfiles(ctx, server)
//	if err != nil {
//		return err
//	}
//	for _, profile := range profiles {
//		fmt.Println(profile)
//	}
package description

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/exchange"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/jsonbody"
	"github.com/eclipse-aascw/aas-core3.2-golang/jsonization"
	"github.com/eclipse-aascw/aas-core3.2-golang/stringification"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// GetSelfDescription gets the description of the service, which lists the
// profiles it implements.
//
// The profiles are the literals of types.ServiceSpecificationProfileEnum.
// A server may also list proprietary profiles and properties; the client
// drops them before the de-serialization, as the OpenAPI of Part 2 asks the
// clients to ignore them. Use [GetSelfDescriptionProfiles] to get the
// proprietary profiles too.
//
// Implements GetSelfDescription: GET /description
func GetSelfDescription(
	ctx context.Context,
	server client.Server,
) (types.IServiceDescription, error) {
	request, err := buildGetSelfDescription(ctx, server.BaseURL)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseGetSelfDescription(response)
}

func buildGetSelfDescription(ctx context.Context, baseURL string) (*http.Request, error) {
	return jsonbody.NewRequest(ctx, http.MethodGet, exchange.URL(baseURL, "/description", ""), nil)
}

func parseGetSelfDescription(response *http.Response) (types.IServiceDescription, error) {
	if err := exchange.Expect(response, http.StatusOK); err != nil {
		return nil, err
	}
	return jsonbody.ParseAdapted(response, dropTheUnknown, jsonization.ServiceDescriptionFromJsonable)
}

// dropTheUnknown drops the proprietary profiles and properties from the
// parsed description, in place.
//
// The OpenAPI of Part 2 lets a server include proprietary profiles and
// properties in its description, and says that the clients "should be
// designed to ignore unknown profiles". aas-core3.2-golang de-serializes the
// profiles as the enumeration of the prose, and refuses any other property.
// Anything which is not a description is left as it is, so that the
// de-serialization reports it.
func dropTheUnknown(jsonable any) error {
	object, ok := jsonable.(map[string]any)
	if !ok {
		return nil
	}

	for key := range object {
		if key != "profiles" {
			delete(object, key)
		}
	}

	profiles, ok := object["profiles"].([]any)
	if !ok {
		return nil
	}

	known := make([]any, 0, len(profiles))
	for _, profile := range profiles {
		if text, ok := profile.(string); ok {
			if _, ok := stringification.ServiceSpecificationProfileEnumFromString(text); !ok {
				continue
			}
		}
		known = append(known, profile)
	}
	object["profiles"] = known
	return nil
}

// GetSelfDescriptionProfiles gets all the profiles which the service lists
// in its description, as strings, in the order of the server.
//
// In contrast to [GetSelfDescription], the proprietary profiles, which Part 2
// allows, are kept, such as those of Eclipse BaSyx. The proprietary
// properties of the description are ignored. As the OpenAPI requires, the
// description must list at least one profile, and every profile must be a
// string.
//
// Implements GetSelfDescription: GET /description
func GetSelfDescriptionProfiles(
	ctx context.Context,
	server client.Server,
) ([]string, error) {
	request, err := buildGetSelfDescriptionProfiles(ctx, server.BaseURL)
	if err != nil {
		return nil, err
	}

	response, err := exchange.Do(server, request)
	if err != nil {
		return nil, err
	}

	return parseGetSelfDescriptionProfiles(response)
}

func buildGetSelfDescriptionProfiles(ctx context.Context, baseURL string) (*http.Request, error) {
	return buildGetSelfDescription(ctx, baseURL)
}

func parseGetSelfDescriptionProfiles(response *http.Response) ([]string, error) {
	if err := exchange.Expect(response, http.StatusOK); err != nil {
		return nil, err
	}
	return jsonbody.Parse(response, profilesFromJsonable)
}

// profilesFromJsonable de-serializes the profiles of a description as they
// are, including the unknown ones.
func profilesFromJsonable(jsonable any) ([]string, error) {
	object, ok := jsonable.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("expected a JSON object of a description, but got %T", jsonable)
	}

	value, ok := object["profiles"]
	if !ok {
		return nil, errors.New("the required property 'profiles' is missing")
	}

	items, ok := value.([]any)
	if !ok {
		return nil, fmt.Errorf("expected the profiles to be a JSON array, but got %T", value)
	}

	if len(items) == 0 {
		return nil, errors.New("expected at least one profile, but got none")
	}

	profiles := make([]string, 0, len(items))
	for i, item := range items {
		profile, ok := item.(string)
		if !ok {
			return nil, fmt.Errorf("expected the profile at index %d to be a string, but got %T", i, item)
		}
		profiles = append(profiles, profile)
	}
	return profiles, nil
}
