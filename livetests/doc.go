// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

// Package livetests runs the client against real servers.
//
// The tests are skipped unless the environment variables with the base URLs of
// the servers are set, the same as for aas-client3.2-python, such as
// AAS_CLIENT3_2_LIVE_SUBMODEL_REPOSITORY_URL. The program
// internal/livetests/runner starts the servers in docker/ with Docker Compose,
// sets the variables, runs the tests, and stops the servers:
//
//	go run ./internal/livetests/runner
//
// The tests of authentication (oidc_test.go) run against another target, with
// Keycloak as the identity provider, and are skipped unless the variables
// AAS_CLIENT3_2_LIVE_OIDC_… are set:
//
//	go run ./internal/livetests/runner -target basyx-go-oidc
//
// The package holds only tests; this file gives it a non-test file, so that
// the tools which build the package do not complain.
package livetests
