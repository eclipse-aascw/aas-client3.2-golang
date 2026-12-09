// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package livetests

// Run the examples of the README against the live servers.
//
// The examples address the servers at the default ports of the live tests on
// localhost, as a reader would run them. We replace these addresses with the
// base URLs from the environment, so that the examples also run against other
// servers. Each example is a whole program, which we run with go run in a
// module of its own that uses this repository.

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/submodelrepository"
)

// gettingStartedAddresses are the addresses in the examples, mapped to the
// environment variables of their servers.
var gettingStartedAddresses = map[string]string{
	"http://localhost:5004": aasRepositoryURLVariable,
	"http://localhost:5005": submodelRepositoryURLVariable,
	"http://localhost:5006": conceptDescriptionRepositoryURLVariable,
	"http://localhost:5007": aasRegistryURLVariable,
	"http://localhost:5008": submodelRegistryURLVariable,
	"http://localhost:5009": discoveryURLVariable,
	"http://localhost:5010": aasxFileServerURLVariable,
	"http://localhost:5011": aasEnvironmentURLVariable,
}

// gettingStartedSubmodels are the identifiers of the submodels which the
// examples create. We delete them before and after the run, so that the
// examples also run against servers which they already ran against.
var gettingStartedSubmodels = []string{"https://example.com/ids/sm/appetizer"}

// gettingStartedExample matches a Go code block of the README.
var gettingStartedExample = regexp.MustCompile("(?s)```go\n(.*?)```")

func gettingStartedDeleteSubmodels(t *testing.T, server client.Server) {
	t.Helper()
	for _, identifier := range gettingStartedSubmodels {
		// t.Context() is already canceled when the cleanups run.
		err := submodelrepository.DeleteSubmodelByID(context.Background(), server, identifier)
		if err != nil && !errors.Is(err, client.ErrNotFound) {
			t.Error(err)
		}
	}
}

func TestGettingStarted_Examples(t *testing.T) {
	var missing []string
	replacements := make([]string, 0, 2*len(gettingStartedAddresses))
	for address, variable := range gettingStartedAddresses {
		baseURL := strings.TrimSpace(os.Getenv(variable))
		if baseURL == "" {
			missing = append(missing, variable)
		}
		replacements = append(replacements, address, strings.TrimRight(baseURL, "/"))
	}
	if len(missing) > 0 {
		t.Skipf("The environment variables with the base URLs are not set: %v", missing)
	}

	server := serverFromEnvironment(t, submodelRepositoryURLVariable)
	gettingStartedDeleteSubmodels(t, server)
	t.Cleanup(func() { gettingStartedDeleteSubmodels(t, server) })

	repoRoot, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	readme, err := os.ReadFile(filepath.Join(repoRoot, "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	goSum, err := os.ReadFile(filepath.Join(repoRoot, "go.sum"))
	if err != nil {
		t.Fatal(err)
	}
	coreVersion := gettingStartedCoreVersion(t, repoRoot)

	examples := gettingStartedExample.FindAllStringSubmatch(string(readme), -1)
	if len(examples) == 0 {
		t.Fatal("Expected at least one Go example in the README")
	}

	replacer := strings.NewReplacer(replacements...)
	for i, example := range examples {
		directory := t.TempDir()
		files := map[string]string{
			"main.go": replacer.Replace(example[1]),
			"go.mod": "module example\n\ngo 1.26.0\n\n" +
				"require (\n" +
				"\tgithub.com/eclipse-aascw/aas-client3.2-golang v0.0.0\n" +
				"\tgithub.com/eclipse-aascw/aas-core3.2-golang " + coreVersion + "\n" +
				")\n\n" +
				"replace github.com/eclipse-aascw/aas-client3.2-golang => " + repoRoot + "\n",
			"go.sum": string(goSum),
		}
		for name, content := range files {
			if err := os.WriteFile(filepath.Join(directory, name), []byte(content), 0o644); err != nil {
				t.Fatal(err)
			}
		}

		command := exec.CommandContext(t.Context(), "go", "run", ".")
		command.Dir = directory
		command.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=-mod=mod")
		if output, err := command.CombinedOutput(); err != nil {
			t.Errorf("The example %d of the README failed: %v\n%s", i+1, err, output)
		}
	}
}

// gettingStartedCoreVersion gives the version of aas-core3.2-golang which
// go.mod of the repository requires.
func gettingStartedCoreVersion(t *testing.T, repoRoot string) string {
	t.Helper()
	goMod, err := os.ReadFile(filepath.Join(repoRoot, "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	match := regexp.MustCompile(`github\.com/eclipse-aascw/aas-core3\.2-golang (\S+)`).FindSubmatch(goMod)
	if match == nil {
		t.Fatal("Expected aas-core3.2-golang in go.mod")
	}
	return string(match[1])
}
