# Fall Guys (Switch): what the client speaks

Measured from the Switch client 11.6.1 (the owner's own dump, read statically) on 2026-10-24.
Facts only: host names, paths, property names and message names. Nothing here was copied from
any Epic or Mediatonic server. The private research note has the method and the evidence.

## Hosts

| Purpose | Host | Transport |
|---|---|---|
| Identity | `api.epicgames.dev` | EOS SDK over HTTPS. Served by `platforms/switch/games/eos` |
| Parental settings | `api.kws.ol.epicgames.com` | HTTPS |
| Login | `login.fallguys.oncatapult.com`, base path `/api/v1/` | HTTPS, JSON |
| Gateway | `gateway.fallguys.oncatapult.com` | WebSocket over TLS, protobuf-net |
| Analytics | `analytics-gateway.fallguys.oncatapult.com` | WebSocket over TLS |
| Content (CMS) | whatever `contentUrl` in the login answer names | HTTP(S) download |
| Match server | `IpAddress`/`Port` in the gateway's match status | UDP (Hazel, optional DTLS) |

## Sign-in chain

1. EOS sign-in with the console's Nintendo NSA id_token. This is an EOS **Auth** (Epic
   account) login, not only Connect.
2. `POST /api/v1/login` with `type: "EosSignIn"` and `token` set to the EOS Auth access token.
3. Download the content document from `contentUrl`.
4. Open the gateway socket.

## Login service

Paths under `/api/v1/`: `login`, `refresh-content`, `account`, `lookup/account`, `identity`,
`identity/epic`, `social-ban-status`.

`login` request: `type`, `token`, `properties`, `userParameters`, `clientVersion`,
`clientVersionSignature`, `platform`, `contentBranch`.

`login` answer: `token`, `expiry`, `accountId`, `identities`, `roles`, `contentUrl`,
`contentVersion`, `contentEtag`, `additionalProperties`, `tokenType`, `clientFeatures`,
`socialBans`.

Errors: `{title, errorCode, detail}`.

## Gateway envelope

protobuf-net. A frame is a `Message` (`Catapult_Message_V1`) whose concrete subtype
(`Message<T>`, `Result<T>`, `ErrorMessage`, ...) is a sub-message under a per-type field
number fixed by the client's generated serializer. Headers ride in field 1 the same way, as
`MessageHeader` subtypes (Operation, Auth, Correlation, Trace, Timestamp, RequestTime,
DateTimeOverride, UserSession). Incoming batches arrive as `Result<MessageBatch>`.

Preserve the complete field number for each subtype. Operation values are
1 for one-way messages, 2 for requests and 3 for replies. After authentication,
PlayerBootRequest takes a non-generic Result with the same request ID.
The client then queries profile, cosmetics, loadout, wallet and stores.

## Content (CMS)

- The login answer names the document (`contentUrl`) and its version (`contentVersion`). The
  client fetches the URL with a plain GET and `Accept-Encoding: gzip`. It gunzips the body
  itself, and only when the answer carries `Content-Encoding: gzip`. It then reads the body as
  UTF-8 JSON.
- On disk it caches the document as `content_v2/<version>.gdata`, XORed with a key the client
  holds. The XOR applies to the cache only, never to the wire. A new version replaces the
  cached copy.
- Document: one JSON object. `_meta._content_version` must be set. There is one key per table,
  151 tables in 11.6.1 (`internal/cms/tables.go`). Each table is an array of rows, and every
  row has a string `id`.
- **Every table key must be present.** The parser looks each one up directly, so a missing key
  fails the whole document. A `null` or an empty array gives an empty table.
- A field that refers to another row holds that row's id. A `table.id` form also works,
  because the client keeps what follows the first dot. Nested structures are objects.
- Enums are written as member names, matched without regard to case or `_`. Dates are ISO 8601
  strings or epoch seconds. Integers must be JSON integers, and booleans JSON booleans.
- `settings_global` rows are `{id, value}`. The ids are fixed by the client (for example
  `hazel_packet_sequencing`, default `true`, and `hazel_disconnect_timeout`).
- Round scenes are addressable keys shipped in the build (for example `FallGuy_DoorDash`),
  named by `prime_levels.scene_name`.

catapultd serves the authored document at `/content/<version>`.

## Round server

Plain UDP. The client never uses Hazel's DTLS: its transport passes `useDtls = false`.

### Hazel datagrams

Byte 0 is the type, then a 16-bit big-endian id:

| type | layout | notes |
|---|---|---|
| 0 unreliable | `00 seq seq payload` | sequence number; older or repeated ones are dropped |
| 1 reliable | `01 id id payload` | acknowledged, resent until acknowledged |
| 8 hello | `08 00 01 00` | client to server; the ack of it is what connects the client |
| 9 disconnect | `09 [reason]` | |
| 10 ack | `0a id id mask` | bit k of mask also acknowledges id-1-k |
| 12 ping | `0c id id` | every 1.5 s from the client; acknowledged like reliable data |
| 13 welcome | `0d id id hazelId(u32 LE)` | server to client, reliable; gives the id a reconnect names |
| 14 reconnect | `0e id id hazelId(u32 LE)` | client to server from a new address |

Keep datagrams under 1200 bytes. The client stalls at 20 unacknowledged reliable packets.
With the content setting `hazel_packet_sequencing` true, reliable packets carry another
big-endian u16 sequence number after the header; OpenPak's document sets it false.

### Messages

A payload is a run of messages, each `[msgId u8][body]` with no length: a reader must
consume exactly the body. Ids 1-47 are UNet HLAPI's own (Fragment = 17:
`[17][0][u16 len][bytes]` per chunk, then `[17][1]`). The game's messages are
`57 + EnumGameMessageType`. Primitives are HLAPI's: little-endian integers, floats as their
bits, a string as a u16 byte length and UTF-8, HLAPI's packed uint32. Game messages add a
"short string" (packed length and UTF-8), half-float vectors and a smallest-three quaternion.
`internal/gamemsg` has every layout the round server uses.

### One round

```
client  CONNECT_INITIAL (protocol version)  server  CONNECT_INITIAL (key)
client  CONNECT_CLIENT (key proof, entry)   server  CONNECTED_CLIENT (0, player ids)
                                            server  GAME_DATA_OPTIONS (CMS round id, scene),
                                                    START_LOADING_LEVEL
client  SET_READY 1, 2; REQUEST_SPAWN       server  SPAWN_OBJECT per player (authority to its
                                                    owner), QueuedObjectsSpawned, AllPlayersSpawned
client  SET_READY 3                         server  StartIntroCameras
client  SET_READY 4, 5, 6                   server  START_GAME (countdown start, end time)
client  MOTORTASKS, PING                    server  others' movement, PONG (server clock)
                                            server  PLAYER_PROGRESS, QUALIFICATION_PROGRESS
                                            server  ServerEndingRound, END_ROUND, ROUND_RESULTS
```

The server decides who qualifies: the finish trigger reports only on a game server. Each
console has positional authority over its own character, so the server tests the positions
the clients report against the level's finish volume. The server also picks start positions.

## Implementation map

The rounds are the hard part. The client ships the per-obstacle server reactions but none of the
round authority (spawning, qualification, elimination, scoring, show flow), and it has no
client-hosted mode. So `roundd` is written from scratch against the protocol, one round type at a
time (race, survival, team, hunt, logic, final); full parity with Epic's servers is not the goal.
A round type is complete when two accounts on Harbor play it to the results screen.

| Piece | Code |
|---|---|
| EOS sign-in, EOS Auth (Epic account) | `platforms/switch/games/eos` |
| Catapult login (privacy policy, EULA, login) | `cmd/catapultd` |
| Gateway (profile, wallet, settings, matchmaking token) | `cmd/catapultd` |
| Content document (one show, one round) | `internal/cms`, served over plain http: the downloader rejects the OpenPak CA |
| Matchmaking socket and match status | `cmd/catapultd` |
| Round server transport (Hazel, HLAPI framing) | `internal/hazel`, `internal/hlapi` |
| Round server flow (connect, load, spawn, start, end) | `internal/round`, `cmd/roundd` |

## Rewards shop

An authenticated session with a configured Rewards store receives the
`settings_global.store_enabled` and `settings_global.sym_store_enabled`
targets at sign-in. The server ignores unrelated target requests. Switch
11.6.1 also requests the classic `primary` store when opening the shop tab.
The platform shop must return an explicit empty `consumables` array for
product discovery, even if the only offers use Kudos.

GetStoreQuery lists unowned single cosmetics for the configured store. Both
listing and PurchaseBundleCommand check the served currency and cosmetic
rows. The server transaction ID binds the linked account, slot, content ID and price.
Checkout refreshes offers and accepts one matching Kudos line. Rewards
checks the expected price at redemption and records the transaction ID for retries.
An owned item produces no further debit. Switch 11.6.1 requests
GetAllSymphonyStoresQuery. It uses a storefront, section and a single
default bundle per offer. PurchaseSymphonyBundleCommand accepts only
an item payment matching that storefront, section, bundle slot and quote.
Symphony uses the same public ID for the bundle and its layout slot.
A per-account slot makes the client hide the offer. Both paths share
server-generated redemption IDs. IAP and season passes are unsupported. Mutations require a request with a reply mapping and request ID.

Switch 11.6.1 reads social wheels at indexes 0 and 1 while building the
player appearance after content loads. Every loadout includes both wheels,
even with the store disabled. Empty slot maps grant no items. An empty
wheel list interrupts sign-in before the title screen can show the lobby.

Collection and loadout queries read the linked inventory. ConfigureLoadoutCommand
validates all requested upper, lower, faceplate, colour and pattern selections
before saving each slot. Writes are per slot. If a later write fails, reload
the loadout to see which changes persisted.

Run Go tests with FALL_GUYS_SCHEMA_DIR pointing to the schema and RPC files
to include wire round trips. These use a simulated wallet and content rows.
Separately, Harbor with Switch 11.6.1 and a disposable wallet showed
Caramel at 30 Kudos, returned Owned with 470 of 500 remaining, and
saved the colour through Outfits.
