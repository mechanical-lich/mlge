---
layout: default
title: VM Play-Testing Skill Template
nav_order: 19
---

# Playtest skill template

A Claude Code skill that lets an agent play the game headlessly through
[vmtest](vmtest.md) and read the frames. Skills are read from the project's
own `.claude/`, so each game **copies** the template below to
`.claude/skills/playtest/SKILL.md` and fills in the `<…>` placeholders: the
description should name the game's screens and flows, which is what makes the
skill trigger.

````markdown
---
name: playtest
description: Play the real <GAME> UI headlessly from a script and look at the frames. Use to see a change on screen, check a flow end to end (<main screens and flows>), or compare before/after frames of a fix.
---

# Play-test the game in a VM

`go tool vmtest` (mlge's vmtest, a go.mod tool) runs the game as an
Ebitengine VM guest (no window, no desktop input), plays
`vmtest/scripts/<name>.jsonl`, and writes frames and state to
`vmtest/out/<name>/<label>/`. Game reference: `<path to the game's vmtest
doc>`; engine reference: mlge `docs/vmtest.md`.

## Steps

1. Run a starter script, or write one under `vmtest/scripts/`:

   ```bash
   make vmtest SCRIPT=<starter> LABEL=before
   ```

   Starters: <list of scripts>. `make vmtest-all` runs them all.

2. Read `vmtest/out/<script>/<label>/log.txt`, `result.json`, then the
   `NNNN_<name>.png` frames with the image tool. Frames are <W>x<H>, the same
   coordinates clicks use. Each frame has a `state_NNNN.json`.

3. On a failure, read `NNNN_FAIL.png` and the target list at the end of
   `log.txt`. To list resolvable targets at the end of a script:
   `make vmtest-targets SCRIPT=<script>`.

4. After a fix, rerun with another label and compare:

   ```bash
   make vmtest SCRIPT=<starter> LABEL=after
   ```

   ```bash
   make vmtest-diff SCRIPT=<starter> A=before B=after
   ```

   Up to ~0.2% pixel noise is normal (wall-clock animation); state should match.

## Rules

- Scripts click named targets (<three or four of the game's target names>),
  not coordinates, when a name exists.
- `wait` is ticks, not seconds. Use `wait_until` with a `max_ticks` budget for
  anything that takes the game time.
- Never run the guest from the repo or with the local config; the tool
  sandboxes it already.
- Do not use `git stash` to get a "before" run; run from a `git worktree`.
- Release builds must stay clean: `make vmtest-check`.
````
