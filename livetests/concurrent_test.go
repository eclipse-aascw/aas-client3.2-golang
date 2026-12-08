// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package livetests

// Test a live server from several goroutines at once through the concurrent
// testing client, as test_concurrent.py of aas-client3.2-python.
//
// Part 2 does not say what a read gives while a write is in progress. We
// check what the users assume (see the package history of the concurrent
// testing client):
//
//   - a read never gives a value which nobody wrote, not even a mix of two
//     writes (a torn read), as a merely safe register would allow,
//   - the server behaves like a regular register, and like an atomic one,
//     where the reads never go back in time,
//   - no acknowledged write gets lost when several clients add to the same
//     submodel, or change different parts of the same submodel or shell,
//   - of several concurrent creations of the same submodel, exactly one
//     succeeds, and
//   - the shells, the concept descriptions and the descriptors behave as
//     registers too, also while they are changed in part or in bulk.
//
// The test data carries its own invariant: all the properties of a version of
// the submodel have the same value, so a torn read shows up even without the
// history.

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"sync"
	"testing"
	"time"

	clientaasregistry "github.com/eclipse-aascw/aas-client3.2-golang/aasregistry"
	clientaasrepository "github.com/eclipse-aascw/aas-client3.2-golang/aasrepository"
	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	clientconceptdescriptionrepository "github.com/eclipse-aascw/aas-client3.2-golang/conceptdescriptionrepository"
	clientsubmodelregistry "github.com/eclipse-aascw/aas-client3.2-golang/submodelregistry"
	clientsubmodelrepository "github.com/eclipse-aascw/aas-client3.2-golang/submodelrepository"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/concurrent/aasregistry"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/concurrent/aasrepository"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/concurrent/conceptdescriptionrepository"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/concurrent/history"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/concurrent/submodelregistry"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/concurrent/submodelrepository"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

const (
	// concProperties is the number of the properties of a submodel, so that
	// a write takes long enough for the reads to overlap it.
	concProperties = 200

	// concVersions is the number of the versions which the writers write.
	concVersions = 30

	// concReaders is the number of the readers.
	concReaders = 4
)

// concVersion makes the version of the submodel. All the properties carry the
// version as their value, so that a read which mixes two versions is evident
// from the submodel alone.
func concVersion(submodelIdentifier string, version int) *types.Submodel {
	elements := make([]types.ISubmodelElement, concProperties)
	for index := range elements {
		elements[index] = concIntProperty(fmt.Sprintf("property%d", index), version)
	}
	submodel := types.NewSubmodel(submodelIdentifier)
	submodel.SetIDShort(new("versioned"))
	submodel.SetSubmodelElements(elements)
	return submodel
}

// concVersionsIn collects the values of the properties, which is a single one
// if the read is not torn.
func concVersionsIn(submodel types.ISubmodel) []string {
	var result []string
	for _, element := range submodel.SubmodelElements() {
		if property, ok := element.(types.IProperty); ok && property.Value() != nil &&
			!slices.Contains(result, *property.Value()) {
			result = append(result, *property.Value())
		}
	}
	return result
}

func concIntProperty(idShort string, value int) *types.Property {
	property := types.NewProperty(types.DataTypeDefXSDInt)
	property.SetIDShort(&idShort)
	property.SetValue(new(fmt.Sprint(value)))
	return property
}

// concCase is a test with a history which all its servers share.
type concCase struct {
	t       *testing.T
	history *history.History
	servers map[string]client.Server
}

func concSetUp(t *testing.T) *concCase {
	return &concCase{t: t, history: history.New(history.Regular), servers: map[string]client.Server{}}
}

// server gives the server in the environment variable, recorded in the
// history, or skips the test without it. An *http.Client is safe for
// concurrent use, so the goroutines share it; call server before starting
// them.
func (c *concCase) server(variable string) client.Server {
	c.t.Helper()
	server, ok := c.servers[variable]
	if !ok {
		server = serverFromEnvironment(c.t, variable)
		server.HTTPClient = c.history.Client(server.HTTPClient)
		c.servers[variable] = server
	}
	return server
}

// run runs the tasks in parallel, and reports their errors.
func (c *concCase) run(tasks ...func() error) {
	c.t.Helper()
	errs := make([]error, len(tasks))
	var wg sync.WaitGroup
	for i, task := range tasks {
		wg.Go(func() { errs[i] = task() })
	}
	wg.Wait()
	if err := errors.Join(errs...); err != nil {
		c.t.Fatal(err)
	}
}

// readUntilDone reads with read until done is closed; a resource which is
// absent is no error.
func concReadUntilDone(done <-chan struct{}, read func() error) func() error {
	return func() error {
		for {
			select {
			case <-done:
				return nil
			default:
			}
			if err := read(); err != nil && !errors.Is(err, client.ErrNotFound) {
				return err
			}
		}
	}
}

// checkRegister writes the versions one after another, and reads them
// meanwhile. The concurrent testing client checks every read against the
// writes in the history: a read must give a version which was written, and
// not an older one than the last write which finished before the read
// started.
func (c *concCase) checkRegister(write func(version int) error, read func() error) {
	c.t.Helper()
	done := make(chan struct{})
	tasks := []func() error{func() error {
		defer close(done)
		for version := 1; version <= concVersions; version++ {
			if err := write(version); err != nil {
				return err
			}
		}
		return nil
	}}
	for range concReaders {
		tasks = append(tasks, concReadUntilDone(done, read))
	}
	c.run(tasks...)
	c.assertNoViolations()
}

// readWhile runs the tasks concurrently, and read until they finish. The
// tasks change the resource in part, so the concurrent testing client stops
// tracking it. The reads still must not fail.
func (c *concCase) readWhile(read func() error, tasks ...func() error) {
	c.t.Helper()
	done := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(len(tasks))
	go func() {
		wg.Wait()
		close(done)
	}()
	var all []func() error
	for _, task := range tasks {
		all = append(all, func() error {
			defer wg.Done()
			return task()
		})
	}
	c.run(append(all, concReadUntilDone(done, read))...)
	c.assertNoViolations()
}

// assertNoViolations checks that no read violated a guarantee. The regular
// guarantee fails in the readers already; the atomic one is only recorded,
// so we check it here.
func (c *concCase) assertNoViolations() {
	c.t.Helper()
	if violations := c.history.Violations(); len(violations) > 0 {
		strongest, ok := c.history.StrongestKept()
		c.t.Fatalf("The server kept only the guarantee %v (%v): %v", strongest, ok, violations)
	}
}

// uniqueSubmodelIdentifier gives a new identifier of a submodel, which is
// deleted at the end of the test.
func (c *concCase) uniqueSubmodelIdentifier(server client.Server) string {
	submodelIdentifier := uniqueIdentifier("submodel")
	c.t.Cleanup(func() {
		// t.Context() is already canceled when the cleanups run.
		err := clientsubmodelrepository.DeleteSubmodelByID(context.Background(), server, submodelIdentifier)
		if err != nil && !errors.Is(err, client.ErrNotFound) {
			c.t.Error(err)
		}
	})
	return submodelIdentifier
}

func concMust(t testing.TB, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func concAssertNotFound(t testing.TB, err error) {
	t.Helper()
	if !errors.Is(err, client.ErrNotFound) {
		t.Fatalf("expected an error matching client.ErrNotFound, but got: %v", err)
	}
}

// concReadUntil reads the submodel until done, and gives the versions seen.
func concReadUntil(
	ctx context.Context, server client.Server, submodelIdentifier string, done <-chan struct{}, seen *[][]string,
) func() error {
	return func() error {
		for {
			select {
			case <-done:
				return nil
			default:
			}
			submodel, err := submodelrepository.GetSubmodelByID(ctx, server, submodelIdentifier, nil)
			if errors.Is(err, client.ErrNotFound) {
				continue
			}
			if err != nil {
				return err
			}
			*seen = append(*seen, concVersionsIn(submodel))
		}
	}
}

// concCheckReads checks that no read mixed several versions, and that there
// were reads.
func concCheckReads(t *testing.T, reads [][][]string) {
	t.Helper()
	count := 0
	for _, reader := range reads {
		for _, versions := range reader {
			if len(versions) != 1 {
				t.Errorf("A read mixed several versions of the submodel: %v", versions)
			}
		}
		count += len(reader)
	}
	if count == 0 {
		t.Fatal("Expected some reads, but there were none")
	}
}

func TestConcurrent_SingleWriter(t *testing.T) {
	c := concSetUp(t)
	server := c.server(submodelRepositoryURLVariable)
	submodelIdentifier := c.uniqueSubmodelIdentifier(server)
	concMust(t, submodelrepository.PutSubmodelByID(t.Context(), server, submodelIdentifier, concVersion(submodelIdentifier, 0)))

	done := make(chan struct{})
	reads := make([][][]string, concReaders)
	tasks := []func() error{func() error {
		defer close(done)
		for version := 1; version <= concVersions; version++ {
			if err := submodelrepository.PutSubmodelByID(
				t.Context(), server, submodelIdentifier, concVersion(submodelIdentifier, version),
			); err != nil {
				return err
			}
		}
		return nil
	}}
	for i := range reads {
		tasks = append(tasks, concReadUntil(t.Context(), server, submodelIdentifier, done, &reads[i]))
	}
	c.run(tasks...)
	concCheckReads(t, reads)
	c.assertNoViolations()
}

func TestConcurrent_SeveralWriters(t *testing.T) {
	c := concSetUp(t)
	server := c.server(submodelRepositoryURLVariable)
	submodelIdentifier := c.uniqueSubmodelIdentifier(server)
	concMust(t, submodelrepository.PutSubmodelByID(t.Context(), server, submodelIdentifier, concVersion(submodelIdentifier, 0)))

	done := make(chan struct{})
	var writers sync.WaitGroup
	writers.Add(concReaders)
	go func() {
		writers.Wait()
		close(done)
	}()

	var tasks []func() error
	for first := 1; first <= concReaders; first++ {
		tasks = append(tasks, func() error {
			defer writers.Done()
			for version := first; version <= concVersions; version += concReaders {
				if err := submodelrepository.PutSubmodelByID(
					t.Context(), server, submodelIdentifier, concVersion(submodelIdentifier, version),
				); err != nil {
					return err
				}
			}
			return nil
		})
	}
	reads := make([][][]string, concReaders)
	for i := range reads {
		tasks = append(tasks, concReadUntil(t.Context(), server, submodelIdentifier, done, &reads[i]))
	}
	c.run(tasks...)
	concCheckReads(t, reads)

	// Once the server is idle, the read checks against the history that the
	// server kept a write which no other write followed.
	final, err := submodelrepository.GetSubmodelByID(t.Context(), server, submodelIdentifier, nil)
	concMust(t, err)
	if versions := concVersionsIn(final); len(versions) != 1 {
		t.Fatalf("Expected a single version in the final submodel, but got %v", versions)
	}
	c.assertNoViolations()
}

func TestConcurrent_NoAddedElementIsLost(t *testing.T) {
	c := concSetUp(t)
	server := c.server(submodelRepositoryURLVariable)
	submodelIdentifier := c.uniqueSubmodelIdentifier(server)
	_, err := submodelrepository.PostSubmodel(t.Context(), server, types.NewSubmodel(submodelIdentifier))
	concMust(t, err)

	var mu sync.Mutex
	var acknowledged []string
	var tasks []func() error
	for index := range concVersions {
		tasks = append(tasks, func() error {
			idShort := fmt.Sprintf("added%d", index)
			_, err := submodelrepository.PostSubmodelElement(
				t.Context(), server, submodelIdentifier, concIntProperty(idShort, index),
			)
			var httpError *client.HTTPError
			if errors.As(err, &httpError) {
				return nil
			}
			if err != nil {
				return err
			}
			mu.Lock()
			defer mu.Unlock()
			acknowledged = append(acknowledged, idShort)
			return nil
		})
	}
	c.run(tasks...)

	stored, err := clientsubmodelrepository.GetSubmodelByID(t.Context(), server, submodelIdentifier, nil)
	concMust(t, err)
	var storedIDShorts []string
	for _, element := range stored.SubmodelElements() {
		storedIDShorts = append(storedIDShorts, *element.IDShort())
	}
	for _, idShort := range acknowledged {
		if !slices.Contains(storedIDShorts, idShort) {
			t.Errorf("The server acknowledged the element %s with 201, but lost it", idShort)
		}
	}
}

func TestConcurrent_ExactlyOneOfConcurrentCreationsSucceeds(t *testing.T) {
	c := concSetUp(t)
	server := c.server(submodelRepositoryURLVariable)
	submodelIdentifier := c.uniqueSubmodelIdentifier(server)

	var mu sync.Mutex
	var winners []types.ISubmodel
	var tasks []func() error
	for index := range concReaders * 2 {
		tasks = append(tasks, func() error {
			submodel := types.NewSubmodel(submodelIdentifier)
			submodel.SetIDShort(new(fmt.Sprintf("creator%d", index)))
			_, err := submodelrepository.PostSubmodel(t.Context(), server, submodel)
			if errors.Is(err, client.ErrConflict) {
				return nil
			}
			if err != nil {
				return err
			}
			mu.Lock()
			defer mu.Unlock()
			winners = append(winners, submodel)
			return nil
		})
	}
	c.run(tasks...)
	if len(winners) != 1 {
		t.Fatalf("Exactly one of the concurrent creations must succeed, the others must get 409 Conflict, "+
			"but %d succeeded", len(winners))
	}

	stored, err := clientsubmodelrepository.GetSubmodelByID(t.Context(), server, submodelIdentifier, nil)
	concMust(t, err)
	// The creators differ only in the ID-short.
	if got, want := stored.IDShort(), winners[0].IDShort(); got == nil || *got != *want {
		t.Fatalf("Expected the server to store the submodel of the creation which succeeded, %s, but got %v", *want, got)
	}
}

func concShellDescriptor(aasIdentifier string, version int) *types.AssetAdministrationShellDescriptor {
	descriptor := types.NewAssetAdministrationShellDescriptor(aasIdentifier)
	descriptor.SetIDShort(new(fmt.Sprintf("version%d", version)))
	return descriptor
}

// uniqueShellDescriptorIdentifier gives a new identifier of a shell
// descriptor, which is deleted at the end of the test.
func (c *concCase) uniqueShellDescriptorIdentifier(server client.Server) string {
	aasIdentifier := uniqueIdentifier("aas")
	c.t.Cleanup(func() {
		err := clientaasregistry.DeleteAssetAdministrationShellDescriptorByID(context.Background(), server, aasIdentifier)
		if err != nil && !errors.Is(err, client.ErrNotFound) {
			c.t.Error(err)
		}
	})
	return aasIdentifier
}

func TestConcurrent_ShellDescriptors_Register(t *testing.T) {
	c := concSetUp(t)
	server := c.server(aasRegistryURLVariable)
	aasIdentifier := c.uniqueShellDescriptorIdentifier(server)
	_, err := aasregistry.PostAssetAdministrationShellDescriptor(t.Context(), server, concShellDescriptor(aasIdentifier, 0))
	concMust(t, err)

	c.checkRegister(func(version int) error {
		return aasregistry.PutAssetAdministrationShellDescriptorByID(
			t.Context(), server, aasIdentifier, concShellDescriptor(aasIdentifier, version),
		)
	}, func() error {
		_, err := aasregistry.GetAssetAdministrationShellDescriptorByID(t.Context(), server, aasIdentifier)
		return err
	})

	concMust(t, aasregistry.DeleteAssetAdministrationShellDescriptorByID(t.Context(), server, aasIdentifier))
	_, err = aasregistry.GetAssetAdministrationShellDescriptorByID(t.Context(), server, aasIdentifier)
	concAssertNotFound(t, err)
}

func TestConcurrent_ShellDescriptors_SubmodelDescriptorsAndBulkChanges(t *testing.T) {
	c := concSetUp(t)
	server := c.server(aasRegistryURLVariable)
	aasIdentifier := c.uniqueShellDescriptorIdentifier(server)
	_, err := aasregistry.PostAssetAdministrationShellDescriptor(t.Context(), server, concShellDescriptor(aasIdentifier, 0))
	concMust(t, err)
	bulkIdentifiers := []string{c.uniqueShellDescriptorIdentifier(server), c.uniqueShellDescriptorIdentifier(server)}

	changeTheSubmodelDescriptors := func() error {
		submodelIdentifier := uniqueIdentifier("submodel")
		if _, err := aasregistry.PostSubmodelDescriptorThroughSuperpath(
			t.Context(), server, aasIdentifier, submodelDescriptor(submodelIdentifier, nil),
		); err != nil {
			return err
		}
		if err := aasregistry.PutSubmodelDescriptorByIDThroughSuperpath(
			t.Context(), server, aasIdentifier, submodelIdentifier, submodelDescriptor(submodelIdentifier, new("replaced")),
		); err != nil {
			return err
		}
		return aasregistry.DeleteSubmodelDescriptorByIDThroughSuperpath(t.Context(), server, aasIdentifier, submodelIdentifier)
	}

	descriptors := func(version int) []types.IAssetAdministrationShellDescriptor {
		var result []types.IAssetAdministrationShellDescriptor
		for _, identifier := range bulkIdentifiers {
			result = append(result, concShellDescriptor(identifier, version))
		}
		return result
	}
	changeInBulk := func() error {
		for _, submit := range []func() (types.IOperationHandle, error){
			func() (types.IOperationHandle, error) {
				return aasregistry.BulkPostAssetAdministrationShellDescriptor(t.Context(), server, descriptors(1))
			},
			func() (types.IOperationHandle, error) {
				return aasregistry.BulkPutAssetAdministrationShellDescriptorByID(t.Context(), server, descriptors(2))
			},
			func() (types.IOperationHandle, error) {
				return aasregistry.BulkDeleteAssetAdministrationShellDescriptorByID(t.Context(), server, bulkIdentifiers)
			},
		} {
			handle, err := submit()
			if err != nil {
				return err
			}
			if err := waitForBulk(t.Context(), server, handle.HandleID(), 30*time.Second); err != nil {
				return err
			}
		}
		return nil
	}

	c.readWhile(func() error {
		_, err := aasregistry.GetAssetAdministrationShellDescriptorByID(t.Context(), server, aasIdentifier)
		return err
	}, changeTheSubmodelDescriptors, changeInBulk)

	final, err := aasregistry.GetAssetAdministrationShellDescriptorByID(t.Context(), server, aasIdentifier)
	concMust(t, err)
	if got := final.SubmodelDescriptors(); len(got) != 0 {
		t.Fatalf("Expected no submodel descriptors, but got %d", len(got))
	}
	for _, identifier := range bulkIdentifiers {
		_, err := aasregistry.GetAssetAdministrationShellDescriptorByID(t.Context(), server, identifier)
		concAssertNotFound(t, err)
	}
}

// uniqueSubmodelDescriptorIdentifier gives a new identifier of a submodel
// descriptor, which is deleted at the end of the test.
func (c *concCase) uniqueSubmodelDescriptorIdentifier(server client.Server) string {
	submodelIdentifier := uniqueIdentifier("submodel")
	c.t.Cleanup(func() {
		err := clientsubmodelregistry.DeleteSubmodelDescriptorByID(context.Background(), server, submodelIdentifier)
		if err != nil && !errors.Is(err, client.ErrNotFound) {
			c.t.Error(err)
		}
	})
	return submodelIdentifier
}

func TestConcurrent_SubmodelDescriptors_Register(t *testing.T) {
	c := concSetUp(t)
	server := c.server(submodelRegistryURLVariable)
	submodelIdentifier := c.uniqueSubmodelDescriptorIdentifier(server)
	_, err := submodelregistry.PostSubmodelDescriptor(t.Context(), server, submodelDescriptor(submodelIdentifier, new("version0")))
	concMust(t, err)

	c.checkRegister(func(version int) error {
		return submodelregistry.PutSubmodelDescriptorByID(
			t.Context(), server, submodelIdentifier, submodelDescriptor(submodelIdentifier, new(fmt.Sprintf("version%d", version))),
		)
	}, func() error {
		_, err := submodelregistry.GetSubmodelDescriptorByID(t.Context(), server, submodelIdentifier)
		return err
	})

	concMust(t, submodelregistry.DeleteSubmodelDescriptorByID(t.Context(), server, submodelIdentifier))
	_, err = submodelregistry.GetSubmodelDescriptorByID(t.Context(), server, submodelIdentifier)
	concAssertNotFound(t, err)
}

func TestConcurrent_SubmodelDescriptors_BulkChanges(t *testing.T) {
	c := concSetUp(t)
	server := c.server(submodelRegistryURLVariable)
	submodelIdentifiers := []string{c.uniqueSubmodelDescriptorIdentifier(server), c.uniqueSubmodelDescriptorIdentifier(server)}

	descriptors := func(idShort string) []types.ISubmodelDescriptor {
		var result []types.ISubmodelDescriptor
		for _, identifier := range submodelIdentifiers {
			result = append(result, submodelDescriptor(identifier, &idShort))
		}
		return result
	}
	changeInBulk := func() error {
		for _, submit := range []func() (types.IOperationHandle, error){
			func() (types.IOperationHandle, error) {
				return submodelregistry.BulkPostSubmodel(t.Context(), server, descriptors("version1"))
			},
			func() (types.IOperationHandle, error) {
				return submodelregistry.BulkPutSubmodelDescriptorsByID(t.Context(), server, descriptors("version2"))
			},
			func() (types.IOperationHandle, error) {
				return submodelregistry.BulkDeleteSubmodelDescriptorsByID(t.Context(), server, submodelIdentifiers)
			},
		} {
			handle, err := submit()
			if err != nil {
				return err
			}
			if err := waitForBulk(t.Context(), server, handle.HandleID(), 30*time.Second); err != nil {
				return err
			}
		}
		return nil
	}

	c.readWhile(func() error {
		_, err := submodelregistry.GetSubmodelDescriptorByID(t.Context(), server, submodelIdentifiers[0])
		return err
	}, changeInBulk)

	for _, identifier := range submodelIdentifiers {
		_, err := submodelregistry.GetSubmodelDescriptorByID(t.Context(), server, identifier)
		concAssertNotFound(t, err)
	}
}

func concShell(aasIdentifier string, version int) *types.AssetAdministrationShell {
	assetInformation := types.NewAssetInformation(types.AssetKindInstance)
	assetInformation.SetGlobalAssetID(new("urn:example:asset:0"))
	shell := types.NewAssetAdministrationShell(aasIdentifier, assetInformation)
	shell.SetIDShort(new(fmt.Sprintf("version%d", version)))
	return shell
}

func concSubmodelReference(submodelIdentifier string) types.IReference {
	return types.NewReference(
		types.ReferenceTypesModelReference,
		[]types.IKey{types.NewKey(types.KeyTypesSubmodel, submodelIdentifier)},
	)
}

// concThumbnail is the content of a thumbnail; the server does not need to
// decode it.
var concThumbnail = append([]byte("\x89PNG\r\n\x1a\n"), make([]byte, 16)...)

// uniqueShellIdentifier gives a new identifier of a shell, which is deleted
// at the end of the test.
func (c *concCase) uniqueShellIdentifier(server client.Server) string {
	aasIdentifier := uniqueIdentifier("aas")
	c.t.Cleanup(func() {
		err := clientaasrepository.DeleteAssetAdministrationShellByID(context.Background(), server, aasIdentifier)
		if err != nil && !errors.Is(err, client.ErrNotFound) {
			c.t.Error(err)
		}
	})
	return aasIdentifier
}

func TestConcurrent_Shells_Register(t *testing.T) {
	c := concSetUp(t)
	server := c.server(aasRepositoryURLVariable)
	aasIdentifier := c.uniqueShellIdentifier(server)
	_, err := aasrepository.PostAssetAdministrationShell(t.Context(), server, concShell(aasIdentifier, 0))
	concMust(t, err)

	c.checkRegister(func(version int) error {
		return aasrepository.PutAssetAdministrationShellByID(t.Context(), server, aasIdentifier, concShell(aasIdentifier, version))
	}, func() error {
		_, err := aasrepository.GetAssetAdministrationShellByID(t.Context(), server, aasIdentifier)
		return err
	})

	concMust(t, aasrepository.DeleteAssetAdministrationShellByID(t.Context(), server, aasIdentifier))
	_, err = aasrepository.GetAssetAdministrationShellByID(t.Context(), server, aasIdentifier)
	concAssertNotFound(t, err)
}

func TestConcurrent_Shells_NoPartialChangeIsLost(t *testing.T) {
	c := concSetUp(t)
	server := c.server(aasRepositoryURLVariable)
	aasIdentifier := c.uniqueShellIdentifier(server)
	_, err := aasrepository.PostAssetAdministrationShell(t.Context(), server, concShell(aasIdentifier, 0))
	concMust(t, err)
	kept := []string{uniqueIdentifier("submodel"), uniqueIdentifier("submodel"), uniqueIdentifier("submodel")}
	removed := uniqueIdentifier("submodel")

	changeTheAsset := func() error {
		// The thumbnail belongs to the asset information, so we change them
		// one after another. We give the file name, since BaSyx Go rejects the
		// first upload of a thumbnail without one (see the live tests of the
		// AAS Repository).
		for version := 1; version <= 3; version++ {
			assetInformation := types.NewAssetInformation(types.AssetKindInstance)
			assetInformation.SetGlobalAssetID(new(fmt.Sprintf("urn:example:asset:%d", version)))
			if err := aasrepository.PutAssetInformation(t.Context(), server, aasIdentifier, assetInformation); err != nil {
				return err
			}
		}
		if err := aasrepository.PutThumbnail(
			t.Context(), server, aasIdentifier, bytes.NewReader(concThumbnail),
			&aasrepository.PutThumbnailOptions{FileName: new("thumbnail.png"), ContentType: new("image/png")},
		); err != nil {
			return err
		}
		return aasrepository.DeleteThumbnail(t.Context(), server, aasIdentifier)
	}

	changeTheReferences := func() error {
		for _, submodelIdentifier := range append(slices.Clone(kept), removed) {
			if _, err := aasrepository.PostSubmodelReference(
				t.Context(), server, aasIdentifier, concSubmodelReference(submodelIdentifier),
			); err != nil {
				return err
			}
		}
		return aasrepository.DeleteSubmodelReference(t.Context(), server, aasIdentifier, removed)
	}

	c.readWhile(func() error {
		_, err := aasrepository.GetAssetAdministrationShellByID(t.Context(), server, aasIdentifier)
		return err
	}, changeTheAsset, changeTheReferences)

	final, err := clientaasrepository.GetAssetAdministrationShellByID(t.Context(), server, aasIdentifier)
	concMust(t, err)
	if got := final.AssetInformation().GlobalAssetID(); got == nil || *got != "urn:example:asset:3" {
		t.Errorf("Expected the global asset ID of the last change, but got %v", got)
	}
	var references []string
	for _, reference := range final.Submodels() {
		references = append(references, reference.Keys()[0].Value())
	}
	slices.Sort(references)
	slices.Sort(kept)
	if !slices.Equal(kept, references) {
		t.Errorf("The server acknowledged all the changes of the references with a success, "+
			"so none of them may be lost; expected %v, but got %v", kept, references)
	}
}

func TestConcurrent_Shells_DeleteASubmodelThroughTheShell(t *testing.T) {
	c := concSetUp(t)
	server := c.server(aasRepositoryURLVariable)
	submodelServer := c.server(submodelRepositoryURLVariable)

	// The history identifies a resource by the base URL of its server, so it
	// can not know that the superpath of the shell and the Submodel Repository
	// serve the same submodel. We therefore create and read the submodel with
	// the client, which does not record it in the history; otherwise, the
	// read after the deletion through the shell would look like a value which
	// nobody wrote.
	submodelIdentifier := c.uniqueSubmodelIdentifier(submodelServer)
	_, err := clientsubmodelrepository.PostSubmodel(t.Context(), submodelServer, types.NewSubmodel(submodelIdentifier))
	concMust(t, err)

	aasIdentifier := c.uniqueShellIdentifier(server)
	shell := concShell(aasIdentifier, 0)
	shell.SetSubmodels([]types.IReference{concSubmodelReference(submodelIdentifier)})
	_, err = aasrepository.PostAssetAdministrationShell(t.Context(), server, shell)
	concMust(t, err)

	concMust(t, aasrepository.DeleteSubmodelByID(t.Context(), server, aasIdentifier, submodelIdentifier))
	_, err = clientsubmodelrepository.GetSubmodelByID(t.Context(), submodelServer, submodelIdentifier, nil)
	concAssertNotFound(t, err)
}

func TestConcurrent_ConceptDescriptions_Register(t *testing.T) {
	c := concSetUp(t)
	server := c.server(conceptDescriptionRepositoryURLVariable)
	cdIdentifier := uniqueIdentifier("cd")
	t.Cleanup(func() {
		err := clientconceptdescriptionrepository.DeleteConceptDescriptionByID(context.Background(), server, cdIdentifier)
		if err != nil && !errors.Is(err, client.ErrNotFound) {
			t.Error(err)
		}
	})
	conceptDescription := func(version int) *types.ConceptDescription {
		result := types.NewConceptDescription(cdIdentifier)
		result.SetIDShort(new(fmt.Sprintf("version%d", version)))
		return result
	}
	_, err := conceptdescriptionrepository.PostConceptDescription(t.Context(), server, conceptDescription(0))
	concMust(t, err)

	c.checkRegister(func(version int) error {
		return conceptdescriptionrepository.PutConceptDescriptionByID(t.Context(), server, cdIdentifier, conceptDescription(version))
	}, func() error {
		_, err := conceptdescriptionrepository.GetConceptDescriptionByID(t.Context(), server, cdIdentifier)
		return err
	})

	concMust(t, conceptdescriptionrepository.DeleteConceptDescriptionByID(t.Context(), server, cdIdentifier))
	_, err = conceptdescriptionrepository.GetConceptDescriptionByID(t.Context(), server, cdIdentifier)
	concAssertNotFound(t, err)
}

// TestConcurrent_NoChangeOfAnElementIsLost changes disjoint parts of the same
// submodel from several goroutines at once. Each goroutine owns one element
// and changes it in its own way. A server which changes an element by
// reading, changing and writing back the whole submodel would lose the
// changes of the other goroutines, although it acknowledged them.
func TestConcurrent_NoChangeOfAnElementIsLost(t *testing.T) {
	c := concSetUp(t)
	server := c.server(submodelRepositoryURLVariable)
	submodelIdentifier := c.uniqueSubmodelIdentifier(server)

	added := types.NewSubmodelElementCollection()
	added.SetIDShort(new("added"))
	added.SetValue([]types.ISubmodelElement{concIntProperty("item0", 0)})
	attachment := types.NewFile()
	attachment.SetIDShort(new("attachment"))
	attachment.SetContentType(new("text/plain"))
	submodel := types.NewSubmodel(submodelIdentifier)
	submodel.SetIDShort(new("parts"))
	submodel.SetSubmodelElements([]types.ISubmodelElement{
		concIntProperty("patched_value", 0),
		concIntProperty("patched", 0),
		concIntProperty("patched_metadata", 0),
		concIntProperty("replaced", 0),
		concIntProperty("removed", 0),
		added,
		attachment,
	})
	_, err := submodelrepository.PostSubmodel(t.Context(), server, submodel)
	concMust(t, err)
	last := concVersions / 3

	repeat := func(change func(version int) error) func() error {
		return func() error {
			for version := 1; version <= last; version++ {
				if err := change(version); err != nil {
					return err
				}
			}
			return nil
		}
	}

	c.run(
		repeat(func(version int) error {
			return submodelrepository.PatchSubmodelElementByPathValueOnly(
				t.Context(), server, submodelIdentifier, "patched_value", concIntProperty("patched_value", version))
		}),
		repeat(func(version int) error {
			return submodelrepository.PatchSubmodelElementByPath(
				t.Context(), server, submodelIdentifier, "patched", concIntProperty("patched", version))
		}),
		repeat(func(version int) error {
			metadata := types.NewPropertyMetadata(types.DataTypeDefXSDInt)
			metadata.SetIDShort(new("patched_metadata"))
			metadata.SetCategory(new(fmt.Sprintf("category%d", version)))
			return submodelrepository.PatchSubmodelElementByPathMetadata(
				t.Context(), server, submodelIdentifier, "patched_metadata", metadata)
		}),
		repeat(func(version int) error {
			return submodelrepository.PutSubmodelElementByPath(
				t.Context(), server, submodelIdentifier, "replaced", concIntProperty("replaced", version))
		}),
		repeat(func(version int) error {
			_, err := submodelrepository.PostSubmodelElementByPath(
				t.Context(), server, submodelIdentifier, "added", concIntProperty(fmt.Sprintf("item%d", version), version))
			return err
		}),
		func() error {
			return submodelrepository.DeleteSubmodelElementByPath(t.Context(), server, submodelIdentifier, "removed")
		},
		repeat(func(version int) error {
			if err := submodelrepository.PutFileByPath(
				t.Context(), server, submodelIdentifier, "attachment",
				bytes.NewReader(fmt.Appendf(nil, "version %d", version)),
				&submodelrepository.PutFileByPathOptions{FileName: new("attachment.txt"), ContentType: new("text/plain")},
			); err != nil {
				return err
			}
			if version < last {
				return submodelrepository.DeleteFileByPath(t.Context(), server, submodelIdentifier, "attachment")
			}
			return nil
		}),
	)

	stored, err := clientsubmodelrepository.GetSubmodelByID(t.Context(), server, submodelIdentifier, nil)
	concMust(t, err)
	byIDShort := map[string]types.ISubmodelElement{}
	for _, element := range stored.SubmodelElements() {
		byIDShort[*element.IDShort()] = element
	}
	valueOf := func(idShort string) string {
		t.Helper()
		property, ok := byIDShort[idShort].(types.IProperty)
		if !ok || property.Value() == nil {
			t.Fatalf("Expected the property %s with a value, but got %v", idShort, byIDShort[idShort])
		}
		return *property.Value()
	}
	want := fmt.Sprint(last)
	for _, idShort := range []string{"patched_value", "patched", "replaced"} {
		if got := valueOf(idShort); got != want {
			t.Errorf("Expected %s to be %s, but got %s", idShort, want, got)
		}
	}
	if category := byIDShort["patched_metadata"].Category(); category == nil || *category != fmt.Sprintf("category%d", last) {
		t.Errorf("Expected the category of the last patch of the metadata, but got %v", category)
	}
	if _, ok := byIDShort["removed"]; ok {
		t.Error("Expected the removed element to be gone")
	}

	collection, ok := byIDShort["added"].(types.ISubmodelElementCollection)
	if !ok {
		t.Fatalf("Expected the collection added, but got %v", byIDShort["added"])
	}
	var items []string
	for _, item := range collection.Value() {
		items = append(items, *item.IDShort())
	}
	slices.Sort(items)
	var wantItems []string
	for version := 0; version <= last; version++ {
		wantItems = append(wantItems, fmt.Sprintf("item%d", version))
	}
	slices.Sort(wantItems)
	if !slices.Equal(wantItems, items) {
		t.Errorf("Expected the items %v, but got %v", wantItems, items)
	}

	download, err := clientsubmodelrepository.GetFileByPath(t.Context(), server, submodelIdentifier, "attachment")
	concMust(t, err)
	content, err := io.ReadAll(download)
	_ = download.Close()
	concMust(t, err)
	if want := fmt.Sprintf("version %d", last); string(content) != want {
		t.Errorf("Expected the content %q, but got %q", want, content)
	}
}

func TestConcurrent_ChangesOfTheWholeSubmodel(t *testing.T) {
	c := concSetUp(t)
	server := c.server(submodelRepositoryURLVariable)
	submodelIdentifier := c.uniqueSubmodelIdentifier(server)
	whole := func(value int) *types.Submodel {
		submodel := types.NewSubmodel(submodelIdentifier)
		submodel.SetIDShort(new("whole"))
		submodel.SetSubmodelElements([]types.ISubmodelElement{concIntProperty("speed", value)})
		return submodel
	}
	_, err := submodelrepository.PostSubmodel(t.Context(), server, whole(0))
	concMust(t, err)

	change := func() error {
		if err := submodelrepository.PatchSubmodelByID(t.Context(), server, submodelIdentifier, whole(1)); err != nil {
			return err
		}
		valueOnly := types.NewSubmodel(submodelIdentifier)
		valueOnly.SetSubmodelElements([]types.ISubmodelElement{concIntProperty("speed", 2)})
		if err := submodelrepository.PatchSubmodelByIDValueOnly(t.Context(), server, submodelIdentifier, valueOnly); err != nil {
			return err
		}
		metadata := types.NewSubmodelMetadata(submodelIdentifier)
		metadata.SetIDShort(new("whole"))
		metadata.SetCategory(new("PARAMETER"))
		return submodelrepository.PatchSubmodelByIDMetadata(t.Context(), server, submodelIdentifier, metadata)
	}

	c.readWhile(func() error {
		_, err := submodelrepository.GetSubmodelByID(t.Context(), server, submodelIdentifier, nil)
		return err
	}, change)

	stored, err := clientsubmodelrepository.GetSubmodelByID(t.Context(), server, submodelIdentifier, nil)
	concMust(t, err)
	if category := stored.Category(); category == nil || *category != "PARAMETER" {
		t.Errorf("Expected the category PARAMETER, but got %v", category)
	}
	elements := stored.SubmodelElements()
	if len(elements) != 1 {
		t.Fatalf("Expected the single element speed, but got %d elements", len(elements))
	}
	if speed, ok := elements[0].(types.IProperty); !ok || speed.Value() == nil || *speed.Value() != "2" {
		t.Errorf("Expected speed to be 2, but got %v", elements[0])
	}
}
