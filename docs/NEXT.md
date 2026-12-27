# Next changes and improvements

What to do after the first version (pull request #3). The design itself stays in [PLAN.md](PLAN.md).

**Everything here is (proposed)**, unless marked as approved. Approve items one by one; each approved item becomes its own pull request with tests,
and PLAN.md is updated with it. Size is relative: S is a small change, M touches several parts, L needs its own design
first.

## Stage 1: before the game is public

Problems found in the first version, and things that could not be tested without a real server.

| # | Change | Why | Done when | Size |
|---|---|---|---|---|
| 1.1 | Choose a username at the first social login | The name from Google, Yandex, Microsoft or Facebook, often a real name, becomes the username, and it is shown on public sets | A new social user picks a name before the account is created | S |
| 1.2 | Show the full text of long cards | Text can have 300 characters, but a card shows 7 lines, or 4 with a picture. The rest cannot be read | Any card, and its picture, can be opened large without making a move | S |
| 1.3 | Let a room survive without its creator | Only the creator can start, skip or remove. If they leave, a game can be stuck until the room closes | The creator can hand over control, and it passes on by itself after a long absence | M |
| 1.4 | Change your own password | Only the administrator can reset it now | A user changes it with the old password, and other sessions end | S |
| 1.5 | Delete your own account | Accounts can only be blocked | A user deletes the account and its private sets. To decide: what happens to public sets | M |
| 1.6 | Limit saved sets per account | One account can use up the upload space of the whole server | A limit in `.env`, shown on My sets | S |
| 1.7 | Reserve upload space exactly | Up to four uploads at once rely on the same free space, so the cap can be exceeded | Parallel uploads cannot pass the cap | S |
| 1.8 | Moderate public rooms | Strangers meet there, but names are not checked and a removed player can come straight back | The administrator can close a room, and a removed player cannot rejoin it | M |
| 1.9 | Trial run of a release | Social logins, image publishing and the 1 GB memory target are untested | A tagged release runs from published images, each login works, memory is measured during play | M |

For 1.9 the owner has to provide a server with a public address, and an app registered with each login provider. The published image
must also be set to public on GitHub, and the name checked in trademark databases (see PLAN.md).

## Stage 2: better play

| # | Change | Why | Size |
|---|---|---|---|
| 2.1 | A note on each card, shown after it is played | Players learn why the date is what it is. Changes the ZIP format, so old sets must keep working | M |
| 2.2 | Sample sets with pictures, and more topics | The two samples are text only | M |
| 2.3 | Search and filter public sets by language and topic | The list is not usable once there are many sets | S |
| 2.4 | "Play now": join any waiting public room, or open one | Quicker for people who want to play with strangers | S |
| 2.5 | Sound or vibration on your turn, which can be switched off | Without timers, people look away and miss their turn | S |
| 2.6 | Practice alone | Useful for trying a set, and when no one is online | M |
| 2.7 | Visual redesign | Already expected in PLAN.md. Best done after people have played | L |

## Stage 3: easier set making

| # | Change | Why | Size |
|---|---|---|---|
| 3.1 | Import cards from JSON, with prompts to copy into an AI chat that make or translate a set. **Approved**, replaces CSV import | Typing many cards one by one is slow | M |
| 3.2 | Try the editor draft in a room directly | Now it must be downloaded or saved first | S |
| 3.3 | Reorder, sort by date and find duplicate cards | Long sets are hard to check | S |
| 3.4 | Report a mistake in a public set | Wrong dates spoil the game, and only the owner can fix them | M |

## Stage 4: running the server

| # | Change | Why | Size |
|---|---|---|---|
| 4.1 | Scheduled backups, with a copy kept elsewhere | Backups are manual | M |
| 4.2 | Warn players before a restart | A restart ends all games | S |
| 4.3 | Keep games through a restart | Makes updates harmless. Replaces 4.2 if done | L |
| 4.4 | Automatic dependency update requests, and lint and unit tests for the frontend | The frontend has only a type check and end-to-end tests | S |

## Later, needs decisions first

- **Monetization.** Decide what is paid for, and how to reach users without email (PLAN.md section 8).
- **Linking logins.** Use one account with several social logins and a password.
- **Game history and statistics.** Needs a decision on what is stored about players who have no account.

## Suggested order

1. Merge the first version.
2. 1.1, 1.2 and 1.4: small, and noticed by the first users.
3. 1.3, 1.6, 1.7 and 1.8: needed once strangers can join.
4. 1.9, then 1.5, and open the game to the public.
5. Choose from stages 2 to 4 by what players ask for.
