# Erastack: design and implementation plan

A web version of a timeline card game. Players take turns placing event cards in date order on a shared
timeline. Card sets are custom. The project is open source (MIT) and self-hosted.

The name is **Erastack** (repository `erastack-game`). The project uses its own name, art and card sets, not those of the published
Timeline game. Before publishing, check the name in trademark databases (TMview, USPTO).

Items marked **(proposed)** are not approved yet. Each one needs the owner's approval before it is implemented.

## 1. Roles

| Role | Account | Can do |
|---|---|---|
| Player | No | Join a room with a name and room code |
| Room creator | No | Create a room, then pick a public set or upload a ZIP set for that room |
| Set owner | Yes, open registration | All of the above, plus save sets on the server and ask for them to be made public |
| Administrator | Yes | Approve or reject sets, extend room lifetime, block users, reset passwords, remove sets |

- Every registered user is a set owner. No grant from the administrator is needed.
- Anyone, with or without an account, can use the card editor and download a set as a ZIP.
- A room creator is recognised by a secret kept in their browser, which gives them control of that room.
- Accounts use a username and password, with no email.
- People can also log in with GitHub, Google, Yandex, Microsoft or Facebook. Each provider is switched on by adding its
  keys to `.env`. A social login makes its own account; it is not joined to a password account with the same name.
- The first administrator is created from `.env` when the server first starts.

**Room lifetime**
- A room is fully deleted 3 hours after it is created, even if a game is still running. The set uploaded for it,
  including its images, is deleted with it. Sets saved on the server are not affected.
- The administrator can extend a room's lifetime before it expires. A deleted room cannot be restored.
- Each extension adds 3 hours to the closing time and can be repeated.
- The room shows when it will close.

**Public rooms**
- The room creator chooses whether a room is private (joined by code or link) or public.
- Public rooms are listed on the home page and have no password, so anyone can join and play.

## 2. Game rules

**Setup**
1. The room creator picks a set, the maximum number of players and the cards per player.
2. Players join by room code or link. The creator can also play.
   Everyone except the creator presses **Ready**, then the creator starts the game.
3. On start, one card goes face up on the timeline and each player gets a hand. Turn order is random.

**Turn**
1. The active player picks a card from their hand and a slot on the timeline.
2. Correct: the card stays on the timeline.
3. Wrong: the card is removed and the player draws a new one. Everyone sees the card, its date and
   where it belonged.

**End**
- When someone empties their hand, the round is finished so everyone has had the same number of turns.
  All players with empty hands share the win.
- If the deck runs out and a replacement is needed, the game ends after that round and the players with
  the fewest cards share the win. The replacement that could not be drawn still counts as a card in hand, so a wrong last
  card cannot win.

There are no timers and no challenges. Because there are no timers, the room creator can skip a disconnected player, so
one lost phone does not stop the game. The creator can also remove any player and pause the game.

Anyone with the code can watch without playing, for example on a TV. Everyone sees a log of past moves.

## 3. Dates

- A date has a year, an optional month and an optional day (a day needs a month). BC years are supported.
- There is no year 0. Very old events are entered as a BC year.
- If two dates cannot be ordered at the precision they share (`1969` and `20 July 1969`, or two identical
  dates), either order is accepted.
- A placement is checked against **every** card on the timeline, not only the two neighbours: nothing to the
  left may be later, and nothing to the right may be earlier. Checking neighbours alone gives wrong results
  when year-only and full dates are mixed.

## 4. Card sets

A card has event text (required), a date (required) and an image (optional). Card text can be in any
language. A set has a title, a description and a language label.

**Editor**
- One editor for everyone. It runs in the browser and keeps the draft there, so nothing is stored on the
  server until a set owner saves it.
- It can open a ZIP, edit it and download it again.

**ZIP format**

```
my-set.zip
  set.json      format version, title, description, language, cards
  images/       files referenced from set.json
```

**Use in a room**
- A room creator picks a public set or uploads a ZIP. An uploaded set is used for that room only and deleted with
  the room, 3 hours after the room was created unless the administrator extends it.
- A set owner can also save a set to the server.

**Publishing**
- A saved set is private: only its owner can use it.
- To publish a set, its owner clicks **Publish**. It is sent for review and becomes public only after the
  administrator approves it.
- The administrator can reject it, with a reason, or remove a public set.
- Editing a public set only means the new version needs approval. The old version keeps working normally until
  then.

**Private set lifetime**
- A private set is deleted, with its images, 6 months after it was created.
- Approved public sets do not expire.
- A set waiting for review is not deleted until the administrator has decided.
- Editing a set does not restart the 6 months.
- The owner sees the deletion date and can download the set as a ZIP before it.

**Limits** (configurable, defaults shown): ZIP 50 MB, unpacked 100 MB, 500 cards, 2 MB per image,
JPEG, PNG or WebP only.

## 5. Architecture

```
Browser (React) ── HTTPS: accounts, sets, uploads ──┐
                └─ WebSocket: rooms, game ──────────┤  Go server ── SQLite
                                                    │            └─ image files
```

| Part | Choice |
|---|---|
| Backend | Go, standard `net/http` router |
| Real time | WebSocket (`github.com/coder/websocket`) |
| Database | SQLite (`modernc.org/sqlite`, no C compiler needed) |
| Frontend | React, TypeScript, Vite |
| Mobile | Handled by the frontend: one responsive web app, no native app |
| Translations | `react-i18next`, English and Russian |
| Delivery | One Docker image (amd64 and arm64) with the frontend embedded in the Go binary |
| Deployment | Docker and Docker Compose, with written instructions; one command where possible |
| Main hosting target | A VDS |
| HTTPS | Caddy as a reverse proxy in the Compose file |

**Stored in the database:** users, login sessions, saved sets and their review status, cards.

**Kept in memory:** rooms and running games. A server restart ends current games, which is acceptable for
the first version.

**Layout**

```
cmd/server/          entry point, health check and backup command
internal/game/       rules and date comparison, no network or database code
internal/room/       rooms, connections, reconnects
internal/cardset/    ZIP reading and validation, images
internal/auth/       passwords and social logins
internal/limits/     every limit, in one place
internal/server/     HTTP API
internal/store/      SQLite and migrations
web/                 React app
e2e/                 end-to-end tests
samples/             card sets to try
docs/
```

## 6. Security and privacy

- The server decides every move. A card's date is not sent to any browser until the card is revealed.
- Image addresses are random, so file names cannot give away dates.
- ZIP files are untrusted: reject paths outside the set, enforce the size limits while unpacking, check
  the real file type, and re-encode images, which also removes photo metadata such as location.
- Passwords are hashed with argon2id. Cookies are `HttpOnly`, `Secure` and `SameSite`.
- Rooms and uploads need no account, so limit the rate of room creation, uploads, registrations, logins and
  room-code attempts by IP address, cap rooms per address and in total, and cap the disk space for uploads.
- Failed password logins and administrator actions are logged, without passwords or visitor addresses.
- Expired rooms and their uploaded files are deleted automatically. Files left over after a server restart
  are deleted at startup.

## 7. Deployment on a VDS

**Required**
- The project ships a Dockerfile, a `docker-compose.yml` and instructions for them.
- Everything runs with one command where possible: `docker compose up -d`.
- A VDS is the main hosting target, so its problems are planned for in advance.

**One-command setup**
- Compose starts two services: the Go server, with the frontend inside, and Caddy.
- Settings live in one `.env` file, with a documented `.env.example`. Only the domain and the administrator
  password have to be filled in.
- The server creates and migrates the database at startup, and creates the first administrator from `.env`.
- Ready-made images are published by CI, so the VDS does not build anything.
- Before the first run, the owner still has to install Docker and point the domain to the VDS.

**Expected VDS problems**

| Problem | Plan |
|---|---|
| HTTPS certificates | Caddy gets and renews them; its data is kept in a volume |
| No domain yet | An HTTP-only mode for testing; login and uploads are not safe in it |
| Proxy hides visitor addresses | Trust forwarded addresses from Caddy only, so rate limits work |
| Idle WebSockets get dropped | Regular pings and automatic reconnect |
| Open ports | Publish only 80 and 443; the Go server is reachable only through Caddy |
| Small memory | **(proposed)** Target: runs on 1 CPU and 1 GB RAM. Not measured yet |
| Disk fills up | Cap upload space, delete expired rooms, rotate container logs |
| Data loss | Data in one volume; a documented backup and restore command, with copies kept off the VDS |
| Crash or reboot | `restart: unless-stopped` and a health check |
| Updates | Pull and restart with one command; version-pinned images; back up before migrations |
| Restart ends games | **(proposed)** Announce updates, or restart when no rooms are active |
| Secrets | Kept in `.env`, never in the repository or the image |

### CI/CD and tests

**Required**
- The application is covered by a CI/CD pipeline.
- The backend has base unit tests.
- End-to-end tests run against the full setup.

**Details**
- CI runs in GitHub Actions on every pull request and on `master`; a failing step blocks the merge
  (this needs a branch protection rule on GitHub).
- Steps: Go lint, static analysis and unit tests, frontend type check, build and unit tests, dependency vulnerability
  checks, Docker image build, end-to-end tests.
- Coverage is enforced: at least 75% for Go, and 80% for the unit-tested frontend files (`dates.ts`, `sets.ts`).
  The README shows the current values for `master`.
- Unit tests start with game rules, date comparison, ZIP validation, roles, room expiry and private set expiry.
- End-to-end tests use Playwright. They start the whole Compose setup, including Caddy over HTTP, with an
  empty database, and drive real browsers in desktop and phone sizes.
- End-to-end scenarios: two players finish a game from an uploaded ZIP, including a reconnect; a user
  registers and publishes a set, and the administrator approves it; an expired room is deleted (with a short
  lifetime set for the test); an expired private set is deleted.
- CD: a version tag on `master` runs all tests, publishes the amd64 and arm64 images and creates a GitHub release.
  Every merge into `master` publishes a snapshot image, such as `1.0.1-SNAPSHOT`, after its tests pass. Updating the VDS stays a manual command.

## 8. Future monetization

**Required:** it must be possible to add some kind of monetization later. None is built in the first version.

**Preparation**
- Keep limits (room lifetime, upload size, number of saved sets) in one place, so they can differ per account.
- Give every user a permanent ID that payments can refer to.
- Keep payment code separate from the game rules.

**To decide before adding it**
- What is paid for, for example longer rooms, higher limits or premium sets.
- Room creators have no account, so anything paid needs an optional account or a one-time code.
- Accounts have no email, which payments and receipts usually need.
- The MIT license lets anyone else host the game and charge for it.
- Selling user-made sets needs rules on who owns the text and images.

## 9. Screens

1. Home: create a room, join by code, log in, open the editor.
2. Register and log in.
3. Create room: choose or upload a set, set player and card limits.
4. Lobby: room code, link, player list, start.
5. Game: shared timeline, own hand, whose turn it is, card counts, reveal of the last move.
6. Result: winners, play again.
7. Card editor.
8. My sets (set owners), with review status, deletion dates and the Publish button.
9. Administration: users, sets, the review queue and active rooms with their closing times.

Every screen works on phones and computers. On a phone the timeline scrolls, and cards are placed by
tapping a card and then a slot, with no dragging required. The visual design will be reworked later, so
game logic stays separate from the look.

## 10. Milestones

Each one ends with something that can be tried. Each one also adds its unit and end-to-end tests.

| # | Milestone | Done when |
|---|---|---|
| 1 | Project skeleton: Go server, React app, Docker image, CI with unit and end-to-end tests | `docker compose up -d` serves a page, and CI tests it |
| 2 | Game rules and date comparison | Unit tests cover mixed precision, BC, wrong placement, shared win, empty deck |
| 3 | ZIP format, validation, editor | A set can be made, downloaded and reopened; bad ZIPs are rejected |
| 4 | Rooms and play, using an uploaded ZIP | Several devices finish a game, including a reconnect |
| 5 | Accounts and roles | Registration and login work, and a room can be created without an account |
| 6 | Saved and public sets, administration | A set owner clicks Publish, the administrator approves it and someone else plays it |
| 7 | English and Russian, phone layout, polish | All screens work in both languages on a phone |
| 8 | Release: HTTPS setup, VDS instructions, backups, room expiry and limits, README, license, sample set | Someone else can host it by following the README |

Room creation and uploads are open to anyone, so the server should not be public before the limits and room
expiry of milestone 8 are in place.

## 11. Not in the first version

Timers, challenges, in-game chat, a separate TV table screen, CSV import, email and password recovery, game history and
statistics.

## 12. Principles shared with SIGame

Based on the [SIGame web client](https://github.com/VladimirKhil/SIOnline) documentation and source, read on
2026-12-23. The game server is not part of that repository.

| SIGame | Erastack |
|---|---|
| Enter with a display name; no account needed to play | Same |
| Anyone can create a room | Same |
| Content is a package file (`.siq`, a ZIP), uploaded for a game or picked from an online library | Same: ZIP set or public set |
| Separate package editor | Card editor |
| Roles in a room: showman (human or bot), players, viewers; the creator is the host | Host and players; the server judges moves, so there is no showman |
| Lobby listing games, with search and optional password | Public rooms are listed on the home page, without passwords; private rooms are not listed |
| Join from the lobby or by PIN | Room code and link |
| Players press Ready, the host starts | Same |
| Host adds seats, kicks, bans and pauses | Kick and pause |
| Viewers can watch and chat | Viewers, useful as a TV screen |
| In-game chat and game log | No chat, game log only |
| Automatic reconnect | Same |
| Single play against bots | Not in the first version **(proposed)** |
| Time limits and appeals | Left out, as already decided |
| Desktop and Steam builds | Web only |
