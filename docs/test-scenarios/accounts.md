# Accounts and access rights

| ID | Actor | Steps | Expected |
|---|---|---|---|
| A1 | guest | Register, log out, log in | "My sets" opens after registering and after logging in; logout returns to the home page |
| A2 | guest | Register with a 2-letter name, a space inside the name, a 7-character password, a taken name in other case | A clear message for each, no account created |
| A3 | guest | Log in with a wrong password, then an unknown name | The same "The username or password is wrong." |
| A4 | alice | Under "Change password" on "My sets": two different new ones, a wrong current one, then correctly | Each error is explained; after success alice stays logged in here and other browsers are logged out |
| A5 | guest, alice | Open `/admin` and call `GET /api/admin/users` | The home page instead of administration; the API answers 401 to the guest and 403 to alice |
| A6 | bob | Using the ID of alice's private set, request its download, change, publishing and deletion, and a room with it | All answer 404, the set is unchanged |
| A7 | guest | Make a set in the editor, then log in from the editor to save it | The editor offers "Log in to save it on the server" instead of saving; the draft is still there after the login |
| A8 **(proposed)** | alice | Under "My sets", press "Delete my account…", first cancelling the confirmation, then accepting; reload; press "Cancel the request" | Cancel changes nothing. After accepting, the date of the request and that the administrator has to approve it are shown, also after the reload, and the account works as before. Cancelling the request brings the button back |
| A9 | guest, alice, admin, phone | On a wide screen follow each link in the sidebar, close and reopen it with the menu button. On a phone open the menu and close it by a link, its close button, Escape and a tap beside it. Change the interface language; log out | The sidebar is on the right, open by default on a wide screen, the menu is closed on a phone and slides in from the right over the whole height. At its top are the username with "Log out" (a guest sees "Log in"), below "Card editor", for users also "My sets", for admin also "Administration". The header has the logo, the language choice and the menu button. On a big screen the menu button is right next to the sidebar on every page, also on the home page. Nothing scrolls sideways, also with a 30-letter username |
