# Project SEKAI: Colorful Stage! (EN) game API endpoints

Endpoints of the EN game API for the build pinned in [`client.go`](../client.go#L22-L30), described in [pjsk-api.md](pjsk-api.md). Every request uses the encrypted [transport](pjsk-api.md#transport) and the [request headers](pjsk-api.md#request-headers) documented there. Unverified claims are marked **Unverified** where they appear.

Paths are relative to the game-API host. There is no username or password: an account is a `userId` plus a server-issued `credential` secret, and the server mints both when an account registers through the API.

## Register an account

`POST user`. Unauthenticated, once per account.

Request (`UserAPIRequest`):

| Field | Value |
|---|---|
| `platform` | `"iOS"` exactly. `"ios"` is rejected with an empty-body `400` |
| `deviceModel` | for example `iPhone18,3`, matching `X-DeviceModel` |
| `operatingSystem` | for example `iOS 27.2`, matching `X-OperatingSystem` |

Response (`UserAPIResponse`):

| Field | Type | Note |
|---|---|---|
| `userRegistration` | object | holds `userId`, `signature`, and an echo of the platform and device |
| `credential` | string | a JWT wrapping `{credential, userId}`; decode its payload for the raw credential |
| `helpShiftGlDigest` | string | |
| `updatedResources` | SuiteUser | the full initial account snapshot (several MB) |

The client stores `{userId, credential, deviceId}` locally as a `UserAuth` record. That triple *is* the account, and every later sign-in uses it.

Registration is the only unauthenticated way to get an account, and it still needs the encrypted transport and valid app version and hash. The alternative is an account that has already been played: its `userId` and `credential` can be read from the device's local save. A separate inherit/transfer-code flow moves accounts between devices; it is for recovery, not first sign-in.

## Authenticate a session

`PUT user/{userId}/auth`. **Verified** by decrypting a real client auth request.

Request (`UserAuthRequest`):

| Field | Value |
|---|---|
| `credential` | an HS256 JWT built from the raw credential (see below), **not** the raw credential |
| `deviceId` | the install id (a GUID) |
| `authTriggerType` | `"normal"` |

The `credential` JWT has the header `{"typ":"JWT","alg":"HS256"}` (verbatim, in that key order) and the payload `{"credential":"<raw-guid>","userId":"<id>"}`, signed with HMAC-SHA256. The signing key is a 65-character string literal shipped in the client:

```
DiP69EEp2O73eNY6kh8em1JzOcouhg3l4uQy7n8T5cQ52RVPb1IgzN1sjnM3J37E
```

It was recovered by brute-forcing every metadata string literal against the signature of a captured JWT. Binary Ninja's auto-analysis maps the method RVAs onto neighbouring MessagePack formatters, so a known-key attack was the way in. The library's `credentialJWT` implements this and reproduces the captured token.

Response (`UserAuthResponse`):

| Field | Type | Note |
|---|---|---|
| `sessionToken` | string | the first token for `X-Session-Token`; each response replaces it (see below) |
| `appVersion` | string | |
| `assetVersion` | string | current value, for `X-Asset-Version` |
| `dataVersion` | string | current value, for `X-Data-Version` |
| `assetHash` | string | |
| `multiPlayVersion` | string | |
| `appVersionStatus` | string | |
| `suiteMasterSplitPath` | string[] | master-data bundle paths |
| `userBanInfo` | object | present if the account is banned |
| `segaAccountUuid` | string | linked SEGA account, if any |

The session token rotates. Every authenticated response carries a new token in its `X-Session-Token` header, and the next request must send that one: a request with an older token is answered with `403`. Rotated tokens are HS256 JWTs whose payload is `{"sessionToken":"<guid>","userId":"<id>"}`.

**Unverified:** how long a session token lives when it is not used. The library reuses a session for at most 30 minutes, and signs in again once when a call returns `401` or `403`.

## View a player's profile

`GET user/{selfId}/{targetId}/profile`. Authenticated.

`{selfId}` is the signed-in account and `{targetId}` is the player being viewed. The one-argument form, `GET user/{id}/profile`, returns `500` here.

The response is the public profile snapshot. Confirmed top-level keys include:

| Field | Holds |
|---|---|
| `user` | `userId`, `name`, `rank` |
| `userProfile` | bio (`word`), `twitterId`, `profileImageType` (`leader` or a character image) |
| `totalPower` | team power breakdown; `totalPower` is the headline sum |
| `userDeck` | the shown deck (leader card, support members) |
| `userProfileHonors` / `userHonors` / `userBondsHonors` | equipped and owned honors |
| `userCards`, `userCharacters`, `userMusicDifficultyClearCount`, `userStoryFavorites`, `userConfig` | collection, progress, and display settings |

This response has **no** `userGamedata` key: the name and rank live under `user`.

## Friend invitations

`GET user/{selfId}/invitation`. Authenticated.

The account's friend-invitation (referral) records. `{selfId}` must be the signed-in account: another player's id is answered with `403`.

The response (`InvitationResponse`) has a single field, `userInvitations`, a list. It was empty on a fresh account.

**Unverified:** the fields of a `userInvitations` entry. The library keeps each entry as a raw map until one is observed.

## Present history

`GET user/{selfId}/present/history`. Authenticated. **Verified** by decrypting a real account's response (59 entries).

The presents the account has claimed from its present box. `{selfId}` must be the signed-in account: another player's id is answered with `403`.

The response (`PresentHistoryResponse`) has a single field, `userPresentHistories`, a list. It is empty on an account that never claimed a present. Each entry:

| Field | Type | Holds |
|---|---|---|
| `presentId` | string | a UUID |
| `seq` | int64 | sent as a uint64; always `9223372036854775807 − receivedAt`, so ascending `seq` is newest first |
| `resourceType` | string | `music`, `jewel`, `material`, `boost_item`, `card`, `mysekai_tool`, `coin`, `stamp`, … |
| `resourceId` | int | omitted for `coin`, `jewel`, and `virtual_coin` |
| `resourceLevel` | int | sent only for `card` |
| `resourceQuantity` | int | |
| `reason` | string | English text, such as `Login bonus reward.` |
| `receivedAt` | int64 | claim time, epoch milliseconds |
| `expiredAt` | int64 | `receivedAt` plus exactly 30 days, epoch milliseconds |

The client's own `UserPresentHistoryData` class has no `expiredAt`, but every sampled entry carried one. It is not the present's own expiry: a coin present with no `expiredAt` in the box got one 30 days after `receivedAt` once claimed. **Unverified:** that it marks when the entry leaves the history. The library keeps it a pointer, as in the present box.

## Claim presents

`POST user/{selfId}/present`. Authenticated. **Verified** by decrypting a real client request and its response, a claim of three presents, and by live calls on a throwaway account.

Claims presents from the account's present box. `{selfId}` must be the signed-in account: another player's id is answered with `403`. The captured client call claimed three presents at once.

Request (`claimPresentsRequest`):

| Field | Value |
|---|---|
| `presentIds` | the `presentId` of each present to claim, as listed in `userPresents` |

The response (`ClaimPresentsResponse`) has two fields:

| Field | Type | Holds |
|---|---|---|
| `receivedUserPresents` | array | the claimed presents, with the [present history](#present-history) entry fields |
| `updatedResources` | object | the account state: the 14 [partial-read](#partial-reads) base keys, plus whatever the claim changed |

The changed keys seen, beyond the [home refresh](#home-refresh) ones: `userGamedata` and `userHonorMissions` (`collect_coin_total` among the types) after a coin claim, and these three after a claim of jewels and a material:

| Field | Type | Holds |
|---|---|---|
| `userChargedCurrency` | object | the crystal balance: `free`, `paid`, `paidUnitPrices` (empty when sampled) |
| `userMaterials` | array | `materialId`, `quantity`: 18 entries, though the claim held one material |
| `userBeginnerMissionV2s` | array | `beginnerMissionV2Id`, `progress`, `isNewAchieved` (false on every sampled entry) |

`userPresents` is the whole box left after the claim. All three entries received in one claim shared one `seq` and one `receivedAt`. Each received entry's `expiredAt` is `receivedAt` plus 30 days, as in the present history, even for a present that never expired in the box.

Failures, observed live:

| Request | Answer |
|---|---|
| `presentIds` empty | `200`: nothing received, and only the 14 base keys. The library refuses an empty claim before sending it anyway |
| `presentIds` missing (`{}`) | `500` |
| an unknown id, an already-claimed id, or another account's present | `409` |
| another player's id in the path | `403` |

**Unverified:** whether a claim mixing valid and invalid ids claims the valid ones or none, and what sets `isNewAchieved`.

## Read a topic

`PUT user/{selfId}/topic/{topicId}`. Authenticated. **Verified** by decrypting a real client request and its response, and by live calls on a throwaway account.

Marks one of the account's unread topics as read. `{topicId}` is the `topicId` of an `unreadUserTopics` entry. The ids seen cluster in groups (`1`–`4`, `50001`–`50059`, `50101`–`50102`, `90001`–`90002`, `116901`–`116906`, `117003`–`117004`), and what each kind of topic is in the game is **unverified**. `{selfId}` must be the signed-in account: another player's id is answered with `403`.

The client sends an encrypted empty plaintext, one block of padding, not an empty MessagePack map. The server also accepts the request with no body.

The response (`ReadTopicResponse`) has a single field, `updatedResources`, holding the 14 [partial-read](#partial-reads) base keys. `unreadUserTopics` no longer lists the topic just read.

Failures, observed live:

| Request | Answer |
|---|---|
| a topic already read | `409` |
| an unknown topic id | `409` |
| another player's id in the path | `403` |

## Rewarded ads

Two calls on `user/{selfId}/ad-reward-gl/{adRewardId}`, both authenticated. **Verified** by decrypting a real client's requests and responses for ad `6`, which unlocked a song, and ad `8`, the game's "Auto-play today" ad, which grants no shop item.

### Start

`POST`, sent when the ad begins. The body is `{"gameCharacterId": nil}`; what a non-nil character selects is **unverified**. The library sends it as `StartAdReward`.

The response is the ad's state (`UserAdRewardGl`), with `lastPlayStartAt` set to now:

| Field | Type | Holds |
|---|---|---|
| `id` | int | the ad, as in the path |
| `lastPlayStartAt` | int64 | epoch milliseconds |
| `lastRewardedAt` | int64 | epoch milliseconds; omitted until the first claim |
| `dailyCount` | int | claims today: `0` at the start, `1` after the claim |

### Claim

`PUT`, sent once the ad has finished. The body is `{"shopItemId": 10981}`: the shop item the ad grants. An ad with no shop item, such as ad `8` ("Auto-play today"), is claimed with `{"shopItemId": -1}` (`AdRewardNoShopItem`); its `obtainedRewards` is empty and `updatedResources` holds only the base keys, `userBeginnerMissionV2s` and `userAdRewardGls`. The library sends it as `ClaimAdReward`.

The response (`ClaimAdRewardResponse`) has two fields:

| Field | Type | Holds |
|---|---|---|
| `obtainedRewards` | array | `resourceType`, `resourceId`, `quantity`: `music` `584` in the sample |
| `updatedResources` | object | the 14 [partial-read](#partial-reads) base keys plus `userBeginnerMissionV2s` and the keys below |

| Field | Type | Holds |
|---|---|---|
| `userMusics` | array | `musicId`: every unlocked song, the new one included |
| `userMusicVocals` | array | `musicId`, `musicVocalId`: every unlocked vocal |
| `userShops` | array | `shopId`, `userShopItems` (`shopItemId`, `status` `sale` or `sold_out`, `level` on some items). The claimed item is `sold_out` |
| `userMissionStatuses` | array | `missionType` (`beginner_mission_v2`, `honor_mission`, `live_mission`, `panel_mission`, `weekly_mission_gl`), `missionId`, `missionStatus` (`achieved`, `received`) |
| `userAdRewardGls` | array | every ad's state, as in the start response |

**Unverified:** where the client gets the ad ids and their shop items, the daily limit, and what the server answers for a claim with no start, a second claim, or the wrong shop item.

## Solo live

A solo live is three calls: a start when the song is picked, a result when it ends, and a voice unlock on the results screen. **Verified** by decrypting one real client play of all three, with the request and response of each. `{selfId}` must be the signed-in account in each. The library wraps them as `StartLive`, `FinishLive` and `UnlockLiveResultVoice`.

### Start

`POST user/{selfId}/live`. Authenticated.

Request (`StartLiveRequest`):

| Field | Type | Holds |
|---|---|---|
| `musicId` | int | the song |
| `musicDifficultyId` | int | a row of the master data's music difficulties, not a level |
| `musicVocalId` | int | the vocal version, as in `userMusicVocals` |
| `deckId` | int | the team, a `userDecks` id |
| `boostCount` | int | boosts the result spends; `3` in the sample |
| `isAuto` | bool | auto-play |
| `musicCategoryName` | string | the backdrop; `image` for the still background |

Response (`StartLiveResponse`):

| Field | Type | Holds |
|---|---|---|
| `userLiveId` | string | a UUID naming the play in the result's path |
| `skills` | array | `seq` (1–6) and `cardId`: the card whose skill fires at each of the six skill slots. The sixth went to the deck leader |
| `comboCutins` | array | `cardId1`, `cardId2`, `ingameCutinCharacterId`: 108 cut-ins for pairs of the deck's cards |
| `updatedResources` | object | the 14 [partial-read](#partial-reads) base keys, plus `userBeginnerMissionV2s` in the sample |

The start spends nothing: the boosts are charged with the result.

### Result

`PUT user/{selfId}/live/{userLiveId}`. Authenticated.

Request (`FinishLiveRequest`):

| Field | Type | Holds |
|---|---|---|
| `score` | int | |
| `perfectCount`, `greatCount`, `goodCount`, `badCount`, `missCount` | int | judgement counts |
| `maxCombo` | int | |
| `life` | int | life left at the end; `0` in the sample |
| `tapCount` | int | `227` against 341 judged notes in the sample; **unverified** what it counts |
| `musicCategoryName` | string | as in the start |
| `isMirrored` | bool | the mirrored-chart option |
| `ingameCutinCharacterArchiveVoiceGroupIds` | int[] | four voice-group ids, most likely the cut-ins that played, for the voice archive |

The request carries no checksum, signature, or per-note log.

Response (`FinishLiveResponse`):

| Field | Type | Holds |
|---|---|---|
| `scoreRank` | string | `rank_c` in the sample |
| `score`, the five judgement counts, `maxCombo` | int | echoed from the request |
| `highScoreFlg`, `fullComboFlg`, `fullPerfectFlg` | bool | |
| `userExpResult` | object | player exp: `beforeTotalExp`, `afterTotalExp`, `beforeExp`, `afterExp`, `beforeLevel`, `afterLevel` |
| `deckCardExpResults` | array | `index` (team slot, from 1) and `expResult` for each deck card |
| `bondsUpdateExpResults` | array | `bondsGroupId`, `expResult`, `grantedBondsRewards` (empty when sampled) |
| `unitExpResults` | array | empty when sampled |
| `userDeck` | object | the deck played, as in `userDecks` |
| `boost` | object | the boost tier: `id`, `costBoost`, `isEventOnly`, and `expRate`, `rewardRate`, `livePointRate`, `eventPointRate`, `bondsExpRate` (all `15` for 3 boosts) |
| `userLivePoint` | object | `addNormalProgress`, `addDailyBonusProgress`, `livePointBonusRemaining`, `liveMissionPeriodId` |
| `scoreRankRewards` | array | `resourceType`, `resourceId` (omitted for `coin`), `quantity`; five in the sample: `coin`, a `practice_ticket` and three `material`s |
| `limitedTermScoreRankRewards`, `playerRankRewards`, `musicAchievementRewards`, `userMusicAchievements` | array | empty when sampled |
| `isPreliminaryTournament`, `isEventMaintenance` | bool | |
| `userEventDeviceTransferRestrict` | object | `isRestrictDeviceTransfer` |
| `updatedResources` | object | the base keys plus everything the play changed, below |

The changed `updatedResources` keys in the sample, beyond the [home refresh](#home-refresh) and [present claim](#claim-presents) ones:

| Field | Type | Holds |
|---|---|---|
| `userCards` | array | the account's cards, with the account-state card fields |
| `userBoost` | object | `current` and `recoveryAt` (epoch milliseconds): the balance after the boosts were charged |
| `userPracticeTickets` | array | `userId`, `practiceTicketId`, `quantity` |
| `userBonds` | array | `bondsGroupId`, `rank`, `exp` |
| `userMusicResults` | array | best results: `musicId`, `musicDifficultyType`, `playType` (`solo`, `multi`), `playResult` (`clear`), `highScore`, `fullComboFlg`, `fullPerfectFlg`, `mvpCount`, `superStarCount` |
| `userLiveCharacterArchiveVoice` | object | `characterArchiveVoiceGroupIds`, every unlocked voice line |
| `userCharacterMissionV2s` | array | `characterMissionType`, `characterId`, `progress`, `achievedMissions` |
| `userEventMissions` | array | `eventId`, `eventMissionCategory` (`achieve`, `bonus`, `daily`), `eventMissionType`, `progress`, `updatedAt`, `achievedMissionIds` |
| `userLiveMissions` | array | `liveMissionPeriodId`, `liveMissionStatus` (`free`), `progress`, `paidProgress`, `achievedMissionIds` |
| `userWeeklyMissionGls` | array | `weeklyMissionGlId`, `progress`, `updatedAt`, `achievedMissionIds` |

`userGamedata`, `userMaterials`, `userHonorMissions` and `userBeginnerMissionV2s` came back too. **Unverified:** the failure answers of both calls, what happens to a started live that never gets a result, and the shapes of the empty fields.

### Results-screen voice

`POST user/{selfId}/live-character-archive-voice/live-result`. Authenticated.

Sent after the result, for the voice line a character speaks on the results screen. The result already unlocks the cut-in voices it lists; this call unlocks that one line.

Request (`liveResultVoiceRequest`), in the order the client sends it:

| Field | Type | Holds |
|---|---|---|
| `liveResultCharacterArchiveVoiceGroupId` | int | the voice group, `3030012` in the sample |
| `liveType` | string | `solo`, the only value seen |
| `userLiveId` | string | the play, from the start |

The response (`LiveResultVoiceResponse`) has a single field, `updatedResources`: the 14 [partial-read](#partial-reads) base keys, plus `userLiveCharacterArchiveVoice` (484 groups before, 485 after, the new one being `3030012`), `userCharacterMissionV2s` and `userBeginnerMissionV2s`. Of the 75 character missions only `collect_character_archive_voice` for character 3 moved, from 23 to 24.

That fits voice group ids of the form type, character, line: `3030012` would be type 3 (results screen), character `03`, line `0012`. The result's cut-in voices start with `2` (`2010070`) and the archive's first groups with `1` (`1010001`). **Unverified:** the layout beyond the character digits, the `liveType` for other lives, and the failure answers.

## Age record

`GET user/na/{selfId}/legal/ageinfo`. Authenticated.

The age the server keeps for the account, most likely for age-based spending rules. The `na` segment is part of the route: `GET user/{selfId}/legal/ageinfo` is answered with `404`. `{selfId}` must be the signed-in account: another player's id is answered with `403`.

The response (`AgeInfoResponse`), **verified** by decrypting a real account's response:

| Field | Type | Holds |
|---|---|---|
| `userId` | int64 | the account |
| `yearOfBirth` | int | sent as uint16 |
| `monthOfBirth` | int | 1–12 |
| `dayOfBirth` | int | |
| `age` | int | whole years, computed by the server |

An account that never entered a birth date gets only `userId`; the library leaves the other four nil.

**Unverified:** what `na` selects (probably the North America region), and the request that sets the birth date.

## Profile honors

`PUT user/{selfId}/profile-honor`. Authenticated. **Verified** by decrypting two real client requests and a response.

Replaces the titles the account displays on its profile. The body has one field, `profileHonors`: the full list of displayed titles, one entry per slot. The client sends an empty array to clear every slot. Each entry carries the [profile](#view-a-players-profile)'s `userProfileHonors` fields without `userId`, in this order:

| Field | Type | Holds |
|---|---|---|
| `seq` | int | the display slot, from `1` |
| `profileHonorType` | string | `normal` for an ordinary honor |
| `honorId` | int | |
| `bondsHonorViewType` | string | `none` for an ordinary honor |
| `bondsHonorWordId` | int | `0` for an ordinary honor |
| `honorLevel` | int | |

The library sends it as `SetProfileHonors`. The response (`ProfileHonorResponse`) has a single field, `updatedResources`, holding the 14 [partial-read](#partial-reads) base keys plus `userBeginnerMissionV2s` in the sample, from clearing every slot. It does not echo the new honors.

**Unverified:** the response to setting honors, the slot count, the other `profileHonorType` values and a bonds honor's entry, and what the server answers for an honor the account does not own.

## Friend requests

`POST`, `PUT` and `DELETE` on `user/{selfId}/friend/{opponentId}`. Authenticated. **Verified** by decrypting real client requests to send and accept one, and the responses to sending, cancelling and accepting.

Sends a friend request to the player `{opponentId}`. The body, in this order:

| Field | Type | Holds |
|---|---|---|
| `message` | string | the note shown with the request |
| `friendRequestSentLocation` | string | the screen it was sent from: `id_search` after looking the player up by id (`FriendRequestLocationIDSearch`) |

The library sends it as `SendFriendRequest`. The `DELETE` withdraws a pending request the account sent; it has no body. The library sends it as `CancelFriendRequest`.

The `PUT` accepts a pending request `{opponentId}` sent to the account. Its body is an encrypted **empty** plaintext, a single block of PKCS7 padding, not a MessagePack value and not an absent body. The library sends it as `AcceptFriendRequest`. It answers in the same shape as the others (`FriendResponse`), with `userHonorMissions` too: the accepted player is listed as `friend`, with `approvedAt` equal to the response's `now` and the `requestExpiredAt` of the request it accepted.

All three answer with the same shape (`FriendResponse`): a single field, `updatedResources`, holding the 14 [partial-read](#partial-reads) base keys plus `userBeginnerMissionV2s` and `userFriends`, the whole friend list after the change (see [partial reads](#partial-reads) for the entry fields). The send's response also carried `userHonorMissions`. In it the new request is listed with `friendStatus` `sent_request` and a `requestExpiredAt` exactly 7 days after the response's `now`. Sending again while that request is pending succeeds, observed live: the list still holds one entry, its `requestExpiredAt` reset to 7 days after the new send.

**Unverified:** the other `friendRequestSentLocation` values, the other `type` values of the `DELETE` (removing a friend, rejecting a request), and what the server answers for a player whose `friendRequestScope` refuses requests.

## Block a player

`POST` and `DELETE` on `user/{selfId}/block/{opponentId}`. Authenticated. **Verified** by decrypting a real client request to block and the responses to blocking and unblocking.

Blocks the player `{opponentId}`. The body repeats both ids from the path, each as a MessagePack **uint64** (`0xcf`), in this order:

| Field | Type | Holds |
|---|---|---|
| `userId` | uint64 | the signed-in account's id |
| `opponentUserId` | uint64 | the player to block |

The library sends it as `BlockUser`. The response (`BlockResponse`) has a single field, `updatedResources`, holding the 14 [partial-read](#partial-reads) base keys plus `userBeginnerMissionV2s`, `userFriends`, and `userBlocks`, the whole block list after the change. Each `userBlocks` entry (`UserBlock`):

| Field | Type | Holds |
|---|---|---|
| `opponentUserId` | int64 | the blocked player |
| `blockStatus` | string | `standard_block` in the sample |
| `opponentUserFriendProfile` | object | the blocked player's summary, the same shape as in a [friend](#partial-reads) entry |

The `DELETE` lifts the block; it has no body. The library sends it as `UnblockUser`. It answers in the same shape, with `userBlocks` sent empty once the last block is lifted.

**Unverified:** the other `blockStatus` values, whether blocking a friend or a player with a pending request also removes it from `userFriends`, and whether `userBlocks` is a [partial-read](#partial-reads) section.

## Login status

`PUT user/{selfId}/login-status`. Authenticated. **Verified** by decrypting a real client request and its response.

Tells the server where in the game the account is; friends see it as `userLoginStatus.loginStatus` in their [friend list](#partial-reads). The body has one field:

| Field | Type | Holds |
|---|---|---|
| `loginStatus` | string | `own_mysekai` on entering the player's own MySEKAI (`LoginStatusOwnMySekai`) |

The response is an empty map. The friend list also shows `offline` (`LoginStatusOffline`).

**Unverified:** the other values the client sends (on leaving MySEKAI, on the home screen), whether the server accepts `offline` from the client, and what it answers for another player's id or an unknown status.

## Module maintenance

`GET module-maintenance/{module}`. Authenticated.

Whether one game module is under maintenance while the rest of the game stays up. `{module}` is uppercase in the path. The modules seen are `MYSEKAI` (`ModuleMySekai`), `MYSEKAI_ROOM` (`ModuleMySekaiRoom`) and `BILLING_SHOP` (`ModuleBillingShop`).

The response (`ModuleMaintenanceResponse`), **verified** by decrypting real responses for all three modules:

| Field | Type | Holds |
|---|---|---|
| `moduleMaintenanceType` | string | the module, lowercased: `mysekai`, `mysekai_room`, `billing_shop` |
| `isOngoing` | bool | `false` when the module is up |

**Unverified:** the other module names, whether the request needs a session at all, and what an ongoing maintenance adds to the response.

## Device-integrity report

`POST user/{selfId}/a0030f53-41e9-4b52-a8a4-993b807d5869`. Authenticated. **Verified** by decrypting a real client request and replaying it against the live server.

The client's anti-cheat self-report. The route is a fixed UUID, hardcoded in the 6.1.5 metadata as the string literal `user/{0}/a0030f53-41e9-4b52-a8a4-993b807d5869`: any other UUID is answered with `404`. On this route `GET` returns `500`, `PUT` returns `405`, and a `POST` with no body returns `400`.

Request (`integrityReportRequest`): a single field, `param`, an HS256 JWT signed with the same shipped secret as the [credential JWT](#authenticate-a-session), with the same `{"typ":"JWT","alg":"HS256"}` header. Its payload, in the client's key order, with the values of a clean device:

| Field | Clean value | Probably flags |
|---|---|---|
| `certificate` | `null` | |
| `jailBreakFlg` | `false` | a jailbroken iOS device |
| `gameGuardianFlg` | `false` | the GameGuardian memory editor |
| `debugAttachFlg` | `false` | an attached debugger |
| `overlayPermissionFlg` | `false` | the Android draw-over-other-apps permission |
| `emulatorFlg` | `false` | an emulator |
| `rootFlg` | `false` | a rooted Android device |
| `dynamicLibrary` | `null` | injected libraries |

Nothing in the payload names the account or device, so the clean report is the same for everyone. The server answers it with `200` and an empty body.

**Unverified:** when the client sends it, whether the server requires it, what `certificate` and `dynamicLibrary` hold when set, and how the server reacts to a flagged report.

## Account state

`GET suite/user/{selfId}`. Authenticated. **Verified** against the live server with a fresh account.

`{selfId}` must be the signed-in account: a request for any other user id is answered with `403`, so this cannot read another player. The response (`SuiteUser`) is the same object registration returns in `updatedResources`: the account's whole state in one map. It is large even for a new account, about 12 MB as JSON, mostly `userCostume3dStatuses` (about 114,000 entries), `userCostume3dShopItems` (about 38,000) and `userMaterialExchanges` (about 4,300).

The top level holds `now` (server clock, epoch milliseconds), `refreshableTypes`, and about 160 `user*` keys, one per game system. Most are arrays and were empty on the sampled account, so their element shapes are unknown. The keys whose shape was observed, and that the library decodes:

| Field | Type | Holds |
|---|---|---|
| `userGamedata` | object | `userId`, `name`, `rank`, `exp`, `totalExp`, `coin`, `virtualCoin`, `deck` (the active `deckId`), `lastLoginAt` |
| `userProfile` | object | `userId`, `profileImageType`; `word` and `twitterId` when set |
| `userConfig` | object | `friendRequestScope`, `defaultMusicType`, `isDisplayLoginStatus`, `naOptoutAdvertisingType`, `naOptoutSupportAndAnalyticsType` |
| `userChargedCurrency` | object | crystals: `free`, `paid`, `paidUnitPrices` (empty when sampled) |
| `userTutorial` | object | `tutorialStatus`, `start` on a new account |
| `userCards` | array | `userId`, `cardId`, `level`, `exp`, `totalExp`, `skillLevel`, `skillExp`, `totalSkillExp`, `masterRank`, `duplicateCount`, `defaultImage`, `specialTrainingStatus`, `createdAt`, `episodes` |
| `userCards[].episodes` | array | `cardEpisodeId`, `scenarioStatus` (`unreleased`, `can_not_read`, …), `scenarioStatusReasons` (`unread_before_scenario`, `not_enough_release_condition`, …), `isNotSkipped` |
| `userDecks` | array | `userId`, `deckId`, `name`, `leader`, `subLeader`, `member1` to `member5` (card ids) |
| `userCharacters` | array | `characterId`, `characterRank`, `exp`, `totalExp` |
| `userUnits` | array | `userId`, `unit` (`idol`, `street`, `piapro`, `none`, …), `rank`, `exp`, `totalExp` |
| `userAreas` | array | `areaId`, `userAreaStatus` (`areaId`, `status`, and `userAreaPlaylistStatus` for areas with a playlist), `actionSets`, `areaItems` (both empty when sampled) |
| `userMusics` | array | `musicId` |
| `userMusicVocals` | array | `musicId`, `musicVocalId` |
| `userPresents` | array | present box: `presentId`, `seq` (int64), `resourceType`, `resourceId` (omitted for currencies), `resourceLevel` (usually omitted), `resourceQuantity`, `reason`, `grantedAt`, `expiredAt` (omitted when it never expires) |

`userCards`, `userConfig` and `userCharacters` carry more fields here than the same keys do in the profile response.

### Partial reads

Two optional query parameters, seen on a real client request, narrow the response. **Verified** against the live server.

| Parameter | Effect |
|---|---|
| `isForceAllReload` | `false` makes the read partial. Left out or `true`, the read is full and `name` is ignored |
| `name` | in a partial read, adds one section. Repeat it (`name=a&name=b`) or comma-separate it (`name=a,b`) for several; mixing the two forms in one URL dropped some names |

A partial read always returns a base set of 14 keys, about 1 MB instead of 12: `now`, `refreshableTypes`, `unreadUserTopics`, `userBillingRefunds`, `userGachaCeilExchanges`, `userHomeBanners`, `userHomeBillingShopDailyRandomItems`, `userInformations`, `userMaterialExchanges`, `userPresents`, `userRankMatchResult`, `userRecommendgls`, `userUnprocessedOrders`, `userViewableAppeal`. Those are nearly the same keys as the home refresh's `updatedResources`, with the same shapes. The full read carries them too.

A `name` value is the section's key in **singular** snake_case: `user_card` for `userCards`, `user_deck` for `userDecks`, `user_subscription` for `userSubscriptions`, `user_friend` for `userFriends`, and `user_gamedata` or `user_profile` for keys already singular. A plural (`user_cards`), camelCase (`userCards`), unknown, or empty name is silently ignored and the request still succeeds. The client sends `name=user_subscription` and `name=user_friend`; `userSubscriptions` was empty on the sampled account.

Each `userFriends` entry (the same shape in the home refresh's `updatedResources`): `opponentUserId`, `friendStatus` (`sent_request` for a request the account sent, `pending_request` for one not yet answered, `friend` once accepted), `isFavorite`, `message` (the note sent with the request), `requestExpiredAt` (epoch milliseconds), `approvedAt` (epoch milliseconds, sent only on an accepted friend), `userLoginStatus.loginStatus` (`online`, `offline`, …; `online` came with `loginStatusUpdatedAt`, epoch milliseconds), and `opponentUserFriendProfile`, which holds the other player's `name`, `userProfile`, `userCard` (the card shown as their icon, with the profile's card fields), `userProfileHonors`, `isMysekaiOwnerAcceptVisitForFriend`, and `userHonorMissions` and `userPlayerFrames` (both empty when sampled).

**Unverified:** which names exist beyond those tested: `user_gamedata`, `user_profile`, `user_config`, `user_charged_currency`, `user_tutorial`, `user_card`, `user_deck`, `user_character`, `user_unit`, `user_area`, `user_music`, `user_music_vocal`, `user_friend`, `user_subscription`.

## Home refresh

`PUT user/{selfId}/home/refresh`. Authenticated. **Verified** by decrypting two real client requests and replaying them against the live server.

The refresh the client runs on the home screen. `{selfId}` must be the signed-in account: another player's id is answered with `403`. `GET` returns `500`. It writes state as well as reading it: a refresh that requests `login_bonus` claims the day's login bonus. The [`X-Login-Bonus-Status`](pjsk-api.md#response-headers) response header probably says whether a bonus is waiting to be claimed (**Unverified**).

Request (`homeRefreshRequest`):

| Field | Value |
|---|---|
| `refreshableTypes` | the things to check, from the list below. At least one is required: an empty list, `null`, or a missing key is answered with `400` |
| `isAdult` | `true` in both captured requests |

The client sends two sets of types:

| Type | Full refresh | Light refresh | Response key it adds |
|---|---|---|---|
| `new_pending_friend_request` | yes | yes | `newPendingUserFriends` |
| `login_bonus` | yes | | `userLoginBonuses`, the bonuses claimed by this call |
| `user_report_thanks_message` | yes | | none seen |
| `streaming_virtual_live_reward_status` | yes | | `receivableRewardStreamingVirtualLiveSchedules` |
| `web_payments` | yes | yes | `shouldReflectWebPayment` (bool) |
| `receivable_unprocessed_serial_code_campaign` | yes | yes | `receivableUnprocessedSerialCodeCampaignIds` |
| `get_displayable_offline_event_info` | yes | yes | `displayableOfflineEventIds` |

**Unverified:** when the client picks each set. The light one leaves out the login bonus, which fits a return to the home screen after the day's first visit. Also unverified: whether `user_report_thanks_message` ever adds a key, and the element shapes of every added key except `userLoginBonuses`, all empty on the sampled account.

The response also carries `updatedResources`, holding only the resources that changed: a second refresh on the same day left out `userLoginBonuses` and `userHonorMissions`, and the light refresh left out `userGamedata`. The keys seen, and that the library decodes:

| Field | Type | Holds |
|---|---|---|
| `now` | int64 | server clock, epoch milliseconds |
| `userGamedata` | object | as in the account state |
| `userPresents` | array | as in the account state |
| `userLoginBonuses` | array | `userId`, `loginBonusId`, `loginBonusType` (`normal`, `limited`), `progress`, `receivedAt`, `displayTexts` (empty when sampled) |
| `userHonorMissions` | array | `honorMissionType` (`collect_stamp`, `login_continued`, `login_total`, …), `progress`, `achievedMissionIds` (empty when sampled) |
| `userInformations` | array | the notice fields of `GET information`; `endAt` is omitted for a few |
| `unreadUserTopics` | array | `userId`, `topicId`, `topicStatus` (`unread`) |
| `userHomeBanners` | array | `homeBannerId`, `homeBannerType`, `seq`, `name`, `assetbundleName`, `transitionDestinationType`, `transitionDestinationId` (sometimes omitted), `url` (rarely sent), `startAt`, `endAt` |
| `userRecommendgls` | array | `recommendglId`, `seq`, `name`, `assetbundleName`, `frequency` (`once`, …), `transitionDestinationType`, `transitionDestinationId`, `startAt`, `endAt` |
| `userGachaCeilExchanges` | array | `userId`, `gachaCeilExchangeId`, `exchangeStatus` (`exchangeable`, `out_period`, `not_released_gl`), `exchangeRemaining` (sometimes omitted) |
| `userMaterialExchanges` | array | `userId`, `materialExchangeId`, `exchangeStatus`, `exchangeCount`, `totalExchangeCount`, `exchangeRemaining` and `refreshedAt` (both sometimes omitted) |
| `userHomeBillingShopDailyRandomItems` | array | `seq`, `billingShopItemId`, `homeBillingShopItemChildGlId`, `startAt`, `endAt` |
| `userRankMatchResult` | object | `liveId`, `liveStatus` (`none` with an empty `liveId` when there is none) |
| `userViewableAppeal` | object | `appealIds` |
| `userFriends` | array | friends and friend requests; see [partial reads](#partial-reads) for the entry fields |
| `refreshableTypes`, `userBillingRefunds`, `userUnprocessedOrders` | array | empty when sampled |

## Server status

`GET system`. No account and no session: send no `X-Session-Token` and no asset or data versions. `X-Install-Id` is optional.

The response (`SystemResponse`) gives the server's maintenance state and every app build the server knows. The fields below are the ones the library decodes:

| Field | Type | Note |
|---|---|---|
| `appVersions` | AppVersion[] | one entry per known app build, described below |
| `maintenanceStatus` | string | `maintenance_out` when the servers are up |
| `profile` | string | server environment, for example `production` |
| `serverDate` | int64 | server clock, epoch milliseconds |
| `timezone` | string | |

Each `appVersions` entry:

| Field | Type | Note |
|---|---|---|
| `appVersion` | string | the app version, as sent in `X-App-Version` |
| `appVersionStatus` | string | `available`, or `not_available` when that build is forced to update |
| `assetVersion` | string | the asset set that build loads |
| `multiPlayVersion` | string | |
| `systemProfile` | string | environment for that build, for example `production` |

This gives each app build's asset version without signing in. The library decodes no data version from it, so that still comes from the auth response.

## In-game notices

`GET information`. No account and no session, like `GET system`.

The response (`InformationResponse`) has a single field, `informations`: every notice the server lists, including expired ones and ones scheduled to start later. Filter on `startAt` and `endAt` to get the notices live right now. The fields below are the ones the library decodes for each notice:

| Field | Type | Note |
|---|---|---|
| `id` | int | |
| `seq` | int | |
| `displayOrder` | int | |
| `title` | string | |
| `path` | string | the notice page; relative to the game's web host when `browseType` is `internal` |
| `informationType` | string | `normal`, `bug`, or `content` |
| `informationTag` | string | category, for example `information`, `gacha`, `music`, `event` |
| `browseType` | string | `internal` or `external` |
| `platform` | string | `all`, or one platform such as `iOS` |
| `startAt` | int64 | epoch milliseconds; can be in the future |
| `endAt` | int64 | epoch milliseconds |
| `bannerAssetbundleName` | string | omitted for notices without a banner |

An `internal` path such as `information/index.html?id=info_unfair_advantage_20261124` opens in the client's web view on the [web host](pjsk-api.md#hosts), with a `t` parameter added: `https://n-production-web.sekai-en.com/information/index.html?id=info_unfair_advantage_20261124&t=639315941255994970`. `t` is a .NET `DateTime` tick count (100 ns since 0001-01-01), here 2026-11-30 00:08:45 UTC, about when the page was opened.
