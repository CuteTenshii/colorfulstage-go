# colorfulstage-go

[![CI](https://github.com/CuteTenshii/colorfulstage-go/actions/workflows/ci.yml/badge.svg?branch=master)](https://github.com/CuteTenshii/colorfulstage-go/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/CuteTenshii/colorfulstage-go.svg)](https://pkg.go.dev/github.com/CuteTenshii/colorfulstage-go)

An unofficial Go client for Project SEKAI: Colorful Stage! (EN), reverse-engineered from the iOS app. It reads other players' public profiles through the game's private API, signing in with a game account you register.

> [!WARNING]
> Unofficial, and not affiliated with or endorsed by SEGA, Colorful Palette, or Crypton Future Media. It breaks the game's terms of service and can get the account banned, so use a throwaway account and run it deliberately.

## Install

```sh
go get github.com/CuteTenshii/colorfulstage-go
```

Needs Go 1.26.

## Usage

```go
client := colorfulstage.New(colorfulstage.Config{
	Credential: os.Getenv("PJSK_CREDENTIAL"),
	DeviceID:   os.Getenv("PJSK_DEVICE_ID"),
}, nil)

profile, err := client.GetProfile(ctx, "820652151939538950")
if err != nil {
	log.Fatal(err)
}
fmt.Println(profile.User.Name, profile.TotalPower.TotalPower)
```

The client exposes:

- `GetProfile(ctx, userID)` reads another player's public profile, in the game's own shape (`UserProfileResponse`, see [`models.go`](models.go)): identity and bio, the full team-power breakdown, the shown deck, owned cards, character ranks, honors, and play stats.
- `GetSuite(ctx, keys...)` reads the signed-in account's own state (`SuiteResponse`): game data, owned cards and decks, character and unit ranks, areas, unlocked songs, and the present box. With no keys it reads everything, about 12 MB; with `SuiteKey` values such as `SuiteKeyUserCards` it reads just those sections plus a small home-screen base set, about 1 MB, and leaves the rest nil. The server refuses it for any other account.
- `HomeRefresh(ctx, types...)` runs the signed-in account's home-screen refresh (`HomeRefreshResponse`): what changed since the last one, plus an answer for each requested `RefreshableType`. With no types it sends the same seven the game client sends; `LightRefreshTypes()` gives the client's lighter set. It claims the day's login bonus whenever `RefreshLoginBonus` is among the types, and the server refuses it for any other account.
- `GetPresentHistory(ctx)` reads the presents the signed-in account has claimed (`PresentHistoryResponse`). The server refuses it for any other account.
- `ClaimPresents(ctx, presentIDs...)` claims presents from the signed-in account's present box by their `PresentID` (`ClaimPresentsResponse`): what was received, and the account state it changed. It refuses an empty list before sending anything.
- `ReadTopic(ctx, topicID)` marks one of the signed-in account's unread topics (from `UnreadUserTopics`) as read (`ReadTopicResponse`).
- `StartLive(ctx, live)` opens a solo live with the song, difficulty, vocal, deck and boosts in `StartLiveRequest`, and returns its `UserLiveID` and the skill order (`StartLiveResponse`). It spends nothing.
- `FinishLive(ctx, userLiveID, result)` submits a play's result, the counts and combo in `FinishLiveRequest`, by the `UserLiveID` from `StartLive`, and returns the rank, rewards and exp gains (`FinishLiveResponse`), with the account state the play changed. The boosts the start reserved are charged here.
- `UnlockLiveResultVoice(ctx, userLiveID, voiceGroupID)` adds the voice line spoken on a solo live's results screen to the account's voice archive (`LiveResultVoiceResponse`). The client sends it after the result.
- `StartAdReward(ctx, adRewardID)` and `ClaimAdReward(ctx, adRewardID, shopItemID)` run a rewarded ad: the first records that the ad began (`UserAdRewardGl`), the second claims its shop item once it has finished, and returns what was obtained (`ClaimAdRewardResponse`).
- `GetAgeInfo(ctx)` reads the birth date the signed-in account entered, and its age (`AgeInfoResponse`). The date fields are nil if none was entered. The server refuses it for any other account.
- `SetProfileHonors(ctx, honors...)` replaces the titles the signed-in account displays on its profile (`ProfileHonorResponse`). With no honors it clears them all.
- `SetLoginStatus(ctx, status)` tells the server where in the game the signed-in account is, such as `LoginStatusOwnMySekai`, which its friends see in their friend list.
- `SendFriendRequest(ctx, opponentID, message, location)` sends a player a friend request with a note, and `CancelFriendRequest(ctx, opponentID)` withdraws one, and `AcceptFriendRequest(ctx, opponentID)` accepts one another player sent. All three return the friend list afterwards (`FriendResponse`).
- `BlockUser(ctx, opponentID)` blocks a player for the signed-in account and `UnblockUser(ctx, opponentID)` lifts the block. Both return the block list afterwards (`BlockResponse`).
- `GetModuleMaintenance(ctx, module)` reports whether one game module, such as `ModuleMySekai`, is under its own maintenance while the rest of the game stays up (`ModuleMaintenanceResponse`).
- `ReportDeviceIntegrity(ctx)` sends the anti-cheat report the game client posts, stating a clean device (no jailbreak, root, emulator or debugger).
- `GetSystem(ctx)` and `GetInformation(ctx)` read server status and in-game news, no account needed. See [Server status and news](#server-status-and-news).
- `Register(ctx)` provisions an account and returns its credential. See [Getting an account](#getting-an-account).
- `Call(ctx, method, path, body, out)` reaches any endpoint that has no typed method. See [Other endpoints](#other-endpoints).

There is no login step. The client authenticates itself on the first call that needs it, using your credential, and caches the session (in your `SessionStore` if you pass one, otherwise in memory). It re-authenticates on its own when the session expires.

### Getting an account

You need credentials for a game account. Register one on SEGA's servers:

```sh
go run github.com/CuteTenshii/colorfulstage-go/cmd/create-account
```

It prints `PJSK_CREDENTIAL` and `PJSK_DEVICE_ID`. The credential is a JWT that carries the account's user id, so there is no separate id to configure.

### Sharing a session

Passing `nil` as the store caches the sign-in in memory. To reuse one sign-in across processes, implement `SessionStore` (`Get`, `Set`, `Clear`) over Redis or anything else and pass it to `New`:

```go
client := colorfulstage.New(cfg, myRedisStore{})
```

### Server status and news

`GetSystem` and `GetInformation` need no account and never sign in, so they work on a client built with an empty `Config`:

```go
public := colorfulstage.New(colorfulstage.Config{}, nil)

sys, err := public.GetSystem(ctx)       // maintenance state, every app build and its asset version
current, err := sys.CurrentVersion()     // newest app build the server accepts
news, err := public.GetInformation(ctx) // every in-game notice, including expired and scheduled ones
```

### Other endpoints

For endpoints without a typed method, `Call` sends an authenticated, MessagePack-encoded request to any path and decodes the response:

```go
var out any
err := client.Call(ctx, "GET", "path/to/endpoint", nil, &out)
```

`cmd/fetch` is a shell wrapper over it that prints the decoded body as JSON:

```sh
go run github.com/CuteTenshii/colorfulstage-go/cmd/fetch -path "path/to/endpoint"
```

## Errors

`GetProfile`, `GetSuite`, `HomeRefresh`, `GetPresentHistory`, `ClaimPresents`, `ReadTopic`, `StartLive`, `FinishLive`, `UnlockLiveResultVoice`, `StartAdReward`, `ClaimAdReward`, `GetAgeInfo`, `SetProfileHonors`, `SetLoginStatus`, `SendFriendRequest`, `CancelFriendRequest`, `AcceptFriendRequest`, `BlockUser`, `UnblockUser`, `GetModuleMaintenance`, `ReportDeviceIntegrity`, `GetSystem`, `GetInformation` and `Call` return sentinel errors to match with `errors.Is`: `ErrNotConfigured`, `ErrNotFound`, `ErrRateLimited`, and `ErrMaintenance`.

## The build it targets

The client is pinned to one App Store build of the EN game: the app version, hash, Unity version and a spoofed device in [`client.go`](client.go#L22-L39), the AES key and IV in [`crypto.go`](crypto.go#L20-L23), and the JWT secret in [`jwt.go`](jwt.go#L14). When the game updates and that build stops being accepted, bump them from a fresh IPA. The asset and data versions are not pinned. The client learns them from the sign-in.

`cmd/check-update` compares the pinned version with the current one on the game server. It needs no account:

```sh
go run github.com/CuteTenshii/colorfulstage-go/cmd/check-update
```

## License

[MIT](LICENSE).
