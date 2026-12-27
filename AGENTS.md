# ChatGameLab: notes for agents

## ⚠️ THE SPEC IS HIGH-LEVEL CONCEPT, NOTHING ELSE ⚠️

**Read this before every edit to `docs/chatgamelab.typ`. Agents keep getting
it wrong.**

The spec says *what the product is*, in a few plain sentences per feature.
It is **not** a lab diary, **not** a hand-off, **not** a record of technical
or UI decisions.

- **One clause, not a paragraph.** A change to the spec is usually one
  clause added to an existing sentence. Write that clause first, and stop.
  Example: "The browser remembers sound and push-to-talk for the next game;
  the rest holds for that session only." Not seven lines on what is kept,
  where it is chosen, what overrides it.
- **No lists of what is shown.** Instead of "shows a, b, c … d", write
  "shows details on …". Example: "… with details on its people, workshops
  and games", not every column and figure.
- **Never in the spec:** file paths, keys, endpoints, field names, toggles by
  their code names, display formats, validation rules, figures, lists of
  cases, which control sits where, new headings or labels for one change.
  These go to `ARCHITECTURE.md` or the code.
- **An issue's or hand-off's "Spec: …" lists what the change does**, not the
  text the spec should get. Turn it into the concept.
- **A UI tweak usually needs no spec edit at all.**
- **Before handing off, re-read your spec diff.** If it is longer than two
  lines, cut it down.

## What to read

- `docs/chatgamelab.typ`: the spec, what the product is and does. "The spec"
  means this file only; the `.md` files are docs.
- `ARCHITECTURE.md` (and `go/engine/ARCHITECTURE.md` for the engine): the
  arch, the bridge between spec and code. It holds the technical decisions
  below the concept level and above code details: layers, boundaries, what
  belongs where.
- `docs/rules/`: rules beyond the spec. Each names the files it applies to
  (`applies_to`); before changing such a file, read the rules that match it.
- `docs/workflows/`: recipes for reaching a goal.
- `docs/development.md`: running the platform on your machine.

## schemaf runs the checkout

ChatGameLab is a [schemaf](https://github.com/flocko-motion/schemaf) app, and
`./schemaf.sh` is the standard way to build, check, generate and run it.
Before each command it brings the checkout up to date by itself: the
frontend's packages, the playback-engine bundle that Go embeds, the freshness
of the generated code. Routine work starts there; `./schemaf.sh --help`
lists its commands.

- **Checking a change:** `./schemaf.sh test`. Until schemaf#126 it covers
  the Go tests in `go/` only; for the files you touched, also run
  `go test ./...` in `go/engine/`, `scripts/test.sh` (the integration
  suites), and `npx tsc -b`, `npm run engine:typecheck` and
  `npm run engine:test` in `frontend/` (it runs the web app's tests,
  `npm test`, too). Texts: `make translate-check`.
- **Generating code:** `./schemaf.sh codegen` (see Code generation).
- **Running the platform:** `./schemaf.sh dev` (see One worktree per issue ›
  Ports).
- **A gap or bug in schemaf** becomes an issue on `flocko-motion/schemaf`;
  the project keeps no workaround for it.

## The sealed core

The secure core (`go/core/`) decides who may do what, and it is the only code
that reaches the database (`go/db/`). A change there is a change to an access
rule or to what a core entity holds (a new field, a new table): it changes
what every user may see and do. `.github/CODEOWNERS` lists the sealed paths.

- **Most work needs no core change.** Call the core functions that exist; a
  feature that seems to need a new rule or field usually needs a closer look
  at the spec first.
- **A core change is thought through before it is written.** Name the rule or
  entity that changes and why, against the spec (Roles, the grant table);
  find the smallest change, and check what else it opens up.
- **Agree on it with the owner in the issue first.** Agents may not edit the
  sealed paths: `.claude/settings.json` denies it. Never work around that
  denial (no shell edits, no admin merges, no ruleset changes); stop and
  ask, and the owner opens the seal for that issue's worktree.
- **Every core change gets the owner's review.** A pull request touching the
  seal is labelled `core` and merges only with the owner's approval
  (`docs/workflows/opening-the-seal.md`).

## Git

- **Commit only what the owner has staged.** Staging is how a change is
  approved. Never stage your own edits, never commit them; leave them unstaged
  and report that they are ready for review.
  (Exception: Uli's mode, below.)
- Commit messages are conventional commits (`feat:`, `fix:`, `refactor:`, …,
  a scope is fine): semantic-release cuts the versions from them.

## Uli's mode

Uli (GitHub: `TausendMedien`) works in a single checkout, for documents and
code alike (including vibe coding). Uli's mode applies to every session in
which he works: the agent recognises it by the GitHub account the session
uses (`gh api user` answers `TausendMedien`); Uli does not need to name it.
It replaces "Commit only what the owner has staged" and "One worktree per
issue":

- **Stage, commit, open the pull request.** The agent stages and commits Uli's
  changes itself and opens a pull request to `v2/development`. Flo reviews and
  merges; the agent never merges and never pushes to `v2/development` itself.
- **One checkout, a branch per change.** No worktrees. Each change gets its
  own branch from the latest `origin/v2/development`, named as in the table
  under "One worktree per issue" (e.g.
  `docs/506-monatsbudget-je-api-schluessel-mit-benachrichtigungen-bei-50-75-90-und-100`). Before
  switching to a new change, the agent commits the current one to its branch.
- **Everything else holds:** conventional commits, the sealed core (no edits
  under the sealed paths), milestones for new issues.

## New issues

- Every issue gets a milestone. Read the open ones live
  (`gh api 'repos/{owner}/{repo}/milestones' --jq '.[] | [.title, .due_on, .description] | @tsv'`):
  each milestone's description says what it is for. Before creating an
  issue, ask the owner which milestone it gets, unless they named it, and
  set it with `--milestone`.
- Put the issue under its epic, as a sub-issue, where one fits.
- Some epics mirror an outside commitment, one epic per promised position,
  e.g. the `AJ` epics for the offer to Aktion Jugendschutz. Under such an
  epic go only issues that directly deliver its position, with the epic's
  label (`AJ`); work they depend on stays in its own epic, linked with
  *blocked by*. Evidence that a position is delivered goes into the epic's
  comments.
- The roadmap (`roadmap/`) groups issues by milestone and epic; an issue
  without a milestone lands under "No milestone".

## One worktree per issue

Several agents work on this repository at the same time. The main checkout
belongs to the owner and the planner (reviews, commits). **Never implement an
issue in the main checkout.** Each issue gets its own git worktree, so changes
from different issues never mix in one working tree.

**Work on a GitHub issue always starts in its own worktree, created without
asking**, before the first edit. Say the worktree path and branch once it
exists. Work without an issue: propose name, branch and base and wait for
confirmation.

| What | Pattern | Example (#349 "schemaf port 6e: web app") |
|---|---|---|
| Worktree directory | `.worktrees/<issue>-<slug>/` in the repo root | `.worktrees/349-schemaf-port-6e-web-app/` |
| Branch | `<type>/<issue>-<slug>` | `feat/349-schemaf-port-6e-web-app` |
| Base and pull request target | `v2/development`, the default branch | |

- `<issue>` is the GitHub issue number, `<slug>` the issue's full title in
  lowercase, words joined by `-`, punctuation dropped, umlauts and `ß`
  spelled out (`ae`, `oe`, `ue`, `ss`); `<type>` the commit type
  the change will get (`feat`, `fix`, `docs`, `chore`). Work without an issue
  uses a descriptive slug without a number.
- From the repo root:
  `git fetch origin && git worktree add -b feat/349-schemaf-port-6e-web-app .worktrees/349-schemaf-port-6e-web-app origin/v2/development`.
- The 1.X line (`development`, `main`) takes only fixes meant for it; such a
  branch starts from `origin/development` and names it as its base.
- If the worktree or branch for the issue exists already, continue in it and
  say so.
- All work for the issue happens inside its worktree. The git rules above hold
  there too; say the worktree path when the work is ready for review.
- Ports: the dev stack uses fixed ports (`schemaf.toml`, 7100–7103), so only
  one worktree runs `./schemaf.sh dev` at a time. Tests and the engine on the
  mock platform run in parallel.
- Only the owner, or an agent the owner asks, removes a worktree after its
  branch is merged.

## Translations

A change to the UI texts ships translated, by the agent who makes it, so the
pull request passes `make translate-check` without anyone running a
translator:

1. Write the new or changed fields in `frontend/src/i18n/locales/en.json` and
   `de.json` by hand.
2. Translate exactly those fields into every other locale file in that
   directory yourself, in each language's existing terms and tone, keeping
   every `{{placeholder}}`. Subagents can share out the languages.
3. Run `make translate-accept`: it checks each pending field and records it as
   translated. Fix what it names and run it again until it is green; it also
   copies the locales to `go/lang/locales`.

An existing translation you find wrong (meaning, term, grammar, wrong
language, English left over, broken markup) gets fixed in the same change, by
you: the owner does not judge the languages. List each fix in the pull
request with the old text, the new one and why the new one is better.
`translation/README.md` has the tool's other ways (OpenAI, Claude Code).

## Go version

When schemaf (its codegen, or a dependency it pulls in) needs a newer Go,
upgrade: bump `go` in `go/go.mod` and `go.work` and the image in
`Dockerfile.gen` together. Following schemaf's Go version is mandatory.

## Code generation

After changing `schemaf.toml`, `go/db/migrations/`, `go/db/queries/` or the
endpoint structs in `go/api/*.go`, run `./schemaf.sh codegen`. It writes
`go/api/endpoints.gen.go`, `gen/openapi.json` and the generated clients; the
OpenAPI spec comes from the endpoint structs and their doc comments.

**Rebase and regenerate before tests and before every push.**
`gen/inputs.sha256` is one digest over all codegen inputs, and those inputs
reach far (`gen/schema-sources`: `go/core`, `go/engine/...`, `go/obj` and
more). Two branches that are each fresh on their own are stale together, and
CI, the release build and the merge all fail on it. So, before running the
tests, before opening a pull request and before every later push to it:

1. `git fetch origin && git rebase origin/v2/development`;
2. `./schemaf.sh codegen`;
3. commit what it changed (staged by the owner, as always), then run the
   tests.

The base moves while a pull request waits, so do this again whenever
`v2/development` has moved before the merge. A failing "Generated Files"
check or a "generated files are stale" message always means this step was
skipped: fix it with these three steps, never by editing `gen/inputs.sha256`
by hand.
