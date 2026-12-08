// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

// Package aasxfileserver implements the operations of the AASX File Server
// API of Part 2, together with the AASX Async File Server API and its Status
// and Result APIs.
//
// Every exported function implements exactly one operation, which the last
// line of its doc comment states, and is named after its operation ID. The
// packages are uploaded from an io.ReadSeeker and downloaded as a
// [*client.Download], both streamed, so that a large package is never held
// in memory.
//
// For example:
//
//	server := client.Server{BaseURL: "https://example.com/api/v3.2"}
//
//	aasx, err := os.Open("example.aasx")
//	if err != nil {
//		return err
//	}
//	defer aasx.Close()
//
//	description, err := aasxfileserver.PostAASXPackage(
//		ctx, server, aasx,
//		&aasxfileserver.PostAASXPackageOptions{
//			AASIDs:   []string{"urn:example:aas:1"},
//			FileName: new("example.aasx"),
//		},
//	)
//	if err != nil {
//		return err
//	}
//	fmt.Println(description.PackageID())
package aasxfileserver

import (
	"context"
	"io"
	"net/http"

	"github.com/eclipse-aascw/aas-client3.2-golang/internal/exchange"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/multipart"
)

// ContentType is the content type of an AASX package, as the OpenAPI gives
// it for the uploads and the downloads of the packages.
const ContentType = "application/asset-administration-shell-package"

// packagePath gives the path of the package with the ID.
func packagePath(packageID string) (string, error) {
	segment, err := exchange.IDSegment("package ID", packageID)
	if err != nil {
		return "", err
	}
	return "/packages/" + segment, nil
}

// newUploadRequest builds the request which uploads a package in the
// multipart body, with the identifiers of the shells as the parts aasIds,
// one part per identifier, before the file.
func newUploadRequest(
	ctx context.Context,
	method string,
	url string,
	content io.ReadSeeker,
	aasIDs []string,
	fileName *string,
) (*http.Request, error) {
	fields := make([]multipart.Field, 0, len(aasIDs))
	for _, aasID := range aasIDs {
		fields = append(fields, multipart.Field{Name: "aasIds", Value: aasID})
	}

	return multipart.NewRequest(
		ctx, method, url,
		multipart.File{Content: content, FileName: fileName, ContentType: new(ContentType)},
		fields...,
	)
}
