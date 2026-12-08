// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

// Package client is the core of the client: the server which the requests go
// to, the errors, the pagination, the downloads and the pages of identifiers.
//
// The operations of the API live in the packages named after their APIs, such
// as submodelrepository; they all take a [Server].
package client

import "net/http"

// Server is where the requests of an API go.
//
// It is a small value, passed by value, and safe to share between goroutines
// as far as its HTTPClient is.
type Server struct {
	// HTTPClient sends the requests. If nil, http.DefaultClient is used.
	//
	// The authentication, the proxies, the TLS settings and the timeouts are
	// all configured here.
	//
	// The *http.Client follows the redirects of the server, also to other
	// hosts, such as the external file of a File element. A transport which
	// adds a token must add it only for the origin of BaseURL, or it sends
	// the token to those hosts. The *http.Client of
	// clientcredentials.Config.Client of golang.org/x/oauth2 adds it to every
	// request, so do not use it on its own; docs/design.md shows a transport
	// which adds the token only for the origin.
	HTTPClient *http.Client

	// BaseURL is the URL which the paths of the operations are appended to,
	// such as "https://example.com/api/v3.2".
	BaseURL string
}
