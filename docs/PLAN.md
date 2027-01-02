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
| Set owner | Yes, open registration | All of the above, plus save sets on the server, ask for them to be made public and ask for their account to be deleted |
| Administrator | Yes | Approve or reject sets, extend the lifetime of rooms or close empty or public ones, block or delete users, approve requests to delete an account, reset passwords, remove sets |

- Every registered user is a set owner. No grant from the administrator is needed.
- Anyone, with or without an account, can use the card editor and download a set as a ZIP.
- A room creator is recognised by a secret kept in their browser, which gives them control of that room.
- Whoever has control is the host. The host can hand control to any connected player. After that the creator's secret no
  longer counts, and only the new host can hand control back.
- When the host has been disconnected for 2 minutes, control passes by itself to the connected player who joined first.
  It stays with them when the earlier host returns. A host who leaves the lobby passes it on at once.
- Accounts use a username and password, with no email.
- Users change their own password by entering the old one and the new one twice, which logs them out on every other device. Accounts made by a
  social login have no password.
- People can also log in with GitHub, Google, Yandex, Microsoft or Facebook. Each provider is switched on by adding its
  keys to `.env`. A social login makes its own account; it is not joined to a password account with the same name.
- The first administrator is created from `.env` when the server first starts.
- The administrator can delete a user, but not their own account. Nothing of the user is left: sessions, social logins
  and saved sets, public ones too, with their pictures. Backups and logs keep what they had.
- A user can ask on "My sets" for their own account to be deleted, and cancel the request. Nothing changes until the
  administrator approves it; a request cannot be rejected. The administrator cannot ask for their own.
- Approving deletes the account as above, except for the public sets the administrator ticks. Those become the
  administrator's, in their public version: changes that were never approved are dropped.
- A room that uses a set of a deleted user goes on with its own copy until it closes, as when a set is
  removed.
- Under Administration, both deleting a user and closing a room ask for confirmation first.

**Room lifetime**
- A room is fully deleted 3 hours after it is created, even if a game is still running. The set uploaded for it,
  including its images, is deleted with it. Sets saved on the server are not affected.
- The administrator can extend a room's lifetime before it expires, or close a room. A public room can be closed at any time,
  a private one only when nobody is connected to it, whether host, player or viewer. A deleted room cannot be restored.
- Each extension adds 3 hours to the closing time and can be repeated.
- The room shows when it will close.

**Public rooms**
- The room creator chooses whether a room is private (joined by code or link) or public.
- Public rooms are listed on the home page and have no password, so anyone can join and play.
- A player the host removes cannot join that room again, but can still watch. The browser is recognised by a random ID
  it keeps, so another browser or a private window gets around this. Leaving by oneself does not count.
- Player names are not checked.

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

A card has event text (required), a date (required) and an image (optional). A set has a title and a description.

**Languages**
- A set has one or more languages, from the same list as the interface. A language added to the interface can also be
  used in sets.
- A set is translated in full: the title and every card in each of its languages, and the description too if there is
  one. Dates and images are shared. An unfinished translation can only be kept as a draft in the editor.
- Every player picks the language of the cards during the game, separately from the interface. It starts as the
  language of the interface, else English, else the first language of the set. The browser remembers the choice.

**Editor**
- One editor for everyone. It runs in the browser and keeps the draft there, so nothing is stored on the
  server until a set owner saves it.
- It can open a ZIP, edit it and download it again.
- It imports cards from JSON, pasted or from a file, in the format of `set.json`. A preview shows what is wrong with
  which card before anything changes, and such cards are left out. Cards are added to the set, or replace its cards.
  Images are not part of the JSON.
- It gives prompts to copy into any AI chat: one makes cards on a topic without repeating the ones the set already has,
  one turns the user's own list of events into cards without changing its dates, and one translates the set. The game
  does not contact an AI service itself. A translation is matched to the cards by ID and never changes dates or images.

**ZIP format**

```
my-set.zip
  set.json      format version, languages, title, description, cards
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
- Every set in the review queue has a prompt to copy into any AI chat, which asks it to check the dates and texts. It has
  all texts and dates of the set but no pictures. The game does not contact an AI service itself, and the decision stays
  with the administrator.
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

- An account can have 5 private sets. A set is private until the administrator has approved it, so one that waits
  for review or was rejected counts. Public sets do not count, and replacing a set works at the limit. Accounts over
  the limit keep their sets. The administrator has no limit.
- Every upload being processed reserves the unpacked limit under the disk cap, so parallel uploads cannot pass it.

## 5. Architecture

```
Browser (React) ── HTTP: accounts, sets, uploads ──┐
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
| Main hosting target | Self-hosting in Docker, on any machine |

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

**Build information**
- Anyone can ask which build runs, at `GET /api/version`. It answers with `version`, such as `0.1.1-SNAPSHOT`, the
  `commit` the build was made from and the time `builtAt`. The image builds set these.

## 6. Security and privacy

- The server decides every move. A card's date is not sent to any browser until the card is revealed.
- Image addresses are random, so file names cannot give away dates.
- ZIP files are untrusted: reject paths outside the set, enforce the size limits while unpacking, check
  the real file type, and re-encode images, which also removes photo metadata such as location.
- Passwords are hashed with argon2id. Cookies are `HttpOnly` and `SameSite`, and `Secure` when `PUBLIC_URL` is HTTPS.
- Rooms and uploads need no account, so limit the rate of room creation, uploads, registrations, logins and
  room-code attempts by IP address, cap rooms per address and in total, and cap the disk space for uploads.
- Failed password logins and administrator actions are logged, without passwords or visitor addresses.
- Expired rooms and their uploaded files are deleted automatically. Files left over after a server restart
  are deleted at startup.

## 7. Self-hosting in Docker

**Required**
- The project ships a Dockerfile, a `docker-compose.yml` and instructions for them.
- Everything runs with one command where possible: `docker compose up -d`.
- Anyone can host it in Docker. The repository holds nothing about routing or infrastructure: domains, HTTPS and
  reverse proxies are up to the host.

**One-command setup**
- Compose starts one service: the Go server, with the frontend inside. It serves plain HTTP on one port.
- Settings live in one `.env` file, with a documented `.env.example`. Only the administrator password has
  to be filled in.
- The server creates and migrates the database at startup, and creates the first administrator from `.env`.
- Ready-made images are published by CI, so the host does not build anything.

**Expected problems**

| Problem | Plan |
|---|---|
| A reverse proxy hides visitor addresses | Forwarded addresses are trusted only when `TRUST_PROXY` is set, so rate limits work |
| Idle WebSockets get dropped | Regular pings and automatic reconnect |
| Small memory | **(proposed)** Target: runs on 1 CPU and 1 GB RAM. Not measured yet |
| Disk fills up | Cap upload space, delete expired rooms, rotate container logs |
| Data loss | Data in one volume; a documented backup and restore command, with copies kept elsewhere |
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
- End-to-end tests use Playwright. They start the whole Compose setup with an
  empty database, and drive real browsers in desktop and phone sizes.
- End-to-end scenarios: two players finish a game from an uploaded ZIP, including a reconnect; a user
  registers and publishes a set, and the administrator approves it; an expired room is deleted (with a short
  lifetime set for the test); an expired private set is deleted.
- CD: a version tag on `master` runs all tests, publishes the amd64 and arm64 images and creates a GitHub release.
  Every merge into `master` publishes a snapshot image, such as `1.0.1-SNAPSHOT`, after its tests pass. Updating a server stays a manual command.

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
8. My sets (set owners), with review status, deletion dates, the Publish button and the request to delete the account.
9. Administration: users, deletion requests, sets, the review queue and active rooms with their closing times.

The header is set apart from the page: it is on darker paper, edged with the black and white scale of a map. It holds
the logo with the title and the menu button. There is no footer.

The menu takes the whole height on the right. From top to bottom it has:
- the first letter of the username, the username and the role (player or administrator); a click on them shows
  "Log out". A guest sees "Guest" instead, with the buttons "Log in" and "Sign up";
- the links to the card editor and "My sets", with icons. For the administrator also "Administration", which opens a
  list of its sections: review, sets, users, deletion requests and rooms. Each section is a page with its own address;
- the choice of the interface language;
- the version of the build (the release or snapshot number, or `dev` for a local build) and a link to the developer's
  page, <https://dp9v.github.io>.

On a screen at least 1200 px wide the menu is a sidebar beside the page, open by default; on a narrower one it slides
over the page. The button opens and closes it.

Every screen works on phones and computers. On a phone the timeline scrolls, and cards are placed by
tapping a card and then a slot, with no dragging required. Every card has a button that opens it large, with all of
its text and the whole picture, without making a move. Game logic stays separate from
the look.

**Visual design: an old map of discoveries**
- Aged paper, dark green ink and sealing-wax red. Headings and dates are set in Alegreya, the rest in Golos Text.
- The home page has one drawn scene: the horizon goes through the eras, and an old star chart fills the sky.
  Working pages, such as the editor and administration, have the same colours but no pictures.
- The timeline is a strip of a map, where every event is a star on a dotted route. A revealed card is coloured by its era.
- A card without its own picture shows a clock face. It is added on screen only, and is never saved in a set.
- Only a right move is animated: the card lands, its star flares up and the date is revealed. There is no animation
  for people who asked their system for reduced motion.
- All drawings are our own, in `web/src/assets`.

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
| 8 | Release: Docker instructions, backups, room expiry and limits, README, license, sample set | Someone else can host it by following the README |

Room creation and uploads are open to anyone, so the server should not be public before the limits and room
expiry of milestone 8 are in place.

## 11. Not in the first version

Timers, challenges, in-game chat, a separate TV table screen, email and password recovery, game history and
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
| Host adds seats, kicks, bans and pauses | Kick, which also keeps the player out, and pause |
| Viewers can watch and chat | Viewers, useful as a TV screen |
| In-game chat and game log | No chat, game log only |
| Automatic reconnect | Same |
| Single play against bots | Not in the first version **(proposed)** |
| Time limits and appeals | Left out, as already decided |
| Desktop and Steam builds | Web only |
