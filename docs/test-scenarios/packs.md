# Card sets

| ID | Actor | Steps | Expected |
|---|---|---|---|
| P1 | alice | Make a set with 6 cards, BC and AD years, month and day, one picture; save | "My sets" lists it as private with the date it will be deleted |
| P2 | alice | Edit it: title, description, card text, date; add and delete a card; change and remove a picture; save | All changes are there when it is opened with "Edit" again |
| P3 | alice | Try to save with, in turn: an empty title, empty event text, day 40, year 0. Remove the month of a card that has a day | Nothing is saved. Each attempt names one problem, with the card number if a card has it; a bad date is also marked under the card at once. Without a month the day is cleared and cannot be typed |
| P4 | alice | Add Russian, translate the title and all cards but one, save; then translate that card | Refused, naming the card and the language, then saved |
| P5 | alice | Remove a language, first cancelling the confirmation | Cancel keeps the texts; accept removes them |
| P6 | guest | Download the set as a ZIP, start a new one, open the ZIP | Same cards, dates, languages and pictures |
| P7 | guest | Import JSON: not JSON, one bad card among good ones, then add and replace | The preview explains the problems; only good cards are imported |
| P8 | guest | Make the AI prompts (new cards, own list, translation) and copy them | Each prompt contains the topic, the list or the texts to translate |
| P9 | guest | Open a broken ZIP, and a file that is no image as a picture | A clear message, the draft is unchanged |
| P10 | alice | Start a new set while the draft has a title or an event text | Confirmation before the draft is replaced |
| P11 | alice | Delete the set on "My sets", first cancelling | Cancel keeps it; accept removes it for good |
| P12 **(proposed)** | alice | With the default limit, save sets until there are 5 private ones, then one more. Send one to review and try again; after admin approves it, try again | "My sets" shows "Private sets: 5 of 5". The sixth is refused with a message about the limit, also while one waits for review, and the draft is kept. After approval it shows 4 of 5 and saving works. Editing an existing set works at the limit |
| P13 **(proposed)** | alice | Open a ZIP in the editor and save it at once, then press "Edit" on "My sets" | The set opens in the editor without a question about replacing the draft |
