// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package conformance_test

import (
	"strings"
	"testing"

	"github.com/eclipse-aascw/aas-client3.2-golang/internal/conformance"
)

// The following functions break the conventions on purpose, each in one way,
// so that we see that the static check reports it. Their correct
// counterparts are in submodelrepository and aasxfileserver.
const brokenSource = `package submodelrepository

// GetSubmodelByIDOptions are the options.
type GetSubmodelByIDOptions struct {
	Level *types.Level
	Extent *types.Extent
}

// GetSubmodelByID is correct.
//
// Implements GetSubmodelById: GET /submodels/{submodelIdentifier}
func GetSubmodelByID(ctx context.Context, server client.Server, submodelIdentifier string, options *GetSubmodelByIDOptions) (types.ISubmodel, error)

// GetSubmodel has a name which is not derived from the operation ID.
//
// Implements GetSubmodelById: GET /submodels/{submodelIdentifier}
func GetSubmodel(ctx context.Context, server client.Server, submodelIdentifier string, options *GetSubmodelByIDOptions) (types.ISubmodel, error)

// GetSubmodelByIDWithoutImplements states no operation.
func GetSubmodelByIDWithoutImplements(ctx context.Context, server client.Server) error

// GetSubmodelByIDMalformed states the operation in a malformed line.
//
// Implements GetSubmodelById: get /submodels/{submodelIdentifier}
func GetSubmodelByIDMalformed(ctx context.Context, server client.Server) error

// GetSubmodelByIDNotLast states the operation in the middle.
//
// Implements GetSubmodelById-Reference: GET /submodels/{submodelIdentifier}/$reference
//
// And then goes on.
func GetSubmodelByIDReference(ctx context.Context, server client.Server, submodelIdentifier string) (types.IReference, error)

// GetSubmodelByIDMetadata states the wrong path.
//
// Implements GetSubmodelById-Metadata: GET /submodels/{id}/$metadata
func GetSubmodelByIDMetadata(ctx context.Context, server client.Server, submodelIdentifier string) (types.ISubmodelMetadata, error)

// GetSubmodelByIdentifier states an unknown operation.
//
// Implements GetSubmodelByIdentifier: GET /submodels/{submodelIdentifier}
func GetSubmodelByIdentifier(ctx context.Context, server client.Server, submodelIdentifier string) (types.ISubmodel, error)

// DeleteSubmodelByID has the server first.
//
// Implements DeleteSubmodelById: DELETE /submodels/{submodelIdentifier}
func DeleteSubmodelByID(server client.Server, ctx context.Context, submodelIdentifier string) error

// DeleteSubmodelElementByPath has the path parameters in the wrong order.
//
// Implements DeleteSubmodelElementByPath_SubmodelRepo: DELETE /submodels/{submodelIdentifier}/submodel-elements/{idShortPath}
func DeleteSubmodelElementByPath(ctx context.Context, server client.Server, idShortPath string, submodelIdentifier string) error

// GetAllSubmodels has no options.
//
// Implements GetAllSubmodels: GET /submodels
func GetAllSubmodels(ctx context.Context, server client.Server) (types.IGetSubmodelsResult, error)

// GetAllSubmodelsMetadataOptions lack the cursor, and have a depth.
type GetAllSubmodelsMetadataOptions struct {
	SemanticID types.IReference
	IDShort *string
	CreatedFrom *time.Time
	UpdatedFrom *time.Time
	Limit *int
	Depth *int
}

// GetAllSubmodelsMetadata has options which differ from the query.
//
// Implements GetAllSubmodels-Metadata: GET /submodels/$metadata
func GetAllSubmodelsMetadata(ctx context.Context, server client.Server, options *GetAllSubmodelsMetadataOptions) (types.IGetSubmodelsMetadataResult, error)

// GetSubmodelByIDPathOptions have no fields.
type GetSubmodelByIDPathOptions struct{}

// GetSubmodelByIDPath takes options without fields.
//
// Implements GetSubmodelById-Path: GET /submodels/{submodelIdentifier}/$path
func GetSubmodelByIDPath(ctx context.Context, server client.Server, submodelIdentifier string, options *GetSubmodelByIDPathOptions) ([]string, error)

// SharedOptions are named after no function.
type SharedOptions struct {
	Level *types.Level
}

// GetSubmodelByIDValueOnly takes options of another name.
//
// Implements GetSubmodelById-ValueOnly: GET /submodels/{submodelIdentifier}/$value
func GetSubmodelByIDValueOnly(ctx context.Context, server client.Server, submodelIdentifier string, options *SharedOptions) (types.JsonObject, error)

// PutSubmodelByID takes two payloads.
//
// Implements PutSubmodelById: PUT /submodels/{submodelIdentifier}
func PutSubmodelByID(ctx context.Context, server client.Server, submodelIdentifier string, submodel types.ISubmodel, other types.ISubmodel) error

// PatchSubmodelByID gives no error.
//
// Implements PatchSubmodelById: PATCH /submodels/{submodelIdentifier}
func PatchSubmodelByID(ctx context.Context, server client.Server, submodelIdentifier string, submodel types.ISubmodel)

// GetThumbnail belongs to another API.
//
// Implements GetThumbnail_AasRepository: GET /shells/{aasIdentifier}/asset-information/thumbnail
func GetThumbnail(ctx context.Context, server client.Server, aasIdentifier string) (*client.Download, error)

// QuerySubmodelDescriptorIDs is a variant without its function.
//
// Implements QuerySubmodelDescriptors: POST /query/submodel-descriptors
func QuerySubmodelDescriptorIDs(ctx context.Context, server client.Server, aQuery types.IQuery, options *QuerySubmodelDescriptorIDsOptions) (*client.IDsResult, error)

// QuerySubmodelDescriptorIDsOptions are the options.
type QuerySubmodelDescriptorIDsOptions struct {
	Limit *int
	Cursor *string
}

/*
Implements nothing in a block comment.
*/
`

const brokenAASXSource = `package aasxfileserver

// PostAASXPackageOptions lack the identifiers of the shells.
type PostAASXPackageOptions struct {
	FileName *string
	ContentType *string
}

// PostAASXPackage has a multipart field which is no option.
//
// Implements PostAASXPackage: POST /packages
func PostAASXPackage(ctx context.Context, server client.Server, file io.ReadSeeker, options *PostAASXPackageOptions) (string, error)
`

func brokenFindings(t *testing.T) []string {
	t.Helper()
	f := mustLoad(t)
	packages := []*conformance.Package{
		conformance.ParsePackage("broken/submodelrepository", map[string][]byte{"broken.go": []byte(brokenSource)}),
		conformance.ParsePackage("broken/aasxfileserver", map[string][]byte{"broken.go": []byte(brokenAASXSource)}),
	}
	var result []string
	for _, finding := range conformance.CheckStatic(packages, f.operations) {
		result = append(result, finding.String())
	}
	return result
}

func TestStaticReportsTheBrokenFunctions(t *testing.T) {
	findings := brokenFindings(t)
	for _, expected := range []string{
		"submodelrepository.GetSubmodel: expected the name GetSubmodelByID, derived from the operation ID GetSubmodelById",
		"submodelrepository.GetSubmodelByIDWithoutImplements: expected exactly one Implements line in the doc comment of an exported function, but found 0",
		`broken.go:24: malformed Implements line "Implements GetSubmodelById: get /submodels/{submodelIdentifier}"`,
		"submodelrepository.GetSubmodelByIDReference: the Implements line must be the last paragraph of the doc comment",
		"submodelrepository.GetSubmodelByIDMetadata: the doc comment states GET /submodels/{id}/$metadata, but the OpenAPI gives GET /submodels/{submodelIdentifier}/$metadata",
		"submodelrepository.GetSubmodelByIdentifier: the operation GetSubmodelByIdentifier is not in the OpenAPI",
		"submodelrepository.DeleteSubmodelByID: expected the parameters to start with a context.Context and a client.Server",
		"submodelrepository.DeleteSubmodelElementByPath: expected the path parameters [submodelIdentifier string, idShortPath string] after the server, but got [idShortPath string, submodelIdentifier string]",
		"submodelrepository.GetAllSubmodels: expected options with the fields [SemanticID IDShort CreatedFrom UpdatedFrom Limit Cursor Level Extent]",
		"submodelrepository.GetAllSubmodelsMetadata: the options lack the fields [Cursor]",
		"submodelrepository.GetAllSubmodelsMetadata: the options have the fields [Depth], which are no query parameters",
		"submodelrepository.GetSubmodelByIDPath: the options have no fields; a function without query parameters takes no options",
		"submodelrepository.GetSubmodelByIDValueOnly: expected the options type GetSubmodelByIDValueOnlyOptions, but got SharedOptions",
		"submodelrepository.PutSubmodelByID: expected at most one payload after the path parameters, but got [submodel types.ISubmodel, other types.ISubmodel]",
		"submodelrepository.PatchSubmodelByID: expected the results (T, error) or error, but got ()",
		"submodelrepository.GetThumbnail: the operation belongs to the Asset Administration Shell Repository API, which the package aasrepository implements, not submodelrepository",
		"submodelrepository.QuerySubmodelDescriptorIDs: expected the name QuerySubmodelDescriptors",
		"QuerySubmodelDescriptors: only variants implement the operation; expected a function QuerySubmodelDescriptors",
		`malformed Implements line "Implements nothing in a block comment."`,
		"aasxfileserver.PostAASXPackage: the options lack the fields [AASIDs]",
	} {
		found := false
		for _, finding := range findings {
			if strings.Contains(finding, expected) {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("expected a finding with %q, but got:\n%s", expected, strings.Join(findings, "\n"))
		}
	}

	for _, finding := range findings {
		if strings.Contains(finding, "submodelrepository.GetSubmodelByID:") {
			t.Errorf("expected no finding for the correct function, but got %s", finding)
		}
	}
}
