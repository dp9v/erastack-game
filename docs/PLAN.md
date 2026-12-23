# Erastack: design and implementation plan

A web version of a timeline card game. Players take turns placing event cards in date order on a shared
timeline. Card sets are custom. The project is open source (MIT) and self-hosted.

The name is **Erastack** (repository `erastack-game`). The project uses its own name, art and card sets, not those of the published
Timeline game. Before publishing, check the name in trademark databases (TMview, USPTO).

Items marked **(proposed)** were not discussed yet. Please check them.

## 1. Roles

| Role | Account | Can do |
|---|---|---|
| Player | No | Join a room with a name and room code |
| Room creator | Yes, open registration | Create rooms, play public sets, upload a ZIP set for one room |
| Set owner | Yes, granted by the administrator | All of the above, plus save sets on the server and make them public |
| Administrator | Yes | Grant or revoke set owner, block users, reset passwords, remove sets |

- Anyone, with or without an account, can use the card editor and download a set as a ZIP.
- Accounts use a username and password, with no email. **(proposed)**
- The first administrator is created with a command on the server. **(proposed)**

## 2. Game rules

**Setup**
1. The room creator picks a set, the maximum number of players and the cards per player.
2. Players join by room code or link. The creator can also play. **(proposed)**
3. On start, one card goes face up on the timeline and each player gets a hand. Turn order is random. **(proposed)**

**Turn**
1. The active player picks a card from their hand and a slot on the timeline.
2. Correct: the card stays on the timeline.
3. Wrong: the card is removed and the player draws a new one. Everyone sees the card, its date and
   where it belonged.

**End**
- When someone empties their hand, the round is finished so everyone has had the same number of turns.
  All players with empty hands share the win.
- If the deck runs out and a replacement is needed, the game ends after that round and the players with
  the fewest cards share the win. **(proposed)**

There are no timers and no challenges. Because there are no timers, the room creator can skip or remove a
disconnected player, so one lost phone does not stop the game. **(proposed)**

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
- A room creator uploads a ZIP. It is used for that room only and deleted when the room closes.
- A set owner can also save it to the server, as private or public.

**Limits** (configurable, defaults **proposed**): ZIP 50 MB, unpacked 100 MB, 500 cards, 2 MB per image,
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
| Translations | `react-i18next`, English and Russian |
| Delivery | One Docker image (amd64 and arm64) with the frontend embedded in the Go binary |
| HTTPS | A reverse proxy such as Caddy |

**Stored in the database:** users, login sessions, saved sets, cards.

**Kept in memory:** rooms and running games. A server restart ends current games, which is acceptable for
the first version. **(proposed)**

**Planned layout**

```
cmd/server/          entry point and admin command
internal/game/       rules and date comparison, no network or database code
internal/room/       rooms, connections, reconnects
internal/cardset/    ZIP reading and validation, images
internal/auth/       accounts and roles
internal/store/      SQLite and migrations
web/                 React app
docs/
```

## 6. Security and privacy

- The server decides every move. A card's date is not sent to any browser until the card is revealed.
- Image addresses are random, so file names cannot give away dates.
- ZIP files are untrusted: reject paths outside the set, enforce the size limits while unpacking, check
  the real file type, and re-encode images, which also removes photo metadata such as location.
- Passwords are hashed with argon2id. Cookies are `HttpOnly`, `Secure` and `SameSite`.
- Registration is open, so limit the rate of registrations, logins, room-code attempts and uploads, and cap
  rooms per user and in total.
- Idle rooms and their uploaded files are deleted automatically.

## 7. Screens

1. Home: join by code, log in, open the editor.
2. Register and log in.
3. Create room: choose or upload a set, set player and card limits.
4. Lobby: room code, link, player list, start.
5. Game: shared timeline, own hand, whose turn it is, card counts, reveal of the last move.
6. Result: winners, play again.
7. Card editor.
8. My sets (set owners).
9. Administration: users and sets.

Every screen works on phones and computers. On a phone the timeline scrolls, and cards are placed by
tapping a card and then a slot, with no dragging required. The visual design will be reworked later, so
game logic stays separate from the look.

## 8. Milestones

Each one ends with something that can be tried.

| # | Milestone | Done when |
|---|---|---|
| 1 | Project skeleton: Go server, React app, Docker image, tests in CI | The container serves a page |
| 2 | Game rules and date comparison | Unit tests cover mixed precision, BC, wrong placement, shared win, empty deck |
| 3 | ZIP format, validation, editor | A set can be made, downloaded and reopened; bad ZIPs are rejected |
| 4 | Rooms and play, using an uploaded ZIP | Several devices finish a game, including a reconnect |
| 5 | Accounts and roles | Registration works, and creating a room requires login |
| 6 | Saved and public sets, administration | A set owner publishes a set and another user plays it |
| 7 | English and Russian, phone layout, polish | All screens work in both languages on a phone |
| 8 | Release: HTTPS setup, limits, README, license, sample set | Someone else can host it by following the README |

Between milestones 4 and 5, room creation is open to anyone, so the server should not be public before
milestone 5.

## 9. Not in the first version

Timers, challenges, a separate TV table screen, CSV import, email and password recovery, game history and
statistics.
