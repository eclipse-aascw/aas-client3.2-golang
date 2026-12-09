// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

// Package interrupted drops the connection in the middle of a request, and
// checks that nothing is stored in part.
//
// Part 2 states that the server is always consistent after each operation.
// A request whose connection drops in the middle of the body is not
// complete, so the server must keep the resource exactly as it was. Only if
// the whole body arrived, and merely the response got lost, may the server
// store the new resource, and then it must store it completely. A mix of the
// old and the new resource, or a truncated attachment, is never conformant.
// This checks the atomicity under a failure of the client, which no test of
// complete requests reaches.
//
// Each function builds the same request as the client, sends the part of
// its body given by fraction over a connection of its own, and drops it.
// The connection bypasses the *http.Client of the server, so pass the
// headers which its transport would add, such as Authorization, in
// [Options]. Afterwards, the function reads the resource with the client,
// and checks that it is either the old or the new one; a failed check is
// a [*github.com/eclipse-aascw/aas-client3.2-golang/testingclient.ViolationError].
//
// The functions cover the operations with large bodies: the identifiables,
// the submodel elements, and the uploads of the attachments and the
// packages. As the rest of the sequential testing client, they hold only if
// nobody else changes the resource meanwhile.
package interrupted

import (
	"bytes"
	"context"
	"fmt"
	"math"
	"net/http"
	"time"

	"github.com/eclipse-aascw/aas-client3.2-golang/aasrepository"
	"github.com/eclipse-aascw/aas-client3.2-golang/aasxfileserver"
	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/conceptdescriptionrepository"
	"github.com/eclipse-aascw/aas-client3.2-golang/submodelrepository"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/interruption"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/snapshot"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/sequential/internal/effect"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// Options are the optional parameters of the interrupted requests.
type Options struct {
	// Header holds the headers which the transport of the server would add,
	// such as Authorization.
	Header http.Header

	// Settle is how long to wait after the connection is dropped, so that
	// the server notices it before the resource is read again; nil means
	// half a second.
	Settle *time.Duration
}

// message explains the violation of all the functions.
const message = "After the connection dropped in the middle of the request, the server stores " +
	"either the old or the complete new resource, never a part of the new one: before %s, after %s"

// oldOrNew checks that after is before, or completely next.
func oldOrNew[T any](before snapshot.State[T], after snapshot.State[T], next T) bool {
	return snapshot.SameState(before, after) || (after.Exists && snapshot.Key(after.Value) == snapshot.Key(next))
}

// interrupt reads the resource with fetch, sends the request of send cut at
// the fraction, reads the resource again, and checks it with expected.
func interrupt[T any](
	ctx context.Context,
	server client.Server,
	operation string,
	fraction float64,
	options *Options,
	fetch func() (T, error),
	send func(server client.Server) error,
	next func(before snapshot.State[T]) T,
) error {
	if math.IsNaN(fraction) || fraction < 0 || fraction > 1 {
		return &testingclient.ViolationError{
			Operation:  operation,
			Violations: []string{fmt.Sprintf("precondition: the fraction of the body is in [0, 1], but got %v", fraction)},
		}
	}
	if options == nil {
		options = &Options{}
	}
	settle := 500 * time.Millisecond
	if options.Settle != nil {
		settle = *options.Settle
	}

	c := effect.Begin(operation)
	before := effect.Read(c, fetch)
	if err := c.Result(); err != nil {
		return err
	}

	request, body, err := interruption.Capture(server, send)
	if err != nil {
		return err
	}
	if err := interruption.SendCut(ctx, request, body, fraction, options.Header, settle); err != nil {
		return err
	}

	after := effect.Read(c, fetch)
	c.Ensure(oldOrNew(before, after, next(before)), message, snapshot.Describe(before), snapshot.Describe(after))
	return c.Result()
}

func storedSubmodel(ctx context.Context, server client.Server, submodelIdentifier string) func() (types.ISubmodel, error) {
	return func() (types.ISubmodel, error) {
		return submodelrepository.GetSubmodelByID(ctx, server, submodelIdentifier,
			&submodelrepository.GetSubmodelByIDOptions{Extent: new(types.ExtentWithBlobValue)})
	}
}

// PostSubmodel drops the connection while posting the submodel to the
// Submodel Repository, and checks what is stored.
func PostSubmodel(
	ctx context.Context, server client.Server, submodel types.ISubmodel, fraction float64, options *Options,
) error {
	return interrupt(ctx, server, "interrupted.PostSubmodel", fraction, options,
		storedSubmodel(ctx, server, effect.ID(submodel)),
		func(s client.Server) error {
			_, err := submodelrepository.PostSubmodel(ctx, s, submodel)
			return err
		},
		func(snapshot.State[types.ISubmodel]) types.ISubmodel { return submodel })
}

// PutSubmodelByID drops the connection while putting the submodel to the
// Submodel Repository, and checks what is stored.
func PutSubmodelByID(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	submodel types.ISubmodel,
	fraction float64,
	options *Options,
) error {
	return interrupt(ctx, server, "interrupted.PutSubmodelByID", fraction, options,
		storedSubmodel(ctx, server, submodelIdentifier),
		func(s client.Server) error {
			return submodelrepository.PutSubmodelByID(ctx, s, submodelIdentifier, submodel)
		},
		func(snapshot.State[types.ISubmodel]) types.ISubmodel { return submodel })
}

// PutSubmodelElementByPath drops the connection while putting the element
// in the Submodel Repository, and checks the submodel.
func PutSubmodelElementByPath(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	idShortPath string,
	submodelElement types.ISubmodelElement,
	fraction float64,
	options *Options,
) error {
	return interrupt(ctx, server, "interrupted.PutSubmodelElementByPath", fraction, options,
		storedSubmodel(ctx, server, submodelIdentifier),
		func(s client.Server) error {
			return submodelrepository.PutSubmodelElementByPath(ctx, s, submodelIdentifier, idShortPath, submodelElement)
		},
		func(before snapshot.State[types.ISubmodel]) types.ISubmodel {
			return snapshot.WithElement(before.Value, idShortPath, submodelElement)
		})
}

// PutFileByPath drops the connection while uploading the attachment of the
// file element in the Submodel Repository, and checks what is stored. The
// content is given as bytes, so that it can be compared afterwards.
func PutFileByPath(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	idShortPath string,
	content []byte,
	fileOptions *submodelrepository.PutFileByPathOptions,
	fraction float64,
	options *Options,
) error {
	return interrupt(ctx, server, "interrupted.PutFileByPath", fraction, options,
		func() ([]byte, error) {
			return snapshot.Downloaded(submodelrepository.GetFileByPath(ctx, server, submodelIdentifier, idShortPath))
		},
		func(s client.Server) error {
			return submodelrepository.PutFileByPath(
				ctx, s, submodelIdentifier, idShortPath, bytes.NewReader(content), fileOptions)
		},
		func(snapshot.State[[]byte]) []byte { return content })
}

// PutAssetAdministrationShellByID drops the connection while putting the
// shell to the AAS Repository, and checks what is stored.
func PutAssetAdministrationShellByID(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	assetAdministrationShell types.IAssetAdministrationShell,
	fraction float64,
	options *Options,
) error {
	return interrupt(ctx, server, "interrupted.PutAssetAdministrationShellByID", fraction, options,
		func() (types.IAssetAdministrationShell, error) {
			return aasrepository.GetAssetAdministrationShellByID(ctx, server, aasIdentifier)
		},
		func(s client.Server) error {
			return aasrepository.PutAssetAdministrationShellByID(ctx, s, aasIdentifier, assetAdministrationShell)
		},
		func(snapshot.State[types.IAssetAdministrationShell]) types.IAssetAdministrationShell {
			return assetAdministrationShell
		})
}

// PutThumbnail drops the connection while uploading the thumbnail of the
// shell in the AAS Repository, and checks what is stored.
func PutThumbnail(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	content []byte,
	fileOptions *aasrepository.PutThumbnailOptions,
	fraction float64,
	options *Options,
) error {
	return interrupt(ctx, server, "interrupted.PutThumbnail", fraction, options,
		func() ([]byte, error) {
			return snapshot.Downloaded(aasrepository.GetThumbnail(ctx, server, aasIdentifier))
		},
		func(s client.Server) error {
			return aasrepository.PutThumbnail(ctx, s, aasIdentifier, bytes.NewReader(content), fileOptions)
		},
		func(snapshot.State[[]byte]) []byte { return content })
}

// PutConceptDescriptionByID drops the connection while putting the concept
// description to the Concept Description Repository, and checks what is
// stored.
func PutConceptDescriptionByID(
	ctx context.Context,
	server client.Server,
	cdIdentifier string,
	conceptDescription types.IConceptDescription,
	fraction float64,
	options *Options,
) error {
	return interrupt(ctx, server, "interrupted.PutConceptDescriptionByID", fraction, options,
		func() (types.IConceptDescription, error) {
			return conceptdescriptionrepository.GetConceptDescriptionByID(ctx, server, cdIdentifier)
		},
		func(s client.Server) error {
			return conceptdescriptionrepository.PutConceptDescriptionByID(ctx, s, cdIdentifier, conceptDescription)
		},
		func(snapshot.State[types.IConceptDescription]) types.IConceptDescription { return conceptDescription })
}

// PutAASXByPackageID drops the connection while uploading the package to the
// AASX File Server, and checks what is stored.
func PutAASXByPackageID(
	ctx context.Context,
	server client.Server,
	packageID string,
	content []byte,
	packageOptions *aasxfileserver.PutAASXByPackageIDOptions,
	fraction float64,
	options *Options,
) error {
	return interrupt(ctx, server, "interrupted.PutAASXByPackageID", fraction, options,
		func() ([]byte, error) {
			return snapshot.Downloaded(aasxfileserver.GetAASXByPackageID(ctx, server, packageID))
		},
		func(s client.Server) error {
			return aasxfileserver.PutAASXByPackageID(ctx, s, packageID, bytes.NewReader(content), packageOptions)
		},
		func(snapshot.State[[]byte]) []byte { return content })
}
