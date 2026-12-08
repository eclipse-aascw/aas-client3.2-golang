// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package snapshot

import (
	"fmt"
	"slices"

	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/internal/progress"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// Sent gives the identifiers of the identifiables sent in a bulk request,
// and those which a successful request stores, by identifier. The
// identifiers which the request mentions more than once are left out of the
// latter, since Part 2 does not say which item wins.
func Sent[T interface {
	types.IClass
	ID() string
}](identifiables []T) (identifiers []string, stored map[string]types.IClass) {
	counts := map[string]int{}
	for _, identifiable := range identifiables {
		if !isNil(identifiable) {
			counts[identifiable.ID()]++
		}
	}
	stored = map[string]types.IClass{}
	for _, identifiable := range identifiables {
		if isNil(identifiable) {
			continue
		}
		if counts[identifiable.ID()] == 1 {
			stored[identifiable.ID()] = identifiable
		}
		if !slices.Contains(identifiers, identifiable.ID()) {
			identifiers = append(identifiers, identifiable.ID())
		}
	}
	return identifiers, stored
}

// Deleted gives the identifiers, and nil for each, as a successful bulk
// request which deletes them leaves them.
func Deleted(identifiers []string) ([]string, map[string]types.IClass) {
	stored := map[string]types.IClass{}
	for _, identifier := range identifiers {
		stored[identifier] = nil
	}
	return identifiers, stored
}

// BulkEffect reads the resources with the identifiers, which an asynchronous
// bulk request changes, and gives its effect: if the request succeeded, the
// server stores every resource of stored as sent, or does not find it if it
// is nil, as after a deletion; if the request failed, all the resources
// stay as they were now.
func BulkEffect(
	fetch func(identifier string) (types.IClass, error),
	identifiers []string,
	stored map[string]types.IClass,
) (progress.Effect, error) {
	read := func(identifier string) (State[types.IClass], error) {
		return Read(func() (types.IClass, error) { return fetch(identifier) })
	}

	before := map[string]State[types.IClass]{}
	for _, identifier := range identifiers {
		state, err := read(identifier)
		if err != nil {
			return progress.Effect{}, err
		}
		before[identifier] = state
	}

	return progress.Effect{
		Succeeded: func() (string, error) {
			for _, identifier := range identifiers {
				expected, ok := stored[identifier]
				if !ok {
					continue
				}
				after, err := read(identifier)
				if err != nil {
					return "", err
				}
				if isNil(expected) {
					if after.Exists {
						return fmt.Sprintf("the deleted resource %q is still there", identifier), nil
					}
				} else if !after.Exists || !Same(expected, after.Value) {
					return fmt.Sprintf("the server does not store the resource %q as sent: expected %s, got %s",
						identifier, Key(expected), Describe(after)), nil
				}
			}
			return "", nil
		},
		Failed: func() (string, error) {
			for _, identifier := range identifiers {
				after, err := read(identifier)
				if err != nil {
					return "", err
				}
				if !SameState(before[identifier], after) {
					return fmt.Sprintf("the resource %q changed from %s to %s",
						identifier, Describe(before[identifier]), Describe(after)), nil
				}
			}
			return "", nil
		},
	}, nil
}
