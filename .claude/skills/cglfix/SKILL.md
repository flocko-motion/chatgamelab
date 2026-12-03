---
name: cglfix
description: Fix what the review found on a contributor's pull request, on its own branch, so it can merge. Run as /cglfix <pr>.
disable-model-invocation: true
---

# Fix a contributor's pull request

`/cglreview` rates a pull request and names what stands in the way;
`/cglfix` clears it. The goal is a pull request the owner can merge: no
blockers, every finding either fixed or decided by the owner, CI green.

## 1. Know the findings

Read the pull request (`gh pr view <pr> --json title,body,headRefName,labels,statusCheckRollup`)
and its review: the comment starting with `<!-- cglreview -->`, and its
`rv:` label. Without a review, or with one older than the pull request's
last commit, run the review steps of `../cglreview/SKILL.md` first (steps
1–3, then post it as its step 4 says).

Two blockers you check yourself, whatever the review says, since the base
and CI move after a review: the branch sits on the latest base
(`gh api repos/{owner}/{repo}/compare/<baseRefName>...<headRefOid> --jq .behind_by`
answers 0, and `gh pr view <pr> --json mergeable` is not `CONFLICTING`),
and every check has passed (`gh pr checks <pr>`). A branch behind its base
or a failing check is a **fix** finding.

Sort every finding into one list:

- **fix**: a simple fix, one obvious way to do it (a wrong comment, a
  missing unlock, a hard-coded text, a blocker with a named fix). These
  you just fix, without asking.
- **grill**: a finding with more than one reasonable answer: anything
  rated **decide**, a spec change, a design choice the review only
  questions, a fix that changes behaviour the contributor chose. Settle
  these with the owner through the `grilling` skill (`/grill-me`), one
  finding at a time, before writing code for them.
- **leave**: findings the owner already accepted, and notes the review
  marks as cosmetic.

Done when every finding is in one list and every **grill** finding is
settled.

## 2. Work on the pull request's branch

The fixes go on the pull request's own branch, so the contributor's pull
request is what merges. Create its worktree without asking (the owner
set this rule for `/cglfix`; it replaces CLAUDE.md's "propose and wait"):
`.worktrees/pr<pr>/` on the branch `<headRefName>`, e.g.
`git fetch origin <headRefName> && git worktree add .worktrees/pr643 <headRefName>`.
An existing `.worktrees/pr<pr>/` is reused. Tell the owner the path.

The sealed paths stay closed: a fix there stops, and the owner decides
(`docs/workflows/opening-the-seal.md`).

## 3. Fix

Fix each **fix** finding, and each **grill** finding as settled, the way
the repo's rules want it (`CLAUDE.md`, `docs/rules/` matching the file):

- **A text** goes into the language files: `en.json` and `de.json` by
  hand, every other locale translated, then `make translate-accept` until
  green (CLAUDE.md › Translations).
- **A changed endpoint struct or migration** gets `./schemaf.sh codegen`.
- **A bug** gets a test that fails before the fix where the code has
  tests nearby.
- **A branch behind its base** gets `origin/<baseRefName>` merged in (a
  merge, so the contributor's branch takes no force-push). A conflict is
  settled by what the base did: a file the base deleted or stopped
  tracking stays gone, a moved file takes the pull request's changes along.
  A conflict in a generated file (`gen/inputs.sha256`, `*.gen.*`) is
  settled by `./schemaf.sh codegen`, never by picking a side. Merge first,
  then fix on top, so every check runs against what would merge. The base
  moves while you work: check `behind_by` again before every push.

Run what CI runs for the files you touched: `go test ./...` in `go/`,
`npx tsc -b`, `npm run build`, `npm run engine:typecheck` and
`npm run engine:test` in `frontend/`, `make translate-check`. Go embeds the
playback page's bundle: build it first (`npm run build:go` in `frontend/`)
and delete `go/engine/web/dist/` afterwards, or staging picks it up. Done
when every fixed finding is fixed and those checks are green.

## 4. Hand over

Report each finding with what you did (fixed, how; left, why) and leave
the changes unstaged: the owner stages what may go in. Once staged,
commit with a conventional message (`fix: …`, scope as the pull request
uses), push to the pull request's branch, and run the review steps of
`../cglreview/SKILL.md` again, so the review comment and the `rv:` label
show the pull request as it now is.

Done when the pushed branch is on the latest base (`behind_by` 0, not
`CONFLICTING`) and `gh pr checks <pr> --watch` shows every check passed;
only then is the pull request ready to merge. Ask `mergeable` after every
push, before watching the checks: a conflicting pull request runs only
some workflows (`core-seal`), so a short list of green checks is no green
CI. A rating of **safe** means
"merge on green", never "merge" while CI waits or the branch conflicts.
