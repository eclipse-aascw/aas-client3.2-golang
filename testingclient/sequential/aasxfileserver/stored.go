// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package aasxfileserver

import (
	"context"
	"fmt"
	"io"
	"maps"
	"slices"

	api "github.com/eclipse-aascw/aas-client3.2-golang/aasxfileserver"
	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/progress"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/snapshot"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// storedPackage reads the content of the package as stored, with the client,
// so that the read does not count as a call of the testing client.
func storedPackage(ctx context.Context, server client.Server, packageID string) func() ([]byte, error) {
	return func() ([]byte, error) {
		return snapshot.Downloaded(api.GetAASXByPackageID(ctx, server, packageID))
	}
}

// packageIDs lists the identifiers of all the packages on the server.
func packageIDs(ctx context.Context, server client.Server) (map[string]bool, error) {
	result := map[string]bool{}
	for description, err := range client.All(func(cursor *string) (types.IGetPackageDescriptionsResult, error) {
		return api.GetAllAASXPackageIDs(ctx, server, &api.GetAllAASXPackageIDsOptions{Cursor: cursor})
	}) {
		if err != nil {
			return nil, err
		}
		result[description.PackageID()] = true
	}
	return result, nil
}

// newPackageIDs lists the packages which are not in before, sorted.
func newPackageIDs(ctx context.Context, server client.Server, before map[string]bool) ([]string, error) {
	after, err := packageIDs(ctx, server)
	if err != nil {
		return nil, err
	}
	maps.DeleteFunc(after, func(packageID string, _ bool) bool { return before[packageID] })
	return slices.Sorted(maps.Keys(after)), nil
}

// uploaded gives the effect of an asynchronous upload of content.
//
// The result of the upload does not tell the identifier of the new package,
// so the packages are listed before the upload, and the new ones are looked
// for afterwards. The content is hashed before the upload, as the reader may
// be used otherwise once the upload is done.
func uploaded(ctx context.Context, server client.Server, content io.ReadSeeker) (progress.Effect, error) {
	digest, err := snapshot.Digest(content)
	if err != nil {
		return progress.Effect{}, err
	}
	before, err := packageIDs(ctx, server)
	if err != nil {
		return progress.Effect{}, err
	}

	return progress.Effect{
		Succeeded: func() (string, error) {
			added, err := newPackageIDs(ctx, server, before)
			if err != nil || len(added) == 0 {
				return "the server lists no new package", err
			}
			for _, packageID := range added {
				state, err := snapshot.Read(storedPackage(ctx, server, packageID))
				if err != nil {
					return "", err
				}
				if snapshot.HasDigest(state, digest) {
					return "", nil
				}
			}
			return fmt.Sprintf("none of the new packages %q gives back the uploaded content", added), nil
		},
		Failed: func() (string, error) {
			added, err := newPackageIDs(ctx, server, before)
			if err != nil || len(added) == 0 {
				return "", err
			}
			return fmt.Sprintf("the server lists the new packages %q", added), nil
		},
	}, nil
}
