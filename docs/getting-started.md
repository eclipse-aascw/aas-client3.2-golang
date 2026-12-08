<!--
SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS

SPDX-License-Identifier: MIT
-->

# Getting Started

This page walks through the common tasks with the client. Every API package
also has runnable examples, which pkg.go.dev shows next to the functions. The
[design document](design.md) explains the conventions in detail.

## Install

The client needs Go 1.26 or later. Add it and
[aas-core3.2-golang][aas-core3.2-golang], whose types it sends and receives,
to your module:

```bash
go get github.com/eclipse-aascw/aas-client3.2-golang
go get github.com/eclipse-aascw/aas-core3.2-golang
```

## Start a Server

To try the client locally, start Eclipse BaSyx Go with the Docker Compose
setup of the live tests, from a clone of this repository:

```bash
docker compose --file livetests/docker/docker-compose.yml up --detach
```

The servers listen on localhost only: the AAS Repository at
`http://localhost:5004`, the Submodel Repository at `http://localhost:5005`,
the Concept Description Repository at 5006, the AAS Registry at 5007, the
Submodel Registry at 5008, the Discovery at 5009, the AASX File Server at 5010
and the AAS Environment at 5011. Stop them with:

```bash
docker compose --file livetests/docker/docker-compose.yml down --volumes
```

## Connect to a Server

A `client.Server` is the `*http.Client` which sends the requests and the base
URL of the API. It is a small value; pass it to every function:

```go
server := client.Server{
	HTTPClient: http.DefaultClient,
	BaseURL:    "http://localhost:5004",
}
```

Each API has its own package, such as `aasrepository` for the AAS Repository
and `submodelrepository` for the Submodel Repository. Each function implements
one operation of the specification and is named after it;
[operations.md](operations.md) lists the function for each operation.

## List the Shells

The listings return one page at a time. `client.All` follows the cursors and
iterates over the items of all the pages, fetching each page only when the
iteration reaches it:

```go
pages := client.All(func(cursor *string) (types.IGetAssetAdministrationShellsResult, error) {
	return aasrepository.GetAllAssetAdministrationShells(
		ctx, server, &aasrepository.GetAllAssetAdministrationShellsOptions{Cursor: cursor},
	)
})
for shell, err := range pages {
	if err != nil {
		return err
	}
	fmt.Println(shell.ID())
}
```

The options are optional: pass `nil` for none. The identifiers are passed as
they are; the client encodes them in base64url where the specification
requires it.

## Read a Submodel and a Value

Get a submodel by its identifier, or only the value of one of its elements by
its ID-short path, in the ValueOnly serialization:

```go
submodel, err := submodelrepository.GetSubmodelByID(ctx, server, "urn:example:sm:1", nil)
if err != nil {
	return err
}

speed, err := submodelrepository.GetSubmodelElementByPathValueOnly(
	ctx, server, submodel.ID(), "Motor.MaxRotationSpeed", nil,
)
if err != nil {
	return err
}
fmt.Println(speed)
```

The packages `aas` and `submodel` do the same on the endpoint of a single
shell or submodel, such as the endpoint which a registry lists in a
descriptor.

## Download a File

The downloads, such as the attachment of a File element or an AASX package,
are streamed: a `*client.Download` is an `io.ReadCloser`. Copy it and close
it:

```go
download, err := submodelrepository.GetFileByPath(ctx, server, "urn:example:sm:1", "Manual")
if err != nil {
	return err
}
defer download.Close()

// download.FileName is the name which the server gives, if any.
file, err := os.Create("manual.pdf")
if err != nil {
	return err
}
defer file.Close()

if _, err := io.Copy(file, download); err != nil {
	return err
}
```

The uploads take an `io.ReadSeeker`, such as an `*os.File`, and stream it as
well.

## Handle Errors

A status code which the operation does not expect gives a `*client.HTTPError`.
Test for the kind with `errors.Is` against the sentinel errors, such as
`client.ErrNotFound` or `client.ErrConflict`, and read the status code and the
messages of the server with `errors.As`:

```go
_, err := submodelrepository.GetSubmodelByID(ctx, server, "urn:example:sm:1", nil)
var httpError *client.HTTPError
switch {
case errors.Is(err, client.ErrNotFound):
	// The submodel does not exist.
case errors.As(err, &httpError):
	fmt.Println(httpError.StatusCode, httpError.Result)
case err != nil:
	return err
}
```

A response which can not be parsed gives a `*client.UnexpectedResponseError`,
and an argument which the client refuses before sending anything matches
`client.ErrInvalidArgument`.

## Log In

The client does not log in by itself. The login lives in the `*http.Client`
of the `client.Server`: its transport is an `http.RoundTripper` which wraps
another one and adds the token only to the requests for the origin of the
server, so that a redirect to another host does not receive it, such as the
`BearerTransport` in [Authentication](design.md#authentication) in the design.
For OIDC and OAuth 2 with client credentials, plug the token source of
`golang.org/x/oauth2/clientcredentials.Config` into it. Do not use
`clientcredentials.Config.Client` on its own: it sends the token along a
redirect to another host.

## Test a Server

The package `testingclient` and its subpackages mirror the API packages with
the same names and signatures, and check every response against the
specification. Import `testingclient/submodelrepository` instead of
`submodelrepository` in the tests of a server; a call returns a
`*testingclient.ViolationError` if the server answers against the
specification. The variants `testingclient/sequential` and
`testingclient/concurrent` also check the effects of the calls on the state of
the server, and `testingclient/sequential/interrupted` checks a server whose
connection drops in the middle of a request. See
[Testing Client](design.md#testing-client) in the design.

[aas-core3.2-golang]: https://github.com/eclipse-aascw/aas-core3.2-golang
