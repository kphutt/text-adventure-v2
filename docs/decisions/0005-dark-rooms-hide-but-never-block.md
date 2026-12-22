# Dark rooms hide things but never block the way

## Status
Accepted

## Context
A dark room needs a torch to be useful, and every dungeon must stay winnable. A dark room that stopped movement would add a second kind of lock, and one that could swallow a dropped torch could end a game with no way to win.

## Decision
A dark room hides its description and items, but the exits still work. Using the torch lights the room for good, and the player keeps the torch. Nothing can be dropped in the dark. The generator always puts the key in the dark room, and puts the torch in a lit room that can be reached without the key.

## Consequences
The only new rule for the generator is where the torch goes, and the validator checks it. Every dungeon now has two steps before the door: find the torch, then find the key. One torch is enough for any number of dark rooms.
