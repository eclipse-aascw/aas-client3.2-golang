// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package serialization

import (
	"context"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/serialization"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/check"
)

// GenerateSerializationByIDsOptions are the optional parameters of
// [GenerateSerializationByIDs].
type GenerateSerializationByIDsOptions = serialization.GenerateSerializationByIDsOptions

// GenerateSerializationByIDs downloads the serialization of the given shells
// and submodels as an environment.
//
// The serialization can be large, so it is always streamed as a download,
// whatever its format; the users must close it. On an error status, the
// client reads at most 1 MiB of the body and gives a [*client.HTTPError]
// instead. Parse a JSON serialization with
// jsonization.EnvironmentFromJsonable of aas-core3.2-golang, as the package
// documentation shows.
//
// The client asks for the format with the header Accept, and always sends it,
// so that the result does not depend on a default of the server. The
// identifiers are encoded in base64url, one query parameter per identifier.
//
// Implements GenerateSerializationByIds: GET /serialization
func GenerateSerializationByIDs(
	ctx context.Context,
	server client.Server,
	options *GenerateSerializationByIDsOptions,
) (*client.Download, error) {
	c := check.Begin(ctx, server, "serialization.GenerateSerializationByIDs")
	o := check.Options(options)
	c.Download()
	c.Identifiers("options.AASIDs", o.AASIDs...)
	c.Identifiers("options.SubmodelIDs", o.SubmodelIDs...)
	return check.Do(c, func(s client.Server) (*client.Download, error) {
		return serialization.GenerateSerializationByIDs(ctx, s, options)
	}, func(x *check.Exchange, got *client.Download) {
		format := serialization.FormatXML
		if o.SerializationFormat != nil {
			format = *o.SerializationFormat
		}
		c.DownloadOf(got.ContentType, string(format))
	})
}
