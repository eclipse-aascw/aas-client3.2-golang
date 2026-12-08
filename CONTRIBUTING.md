<!--
SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS

SPDX-License-Identifier: MIT
-->

# Contributing to aas-client3.2-golang

Thanks for your interest in this project. aas-client3.2-golang is part of
[Eclipse AAS Core Works](https://projects.eclipse.org/projects/dt.aascw).

## Eclipse Contributor Agreement

Before your contribution can be accepted, you need to sign the
[Eclipse Contributor Agreement (ECA)](https://www.eclipse.org/legal/eca/).
Sign it with the same email address that you use as the author of your
commits. The `eclipsefdn/eca` check on each pull request verifies this.

## Design

Read the [design document](docs/design.md) before you change the client. It
explains how the operations of the specification map to Go functions, which
conventions the automatic checks enforce, and how the client is tested.
Changes to these conventions start as a change of the design document.

The operations are mapped by hand, not generated. Each function states the
operation it implements in its doc comment; the checks compare these
statements with the OpenAPI of the specification.

## Running the Checks Locally

Run the same checks as CI:

```bash
gofmt -l .
go vet ./...
go generate ./...
go test -race ./...
bash _dev_scripts/check_testingclient_coverage.sh
```

CI also runs [golangci-lint](https://golangci-lint.run/) with the
configuration in [.golangci.yml](.golangci.yml):

```bash
golangci-lint run ./...
```

`gofmt` should print nothing, the script should find no package of the
testing client without coverage from its own tests, and `go generate` should
leave no changes
(`git diff`): it regenerates the list of the functions for the conformance
check, the functions of the profiles,
[docs/operations.md](docs/operations.md) and the packages of the concurrent
testing client (`testingclient/concurrent`). Run it after you add or rename a
function.

The checks read the OpenAPI in `testdata/openapi` from JSON copies of the
YAML files, since Go has no YAML parser in its standard library. After you
change a YAML file, update the copies with Python 3:

```bash
pip install -r _dev_scripts/requirements.txt
python3 _dev_scripts/openapi_to_json.py
```

The packages which parse the responses of the servers or serialize the
values of the users have fuzz tests (`Fuzz…` in `fuzz_test.go`), which check
properties such as round trips. `go test ./...` runs their seed corpora and
the inputs in `testdata/fuzz/`; fuzz a single target with:

```bash
go test -run='^$' -fuzz='^FuzzUnmarshalMarshal$' -fuzztime=2m ./internal/jsonbody/
```

A failing input is written to `testdata/fuzz/FuzzXxx/` of the package; commit
it with the fix, so that it stays a regression test. CI fuzzes every target
for 30 seconds on the pushes to `main`.

The live tests in `livetests/` run the client against real servers in
Docker. They are skipped unless their environment variables are set; this
starts Eclipse BaSyx Go, runs them and stops the servers:

```bash
go run ./internal/livetests/runner
```

The tests of authentication run against another target, the Submodel
Repository of BaSyx Go with access control behind a reverse proxy, with
Keycloak as the identity provider (`livetests/docker/docker-compose.oidc.yml`).
The runner generates a throwaway client secret on every start:

```bash
go run ./internal/livetests/runner -target basyx-go-oidc
```

## Licensing

The code is licensed under the [MIT License](LICENSE), see
[NOTICE.md](NOTICE.md).

The repository follows the [REUSE](https://reuse.software/) specification.
Every new file needs either an SPDX header or an entry in
[REUSE.toml](REUSE.toml). Check it with:

```bash
pip install reuse
reuse lint
```

## Dependencies

The client depends only on the Go standard library and on
[aas-core3.2-golang](https://github.com/eclipse-aascw/aas-core3.2-golang).
Do not add a dependency without discussing it in an issue first: every
third-party dependency has to be cleared through the Eclipse Foundation's
intellectual property process and listed in [NOTICE.md](NOTICE.md).

## Pull Requests

1. Open an issue for larger changes so the approach can be discussed first.
2. Create a feature branch (in your fork, or in this repository if you are a
   committer).
3. Write commit messages with a short subject in the imperative mood ("Add
   …", "Fix …") and use the body to explain why the change is needed.
4. Open a pull request against `main` and link the related issue.
5. Make sure the CI, REUSE and ECA checks pass.

## Reporting Security Issues

Do not report vulnerabilities in public issues. Follow [SECURITY.md](SECURITY.md)
instead.

## Questions

Open an [issue](https://github.com/eclipse-aascw/aas-client3.2-golang/issues)
if you have a question or want to discuss a change.
