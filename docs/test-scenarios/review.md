# Publishing and approval

| ID | Actors | Steps | Expected |
|---|---|---|---|
| R1 | alice | Publish a private set | "waiting for review"; others do not see it |
| R2 | admin, alice | Reject it with a reason | Alice sees "not approved" and the reason; the set stays private and can be sent again |
| R3 | alice, admin | Fix, publish again; admin views the cards of a two-language set in both languages and approves | Public; bob and guest can play it |
| R4 | alice, guest | Edit the public set without publishing | "has unpublished changes"; others still get the old version |
| R5 | alice, admin | Publish the change | Admin sees "new version of a public set"; the old one plays until approval |
| R6 | alice, admin | While admin has the review list open, alice edits, saves and publishes again; admin approves the version still shown (the list refreshes every 15 seconds) | The old version is not approved: nothing becomes public, and the list shows the newer one |
| R7 | admin, alice | Admin deletes a public set while a room is playing it | The game goes on, with its pictures; the set is gone from the lists |
| R8 **(proposed)** | alice, admin | Alice publishes a two-language set. Under "Review", admin presses "Check with an AI chat", copies the prompt and sends it to an AI chat | The prompt has the title, the description and every card with its date in both languages, and a note says that pictures are not in it. The AI answers in the interface language of admin with a verdict, a list of problems and, to reject, a reason in the main language of the set |
