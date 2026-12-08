// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package livetests

// The AAS Registry API against a live server, as test_aas_registry.py of
// aas-client3.2-python.

import (
	"context"
	"errors"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/eclipse-aascw/aas-client3.2-golang/aasregistry"
	"github.com/eclipse-aascw/aas-client3.2-golang/asyncbulk"
	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	aascommon "github.com/eclipse-aascw/aas-core3.2-golang/common"
	"github.com/eclipse-aascw/aas-core3.2-golang/jsonization"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

func aasRegUniqueIDShort() string {
	// NOTE (mristin):
	// An ID-short must start with a letter, and contain only letters, digits and
	// underscores.
	return "desc_" + strings.ReplaceAll(newUUID(), "-", "")
}

func aasRegEndpoint(interfacE, href string) types.IEndpoint {
	protocolInformation := types.NewProtocolInformation(href)
	protocolInformation.SetEndpointProtocol(new("HTTP"))
	return types.NewEndpoint(protocolInformation, interfacE)
}

// aasRegShellDescriptorOptions are the optional properties of
// aasRegShellDescriptor.
type aasRegShellDescriptorOptions struct {
	idShort          *string
	assetKind        *types.AssetKind // AssetKindInstance if nil
	assetType        *string
	specificAssetIDs []types.ISpecificAssetID
	createdAt        *string
}

func aasRegShellDescriptor(
	aasIdentifier string, options aasRegShellDescriptorOptions,
) *types.AssetAdministrationShellDescriptor {
	descriptor := types.NewAssetAdministrationShellDescriptor(aasIdentifier)
	descriptor.SetIDShort(options.idShort)
	assetKind := types.AssetKindInstance
	if options.assetKind != nil {
		assetKind = *options.assetKind
	}
	descriptor.SetAssetKind(&assetKind)
	descriptor.SetAssetType(options.assetType)
	descriptor.SetGlobalAssetID(new("urn:example:asset:" + newUUID()))
	descriptor.SetSpecificAssetIDs(options.specificAssetIDs)
	if options.createdAt != nil {
		administration := types.NewAdministrativeInformation()
		administration.SetCreatedAt(options.createdAt)
		administration.SetUpdatedAt(options.createdAt)
		descriptor.SetAdministration(administration)
	}
	descriptor.SetEndpoints([]types.IEndpoint{aasRegEndpoint(
		"AAS-3.2", "http://localhost:5004/shells/"+encodeBase64URL(aasIdentifier),
	)})
	return descriptor
}

// aasRegJsonable gives the JSON-able of that, failing the test if it can not
// be serialized.
func aasRegJsonable(t testing.TB, that types.IClass) map[string]any {
	t.Helper()
	jsonable, err := jsonization.ToJsonable(that)
	if err != nil {
		t.Fatalf("Serializing %v: %v", that, err)
	}
	return jsonable
}

// aasRegAssertSame fails the test if got does not serialize to the same JSON
// as expected.
func aasRegAssertSame(t testing.TB, expected, got types.IClass) {
	t.Helper()
	if expectedJsonable, gotJsonable := aasRegJsonable(t, expected), aasRegJsonable(t, got); !reflect.DeepEqual(expectedJsonable, gotJsonable) {
		t.Fatalf("Expected %v, got %v", expectedJsonable, gotJsonable)
	}
}

// aasRegAssertResult fails the test unless err is an *client.HTTPError with a
// Result in the body.
func aasRegAssertResult(t testing.TB, err error) {
	t.Helper()
	var httpError *client.HTTPError
	if !errors.As(err, &httpError) {
		t.Fatalf("Expected an HTTP error, got %v", err)
	}
	if httpError.Result == nil {
		t.Fatalf("Expected a Result in the body, but got: %q", httpError.Body)
	}
}

// aasRegCase is the AAS Registry under test.
type aasRegCase struct {
	t      *testing.T
	ctx    context.Context
	server client.Server
}

func aasRegSetUp(t *testing.T) *aasRegCase {
	t.Helper()
	return &aasRegCase{t: t, ctx: t.Context(), server: serverFromEnvironment(t, aasRegistryURLVariable)}
}

// deleteAfter de-registers the descriptor after the test, if it still exists.
func (c *aasRegCase) deleteAfter(aasIdentifier string) {
	c.t.Cleanup(func() {
		// The context of the test is canceled before the cleanups run.
		err := aasregistry.DeleteAssetAdministrationShellDescriptorByID(
			context.Background(), c.server, aasIdentifier,
		)
		if err != nil && !errors.Is(err, client.ErrNotFound) {
			c.t.Errorf("De-registering %s: %v", aasIdentifier, err)
		}
	})
}

// post registers descriptor, and de-registers it after the test.
func (c *aasRegCase) post(descriptor types.IAssetAdministrationShellDescriptor) {
	c.t.Helper()
	if _, err := aasregistry.PostAssetAdministrationShellDescriptor(c.ctx, c.server, descriptor); err != nil {
		c.t.Fatal(err)
	}
	c.deleteAfter(descriptor.ID())
}

func (c *aasRegCase) get(aasIdentifier string) types.IAssetAdministrationShellDescriptor {
	c.t.Helper()
	got, err := aasregistry.GetAssetAdministrationShellDescriptorByID(c.ctx, c.server, aasIdentifier)
	if err != nil {
		c.t.Fatal(err)
	}
	return got
}

func (c *aasRegCase) exists(aasIdentifier string) bool {
	c.t.Helper()
	_, err := aasregistry.GetAssetAdministrationShellDescriptorByID(c.ctx, c.server, aasIdentifier)
	if errors.Is(err, client.ErrNotFound) {
		return false
	}
	if err != nil {
		c.t.Fatal(err)
	}
	return true
}

// aasRegIDs collects the identifiers of the descriptors, failing on an error.
func aasRegIDs[T interface{ ID() string }](t testing.TB, items func(func(T, error) bool)) []string {
	t.Helper()
	result := []string{}
	for item, err := range items {
		if err != nil {
			t.Fatal(err)
		}
		result = append(result, item.ID())
	}
	return result
}

func aasRegPageIDs[T interface{ ID() string }](items []T) []string {
	result := []string{}
	for _, item := range items {
		result = append(result, item.ID())
	}
	return result
}

func TestAasRegistryShellDescriptors_Post(t *testing.T) {
	c := aasRegSetUp(t)
	aasIdentifier := uniqueIdentifier("aas")
	c.deleteAfter(aasIdentifier)
	descriptor := aasRegShellDescriptor(aasIdentifier, aasRegShellDescriptorOptions{idShort: new(aasRegUniqueIDShort())})

	created, err := aasregistry.PostAssetAdministrationShellDescriptor(c.ctx, c.server, descriptor)
	if err != nil {
		t.Fatal(err)
	}
	aasRegAssertSame(t, descriptor, created)
}

func TestAasRegistryShellDescriptors_PutCreates(t *testing.T) {
	c := aasRegSetUp(t)
	aasIdentifier := uniqueIdentifier("aas")
	c.deleteAfter(aasIdentifier)

	server, recorder := recordStatuses(c.server)
	err := aasregistry.PutAssetAdministrationShellDescriptorByID(
		c.ctx, server, aasIdentifier, aasRegShellDescriptor(aasIdentifier, aasRegShellDescriptorOptions{}),
	)
	if err != nil {
		t.Fatal(err)
	}
	if recorder.lastStatus() != http.StatusCreated {
		t.Fatalf("Expected 201, got %d", recorder.lastStatus())
	}
}

func TestAasRegistryShellDescriptors_RoundTrip(t *testing.T) {
	c := aasRegSetUp(t)
	aasIdentifier := uniqueIdentifier("aas")
	descriptor := aasRegShellDescriptor(aasIdentifier, aasRegShellDescriptorOptions{
		idShort:          new(aasRegUniqueIDShort()),
		assetType:        new("urn:example:type:1"),
		specificAssetIDs: []types.ISpecificAssetID{types.NewSpecificAssetID("serialNumber", "1234")},
	})
	descriptor.SetSubmodelDescriptors([]types.ISubmodelDescriptor{
		submodelDescriptor(uniqueIdentifier("sm"), nil),
	})

	c.post(descriptor)

	aasRegAssertSame(t, descriptor, c.get(aasIdentifier))
}

func TestAasRegistryShellDescriptors_PutReplaces(t *testing.T) {
	c := aasRegSetUp(t)
	aasIdentifier := uniqueIdentifier("aas")
	c.post(aasRegShellDescriptor(aasIdentifier, aasRegShellDescriptorOptions{}))

	replacement := aasRegShellDescriptor(aasIdentifier, aasRegShellDescriptorOptions{idShort: new(aasRegUniqueIDShort())})
	server, recorder := recordStatuses(c.server)
	if err := aasregistry.PutAssetAdministrationShellDescriptorByID(c.ctx, server, aasIdentifier, replacement); err != nil {
		t.Fatal(err)
	}
	if recorder.lastStatus() != http.StatusNoContent {
		t.Fatalf("Expected 204, got %d", recorder.lastStatus())
	}

	aasRegAssertSame(t, replacement, c.get(aasIdentifier))
}

func TestAasRegistryShellDescriptors_PostExistingConflicts(t *testing.T) {
	c := aasRegSetUp(t)
	aasIdentifier := uniqueIdentifier("aas")
	c.post(aasRegShellDescriptor(aasIdentifier, aasRegShellDescriptorOptions{}))

	_, err := aasregistry.PostAssetAdministrationShellDescriptor(
		c.ctx, c.server, aasRegShellDescriptor(aasIdentifier, aasRegShellDescriptorOptions{}),
	)
	if !errors.Is(err, client.ErrConflict) {
		t.Fatalf("Expected a conflict, got %v", err)
	}
}

func TestAasRegistryShellDescriptors_Delete(t *testing.T) {
	c := aasRegSetUp(t)
	aasIdentifier := uniqueIdentifier("aas")
	c.post(aasRegShellDescriptor(aasIdentifier, aasRegShellDescriptorOptions{}))

	if err := aasregistry.DeleteAssetAdministrationShellDescriptorByID(c.ctx, c.server, aasIdentifier); err != nil {
		t.Fatal(err)
	}

	if c.exists(aasIdentifier) {
		t.Fatal("Expected the descriptor to be gone")
	}
}

func TestAasRegistryShellDescriptors_MissingIsNotFoundWithAResult(t *testing.T) {
	c := aasRegSetUp(t)
	aasIdentifier := uniqueIdentifier("aas")

	_, err := aasregistry.GetAssetAdministrationShellDescriptorByID(c.ctx, c.server, aasIdentifier)
	if !errors.Is(err, client.ErrNotFound) {
		t.Fatalf("Expected not found, got %v", err)
	}
	aasRegAssertResult(t, err)

	err = aasregistry.DeleteAssetAdministrationShellDescriptorByID(c.ctx, c.server, aasIdentifier)
	if !errors.Is(err, client.ErrNotFound) {
		t.Fatalf("Expected not found, got %v", err)
	}
}

func TestAasRegistryShellDescriptors_PaginationWithAssetType(t *testing.T) {
	c := aasRegSetUp(t)
	// NOTE (mristin):
	// The listing has no filter by the ID-short, so we give the descriptors
	// an asset type of their own to tell them apart from the others.
	assetType := "urn:example:type:" + newUUID()
	var aasIdentifiers []string
	for range 3 {
		aasIdentifier := uniqueIdentifier("aas")
		aasIdentifiers = append(aasIdentifiers, aasIdentifier)
		c.post(aasRegShellDescriptor(aasIdentifier, aasRegShellDescriptorOptions{assetType: &assetType}))
	}
	slices.Sort(aasIdentifiers)

	got := aasRegIDs(t, client.All(func(cursor *string) (types.IGetAssetAdministrationShellDescriptorsResult, error) {
		return aasregistry.GetAllAssetAdministrationShellDescriptors(
			c.ctx, c.server,
			&aasregistry.GetAllAssetAdministrationShellDescriptorsOptions{
				AssetType: &assetType, Limit: new(1), Cursor: cursor,
			},
		)
	}))
	slices.Sort(got)
	if !slices.Equal(aasIdentifiers, got) {
		t.Fatalf("Expected %v, got %v", aasIdentifiers, got)
	}
}

func TestAasRegistryShellDescriptors_FilterByAssetKind(t *testing.T) {
	c := aasRegSetUp(t)
	assetType := "urn:example:type:" + newUUID()
	instance := uniqueIdentifier("aas")
	c.post(aasRegShellDescriptor(instance, aasRegShellDescriptorOptions{
		assetKind: new(types.AssetKindInstance), assetType: &assetType,
	}))
	aType := uniqueIdentifier("aas")
	c.post(aasRegShellDescriptor(aType, aasRegShellDescriptorOptions{
		assetKind: new(types.AssetKindType), assetType: &assetType,
	}))

	for _, testCase := range []struct {
		assetKind types.AssetKind
		expected  string
	}{
		{types.AssetKindInstance, instance},
		{types.AssetKindType, aType},
	} {
		t.Run(testCase.expected, func(t *testing.T) {
			page, err := aasregistry.GetAllAssetAdministrationShellDescriptors(
				c.ctx, c.server,
				&aasregistry.GetAllAssetAdministrationShellDescriptorsOptions{
					AssetKind: &testCase.assetKind, AssetType: &assetType,
				},
			)
			if err != nil {
				t.Fatal(err)
			}
			if got := aasRegPageIDs(page.Result()); !slices.Equal([]string{testCase.expected}, got) {
				t.Fatalf("Expected %v, got %v", []string{testCase.expected}, got)
			}
		})
	}
}

func TestAasRegistryShellDescriptors_FilterByAssetIDs(t *testing.T) {
	c := aasRegSetUp(t)
	sinceVersion(t, 3, 2, "The filter assetIds of the shell descriptors")
	assetID := types.NewSpecificAssetID("serialNumber", newUUID())
	aasIdentifier := uniqueIdentifier("aas")
	c.post(aasRegShellDescriptor(aasIdentifier, aasRegShellDescriptorOptions{
		specificAssetIDs: []types.ISpecificAssetID{assetID},
	}))
	c.post(aasRegShellDescriptor(uniqueIdentifier("aas"), aasRegShellDescriptorOptions{}))

	page, err := aasregistry.GetAllAssetAdministrationShellDescriptors(
		c.ctx, c.server,
		&aasregistry.GetAllAssetAdministrationShellDescriptorsOptions{
			AssetIDs: []types.ISpecificAssetID{assetID},
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if got := aasRegPageIDs(page.Result()); !slices.Equal([]string{aasIdentifier}, got) {
		t.Fatalf("Expected %v, got %v", []string{aasIdentifier}, got)
	}
}

func TestAasRegistryShellDescriptors_FilterByCreatedFrom(t *testing.T) {
	c := aasRegSetUp(t)
	sinceVersion(t, 3, 2, "The filter createdFrom of the shell descriptors")
	// NOTE (mristin):
	// As for the repositories, we set createdAt in the past, so that the filters
	// with the dates far in the past and in the future give the same results
	// whether the server filters by the administrative information or by
	// the time when it stored the descriptor.
	assetType := "urn:example:type:" + newUUID()
	aasIdentifier := uniqueIdentifier("aas")
	c.post(aasRegShellDescriptor(aasIdentifier, aasRegShellDescriptorOptions{
		assetType: &assetType, createdAt: new("2026-01-01T00:00:00Z"),
	}))

	ids := func(createdFrom time.Time) []string {
		page, err := aasregistry.GetAllAssetAdministrationShellDescriptors(
			c.ctx, c.server,
			&aasregistry.GetAllAssetAdministrationShellDescriptorsOptions{
				AssetType: &assetType, CreatedFrom: &createdFrom,
			},
		)
		if err != nil {
			t.Fatal(err)
		}
		return aasRegPageIDs(page.Result())
	}

	if got := ids(time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)); !slices.Equal([]string{aasIdentifier}, got) {
		t.Fatalf("Expected %v, got %v", []string{aasIdentifier}, got)
	}
	if got := ids(time.Date(2100, 1, 1, 0, 0, 0, 0, time.UTC)); len(got) != 0 {
		t.Fatalf("Expected none, got %v", got)
	}
}

// aasRegSuperpathSetUp registers a shell descriptor whose submodel descriptors
// the tests of the superpath work with.
func aasRegSuperpathSetUp(t *testing.T) (*aasRegCase, string) {
	t.Helper()
	c := aasRegSetUp(t)
	aasIdentifier := uniqueIdentifier("aas")
	c.post(aasRegShellDescriptor(aasIdentifier, aasRegShellDescriptorOptions{}))
	return c, aasIdentifier
}

func (c *aasRegCase) postThroughSuperpath(aasIdentifier string, descriptor types.ISubmodelDescriptor) {
	c.t.Helper()
	if _, err := aasregistry.PostSubmodelDescriptorThroughSuperpath(c.ctx, c.server, aasIdentifier, descriptor); err != nil {
		c.t.Fatal(err)
	}
}

func TestAasRegistrySuperpath_RoundTrip(t *testing.T) {
	c, aasIdentifier := aasRegSuperpathSetUp(t)
	submodelIdentifier := uniqueIdentifier("sm")
	descriptor := submodelDescriptor(submodelIdentifier, new("first"))

	c.postThroughSuperpath(aasIdentifier, descriptor)

	got, err := aasregistry.GetSubmodelDescriptorByIDThroughSuperpath(c.ctx, c.server, aasIdentifier, submodelIdentifier)
	if err != nil {
		t.Fatal(err)
	}
	aasRegAssertSame(t, descriptor, got)

	shell := c.get(aasIdentifier)
	if got := aasRegPageIDs(shell.SubmodelDescriptors()); !slices.Equal([]string{submodelIdentifier}, got) {
		t.Fatalf("Expected %v, got %v", []string{submodelIdentifier}, got)
	}
}

func TestAasRegistrySuperpath_PutCreatesAndThenReplaces(t *testing.T) {
	c, aasIdentifier := aasRegSuperpathSetUp(t)
	submodelIdentifier := uniqueIdentifier("sm")

	server, recorder := recordStatuses(c.server)
	err := aasregistry.PutSubmodelDescriptorByIDThroughSuperpath(
		c.ctx, server, aasIdentifier, submodelIdentifier, submodelDescriptor(submodelIdentifier, nil),
	)
	if err != nil {
		t.Fatal(err)
	}
	if recorder.lastStatus() != http.StatusCreated {
		t.Fatalf("Expected 201, got %d", recorder.lastStatus())
	}

	err = aasregistry.PutSubmodelDescriptorByIDThroughSuperpath(
		c.ctx, server, aasIdentifier, submodelIdentifier, submodelDescriptor(submodelIdentifier, new("second")),
	)
	if err != nil {
		t.Fatal(err)
	}
	if recorder.lastStatus() != http.StatusNoContent {
		t.Fatalf("Expected 204, got %d", recorder.lastStatus())
	}

	got, err := aasregistry.GetSubmodelDescriptorByIDThroughSuperpath(c.ctx, c.server, aasIdentifier, submodelIdentifier)
	if err != nil {
		t.Fatal(err)
	}
	if got.IDShort() == nil || *got.IDShort() != "second" {
		t.Fatalf("Expected the ID-short second, got %v", got.IDShort())
	}
}

func TestAasRegistrySuperpath_Pagination(t *testing.T) {
	c, aasIdentifier := aasRegSuperpathSetUp(t)
	var submodelIdentifiers []string
	for range 3 {
		submodelIdentifier := uniqueIdentifier("sm")
		submodelIdentifiers = append(submodelIdentifiers, submodelIdentifier)
		c.postThroughSuperpath(aasIdentifier, submodelDescriptor(submodelIdentifier, nil))
	}
	slices.Sort(submodelIdentifiers)

	got := aasRegIDs(t, client.All(func(cursor *string) (types.IGetSubmodelDescriptorsResult, error) {
		return aasregistry.GetAllSubmodelDescriptorsThroughSuperpath(
			c.ctx, c.server, aasIdentifier,
			&aasregistry.GetAllSubmodelDescriptorsThroughSuperpathOptions{Limit: new(1), Cursor: cursor},
		)
	}))
	slices.Sort(got)
	if !slices.Equal(submodelIdentifiers, got) {
		t.Fatalf("Expected %v, got %v", submodelIdentifiers, got)
	}
}

func TestAasRegistrySuperpath_Delete(t *testing.T) {
	c, aasIdentifier := aasRegSuperpathSetUp(t)
	submodelIdentifier := uniqueIdentifier("sm")
	c.postThroughSuperpath(aasIdentifier, submodelDescriptor(submodelIdentifier, nil))

	if err := aasregistry.DeleteSubmodelDescriptorByIDThroughSuperpath(c.ctx, c.server, aasIdentifier, submodelIdentifier); err != nil {
		t.Fatal(err)
	}

	_, err := aasregistry.GetSubmodelDescriptorByIDThroughSuperpath(c.ctx, c.server, aasIdentifier, submodelIdentifier)
	if !errors.Is(err, client.ErrNotFound) {
		t.Fatalf("Expected not found, got %v", err)
	}
}

func TestAasRegistrySuperpath_OfAnUnknownShell(t *testing.T) {
	c, _ := aasRegSuperpathSetUp(t)
	_, err := aasregistry.GetAllSubmodelDescriptorsThroughSuperpath(c.ctx, c.server, uniqueIdentifier("aas"), nil)
	if !errors.Is(err, client.ErrNotFound) {
		t.Fatalf("Expected not found, got %v", err)
	}
}

// aasRegQuerySetUp gives the AAS Registry, a unique ID-short, and the
// condition which selects the descriptors with it.
func aasRegQuerySetUp(t *testing.T) (*aasRegCase, string, *types.LogicalExpression) {
	t.Helper()
	c := aasRegSetUp(t)
	idShort := aasRegUniqueIDShort()
	condition := types.NewLogicalExpressionFromEqualComparison(types.NewEqualComparison(
		aascommon.Tuple2[*types.Value, *types.Value]{
			Item1: types.NewValueFromFieldOperand(types.NewFieldOperand("$aasdesc#idShort")),
			Item2: types.NewValueFromStringLiteral(types.NewStringLiteral(idShort)),
		},
	))
	return c, idShort, condition
}

func (c *aasRegCase) postWithIDShort(idShort string) types.IAssetAdministrationShellDescriptor {
	c.t.Helper()
	descriptor := aasRegShellDescriptor(uniqueIdentifier("aas"), aasRegShellDescriptorOptions{idShort: &idShort})
	c.post(descriptor)
	return descriptor
}

func TestAasRegistryQuery_QueryByIDShort(t *testing.T) {
	c, idShort, condition := aasRegQuerySetUp(t)
	descriptor := c.postWithIDShort(idShort)
	c.postWithIDShort(aasRegUniqueIDShort())

	page, err := aasregistry.QueryAssetAdministrationShellDescriptors(c.ctx, c.server, types.NewQuery(condition), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Result()) != 1 {
		t.Fatalf("Expected one descriptor, got %v", aasRegPageIDs(page.Result()))
	}
	aasRegAssertSame(t, descriptor, page.Result()[0])
}

func TestAasRegistryQuery_QueryIDs(t *testing.T) {
	c, idShort, condition := aasRegQuerySetUp(t)
	aasIdentifiers := []string{c.postWithIDShort(idShort).ID(), c.postWithIDShort(idShort).ID()}
	slices.Sort(aasIdentifiers)

	query := types.NewQuery(condition)
	query.SetSelect(new(types.QuerySelectID))
	page, err := aasregistry.QueryAssetAdministrationShellDescriptorIDs(c.ctx, c.server, query, nil)
	if err != nil {
		t.Fatal(err)
	}
	got := slices.Sorted(slices.Values(page.Result()))
	if !slices.Equal(aasIdentifiers, got) {
		t.Fatalf("Expected %v, got %v", aasIdentifiers, got)
	}
}

func TestAasRegistryQuery_Pagination(t *testing.T) {
	c, idShort, condition := aasRegQuerySetUp(t)
	var aasIdentifiers []string
	for range 3 {
		aasIdentifiers = append(aasIdentifiers, c.postWithIDShort(idShort).ID())
	}
	slices.Sort(aasIdentifiers)

	query := types.NewQuery(condition)
	got := aasRegIDs(t, client.All(func(cursor *string) (types.IGetAssetAdministrationShellDescriptorsResult, error) {
		return aasregistry.QueryAssetAdministrationShellDescriptors(
			c.ctx, c.server, query,
			&aasregistry.QueryAssetAdministrationShellDescriptorsOptions{Limit: new(1), Cursor: cursor},
		)
	}))
	slices.Sort(got)
	if !slices.Equal(aasIdentifiers, got) {
		t.Fatalf("Expected %v, got %v", aasIdentifiers, got)
	}
}

func (c *aasRegCase) waitForBulk(handle types.IOperationHandle, err error, timeout time.Duration) error {
	c.t.Helper()
	if err != nil {
		c.t.Fatal(err)
	}
	return waitForBulk(c.ctx, c.server, handle.HandleID(), timeout)
}

func TestAasRegistryBulk_PostPutAndDelete(t *testing.T) {
	c := aasRegSetUp(t)
	aasIdentifiers := []string{uniqueIdentifier("aas"), uniqueIdentifier("aas")}
	var descriptors, replacements []types.IAssetAdministrationShellDescriptor
	for _, aasIdentifier := range aasIdentifiers {
		c.deleteAfter(aasIdentifier)
		descriptors = append(descriptors, aasRegShellDescriptor(aasIdentifier, aasRegShellDescriptorOptions{}))
		replacements = append(replacements, aasRegShellDescriptor(aasIdentifier, aasRegShellDescriptorOptions{idShort: new("replaced")}))
	}

	handle, err := aasregistry.BulkPostAssetAdministrationShellDescriptor(c.ctx, c.server, descriptors)
	if err := c.waitForBulk(handle, err, 30*time.Second); err != nil {
		t.Fatal(err)
	}
	for _, aasIdentifier := range aasIdentifiers {
		if !c.exists(aasIdentifier) {
			t.Fatalf("Expected %s to be registered", aasIdentifier)
		}
	}

	handle, err = aasregistry.BulkPutAssetAdministrationShellDescriptorByID(c.ctx, c.server, replacements)
	if err := c.waitForBulk(handle, err, 30*time.Second); err != nil {
		t.Fatal(err)
	}
	for _, aasIdentifier := range aasIdentifiers {
		if got := c.get(aasIdentifier).IDShort(); got == nil || *got != "replaced" {
			t.Fatalf("Expected the ID-short replaced, got %v", got)
		}
	}

	handle, err = aasregistry.BulkDeleteAssetAdministrationShellDescriptorByID(c.ctx, c.server, aasIdentifiers)
	if err := c.waitForBulk(handle, err, 30*time.Second); err != nil {
		t.Fatal(err)
	}
	for _, aasIdentifier := range aasIdentifiers {
		if c.exists(aasIdentifier) {
			t.Fatalf("Expected %s to be de-registered", aasIdentifier)
		}
	}
}

func TestAasRegistryBulk_FailedBulkIsAtomic(t *testing.T) {
	c := aasRegSetUp(t)
	existing := uniqueIdentifier("aas")
	c.post(aasRegShellDescriptor(existing, aasRegShellDescriptorOptions{}))
	newIdentifier := uniqueIdentifier("aas")
	c.deleteAfter(newIdentifier)

	handle, err := aasregistry.BulkPostAssetAdministrationShellDescriptor(
		c.ctx, c.server, []types.IAssetAdministrationShellDescriptor{
			aasRegShellDescriptor(newIdentifier, aasRegShellDescriptorOptions{}),
			aasRegShellDescriptor(existing, aasRegShellDescriptorOptions{}),
		},
	)
	if err := c.waitForBulk(handle, err, 30*time.Second); !errors.Is(err, client.ErrBadRequest) {
		t.Fatalf("Expected a bad request, got %v", err)
	}

	if c.exists(newIdentifier) {
		t.Fatal("Expected the new descriptor not to be registered")
	}
}

func TestAasRegistryBulk_FailedBulkPostLeavesTheExistingDescriptor(t *testing.T) {
	c := aasRegSetUp(t)
	existing := aasRegShellDescriptor(uniqueIdentifier("aas"), aasRegShellDescriptorOptions{idShort: new("original")})
	c.post(existing)

	handle, err := aasregistry.BulkPostAssetAdministrationShellDescriptor(
		c.ctx, c.server, []types.IAssetAdministrationShellDescriptor{
			aasRegShellDescriptor(uniqueIdentifier("aas"), aasRegShellDescriptorOptions{idShort: new("other")}),
			aasRegShellDescriptor(existing.ID(), aasRegShellDescriptorOptions{idShort: new("replaced")}),
		},
	)
	if err := c.waitForBulk(handle, err, 30*time.Second); !errors.Is(err, client.ErrBadRequest) {
		t.Fatalf("Expected a bad request, got %v", err)
	}

	// NOTE (mristin):
	// Part 2 asks the bulk operations to be atomic: "A client must not expect
	// that any part of the request has been persisted". The conflicting item
	// must not have overwritten the existing descriptor either.
	aasRegAssertSame(t, existing, c.get(existing.ID()))
}

func TestAasRegistryBulk_FailedBulkDeleteIsAtomic(t *testing.T) {
	c := aasRegSetUp(t)
	existing := uniqueIdentifier("aas")
	c.post(aasRegShellDescriptor(existing, aasRegShellDescriptorOptions{}))
	unknown := uniqueIdentifier("aas")

	handle, err := aasregistry.BulkDeleteAssetAdministrationShellDescriptorByID(c.ctx, c.server, []string{existing, unknown})
	if err := c.waitForBulk(handle, err, 30*time.Second); !errors.Is(err, client.ErrBadRequest) && !errors.Is(err, client.ErrNotFound) {
		t.Fatalf("Expected a bad request or not found, got %v", err)
	}

	if !c.exists(existing) {
		t.Fatal("Expected the existing descriptor to stay registered")
	}
}

func TestAasRegistryBulk_FailedBulkGivesAResult(t *testing.T) {
	c := aasRegSetUp(t)
	existing := uniqueIdentifier("aas")
	c.post(aasRegShellDescriptor(existing, aasRegShellDescriptorOptions{}))

	handle, err := aasregistry.BulkPostAssetAdministrationShellDescriptor(
		c.ctx, c.server, []types.IAssetAdministrationShellDescriptor{
			aasRegShellDescriptor(existing, aasRegShellDescriptorOptions{}),
		},
	)
	err = c.waitForBulk(handle, err, 30*time.Second)
	if !errors.Is(err, client.ErrBadRequest) {
		t.Fatalf("Expected a bad request, got %v", err)
	}

	// NOTE (mristin):
	// The result endpoint gives the error as the response bad-request of
	// the OpenAPI, which is a Result with at least one message per failed item.
	aasRegAssertResult(t, err)
}

func TestAasRegistryBulk_StatusWhileRunning(t *testing.T) {
	c := aasRegSetUp(t)
	// NOTE (mristin):
	// A large bulk request keeps the server busy long enough for us to see
	// the status while it runs.
	var descriptors []types.IAssetAdministrationShellDescriptor
	var aasIdentifiers []string
	for range 1000 {
		aasIdentifier := uniqueIdentifier("aas")
		aasIdentifiers = append(aasIdentifiers, aasIdentifier)
		descriptors = append(descriptors, aasRegShellDescriptor(aasIdentifier, aasRegShellDescriptorOptions{}))
	}
	handle, err := aasregistry.BulkPostAssetAdministrationShellDescriptor(c.ctx, c.server, descriptors)
	if err != nil {
		t.Fatal(err)
	}

	status, err := asyncbulk.BulkGetAsyncStatus(c.ctx, c.server, handle.HandleID())
	if err != nil {
		t.Fatal(err)
	}
	if err := waitForBulk(c.ctx, c.server, handle.HandleID(), 120*time.Second); err != nil {
		t.Fatal(err)
	}

	handle, err = aasregistry.BulkDeleteAssetAdministrationShellDescriptorByID(c.ctx, c.server, aasIdentifiers)
	if err := c.waitForBulk(handle, err, 120*time.Second); err != nil {
		t.Fatal(err)
	}

	if status.Finished() {
		t.Skip("The server finished the bulk operation before we asked for its status")
	}

	if got := status.Running.ExecutionState(); got != types.ExecutionStateRunning {
		t.Fatalf("Expected the execution state Running, got %v", got)
	}
}

func TestAasRegistryBulk_ResultOfAnUnknownHandle(t *testing.T) {
	c := aasRegSetUp(t)
	if _, err := asyncbulk.BulkGetAsyncStatus(c.ctx, c.server, newUUID()); !errors.Is(err, client.ErrNotFound) {
		t.Fatalf("Expected not found, got %v", err)
	}
	if err := asyncbulk.BulkGetAsyncResult(c.ctx, c.server, newUUID()); !errors.Is(err, client.ErrNotFound) {
		t.Fatalf("Expected not found, got %v", err)
	}
}
