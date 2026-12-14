# Fall Guys

OpenPak's Fall Guys Server.

| | |
| --- | --- |
| Game | [Fall Guys](https://openpak.org/titles#t-21) |
| Network | Nintendo Switch |
| Licence | AGPL-3.0-only |

## What it serves

| Host | What | Served by |
| --- | --- | --- |
| `login.fallguys.oncatapult.com` | Login (`/api/v1/`), content document | `catapultd` |
| `gateway.fallguys.oncatapult.com` | Gateway socket: profile, wallet, settings, matchmaking | `catapultd` |
| UDP `23533`, address from the match status | Rounds (Hazel transport) | `roundd` |

## Run

```sh
go build -o catapultd ./cmd/catapultd
go build -o roundd ./cmd/roundd
CATAPULT_SECRET=<secret> ./catapultd
CATAPULT_SECRET=<secret> ./roundd
```

## Docs

- [Protocol](docs/protocol.md)
- [Deploy](docs/deploy.md)
- [Design](docs/design.md)
- [Evidence still needed](docs/evidence-needed.md)

PRDs: openpak/prds (private)

Live compatibility status: [openpak.org/titles#t-21](https://openpak.org/titles#t-21).

## Licence

AGPL-3.0-only. See [LICENSE](LICENSE).

## Shared Rewards balance

With REWARDS_EVENTS_URL and REWARDS_EVENTS_KEY set, catapultd resolves the
authenticated session through the EOS account map and reads Rewards for each
GetWalletQuery. One point maps to one Kudo. Missing links, disabled integration
and lookup failures return zero. The display caps at the signed 32-bit limit.
This read-only integration leaves outfits, premium currencies and purchases
unchanged. The OpenPak website remains the place to redeem points.
