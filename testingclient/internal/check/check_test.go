// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package check

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/golden"
	"github.com/eclipse-aascw/aas-client3.2-golang/submodelrepository"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

const submodelID = "urn:example:submodel:1"

func property(idShort string) *types.Property {
	p := types.NewProperty(types.DataTypeDefXSDInt)
	if idShort != "" {
		p.SetIDShort(new(idShort))
	}
	return p
}

func TestSameIgnoresTheOrderOfACollection(t *testing.T) {
	collection := func(idShorts ...string) *types.SubmodelElementCollection {
		c := types.NewSubmodelElementCollection()
		c.SetIDShort(new("motor"))
		var elements []types.ISubmodelElement
		for _, idShort := range idShorts {
			elements = append(elements, property(idShort))
		}
		c.SetValue(elements)
		return c
	}

	if !Same(collection("a", "b"), collection("b", "a")) {
		t.Error("expected the collections to be the same regardless of the order")
	}
	if Same(collection("a", "b"), collection("a", "c")) {
		t.Error("expected different collections to differ")
	}
}

func TestSameKeepsTheOrderOfAList(t *testing.T) {
	list := func(values ...string) *types.SubmodelElementList {
		l := types.NewSubmodelElementList(types.AASSubmodelElementsProperty)
		l.SetIDShort(new("readings"))
		var elements []types.ISubmodelElement
		for _, value := range values {
			p := property("")
			p.SetValue(new(value))
			elements = append(elements, p)
		}
		l.SetValue(elements)
		return l
	}

	if !Same(list("1", "2"), list("1", "2")) {
		t.Error("expected the same lists to be the same")
	}
	if Same(list("1", "2"), list("2", "1")) {
		t.Error("expected the order of a list to matter")
	}
}

func TestSameTakesTheDefaultsAsUnset(t *testing.T) {
	submodel := func(
		kind *types.ModellingKind, orderRelevant *bool,
		qualifierKind *types.QualifierKind, extensionValueType *types.DataTypeDefXSD,
	) *types.Submodel {
		s := types.NewSubmodel("urn:example:sm:1")
		s.SetKind(kind)

		extension := types.NewExtension("note")
		extension.SetValueType(extensionValueType)
		s.SetExtensions([]types.IExtension{extension})

		qualifier := types.NewQualifier("q", types.DataTypeDefXSDInt)
		qualifier.SetKind(qualifierKind)
		s.SetQualifiers([]types.IQualifier{qualifier})

		readings := types.NewSubmodelElementList(types.AASSubmodelElementsProperty)
		readings.SetIDShort(new("readings"))
		readings.SetOrderRelevant(orderRelevant)
		readings.SetValueTypeListElement(new(types.DataTypeDefXSDInt))
		s.SetSubmodelElements([]types.ISubmodelElement{readings})
		return s
	}

	unset := submodel(nil, nil, nil, nil)
	defaults := submodel(
		new(types.ModellingKindInstance), new(true),
		new(types.QualifierKindConceptQualifier), new(types.DataTypeDefXSDString),
	)
	if !Same(unset, defaults) || !Same(defaults, unset) {
		t.Error("expected the defaults to be the same as unset")
	}

	// A value other than the default is a difference.
	if Same(unset, submodel(new(types.ModellingKindTemplate), nil, nil, nil)) {
		t.Error("expected the kind Template to differ")
	}
	if Same(unset, submodel(nil, new(false), nil, nil)) {
		t.Error("expected orderRelevant false to differ")
	}

	// The comparison does not change the instances.
	if unset.Kind() != nil ||
		unset.SubmodelElements()[0].(*types.SubmodelElementList).OrderRelevant() != nil {
		t.Error("expected the comparison to leave the instances as they were")
	}
}

func TestPaths(t *testing.T) {
	if got := Segments("motor.readings[1].value"); !slices.Equal(got, []string{"motor", "readings", "1", "value"}) {
		t.Errorf("unexpected segments: %q", got)
	}
	if last, ok := LastIDShort("motor.speed"); !ok || last != "speed" {
		t.Errorf("unexpected last ID-short: %q, %v", last, ok)
	}
	if last, ok := LastIDShort("motor"); !ok || last != "motor" {
		t.Errorf("unexpected last ID-short: %q, %v", last, ok)
	}
	if _, ok := LastIDShort("motor.list[0]"); ok {
		t.Error("expected no ID-short at the end of an index")
	}

	for _, c := range []struct {
		path, base string
		want       bool
	}{
		{"motor.speed", "motor", true},
		{"motor", "motor", true},
		{"readings[0]", "readings", true},
		{"motorbike", "motor", false},
	} {
		if IsWithin(c.path, c.base) != c.want {
			t.Errorf("IsWithin(%q, %q) is not %v", c.path, c.base, c.want)
		}
	}

	core := new(types.LevelCore)
	for _, c := range []struct {
		paths []string
		base  *string
		want  bool
	}{
		{[]string{"motor", "speed"}, nil, true},
		{[]string{"motor", "motor.speed"}, nil, false},
		{[]string{"motor", "motor.speed", "motor.list"}, new("motor"), true},
		{[]string{"motor.list[0]"}, new("motor"), false},
	} {
		if RespectsLevelOfPaths(core, c.paths, c.base) != c.want {
			t.Errorf("RespectsLevelOfPaths(core, %q, %v) is not %v", c.paths, c.base, c.want)
		}
	}
}

func TestParseDateTimeUTC(t *testing.T) {
	for text, want := range map[string]time.Time{
		"2026-01-01T00:00:00.1234567Z": time.Date(2026, 1, 1, 0, 0, 0, 123456700, time.UTC),
		"2026-01-01T00:00:00-00:00":    time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		"2026-12-31T24:00:00Z":         time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC),
	} {
		got, ok := ParseDateTimeUTC(text)
		if !ok || !got.Equal(want) {
			t.Errorf("ParseDateTimeUTC(%q) gave %v, %v; want %v", text, got, ok, want)
		}
	}
	for _, text := range []string{"2026-01-01T01:00:00+01:00", "2026-01-01T00:00:00", "yesterday"} {
		if _, ok := ParseDateTimeUTC(text); ok {
			t.Errorf("expected %q to be refused", text)
		}
	}
}

// violation asserts that err is a violation which mentions text.
func violation(t *testing.T, err error, text string) *testingclient.ViolationError {
	t.Helper()
	var v *testingclient.ViolationError
	if !errors.As(err, &v) {
		t.Fatalf("expected a violation, but got: %v", err)
	}
	if !strings.Contains(v.Error(), text) {
		t.Fatalf("expected the violation to mention %q, but got: %v", text, v)
	}
	return v
}

func TestNotImplementedWithinADeclaredProfile(t *testing.T) {
	server, transport := golden.NewServer(
		golden.Response{StatusCode: http.StatusNotImplemented},
		golden.JSON(http.StatusOK, []byte(
			`{"profiles": ["https://admin-shell.io/aas/API/3/2/SubmodelRepositoryServiceSpecification/SSP-001"]}`,
		)),
	)
	c := Begin(t.Context(), server, "submodelrepository.GetSubmodelByID")
	_, err := Do(c, func(s client.Server) (types.ISubmodel, error) {
		return submodelrepository.GetSubmodelByID(t.Context(), s, submodelID, nil)
	}, nil)
	violation(t, err, "declares a service profile")
	if len(transport.Exchanges()) != 2 {
		t.Fatalf("expected the description to be asked for, but got %d exchanges", len(transport.Exchanges()))
	}
}

// shortTransport answers with a body shorter than its Content-Length, which
// a real connection would refuse, but a transport of the user might not.
type shortTransport struct{}

func (shortTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	return &http.Response{
		StatusCode:    http.StatusOK,
		Header:        http.Header{"Content-Type": {"application/pdf"}},
		Body:          io.NopCloser(bytes.NewReader([]byte("%PDF"))),
		ContentLength: 10,
		Request:       request,
	}, nil
}

func TestDownloadShorterThanItsContentLength(t *testing.T) {
	server := client.Server{HTTPClient: &http.Client{Transport: shortTransport{}}, BaseURL: golden.BaseURL}

	c := Begin(t.Context(), server, "submodelrepository.GetFileByPath")
	c.Download()
	download, err := Do(c, func(s client.Server) (*client.Download, error) {
		return submodelrepository.GetFileByPath(t.Context(), s, submodelID, "manual")
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = download.Close() }()

	_, err = io.ReadAll(download)
	violation(t, err, "Content-Length")
}

func TestArgumentChangedByTheCall(t *testing.T) {
	server, _ := golden.NewServer(golden.NoContent())
	submodel := types.NewSubmodel(submodelID)

	c := Begin(t.Context(), server, "submodelrepository.PatchSubmodelByID")
	Freeze(c, "submodel", types.ISubmodel(submodel))
	err := DoNone(c, func(s client.Server) error {
		submodel.SetIDShort(new("changed"))
		return submodelrepository.PatchSubmodelByID(t.Context(), s, submodelID, submodel)
	}, nil)
	violation(t, err, "changed the argument submodel")
}

func TestPreconditionStopsTheCall(t *testing.T) {
	server, transport := golden.NewServer()
	c := Begin(t.Context(), server, "submodelrepository.GetSubmodelByID")
	c.Identifier("submodelIdentifier", "")
	_, err := Do(c, func(s client.Server) (types.ISubmodel, error) {
		return submodelrepository.GetSubmodelByID(t.Context(), s, "", nil)
	}, nil)
	violation(t, err, "precondition: the argument submodelIdentifier must not be empty")
	if len(transport.Exchanges()) != 0 {
		t.Fatal("expected no request after a violated precondition")
	}
}

func TestPanicInACheckIsAViolation(t *testing.T) {
	server, _ := golden.NewServer(golden.NoContent())
	c := Begin(t.Context(), server, "submodelrepository.DeleteSubmodelByID")
	err := DoNone(c, func(s client.Server) error {
		return submodelrepository.DeleteSubmodelByID(t.Context(), s, submodelID)
	}, func(*Exchange) {
		var nothing types.ISubmodel
		_ = nothing.ID()
	})
	violation(t, err, "could not be checked")
}

func TestRecordAroundTheTestingClient(t *testing.T) {
	server, _ := golden.NewServer(golden.NoContent())
	recorded, exchanges := Record(server, "sequential.DeleteSubmodelByID")

	c := Begin(t.Context(), recorded, "submodelrepository.DeleteSubmodelByID")
	err := DoNone(c, func(s client.Server) error {
		return submodelrepository.DeleteSubmodelByID(t.Context(), s, submodelID)
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := exchanges(); len(got) != 1 || got[0].StatusCode != http.StatusNoContent {
		t.Fatalf("expected the 204 to be recorded, but got %v", got)
	}
}
