<!-- backlog-format: 4 -->
# text-adventure-v2 archive

Closed work, newest first. Open work is in [text-adventure-v2-backlog.md](text-adventure-v2-backlog.md). Only the maintainer's backlog-sync PRs (titled `chore(backlog):`) edit this file. The Release column is optional: a repo that does not tag releases leaves it out.

| # | Closed | Item | What wrapped up | Shipped in |
|---|---|---|---|---|
| <a id="tav-1"></a>TAV-1 | 2026-12-22 | Start the backlog | The three backlog files seeded from the roadmap and design docs. | the commit that adds this row |
| <a id="tav-5"></a>TAV-5 | 2026-03-02 | Combat engine and prototype | Phase 2 of the combat plan: the pure engine in `combat/engine/` and a playable rectangle prototype in `cmd/combat-proto/`. | [f7918a3](https://github.com/kphutt/text-adventure-v2/commit/f7918a3f97af1596084428a4c92aefe4e40a1c42) |
| <a id="tav-4"></a>TAV-4 | 2026-03-01 | Pixel canvas | Phase 1 of the combat plan: the `pixelbuf/` package that turns a colour grid into half-block terminal output. | [bad290d](https://github.com/kphutt/text-adventure-v2/commit/bad290db543afc73d24b41c41b4e3ee9702071b6) |
| <a id="tav-3"></a>TAV-3 | 2026-02-21 | Connected-box map with fog of war | The roadmap's new map visuals: rooms drawn as boxes joined by corridors, unvisited rooms left blank. | [51d1ea9](https://github.com/kphutt/text-adventure-v2/commit/51d1ea9eb2f8c37f96e26a0c208b27716b0e4852) |
| <a id="tav-2"></a>TAV-2 | 2026-02-21 | Scrolling message log | The roadmap's message log: the last few messages stay on screen. | [94f249e](https://github.com/kphutt/text-adventure-v2/commit/94f249ecfa630dc0d2d92c16efd9750187b30f84) |
