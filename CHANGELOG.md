<!--
SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS

SPDX-License-Identifier: MIT
-->

# Changelog

## 1.0.0-rc.2 (2026-12-09)

Fixes from the review of the Python client, which shares the design.

### Client

* Keep the unknown properties of a page without `result`, so that the
  de-serialization reports a misspelled `results` instead of giving an empty
  page. A page of identifiers, as from the Discovery API or a query with
  `"$select": "id"`, now also reports such a body without `result`
* Accept `/$value` after the handle only in the location of the status of
  an invocation, not of a bulk operation; Part 2 defines it for neither

### Testing Client

* Report a location of the status of an asynchronous invocation or a bulk
  operation which does not end with `/operation-status/{handleId}` or
  `/bulk/status/{handleId}`, such as one with `/$value` appended

### Documentation

* The `BearerTransport` recipe takes the origin from `Origin` as a URL, so
  that a base URL or a scheme in upper case works; before, the token was
  never sent then. If you copied the recipe, update your copy
* Say that a deadline bounds `client.All` on a server which gives a new
  cursor on every empty page, such as the Eclipse AASX Server 3.1
* Correct the design on `/$value` in the location of the status, which Part 2
  does not define

### Live Tests

* Fail a test after 100 empty pages in a row instead of hanging until the
  timeout of `go test`, and mark the paging of the shell descriptors as a
  known bug of the Eclipse AASX Server 3.1

## 1.0.0-rc.1 (2026-12-09)

Initial Go client for the HTTP/REST API V3.2.

### Client

* Require Go 1.26 or later and aas-core3.2-golang 1.0.0-rc.1, whose types
  the client sends and receives
* Implement all the operations of the HTTP/REST API V3.2, one function per
  operation, in one package per API

### Testing Client

* Add the testing client (`testingclient`), which checks the responses of a
  server against the specification
* Add the routes to a submodel (`testingclient/routes`), which the testing
  client checks
* Add the sequential testing client (`testingclient/sequential`), which also
  checks the effect of every call on the state of the server, and its
  variant `testingclient/sequential/interrupted`, which drops the connection
  in the middle of a request
* Add the concurrent testing client (`testingclient/concurrent`), which
  records the reads and the writes in a history and checks the reads against
  the writes

### Documentation

* Add the design of the client ([docs/design.md](docs/design.md))
* Add `Example…` functions to the API packages, `client`, `profiles` and
  `testingclient`, which run against a fake server; the example of the README
  is one of them
* Add [docs/getting-started.md](docs/getting-started.md)
* Add README.md, SECURITY.md, NOTICE.md, CONTRIBUTING.md and
  CODE_OF_CONDUCT.md

### Tests and Tooling

* Add the conformance check of the functions against the OpenAPI, the
  profiles of the service specifications and the list of the operations
  ([docs/operations.md](docs/operations.md))
* Add the live tests (`livetests`) against Eclipse BaSyx Go, FA³ST Service
  and the Eclipse AASX Server in Docker, and their runner
  (`go run ./internal/livetests/runner`); the servers listen on localhost
  only
* Add the live tests of authentication against BaSyx Go behind a reverse
  proxy, with Keycloak and the client credentials flow
  (`-target basyx-go-oidc`): the token recipe, a redirect to another origin
  without the token, and a refresh after an expired token
* Add the CI workflow (formatting, vet, generated files, tests, a check that
  every package of the testing client is run by its own tests, govulncheck
  and the JSON copies of the OpenAPI)
* Add golangci-lint to CI, with the configuration in `.golangci.yml`
* Add fuzz tests of the JSON parsing and serialization, the ValueOnly
  serialization, the query parameters, the path segments, the handles and the
  file names of the downloads, run for 30 seconds each on the pushes to `main`
* Add REUSE-compliant copyright and license headers, the REUSE check and
  Dependabot
