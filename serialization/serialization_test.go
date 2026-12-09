// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package serialization_test

import (
	"errors"
	"io"
	"net/http"
	"testing"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/golden"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/jsonbody"
	"github.com/eclipse-aascw/aas-client3.2-golang/serialization"
	"github.com/eclipse-aascw/aas-core3.2-golang/jsonization"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// aasID is the identifier of the example shell; it contains characters which
// need encoding.
const aasID = "https://example.com/ids/aas/1?x=ü"

// dir is the directory of the golden files of this package in testdata/.
const dir = "small_apis/"

func TestGenerateSerializationByIDs(t *testing.T) {
	shell := types.NewAssetAdministrationShell(aasID, types.NewAssetInformation(types.AssetKindInstance))
	environment := types.NewEnvironment()
	environment.SetAssetAdministrationShells([]types.IAssetAdministrationShell{shell})

	got := golden.Call(t, dir+"generate_serialization_by_ids", golden.Respond(t, environment, http.StatusOK),
		func(server client.Server) (types.IEnvironment, error) {
			download, err := serialization.GenerateSerializationByIDs(t.Context(), server,
				&serialization.GenerateSerializationByIDsOptions{
					AASIDs:                     []string{aasID},
					SubmodelIDs:                []string{"urn:example:sm:1", "urn:example:sm:2"},
					IncludeConceptDescriptions: new(false),
					SerializationFormat:        new(serialization.FormatJSON),
				})
			if err != nil {
				return nil, err
			}
			defer download.Close()

			body, err := io.ReadAll(download)
			if err != nil {
				return nil, err
			}
			jsonable, err := jsonbody.Unmarshal(body)
			if err != nil {
				return nil, err
			}
			return jsonization.EnvironmentFromJsonable(jsonable)
		})
	golden.AssertSameInstance(t, environment, got)
}

func TestXMLByDefault(t *testing.T) {
	got := golden.Call(t, dir+"generate_serialization_by_ids_by_default",
		golden.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": {"application/xml"}},
			Body:       []byte("<x/>"),
		},
		func(server client.Server) ([]byte, error) {
			download, err := serialization.GenerateSerializationByIDs(t.Context(), server, nil)
			if err != nil {
				return nil, err
			}
			defer download.Close()
			return io.ReadAll(download)
		})
	if string(got) != "<x/>" {
		t.Fatalf("unexpected content: %q", got)
	}
}

func TestUnknownFormatIsRefused(t *testing.T) {
	server, transport := golden.NewServer()
	_, err := serialization.GenerateSerializationByIDs(t.Context(), server,
		&serialization.GenerateSerializationByIDsOptions{
			SerializationFormat: new(serialization.Format("text/html")),
		})
	if !errors.Is(err, client.ErrInvalidArgument) {
		t.Fatalf("expected ErrInvalidArgument, but got %v", err)
	}
	if len(transport.Exchanges()) != 0 {
		t.Fatalf("expected no request")
	}
}

func TestErrorStatus(t *testing.T) {
	server, _ := golden.NewServer(golden.JSON(http.StatusBadRequest, []byte(`{"messages": []}`)))
	download, err := serialization.GenerateSerializationByIDs(t.Context(), server, nil)
	if !errors.Is(err, client.ErrBadRequest) {
		t.Fatalf("expected ErrBadRequest, but got %v", err)
	}
	if download != nil {
		t.Fatalf("expected no download on an error")
	}
}
