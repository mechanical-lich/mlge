---
layout: default
title: VM Play-Testing
nav_order: 18
---

# VM Play-Testing (vmtest)

`github.com/mechanical-lich/mlge/vmtest` (host), `…/vmtest/guest` (game side),
`…/vmtest/guest/minuitarget`, `…/vmtest/proto`, `…/cmd/vmtest`

vmtest runs a real game as an [Ebitengine VM guest](https://ebitengine.org/),
plays a JSON-lines script of mouse and keyboard input against it, and writes
numbered PNG frames, a state JSON per frame and a log. No window opens and the
desktop's own input is never touched. Use it to see a UI change, to check a
flow end to end with asserts, and to compare frames before and after a fix.

The game links only `vmtest/guest`, and only its real half in builds with the
`ebitenginevmguest` tag; release builds get a one-line `Wrap` and nothing
else. The host (`cmd/vmtest`) runs from the game's own module as a Go tool.

macOS is supported (tested on arm64 with a 2x display). Linux should work
with a display server (`xvfb`) but is untested; Windows is not supported yet.
Requires Ebitengine 2.10 (the VM API) on both sides.

## Adopting it in a game

1. The game is on Ebitengine ≥ 2.10.5 and an mlge with `vmtest` (v1.15.0+).
2. Add the host as a tool, so it is built against the game's Ebiten (the VM
   protocol is version-locked; a host built elsewhere fails the handshake):

   ```bash
   go get -tool github.com/mechanical-lich/mlge/cmd/vmtest
   ```

3. Add `vmtest.json` at the repository root (see [Configuration](#configuration)).
4. Wrap the game when running it, with an untagged hook constructor:

   ```go
   // game.go (untagged)
   var vmHook func(*Game) guest.Hook // set by vmhook.go in guest builds

   func (g *Game) Run() error {
       var h guest.Hook
       if vmHook != nil {
           h = vmHook(g)
       }
       return ebiten.RunGame(guest.Wrap(g, h)) // g itself outside guest builds
   }
   ```

5. Write the hook in a tagged file (see [The hook](#the-hook)):

   ```go
   //go:build ebitenginevmguest

   package game

   func init() { vmHook = func(g *Game) guest.Hook { return &hook{g} } }
   ```

6. If the game does not use `state.StateMachine`, the hook keeps its own
   "current screen" pointer; otherwise `StateMachine.Current()` is it.
7. Write one script under `vmtest/scripts/`, add the
   [Make targets](#make-targets), add `vmtest/out/` to `.gitignore`, copy the
   [playtest skill template](vmtest-skill.md), and run `go tool vmtest check`.

A hook for a minui game with a handful of screens is 150–300 lines, mostly
its state summary and target names. `examples/vmguest` is a complete
one-screen example with a 50-line hook.

## Running

```bash
go tool vmtest run [-label L] [-out DIR] [-frame-every N] [-full] [-record] SCRIPT
go tool vmtest targets SCRIPT        # play it, then list every target that resolves at its end
go tool vmtest diff SCRIPT A B       # compare two labelled runs (or: diff DIR_A DIR_B)
go tool vmtest check                 # prove release builds carry no guest code
```

`SCRIPT` is a name under the configured scripts directory or a path to a
`.jsonl` file. `-label` defaults to the short git hash. `-frame-every N`
renders a discarded frame every N ticks of a wait (`1` is real-play pacing).
`-full` writes frames at the display's physical size instead of the logical
size. `-record` also writes every frame the run renders to
`<out>/<script>/<label>/rec/NNNNNN.png`, one per tick (60 fps) unless
`-frame-every` sets a coarser rate, so ffmpeg can make a video of it
(`ffmpeg -framerate 60 -i rec/%06d.png ...`); the script's `record` op pauses
it for setup and sets time-lapse stretches. Every command takes `-repo DIR` (default `.`), the directory holding
`vmtest.json`. Exit status is 0 when every step passed.

### Make targets

The recipe games copy (Landing Party's, verbatim):

```make
SCRIPT ?= new_game
LABEL ?=
VMTEST := go tool vmtest
VMTEST_FLAGS := $(if $(LABEL),-label $(LABEL))

.PHONY: vmtest vmtest-all vmtest-diff vmtest-targets vmtest-check
vmtest:
	$(VMTEST) run $(VMTEST_FLAGS) $(SCRIPT)

vmtest-targets:
	$(VMTEST) targets $(SCRIPT)

vmtest-all:
	@fail=0; for s in vmtest/scripts/*.jsonl; do \
		$(VMTEST) run $(VMTEST_FLAGS) $$s || fail=1; \
	done; exit $$fail

vmtest-diff:
	$(VMTEST) diff $(SCRIPT) $(A) $(B)

vmtest-check:
	@$(VMTEST) check
```

## Configuration

`vmtest.json` at the repository root. Paths are relative to it. Unknown keys
are an error; every key is optional.

```json
{
  "guest": "./cmd/game",
  "link": ["assets", "data"],
  "local_config": "data/config.local.json",
  "empty_dirs": ["saves"],
  "scripts": "vmtest/scripts",
  "out": "vmtest/out",
  "ignore_state_keys": ["id", "stable_id", "created", "timestamp"],
  "screen": null,
  "check_symbols": ["game.(*lpHook)"]
}
```

| Key | Default | Meaning |
|---|---|---|
| `guest` | `"."` | Main package built with `-tags ebitenginevmguest` |
| `link` | none | Files and directories symlinked into the sandbox (copied where symlinks fail). A directory that contains `local_config` is recreated with its other children linked |
| `local_config` | none | Written in the sandbox from the script header's `config` (`{}` without one), so the developer's own local config is never used. A script with `config` needs it |
| `empty_dirs` | none | Created empty in the sandbox (saves, caches) |
| `scripts` | `vmtest/scripts` | Where bare script names are looked up |
| `out` | `vmtest/out` | Where runs are written |
| `ignore_state_keys` | `["id","created","timestamp"]` | State fields `diff` skips; setting it replaces the default |
| `screen` | from the guest | `{"w":…, "h":…}`, the logical screen size. The guest reports `Layout(1, 1)` in `hello`, which is right for fixed-size games; set this for any other, or for a guest without `hello` |
| `check_symbols` | none | Extra symbol substrings `check` requires in the guest binary and forbids in the release binary (the game's own hook) |

The guest runs in `<out>/<script>/<label>/sandbox/` with the binary next to
the linked files, so a game that loads `data/…` relative to its working
directory finds them. The binary is removed when the run ends; the rest of
the sandbox (the guest's saves and local config) is kept.

## Scripts

One JSON object per line; blank lines and `#` lines are skipped. The first
line may be a header:

```jsonl
{"name":"smoke","format":1,"seed":777,"config":{"musicVolume":0},"frame_every":0}
{"op":"wait","ticks":10}
{"op":"click","target":"ui:inc"}
{"op":"wait_until","path":"counter","eq":1,"max_ticks":60}
{"op":"screenshot","name":"clicked"}
```

Header fields: `name` (required in a header; names the output directory),
`format` (default 1), `seed` (informational; scripts type or pass it
themselves), `config` (written to `local_config`), `frame_every`.

Ticks are the only clock. The guest runs as fast as it can, so `wait` is a
tick count, never seconds.

| Op | Fields | Does |
|---|---|---|
| `wait` | `ticks` | Advance that many ticks |
| `wait_until` | `path`, one comparison, `max_ticks` | Advance in 30-tick chunks until the comparison holds; fail after `max_ticks` |
| `key` | `key`, `hold` (default 1), `mods` | Press (mods first), hold, release, 2 ticks |
| `click` | `target` or `at: [x, y]`, `button` | Move, 2 ticks, press, 1 tick, release, 2 ticks |
| `press`, `release`, `move` | as `click` | The parts of a click, for drags (`release` without a place releases where the cursor is) |
| `scroll` | `dx`, `dy` | Wheel |
| `type` | `text` | One rune per tick; click the field first |
| `screenshot` | `name` | Frame plus state file |
| `assert` | `path`, one comparison | Fail unless it holds |
| `save_as` | `name` | Keep the current state under a name |
| `debug` | `cmd` | Run a game debug command (`Hook.Debug`) |
| `relaunch` | | Close the game and start it again in the same sandbox (saves survive) |
| `record` | `on` and/or `every` | Under `-record`: `on: false` pauses the recording, `on: true` resumes it; `every: N` records one frame per N ticks from here (a time-lapse), `every: 0` goes back to the run's rate. Without `-record` it does nothing |
| `expect_exit` | `max_ticks`, optional `key` | Press the key, then require the game to exit with status 0 (by `os.Exit(0)` or `ebiten.Termination`) |

Comparisons: `eq`, `ne`, `gte`, `lte`, `contains` (substring, list element or
map key), `eq_saved` / `ne_saved` (same path in a `save_as` snapshot).

Keys use Ebitengine names (`A`, `Escape`, `Space`, `Enter`, `Backspace`,
`ShiftLeft`, `Digit1`) plus `Shift`, `Ctrl`, `Esc` and bare digits. Paths are
dotted into the state JSON: `campaign.location_id`, `crew.0.name`, `crew.#`
(a length). After every input step the runner renders one discarded frame,
because many games update layout only when drawing.

Game-specific behaviour enters only through `debug` commands and target
names, never new ops.

### Versioning

- Adding an op, a step field or a header field keeps `format` at 1: old
  scripts still parse, and a new script on an old host fails with
  "unknown op", which is the right error.
- Changing what an existing op or field means, or removing one, bumps
  `format`; the host then keeps reading the previous format for one minor
  release. A host rejects a format newer than it knows with
  "needs a newer mlge".
- Parsing is strict: unknown fields fail, so typos fail.
- The output layout below is part of format 1, because `diff` and the
  playtest skill read it.
- The sidecar protocol has its own version (`proto.Version`, reported by the
  guest's `hello` with its mlge version and screen size) under the same rule.
  A mismatch is a launch error naming both versions. A guest without `hello`
  counts as version 0, which is wire-compatible.

## Output

`<out>/<script>/<label>/`:

| File | What |
|---|---|
| `0001_<name>.png`, … | One frame per `screenshot`, numbered in order, at logical size, so pixel (x, y) is click coordinate (x, y) |
| `state_0001.json`, … | The guest's state at that frame |
| `rec/NNNNNN.png` | Under `-record`: every recorded frame, from `000001` |
| `NNNN_FAIL.png` | Taken when a step fails, with its state file |
| `log.txt` | Every step with its tick and timing; on failure, every target that resolves at that moment |
| `guest.log` | The game's stdout and stderr; a panic here fails the run |
| `result.json` | Pass or fail, the failing line, ticks, frames, timings, screen size, guest protocol and mlge versions |
| `diff_<name>.png` | Written by `diff` into the B run: changed pixels in red over a dimmed copy |
| `sandbox/` | The guest's working directory, without the guest binary, which is removed when the run ends |

`diff` pairs frames by name and prints each one's changed-pixel percentage
(a pixel changes when any channel differs by more than `-tol`, default 8; a
frame over `-threshold`, default 0.2%, fails), then compares state files and
lists every differing path. Baselines are not committed: they depend on the
machine's GPU and display. Get a "before" run from a `git worktree` of the old
revision, not from `git stash`.

## The hook

```go
type Hook interface {
    State() any                       // the summary scripts assert on: a JSON object
    Target(name string) (Rect, bool)  // a target's rect in logical pixels; false = not on this screen
    Candidates() []string             // names worth probing for `targets` and the FAIL log
    Debug(cmd string) (string, error) // a game debug command
}
```

Every method runs on the sidecar goroutine while `Wrap` holds the lock that
the wrapped `Update`, `Draw` and `DrawFinalScreen` also take, so a hook may
read any game state without races, and requests cost no ticks. A panic in a
hook method becomes an error reply; the server keeps serving.

`State` can return a `map[string]any` or a struct with JSON tags; the host
only sees the JSON. Keep it to the 10–30 facts scripts check, with stable
ordering (sort lists), so `diff` is meaningful.

`Wrap` keeps every optional interface Ebitengine looks for on a game
(`LayoutFer`, `FinalScreenDrawer` in 2.10), so wrapping changes nothing about
rendering. A game that cannot be wrapped calls `guest.Start(h)` before
`RunGame` and `defer guest.Lock()()` in its own `Update` and `Draw`; a wrapped
game must not take `Lock` itself.

### Target names

A name is `kind:rest`: a lower-case kind, a colon, then whatever the kind
needs, with ids spelled as the game spells them. The engine reserves no
kinds; they are the game's. `guest.Router` dispatches on the kind:

```go
func (h *hook) Target(name string) (guest.Rect, bool) {
    var r guest.Router
    r.Handle("ui", func(id string) (guest.Rect, bool) { return minuitarget.ByID(h.g.gui, id) })
    r.Handle("modal", func(rest string) (guest.Rect, bool) {
        name, sub, _ := strings.Cut(rest, ":")
        return minuitarget.Modal(h.g.modals[name], sub)
    })
    r.Handle("tile", h.tileTarget) // anything that is not minui: tiles, entities, custom panels
    r.Fallback(h.otherTargets)     // tried when no handler matched or it returned false
    return r.Target(name)
}
```

Recommended kinds for a new game, so the minui helpers map one to one:

| Name | Resolver |
|---|---|
| `ui:<element id>` | `minuitarget.ByID(gui, id)` (elements and modals) |
| `modal:<name>:close` | `minuitarget.Modal(m, "close")`: the title-bar X |
| `modal:<name>:<element id>` | any element inside the modal |
| `modal:<name>:row:<list id>:<n>` | row n of a list box in the modal |
| `modal:<name>:item:<list id>:<text>` | first row containing text (case-insensitive) |
| `tab:<id>` | `minuitarget.Tab(tabBar, id)` / `PanelTab(tabPanel, id)` |
| `row:<n>` | `minuitarget.ListRow(list, n)` |

List rows are scroll-aware: a row scrolled out of view does not resolve
(`ListBox.ScrollTo` brings it in). Prefer names over `at` coordinates in
scripts: a moved or hidden button then fails loudly instead of clicking empty
space.

### minui accessors

The same rects are available without vmtest, for tutorials and highlights:
`minui.VisibleRect(el)` (false if el or an ancestor is hidden, or empty),
`minui.FindIn(root, id)`, `GUI.FindElement(id)` (elements and modals),
`GUI.Modals()`, `ListBox.RowRect(i)`, `ListBox.ScrollTo(i)`,
`TabBar.TabRect(id)`, `TabPanel.TabRect(id)`, `Modal.CloseRect()`.

## Engine-owned behaviour

- **Spawn:** the host listens on two unix sockets in a short temp directory,
  starts the guest with `EBITENGINE_VM_ENDPOINT` and `MLGE_VMTEST_SOCKET`
  (stripping any inherited copies and `GODEBUG`), and accepts the VM
  connection and then the sidecar. Launch retries once; the session has a
  60 s idle timeout.
- **Rendering:** `SetOutsideScreen` happens inside the first host `Update`,
  and the host renders one guest frame per host `Update` (many frames inside
  one host `Update` freeze capture). The host window is hidden, vsync is off
  and TPS is 1000.
- **Logical vs physical:** frames are downsampled from the display's physical
  size to the logical size unless `-full`, so frame pixels are click
  coordinates.
- **Determinism:** the guest runs with `GODEBUG=randautoseed=0`, which fixes
  `math/rand`'s global source. It does nothing for `math/rand/v2`, which a
  game must seed itself for repeatable runs.

## Release check

`go tool vmtest check` asserts that

1. `go list -deps <guest>` (untagged) contains none of `exp/vmhost`,
   `mlge/vmtest`, `mlge/vmtest/proto`, `mlge/vmtest/guest/minuitarget`
   (`mlge/vmtest/guest` is allowed: untagged, it is a stub);
2. the untagged binary has no `mlge/vmtest/guest.startServer` and none of
   `check_symbols`;
3. the tagged binary has each of them, so the check can fail.

Both binaries are left in `<out>/.bin/`.

## Testing mlge itself

`go test ./...` covers the parser, runner (against a fake session), sandbox,
diff, config, protocol, `Router` and `minuitarget`. The guest server and
`Wrap` compile only with the tag: `make test-guest`. The end-to-end test
builds `cmd/vmtest` and plays `examples/vmguest`'s smoke script; it needs a
window server, so it runs only with `make vmtest-e2e`
(`MLGE_VMTEST_E2E=1`).
