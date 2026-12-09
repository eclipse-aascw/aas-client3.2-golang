// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

// Runner starts the servers with Docker Compose, runs the live tests, and
// stops the servers.
//
// It is the counterpart of dev/dev_scripts/run_live_tests.py of
// aas-client3.2-python, with the same Compose files (in livetests/docker),
// options and environment variables. Run it from the repository:
//
//	go run ./internal/livetests/runner [flags] [-- arguments of go test]
//
// Choose the target, the server under test, with -target:
//
//   - basyx-go, the Eclipse BaSyx Go components, which implement the API
//     version 3.2, one service per API (default),
//   - faaast-3.1, FA³ST Service of Fraunhofer IOSB, which implements the API
//     version 3.1, all the APIs in one service,
//   - aasx-server-3.1, the Eclipse AASX Server, which implements the API
//     version 3.1, all the APIs in one service, and
//   - basyx-go-oidc, the Submodel Repository of BaSyx Go with access control,
//     behind a reverse proxy, with Keycloak as the identity provider, for the
//     tests of authentication (livetests/oidc_test.go), which only run
//     against this target.
//
// The tests of the APIs which a target does not serve are skipped, and so are
// the tests of the features which are newer than the version of the API which
// the target implements. The known bugs of the target are expected failures.
package main

import (
	"crypto/rand"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"time"
)

// urlVariables are the environment variables with the base URLs of the
// services, as the live tests read them.
var urlVariables = []string{
	"AAS_CLIENT3_2_LIVE_AAS_REPOSITORY_URL",
	"AAS_CLIENT3_2_LIVE_SUBMODEL_REPOSITORY_URL",
	"AAS_CLIENT3_2_LIVE_CONCEPT_DESCRIPTION_REPOSITORY_URL",
	"AAS_CLIENT3_2_LIVE_AAS_REGISTRY_URL",
	"AAS_CLIENT3_2_LIVE_SUBMODEL_REGISTRY_URL",
	"AAS_CLIENT3_2_LIVE_DISCOVERY_URL",
	"AAS_CLIENT3_2_LIVE_AASX_FILE_SERVER_URL",
	"AAS_CLIENT3_2_LIVE_AAS_ENVIRONMENT_URL",
}

// oidcVariables are the environment variables of the setup with an identity
// provider, as the live tests read them.
var oidcVariables = []string{
	"AAS_CLIENT3_2_LIVE_OIDC_SUBMODEL_REPOSITORY_URL",
	"AAS_CLIENT3_2_LIVE_OIDC_TOKEN_URL",
	"AAS_CLIENT3_2_LIVE_OIDC_CLIENT_ID",
	"AAS_CLIENT3_2_LIVE_OIDC_CLIENT_SECRET",
	"AAS_CLIENT3_2_LIVE_OIDC_EXTERNAL_URL",
}

// service is an API of the setup: the environment variable with the port of
// its server for Compose, the environment variable with its base URL for the
// tests, the path of the base URL, and the path which answers 200 once the
// server is ready, or "" if another API of the same server is waited for.
type service struct {
	name         string
	portVariable string
	port         *int
	urlVariable  string
	basePath     string
	readyPath    string
}

// interrupted receives Ctrl+C, which stops go test (in the same process
// group) but not the runner, so that the runner still stops the servers.
var interrupted = make(chan os.Signal, 1)

func main() {
	code, err := run()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Exit(code)
}

func run() (int, error) {
	targetFlag := flag.String("target", "basyx-go",
		"Target, the server under test: basyx-go, faaast-3.1, aasx-server-3.1 or basyx-go-oidc")
	faaastPort := flag.Int("faaast_port", 5020, "Port on the host where FA³ST Service is served")
	aasxServerPort := flag.Int("aasx_server_port", 5030, "Port on the host where the AASX Server is served")
	port := flag.Int("port", 5004, "Port on the host where the AAS Repository of BaSyx Go is served")
	submodelRepositoryPort := flag.Int("submodel_repository_port", 5005,
		"Port on the host where the Submodel Repository is served")
	conceptDescriptionRepositoryPort := flag.Int("concept_description_repository_port", 5006,
		"Port on the host where the Concept Description Repository is served")
	aasRegistryPort := flag.Int("aas_registry_port", 5007, "Port on the host where the AAS Registry is served")
	submodelRegistryPort := flag.Int("submodel_registry_port", 5008,
		"Port on the host where the Submodel Registry is served")
	discoveryPort := flag.Int("discovery_port", 5009, "Port on the host where the Discovery is served")
	aasxFileServerPort := flag.Int("aasx_file_server_port", 5010,
		"Port on the host where the AASX File Server is served")
	aasEnvironmentPort := flag.Int("aas_environment_port", 5011,
		"Port on the host where the AAS Environment is served")
	oidcProxyPort := flag.Int("oidc_proxy_port", 5012,
		"Port on the host where the proxy serves the Submodel Repository of basyx-go-oidc")
	oidcExternalPort := flag.Int("oidc_external_port", 5013,
		"Port on the host where the proxy serves the external file of basyx-go-oidc")
	keycloakPort := flag.Int("keycloak_port", 5014, "Port on the host where Keycloak of basyx-go-oidc is served")
	keep := flag.Bool("keep", false, "Keep the servers running after the tests, for example, for debugging")
	timeout := flag.Duration("timeout", 180*time.Second, "How long to wait for the servers to become ready")
	flag.Parse()
	signal.Notify(interrupted, os.Interrupt)

	repoRoot, err := findRepoRoot()
	if err != nil {
		return 0, err
	}
	dockerDir := filepath.Join(repoRoot, "livetests", "docker")

	env := os.Environ()
	env = append(env, "AAS_CLIENT3_2_LIVE_TARGET="+*targetFlag)
	// The variables appended last win, so the base URLs of the environment
	// are cleared first, and only the ones of the target are set.
	for _, variable := range append(urlVariables, oidcVariables...) {
		env = append(env, variable+"=")
	}

	var composeFile string
	var services []service
	switch *targetFlag {
	case "basyx-go":
		composeFile = filepath.Join(dockerDir, "docker-compose.yml")
		services = []service{
			{"AAS Repository", "AAS_REPOSITORY_PORT", port,
				"AAS_CLIENT3_2_LIVE_AAS_REPOSITORY_URL", "", "/shells?limit=1"},
			{"Submodel Repository", "SUBMODEL_REPOSITORY_PORT", submodelRepositoryPort,
				"AAS_CLIENT3_2_LIVE_SUBMODEL_REPOSITORY_URL", "", "/submodels?limit=1"},
			{"Concept Description Repository", "CONCEPT_DESCRIPTION_REPOSITORY_PORT",
				conceptDescriptionRepositoryPort,
				"AAS_CLIENT3_2_LIVE_CONCEPT_DESCRIPTION_REPOSITORY_URL", "", "/concept-descriptions?limit=1"},
			{"AAS Registry", "AAS_REGISTRY_PORT", aasRegistryPort,
				"AAS_CLIENT3_2_LIVE_AAS_REGISTRY_URL", "", "/shell-descriptors?limit=1"},
			{"Submodel Registry", "SUBMODEL_REGISTRY_PORT", submodelRegistryPort,
				"AAS_CLIENT3_2_LIVE_SUBMODEL_REGISTRY_URL", "", "/submodel-descriptors?limit=1"},
			{"Discovery", "DISCOVERY_PORT", discoveryPort,
				"AAS_CLIENT3_2_LIVE_DISCOVERY_URL", "", "/lookup/shells?limit=1"},
			{"AASX File Server", "AASX_FILE_SERVER_PORT", aasxFileServerPort,
				"AAS_CLIENT3_2_LIVE_AASX_FILE_SERVER_URL", "", "/packages?limit=1"},
			{"AAS Environment", "AAS_ENVIRONMENT_PORT", aasEnvironmentPort,
				"AAS_CLIENT3_2_LIVE_AAS_ENVIRONMENT_URL", "", "/description"},
		}
	case "faaast-3.1":
		composeFile = filepath.Join(dockerDir, "docker-compose.faaast.yml")
		// NOTE (mristin):
		// FA³ST Service announces the profiles of the registries and of
		// the AASX File Server in its description, but does not serve their
		// paths ("no matching request mapper found"), so we do not test them.
		services = singleService("FA³ST Service", "FAAAST_PORT", faaastPort, "/api/v3.1", []string{
			"AAS_CLIENT3_2_LIVE_AAS_REPOSITORY_URL",
			"AAS_CLIENT3_2_LIVE_SUBMODEL_REPOSITORY_URL",
			"AAS_CLIENT3_2_LIVE_CONCEPT_DESCRIPTION_REPOSITORY_URL",
			"AAS_CLIENT3_2_LIVE_DISCOVERY_URL",
			"AAS_CLIENT3_2_LIVE_AAS_ENVIRONMENT_URL",
		})
	case "aasx-server-3.1":
		composeFile = filepath.Join(dockerDir, "docker-compose.aasx-server.yml")
		services = singleService("the AASX Server", "AASX_SERVER_PORT", aasxServerPort, "", urlVariables)
	case "basyx-go-oidc":
		composeFile = filepath.Join(dockerDir, "docker-compose.oidc.yml")
		services = []service{
			{"the Submodel Repository behind the proxy", "OIDC_PROXY_PORT", oidcProxyPort,
				"AAS_CLIENT3_2_LIVE_OIDC_SUBMODEL_REPOSITORY_URL", "", "/description"},
		}
		// NOTE: A throwaway secret of the client in Keycloak, generated on
		// every start, so that none is in the repository.
		env = append(env,
			fmt.Sprintf("OIDC_EXTERNAL_PORT=%d", *oidcExternalPort),
			fmt.Sprintf("KEYCLOAK_PORT=%d", *keycloakPort),
			"AAS_CLIENT3_2_LIVE_OIDC_CLIENT_SECRET="+rand.Text(),
			"AAS_CLIENT3_2_LIVE_OIDC_CLIENT_ID=aas-client-live-tests",
			fmt.Sprintf("AAS_CLIENT3_2_LIVE_OIDC_TOKEN_URL=http://localhost:%d"+
				"/realms/aas-client-live-tests/protocol/openid-connect/token", *keycloakPort),
			fmt.Sprintf("AAS_CLIENT3_2_LIVE_OIDC_EXTERNAL_URL=http://localhost:%d", *oidcExternalPort),
		)
	default:
		return 0, fmt.Errorf("unknown target %q", *targetFlag)
	}

	for _, aService := range services {
		env = append(env, fmt.Sprintf("%s=%d", aService.portVariable, *aService.port))
	}

	compose := func(args ...string) *exec.Cmd {
		cmd := exec.Command("docker", append([]string{"compose", "--file", composeFile}, args...)...)
		cmd.Env = env
		cmd.Dir = repoRoot
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		return cmd
	}

	fmt.Printf("Starting %s...\n", *targetFlag)
	if err := compose("up", "--detach").Run(); err != nil {
		return 0, fmt.Errorf("starting the servers: %w", err)
	}
	defer func() {
		if *keep {
			// NOTE: Compose needs the secret of basyx-go-oidc also for down,
			// but any value will do.
			fmt.Printf(
				"Keeping the servers running; stop them with: "+
					"AAS_CLIENT3_2_LIVE_OIDC_CLIENT_SECRET=- docker compose --file %s down --volumes\n",
				composeFile,
			)
			return
		}
		fmt.Println("Stopping the servers...")
		_ = compose("down", "--volumes").Run()
	}()

	for _, aService := range services {
		if aService.readyPath == "" {
			continue
		}
		baseURL := fmt.Sprintf("http://localhost:%d", *aService.port)
		fmt.Printf("Waiting for %s at %s...\n", aService.name, baseURL)
		if err := waitUntilReady(baseURL+aService.readyPath, *timeout); err != nil {
			_ = compose("logs", "--tail", "100").Run()
			return 0, err
		}
	}
	for _, aService := range services {
		env = append(env, fmt.Sprintf(
			"%s=http://localhost:%d%s", aService.urlVariable, *aService.port, aService.basePath))
	}

	fmt.Printf("Running the live tests against %s...\n", *targetFlag)
	test := exec.Command("go", append([]string{"test", "-count=1", "-v", "./livetests/..."}, flag.Args()...)...)
	test.Env = env
	test.Dir = repoRoot
	test.Stdout = os.Stdout
	test.Stderr = os.Stderr
	if err := test.Run(); err != nil {
		var exitError *exec.ExitError
		if errors.As(err, &exitError) {
			return exitError.ExitCode(), nil
		}
		return 0, err
	}
	return 0, nil
}

// singleService describes a server which serves all its APIs, those of
// urlVariables, in one service under basePath; the tests of the other APIs are
// skipped.
func singleService(name, portVariable string, port *int, basePath string, variables []string) []service {
	var result []service
	for i, variable := range variables {
		readyPath := ""
		if i == 0 {
			readyPath = basePath + "/description"
		}
		result = append(result, service{name, portVariable, port, variable, basePath, readyPath})
	}
	return result
}

// waitUntilReady polls url until the server responds with 200.
func waitUntilReady(url string, timeout time.Duration) error {
	httpClient := &http.Client{Timeout: 5 * time.Second}
	deadline := time.Now().Add(timeout)
	lastProblem := "no attempt yet"
	for time.Now().Before(deadline) {
		response, err := httpClient.Get(url)
		if err == nil {
			_ = response.Body.Close()
			if response.StatusCode == http.StatusOK {
				return nil
			}
			lastProblem = fmt.Sprintf("status code %d", response.StatusCode)
		} else {
			lastProblem = err.Error()
		}
		select {
		case <-interrupted:
			return errors.New("interrupted")
		case <-time.After(time.Second):
		}
	}
	return fmt.Errorf("the server at %s was not ready after %s: %s", url, timeout, lastProblem)
}

// findRepoRoot gives the directory of go.mod, looking up from the current
// directory.
func findRepoRoot() (string, error) {
	directory, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(directory, "go.mod")); err == nil {
			return directory, nil
		}
		parent := filepath.Dir(directory)
		if parent == directory {
			return "", errors.New("run the runner from within the repository: go.mod not found")
		}
		directory = parent
	}
}
