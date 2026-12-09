// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package aasregistry

import (
	"context"

	"github.com/eclipse-aascw/aas-client3.2-golang/aasregistry"
	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/check"
	"github.com/eclipse-aascw/aas-core3.2-golang/jsonization"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// GetAllAssetAdministrationShellDescriptorsOptions are the optional
// parameters of [GetAllAssetAdministrationShellDescriptors].
type GetAllAssetAdministrationShellDescriptorsOptions = aasregistry.GetAllAssetAdministrationShellDescriptorsOptions

// GetAllAssetAdministrationShellDescriptors lists a page of the descriptors
// of the Asset Administration Shells in the registry.
//
// The filters are combined with "and". Follow the pages with [client.All].
//
// Implements GetAllAssetAdministrationShellDescriptors: GET /shell-descriptors
func GetAllAssetAdministrationShellDescriptors(
	ctx context.Context,
	server client.Server,
	options *GetAllAssetAdministrationShellDescriptorsOptions,
) (types.IGetAssetAdministrationShellDescriptorsResult, error) {
	c := check.Begin(ctx, server, "aasregistry.GetAllAssetAdministrationShellDescriptors")
	o := check.Options(options)
	c.Require(o.AssetType == nil || check.AreIdentifiers([]string{*o.AssetType}),
		"the asset type must be a valid identifier")
	for _, assetID := range o.AssetIDs {
		c.Valid("options.AssetIDs", assetID)
	}
	c.Limit(o.Limit)
	check.Freeze(c, "options.AssetIDs", o.AssetIDs...)
	return check.Do(c, func(s client.Server) (types.IGetAssetAdministrationShellDescriptorsResult, error) {
		return aasregistry.GetAllAssetAdministrationShellDescriptors(ctx, s, options)
	}, func(x *check.Exchange, got types.IGetAssetAdministrationShellDescriptorsResult) {
		c.GotPage(x, o.Limit, len(got.Result()), got)
		for _, descriptor := range got.Result() {
			c.Ensure(o.AssetKind == nil || (descriptor.AssetKind() != nil && *descriptor.AssetKind() == *o.AssetKind),
				"the server returned a descriptor of another asset kind than the requested one")
			c.Ensure(o.AssetType == nil || (descriptor.AssetType() != nil && *descriptor.AssetType() == *o.AssetType),
				"the server returned a descriptor of another asset type than the requested one")
		}
	})
}

// PostAssetAdministrationShellDescriptor registers an Asset Administration
// Shell with a new descriptor, and gives it as stored by the server.
//
// Implements PostAssetAdministrationShellDescriptor: POST /shell-descriptors
func PostAssetAdministrationShellDescriptor(
	ctx context.Context,
	server client.Server,
	assetAdministrationShellDescriptor types.IAssetAdministrationShellDescriptor,
) (types.IAssetAdministrationShellDescriptor, error) {
	c := check.Begin(ctx, server, "aasregistry.PostAssetAdministrationShellDescriptor")
	c.Valid("assetAdministrationShellDescriptor", assetAdministrationShellDescriptor)
	check.Freeze(c, "assetAdministrationShellDescriptor", assetAdministrationShellDescriptor)
	return check.Do(c, func(s client.Server) (types.IAssetAdministrationShellDescriptor, error) {
		return aasregistry.PostAssetAdministrationShellDescriptor(ctx, s, assetAdministrationShellDescriptor)
	}, func(x *check.Exchange, got types.IAssetAdministrationShellDescriptor) {
		c.JSON(x)
		c.Verifies("descriptor", got)
		c.Same("descriptor", assetAdministrationShellDescriptor, got)
	})
}

// GetAssetAdministrationShellDescriptorByID gets the descriptor of the Asset
// Administration Shell with the given identifier.
//
// Implements GetAssetAdministrationShellDescriptorById: GET /shell-descriptors/{aasIdentifier}
func GetAssetAdministrationShellDescriptorByID(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
) (types.IAssetAdministrationShellDescriptor, error) {
	c := check.Begin(ctx, server, "aasregistry.GetAssetAdministrationShellDescriptorByID")
	c.Identifier("aasIdentifier", aasIdentifier)
	return check.Do(c, func(s client.Server) (types.IAssetAdministrationShellDescriptor, error) {
		return aasregistry.GetAssetAdministrationShellDescriptorByID(ctx, s, aasIdentifier)
	}, func(x *check.Exchange, got types.IAssetAdministrationShellDescriptor) {
		c.JSON(x)
		c.Verifies("descriptor", got)
		c.ID("descriptor", got.ID(), aasIdentifier)
	})
}

// PutAssetAdministrationShellDescriptorByID creates or replaces the
// descriptor of the Asset Administration Shell with the given identifier.
//
// The server responds with the descriptor if it created it, but the function
// does not parse it, since it is the one which was sent.
//
// Implements PutAssetAdministrationShellDescriptorById: PUT /shell-descriptors/{aasIdentifier}
func PutAssetAdministrationShellDescriptorByID(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	assetAdministrationShellDescriptor types.IAssetAdministrationShellDescriptor,
) error {
	c := check.Begin(ctx, server, "aasregistry.PutAssetAdministrationShellDescriptorByID")
	c.Identifier("aasIdentifier", aasIdentifier)
	c.Valid("assetAdministrationShellDescriptor", assetAdministrationShellDescriptor)
	c.IdentifierOf("assetAdministrationShellDescriptor", assetAdministrationShellDescriptor, aasIdentifier)
	check.Freeze(c, "assetAdministrationShellDescriptor", assetAdministrationShellDescriptor)
	return check.DoNone(c, func(s client.Server) error {
		return aasregistry.PutAssetAdministrationShellDescriptorByID(ctx, s, aasIdentifier, assetAdministrationShellDescriptor)
	}, func(x *check.Exchange) {
		check.BodySameOn201(c, x, "descriptor", jsonization.AssetAdministrationShellDescriptorFromJsonable, assetAdministrationShellDescriptor)
	})
}

// DeleteAssetAdministrationShellDescriptorByID de-registers the Asset
// Administration Shell with the given identifier by deleting its descriptor.
//
// Implements DeleteAssetAdministrationShellDescriptorById: DELETE /shell-descriptors/{aasIdentifier}
func DeleteAssetAdministrationShellDescriptorByID(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
) error {
	c := check.Begin(ctx, server, "aasregistry.DeleteAssetAdministrationShellDescriptorByID")
	c.Identifier("aasIdentifier", aasIdentifier)
	return check.DoNone(c, func(s client.Server) error {
		return aasregistry.DeleteAssetAdministrationShellDescriptorByID(ctx, s, aasIdentifier)
	}, nil)
}
