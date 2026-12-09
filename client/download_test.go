// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package client_test

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
)

func TestDownloadFileName(t *testing.T) {
	for contentDisposition, expected := range map[string]string{
		"":                                   "",
		"attachment":                         "",
		"attachment; filename=manual.pdf":    "manual.pdf",
		`attachment; filename="my file.pdf"`: "my file.pdf",
		"attachment; filename*=UTF-8''r%C3%A9sum%C3%A9.pdf":                          "résumé.pdf",
		`attachment; filename="fallback.pdf"; filename*=UTF-8''r%C3%A9sum%C3%A9.pdf`: "résumé.pdf",
		"attachment; filename=": "",
	} {
		download := client.NewDownload(&http.Response{
			Header:        http.Header{"Content-Disposition": {contentDisposition}},
			ContentLength: -1,
			Body:          io.NopCloser(strings.NewReader("")),
		})
		if download.FileName != expected {
			t.Fatalf("%q: expected %q, but got %q", contentDisposition, expected, download.FileName)
		}
	}
}

func TestDownloadFileNameFromXFileName(t *testing.T) {
	// NOTE: Part 2 gives the file name of an AASX package in X-FileName;
	// Content-Disposition takes precedence.
	for _, aCase := range []struct {
		header   http.Header
		expected string
	}{
		{http.Header{"X-Filename": {"package.aasx"}}, "package.aasx"},
		{http.Header{"Content-Disposition": {"attachment"}, "X-Filename": {"package.aasx"}}, "package.aasx"},
		{http.Header{"Content-Disposition": {"attachment; filename=a.aasx"}, "X-Filename": {"b.aasx"}}, "a.aasx"},
	} {
		download := client.NewDownload(&http.Response{
			Header:        aCase.header,
			ContentLength: -1,
			Body:          io.NopCloser(strings.NewReader("")),
		})
		if download.FileName != aCase.expected {
			t.Fatalf("%v: expected %q, but got %q", aCase.header, aCase.expected, download.FileName)
		}
	}
}
