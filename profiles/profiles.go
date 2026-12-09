// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

// Package profiles lists the service specification profiles of Part 2 with
// the functions which they cover.
//
// A profile is a subset of the operations of a service specification, such
// as the read profile of the Submodel Repository. A server announces its
// profiles only at runtime through the Description API, so the profiles are
// given here as data: their identifiers as constants, and the functions which
// they cover by their qualified names, such as
// "submodelrepository.GetSubmodelByID", since Go functions can not be
// compared. For example, check what a server supports with:
//
//	announced, err := description.GetSelfDescriptionProfiles(ctx, server)
//	if err != nil {
//		return err
//	}
//	if profiles.FunctionsOf(announced)["submodelrepository.PutSubmodelByID"] {
//		…
//	}
//
// Each profile is defined by a normative OpenAPI of Part 2, and lists the
// operations of the version of Part 2 which this client implements; besides
// the operations of the service itself, every profile includes
// GetDescription, and some include GenerateSerializationByIds. A profile
// covers all the functions which implement its operations, including the
// variants such as description.GetSelfDescriptionProfiles and the functions
// Query…IDs.
//
// Part 2 also lets a profile restrict the serialization modifiers, which
// this package does not capture: it covers only which operations a server
// supports.
package profiles

// FunctionsOf gives the qualified names of all the functions which the
// profiles with the given identifiers cover, as a set.
//
// The identifiers of unknown profiles are ignored, since the OpenAPI of
// Part 2 lets a server list proprietary profiles, and asks the clients to
// ignore the unknown ones. This includes the profiles of the earlier
// versions of Part 2: their operations need not match those of the version
// which this client implements, so we do not assume that they are supported.
func FunctionsOf(profiles []string) map[string]bool {
	result := map[string]bool{}
	for _, profile := range profiles {
		for _, name := range functions[profile] {
			result[name] = true
		}
	}
	return result
}
