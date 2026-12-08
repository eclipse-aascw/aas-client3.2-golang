// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package client_test

import (
	"io"
	"mime"
	"net/http"
	"strings"
	"testing"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
)

func download(header http.Header) *client.Download {
	return client.NewDownload(&http.Response{
		Header:        header,
		ContentLength: -1,
		Body:          io.NopCloser(strings.NewReader("")),
	})
}

// FuzzDownloadFileName checks that the file name of a download never panics
// on the headers of a server, that a file name which a Content-Disposition
// carries (as filename or as filename* of RFC 6266) is read back unchanged,
// and that X-FileName is the fallback.
func FuzzDownloadFileName(f *testing.F) {
	for _, seed := range []string{
		"", "attachment", "attachment; filename=manual.pdf", `attachment; filename="my file.pdf"`,
		"attachment; filename*=UTF-8''r%C3%A9sum%C3%A9.pdf",
		`attachment; filename="fallback.pdf"; filename*=UTF-8''r%C3%A9sum%C3%A9.pdf`,
		"attachment; filename=", "attachment; filename*0=a; filename*1=b",
	} {
		f.Add(seed, "package.aasx", "résumé.pdf")
	}

	f.Fuzz(func(t *testing.T, contentDisposition string, xFileName string, fileName string) {
		got := download(http.Header{"Content-Disposition": {contentDisposition}, "X-Filename": {xFileName}}).FileName
		if got == "" && xFileName != "" {
			t.Fatalf("%q: expected the fallback %q", contentDisposition, xFileName)
		}

		header := mime.FormatMediaType("attachment", map[string]string{"filename": fileName})
		if header == "" || fileName == "" {
			return
		}
		if got := download(http.Header{"Content-Disposition": {header}}).FileName; got != fileName {
			t.Fatalf("%q: expected the file name %q, but got %q", header, fileName, got)
		}
		if got := download(http.Header{
			"Content-Disposition": {header + `; filename="fallback"`},
		}).FileName; strings.Contains(header, "filename*") && got != fileName {
			t.Fatalf("%q: expected filename* %q to take precedence, but got %q", header, fileName, got)
		}
	})
}
