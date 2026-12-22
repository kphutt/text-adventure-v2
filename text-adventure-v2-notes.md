<!-- backlog-format: 4 -->
# text-adventure-v2 notes

What git can't show: facts, and dated decisions, that are not a how-to (those go in `AGENTS.md` or `CONTRIBUTING.md`). A design decision with long reasoning still gets its own decision record, and its line here links to it. Only the maintainer's backlog-sync PRs (titled `chore(backlog):`) edit this file.

- **One bold fact.** Then the reason, in one or two sentences.
- **A measured number is a dated past run.** Write "took 58 to 71 ms in those runs", with the version, the machine and the run count, never a fixed property of the code.

- **The explorer test is an upper-ish proxy, not a player.** It walks every reachable room depth-first with a complete map and sends only commands a person could type, so a first-time player with fog of war will usually take more turns.
- **Dungeon turns and build time, measured 2026-12-22.** Method: the 500-dungeon playthrough test from PR #14 (head 3ec6d1d), copied into a scratch test that counts every command the explorer sends and times each `NewGame()` call, run with `go test ./game -run TestMeasure -count=5` on one Windows machine with Go 1.25.5, so 2,500 dungeons in all. Every dungeon had 10 rooms. The median dungeon took 37 to 38 commands to win (19 to 20 of them moves), the 90th percentile 48 to 49 and the most 53. Building a dungeon took a median under the timer's resolution (it printed 0s) and 1 to 8 ms at the 99th percentile; the slowest single build in each run was 10, 18, 77, 100 and 129 ms in five runs, so a 100 ms cap per build would fail some runs. The one-second bar in the design held every time.
- **A trial mutation run on PR #14 (2026-12-22, run by another session) found 2 survivors out of 13 mutants on its changed lines.** Both are in `generator/puzzler.go`, at line 31 (`if doorIndex < 2`) and line 44 (`path[1+rand.Intn(doorIndex-1)]`). Reading the code and tests agrees: the only short-path test uses 3 rooms, so no test sits on the boundary, and the winnability tests would still pass with the key in the start room, since the torch lies elsewhere. This run was not repeated here; TAV-34 holds the fix.
- **Map loops make a seed alone insufficient.** `generator/builder.go` and `generator/puzzler.go` loop over Go maps, whose order is random on every run, and draw from the global random source. A seeded generator needs ordered loops and its own random source before two runs can match (TAV-12).

## Decisions

- 2026-12-22. Decision: keep the default at ten rooms and do not add a longer-dungeon row yet. Data: the playthrough measurement above, where a perfect-map explorer needs a median of 37 to 38 commands, which is not short enough to call ten rooms too fast. Cost accepted: a first-time player may still find it quick, and that is untested. Revisit: when someone other than the maintainer plays and says it ends too fast, or when save and load (TAV-15) lands.
- 2026-12-22. Decision: order Ready to build with numbered dungeons (TAV-12) first. Data: it needs no answer from the maintainer, has a test that fails today, and gives the new dark rooms and characters a reason to replay. Cost accepted: it touches `main.go` and the generator, as PRs #14 and #15 do, so it starts only after they merge. Revisit: when #14 and #15 merge.
