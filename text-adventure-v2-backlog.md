<!-- backlog-format: 4 -->
# text-adventure-v2 backlog

Open work for text-adventure-v2. Closed work is in [text-adventure-v2-archive.md](text-adventure-v2-archive.md). Facts git can't show are in [text-adventure-v2-notes.md](text-adventure-v2-notes.md). The rules for this file are at the [bottom](#how-this-file-works).

## Links

- Repo: https://github.com/kphutt/text-adventure-v2
- Board: this file
- Ask for work: [open an issue](https://github.com/kphutt/text-adventure-v2/issues/new/choose)

## Overview

**Goal:** a terminal text adventure in Go whose dungeons are built fresh each run and can always be won.

**Background:** `DESIGN.md` holds the requirements for the dungeon generator. `ROADMAP.md` holds the plan and ideas, and `docs/design/combat/` holds the combat plan, split into phases and rocks (a rock is an independent expansion after phase 5).

Next ID: TAV-34

## Needs the maintainer

- TAV-14: run `go run ./cmd/combat-proto`, play for five minutes, then write "kept playing" or "wanted to stop" in a new decision file under `docs/decisions/`.

## In progress

| # | Item | Who | Description | Next step | Done when |
|---|---|---|---|---|---|
| | Nothing in progress | | | | |

## Blocked

| # | Item | Who | Description | Next step | Done when | Since |
|---|---|---|---|---|---|---|
| TAV-6 | Dark rooms and a torch | agent | Some rooms are dark, and `use torch` lights them, so items have a use beyond the door. This is the roadmap's item-use feature, written and waiting in review as PR #14. | Waiting on: review and merge of PR #14 | `go test ./game ./generator` passes on `main` with `game/use_test.go` present | 2026-12-22 |
| TAV-7 | Characters who give clues | agent | Rooms can hold a character you `talk` to for a clue. This is the roadmap's static-NPC feature, written and waiting in review as PR #15. | Waiting on: review and merge of PR #15 | `go test ./game ./generator` passes on `main` with `game/talk_test.go` present | 2026-12-22 |
| TAV-8 | Check formatting, vet and tests before every push | agent | Every push runs `gofmt`, `go vet` and `go test`, locally and on GitHub. It is written and waiting in review as PR #13. | Waiting on: review and merge of PR #13 | `pre-commit run --all-files` passes at the commit and push stages on `main` | 2026-12-22 |
| TAV-9 | Put the PR format and backlog step in the contributor docs | agent | Write the `Closes:` line and the backlog step into `AGENTS.md`, a new `CONTRIBUTING.md` and a PR template, as the backlog standard asks. PRs #13 and #14 both edit `AGENTS.md`, so this waits for them. | Waiting on: merge of PRs #13 and #14 | `AGENTS.md`, `CONTRIBUTING.md` and `.github/pull_request_template.md` each show the `Closes:` format | 2026-12-22 |
| TAV-10 | Run the backlog check in the local gate | agent | Add `scripts/check_backlog.py` to the pre-commit config so a broken backlog fails before a push. `.pre-commit-config.yaml` is also edited by PR #13. | Waiting on: merge of PR #13 | `pre-commit run --all-files` runs the backlog check and passes | 2026-12-22 |
| TAV-11 | Move status out of ROADMAP.md | agent | `ROADMAP.md` marks items done, which is status, and this file now holds status. PRs #14 and #15 both edit `ROADMAP.md`, so trim it after they merge. | Waiting on: merge of PRs #14 and #15 | `ROADMAP.md` holds the plan and reasons only, with no done marks, and links to this file for what is next | 2026-12-22 |

## Ready to build

| # | Item | Who | Description | Next step | Done when |
|---|---|---|---|---|---|
| TAV-12 | Numbered dungeons and play again | agent | `go run . --seed 1234` builds the same dungeon every time, the win screen shows the number and the turn count, and `r` starts a new one. Today the generator draws from the global random source and loops over Go maps, so a seed alone would not give the same world. | Start once PRs #14 and #15 have merged, since all three edit `generator/generator.go` and `main.go`; fix the map loops in `generator/builder.go` and `generator/puzzler.go` first | `go test ./generator -run TestSameSeedSameWorld` passes; it does not exist today |
| TAV-13 | Test that a dungeon builds in under one second | agent | The design says building a dungeon takes under one second (NF-2.1) and no test checks it. The test builds many dungeons and fails on any that take a second or more. | Add the test beside the other tests in `generator/` | `go test ./generator -run TestDungeonBuildUnderOneSecond` passes; it does not exist today |
| TAV-14 | Play the combat prototype and record whether it is fun | maintainer | The combat plan stops after phase 2 until someone plays the rectangle prototype and says whether it is fun. Nobody has recorded an answer. | Ask: run `go run ./cmd/combat-proto`, play for five minutes, then write "kept playing" or "wanted to stop" in a new decision file under `docs/decisions/` | `ls docs/decisions` lists a file whose name contains `combat-playtest` |

## Needs definition

| # | Item | Who | Description | Next step | Done when |
|---|---|---|---|---|---|
| TAV-15 | Save and load | agent | Add `save` and `load` commands so a dungeon can be left and resumed. The roadmap rates it medium to high effort and says it enables longer dungeons. | Missing: what a save file holds and where it lives | Typing `save`, quitting, then `load` returns to the same room with the same items |
| TAV-16 | Branching dialogue | agent | Let the player choose replies when talking to a character, building on the clue-giving characters. The roadmap rates it large to extra large. | Start once TAV-7 has merged; write the requirements first | A character offers at least two replies and the story changes with the choice |
| TAV-17 | Command pattern for game verbs | agent | Replace the large `switch` in the game engine with one command object per verb, so new verbs like `use`, `talk` and `attack` are cleaner to add. | Write the design for the refactor in `game/` once TAV-6 and TAV-7 have merged, since both add verbs | `go test ./...` passes with no `switch` over verb names in `game/game.go` |
| TAV-18 | Decorator pattern for temporary effects | agent | Add a way to attach temporary properties to game objects, such as darkness on a room or a glow on a sword. | Missing: whether the dark-room flag from TAV-6 already covers the need | A temporary effect can be added and removed on a room or item with a test showing both |
| TAV-19 | State pattern for game flow | agent | Manage the whole game flow (menu, playing, game over) as explicit states, so the game grows past a single mode. The combat plan's mode switch needs the same thing. | Missing: whether this and TAV-24 are one change or two | The game starts at a menu and returns to it after a win, shown by a test |
| TAV-20 | Cheat code | agent | A hidden command such as `xyzzy` grants a special power, like every item or a revealed map. The roadmap rates it extra small. | Pick the power and write a short design note in `docs/design/` | Typing the code in a test game grants the power |
| TAV-21 | Magic, joke and puzzle items | agent | Add silly or surprising items that do something when used, such as a bouncy ball. The roadmap rates it extra small and builds on the `use` command from TAV-6. | Start once TAV-6 has merged | `use <item>` prints the item's own message for each new item, shown by a test |
| TAV-22 | Secret rooms and passages | agent | A `search` command can reveal hidden doors, rewarding careful exploration. The roadmap rates it low effort. | Missing: how the generator hides a door and still keeps the dungeon winnable | `go test ./generator` shows every generated dungeon still wins with hidden doors present |
| TAV-23 | Inspectable scenery and clues | agent | `inspect <object>` gives a longer description or a clue for things in a room. The roadmap rates it medium effort. | Missing: where scenery text comes from, since descriptions are drawn from a fixed pool | `inspect` on a scenery object prints its description, shown by a test |
| TAV-24 | Combat phase 3: the mode switch | agent | Walking into an enemy room switches to full-screen combat and back, with HP carried over. This is phase 3 of the combat plan in `docs/design/combat/backlog.md`. | Start once TAV-14 records that the prototype is fun | The Done when of phase 3 in `docs/design/combat/backlog.md` holds, and `go test ./...` passes |
| TAV-25 | Combat phase 4: game feel | agent | Pixel art, hit-stop, screen shake, knockback, particles and a real enemy pattern. This is phase 4 of the combat plan. | Start once TAV-24 has merged | The Done when of phase 4 in `docs/design/combat/backlog.md` holds |
| TAV-26 | Combat phase 5: the economy | agent | HP that matters, potions, combat items, loot, enemy placement in the generator and a score that counts fights. This is phase 5 of the combat plan. | Start once TAV-25 has merged | The Done when of phase 5 in `docs/design/combat/backlog.md` holds and `go test ./...` passes |
| TAV-27 | Enemy variety | agent | Add two or three more enemy types with their own patterns, one by one. This is a rock in the combat plan. | Start once TAV-26 has merged | Each new enemy type has a test showing its pattern |
| TAV-28 | Sound and music | agent | A music track and sound effects that start with the mode switch. This is a rock in the combat plan. | Missing: which audio library to use, and the one the plan names is a new dependency | A combat start plays a sound, shown by a test or a recorded run |
| TAV-29 | Boss fights | agent | A final boss guards the treasure room, with phases and a long arena. This is a rock in the combat plan. | Start once TAV-26 has merged | The Done when of the boss rock in `docs/design/combat/backlog.md` holds |
| TAV-30 | Advanced combat moves | agent | Dash, directional attacks, pogo bounce and an optional style score. This is a rock in the combat plan. | Start once TAV-24 has merged | Each move has an engine test in `combat/engine/` |
| TAV-31 | Dungeon themes | agent | Let the generator build different kinds of worlds, such as crypt, cavern and forest, with matching descriptions, items and combat arenas. It joins the roadmap's themes item and a rock in the combat plan. | Missing: the first theme and how a theme is chosen | `go test ./generator` builds a dungeon per theme and each wins |
| TAV-32 | Transition cinematics | agent | A full cut between dungeon and arena, with a warning line, a wipe and a fade-in. This is a rock in the combat plan. | Start once TAV-24 has merged | The Done when of the cinematics rock in `docs/design/combat/backlog.md` holds |
| TAV-33 | The last stand | agent | At 0 HP time slows and the player gets one final attack that can save them with 1 HP. This is a rock in the combat plan. | Start once TAV-24 has merged | An engine test shows a killing last attack leaves the player at 1 HP |

## How this file works

<!-- backlog-rules v2. -->

Rules block from kphutt/skills backlogs at 3549283589fafd80eeb57982b88063b22b816266.

- One writer. Only the maintainer's backlog-sync PRs (titled `chore(backlog):`) edit this file, the archive and the notes. The backlog step runs from `main` after merges, as its own small PR, one at a time. Feature PRs, contributor PRs included, never edit these three files.
- Closing. A PR names the item it finishes with a `Closes: <PREFIX>-12` line in its body, or `Closes: none, <reason>`. After merge, the backlog step moves the row to the archive with the PR, the commit and, once a release contains it, the version. If a PR closes a row and also edits the board, its archive row cites "the commit that adds this row", and the next sync replaces that with the full hash. If the PR that opened a row never merged, the archive row cites the PR that replaced it, and that sync PR says `Closes: none, <reason>`.
- IDs. Every item has a permanent ID that is never reused. The `<PREFIX>-` prefix keeps GitHub from reading it as an issue or PR number. Only the backlog step assigns IDs, from the `Next ID` line near the top of this file, and raises it in the same commit.
- Order. A row's position is its order. The next item is the top row of In progress, or else the top row of Ready to build. A Features table ranks Ready to build (see Features). The top In progress row names its PR in Description or Next step, and its Next step says when with `Waiting on:`, once, when, if, until or after; the top Ready to build row names a PR, path or link to start from.
- Sections are status. In progress: one of our own open PRs, draft allowed, carries the item's `Closes:` line. Blocked: waiting on something named in Next step, since the date in Since. A row that reads "blocked, then only if X" is a decision, not a wait: it goes in Needs definition with Who set to the person who decides. Ready to build: defined, with a Done when. Needs definition: not yet ready to build. On hold: parked by the maintainer (see On hold).
- Decision rows. A design question is a Needs definition row with Who `maintainer`. Its Next step starts `Missing: ` and names the choice still to make. Its Done when is "a merged change to <doc> § <section>", naming the doc and the section that will hold the answer.
- Features. An optional `## Features` section holds one table that says which open rows serve which feature: a short name, the outcome in one sentence that says who notices it, a runnable Done when, and the row IDs in the Rows cell, the only place that link is written. Every open row, Needs definition, On hold and Research included, is listed under exactly one feature. A Rows cell lists only open rows, never archived ones. The maintainer sets their order; agents manage the features and rows.
- Features for review. A sync PR that adds, changes, reorders or finishes a feature, or moves a row out of On hold, starts its body with a short list of each, saying what changed and why. An agent marks a feature done once its Done when is met and every one of its rows is closed or moved, and links the proof in that list, so the PR does not wait for an answer. The maintainer reopens a feature by saying so. A PR that changes only rows needs no list.
- Feature order. The top feature comes first, and Ready to build rows follow it, except where a Blocks or Blocked by link says otherwise.
- Finishing a feature. Once a PR or a check shows its Done when held, the same PR adds one line under `## Features done` in the notes file (the date, the feature name, the IDs of the rows it shipped (from the archive), and the PR or check that showed the Done when held) and removes the feature's row from the table.
- Needs the maintainer. An optional `## Needs the maintainer` section, after `Next ID` and above In progress, lists in one place every open row whose Who is `maintainer`. Each line is `- <ID>: <the one thing the maintainer must do>`, a copy of the first sentence of the row's ask (see Who), or the one line `- none`. It is an index, not a status: nothing moves, and the row's Who and its own section stay the source of truth. Every listed row exists, is open and has Who `maintainer`, and every open row with Who `maintainer` is listed. Who is `maintainer` here only when the maintainer must act now: a reserved action (a publish, an install, new access, a secret value, a public post), or a decision that blocks ready work and that data cannot settle. A row the maintainer parked in On hold also has Who `maintainer`, since only they can move it out, and its index line says what they must decide (for example "say go or keep holding"). A row parked under a recorded Deferred line with a reopen trigger has Who `agent`, even in On hold, and the agent re-checks the trigger. When the trigger fires, the agent sets Who to `maintainer`, says in the Next step that the trigger fired, and lists the row in the index, so the maintainer decides whether to move it out. A choice that no data ranks becomes a Dial or Deferred line with Who `agent`, never an ask, unless deferring it would block ready work (then it is a decision row with Who `maintainer`), and a wording approval is settled by review, so Who is `agent`.
- On hold. An optional `## On hold` section, after Needs definition, parks work until the maintainer says go. It is not Blocked: nobody else is being waited on. Columns are the Blocked ones, Who is `maintainer` unless the row is parked under a recorded Deferred line with a reopen trigger, which sets Who to `agent` and names the line as `Deferred line of <date>` in its Next step, and Since is the date it was parked. Next step starts `Ready: ` and the first concrete step (Done when is then a runnable check. `Open:` marks a Done when that is still a question, so a `Ready:` row never starts it) or `Needs definition: ` and what is missing. Agents never pick an On hold row. Only the maintainer moves one out, in a `chore(backlog):` PR listed under Features for review, or stated in the PR body for a row in no feature, in a backlog with no Features table. A row in In progress or Ready to build never says `Blocked by` an On hold row. A feature whose open rows are all On hold stays in the Features table, last.
- Decide before measuring (optional). When work runs experiments, a migration or a measured comparison, its plan merges as its own PR before the first run. The check: the plan PR's merge time comes before the first run's start time. Delete this line if the project runs no such work.
- Work with no PR, such as a settings change, stays in Ready to build until the backlog step archives it. A settings row closes only after the setting is read back.
- Who. Whoever must act now. `agent`: any agent may pick it up. `maintainer`: the maintainer must act now, for a reserved action (such as a secret value or an account setting) or a decision that blocks ready work and that data cannot settle. A row set to `maintainer` only for a policy decision goes back to `agent` once that decision is written down, for example in AGENTS.md. A row with Who `maintainer` is its gate's one home: outside On hold, its Next step starts `Ask: ` and the one thing the maintainer must decide or do (a decision, an approval, a login, or a reserved action such as a publish, new access or a secret value), and a decision row's `Missing: ` counts as its ask. Any other row that waits on the maintainer names that row's ID and does not restate the ask.
- Row bar. A Description is at most two sentences: what the item is and why it matters. Detail goes in the linked issue or decision record, or in the notes file when the row has neither. A Next step names the condition to check, not a snapshot of today: "update the branch if it conflicts with main", not "it is behind main".
- Public. This file is public. It never holds an unfixed security issue, a private link, personal data or a local path. People appear only by @handle.
- Seeding. A backlog PR from `main` may add or re-plan many rows at once. It follows every other rule here.
- Asking for work. Open a GitHub issue. Accepted issues become rows that cite the issue number. The board holds planned work: ours, plus accepted issues.
- Outside pull requests. An outside PR never edits a row while it is open. At merge, the maintainer's squash message adds `Closes: <PREFIX>-12`, and the next backlog step archives the row with the PR and credits the @handle. Before starting a row, check for an open PR that links its issue, and review that PR instead. Open PRs are reviewed before the board's next item.
