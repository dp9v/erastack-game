# Administration

| ID | Actors | Steps | Expected |
|---|---|---|---|
| M1 | admin | In the menu open "Administration" and follow its links: review, sets, users, deletion requests and rooms; reload one of them | They include the sets waiting for review, sets, users and rooms that the run created |
| M2 | admin, alice | Extend alice's room | The closing time moves 3 hours, also on alice's open page |
| M3 | admin, bob | Reset bob's password | Shown once, after a confirmation; the old one fails, the new one works and bob is logged out elsewhere |
| M4 | admin, bob | Block bob while logged in, then unblock | Bob is logged out; logging in says "This account is blocked." until unblocked |
| M5 | admin | Look for a way to block yourself, and request it with `POST /api/admin/users/{own id}/block` and `{"blocked": true}` | No button on your own account; the API answers 403 |
| M6 | admin | Delete a `qa-` set, first cancelling | Cancel keeps it; accept removes it |
| M7 | admin, bob | Bob, logged in, has a private and a public set. Under Users, admin presses "Delete" on bob, first cancelling | Cancel keeps the account. After accepting, bob is logged out and sees "The username or password is wrong." on logging in; both sets are gone from every list; the username can be registered again, with no sets |
| M8 | admin | Look for "Delete" on your own account, and call `DELETE /api/admin/users/{own id}` | No button; the API answers 403 and the account stays |
| M9 | guest, alice, admin | Call `DELETE` for a user and for a room as guest and as alice; then as admin for a made-up ID and room code | 401 and 403, nothing is removed; 404 for admin |
| M10 **(proposed)** | admin, bob | Bob has a private set and two public sets, one with unpublished changes, and asks to delete the account. Under "Deletion requests", admin ticks the set with changes and presses "Delete the account", first cancelling | Cancel keeps the account. After accepting, bob is logged out and cannot log in; the ticked set is public, owned by admin, without the unpublished changes; the other two sets are gone |
| M11 **(proposed)** | admin, bob | While admin has the request open, bob cancels it; admin approves (the list refreshes every 15 seconds) | "The request or its sets have changed. Look at the list again." Nothing is deleted |
