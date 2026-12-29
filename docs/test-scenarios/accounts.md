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
