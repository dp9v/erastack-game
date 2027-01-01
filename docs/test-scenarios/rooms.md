# Rooms and playing

| ID | Actors | Steps | Expected |
|---|---|---|---|
| G1 | guest | Create a room with an uploaded ZIP | Code and link shown, with the closing time 3 hours ahead |
| G2 | alice, guest | Create rooms from a private set and from a public one | Both work; others are not offered alice's private set |
| G3 | guest | Choose more players and cards than the set holds | Explained with the numbers, and "Create room" is disabled |
| G4 | guest, guest | Create a public room and a private one | Only the public one is on the home page |
| G5 | 2 guests | Join with a name of only spaces and with a taken name in other case; type 21 characters | A clear message for the first two; the field takes no more than 20 |
| G6 | 3 guests | Open the link of a full room, and of a started game | The full lobby says "All seats are taken. You can stay and watch."; the game says "You are watching this game." |
| G7 | 2 guests | Look at "Start the game" before and after the other player is ready | Disabled until all others are ready |
| G8 | host, player, viewer | Play to the end with right and wrong moves | Turns and hands are correct; a wrong card is replaced while the deck lasts; everyone sees the winner |
| G9 | host, player | Play again | Back to the lobby, ready flags cleared |
| G10 | player | Close the page during a turn and reopen | Same hand, same seat |
| G11 | host | Pause, resume, skip a disconnected player whose turn it is, remove a player, first cancelling | Works; others see it at once. Cancel keeps the player |
| G12 | host, player | Hand control over, first cancelling | Only the new host has the controls, also after reload |
| G13 | host, player | Host disconnects for 3 minutes, then returns | Control passes to the other player after 2 minutes, at most half a minute late, and stays there |
| G14 | 2 guests | Pick different card languages | Same cards, each in the chosen language |
| G15 | player | Open a card large, in the hand and on the timeline | No date for a card in the hand; no move is made |
| G16 | phone, phone | Play a full game | Everything reachable by tapping; only the timeline scrolls sideways, not the page |
| G17 | player | Watch network messages during a game | No date of an unrevealed card is sent to the browser |
| G18 | admin, host, player | Under Rooms, admin presses "Close" on a private room while the host, a player or a viewer has it open, and accepts. Then everyone closes the room and admin presses "Close" again, first cancelling | While anyone is connected: "Someone is connected to this room, so it cannot be closed." and the game goes on. Once empty: cancel keeps the room, accept removes it, and its link says "This room is closed" |
| G19 **(proposed)** | host, player | In the lobby the host removes the player, who enters another name and presses "Join the game". Then the player leaves a second room with "Leave" and joins it again | "The host removed you from this room." and the player stays out, but can watch. After leaving by themselves they can join again |
| G20 **(proposed)** | admin, host, viewer | Under Rooms, admin presses "Close" on a public room that people have open, and accepts | The room is removed at once, and everyone in it sees "This room is closed" |
