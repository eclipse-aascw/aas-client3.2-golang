// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

// Package snapshot captures the state of a resource on the server, so that
// the effect of an operation can be checked by comparing the state before it
// with the state after it.
//
// It is the counterpart of _snapshots.py of the Python testing client. The
// comparisons go by meaning, as [check.Same] does: the elements named by
// their ID-shorts in any order, and the Part 1 defaults the same as unset.
//
// The package does not call the server itself; the callers give the
// functions which read the resources. It does not assume a sequential use
// either; that is up to the callers, such as the sequential testing client.
package snapshot

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"reflect"
	"slices"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/check"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// State is a resource on the server at one moment.
type State[T any] struct {
	// Value is the resource, if it exists.
	Value T

	// Exists tells whether the server found the resource.
	Exists bool
}

// Read reads the resource with fetch.
//
// The resource is absent if fetch fails with [client.ErrNotFound]. Every
// other error is returned, since the state of the server is unknown then;
// see [IsServerError] for the errors which are violations themselves.
func Read[T any](fetch func() (T, error)) (State[T], error) {
	value, err := fetch()
	if errors.Is(err, client.ErrNotFound) {
		return State[T]{}, nil
	}
	if err != nil {
		return State[T]{}, err
	}
	return State[T]{Value: value, Exists: true}, nil
}

// IsServerError tells whether err is a server error (5xx except 501),
// which is never a conformant answer to a well-formed request.
func IsServerError(err error) bool {
	var httpError *client.HTTPError
	return errors.As(err, &httpError) &&
		httpError.StatusCode >= 500 && httpError.StatusCode < 600 && httpError.StatusCode != 501
}

// Key serializes value to a text which compares by meaning: an instance as
// its canonical JSON (see [check.Canonical]), bytes as they are, a slice as
// the sorted keys of its items, so that the order does not matter (such as
// the asset links of a shell), and anything else as JSON.
func Key(value any) string {
	switch v := value.(type) {
	case nil:
		return "null"
	case []byte:
		return string(v)
	case types.IClass:
		if isNil(v) {
			return "null"
		}
		canonical, err := check.Canonical(v)
		if err != nil {
			return fmt.Sprintf("error: %v", err)
		}
		data, err := json.Marshal(canonical)
		if err != nil {
			return fmt.Sprintf("error: %v", err)
		}
		return string(data)
	}

	if reflected := reflect.ValueOf(value); reflected.Kind() == reflect.Slice {
		keys := make([]string, reflected.Len())
		for i := range keys {
			keys[i] = Key(reflected.Index(i).Interface())
		}
		slices.Sort(keys)
		data, _ := json.Marshal(keys)
		return string(data)
	}

	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Sprintf("%#v", value)
	}
	return string(data)
}

// SameState checks that the resource did not change between before and
// after.
func SameState[T any](before State[T], after State[T]) bool {
	if !before.Exists || !after.Exists {
		return before.Exists == after.Exists
	}
	return Key(before.Value) == Key(after.Value)
}

// Describe gives the state for a message, shortened.
func Describe[T any](state State[T]) string {
	if !state.Exists {
		return "nothing"
	}
	text := Key(state.Value)
	if len(text) > 300 {
		text = text[:300] + "..."
	}
	return text
}

// Same checks that got is expected (see [check.Same]); it is false if
// either is nil, as when there is nothing that got could be, such as the
// submodel without an element which did not exist.
func Same(expected types.IClass, got types.IClass) bool {
	return !isNil(expected) && !isNil(got) && check.Same(expected, got)
}

// SameExcept checks that after equals before except for the properties,
// given as the names of the JSON serialization, such as "assetInformation".
func SameExcept(before types.IClass, after types.IClass, properties ...string) bool {
	b, okB := canonicalOf(before)
	a, okA := canonicalOf(after)
	if !okB || !okA {
		return false
	}

	expected := maps.Clone(b)
	for _, property := range properties {
		if value, ok := a[property]; ok {
			expected[property] = value
		} else {
			delete(expected, property)
		}
	}
	return reflect.DeepEqual(expected, a)
}

// refersTo checks that the reference refers to the submodel with the
// identifier.
func refersTo(reference types.IReference, submodelIdentifier string) bool {
	keys := reference.Keys()
	return len(keys) > 0 && keys[0].Type() == types.KeyTypesSubmodel &&
		keys[0].Value() == submodelIdentifier
}

// RefersTo checks that the shell refers to the submodel: the first key of
// one of its references has the identifier.
func RefersTo(shell types.IAssetAdministrationShell, submodelIdentifier string) bool {
	if isNil(shell) {
		return false
	}
	for _, reference := range shell.Submodels() {
		if keys := reference.Keys(); len(keys) > 0 && keys[0].Value() == submodelIdentifier {
			return true
		}
	}
	return false
}

// ReferenceAdded checks that the shell after gained exactly the reference,
// and stayed as it was otherwise.
//
// Part 1 does not order the references to the submodels of a shell, so
// they are compared as a multiset.
func ReferenceAdded(
	before types.IAssetAdministrationShell,
	after types.IAssetAdministrationShell,
	reference types.IReference,
) bool {
	if isNil(before) || isNil(after) {
		return false
	}
	expected := append(slices.Clone(before.Submodels()), reference)
	return Key(after.Submodels()) == Key(expected) && SameExcept(before, after, "submodels")
}

// ReferenceRemoved checks that the shell after lost its references to the
// submodel, which the shell before had, and stayed as it was otherwise.
func ReferenceRemoved(
	before types.IAssetAdministrationShell,
	after types.IAssetAdministrationShell,
	submodelIdentifier string,
) bool {
	if isNil(before) || isNil(after) {
		return false
	}
	var kept []types.IReference
	for _, reference := range before.Submodels() {
		if !refersTo(reference, submodelIdentifier) {
			kept = append(kept, reference)
		}
	}
	return len(kept) < len(before.Submodels()) &&
		Key(after.Submodels()) == Key(kept) &&
		SameExcept(before, after, "submodels")
}

// Downloaded reads the whole download, and closes it; it passes err through,
// so that it wraps a call of the client:
//
//	snapshot.Downloaded(submodelrepository.GetFileByPath(ctx, server, id, path))
func Downloaded(download *client.Download, err error) ([]byte, error) {
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = download.Close()
	}()
	return io.ReadAll(download)
}

// Digest hashes the content from its current position to the end, and seeks
// back to the position, so that the content can still be uploaded.
func Digest(content io.ReadSeeker) ([sha256.Size]byte, error) {
	var digest [sha256.Size]byte
	start, err := content.Seek(0, io.SeekCurrent)
	if err != nil {
		return digest, err
	}
	hash := sha256.New()
	if _, err := io.Copy(hash, content); err != nil {
		return digest, err
	}
	if _, err := content.Seek(start, io.SeekStart); err != nil {
		return digest, err
	}
	copy(digest[:], hash.Sum(nil))
	return digest, nil
}

// HasDigest checks that the stored bytes hash to the digest.
func HasDigest(stored State[[]byte], digest [sha256.Size]byte) bool {
	return stored.Exists && sha256.Sum256(stored.Value) == digest
}

// isNil checks that value is nil, also if it is a nil pointer in an
// interface.
func isNil(value any) bool {
	if value == nil {
		return true
	}
	v := reflect.ValueOf(value)
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface, reflect.Map, reflect.Slice, reflect.Func:
		return v.IsNil()
	default:
		return false
	}
}
