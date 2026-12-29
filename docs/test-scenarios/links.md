# Links and simple checks

| ID | Actor | Steps | Expected |
|---|---|---|---|
| L1 | guest, alice, admin | Follow every link and menu item | No dead link, error page or console error |
| L2 | guest, alice | Open `/`, `/create`, `/editor`, `/login`, `/sets`, `/admin` directly and reload each | The page renders. A guest is sent from `/sets` to `/login` and from `/admin` to `/`; alice is sent from `/login` to `/sets` |
| L3 | guest | Open a made-up address and a made-up room code | "There is no such page" / "This room is closed", both with "Back to the home page" |
| L4 | guest | Copy the link in a room's lobby and open it in another browser | The same room opens |
| L5 | alice | Use browser back and forward through create, room, editor | No broken state, the editor draft is kept |
| L6 | guest | Check the footer | "Erastack" and the same `version` as `GET /api/version`; the developer link opens in a new tab |
| L7 | guest | Switch the interface to Russian and visit every page | No untranslated or cut-off text; the choice survives a reload |
| L8 | guest | Request `/api/health` and `/api/config` | Both answer 200 |
| L9 (proposed) | guest | Request `/api/version` | 200 without logging in, with `version`, `release`, `commit` and `builtAt` as described in [README.md](README.md#which-build-is-tested). On a published image `commit` is a full commit ID and `builtAt` a time. A release has `release` equal to `version`; a snapshot has the earlier release, or none before the first one |
