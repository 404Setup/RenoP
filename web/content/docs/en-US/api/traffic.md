---
title: Traffic Pools and Reset Cards
order: 20
category: API Reference
description: Download quotas, IP risk penalties, deduction logs, and account reset cards
---

# Traffic Pools and Reset Cards

All endpoints use binary protobuf from `proto/api/v1/api.proto`; requests and responses use
`application/x-protobuf`. Reset cards and deduction logs require a browser session cookie. Administrators create
cards and inspect logs; users claim and use cards only for their own account.

## Quotas and IP Information

Configure finite authenticated and anonymous quotas in Settings → Service and Network → Traffic.
IP information settings support disabled, MMDB, and vendor API modes. Stored API keys are write-only.
The download inactivity timeout is configurable in seconds and defaults to 30.
Capacity changes preserve consumed usage: remaining capacity is `max(0, new capacity - used capacity)`.

Enhanced limiting is optional and requires enabled IP information and finite global quotas.
Unlimited accounts are exempt. Disabling IP information or making both global tiers unlimited disables enhanced
limiting.
Proxy or abuse flags permanently reduce an anonymous IP pool to 20% by default, including later window resets.
The anonymous percentage is configurable.

For authenticated accounts, seven days of risky-IP usage applies a 60% factor. Continuing risky usage for 31 days
from the first penalty applies an additional 50% factor. Every 18 days on clean IPs removes one active penalty.
A return after inactivity executes at most one pending removal, not multiple accumulated removals.
After the last removal, a further 14-day observation applies. Risky-IP use during recovery or observation restores
removed penalties and adds a 30% factor, up to three penalties. Thus `200 GB × 60% × 50% × 30% = 18 GB`.

Hosting IPs share an additional pool with their provider-declared network when the exact prefix is supported.
IPv4 /24, /23, and /16 multipliers default to 120, 200, and 1200 and are configurable.
IPv6 /64, /56, /48, and /32 multipliers are fixed at 2, 28, 48, and 300.
Other prefixes do not create shared pools. Capacity multiplication saturates rather than overflowing.

## Deduction Logs

Administrators can list download deductions, retained for 14 days. Records include the authenticated account, IP,
file, repository, request path, deducted bytes, active download threads, and resumed-download status.
Interrupted-download refunds update the same record. Pagination returns an opaque `next_cursor`.

| Method | Endpoint                             | Purpose                                            |
|:-------|:-------------------------------------|:---------------------------------------------------|
| GET    | `/api/traffic-quota`                 | Current account or anonymous IP quota              |
| GET    | `/api/traffic-quota/logs`            | Administrator deduction log with optional `cursor` |
| GET    | `/api/settings/ip-database`          | Administrator IP information settings              |
| PUT    | `/api/settings/ip-database`          | Update `IPDatabaseConfig`                          |
| POST   | `/api/settings/ip-database/mmdb`     | Upload MMDB using multipart form data              |
| GET    | `/api/settings/domain/traffic_limit` | Administrator traffic settings                     |
| PUT    | `/api/settings/domain/traffic_limit` | Update `TrafficLimitConfig`                        |

## Reset Cards

Administrators create a CDKEY, deliver to one account, or deliver to all eligible accounts. CDKEY preview requires
confirmation before claiming; it does not reserve the card. Bank cards remain in the account until used or expired.
Hard-reset cards activate atomically when received. A zero card expiration means no expiration.
Global unlimited traffic prevents creation, delivery, claiming, and use. Unlimited users cannot receive any card.
CDKEYs are stored as hashes, and concurrent claims cannot issue the same card twice.

| Kind                    | Effect                                                                   |
|:------------------------|:-------------------------------------------------------------------------|
| `penalty`               | Remove one to three active penalties; removing all also ends observation |
| `hourly`                | Reset the hourly pool                                                    |
| `daily`                 | Reset hourly and daily pools                                             |
| `monthly`               | Reset hourly, daily, and monthly pools                                   |
| `complete`              | Reset all traffic pools, penalties, and observation                      |
| `traffic_credit`        | Add stackable hourly, daily, and monthly bytes                           |
| `publication_reset`     | Reset account publication usage, not team usage                          |
| `publication_credit`    | Add stackable file, storage-byte, and publication-count allowances       |
| `publication_unlimited` | Make account publication unlimited; cannot stack                         |
| `unlimited`             | Make account traffic unlimited and remove all penalties; cannot stack    |

Extra benefits use `extra_validity_seconds`; zero means permanent. Expiry reduces capacity while preserving usage.
Publication benefits belong to the immutable account ID and never affect separately stored team quotas.

| Method | Endpoint                              | Purpose                                                      |
|:-------|:--------------------------------------|:-------------------------------------------------------------|
| GET    | `/api/traffic-quota/cards`            | List available bank cards for the current account            |
| POST   | `/api/traffic-quota/cards`            | Create or deliver `TrafficResetCardRequest` as administrator |
| POST   | `/api/traffic-quota/cards/claim`      | Preview or confirm `TrafficResetCardClaim`                   |
| POST   | `/api/traffic-quota/cards/{card}/use` | Consume a bank card once                                     |

Invalid, expired, consumed, or incompatible cards return `409` with `X-Renop-Error-Code: traffic_card_unavailable`.
Creation and claim bodies are bounded to 4096 bytes. Failed operations do not consume a card or partially update pools.
