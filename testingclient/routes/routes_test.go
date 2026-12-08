// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package routes_test

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/golden"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/valueonly"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/routes"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

const submodelID = "urn:example:submodel:1"

func property(idShort string, value string) *types.Property {
	p := types.NewProperty(types.DataTypeDefXSDInt)
	p.SetIDShort(new(idShort))
	p.SetValue(new(value))
	return p
}

func submodel() *types.Submodel {
	gearbox := types.NewSubmodelElementCollection()
	gearbox.SetIDShort(new("gearbox"))
	gearbox.SetValue([]types.ISubmodelElement{property("ratio", "3")})

	s := types.NewSubmodel(submodelID)
	s.SetIDShort(new("motor"))
	s.SetSubmodelElements([]types.ISubmodelElement{property("speed", "5"), gearbox})
	return s
}

func element(s types.ISubmodel, idShortPath string) types.IClass {
	var instance types.IClass = s
	for _, segment := range strings.Split(idShortPath, ".") {
		var children []types.ISubmodelElement
		if sm, ok := instance.(types.ISubmodel); ok {
			children = sm.SubmodelElements()
		} else {
			children = instance.(types.ISubmodelElementCollection).Value()
		}
		for _, child := range children {
			if *child.IDShort() == segment {
				instance = child
			}
		}
	}
	return instance
}

func reference(idShortPath *string) *types.Reference {
	keys := []types.IKey{types.NewKey(types.KeyTypesSubmodel, submodelID)}
	if idShortPath != nil {
		for _, segment := range strings.Split(*idShortPath, ".") {
			keys = append(keys, types.NewKey(types.KeyTypesSubmodelElement, segment))
		}
	}
	return types.NewReference(types.ReferenceTypesModelReference, keys)
}

func paths(idShortPath *string) []string {
	all := []string{"speed", "gearbox", "gearbox.ratio"}
	if idShortPath == nil {
		return all
	}
	return slices.DeleteFunc(all, func(path string) bool { return !strings.HasPrefix(path, *idShortPath) })
}

func metadata(instance types.IClass) types.IClass {
	switch casted := instance.(type) {
	case types.ISubmodel:
		m := types.NewSubmodelMetadata(casted.ID())
		m.SetIDShort(casted.IDShort())
		return m
	case types.IProperty:
		m := types.NewPropertyMetadata(casted.ValueType())
		m.SetIDShort(casted.IDShort())
		return m
	default:
		m := types.NewSubmodelElementCollectionMetadata()
		m.SetIDShort(casted.(types.ISubmodelElementCollection).IDShort())
		return m
	}
}

// faithful gives a reader which serves the views of the submodel correctly.
func faithful(s types.ISubmodel) routes.Reader {
	return func(_ context.Context, view routes.View, idShortPath *string) (any, error) {
		var instance types.IClass = s
		if idShortPath != nil {
			instance = element(s, *idShortPath)
		}
		switch view {
		case routes.Normal:
			return instance, nil
		case routes.Metadata:
			return metadata(instance), nil
		case routes.Value:
			return valueonly.Serialize(instance)
		case routes.Reference:
			return reference(idShortPath), nil
		default:
			return paths(idShortPath), nil
		}
	}
}

// breaking gives a reader which answers the view of the path with
// replacement, and as reader otherwise.
func breaking(
	reader routes.Reader, brokenView routes.View, brokenPath string, replacement func() (any, error),
) routes.Reader {
	return func(ctx context.Context, view routes.View, idShortPath *string) (any, error) {
		if view == brokenView && idShortPath != nil && *idShortPath == brokenPath {
			return replacement()
		}
		return reader(ctx, view, idShortPath)
	}
}

func forbidden() (any, error) {
	return nil, &client.HTTPError{StatusCode: http.StatusForbidden}
}

func disagreements(t *testing.T, all ...routes.Route) []string {
	t.Helper()
	got, err := routes.Disagreements(t.Context(), all)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func TestFaithfulRoutesAgree(t *testing.T) {
	got := disagreements(t,
		routes.Route{Name: "first", Read: faithful(submodel())},
		routes.Route{Name: "second", Read: faithful(submodel())},
	)
	if len(got) != 0 {
		t.Fatalf("expected no disagreements, but got: %q", got)
	}
}

func TestADeniedRoute(t *testing.T) {
	got := disagreements(t,
		routes.Route{Name: "first", Read: faithful(submodel())},
		routes.Route{Name: "superpath", Read: breaking(faithful(submodel()), routes.Normal, "gearbox.ratio", forbidden)},
	)
	if len(got) != 1 || !strings.Contains(got[0], "superpath gives 403") {
		t.Fatalf("expected one disagreement of the superpath with 403, but got: %q", got)
	}
}

func TestARouteWithAnotherContent(t *testing.T) {
	changed := submodel()
	element(changed, "speed").(*types.Property).SetValue(new("6"))

	got := disagreements(t,
		routes.Route{Name: "first", Read: faithful(submodel())},
		routes.Route{Name: "second", Read: faithful(changed)},
	)
	views := map[string]int{}
	for _, disagreement := range got {
		views[strings.SplitN(disagreement, " ", 2)[0]]++
	}
	if len(views) != 2 || views["normal"] != 2 || views["$value"] != 2 {
		t.Fatalf("expected two disagreements in the normal view and two in the values, but got: %q", got)
	}
}

func TestValuesWhichDoNotFollowFromTheNormalView(t *testing.T) {
	got := disagreements(t, routes.Route{
		Name: "first",
		Read: breaking(faithful(submodel()), routes.Value, "speed", func() (any, error) { return 7.0, nil }),
	})
	if len(got) != 1 || !strings.Contains(got[0], "does not follow from its normal view") {
		t.Fatalf("expected one value which does not follow from the normal view, but got: %q", got)
	}
}

func TestReferenceThroughTheShellMayStartWithTheShell(t *testing.T) {
	throughTheShell := func() (any, error) {
		keys := append([]types.IKey{
			types.NewKey(types.KeyTypesAssetAdministrationShell, "urn:example:aas:1"),
		}, reference(new("speed")).Keys()...)
		return types.NewReference(types.ReferenceTypesModelReference, keys), nil
	}
	got := disagreements(t,
		routes.Route{Name: "first", Read: faithful(submodel())},
		routes.Route{Name: "second", Read: breaking(faithful(submodel()), routes.Reference, "speed", throughTheShell)},
	)
	if len(got) != 0 {
		t.Fatalf("expected no disagreements, but got: %q", got)
	}
}

func TestMetadataWhichDoNotFollowFromTheNormalView(t *testing.T) {
	first := faithful(submodel())
	got := disagreements(t, routes.Route{
		Name: "first",
		Read: func(ctx context.Context, view routes.View, idShortPath *string) (any, error) {
			if view == routes.Metadata && idShortPath == nil {
				return types.NewSubmodelMetadata("urn:example:submodel:other"), nil
			}
			return first(ctx, view, idShortPath)
		},
	})
	if len(got) != 1 || !strings.Contains(got[0], "$metadata of the submodel") {
		t.Fatalf("expected the metadata not to follow from the normal view, but got: %q", got)
	}
}

func TestAViolationIsAnError(t *testing.T) {
	violation := &testingclient.ViolationError{Operation: "x", Violations: []string{"failed internally"}}
	_, err := routes.Disagreements(t.Context(), []routes.Route{
		{Name: "first", Read: faithful(submodel())},
		{Name: "second", Read: breaking(faithful(submodel()), routes.Path, "speed", func() (any, error) {
			return nil, violation
		})},
	})
	if !errors.Is(err, violation) {
		t.Fatalf("expected the violation as the error, but got: %v", err)
	}
}

func TestToSubmodel(t *testing.T) {
	submodelRepository, _ := golden.NewServer()
	if got := routes.ToSubmodel(submodelRepository, submodelID, nil, ""); len(got) != 2 {
		t.Fatalf("expected the two routes of the Submodel Repository, but got %d", len(got))
	}

	aasRepository, transport := golden.NewServer(golden.Respond(t, submodel(), http.StatusOK))
	all := routes.ToSubmodel(submodelRepository, submodelID, &aasRepository, "urn:example:aas:1")
	if len(all) != 5 {
		t.Fatalf("expected five routes, but got %d", len(all))
	}

	// The Submodel API through the superpath reads at the endpoint of the
	// submodel below the endpoint of the shell.
	last := all[len(all)-1]
	if _, err := last.Read(t.Context(), routes.Normal, nil); err != nil {
		t.Fatal(err)
	}
	want := golden.BaseURL + "/shells/dXJuOmV4YW1wbGU6YWFzOjE/submodels/dXJuOmV4YW1wbGU6c3VibW9kZWw6MQ"
	if got := transport.Exchanges()[0].Request.URL.String(); got != want {
		t.Fatalf("expected the request to %s, but got %s", want, got)
	}
}
