# Deploy: fall-guys

Facts from the `Dockerfile`, `cmd/catapultd/main.go` and `cmd/roundd/main.go`.

## Build

The `Dockerfile` builds both binaries from `./cmd/catapultd` and `./cmd/roundd` into a
`gcr.io/distroless/static` image that runs as `nonroot`. The default entrypoint is `/catapultd`;
run the same image with `--entrypoint /roundd` for the round server.

Plain HTTP runs inside the pod network. Traefik terminates the console's TLS for the
`oncatapult.com` names and forwards the stream.

## Ports

| Port | Protocol | Process | Setting |
| --- | --- | --- | --- |
| `23530` | TCP | `catapultd` (login, gateway, content, internal match endpoint) | `CATAPULT_ADDR` |
| `23533` | UDP | `roundd` (Hazel round transport) | `ROUND_ADDR` |

## Environment

| Variable | Process | Default | Meaning |
| --- | --- | --- | --- |
| `CATAPULT_SECRET` | both | none, required | Signs session tokens and the round server's entry tokens |
| `CATAPULT_ADDR` | `catapultd` | `:23530` | Listener |
| `EOSD_JWKS_URL` | `catapultd` | `http://127.0.0.1:22620/auth/v1/oauth/jwks` | eosd's published keys, used to check EOS Auth tokens |
| `CATAPULT_CONTENT_BASE` | `catapultd` | `http://login.fallguys.oncatapult.com` | Base of the content (CMS) document URL |
| `CATAPULT_CONTENT_VERSION` | `catapultd` | `internal/cms` version | Content document version |
| `CATAPULT_MMS_URL` | `catapultd` | `wss://gateway.fallguys.oncatapult.com/mms` | Matchmaking socket URL |
| `CATAPULT_MIN_PLAYERS` | `catapultd` | `2` | Players needed to start a match |
| `CATAPULT_MAX_WAIT` | `catapultd` | `30s` | How long matchmaking waits |
| `ROUND_SERVER_IP` | `catapultd` | `127.0.0.1` | Round server address handed to clients |
| `ROUND_SERVER_PORT` | `catapultd` | `23533` | Round server port handed to clients |
| `ROUND_ADDR` | `roundd` | `:23533` | Round server UDP listener |
| `ROUND_LEVEL` | `roundd` | `round.DefaultLevel` | Round to run; must be a known level |
| `CATAPULT_INTERNAL_URL` | `roundd` | `http://127.0.0.1:23530` | `catapultd` base for match lookups |

## Rewards sessions and durable state

`roundd` reports `game_sessions.fall-guys`: a player counts once per match after 3 minutes in it with another
player. The room is the whole match (the show), under the match id catapultd and roundd share: minutes add up
across rounds, and a player stays in the match for 2 minutes after their connection drops (the client leaves
the round server between rounds), so only elimination or leaving ends it. `catapultd` maps the Epic account to a BAAS user id at login (eosd `GET /internal/v1/owner/<id>`)
and `roundd` reads that back from `catapultd` `/internal/v1/baas`. Accounts eosd never issued are left
out and never count.

| Variable | Process | Meaning |
| --- | --- | --- |
| `FALL_GUYS_DATABASE_URL` | both | Postgres (`postgres://fall_guys:...@openpak-postgres:5432/fall_guys?sslmode=disable`): `fg_accounts` (account -> BAAS id) and `fg_session_clock`. Pool of 2. Down: runs on memory, ERROR log, retried every 30 s. Unset: memory only (development) |
| `EOS_INTERNAL_URL`, `EOS_INTERNAL_KEY` | `catapultd` | eosd health listener (`http://openpak-eos:22621`) and its internal key (eos >= v0.5.0) |
| `REWARDS_EVENTS_URL`, `REWARDS_EVENTS_KEY` | both | rewards (bridge `http://openpak-rewards:20180`); unset: no events or wallet |
| `FALL_GUYS_REWARDS_STORE` | `catapultd` | Store ID for classic and Symphony offers. Leave unset to disable shop and loadout integration. |
| `FALL_GUYS_REWARDS_CATALOG_FILE` | `catapultd` | Optional path to a Rewards import JSON file (`{"items":[...]}`) produced from the matching Switch build by `tools/gen_rewards.py` (which also accepts `--atlas-costumes`, `--atlas-patterns`, and `--out-art` to export 320x320 PNG previews). When set, `catapultd` appends its deliverable `colour`, `pattern`, `faceplate`, `upper`, and `lower` entries (plus `rare`, `epic`, and `legendary` rarities) to the served CMS document before computing the content version. Unset keeps the built-in 5 starter items and Caramel (`colour_generic_002`). |
| `REWARDS_SESSION_MIN` | `roundd` | optional, default 3m |

For Switch 11.6.1, use nx-shop v0.5.7 or later. Import
[the starter catalogue](../tools/rewards.json) into Rewards for `fall-guys`.
Activate the five unpriced base rows and the Caramel offer. Set
`FALL_GUYS_REWARDS_STORE=primary` and restart catapultd for testing.

Keep the public store disabled until the target build reaches the gateway and the
served CMS defines Kudos and verified cosmetic rows matching the Rewards
catalogue. Test the displayed price, receipt and equipped outfit on reconnect
with an isolated wallet before enabling purchases for players. Unset the
store ID and restart catapultd to turn off checkout without disabling wallet reads.

Matchmaking's live queue and in-flight matches are not persisted: they exist only while the round
server's UDP connections do.

## Account erasure

`DELETE /internal/accounts/{account_id}/data` on catapultd's own erase listener (`ERASE_ADDR`, default `:9099`; `http://openpak-fall-guys:9099`), never published or routed, header `Authorization: Bearer <ACCOUNT_ERASE_KEY>`; key unset answers 503. Needs `ACCOUNT_GRPC_ADDR` + `ACCOUNT_INTERNAL_KEY` (read-only core link lookup: the Fall Guys account id is an HMAC and cannot be reversed). Answers `{"service":"fall-guys","rows":N}`.

Erased: `fg_accounts` rows mapped to the account's BAAS ids, the account's keys in `fg_session_clock`, and catapultd's memory (id cache, matchmaking queue, latest match). roundd keeps only a short-lived in-process copy of the mapping and clock, which expires with the match and is not re-saved once the mapping row is gone. Kept: nothing; the service stores no profile, inventory or UGC.

## Process termination

Send `SIGTERM` or `SIGINT` and allow at least ten seconds before forcing a stop.
The HTTP frontend drains requests and the round server closes its UDP transport on termination.
Check the service logs before retrying interrupted writes.

## Testing the Switch gateway

The 11.6.1 client opens a separate TLS connection after the content download.
Harbor completed authentication and requested the wallet and Symphony
stores with the dedicated public hostname and the override below.
Use full-width message and header subtype tags from the matching build.
Check for collisions before exporting the schema. Every nonempty RPC
response type needs a matching Result subtype. Truncated tags prevent
authentication or leave the client waiting on a missing response.

For an isolated test, serve only GET WebSocket upgrades for /ws and /mms on
fg-gateway.openpak.org with a publicly trusted TLS certificate, forwarding
to catapultd. Set CATAPULT_MMS_URL to wss://fg-gateway.openpak.org/mms.
Verify the hostname, certificate and WebSocket upgrade before using the overlay.
Keep internal routes private. The gateway requires authentication within 20
seconds and binds the connection to the first authenticated account.

With UnityPy 1.25.4 installed, run
`python3 tools/gateway_config.py /path/to/Data/resources.assets /path/to/profile/load`
on your own 11.6.1 files. This creates a separate OpenPakGateway override.
It changes only the gateway setting and refuses to overwrite a file. Remove
the OpenPakGateway directory to undo it. Never distribute the generated file.
