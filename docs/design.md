<!--
SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS

SPDX-License-Identifier: MIT
-->

# Design

This document describes the architecture of aas-client3.2-golang: how the
client maps the HTTP/REST API of [the Specification of the Asset
Administration Shell, Part 2: API (IDTA-01002) version 3.2][part2] to Go, how
it builds on `net/http`, how authentication fits in, and how we test it.

The client is the Go counterpart of [aas-client3.2-python][client-python]. It
follows the [design of the Python client][python-design] wherever the two
languages allow it, so that both clients name, encode and check the operations
alike, and share their test data. Where Go offers something the Python client
had to build, such as composable HTTP transports, cancellation or concurrency,
we take it from Go. [Differences from the Python
Client](#differences-from-the-python-client) lists these places.

## Contents

* [Goals and Non-goals](#goals-and-non-goals)
* [Differences from the Python Client](#differences-from-the-python-client)
* [Source of Truth](#source-of-truth)
* [Dependencies](#dependencies)
* [Packages](#packages)
* [Transport](#transport)
* [Mapping of the Operations](#mapping-of-the-operations)
* [Authentication](#authentication)
* [Context and Concurrency](#context-and-concurrency)
* [Cross-checking against the OpenAPI](#cross-checking-against-the-openapi)
* [Testing Client](#testing-client)
* [Documentation](#documentation)
* [Testing](#testing)
* [Releases](#releases)

## Goals and Non-goals

Goals:

* One Go function per API operation of Part 2, v3.2, named after the operation
  ID of the specification. The users who know the specification, the OpenAPI
  or Swagger UI of their server find the functions under the names they
  already know.
* The functions accept and return only native data: the types of
  [aas-core3.2-golang][aas-core-golang] (`types.ISubmodel`, `types.Level`,
  `types.IGetSubmodelsResult`, …), identifiers as `string` and points in time
  as `time.Time`. The users never see JSON, base64url-encoded identifiers or
  HTTP status codes in the happy path.
* No HTTP library besides `net/http` of the standard library. The users bring
  their `*http.Client`, which carries the authentication, the proxies, the TLS
  settings and the timeouts.
* Authentication (OIDC, basic auth, API keys, mutual TLS, …) is entirely the
  business of the `*http.Client` and stays out of this library.
* Every function takes a `context.Context`, so that the users cancel requests
  and set deadlines as they do with any other Go library.
* A testing client with checks on every request and response, which server
  developers use to check their servers against the specification.

Non-goals:

* No code generation, neither from OpenAPI nor from anything else. The OpenAPI
  specification was meant as an overview, not for generating code. We map
  every operation by hand, and check the mapping mechanically against the
  OpenAPI (see [Cross-checking against the
  OpenAPI](#cross-checking-against-the-openapi)).
* No implementation of OIDC or any other login mechanism.
* No retries, rate limiting or caching in the client. They are wrappers around
  the transport of the `*http.Client` (see [Transport](#transport)).

## Differences from the Python Client

The operations, their names (in Go's spelling), their parameters, the
encodings, the handling of the specification's inconsistencies, the golden
files and the live tests are the same as in the Python client. The following
differs, because Go offers it or requires it:

| Topic | Python client | Go client |
| --- | --- | --- |
| HTTP | Own `Transport` protocol, ready-made transport based on `requests` | `*http.Client` of the standard library; its `http.RoundTripper` is the transport which wrappers compose |
| Replaying a request | `StreamedBody` iterated anew | `http.Request.GetBody`, set for every body |
| Redirects per request | `follow_redirects` on the request | a shallow copy of the `*http.Client` with its own `CheckRedirect` |
| Optional parameters | keyword-only arguments | an options struct per function, with pointer fields |
| Concurrency | synchronous, `asyncio` later | `context.Context` on every function; goroutines; no second interface |
| Errors | exception hierarchy | `*client.HTTPError` matched with `errors.Is` against sentinel errors, and `errors.As` for the details |
| Pagination | `pagination.iterate` | `client.All`, an `iter.Seq2` over the items |
| Operation in the documentation | `:implements:` field of the docstring | `Implements` line in the doc comment |
| Conformance check | `inspect` and docstrings at runtime | `go/ast` over the sources, and a generated list of the functions for the dynamic part |
| Testing client | separate distribution with icontract contracts | packages in the same module with plain checks, which return a `*testingclient.ViolationError` |
| Raw responses for the testing client | private `_build_*`/`_parse_*` functions shared across distributions | a recording `http.RoundTripper` around the users' transport |

## Source of Truth

We map the operations from the OpenAPI files of the specification, pinned to
the release tag `v3.2.0` of [admin-shell-io/aas-specs-api][aas-specs-api]:

* [`Entire-API-Collection/V3.2.yaml`][entire-collection] lists all the
  operations, and
* [`Part2-API-Schemas/openapi.yaml`][schemas] defines the payload schemas.

The entire collection contains 235 operations, grouped into the following
APIs:

* Asset Administration Shell API,
* Submodel API,
* Asset Administration Shell Repository API,
* Submodel Repository API,
* Concept Description Repository API,
* Asset Administration Shell Registry API (including the Async Bulk API),
* Submodel Registry API (including the Async Bulk API),
* Asset Administration Shell Basic Discovery API,
* AASX File Server API (including the AASX Async File Server API),
* Serialization API, and
* Description API.

A vendored copy of the pinned OpenAPI files lives in `testdata/openapi/`, the
same files as in the Python client, so that the conformance checks run
offline. Go has no YAML parser in its standard library, and the client takes
no dependency for its tests either, so `_dev_scripts/openapi_to_json.py`
keeps a JSON copy next to every YAML file, which the checks read; CI checks
that the copies are up to date.

## Dependencies

The only dependency besides the standard library is
[aas-core3.2-golang][aas-core-golang]. All the payload types come from its
package `types`, including the types of Part 2 such as
`IAssetAdministrationShellDescriptor`, `ISubmodelDescriptor`,
`IServiceDescription`, `IResult`, `Level`, `Extent`, `IOperationHandle`,
`IQuery` and the paged results such as `IGetSubmodelsResult`. We
de/serialize them with its package `jsonization`.

This means that the users can pass the very same `types.ISubmodel` they loaded
from a file to the client, and get back instances they can directly verify
with the package `verification` of aas-core3.2-golang.

The client requires the Go version which aas-core3.2-golang requires
(currently Go 1.26), at least Go 1.23 for the iterators of the standard
library.

We do not depend on an OAuth 2 library. The documentation shows how to log in
with `golang.org/x/oauth2`, which the users add to their own module if they
need it (see [Authentication](#authentication)).

## Packages

```text
github.com/eclipse-aascw/aas-client3.2-golang/
    client/                          # Server, errors, pagination, downloads, uploads, IDsResult
    aas/                             # Asset Administration Shell API
    submodel/                        # Submodel API
    aasrepository/                   # Asset Administration Shell Repository API
    submodelrepository/              # Submodel Repository API
    conceptdescriptionrepository/    # Concept Description Repository API
    aasregistry/                     # Asset Administration Shell Registry API
    submodelregistry/                # Submodel Registry API
    asyncbulk/                       # Async Bulk Status and Result APIs
    discovery/                       # Basic Discovery API
    aasxfileserver/                  # AASX File Server API
    serialization/                   # Serialization API
    description/                     # Description API
    profiles/                        # Service specification profiles as constants
    testingclient/                   # the testing client (see Testing Client)
    internal/                        # JSON bodies, metadata, value-only, query, invocation, …
    livetests/                       # the live tests (see Live Tests)
    testdata/                        # golden files and the vendored OpenAPI
    docs/
```

The package `client` constitutes the core. Every API package imports it, and
it imports none of them. The names follow Go's conventions: short, lower case,
without underscores, so `submodel_repository` of the Python client becomes
`submodelrepository`.

The API packages follow the API groups (the tags) of the OpenAPI, which are
also the groups that Swagger UI shows. A couple of small groups which belong
together are merged into a single package, as in the Python client:

| API groups in the OpenAPI | Package | Operations |
| --- | --- | ---: |
| Asset Administration Shell API | `aas` | 48 |
| Submodel API | `submodel` | 36 |
| Asset Administration Shell Repository API | `aasrepository` | 56 |
| Submodel Repository API | `submodelrepository` | 47 |
| Concept Description Repository API | `conceptdescriptionrepository` | 8 |
| Asset Administration Shell Registry API, Async Bulk Asset Administration Shell Registry API | `aasregistry` | 14 |
| Submodel Registry API, Async Bulk Submodel Registry API | `submodelregistry` | 9 |
| Async Bulk Status API, Async Bulk Result API (shared by both registries) | `asyncbulk` | 2 |
| Asset Administration Shell Basic Discovery API | `discovery` | 5 |
| AASX File Server API, AASX Async File Server API, AASX Async File Server Status API, AASX Async File Server Result API | `aasxfileserver` | 8 |
| Serialization API | `serialization` | 1 |
| Description API | `description` | 1 |

The helpers which several API packages share live under `internal/`, so they
are not part of the public API: sending a request and mapping the status
codes and the media types of the response to errors (`internal/exchange`),
the JSON bodies of the requests and the responses (`internal/jsonbody`), the
query parameters (`internal/query`), the operations on a submodel shared by
the APIs (`internal/submodelops`), the renaming of the metadata
(`internal/metadata`), the ValueOnly serialization (`internal/valueonly`),
the invocation of operations (`internal/invocation`), the bodies of the bulk
operations (`internal/bulk`), the multipart bodies of the uploads
(`internal/multipart`), the queries in the AAS Query Language
(`internal/querylanguage`) and the signed identifiables
(`internal/signed`).

The rest of `internal/` serves the development: the fake server and the
golden files of the unit tests (`internal/golden`), the conformance check and
its generator (`internal/conformance`, see [Cross-checking against the
OpenAPI](#cross-checking-against-the-openapi)), and the runner of the live
tests (`internal/livetests/runner`).

The testing client has internal packages of its own: running a call with its
checks (`testingclient/internal/check`), dropping the connection in the middle
of a request (`testingclient/internal/interruption`), following the
asynchronous requests (`testingclient/internal/progress`) and capturing the
state of a resource (`testingclient/internal/snapshot`), and for its variants,
checking the effect of a call (`testingclient/sequential/internal/effect`)
and testing these checks against fake servers
(`testingclient/sequential/internal/effecttest`), keeping the history and
checking the reads against it (`testingclient/concurrent/internal/record`),
recording the operations of the generated packages in it
(`testingclient/concurrent/internal/tracking`) and generating the concurrent
packages (`testingclient/concurrent/internal/generator`).

## Transport

The client sends its requests with an `*http.Client` of the standard library.
We do not define a transport interface of our own: `http.RoundTripper` already
is one, every HTTP library and middleware in Go speaks it, and it composes.

```go
package client

// Server is where the requests of an API go.
type Server struct {
	// HTTPClient sends the requests. If nil, http.DefaultClient is used.
	HTTPClient *http.Client

	// BaseURL is the URL which the paths of the operations are appended to,
	// such as "https://example.com/api/v3.2".
	BaseURL string
}
```

The design has the following consequences:

* **The client depends on no HTTP library.** The users configure the
  `*http.Client` as they already do for other APIs.
* **The library builds every request itself**, including the URL with the
  base64url-encoded identifiers and the query, the headers and the body, as an
  `*http.Request` with the context of the call. Hence the encoding is the
  same whatever the `*http.Client`, and we test it with golden files.
* **Transports compose.** Authentication, retries, logging or rate limiting
  are wrappers around the `http.RoundTripper` of the `*http.Client`.
* **Requests can be replayed.** The client sets `http.Request.GetBody` for
  every body, so that a wrapper can send a request again, for example after
  refreshing a token (see [Token Revocation](#token-revocation)), and the
  `*http.Client` can follow the redirects 307 and 308. The uploads accept only
  sources which can be read again (see [Streaming](#streaming)).
* **Bodies have a length.** The client sets `http.Request.ContentLength` for
  every body, so `net/http` sends `Content-Length` and never chunked transfer
  encoding, which some servers and reverse proxies reject. An empty body is
  `http.NoBody`.
* Network errors (timeouts, refused connections, TLS errors, …) come from
  `http.Client.Do` as a `*url.Error`, and the client returns them unchanged,
  so the users test them as usual, for example with
  `errors.Is(err, context.DeadlineExceeded)`.
* Timeouts, connection pooling, proxies and TLS settings are configured in the
  `*http.Client` and its `*http.Transport`.
* The client looks up header names through `http.Header`, which handles their
  case.

### Redirects

The `*http.Client` follows the redirects by default, up to ten of them, and
the client leaves its policy alone, with two exceptions:

* The status of a bulk operation redirects to its result, which the server may
  delete once it has been fetched (see [Bulk Operations](#bulk-operations)).
  The client must see that redirect instead of following it.
* The status of an asynchronous invocation redirects to its result, and the
  client follows that redirect only to the origin of the server (see
  [Invocation of Operations](#invocation-of-operations)).

`CheckRedirect` belongs to the `*http.Client`, not to the request, so for
these operations the client sends the request with a shallow copy of the
users' `*http.Client` whose `CheckRedirect` implements the rule. The copy
shares the `http.RoundTripper`, and with it the connection pool and the
authentication. The users' `*http.Client` is never modified.

When the `*http.Client` follows a redirect to a domain which is neither the
original one nor one of its subdomains, `net/http` drops the headers
`Authorization`, `WWW-Authenticate` and `Cookie` which the request carried. A
wrapping `http.RoundTripper` which adds a token, however, adds it to every
request it sends, including the one to the other host. The `oauth2.Transport`
of `golang.org/x/oauth2`, which the `*http.Client` of
`clientcredentials.Config.Client` uses, is such a wrapper: a download which
the server redirects to an external file sends the token to that host. Hence
the documented recipe for authentication adds the token only for the origin of
the server (see [Authentication](#authentication)).

The client does not refuse the redirects to other origins on its own, since
the servers redirect to the external resources of file elements (see
[Streaming](#streaming)), and since the `http.RoundTripper` below the
`CheckRedirect` would add the token anyway.

### Streaming

Which operations stream is determined by their content, not chosen by the
user:

* The operations with binary content stream: the attachments of `File`
  elements (`GetFileByPath`, `PutFileByPath` and their variants in the other
  APIs), the thumbnails (`GetThumbnail`, `PutThumbnail`), the AASX packages
  (`GetAASXByPackageId`, `PostAASXPackage`, `PutAASXByPackageId`,
  `PostAsyncAASXPackage`), and the serialization (`GenerateSerializationByIds`,
  see [Serialization](#serialization)).
* All the other operations exchange JSON, and do not stream. The package
  `jsonization` needs the complete document anyway.

Hence every operation is still implemented by exactly one function.

**Uploads.** The functions which upload a file accept the content as an
`io.ReadSeeker`, which `*os.File`, `*bytes.Reader` and `*strings.Reader`
implement:

```go
manual, err := os.Open("manual.pdf")
if err != nil {
	return err
}
defer manual.Close()

err = submodelrepository.PutFileByPath(
	ctx, server, "urn:example:submodel:1", "Documentation.Manual", manual,
	&submodelrepository.PutFileByPathOptions{
		FileName:    new("manual.pdf"),
		ContentType: new("application/pdf"),
	},
)
```

The client reads the content from its current position to the end, in chunks,
and never holds the whole content in memory. It wraps the chunks in the
multipart envelope as the specification requires (the preamble, the content,
the closing boundary) with `io.MultiReader`, and computes the length of the
whole body up-front from the size of the content. Hence the body is always
sent with `Content-Length`.

Whether an upload can be replayed is a property of the source of the bytes. A
seekable source can be read again from the start; a pipe, a socket, the
standard input or the download stream of another server can not, and their
length is not known up-front either. Hence the uploads accept only an
`io.ReadSeeker`:

* **The size is known.** When the function is called, the client records the
  start position and the size of the content, by seeking to the end and back.
  It returns an error before sending anything if seeking fails.
* **Checks on every replay.** `GetBody` seeks back to the start position, and
  checks that the size is still the same. If the size changed (for example,
  because another process wrote to the file in the meantime), it returns an
  error instead of sending a body which contradicts its `Content-Length`. The
  check can not detect a file which was rewritten in place with the same size;
  the users must not modify the content during an upload.
* **The source is used exclusively.** The client moves its position, so the
  users must not read from it, nor seek in it, from another goroutine during
  the upload.

To upload the content of a source which can not be read again, the users
first copy it into a temporary file (`os.CreateTemp`). We considered accepting
a plain `io.Reader` with a length given by the users, marked as not
replayable, as the Python client did, and defer it for the same reason: it
would introduce a second kind of uploads with weaker guarantees.

**Downloads.** The functions which download a file return a
`*client.Download`, which the users must close, as an `*http.Response`:

```go
download, err := submodelrepository.GetFileByPath(
	ctx, server, "urn:example:submodel:1", "Documentation.Manual",
)
if err != nil {
	return err
}
defer download.Close()

fmt.Println(download.ContentType, download.ContentLength, download.FileName)

target, err := os.Create("manual.pdf")
if err != nil {
	return err
}
defer target.Close()

_, err = io.Copy(target, download)
```

```go
type Download struct {
	// ContentType as the server announced it.
	ContentType string

	// ContentLength as the server announced it, or -1 if it did not.
	ContentLength int64

	// FileName from Content-Disposition (filename or filename*), else from
	// X-FileName, which Part 2 gives for the AASX packages, or "".
	FileName string

	// unexported: the body of the response
}

func (d *Download) Read(p []byte) (int, error)
func (d *Download) Close() error
```

`Download` is an `io.ReadCloser`, so it works with `io.Copy`, `io.ReadAll`
and every other reader in Go. Closing it releases the connection, also when it
has not been read to the end. `client.NewDownload` wraps an `*http.Response`
as a `Download`, so that the users can build downloads in the fakes of their
own tests.

**The envelope.** The OpenAPI of Part 2 sends the content in a single part
`file` of `multipart/form-data`, and conveys the file name, "if supplied", in
the `filename` parameter of its `Content-Disposition`. Hence `FileName` is
optional, and sent in UTF-8 as it is (RFC 7578); the client refuses the file
names and content types with double quotes, backslashes or control
characters, since they would break the envelope. The content type of the part
is `application/octet-stream` as in the OpenAPI, unless the users give
`ContentType`; [Eclipse BaSyx Go components][basyx-go] take it as the new
content type of the file element. If a file element refers to an external
resource, the servers may redirect to it, and the `*http.Client` follows the
redirect by its own policy.

**Errors.** If the server responds with an error status, the client reads the
body of the error response, closes it and returns the error (see
[Errors](#errors)) instead of a `Download`. The client reads at most 1 MiB of
an error body, so that a misbehaving server can not exhaust the memory.

**Timeouts.** `http.Client.Timeout` limits the whole exchange, including
reading the body, so it would cut a large download that keeps flowing. The
documentation therefore recommends the timeouts of the `*http.Transport`
(`ResponseHeaderTimeout`, the dialer's timeout, `TLSHandshakeTimeout`) and a
deadline on the context of the call instead of `http.Client.Timeout` for
servers with large files.

## Mapping of the Operations

### Server

A `client.Server` bundles an `*http.Client` with a base URL (see
[Transport](#transport)). It is a small value, passed by value, and safe to
share between goroutines.

We considered methods on a client type instead of functions in packages (such
as `c.SubmodelRepository().GetSubmodelByID(…)`). Many operations have the same
name in several APIs (see [One Function per
Operation](#one-function-per-operation)), so we would need a type per API
anyway. Packages give these names their namespace, as the modules do in the
Python client, and keep the call sites short.

### Naming Conventions

Every operation is a package-level function. We name the functions and their
parameters after the specification, so that the users who know the operations
from the specification, the OpenAPI or Swagger UI find them right away. We
only adapt the writing to Go.

**Functions.** The name of a function is the operation ID, written in Go's
mixed caps:

1. The suffix which tells the API apart (`_AAS`, `_AasRepository`,
   `_SubmodelRepo` or `_SubmodelRepository`) is removed, since the package
   already tells the API.
2. The rest is split into words at the hyphens and at the changes of case,
   where a run of capitals forms a single word (for example, `AASXPackage`
   gives `AASX` and `Package`). This is the same rule as in the Python client.
3. The words that are initialisms are written in upper case, as Go's
   conventions and aas-core3.2-golang (`IDShort`, `AASSubmodelElements`) do:
   `Id` gives `ID`, `Ids` gives `IDs`, `Aas` gives `AAS` and `Aasx` gives
   `AASX`. All the other words start with a capital letter and keep the rest
   as it is.
4. The words are joined.

For example, `GetSubmodelElementByPath_SubmodelRepo` gives
`submodelrepository.GetSubmodelElementByPath`, `GetSubmodelById-ValueOnly`
gives `submodelrepository.GetSubmodelByIDValueOnly`, and `GetAllAASXPackageIds`
gives `aasxfileserver.GetAllAASXPackageIDs`. The check verifies against all
the 235 operations of the pinned OpenAPI that no two operations of the same
package get the same name.

The names follow the operation IDs faithfully, including their
inconsistencies and typos. For example, the Asset Administration Shell API has
`PatchSubmodeByIDMetadata` (from `PatchSubmodeByIdMetadata_AAS`). We
deliberately do not correct them, so that a search for the operation ID of the
specification always leads to the function. The doc comment states the
operation ID verbatim (see [Operations in the Doc
Comments](#operations-in-the-doc-comments)), so a search for
`PatchSubmodeByIdMetadata_AAS` on pkg.go.dev finds it as well.

**Parameters.** The path parameters keep the names of the specification, with
the initialisms of rule 3: `aasIdentifier`, `submodelIdentifier`,
`cdIdentifier`, `idShortPath`, `packageID` and `handleID`. The query
parameters and the fields of the multipart bodies become the exported fields
of an options struct (see [Signatures](#signatures)) by the same rules:
`semanticId` gives `SemanticID`, `idShort` gives `IDShort`, `assetIds` gives
`AssetIDs`, `createdFrom` gives `CreatedFrom`, and `level`, `extent`, `limit`,
`cursor` and `fileName` give `Level`, `Extent`, `Limit`, `Cursor` and
`FileName`.

Some examples:

| Operation (method and path) | Operation ID | Function |
| --- | --- | --- |
| `GET /submodels` | `GetAllSubmodels` | `submodelrepository.GetAllSubmodels` |
| `POST /submodels` | `PostSubmodel` | `submodelrepository.PostSubmodel` |
| `GET /submodels/{submodelIdentifier}` | `GetSubmodelById` | `submodelrepository.GetSubmodelByID` |
| `GET /submodels/{submodelIdentifier}/$value` | `GetSubmodelById-ValueOnly` | `submodelrepository.GetSubmodelByIDValueOnly` |
| `GET /submodels/$reference` | `GetAllSubmodels-Reference` | `submodelrepository.GetAllSubmodelsReference` |
| `GET /submodels/{submodelIdentifier}/submodel-elements/{idShortPath}` | `GetSubmodelElementByPath_SubmodelRepo` | `submodelrepository.GetSubmodelElementByPath` |
| `PUT /submodels/{submodelIdentifier}/submodel-elements/{idShortPath}/attachment` | `PutFileByPath_SubmodelRepo` | `submodelrepository.PutFileByPath` |
| `POST /submodels/{submodelIdentifier}/submodel-elements/{idShortPath}/invoke-async` | `InvokeOperationAsync_SubmodelRepository` | `submodelrepository.InvokeOperationAsync` |
| `GET /submodel` | `GetSubmodel` | `submodel.GetSubmodel` |
| `GET /shells/{aasIdentifier}/submodels/{submodelIdentifier}/submodel-elements/{idShortPath}` | `GetSubmodelElementByPath_AasRepository` | `aasrepository.GetSubmodelElementByPath` |
| `GET /shells/{aasIdentifier}/submodel-refs` | `GetAllSubmodelReferences_AasRepository` | `aasrepository.GetAllSubmodelReferences` |
| `GET /shell-descriptors/{aasIdentifier}/submodel-descriptors` | `GetAllSubmodelDescriptorsThroughSuperpath` | `aasregistry.GetAllSubmodelDescriptorsThroughSuperpath` |
| `GET /lookup/shells` | `GetAllAssetAdministrationShellIdsByAssetLink` | `discovery.GetAllAssetAdministrationShellIDsByAssetLink` |
| `GET /packages/{packageId}` | `GetAASXByPackageId` | `aasxfileserver.GetAASXByPackageID` |
| `GET /description` | `GetSelfDescription` | `description.GetSelfDescription` |

### Signatures

The parameters come in a fixed order:

1. the `context.Context`,
2. the `client.Server`,
3. the path parameters, in the order of the path,
4. the payload, such as the submodel to be posted or the content of a file to
   be uploaded, and
5. a pointer to the options of the function, if the operation has any query
   parameters or further fields of a body.

```go
func GetSubmodelByID(
	ctx context.Context,
	server client.Server,
	submodelIdentifier string,
	options *GetSubmodelByIDOptions,
) (types.ISubmodel, error)

// GetSubmodelByIDOptions are the optional parameters of GetSubmodelByID.
type GetSubmodelByIDOptions struct {
	// Level is the depth of the returned submodel.
	Level *types.Level

	// Extent tells whether the values of the blobs are included.
	Extent *types.Extent
}
```

`nil` options, and `nil` fields, mean that the parameter is not sent:

```go
aSubmodel, err := submodelrepository.GetSubmodelByID(
	ctx, server, "urn:example:submodel:1", nil,
)

aSubmodel, err = submodelrepository.GetSubmodelByID(
	ctx, server, "urn:example:submodel:1",
	&submodelrepository.GetSubmodelByIDOptions{Level: new(types.LevelCore)},
)
```

Since Go 1.26, `new` takes an expression, so a pointer to a value needs no
helper or variable.

The options struct plays the role of the keyword-only parameters of the Python
client, for the same two reasons:

* **Mix-ups can not go unnoticed.** Many of these parameters share a type. For
  example, `IDShort` and `Cursor` of `GetAllSubmodels` are both `*string`, and
  so are `FileName` and `ContentType` of `PutFileByPath`. Positional
  parameters could be swapped without the compiler noticing; the fields of a
  struct literal are named at the call site.
* **The options can grow.** Adding a field to an options struct breaks no
  call.

The fields are pointers, so that an absent parameter differs from a zero value
(`types.LevelDeep` is the zero value of `types.Level`, and `0` is not a valid
`Limit`). aas-core3.2-golang represents its optional values the same way.

Each function has an options type of its own, named after it, even if two
functions take the same parameters, so that the options of one operation can
change without affecting another. A function without query parameters takes no
options. The signatures are fixed by the pinned version of the specification;
a later version of Part 2 is a new module (`aas-client3.3-golang`), so we do
not add an empty options parameter for parameters which might come.

The identifiers are passed as plain strings. The client encodes them in
base64url as the specification requires.

The references and the specific asset IDs in the query, such as `SemanticID`
and `AssetIDs`, are passed as instances of the package `types`. The client
serializes them to JSON and encodes them in base64url, as the prose of the
specification requires. The operation table and the OpenAPI of the
specification speak, in contrast, of "the value of the semantic ID" for
`semanticId`. We follow the prose, as [Eclipse BaSyx Go
components][basyx-go] and the Python client do.

The serialization modifiers `Level` and `Extent` are passed as `types.Level`
and `types.Extent`. The OpenAPI is the only exact definition of their
spellings in the query (`deep` and `core`, `withBlobValue` and
`withoutBlobValue`), and aas-core3.2-golang spells them so in its package
`stringification`, which the client uses.

The points in time, such as `CreatedFrom` and the `date` of `$history`, are
passed as `time.Time`. A `time.Time` always has a location, so the client
needs no check for a missing time zone, as the Python client does. It sends
the time as the Python client does (`datetime.isoformat`), so that both
clients send the same query: the date and time, the fractions of a second in
microseconds (in nanoseconds if the time has them), since a version may last
less than a second, and the offset of the location, `+00:00` for UTC. An
offset with seconds, such as the local mean time which the time zones give
before about 1900 (`+00:53:28` for Berlin), has no form in RFC 3339, so such a
time is sent in UTC; `datetime.isoformat` would write the seconds.

Query parameters which allow only a single value, such as the deprecated
`level` of `GetAllSubmodels-Reference` (only `core`), are omitted.

### Operations in the Doc Comments

The doc comment of every function states exactly which operation it
implements: the operation ID, the HTTP method and the path, exactly as they
appear in the OpenAPI. This also disambiguates the operations whose names are
easily confused, such as `submodelrepository.GetAllSubmodelsReference` and
`aasrepository.GetAllSubmodelReferences`.

The operations of Part 2 which differ only in a filter, such as
`GetAllConceptDescriptionsByIdShort` and `GetAllConceptDescriptionsByIsCaseOf`,
are a single operation in the OpenAPI, which lists them among its semantic IDs
(`x-semanticIds`). We follow the OpenAPI: a single function implements them,
with an options field per filter, and the filters are combined with "and"; its
doc comment names the variants it covers.

The statement is the last paragraph of the doc comment, a single line which
starts with `Implements`:

```go
// GetAllSubmodelsReference gets a reference for each submodel in the
// repository.
//
// This is not to be confused with [aasrepository.GetAllSubmodelReferences],
// which lists the submodel references of an Asset Administration Shell.
//
// Implements GetAllSubmodels-Reference: GET /submodels/$reference
func GetAllSubmodelsReference(
	ctx context.Context,
	server client.Server,
	options *GetAllSubmodelsReferenceOptions,
) (types.IGetReferencesResult, error)

// GetSubmodelElementByPath gets the submodel element at the given ID-short
// path.
//
// Implements GetSubmodelElementByPath_AasRepository: GET /shells/{aasIdentifier}/submodels/{submodelIdentifier}/submodel-elements/{idShortPath}
func GetSubmodelElementByPath(
	ctx context.Context,
	server client.Server,
	aasIdentifier string,
	submodelIdentifier string,
	idShortPath string,
	options *GetSubmodelElementByPathOptions,
) (types.ISubmodelElement, error)
```

#### Format

The line follows a strict format so that we can check it automatically:

* The line matches the regular expression:

  ```text
  ^Implements (?P<operation_id>[^\s:]+): (?P<method>GET|POST|PUT|PATCH|DELETE) (?P<path>/\S*)$
  ```

* The operation ID and the path are copied verbatim from the pinned OpenAPI,
  including the inconsistencies and typos of the specification, such as
  `PatchSubmodeByIdMetadata_AAS`. The method is written in upper case.
* The line is never wrapped, however long the path. `gofmt` does not wrap doc
  comments, and the repository enforces no line length for comments.
* The line is the last paragraph of the doc comment.

The parameters are documented in the prose of the doc comment and in the
fields of the options struct, as Go does; Go has no field lists, so the
`Implements` line is the only structured part.

The rules for the functions are:

* Every exported function of an API package implements exactly one operation,
  and has exactly one `Implements` line.
* The name of the function is derived from the operation ID by the rules in
  [Naming Conventions](#naming-conventions), and the package from the API
  group of the operation (see [Packages](#packages)).
* Every operation of the pinned OpenAPI is stated in exactly one `Implements`
  line of the client.

The only exception are the query operations, whose result is either the full
objects or their identifiers, depending on the query (see [Query](#query)).
Each of them is implemented by two functions, which both state the operation:
one is named after the operation ID (such as `QuerySubmodels`), and the other
after the operation ID with `IDs` appended to the queried objects in the
singular (such as `QuerySubmodelIDs`).

The check is strict: every comment line which starts with `Implements` must
match the regular expression, so that a malformed line is reported as an
error, and can never be silently skipped.

#### Purpose

The line serves four purposes at once:

* the users who come from the specification find the function by searching
  pkg.go.dev or the sources for the operation ID or the path,
* the documentation lists all the operations in a single index (see
  [Documentation](#documentation)),
* the reviewers compare it against the OpenAPI side by side, and
* the conformance check parses it as the mapping from the operation IDs to the
  functions (see [Cross-checking against the
  OpenAPI](#cross-checking-against-the-openapi)).

Hence the mapping lives in exactly one place, next to the code which
implements it. The testing client has the same doc comments, which a unit
test of the testing client checks against those of the client.

### One Function per Operation

The APIs of the specification are nested. For example, the operations of the
Submodel API are served at `/submodel` by a Submodel Service, at
`/submodels/{submodelIdentifier}` by a Submodel Repository, at
`/aas/submodels/{submodelIdentifier}` by an Asset Administration Shell Service,
and at `/shells/{aasIdentifier}/submodels/{submodelIdentifier}` by an Asset
Administration Shell Repository.

The OpenAPI lists every such variant as an operation of its own, with an
operation ID of its own, and the operation IDs of the variants are not
uniform: of the 39 distinct operations served under these four prefixes, 19
have variants whose operation IDs differ by more than the suffix of the API.
For example, `GET` on the submodel itself is `GetSubmodel` in the Submodel
API, but `GetSubmodelById` in the repositories.

Hence we do not compose the nested APIs out of shared functions, which would
force us to pick a single name for the differently named variants. Instead,
every variant is an exported function of its own, in the package of its API,
and takes all the identifiers of its path as parameters:

```go
// GetSubmodelElementByPath_SubmodelRepo
element, err := submodelrepository.GetSubmodelElementByPath(
	ctx, server, "urn:example:submodel:1", "Motor.Speed", nil,
)

// GetSubmodelElementByPath_AasRepository
element, err = aasrepository.GetSubmodelElementByPath(
	ctx, server, "urn:example:aas:1", "urn:example:submodel:1", "Motor.Speed", nil,
)

// GetSubmodelElementByPath, against a Submodel Service
element, err = submodel.GetSubmodelElementByPath(ctx, server, "Motor.Speed", nil)
```

The variants share their implementation internally: the exported function
builds the path, and delegates the rest to the build and parse functions of
`internal/submodelops` (see [Build, Send, Parse](#build-send-parse)). These
take the encoded path of the submodel, such as
`/submodels/{submodelIdentifier}` or
`/shells/{aasIdentifier}/submodels/{submodelIdentifier}`, and are named after
the operations of the Submodel Repository API. Hence the duplication is
limited to thin exported functions, while the users get exactly the operations
they see in the specification.

The variants do not always agree in their query parameters. For example, the
OpenAPI gives `extent` to `GetAllSubmodelElements-Path_AasRepository`, but not
to `GetAllSubmodelElements-Path_SubmodelRepo`. The shared functions take all
the parameters of the variants, and each exported function exactly those of
its own operation, as the OpenAPI lists them. The conformance check verifies
this for every function.

Part 2 defines the superpaths only as the combination of the interfaces, and
says nothing more about their semantics, such as whether deleting a submodel
through the shell also removes the reference of the shell. Hence the live
tests check that every operation through the shell gives the same as the
operation of the Submodel Repository on the same submodel, and that a
submodel to which the shell does not refer is not found through it.

### Navigating from a Registry

The descriptors in a registry list the endpoints of the services, each with
the interface (such as `SUBMODEL-3.2`) and the address
(`protocolInformation.href`). The users construct a `client.Server` with the
address as the base URL, and call the functions of the package which
corresponds to the interface (such as `submodel` for `SUBMODEL-3.2`).

**The address is the resource itself.** The interactions of Part 2 say that
"the client application just uses the endpoint as provided in the Registry".
Hence the paths of the Asset Administration Shell API and of the Submodel API
are relative to the address, without their prefixes `/aas` and `/submodel`:
the operation `GetSubmodel` (`GET /submodel`) is `GET {address}`, and
`GetAllSubmodelElements` (`GET /submodel/submodel-elements`) is
`GET {address}/submodel-elements`.

[Eclipse BaSyx Go components][basyx-go] agree. They register the shells with
the interface `AAS-3.2` and the address `{externalUrl}/shells/{aasIdentifier}`,
and the submodels with `SUBMODEL-3.2` and
`{externalUrl}/submodels/{submodelIdentifier}` (with the identifiers in
base64url), and serve the operations of the shell or the submodel under this
address.

### Pagination

The functions over collections return the paged results of the package
`types` (such as `types.IGetSubmodelsResult`), which contain the items of the
page and the paging metadata with the cursor. The package `client` provides a
generic iterator which follows the cursors:

```go
// Page is a paged result of aas-core3.2-golang.
type Page[T any] interface {
	Result() []T
	PagingMetadata() types.IPagingMetadata
}

// All iterates over the items of all the pages which fetch gives, starting
// with the cursor nil.
func All[T any, P Page[T]](fetch func(cursor *string) (P, error)) iter.Seq2[T, error]
```

```go
pages := client.All(func(cursor *string) (types.IGetSubmodelsResult, error) {
	return submodelrepository.GetAllSubmodels(
		ctx, server, &submodelrepository.GetAllSubmodelsOptions{Cursor: cursor},
	)
})
for aSubmodel, err := range pages {
	if err != nil {
		return err
	}
	fmt.Println(aSubmodel.ID())
}
```

Go infers the type of the items from the type of the page, so the call
names no type parameters. The iterator yields the error of a page with the
zero value of the item, and stops after it.

Each page is a separate request. Hence, a token refreshed or revoked between
two pages takes effect on the next page, and cancelling the context of the
calls stops the iteration at the next page.

The iterator stops at the first page without a cursor, and also at an empty
cursor, which the specification forbids (Constraint AASa-001), since passing
it back would most probably restart the listing. If the server gives a cursor
which it has already given before, the iterator yields a
`*client.RepeatedCursorError` instead of looping forever. Part 2 allows a
page with fewer items than the limit, and a server which filters the items
after paging them, for example by the access rules, gives long runs of empty
pages legitimately. Hence the iterator follows empty pages with ever new
cursors without a limit of its own; a deadline in the context of the calls
bounds the iteration. Set one when the server is not known to end its
listings: the Eclipse AASX Server 3.1, for example, lists no shell
descriptors, but gives a new cursor on every empty page, so without a
deadline the iteration never ends.

```go
ctx, cancel := context.WithTimeout(ctx, time.Minute)
defer cancel()
```

Part 2 allows the servers to add properties of their own to the pages, such
as `totalCount` in the paging metadata, but aas-core3.2-golang refuses every
property which it does not know. Hence the client drops all the properties of
a page but `paging_metadata` and `result`, and all the properties of the
paging metadata but `cursor`, before the de-serialization
(`jsonbody.AdaptPage`), for every paged result. A body without `result` is
left as it is, so that the de-serialization reports it: dropping a misspelled
`results` would give an empty page instead of an error.

### Errors

A response with an unexpected status code gives a `*client.HTTPError`:

```go
type HTTPError struct {
	StatusCode int
	Header     http.Header

	// Body is the body of the response, at most 1 MiB of it.
	Body []byte

	// Result holds the messages of the server, if the body is a Result in
	// JSON, or nil.
	Result types.IResult
}
```

The users test for the kind of the error with `errors.Is`, against sentinel
errors which `HTTPError` matches by its status code, and get the details with
`errors.As`:

```go
aSubmodel, err := submodelrepository.GetSubmodelByID(ctx, server, id, nil)
switch {
case errors.Is(err, client.ErrNotFound):
	// …
case err != nil:
	var httpErr *client.HTTPError
	if errors.As(err, &httpErr) && httpErr.Result != nil {
		// inspect httpErr.Result.Messages()
	}
	return err
}
```

The sentinel errors are `ErrBadRequest`, `ErrUnauthorized`, `ErrForbidden`,
`ErrNotFound`, `ErrMethodNotAllowed`, `ErrConflict` and
`ErrNotImplementedByServer`, the same kinds as the exception classes of the
Python client.

A response which can not be de-serialized gives a
`*client.UnexpectedResponseError`, which carries the status code, the header,
the body and the de-serialization error (`Unwrap`). Arguments which the client
refuses before sending anything (an empty sequence for a bulk operation, a
query which selects the other kind of result, a value which has no ValueOnly
serialization, an ID-short path or the handle of an invocation or a bulk
operation which is `""`, `"."` or `".."`, and an identifier or the handle of
an AASX upload which is `""`; these are encoded in base64url, so `"."` and
`".."` are harmless there) give an error that matches
`client.ErrInvalidArgument`. The
functions never panic on their input.

The client is strict about the `Content-Type` of the responses which it
parses. A JSON payload must come as `application/json` (the parameters, such
as `charset`, do not matter), and a JWS of `$signed` as `text/plain`;
otherwise, the client gives an `*UnexpectedResponseError`, even if the body
could be parsed. The client does not guess the format from the body, nor does
it work around servers which do not set the content type as the specification
requires. The body of an error response is parsed for the messages only if it
is JSON, since the servers often send HTML or plain text there, for example,
from a reverse proxy; the error is returned either way. The downloads of files
and thumbnails accept any content type, since it is the type of the file.

The client de-serializes the responses, but it does not verify them with the
package `verification`. Verifying every response would be too inefficient:
the verification walks the whole instance and checks all the constraints of
the meta-model. Checking the conformance of a server is what the testing
client is for (see [Testing Client](#testing-client)); the users who need a
verified instance in production verify it themselves.

### Build, Send, Parse

Internally, every operation consists of three parts:

1. a pure function which builds the `*http.Request` from the arguments,
2. sending the request with the `*http.Client`, and
3. a pure function which parses the `*http.Response` into the result, or
   returns an error.

The exported function only chains the three. The pure functions do no I/O, so
we unit-test them without a network.

The pure functions are unexported functions of the API package, named after
the exported function with the prefixes `build` and `parse` (for example,
`buildGetAssetInformation` and `parseGetAssetInformation`). They live in the
same file as the exported function, so that the reviewers see the doc comment
with the operation, the path and the parsing side by side, and they show up
neither in the documentation nor in the autocompletion of the users. The
helpers they share live under `internal/` (see [Packages](#packages)).

The testing client does not call these functions. It observes the raw
exchange through a recording `http.RoundTripper` instead (see [Testing
Client](#testing-client)), so the functions stay unexported.

### Metadata

The operations with the path suffix `$metadata` take and give the metadata
types of the package `types`, such as `types.ISubmodelMetadata` and
`types.IPropertyMetadata`. These types are not part of the meta-model of
Part 1, but formalize the metadata serialization which Part 1 defines by
leaving out fields of the normal classes, such as `submodelElements` of a
submodel or `value` and `valueId` of a property.

In files, aas-core3.2-golang gives the metadata types model types of their own
(`"modelType": "PropertyMetadata"`), so that a reader can tell a metadata
instance from a normal one without any context. Over HTTP, Part 2 sends the
metadata with the model types of the normal classes (`"modelType":
"Property"`), as its examples show and as [Eclipse BaSyx Go
components][basyx-go] send and expect it; the context is given by the path
suffix `$metadata` instead.

Hence the client renames the model types on the way, as the Python client
does: it removes the suffix `Metadata` before sending a metadata instance, and
adds it to the model type of every received instance before de-serializing it
with aas-core3.2-golang. The metadata leaves out the children, so only the
model type at the top level of each instance, or of each item of a page, needs
renaming, in place on the freshly parsed JSON. The renaming lives in
`internal/metadata`. A server which sends the model types of
aas-core3.2-golang, such as `"modelType": "PropertyMetadata"`, is not
conformant, and the client gives an `*UnexpectedResponseError`.

### Value-Only

The operations with the path suffix `$value` exchange the ValueOnly
serialization of Part 1, which keeps only the values of the submodel elements.
For example, a property `speed` of type `xs:int` with the value `"5"` becomes
`5`, and a collection `motor` with that property becomes `{"speed": 5}`.

**Getting gives JSON.** The ValueOnly serialization can not be parsed without
knowing the structure behind it: a range `{"min": 1, "max": 5}` looks exactly
like a collection with the properties `min` and `max`, and a file looks
exactly like a blob. Hence the functions which get the values return plain
JSON, `types.JsonObject` for a submodel and `types.JsonValue` for a submodel
element, as the pages of aas-core3.2-golang hold them
(`types.IGetSubmodelElementsValueResult`). The users who know the structure,
for example from the operations `$metadata`, parse the parts further, such as
a range with `jsonization.RangeValueFromJsonable`.

The client parses the JSON with aas-core3.2-golang
(`jsonization.JsonValueFromJsonable`), which gives every number as a
`float64`, as the SDKs of aas-core in the other languages do, and accepts only
the integers which a `float64` represents exactly (the safe integers up to
2^53 - 1, which is also the limit of Part 1 for the ValueOnly serialization).

**Patching takes the instances.** The other direction is always determined:
the ValueOnly serialization follows from a submodel or a submodel element
itself. Hence the functions which patch the values take the instances of the
package `types`, as all the other functions do, and the client serializes
them. This spares the users writing the ValueOnly serialization by hand, which
is easy to get wrong (`"5"` instead of `5` for an `xs:int`). The client
returns an error matching `client.ErrInvalidArgument` before sending anything
if an instance has no ValueOnly serialization (an operation or a capability),
if a number or a boolean is not valid for its value type as aas-core3.2
verifies it (such as `0x1p4` or `1e3` for an `xs:decimal`, or `200` for an
`xs:byte`; `strconv` would read them), or if a value can not be represented
in JSON (an `xs:double` of `INF`, an
integer out of the safe range, or an `xs:decimal` with a fraction which a
`float64` does not represent exactly, such as `12345678901234567.89`, which
would otherwise be rounded silently).

The serialization lives in `internal/valueonly`, and follows the same rules as
the Python client: the prose, the data type to value mapping and the examples
of Part 1, the OpenAPI of Part 2, and [Eclipse BaSyx Go components][basyx-go]
where they are silent. In particular, the elements without a value are left
out, except in a submodel element list, where they are `null` so that the
indices are the same as in the normal serialization. The integers, and the
`xs:decimal`s without a fraction in their lexical form, are written without
one (`5`); the other numbers, every `xs:double` and `xs:float` and the
`xs:decimal`s with a fraction, are written as Python writes a float, with a
fraction also if they are integral (`5.0`, `9007199254740992.0`, `1e+16`),
since the Python client holds them as floats. Both clients serialize the same
instances to the same bytes; the shared golden files and a table of the bytes
of `json.dumps` of Python check this.

**Specific asset IDs.** Part 1 and Part 2 disagree on the specific asset IDs
of an entity. The prose of Part 1 keeps them in the ValueOnly serialization as
they are in the normal one, an array of specific asset IDs with `name`,
`value` and the optional attributes. The OpenAPI of Part 2, the JSON schema
of Part 1 and aas-core give an array of objects with a single key instead,
the name mapped to the value (`[{"serialNumber": "1234"}]`), which drops the
other attributes. The client follows the prose of Part 1, as [Eclipse BaSyx
Go components][basyx-go] v1.1.5 do, which produce and accept only that form.
The testing client accepts both forms from a
server: when it compares the values read from a server with those which follow
from the normal view (package `testingclient/routes`), it compares the
specific asset IDs by their names and values if the serializations differ
otherwise.

**The pages.** The OpenAPI types the result of `GetAllSubmodels-ValueOnly` as
a single submodel value, a JSON object, which can not hold a page of several
submodels. aas-core3.2-golang follows the prose of Part 2 and [Eclipse BaSyx
Go components][basyx-go] instead, and so does the client: the page is an
array of submodel values.

The result of `GetAllSubmodelElements-ValueOnly` is a different case: the
OpenAPI types it as a single JSON object keyed by the ID-shorts of the
elements, which does hold several elements. aas-core3.2-golang and
[Eclipse BaSyx Go components][basyx-go] give it as an array of JSON objects
with a single key, the ID-short of the element, which keeps the order of the
elements in the submodel. The client accepts both forms and gives the array:
it turns an object into the array in the order of its keys in the body of the
response, although JSON gives the keys of an object no meaning of order
(`jsonbody.ElementValuePageAdapter`).

### Paths

The operations with the path suffix `$path` give the ID-short paths of the
submodel elements, such as `motor.speed` and `readings[0]`. The paths always
start at the top-level elements, and the paths of an element include its own
path.

The operations on a single submodel or element give a bare JSON array of
paths, which aas-core3.2-golang does not de-serialize on its own (it only
knows the pages, `types.IGetPathItemsResult`). The client parses these arrays
itself into a `[]string`. As everywhere else, the client checks only the
structure, and the testing client verifies the paths with
`verification.MatchesPathItem`.

Part 2 gives the page of `GetAllSubmodels-Path` as a single flat array of
paths over all the matching submodels. The paths carry no identifier of their
submodel, so the users filter by the ID-short or the semantic ID, or get the
paths of a single submodel. The limit of the pages applies to the paths.

### Invocation of Operations

An operation (the submodel element `Operation`) is invoked either
synchronously, with `/invoke`, or asynchronously, with `/invoke-async`. Both
come in the normal form, with the arguments as operation variables
(`types.IOperationRequest`), and in Value-Only, with the arguments as a
mapping of ID-shorts to values (`types.IOperationRequestValueOnly`).

**A failed operation is a result.** The server gives the result of an
operation with 200 also when the operation failed, and sets its execution
state to `types.ExecutionStateFailed`. Hence the client returns no error in
this case, and the users check `ExecutionState()` and `Success()` of the
result. An error means that the invocation itself failed, for example, 405 if
the element is not an operation.

**The handle comes from the location.** The server accepts an asynchronous
invocation with 202, and gives the status endpoint
`.../operation-status/{handleId}` in the header `Location`, without a body.
`InvokeOperationAsync` takes the handle from the last segment of that path,
and returns it as a `types.IOperationHandle`. Part 2 defines the status only
at `.../operation-status/{handleId}`, also for a ValueOnly invocation, but
some servers append `/$value` to the location of the status of a ValueOnly
invocation, as Part 2 does to the endpoint of its result. The client accepts
such a location of an invocation, not of a bulk operation, and takes the
handle from the segment before `/$value`; the testing client reports it, and
the users get the result with `GetOperationAsyncResultValueOnly`. The client never makes up a
handle, but only sends back the one from the `Location`, which is already in
the form the server expects. Hence it does not encode the handle in base64url
again, but only escapes it as a path segment. This works with the servers
which encode their handles in base64url, and with those which use them as they
are ([Eclipse BaSyx Go components][basyx-go] give handles such as
`SMREPO-ASYNC-0WWh...`).

**The status follows the redirect.** While the operation runs, the status
endpoint gives a `types.IBaseOperationResult` with
`types.ExecutionStateRunning`. Once the operation is finished, the endpoint
redirects with 302 to the result. The client follows this redirect, but only
to the origin of the server (the same scheme, host and port as the base URL),
since it sends the same headers, including the credentials, as to the status;
otherwise it gives an `*UnexpectedResponseError` (see
[Redirects](#redirects)). Hence `GetOperationAsyncStatus` gives the actual
state of the finished operation (`Completed`, `Failed`, `Canceled` or
`Timeout`), not just the fact that it is finished, and only the status,
without the arguments. The users fetch the arguments with
`GetOperationAsyncResult` or `GetOperationAsyncResultValueOnly`.

The client does not poll on its own, since how often and how long to poll
depends on the application; the doc comment of `InvokeOperationAsync` shows a
loop with a `time.Ticker` and the context. The handling lives in
`internal/invocation`, so that the AAS Repository API and the Submodel API
reuse it for their variants of the operations.

### History and Signatures

**History.** The operations `$history` give the version of an AAS or a
submodel which was valid at a point in time, `date`. The version is the state
as stored by the server, not the attribute `version` of the administrative
information, and which changes make a new version is up to the server. The
option `Date` is optional: without it, the server gives the latest version.

**Signatures.** The operations `$signed` give an AAS, a submodel or a concept
description as a JSON Web Signature (JWS, RFC 7515) in the compact
serialization, as plain text. The payload is the JSON of the identifiable,
and the header carries the algorithm (`alg`, currently only RS256) and the
certificate chain of the signing key (`x5c`).

The client gives the JWS as a `string`, and does not verify it. A
verification is only worth something against the root certificates which the
users trust, and Part 2 leaves their exchange to the business partners over
another secure channel. Verifying against the certificate in the JWS itself
would prove nothing, and verifying against a fixed set of roots would require
a policy which belongs to the application. Hence the users verify the JWS
with a JWS library of their choice and their trusted certificates, and parse
the verified payload with aas-core3.2-golang, such as
`jsonization.SubmodelFromJsonable`. The client deliberately offers no function
to read the payload without the verification, since that would invite
skipping it.

The client checks only that the body is a JWS in the compact serialization. It
refuses the JWS as a JSON string in double quotes, as [Eclipse BaSyx Go
components][basyx-go] send it, for the same reason as the Python client: the
users hand the JWS to a JWS library, which follows the specification as well,
so the client does not hide a deviation which breaks later.

### Recent Changes

The operations `$recent-changes` list pages of changes instead of the
identifiables themselves: a change gives the identifier, when the
identifiable was created and last updated, and a few attributes to tell it
apart (the semantic IDs of a submodel, the asset IDs of an AAS). The users get
the identifiables they are interested in with the usual operations. The
operations are marked as experimental in Part 2 V3.2.

The filters are combined with "and", except `CreatedFrom` and `UpdatedFrom`,
which are combined with "or" between them; the doc comments say so, since it
differs from the other listings. The prose of Part 2 lists `semanticId` and
`idShort` as mandatory inputs, while the OpenAPI makes them optional query
parameters; the client follows the OpenAPI, as for all the parameters.

Part 1 defines `createdAt` and `updatedAt` of the administrative information
as data of the model, and Part 2 does not say whether a server records them
itself. According to the maintainers of [Eclipse BaSyx Go
components][basyx-go], the API task force decided that they are the data of
the users: a generic server does not set them
([basyx-go-components#821][basyx-go-821]). Hence the times of
`$recent-changes`, and the filters `CreatedFrom` and `UpdatedFrom` of the
listings, refer to `createdAt` and `updatedAt` as the users wrote them, and an
identifiable without them is never selected by these filters nor listed among
the recent changes. The live tests set the times.

### Query

The query operations, such as `QuerySubmodels` (`POST /query/submodels`) and
`QueryAssetAdministrationShells` (`POST /query/shells`), send a query in the
AAS Query Language as the JSON body, and give a page of the matching objects.
aas-core3.2-golang formalizes the query language, so the users pass the query
as a `types.IQuery`, and the client serializes it like any other payload.

The result depends on the query: the full objects by default, or only their
identifiers if the query states `"$select": "id"`. aas-core3.2-golang does not
formalize these results, since an item which is either an object or a string
is no union of classes. Instead of a single function with such a result, which
every caller would have to narrow, we implement each of these operations by
two functions with typed results:

* `QuerySubmodels` and `QueryAssetAdministrationShells` give the pages of the
  full objects as the pages of aas-core3.2-golang
  (`types.IGetSubmodelsResult` and
  `types.IGetAssetAdministrationShellsResult`), and
* `QuerySubmodelIDs` and `QueryAssetAdministrationShellIDs` give the pages of
  the identifiers as `*client.IDsResult`, which `client.All` iterates as well.

Each function returns an error matching `client.ErrInvalidArgument` before
sending anything if the query selects the other kind of result. The same
holds for the concept descriptions and the descriptors in the registries, such
as `QuerySubmodelDescriptors` and `QuerySubmodelDescriptorIDs`, for the same
reasons as in the Python client: the prose of Part 2 gives both results as
"descriptors or identifiers" although the OpenAPI disagrees with itself.

The paging metadata of a query result may state the `resultType` (such as
`Submodel` or `Identifier`), which the paging metadata of aas-core3.2-golang
does not know. The client checks that it matches the kind of result which was
asked for, and removes it before the de-serialization, together with the
other properties of the server (see [Pagination](#pagination)). The OpenAPI requires
the paging metadata in all the query results except
`QueryResultAssetAdministrationShell`; the client accepts a missing paging
metadata there as a page without a cursor, and refuses it elsewhere.

aas-core3.2-golang formalizes the query language differently from the schema
`Query` of the OpenAPI. Hence the unit tests check, as in the Python client
and on the same test data, that the client sends exactly what the
specification allows: the examples of queries in Part 2 are sent unchanged,
for every comparison and every pair of operand kinds aas-core3.2-golang
accepts the query if and only if the schema does, and these queries together
cover every class of the query language. A query which can not be serialized
to JSON, such as one with a number literal which is not finite, is refused
before anything is sent.

The row-wise filters are a known defect of Part 2 V3.2
([aas-specs-api#700][aas-specs-api-700]). [Eclipse BaSyx Go
components][basyx-go] already implement the proposed `$match`
([basyx-go-components#824][basyx-go-824]), but `types.IQueryFilter` has no
`$match`, since Part 2 V3.2 does not define it, so the client can not send it
until the specification is fixed.

### Bulk Operations

The registries create, replace and delete many descriptors at once with the
bulk operations at `/bulk/shell-descriptors` and `/bulk/submodel-descriptors`.
The body is a JSON array of at least one item, as the OpenAPI requires: the
descriptors to be created or replaced, or the identifiers of the descriptors
to be deleted. The client refuses an empty slice before sending anything. For
the bulk deletion of the shell descriptors, we follow the OpenAPI (an array of
strings) over the prose, as for all the wire formats.

The bulk operations follow the asynchronous invocation of operations, with
three differences, which the package `asyncbulk` implements:

* The server accepts a bulk request with 202 and the status endpoint
  `/bulk/status/{handleId}` in the header `Location`; the client takes the
  handle from it as for the invocations. Both registries serve the status and
  the result at the same paths, so `asyncbulk` takes the server of the
  registry which accepted the request.
* **The status does not follow the redirect.** Once a bulk operation is
  finished, its status redirects with 302 to `/bulk/result/{handleId}`, and
  the server may delete the result once it has been fetched, as [Eclipse BaSyx
  Go components][basyx-go] do. Following the redirect would fetch the result,
  and the users could not fetch it afterwards. Hence the client does not
  follow it (see [Redirects](#redirects)), and `BulkGetAsyncStatus` gives an
  `*asyncbulk.BulkStatus`, which tells whether the bulk operation is
  finished (`Finished`), and gives the status and `Retry-After` (as a
  `*time.Duration`) while it runs. It is a pointer, so that a failed call can
  not look like a finished one.
* **A failed bulk operation is an error.** The result has no content if all
  the items were processed (204), and the messages of the failed items with
  400 otherwise, since a bulk operation is atomic. Hence `BulkGetAsyncResult`
  returns `nil` on success, and an `*HTTPError` matching `client.ErrBadRequest`
  with the messages otherwise.

The OpenAPI names the bulk creation of the submodel descriptors
`BulkPostSubmodel`, so the function is `BulkPostSubmodel` by the naming
conventions, although it creates descriptors.

### Discovery

The Basic Discovery API links the identifier of an AAS to the IDs of its
asset. The global asset ID is given as a specific asset ID with the predefined
name `globalAssetId` (Constraint AASd-116), so the links are a
`[]types.ISpecificAssetID` for an AAS, and the searches match all the given
links. `GetAllAssetAdministrationShellIdsByAssetLink` takes them in the query,
serialized to JSON and encoded in base64url, while
`SearchAllAssetAdministrationShellIdsByAssetLink` takes them as
`[]types.IAssetLink` in the body, so that also many links fit. Both give pages
of the identifiers as `*client.IDsResult`.

### AASX Packages

The AASX File Server API stores packages with their content and the
identifiers of the shells which they contain. The uploads stream as described
in [Streaming](#streaming), with the content type of the part fixed to
`application/asset-administration-shell-package`, as the OpenAPI encodes it.
The identifiers of the shells are the multipart field `aasIds`, which the
client sends as one part per identifier, as text in UTF-8 (RFC 7578, section
4.3), before the file.

The asynchronous upload (`PostAsyncAASXPackage`) differs from the other
asynchronous operations in two ways: the server gives the handle as a
`types.IOperationHandle` in the body of the 202, and since the handle comes as
it is, and not as a location, the client encodes it in base64url for the paths
of the status and the result, as the OpenAPI requires. The status redirects to
the result once the upload is finished, and the client follows it, since the
result stays available.

### Serialization

`GenerateSerializationByIds` gives an environment with the requested shells
and submodels, and, if asked, the concept descriptions which they refer to.
The format is an input of the operation in Part 2, which the HTTP API maps to
the header `Accept`; it is the option `SerializationFormat` of the type
`serialization.Format`, the only option which is not a query parameter. The
conformance check makes an exception for it.

The function always streams the serialization as a `*client.Download`,
whatever the format, since an environment can be large and an AASX package is
binary; the users parse the JSON with `jsonization.EnvironmentFromJsonable`
themselves, as the doc comment shows.

The specification is inconsistent about the formats: the prose lists only JSON
and XML, the OpenAPI adds `application/aas+zip` for the AASX package, and the
tables give other media types. We follow the OpenAPI for the wire spellings,
as everywhere, so `serialization.FormatAASX` is `application/aas+zip`. The
client always sends the format, with XML as the default of the prose, so that
the result does not depend on a default of the server.

### Profiles

The specification defines service specification profiles (for example, the
read-only profile of the Submodel Repository) as subsets of the operations of
an API. We do not model profiles as types or packages, since there are about
30 of them and a server announces its profiles only at runtime through the
Description API.

The package `profiles` lists the profile identifiers as constants, together
with the functions each profile covers, by their qualified names (such as
`"submodelrepository.GetSubmodelByID"`), since Go functions can not be compared
or used as map keys. The users check which operations a server supports with
`profiles.FunctionsOf(…)` on the result of
`description.GetSelfDescriptionProfiles`.

aas-core3.2-golang gives the profiles of a description as the enumeration
`types.ServiceSpecificationProfileEnum`, while the OpenAPI gives them as
strings and lets a server list proprietary profiles, which [Eclipse BaSyx Go
components][basyx-go] do. Hence, as in the Python client,
`description.GetSelfDescription` drops the profiles and the properties which
aas-core3.2-golang does not know before it de-serializes the description, and
`description.GetSelfDescriptionProfiles` gives all the profiles as strings,
in the order of the server.

If the users call an operation the server does not implement, the server
either responds with 501 (`client.ErrNotImplementedByServer`), or refuses the
action due to its profile with 403 (`client.ErrForbidden`), the same as for a
missing role. A 405 (`client.ErrMethodNotAllowed`) means that the request
does not fit the requested resource.

## Authentication

The library does not implement any login mechanism. Every login mechanism
lives in the `*http.Client`:

* OIDC, OAuth 2, basic authentication and API keys: a wrapping
  `http.RoundTripper` which sets the header `Authorization` (or the header of
  the API key) only for the origin of the server, as `BearerTransport` below,
* mutual TLS: the client certificate in the `tls.Config` of the
  `*http.Transport`.

The `*http.Client` of `golang.org/x/oauth2/clientcredentials.Config.Client` is
not enough on its own: its `oauth2.Transport` adds the token to every request,
including a redirect which the `*http.Client` follows to another host (see
[Redirects](#redirects)). Its token source, `clientcredentials.Config.TokenSource`,
obtains and refreshes the tokens with the client credentials flow, and plugs
into `BearerTransport` as its `TokenProvider` (see below).

### Token Revocation

A token might become invalid at any time from outside the client: it expires,
the identity provider revokes it, or the application logs the user out. The
client supports this through the same three rules as the Python client:

1. **The client never caches credentials.** Every operation, and every page of
   a paged result, goes through the `*http.Client`. If the application swaps
   or invalidates the token, the next request uses the new one.
2. **The client does not retry.** A response with status 401 gives an
   `*HTTPError` matching `client.ErrUnauthorized`, which carries the header,
   including `WWW-Authenticate` (for example, `error="invalid_token"`).
3. **Refreshing is a transport concern.** The `oauth2.Transport` of
   `golang.org/x/oauth2` refreshes a token before it expires, but not after a
   401. We document a recipe of an `http.RoundTripper` which asks a token
   provider of the application for the token on every request, adds it only
   for the origin of the server, and retries once after invalidating the
   token on 401:

```go
type TokenProvider interface {
	Token(ctx context.Context) (string, error)
	Invalidate()
}

type BearerTransport struct {
	Base     http.RoundTripper
	Origin   string // such as "https://aas.example.com" or the base URL
	Provider TokenProvider
}

// originOf gives the scheme and the host of u, with the port only if u has
// one, in lower case, such as "https://aas.example.com". A URL which gives
// the default port explicitly is another origin here, so the token is left
// out rather than sent to the wrong host.
func originOf(u *url.URL) string {
	return strings.ToLower(u.Scheme + "://" + u.Host)
}

func (t *BearerTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	origin, err := url.Parse(t.Origin)
	if err != nil || originOf(req.URL) != originOf(origin) {
		// NOTE: Never send the token to another host, for example after a
		// redirect to an external file.
		return t.Base.RoundTrip(req)
	}

	resp, err := t.send(req)
	// NOTE: A request without a body, such as a GET, has no GetBody either.
	replayable := req.Body == nil || req.Body == http.NoBody || req.GetBody != nil
	if err != nil || resp.StatusCode != http.StatusUnauthorized || !replayable {
		return resp, err
	}

	// NOTE: Release the first connection before the retry.
	_, _ = io.Copy(io.Discard, resp.Body)
	_ = resp.Body.Close()

	t.Provider.Invalidate()

	retry := req.Clone(req.Context())
	if req.GetBody != nil {
		if retry.Body, err = req.GetBody(); err != nil {
			return nil, err
		}
	}
	return t.send(retry)
}

func (t *BearerTransport) send(req *http.Request) (*http.Response, error) {
	token, err := t.Provider.Token(req.Context())
	if err != nil {
		return nil, err
	}
	withToken := req.Clone(req.Context())
	withToken.Header.Set("Authorization", "Bearer "+token)
	return t.Base.RoundTrip(withToken)
}
```

With the client credentials flow of `golang.org/x/oauth2`, the token
provider wraps the token source of `clientcredentials.Config`, and starts a
new one to invalidate the token. The token source fetches the tokens with
`http.DefaultClient` unless its context carries another `*http.Client` under
`oauth2.HTTPClient`, and its `Token` takes no context, so the provider gives
it a client with a timeout and stops waiting when the request ends; otherwise
a stalled identity provider blocks every request:

```go
type ClientCredentials struct {
	Config *clientcredentials.Config

	mu     sync.Mutex
	source oauth2.TokenSource
}

func (c *ClientCredentials) Token(ctx context.Context) (string, error) {
	c.mu.Lock()
	if c.source == nil {
		// NOTE: The source keeps its context for the later tokens, so it
		// must not be the context of a single request.
		c.source = c.Config.TokenSource(context.WithValue(context.Background(),
			oauth2.HTTPClient, &http.Client{Timeout: 30 * time.Second}))
	}
	source := c.source
	c.mu.Unlock()

	type result struct {
		token *oauth2.Token
		err   error
	}
	// NOTE: Token of the source takes no context; the buffer lets the
	// goroutine finish after the request has given up.
	done := make(chan result, 1)
	go func() {
		token, err := source.Token()
		done <- result{token, err}
	}()
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case r := <-done:
		if r.err != nil {
			return "", r.err
		}
		return r.token.AccessToken, nil
	}
}

func (c *ClientCredentials) Invalidate() {
	c.mu.Lock()
	c.source = nil
	c.mu.Unlock()
}

config := &clientcredentials.Config{
	ClientID:     clientID,
	ClientSecret: clientSecret,
	TokenURL:     "https://idp.example.com/token",
	// NOTE: Without an AuthStyle, x/oauth2 retries a failed token request
	// with the other style, which doubles the time of a failing fetch.
	AuthStyle: oauth2.AuthStyleInHeader,
}

server := client.Server{
	HTTPClient: &http.Client{Transport: &BearerTransport{
		Base:     http.DefaultTransport,
		Origin:   "https://aas.example.com",
		Provider: &ClientCredentials{Config: config},
	}},
	BaseURL: "https://aas.example.com/api/v3.2",
}
```

An `http.RoundTripper` must not modify the request it receives, hence the
clones. Since the client sets `GetBody` for every body (see
[Transport](#transport)), the replay is always possible, also for the uploads
of large files, and a 401 means that the server did not process the request,
so replaying it is safe for non-idempotent operations as well.

A retry only happens if the transport actually reports the 401. A server often
rejects an invalid token before it reads the body of the request, and closes
the connection while the client is still sending a large upload; over a real
network, the reset of the connection might arrive before the response, and the
`*http.Client` then gives a connection error instead of the 401. The client
can not prevent this. The token provider makes it rarer by refreshing the
tokens shortly before they expire.

A server which validates JWT access tokens only locally (signature, expiry and
audience) does not notice a revocation at the identity provider until the
token expires. [Eclipse BaSyx Go components][basyx-go] work this way. This is
a property of the server, and the client can not change it.

## Context and Concurrency

Every function takes a `context.Context` as its first parameter, and builds
its request with it. Cancelling the context, or reaching its deadline, aborts
the request, including a download which is being read and the pages of an
iteration which have not been fetched yet.

The functions are safe for concurrent use, as far as the `*http.Client` is,
which `net/http` guarantees for its own. Concurrency needs no interface of its
own: the users call the functions from as many goroutines as they like, for
example with `golang.org/x/sync/errgroup` to crawl thousands of submodels.
This is the main difference to the Python client, which is synchronous for
now and plans a second, `asyncio` interface.

The specification uses "async" for something different: the AASX Async File
Server API, the Async Bulk APIs of the registries and the asynchronous
invocation of operations are server-side asynchronous operations, where the
client polls a handle for the result. These are ordinary functions of the
client, and keep the names of the specification, such as
`submodelrepository.InvokeOperationAsync`.

## Cross-checking against the OpenAPI

Since we map the operations by hand, we need a mechanical check that the
mapping coincides with the OpenAPI. Our functions follow strict conventions,
so we check them in two parts against the vendored OpenAPI in
`testdata/openapi`. The unit test runs both parts on every commit.

The **static part** parses the sources of the API packages of the client with
`go/parser` and `go/ast`, without running them; it skips `internal/`,
`testdata/` and `testingclient/`. It reads the operation each function
implements from its doc comment (see [Operations in the Doc
Comments](#operations-in-the-doc-comments)), and checks that:

* the operation exists, with the same method and path,
* the name of the function is derived from the operation ID (see [Naming
  Conventions](#naming-conventions)),
* the first two parameters are the `context.Context` and the `client.Server`,
* the following parameters are the path parameters, in order, and then the
  payload,
* the fields of the options type are the query parameters and the fields of a
  multipart body, and the function takes no options if there are none.

A unit test of the testing client (`testingclient/mirror_test.go`) checks that
it mirrors the client: the same packages, with the same functions,
signatures and doc comments. It finds the API packages with the same
discovery as the static part.

The API packages are discovered: they are the packages whose exported
functions state an operation. A small table assigns each API group of the
OpenAPI (a tag) to its package, so that the check also reports an operation in
the wrong package; a new API group needs a new row. The check finds
aas-core3.2-golang with `go list`, to read the names of its types. The variants of an operation (such as
`QuerySubmodelIDs` of `QuerySubmodels` and `GetSelfDescriptionProfiles` of
`GetSelfDescription`) are recognized by the rule of their names: a variant
extends the name of the function in the singular by a suffix, and lives next
to it.

The **dynamic part** executes the code. Go can not enumerate the functions of
a package at runtime, so a generator (`go generate`, from the same `go/ast`
pass) writes the list of all the exported functions of the API packages into a
file of the test, and a unit test checks that the list is up to date. Then:

1. Call each function through `reflect` with sentinel strings, example
   payloads of its parameter types and every option set, with an
   `*http.Client` whose `http.RoundTripper` records the request and stops with
   an error, so that no response is needed.
2. From each recorded request, derive the path template by replacing the
   encoded sentinels with `{parameterName}`, together with whether each path
   parameter was encoded in base64url or given as it is.
3. Check against the operation in the OpenAPI:
   * the method and the path template,
   * the encoding of the path parameters, as their descriptions require
     ("UTF8-BASE64-URL-encoded"),
   * the names of the query parameters, and their values: the encoding, the
     enumerations (such as `level`), the date-times, the integers and the
     booleans,
   * whether there is a request body, and its content type,
   * the media types in `Accept` against the media types of the responses,
     and
   * the result type against the schemas of the success responses.
4. List the operations of the OpenAPI which no function implements, the
   operations implemented in more than one package, and the API groups whose
   operations are spread over more than one package.

As much as possible is derived from the OpenAPI, so that a new version of the
OpenAPI is checked without changing the check: the result types (a schema
with the name of a type of aas-core3.2-golang is that type, an array a slice,
a paged result any page type whose items fit, a binary or a non-JSON response
a `*client.Download`, and a schema which aas-core3.2-golang does not model,
such as the ValueOnly serialization, `types.JsonObject` or `types.JsonValue`),
and the prefixes of the APIs relative to an endpoint (`/aas` and `/submodel`,
see [Navigating from a Registry](#navigating-from-a-registry)).

Only the deliberate deviations of the client from the OpenAPI are listed
explicitly, the same as in the Python client: the result types of
`GetSelfDescription`, `BulkGetAsyncStatus` and
`QueryAssetAdministrationShellDescriptors`, and the handles of the
asynchronous invocations and of the bulk operations, which the client takes
from `Location` and sends back as given.

The unit test also checks the check: it gives functions which break the
conventions on purpose, each in one way, and expects them to be reported.

## Testing Client

The testing client is the package tree `testingclient/` in the same module.
It mirrors the API packages of the client with the same package names,
function names and signatures, so switching between them is a matter of the
import path:

```go
import (
	// The client:
	// "github.com/eclipse-aascw/aas-client3.2-golang/submodelrepository"

	// The testing client, with the same package name:
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/submodelrepository"
)
```

Go has no contracts, so the testing client checks the requests and the
responses in plain code. A failed check is returned as an error which matches
`*testingclient.ViolationError` with `errors.As`, never as a panic, so that a
test reports it with `t.Fatal(err)` like any other error:

* **Preconditions** check the input, such as that the payload passes the
  package `verification`, and that the identifiers are not empty. This makes
  sure that a failure is due to the server, not the test.
* **Postconditions** check the response against the specification, such as:
  * the exact status code (for example, 201 for a successful `POST`),
  * the content type and the presence of the required headers (such as
    `Location`),
  * the payload passes the package `verification`,
  * the identity of the returned object (such as that `GetSubmodelByID`
    returns the submodel with the requested ID),
  * invariants of pagination (such as that a page does not exceed the
    requested limit),
  * the round trip (such as that the object returned by `PostSubmodel` equals
    the one sent), and
  * the consistency of the downloads (such as that the number of the received
    bytes equals `Content-Length`, if the server sent it).

The checks need the raw response besides the parsed value. The testing client
calls the function of the client with a shallow copy of the `*http.Client`
whose `http.RoundTripper` wraps the users' one and records the exchange: the
request, the status code, the headers and the body (for the downloads, the
number of bytes passing through). Hence the testing client calls the
operations only through the exported functions of the client, and the build
and parse functions of the API packages stay unexported (see [Build, Send,
Parse](#build-send-parse)). To check the responses, it reuses some internal
packages of the module: the URLs and the status codes
(`internal/exchange`), the JSON bodies (`internal/jsonbody`), the ValueOnly
serialization (`internal/valueonly`) and the bulk operations
(`internal/bulk`); the generator of the concurrent testing client reads the
API packages with `internal/conformance`. The Python client, in contrast,
shares its private functions with the testing client, which its contracts
need.

The checks are the same as in the Python testing client, which describes them
in detail: the error responses (a server error is always a violation, except
501; every rejection carries a `Result`; a 501 only beyond the declared
profiles; every 201 carries a `Location`), the routes to a submodel (package
`testingclient/routes`), and the arguments, which the client must not change.
The testing client checks the arguments by serializing them with
`jsonization` before and after the call, since aas-core3.2-golang has no deep
copy.

**Sequential.** The packages `testingclient/sequential/…` mirror the testing
client, and check the effect of every operation which changes the server: the
server stores what it accepted, nothing else changes, a patch of the metadata
leaves the values as they were, a `PUT` answers 201 exactly when the resource
did not exist before, a deleted resource is gone, a rejected request has no
effect, and the asynchronous requests move only forward and keep their
outcome. They read the affected resources before and after the call. The
package `testingclient/sequential/interrupted` drops the connection in the
middle of a request with a large body, and checks that the server keeps
either the old or the complete new resource. Use the sequential testing client
against a server which only the tests use, and from a single goroutine.

**Concurrent.** The packages `testingclient/concurrent/…` record the writes
and the reads in a history, and check every read of a resource by its
identifier against the writes: not invented, regular and, recorded but not
enforced by default, atomic. The history is carried by the `*http.Client` of
the server, so the signatures stay the same as in the client. The packages are
generated from the testing client by a generator under `internal/`, which
lists the tracked operations; a unit test checks that they are up to date. A
write through the shell stops checking the reads of the submodel, which the
Submodel Repository API serves at the same base URL in an AAS environment. A
resource which is also written in another way (the concurrent packages of the
Submodel API or the AAS API at its endpoint, a separate service on the same
database, or the synchronization of a registry) must be written through one
API only, or its reads may be blamed for writes which the history did not see.

**Same module.** The testing client needs no dependency the client does not
have, so it lives in the same module and is released with it. The users who
do not import it do not compile it. A change of the client changes the testing
client in the same pull request, and the unit tests check that the testing
client mirrors the client.

## Documentation

The reference documentation is the doc comments, rendered on pkg.go.dev.
Besides it:

* **Examples.** Every API package, `client`, `profiles` and `testingclient`
  have `Example…` functions in their `example_test.go`, such as
  `ExampleGetAllAssetAdministrationShells` and `client.ExampleHTTPError`,
  which pkg.go.dev shows next to the functions. They run against a fake server
  of `net/http/httptest`, and `go test` checks their `// Output:`, so the
  examples can not go stale. The example of the README is the `Example` of
  `submodelrepository`, and a unit test checks that both have the same code.
* **Getting started.** The [README](../README.md) and
  [getting-started.md](getting-started.md) walk through the most common
  tasks: starting a local server with the Docker Compose setup of the live
  tests, connecting to a server, listing the shells, reading a submodel and a
  value, downloading a file, handling the errors, and logging in (by
  reference to [Authentication](#authentication)).
* **Index of the operations.** `docs/operations.md` lists all the operations
  of the specification, grouped by API, each with its operation ID, method,
  path and the function which implements it. It is generated from the
  `Implements` lines by `go generate`, and a unit test checks that it is up to
  date.
* **Design.** This document.

## Testing

### Unit Tests

The unit tests use an `*http.Client` with a fake `http.RoundTripper`, which
records the requests and returns prepared responses. They need no network.

* For every operation, we check the exact request (method, URL with the
  encoded identifiers and query, headers and body) and the parsing of the
  response against golden files in `testdata/`. The golden files are the same
  files as in the Python client, in the same layout (such as
  `testdata/submodel_repository/get_submodel_by_id/request.txt`), so both
  clients send the same bytes for the same call. A test re-records them in
  record mode, set with the environment variable
  `GITHUB_COM_ECLIPSE_AASCW_AAS_CLIENT3_2_GOLANG_TEST_RECORD_MODE=1`, as in
  aas-core3.2-golang.
* We check the mapping of each status code to the errors, including the
  parsing of `Result` messages.
* We check the pagination and the handling of invalid payloads.
* We check the streaming against a local server of `net/http/httptest`: the
  uploads are sent with `Content-Length` and without chunked transfer
  encoding, a replayed upload sends the same bytes, the downloads arrive in
  chunks, and the connection is released when a download is closed in the
  middle.
* We check that the uploads and downloads of a file larger than the memory
  budget of the test (say, 1 GiB, generated on the fly) pass through without
  the memory of the process growing with the size of the file.
* We run the conformance check against the OpenAPI (see [Cross-checking
  against the OpenAPI](#cross-checking-against-the-openapi)).

`testdata/` has a `go.mod` of its own, as in aas-core3.2-golang, so the golden
files and the vendored OpenAPI are not part of the module which the users
download.

### Live Tests

The live tests run the client and the testing client against real servers.
They live in `livetests/`, and are skipped unless their environment variables
are set:

* We use [Eclipse BaSyx Go components][basyx-go], which implement the API
  v3.2, started with the same Docker Compose files as the Python client: the
  three repositories, the two registries, the discovery, the AASX file server
  and the AAS environment, pinned by their digests, without access
  control. The runner can also start FA³ST and the Eclipse AASX Server
  instead, with the other Compose files of the Python client.
* The tests read the base URLs from the same environment variables as the
  Python client (`AAS_CLIENT3_2_LIVE_SUBMODEL_REPOSITORY_URL` and so on), so
  one running setup serves both clients. A small program under `internal/`
  (`go run ./internal/livetests/runner`) starts the servers, waits until
  they respond, runs `go test ./livetests/...` and stops the servers.
* The tests are agnostic of the server, so they also run against other
  servers, such as Eclipse BaSyx Java or FA³ST.
* The known problems of a server are marked, with a note naming the issue of
  the server, so that the runs stay green. Go has no expected failures, so a
  small helper runs the marked check and fails the test if the problem no
  longer occurs; a fix of the server then shows up as a failure which asks to
  remove the mark, as an unexpected success does in the Python client. The
  marks are the same as in the Python client.
* The tests follow the cursors with `followCursors` (`livetests/pagination_test.go`)
  instead of `client.All`. It fails the test after 100 empty pages in a row,
  so that a server which gives a new cursor on every empty page, as the
  Eclipse AASX Server 3.1 does for the shell descriptors, does not keep the
  run going until the timeout of `go test`. The Python client does the same.
* The default configuration covers all the operations, the pagination, the
  content variants, and large file attachments and AASX packages. The
  getting-started test runs the examples of the README against the servers;
  the unit tests run the same example against a fake server (see
  [Documentation](#documentation)).
* The target `basyx-go-oidc` (`docker-compose.oidc.yml`) runs the tests of
  authentication (`livetests/oidc_test.go`): the Submodel Repository of BaSyx
  Go with ABAC, which checks the JWT access tokens itself (signature, expiry
  and audience, against the keys of the issuers in its trustlist), behind an
  nginx reverse proxy, with Keycloak as the identity provider. The tests copy
  the recipe of [Token Revocation](#token-revocation), which must stay the
  same as here, and obtain the tokens with the client credentials flow over
  `net/http`, since the module does not depend on `golang.org/x/oauth2`. They
  check that:
  * a token is accepted, a forged one gives 401, and a request without a
    token is denied (BaSyx Go treats it as anonymous, and its access rules
    deny it with 403; a server without anonymous access answers 401),
  * the download of a `File` element whose value is an external URL, which
    BaSyx Go redirects (302) to another origin of the proxy, reaches that
    origin without the token, and
  * after a real expiry (Keycloak issues the tokens of the test client for 5
    seconds), a GET and a PUT get 401, the provider is asked for a new token,
    and the retry succeeds.

  The runner generates the client secret on every start, and Keycloak
  substitutes it in the realm on import, so no secret is in the repository.
  The tests are skipped unless the variables `AAS_CLIENT3_2_LIVE_OIDC_…` are
  set; the other live tests do not run against this target.

The live tests run on a developer's machine whenever deemed necessary.

### Continuous Integration

CI runs the same checks as aas-core3.2-golang: `gofmt`, `go vet`, the unit
tests on the Go version of `go.mod` and on the latest stable Go, with the race
detector and coverage, `govulncheck`, and the REUSE check. It also runs
`golangci-lint` with the configuration in `.golangci.yml`: the standard
linters, `revive` and `unparam`, and checks that the tests of every package of
the testing client run it (`bash _dev_scripts/check_testingclient_coverage.sh`,
which lists the packages that only the tests of other packages run).

## Releases

The client is released as the Go module
`github.com/eclipse-aascw/aas-client3.2-golang`, with tags such as `v1.0.0`.
Its major version follows its own API, not the version of the specification,
which the name of the module already carries; a later version of Part 2 gets
a module of its own, as aas-core does. The client depends on a release of
aas-core3.2-golang, and its releases list the version they were tested with.

[part2]: https://industrialdigitaltwin.io/aas-specifications/IDTA-01002/v3.2/index.html
[client-python]: https://github.com/eclipse-aascw/aas-client3.2-python
[python-design]: https://eclipse-aascw.github.io/aas-client3.2-python/design.html
[aas-core-golang]: https://github.com/eclipse-aascw/aas-core3.2-golang
[aas-specs-api]: https://github.com/admin-shell-io/aas-specs-api/tree/v3.2.0
[entire-collection]: https://github.com/admin-shell-io/aas-specs-api/blob/v3.2.0/Entire-API-Collection/V3.2.yaml
[schemas]: https://github.com/admin-shell-io/aas-specs-api/blob/v3.2.0/Part2-API-Schemas/openapi.yaml
[basyx-go]: https://github.com/eclipse-basyx/basyx-go-components
[basyx-go-821]: https://github.com/eclipse-basyx/basyx-go-components/issues/821
[basyx-go-824]: https://github.com/eclipse-basyx/basyx-go-components/issues/824
[aas-specs-api-700]: https://github.com/admin-shell-io/aas-specs-api/issues/700
