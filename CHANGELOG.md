# Changelog

Notable changes to this service, newest first, per release. This file is written for whoever
runs the service or integrates against it.

## v0.3.3

### Changed

- go-sec-events v1.6.0 and the database driver pgx v5.14.1. Nothing to do.

## v0.3.2

### Changed

- **go-platform-kit v1.20.0.** The start waits up to 30 seconds for a file named by a `<NAME>_FILE` variable to exist
  and hold something; `SECRET_FILE_WAIT` changes the wait and `0` turns it off. A file that never comes is read as
  before, half a minute later, so a deploy that only looks whether the container runs learns of it later. The image’s
  `health` command never waits.
- **With it, what go-platform-kit v1.19.0 brought:** the request log carries a request’s path without its query, and
  a referrer without its query and fragment; a request the server refuses before routing it is no longer written with
  its raw bytes. **What to do:** logs already written may still hold them. Look for `error when reading request headers`
  and `contents:`, remove those lines or restrict who reads them, and treat tokens and cookies found there as exposed.
  A dashboard or search that reads a query from the request log finds nothing.

## v0.3.1

### Changed

- **go-platform-kit v1.18.0.** A request's trace no longer carries the caller's address; the request log keeps it (`source.ip`).
- **An event that could not be stored is read again after a wait** (go-platform-kit v1.17.0): 1 s after the first
  failure, doubling up to 5 minutes, without a maximum, so an event is not given up while the database is away. It was
  read again at once, without end: a database outage filled the log and kept a processor busy. After a long outage the
  last events can take up to 5 minutes to arrive.
- **A message that is not a valid event is ended and logged once as an error,** with its subject and its number in the
  stream, never its content. It was read again without end. The message itself stays in the stream until the stream's
  size cap drops it (`EIDAS_AUDIT_STREAM_MAX_BYTES`).

### Notes

- Events can be chained in another order than they happened: one that failed is chained after the ones behind it. That
  was so before; `occurred_at` is the time to sort by.
- The stream drops its oldest messages at its size cap, stored or not. An outage longer than the cap holds loses events:
  size `EIDAS_AUDIT_STREAM_MAX_BYTES` for the longest outage you want to outlast (128 MiB is about 250k events).

## v0.3.0

### Changed

- **Azugo v0.53.2** (was v0.50.2), with go-platform-kit v1.16.0. Behind a proxy, forwarded
  values (`X-Forwarded-For`, `-Host`, `-Proto`) are taken from the nearest `REVERSE_PROXY_LIMIT` proxies only
  (default 1): a deployment with more than one proxy in front must set it, and `0` now means none (it meant no limit).
  A proxy listed by address in `REVERSE_PROXY_TRUSTED_IPS` stays trusted after the client's address is read.
- **The trace span of an outgoing call is named by its method alone** (`GET`, was `HTTP GET`): a filter or dashboard
  that names the old form needs the new one.
- A request line that carries a fragment (`/path#part`) is refused with `400` before any handler runs.
- **Built with Go 1.27.5**, for four advisories in the standard library (GO-2026-7038, GO-2026-7049, GO-2026-7051,
  GO-2026-7052).

## v0.2.0

### Added

- **`EIDAS_AUDIT_STORE_DSN_FILE`.** The database connection string carries the role's password, so it can now be
  read from a file (for example one a secrets agent writes). `EIDAS_AUDIT_STORE_DSN`, when set, still wins, so an
  existing deployment changes nothing. If the file is named but missing or empty, the service refuses to start
  instead of falling back to the non-durable in-memory store.

### Changed

- **Libraries updated, and the service now builds with Go 1.27.4:** azugo v0.50.2, go-platform-kit v1.13.0 and
  go-sec-events v1.3.0, with the other dependencies at their current releases. Nothing about the configuration or
  the database changes.
- **Request bodies are held to the framework's limit.** Anything the service reads over HTTP answers 413 above
  4 MiB (the default; `SERVER_MAX_REQUEST_BODY_SIZE` raises or lowers it). The service takes no request bodies
  of its own today, so nothing changes for callers.

## v0.1.2

A security release. **The service now builds with Go 1.27.2**, and its libraries move to their Go
1.27.2 releases. Nothing about the API, the configuration or the database changes.

### Changed

- **Go 1.27.2** (was 1.27.0), both in `go.mod` and as the image's default build toolchain
  (`ARG GO_VERSION` in the `Dockerfile`). Go 1.27.2 and `golang.org/x/net` v0.60.0 fix
  vulnerabilities that this service's code reaches under 1.27.0: `govulncheck` found nine it calls,
  GO-2026-6603, -6605, -6607, -6608, -6610, -6611, -6612, -6613 and -6617, in `net/http`,
  `crypto/tls`, `net/textproto` and `golang.org/x/net`. Under the new set it finds none. **Rebuild
  the image to pick the fixes up**; an image built before this change still carries them.
- **Libraries:** `go-platform-kit` → v1.11.4, `go-sec-events` → v1.2.2, azugo → v0.40.0, `fasthttp`
  → v1.75.0, plus 39 indirect modules with them. None of azugo v0.40.0's behaviour changes reaches
  this service: it sets no cookies, issues no redirects after a non-GET request, makes no outbound
  calls through azugo's HTTP client and implements no azugo cache.

### Notes

- The image build now caches Go modules and compiled packages between builds. The binary is built by
  the same command with the same flags; only the build's layer order and caches changed.
- CI's linter moved to golangci-lint v2.14.0. The earlier release cannot read Go 1.27.2's compiled
  standard library and stops before linting anything.
- The gate is green on Go 1.27.2: `go mod verify`, `go mod tidy -diff`, build, vet, `gofmt`,
  golangci-lint v2.14.0, `go test -race` with **0 races**; `govulncheck` reports **no
  vulnerabilities found**.

## v0.1.1

### Changed — if you scrape this service's metrics, read this before you deploy

The metrics endpoint no longer offers the OpenMetrics format. A scraper that asked for it by sending
`Accept: application/openmetrics-text` was answered in that format, with the `# EOF` terminator it
requires; it is now answered in the Prometheus text format regardless of what it asks for, and no
`# EOF` is written:

```http
GET /metrics
Accept: application/openmetrics-text

200 OK
Content-Type: text/plain; version=0.0.4; charset=utf-8      ← was: application/openmetrics-text; version=1.0.0; charset=utf-8
```

**The metric names, labels and values are all unchanged**, so Prometheus and anything else that
accepts the plain-text format keeps working with nothing to do. Two setups need a look: a scrape
configuration that *requires* the OpenMetrics content type, and any check that treats a missing
`# EOF` as a truncated scrape.

This arrives from the web framework, not from a change of ours. **The platform's other services
crossed it on 2026-09-09 — this one did not, and crosses it now**, because it was left a release
behind on the shared platform library.

### Changed — the shared libraries move to their current releases

`go-platform-kit` v1.11.1 → v1.11.3 and `go-sec-events` v1.2.1, with the web framework to v0.38.1
and its HTTP stack to v1.74.0. Nothing else changes for you: no endpoint, field, error or setting,
and this service's own behaviour is unchanged — the hash-chained evidence record is appended exactly
as before, and the frozen event envelope is untouched. The Postgres driver `pgx/v5` moves to v5.11.0
in the same pass.

### Fixed — a version tag points at the signed image digest again

Publishing a release re-pointed the version tag by rewrapping the image manifest into a new manifest
list, which gave the tag a **different digest from the one the signature covers** — so verifying the
signature on a version tag failed. The retag is now a plain pull, tag and push, which keeps the
digest and therefore keeps the signature valid. Separately, a release published right after a merge
could race the branch build; the job now waits for the image to be published before tagging.

**A version tag published before this needs one release re-publish** to be re-pointed at the signed
digest.

## v0.1.0

Initial code.

The signing-evidence sink as first released: the append-only, hash-chained legal record of who
applied which signature to which document, when, and at what assurance level. Producers freeze
each signing event into a broker envelope and publish it; the service verifies the chain and
appends the event tamper-evidently. MIT.
