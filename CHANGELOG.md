<!--
SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS

SPDX-License-Identifier: MIT
-->

# Changelog

## Unreleased

* Implement all the operations of the HTTP/REST API V3.2, one function per
  operation, in one package per API
* Add the testing client (`testingclient`), which checks the responses of a
  server against the specification
* Add the conformance check of the functions against the OpenAPI, the
  profiles of the service specifications and the list of the operations
  ([docs/operations.md](docs/operations.md))
* Add the CI workflow (formatting, vet, generated files, tests, govulncheck
  and the JSON copies of the OpenAPI)
* Add the design of the client ([docs/design.md](docs/design.md))
* Add README.md, SECURITY.md, NOTICE.md, CONTRIBUTING.md and
  CODE_OF_CONDUCT.md
* Add REUSE-compliant copyright and license headers, the REUSE check and
  Dependabot
