# Fun check: data instead of a playtest

`go run ./cmd/fun-check` plays the combat prototype with a scripted player, prints each measure with its target, and exits 1 if any measure misses. The engine has no randomness, so the same code always gives the same numbers.

The prototype misses today: the enemy stands still, and a fight lasts about 4 seconds.

## Measured now

| Measure | How | Target | Where the target comes from |
|---|---|---|---|
| Press to response | Press move, jump or attack while the player stands free. Count ticks (33 ms each) until the player changes, and keep the slowest | 100 ms or less | [Nielsen](https://www.nngroup.com/articles/response-times-3-important-limits/), citing Miller 1968 and Card 1991 |
| Fight length | Median length of 110 fights: 55 start positions, each with a 200 ms and a 300 ms reaction (our choice) | 30 to 90 s | [`principles.md`](principles.md) 1 and [`brainstorm.md`](brainstorm.md) |

A fight that isn't won stops after three minutes and counts at that length. The report shows how many fights were won, and in how many the player fell out of the arena.

## The scripted player

It jumps toward the enemy, waits until it is in range, and swings when the enemy isn't blinking from a hit. If it gets no closer for 1.5 seconds, it walks the other way for half a second and tries again.

It differs from a person in these ways:

- It knows exact positions and the exact reach of a swing.
- Its reaction is always the same length, it never presses a wrong key, and it knows its own position with no delay.
- It holds jump the whole time and jumps again on the tick after it lands.
- It never explores, hesitates, retreats from danger or changes plan.

So its fights are probably shorter than a person's. It ignores enemy attacks, so it needs a new version once the enemy has one.

## Planned next

The other measures need an enemy that attacks. They and their targets are listed once, in the project's notes file. Passing the two measures above is not enough: an enemy that stands still with 40 HP passes both.

## Two rules

- A target changes only through a dated line in the project's notes file.
- A changed scripted player gets a new `PlayerVersion`. If a number moves and the version didn't, the game changed.

## What this can't tell us

The numbers can show that a fight is broken, empty or one-sided, but not that it is fun. They leave out keyboard and terminal drawing time. Notes from a person playing are welcome and block nothing.
