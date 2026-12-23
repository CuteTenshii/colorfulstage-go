# Project SEKAI: Colorful Stage! (EN) game API reference

Reverse-engineering notes for the Project SEKAI: Colorful Stage! (EN) game API: hosts, transport, headers, endpoints, field layouts, and how each value was recovered.

Source: the Global/EN iOS client, `com.sega.ColorfulStage.en`, version 6.1.5 (build 118), decrypted and dumped on 2026-11-28. Hosts, keys, versions, and field layouts are tied to that build and will drift as the game updates. JP runs under `sekai.colorfulpalette.org` with its own accounts and version track; this file covers EN only. Re-checked against 6.1.6 (build 119) on 2026-12-20: the AES key and IV, the JWT secret, the metadata XOR key and its offset, and the Unity version are unchanged.

Unverified claims are marked **Unverified** where they appear.

## Access model

Player profiles are only reachable from an **authenticated** session. No public or web endpoint returns profile data: the `*-web.sekai-en.com` host serves payments and in-app web-views, not profiles. Reading any player's profile means registering or reusing an account, signing in for a session token, and sending the latest token on every request.

Running this has two ongoing costs:

- **Per-update breakage.** The app version and hash are pinned per build, so every game update needs a new set of values.
- **Account risk.** The account signs in to SEGA's production servers and reads other players' data through them. That violates SEGA's terms of service, so treat the account as consumable: it can be banned and need replacing.

## Hosts

| Purpose | Host |
|---|---|
| Game API | `https://n-production-game-api.sekai-en.com/api/` |
| Game version resolution | `https://game-version.sekai-en.com/{appVersion}/{appHash}` |
| Asset bundle info | `https://n-{env}-{version}-assetbundle-info.sekai-en.com/api/` |
| Asset bundles | `https://n-{env}-{version}-assetbundle.sekai-en.com/` |
| Web (payments, web-views) | `https://n-production-web.sekai-en.com/` |
| Live streaming (SSE) | `http://production-streaming.sekai.colorfulpalette.org/sse/subscribe/{id}` |

`GET game-version.sekai-en.com/{appVersion}/{appHash}` carries no asset or data version headers. Its response (encrypted like the game API, see [Transport](#transport)) is an `AppInfoResponse` `{profile, assetbundleHostHash, domain}` that names the environment and game-API host for that app version and hash, for example `profile=production`, `domain=n-production-game-api.sekai-en.com`.

## Transport

Request and response bodies are **MessagePack**, encrypted with **AES-128-CBC and PKCS7 padding**. The key and IV are static 16-byte arrays baked into the client: `Sekai.APIManager` assembles them in its static constructor and hands them to `FastAESCrypt` with keySize 128, CBC, PKCS7.

For this build:

- Key: `df384214b29a3adfbf1bd9ee5b16f884`
- IV:  `7e856c907987f8aec6afc0c54738fc7e`

To send a request, MessagePack-encode the body object, encrypt it, and send the ciphertext. To read a response, decrypt the body and MessagePack-decode it into the typed response.

A request with no fields, such as [reading a topic](pjsk-endpoints.md#read-a-topic), is an encrypted empty plaintext: one 16-byte block of padding (`6c4d284a2db6ee40d937a00e5bb80e74` with this key and IV), not an encoded empty map. The library sends it as `emptyRequest`.

Every request, GETs and auth included, must send both `Content-Type: application/octet-stream` and `Accept: application/octet-stream`. The server answers `415` when either is missing.

## Request headers

The client sets these on game-API calls (names come from the client's header constants). They are grouped by where each value comes from.

### Fixed per build

These identify one App Store binary and change only with a new release, so the colorfulstage library pins them as constants and bumps them together on each game update.

| Header | Value | Source |
|---|---|---|
| `X-App-Version` | [`appVersion`](../client.go#L25) in `client.go` | `ClientConfig.ClientVersion`, the app version string |
| `X-App-Hash` | [`appHash`](../client.go#L26) in `client.go` | In the `production_ios` profile of `Data/resources.assets`, right after the version; [`cmd/app-hash`](../cmd/app-hash/main.go) reads it. It is also in a traffic capture, as the last path segment of the `game-version` request and the `X-App-Hash` header |
| `X-Platform` | `iOS` | platform tag (`iOS` / `Android`) |
| `X-Unity-Version` | `2022.3.62f2` | Unity runtime version, also in `Data/globalgamemanagers` |
| `X-DeviceModel` | any plausible value | `SystemInfo.deviceModel` |
| `X-OperatingSystem` | any plausible value | `SystemInfo.operatingSystem` |

A wrong `X-App-Version` or `X-App-Hash` is rejected with a version error before auth is evaluated.

### Learned from the auth response

| Header | Source |
|---|---|
| `X-Asset-Version` | `UserAuthResponse.assetVersion`. Rotates on most patches |
| `X-Data-Version` | `UserAuthResponse.dataVersion`. Rotates on most patches |

These are part of the protocol, not configuration. The client caches them with the session and sends them only on authenticated calls. Registration and auth carry neither, and the server accepts that: live registration and sign-in both work without them. A real EN asset/data version pair at the time of capture was `6.1.50.30`.

The API also has a `426 "required update"` path. If the server ever starts rejecting sign-ins for missing versions, the fix is to resolve the current versions from the unauthenticated asset-bundle-info endpoint, which is what the real client does before it authenticates.

### Generated per install, session, or request

| Header | Source |
|---|---|
| `X-Install-Id` | A GUID created once and persisted (`LoadOrCreateInstallId`). Keep it stable per install |
| `X-Request-Id` | A fresh id per request. **Unverified:** the exact format (GUID or signed). il2cpp resolves the header-name literal through a runtime metadata index, so there is no static cross-reference to the generator to decompile; instrument the running client to confirm |
| `X-Session-Token` | `UserAuthResponse.sessionToken` for the first call, then the `X-Session-Token` header of the previous response: the token rotates on every authenticated response, and an older one is answered with `403`. Required on authenticated calls |

`X-Debug-SkipAuth` exists in the client as a debug-build affordance. The production servers do not honor it.

## Response headers

Headers the server sets on game-API responses, besides the HTTP and CDN ones:

| Header | Sent on | Value |
|---|---|---|
| `X-Session-Token` | authenticated responses | the token for the next request (see [request headers](#generated-per-install-session-or-request)) |
| `X-Login-Bonus-Status` | the auth response and every authenticated response; not sessionless ones such as `GET system` | `true` or `false` |

**Unverified:** what `X-Login-Bonus-Status` means. Every sample read `false`, on an account that had already claimed the day's login bonus through a [home refresh](pjsk-endpoints.md#home-refresh), so it most likely reports whether an unclaimed bonus is waiting. A `true` has not been seen yet; the first sign-in after the daily reset should show one.

## Endpoints

Each endpoint, with its request and response fields, is documented in [pjsk-endpoints.md](pjsk-endpoints.md).

## Reproducing the dump

The client is Unity il2cpp (il2cpp v31, metadata v31). Plain string search over the IPA finds nothing useful because `global-metadata.dat` is obfuscated.

1. **Deobfuscate the metadata.** `UnityFramework` mmaps the file and XORs it byte-for-byte against a 128-byte repeating key stored in the binary. In the 6.1.5 build that key is referenced at virtual address `0x5e94d20` (file offset `0x5a94d20`, since the text segment loads at `0x400000` with data offset 0), read in `sub_405c84`, the function that opens `Metadata/global-metadata.dat`. The 6.1.6 binary holds the same key at the same file offset. The metadata header fields are also shuffled out of the normal il2cpp order, so a dumper that reads the header blind will reject the file. XOR first, then feed the plaintext to the dumper, which re-reads the header itself.

2. **Dump.** Run Il2CppDumper against the `UnityFramework` binary and the XOR-decrypted `global-metadata.dat`. It auto-detects CodeRegistration and MetadataRegistration and emits `dump.cs`, `il2cpp.h`, `script.json`, and `stringliteral.json`.

3. **Read the crypto.** The key and IV are `<PrivateImplementationDetails>` static byte arrays. In `script.json` their field tokens point at `Field$<PrivateImplementationDetails>...`, and `dump.cs` annotates each with a "Metadata offset" into `global-metadata.dat` where the raw 16 bytes live. `Sekai.APIManager`'s static constructor loads the first into the key slot and the second into the IV slot, then `CreateCrypt` passes them to `FastAESCrypt(key, iv, 128, CBC, PKCS7)`.

   Binary Ninja's virtual addresses for these data symbols differ from Il2CppDumper's by a constant `0x67000` (BN address = dumper address + `0x67000`). Read the raw bytes at the metadata offset to disambiguate rather than trusting a single tool's address.

## External references

`Sekai-World/sekai-master-db-en-diff` tracks EN master data and is updated each patch. It is useful for cross-checking and for keeping the pinned build values current.

It is an unaffiliated third party. Treat its data as a reference, not as permission to hit SEGA's servers.
