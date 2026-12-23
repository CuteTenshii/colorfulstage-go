# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## What this is

`colorfulstage-go` is an unofficial Go client (single package `colorfulstage`, module
`github.com/CuteTenshii/colorfulstage-go`) for the private game API of Project SEKAI: Colorful Stage! (EN),
reverse-engineered from the iOS app. Using it against the real servers breaks SEGA's terms of service and can get
the account banned. `cmd/create-account`, `cmd/fetch` and `cmd/check-update` hit the live production API, so never
run them, or any code that reaches the real base URL, unless the user asks for it.

## Commands

```sh
go test ./...                                  # all tests (offline: httptest servers only)
go test -run TestGetProfileSignsInOnce .       # a single test
golangci-lint run                              # lint (config: .golangci.yml, v2 format)
go build ./...
```

The linter enforces a 120-column line limit (`lll`), and `gosec` runs on everything. Where a finding is intended
for game interop (fixed IV, keys shipped in the client), the code suppresses it with a `//nolint:gosec // Gxxx: reason`
comment instead of a config exclusion.

## Architecture

The request pipeline crosses several files:

- **Wire format** (`transport.go`, `crypto.go`): every body is MessagePack (vmihailenco, string-keyed maps via
  `msgpack:"name"` struct tags) encrypted with AES-128-CBC/PKCS7 using a static key and IV from the game binary.
  `packRequest`/`unpackResponse` are the only entry points; tests use `packRequest` to fake server replies
  (`reply` in `helpers_test.go`).
- **Two call paths** (`client.go`):
  - `Call` is authenticated. It gets a session, sends `X-Session-Token` plus the asset/data versions learned at
    sign-in, and is what typed methods like `GetProfile` wrap. The server rotates the token on every response, so
    `Call` reads the response's `X-Session-Token` (even on an error status) and `rotateSession` swaps it into the
    cache and store. A stale token gets a 403, so on 401 or 403 `Call` invalidates the session and retries once.
  - `callSessionless` sends no token or versions. It backs registration (`POST user`), auth itself
    (`PUT user/{id}/auth`), and the public `system` and `information` reads, which work on a client with an empty
    `Config`.
  - Both return a `*StatusError` for a non-2xx reply; it unwraps to the sentinel error for 404/429/503.
- **Sessions** (`auth.go`): `currentSession` holds `c.mu` across sign-in so concurrent callers share one auth. It
  checks the in-process cache, then the optional `SessionStore` (session JSON-encoded), then authenticates. The TTL is
  a conservative 30 minutes because the real token lifetime is unknown.
- **Credentials** (`jwt.go`): `Config.Credential` is the JWT returned by registration. `New` decodes it into the raw
  credential and the user id (there is no `UserID` config field). At auth time `credentialJWT` re-signs those two
  values into a fresh HS256 JWT with the client's shipped secret, emitting the header verbatim so key order matches
  the real client.
- **Models** (`models.go`): unexported request/response structs for registration and auth, plus exported response
  types (`UserProfileResponse`, `SuiteResponse`, `HomeRefreshResponse`, `SystemResponse`, `InformationResponse`)
  that mirror the server's shape. Fields the server omits when unset are pointers, and shapes that are unobserved or
  too variable stay raw maps.
- **Home refresh** (`homerefresh.go`): `HomeRefresh` with no types sends `FullRefreshTypes`, the game client's full
  body. Its known-answer test compares the encrypted body byte for byte with two captured client requests, so
  reordering the types or changing `isAdult` breaks it on purpose. The server rejects a refresh with no types, so
  there is deliberately no way to request none.
- **Partial suite** (`suite.go`): `GetSuite` with `SuiteKey`s sends `isForceAllReload=false` plus one `name` per key.
  The server ignores names it does not know without an error, so a wrong `SuiteKey` value shows up only as a nil
  section; check a new one live before adding it. `SuiteResponse` sections outside the base set are pointers or
  slices so a partial read leaves them nil.

The game build is pinned as a set of constants in `client.go` (app version and hash, Unity version, user agent,
spoofed device model and OS) plus the AES key and IV in `crypto.go` and the JWT secret in `jwt.go`. When the game
updates, these change together from a fresh IPA. Asset and data versions are not pinned: they come from the auth
response.

`docs/pjsk-api.md` is the reverse-engineering reference (hosts, crypto, headers, and how each value was recovered
from the 6.1.5 build), and `docs/pjsk-endpoints.md` documents each endpoint's request and response fields. Check them
before adding an endpoint or model field.

## Tests

Tests run against `httptest` servers: `newTestClient` in `helpers_test.go` points a client at the server via the
unexported `baseURL`, and `testCredentialJWT` is a synthetic credential whose user id is `100000000000001`. The crypto
and JWT tests check against externally computed vectors, so a change that breaks them most likely breaks interop
with the real server too.
