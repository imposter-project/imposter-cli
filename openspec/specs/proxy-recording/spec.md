# proxy-recording Specification

## Purpose
The `imposter proxy [URL]` command runs a local HTTP proxy in front of an upstream endpoint, forwards each request to it, and records the HTTP exchanges as response files plus an Imposter REST plugin configuration. This lets users capture real traffic from an existing service and replay it later as a mock.

## Requirements

### Requirement: Upstream URL and listening port
The CLI SHALL provide a `proxy [URL]` command that requires exactly one positional argument, the upstream base URL. It SHALL listen for HTTP requests on the port given by `-p`/`--port`, defaulting to `8080`. If the upstream URL cannot be parsed, the CLI MUST abort with an error before serving requests.

#### Scenario: Start with default port
- **WHEN** the user runs `imposter proxy https://example.com`
- **THEN** the CLI listens on port 8080 and proxies requests to `https://example.com`

#### Scenario: Custom port
- **WHEN** the user runs `imposter proxy https://example.com -p 9000`
- **THEN** the CLI listens on port 9000

#### Scenario: Missing upstream URL
- **WHEN** the user runs `imposter proxy` with no arguments
- **THEN** the command fails with an argument error

### Requirement: Request forwarding
For every request other than `/system/status`, the CLI SHALL forward the method, path (appended to the upstream base URL), query string, body and headers to the upstream, and SHALL return the upstream status code, headers and body to the client. Hop-by-hop headers (such as `Connection`, `Keep-Alive`, `Transfer-Encoding` and `Upgrade`) and `Accept-Encoding` SHALL NOT be copied. If the upstream request fails, the CLI SHALL respond with HTTP 502 Bad Gateway and SHALL NOT record the exchange.

#### Scenario: Proxied GET with query string
- **WHEN** a client sends `GET /pets?limit=10` to the proxy for upstream `https://example.com`
- **THEN** the proxy requests `https://example.com/pets?limit=10` and returns the upstream response to the client

#### Scenario: Upstream unreachable
- **WHEN** the upstream cannot be reached
- **THEN** the proxy responds with status 502 and no recording is made

### Requirement: Status endpoint
The CLI SHALL serve `/system/status` locally, responding with `ok`, without forwarding the request to the upstream or recording it.

#### Scenario: Status check
- **WHEN** a client requests `/system/status` on the proxy
- **THEN** the proxy responds with body `ok` and the upstream is not contacted

### Requirement: TLS verification control
The CLI SHALL verify upstream TLS certificates by default. When `--insecure` is given, the CLI SHALL skip TLS certificate verification for upstream requests.

#### Scenario: Self-signed upstream without insecure flag
- **WHEN** the upstream presents a self-signed certificate and `--insecure` is not given
- **THEN** the proxy responds with status 502

#### Scenario: Self-signed upstream with insecure flag
- **WHEN** the upstream presents a self-signed certificate and the user runs `imposter proxy https://localhost:8443 --insecure`
- **THEN** the request is forwarded and the upstream response is returned to the client

### Requirement: Output directory and configuration file
The CLI SHALL record exchanges into the directory given by `-o`/`--output-dir`, defaulting to the current working directory, and SHALL write there a config file named `<host>-config.yaml`, where `<host>` is the upstream host name suffixed with `-<port>` when the upstream URL has an explicit port. It SHALL use `plugin: rest` and be rewritten after each recorded exchange to list all exchanges so far. If the file already exists at startup, the CLI MUST abort with an error.

#### Scenario: Configuration file name for a host without port
- **WHEN** the user runs `imposter proxy https://example.com` and a request is proxied
- **THEN** the CLI writes `example.com-config.yaml` in the current working directory with `plugin: rest`

#### Scenario: Configuration file name for a host with port
- **WHEN** the user runs `imposter proxy http://localhost:8081 -o ./recordings` and a request is proxied
- **THEN** the CLI writes `./recordings/localhost-8081-config.yaml`

#### Scenario: Existing configuration file
- **WHEN** `example.com-config.yaml` already exists in the output directory and the user runs `imposter proxy https://example.com`
- **THEN** the CLI aborts with an error that the config file already exists

### Requirement: Recorded resources
For each recorded exchange the CLI SHALL add a resource containing the request path, the request method, the upstream status code, and, when the request has a query string, a `queryParams` map holding the first value of each query parameter. When the response body is non-empty, the resource SHALL reference the recorded response file by its path relative to the output directory; when the body is empty, no response file SHALL be written or referenced.

#### Scenario: Request with query parameters
- **WHEN** `GET /test?param1=value1&param2=value2` is proxied and the upstream responds with status 200
- **THEN** the recorded resource has `path: /test`, `method: GET`, query parameters `param1: value1` and `param2: value2`, and response `statusCode: 200`

#### Scenario: Empty response body
- **WHEN** the upstream returns an empty body
- **THEN** the resource is recorded without a response `file`

### Requirement: Response file naming and structure
By default the CLI SHALL write each response body under the output directory in subdirectories mirroring the request path, named `<METHOD>-<last segment>` (`index` for the root path). With `--flat`, the CLI SHALL write all files directly into the output directory, named `<host>-<METHOD>-` plus the path segments joined with `_`. A SOAP action SHALL be appended as `_<action>`, with `/`, `:` and `.` replaced by `_`.

#### Scenario: Hierarchical file for a nested path
- **WHEN** `GET /a/b` is proxied without `--flat` and the response has no recognised extension
- **THEN** the response is written to `a/GET-b.txt` under the output directory

#### Scenario: Flat file for a nested path
- **WHEN** `GET /a/b` is proxied to upstream `https://example.com` with `--flat`
- **THEN** the response is written to `example.com-GET-a_b.txt` in the output directory

#### Scenario: Root path
- **WHEN** `GET /` is proxied without `--flat`
- **THEN** the response file is named `GET-index` plus the derived extension

#### Scenario: SOAP 1.1 request
- **WHEN** `POST /` is proxied with header `SOAPAction: "http://example.com/service/GetUser"`
- **THEN** the response file is named `POST-index_http___example_com_service_GetUser.txt` (given a `.txt` extension)

### Requirement: Response file name collisions
The CLI SHALL NOT overwrite an existing response file. If the chosen response file name already exists, the CLI SHALL append `_` and a hash of the request URL to the name (before the extension) and, if that name also exists, SHALL additionally insert `_` and a UUID before the hash.

#### Scenario: File name already in use
- **WHEN** `GET /?page=1` has been recorded to `GET-index.txt` and `GET /?page=2` then returns a different response body
- **THEN** the second response is written to `GET-index_<url hash>.txt` and `GET-index.txt` is left unchanged

### Requirement: Response file extension
When the last path segment of the request has no file extension, the CLI SHALL derive the response file extension from the `filename` directive of the response `Content-Disposition` header if present, otherwise from the response `Content-Type` using the system MIME type mappings, otherwise SHALL use `.txt`. When the last path segment already has an extension, no further extension SHALL be added.

#### Scenario: Content-Disposition filename
- **WHEN** the response to `GET /` has `Content-Disposition: attachment; filename=hello.html`
- **THEN** the response file is named `GET-index.html`

#### Scenario: No content metadata
- **WHEN** the response to `GET /` has neither `Content-Disposition` nor `Content-Type`
- **THEN** the response file is named `GET-index.txt`

### Requirement: Response deduplication
The CLI SHALL write identical response bodies only once per session and SHALL reference the existing file from subsequent resources whose response body is byte-for-byte identical.

#### Scenario: Two endpoints return the same body
- **WHEN** `GET /a` and `GET /b` both return the same response body
- **THEN** only one response file is written and both resources reference it

### Requirement: Duplicate request handling
The CLI SHALL treat requests as duplicates when they share the same method, full URL and SOAP action. The `-i`/`--ignore-duplicate-requests` flag SHALL default to `true`, in which case duplicate requests are still proxied but not recorded. When it is set to `false`, each duplicate SHALL be recorded as an additional resource, and any new response file written for it SHALL have a UUID prefix on its base file name.

#### Scenario: Repeated request with default settings
- **WHEN** `GET /pets` is proxied twice with default flags
- **THEN** the configuration contains a single resource for `GET /pets`

#### Scenario: Repeated request with duplicates recorded
- **WHEN** `GET /pets` is proxied twice with `--ignore-duplicate-requests=false`
- **THEN** the configuration contains two resources for `GET /pets`

#### Scenario: SOAP operations on a shared endpoint
- **WHEN** two `POST /service` requests with different SOAP actions are proxied with default flags
- **THEN** both are recorded as separate resources

### Requirement: Request header capture
When `--capture-request-headers` is given, the CLI SHALL record the first value of each request header in the resource's `requestHeaders`, excluding the same headers that are excluded from response header recording. When the flag is not given but the request carries a SOAP action, the CLI SHALL record only the header that carried it: `SOAPAction` for SOAP 1.1, or `Content-Type` for SOAP 1.2.

#### Scenario: Capture request headers
- **WHEN** a request with headers `Header1: value1` and `Header2: value2` is proxied with `--capture-request-headers`
- **THEN** the resource's `requestHeaders` contains `Header1: value1` and `Header2: value2`

#### Scenario: SOAP action recorded without header capture
- **WHEN** a SOAP 1.1 request with a `SOAPAction` header is proxied without `--capture-request-headers`
- **THEN** the resource's `requestHeaders` contains only `SOAPAction`

### Requirement: Request body capture
When `--capture-request-body` is given, the CLI SHALL record a non-empty request body as a `requestBody` match with operator `EqualTo`, but only when the request `Content-Type` is a text type (`text/*`, `application/json`, `application/xml`, `application/soap+xml`, `application/javascript` or `application/x-www-form-urlencoded`). Request bodies with other or missing content types SHALL NOT be recorded.

#### Scenario: JSON request body
- **WHEN** `POST /` with `Content-Type: application/json` and body `{"key":"value"}` is proxied with `--capture-request-body`
- **THEN** the resource has a `requestBody` with value `{"key":"value"}` and operator `EqualTo`

#### Scenario: Binary request body
- **WHEN** a request with `Content-Type: application/octet-stream` is proxied with `--capture-request-body`
- **THEN** no `requestBody` is recorded

### Requirement: Response header recording
The CLI SHALL record the first value of each upstream response header in the resource's response `headers`, excluding hop-by-hop headers, `Accept-Encoding`, `Accept-Ranges`, `Age`, `Cache-Control`, `Content-Length`, `Date`, `Etag`, `Expires`, `Last-Modified`, `Server` and `Vary`. When `-H`/`--response-headers` is given (repeatable or comma-separated), the CLI SHALL record only the named response headers.

#### Scenario: Default response headers
- **WHEN** the upstream responds with `Content-Type: application/json` and `Date: ...`
- **THEN** the recorded response headers include `Content-Type` but not `Date`

#### Scenario: Restricted response headers
- **WHEN** the user runs `imposter proxy https://example.com -H Content-Type` and the upstream responds with `Content-Type` and `X-Request-Id` headers
- **THEN** only `Content-Type` is recorded in the response headers

### Requirement: Upstream URL rewriting
When `-r`/`--rewrite-urls` is given, the CLI SHALL replace every occurrence of the upstream URL in response bodies whose `Content-Type` is a text type (as defined for request body capture) with `http://localhost:<port>`, both in the response returned to the client and in the recorded response file. Responses with other or missing content types SHALL be left unchanged. Rewriting SHALL be disabled by default.

#### Scenario: Rewrite links in a JSON response
- **WHEN** the user runs `imposter proxy https://example.com -r` and the upstream returns `application/json` containing `https://example.com/pets/1`
- **THEN** the client receives and the response file contains `http://localhost:8080/pets/1`

#### Scenario: Binary response is not rewritten
- **WHEN** rewriting is enabled and the upstream returns `image/png`
- **THEN** the response body is returned and recorded unchanged
