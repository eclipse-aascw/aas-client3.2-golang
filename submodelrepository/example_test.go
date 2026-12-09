// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package submodelrepository_test

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/submodelrepository"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// This is the example of the README: create a submodel, read one of its
// values, and list all the submodels page by page. It runs against a fake
// server; use the base URL of your server instead of fake.URL.
func Example() {
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost:
			w.WriteHeader(http.StatusCreated)
			_, _ = io.Copy(w, r.Body)
		case strings.HasSuffix(r.URL.Path, "/$value"):
			fmt.Fprint(w, `"5000"`)
		default:
			fmt.Fprint(w, `{"result": [{"id": "https://example.com/ids/sm/appetizer", "modelType": "Submodel"}],
				"paging_metadata": {}}`)
		}
	}))
	defer fake.Close()

	ctx := context.Background()
	server := client.Server{
		HTTPClient: http.DefaultClient,
		BaseURL:    fake.URL,
	}

	speed := types.NewProperty(types.DataTypeDefXSDInt)
	speed.SetIDShort(new("MaxRotationSpeed"))
	speed.SetValue(new("5000"))

	submodel := types.NewSubmodel("https://example.com/ids/sm/appetizer")
	submodel.SetSubmodelElements([]types.ISubmodelElement{speed})

	if _, err := submodelrepository.PostSubmodel(ctx, server, submodel); err != nil {
		log.Fatal(err)
	}

	speedValue, err := submodelrepository.GetSubmodelElementByPathValueOnly(
		ctx, server, submodel.ID(), "MaxRotationSpeed", nil,
	)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(speedValue)
	// Prints: 5000

	pages := client.All(func(cursor *string) (types.IGetSubmodelsResult, error) {
		return submodelrepository.GetAllSubmodels(
			ctx, server, &submodelrepository.GetAllSubmodelsOptions{Cursor: cursor},
		)
	})
	for aSubmodel, err := range pages {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(aSubmodel.ID())
	}
	// Output:
	// 5000
	// https://example.com/ids/sm/appetizer
}

// TestExampleIsTheReadme checks that the example of the README is Example, so
// that go test runs it without a server.
func TestExampleIsTheReadme(t *testing.T) {
	readme, err := os.ReadFile("../README.md")
	if err != nil {
		t.Fatal(err)
	}
	match := regexp.MustCompile("(?s)```go\n.*?\nfunc main\\(\\) \\{\n(.*?\n)\\}\n```").FindSubmatch(readme)
	if match == nil {
		t.Fatal("Expected a Go example with a func main in the README")
	}
	body := strings.Replace(string(match[1]), `"http://localhost:5005"`, "fake.URL", 1)

	source, err := os.ReadFile("example_test.go")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(source), "\tdefer fake.Close()\n\n"+body+"\t// Output:\n") {
		t.Fatalf("Expected the body of Example to be the example of the README:\n%s", body)
	}
}
