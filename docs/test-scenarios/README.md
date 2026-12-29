# Erastack test scenarios

What to test on a running Erastack and what to expect. They are meant for a test server, never for one with real players.

Status: **draft, not approved, nothing here is automated yet.** A scenario marked **(proposed)** is new and waits for the
owner's approval. Rules for changing them are in [AGENTS.md](../../AGENTS.md).

| File | Area | IDs |
|---|---|---|
| [links.md](links.md) | Links, addresses, simple checks, build information | L |
| [accounts.md](accounts.md) | Accounts and access rights | A |
| [packs.md](packs.md) | Card sets: create, edit, import | P |
| [review.md](review.md) | Publishing and approval | R |
| [rooms.md](rooms.md) | Rooms and playing | G |
| [admin.md](admin.md) | Administration | M |
| [usability.md](usability.md) | Usability review | U |

## Actors

- **admin**: the administrator of the test server.
- **alice**, **bob**: registered users, with usernames such as `qa-alice`.
- **guest**: no account.
- **phone**: any of them on a 390 px screen.

Each actor has a separate browser. Every username and set title made during a run starts with `qa-`.

Quoted messages are those of the English interface. A "set" is what `packs.md` tests.

## Which build is tested

`GET /api/version` needs no login and answers, for example:

```json
{ "version": "0.2.1-SNAPSHOT", "release": "0.2.0", "commit": "4fd1178…", "builtAt": "2026-12-29T10:00:00Z" }
```

| Field | Meaning |
|---|---|
| `version` | A release such as `0.2.0`, a snapshot such as `0.2.1-SNAPSHOT`, or `dev` for a local build |
| `release` | This release, or the one a snapshot comes after. Empty for a local build and before the first release |
| `commit` | The commit it was built from, `unknown` for a local build |
| `builtAt` | When it was built, in UTC; `unknown` for a build without Docker |

Two builds are the same only if `commit` and `builtAt` are both equal. The `version` of two snapshots can be equal.

## Limits to expect

All actors of a run usually share one address. With the default settings, one address gets per hour 10 registrations,
40 logins, 30 new rooms, 40 uploads and 200 wrong room codes, and has at most 10 rooms open. Beyond that the answer is
"Too many attempts. Try again later." or "Too many rooms are open. Try again later.", which is not a failure. A test
server may allow more.

## Cleaning up

A run removes everything it created, also after a failure, and starts by removing `qa-` leftovers of earlier runs. Logged
in as admin, use the buttons under Administration or these requests:

| Remove | Find with | Delete with |
|---|---|---|
| Rooms whose set title starts with `qa-` | `GET /api/admin/rooms` | `DELETE /api/admin/rooms/{code}` |
| Users whose name starts with `qa-`, with all their sets | `GET /api/admin/users` | `DELETE /api/admin/users/{id}` |
| `qa-` sets of other accounts, such as admin's | `GET /api/admin/sets` | `DELETE /api/sets/{id}` |

Editor drafts and room keys are kept only in the browser and go with it. Server logs stay.

## Rules

- A scenario is failed only for what was observed. If it could not be run, it is blocked, never passed.
- A confirmed bug gets its own scenario, so it is checked from then on.
- No load or disk-filling tests: the server may be shared with other services.
- Expiry (rooms, private sets, sessions) is left to the application's own tests, which use short lifetimes.
