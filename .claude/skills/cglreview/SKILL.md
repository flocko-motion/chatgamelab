---
name: cglreview
description: Review a contributor's pull request for the owner, rated by how much of the owner's attention each part needs. Run as /cglreview <pr>.
disable-model-invocation: true
---

# Review a contributor's pull request

The owner (GitHub `flocko-motion`) reads your review to decide where to spend
attention. Rate every part of the pull request by **risk**, using the areas
below; the owner reads the risky parts and trusts the rest. The review goes
on the pull request as a comment, with its rating as a label.

## Who runs it

Only the **owner's session** runs the skill in full: the local user is `flo`
(`whoami`) and the GitHub account is `flocko-motion` (`gh api user -q .login`).
Check both before step 2. In any other session the review runs the same and
goes to the user in the session only: no comment, no label, no change to
this skill.

## Risk levels

| Level | Means for the owner |
|---|---|
| **safe** | merge on green |
| **glance** | a glance |
| **look** | read the named spots |
| **decide** | read it and decide |
| **critical** | read all of it before merging |

## Areas

Rate each changed file by the first area that matches. The pull request's
rating is its highest area rating.

| Area | Paths | Rating |
|---|---|---|
| Sealed core | the paths in `.github/CODEOWNERS`: the core, the database (`go/db/`: migrations, queries, schema), workflows, … | **critical**, always |
| Engine | `go/engine/`, `frontend/engine/` | **critical**; **safe** for UX/UI polish of the playback page (`frontend/engine/src/ui/`, styles, layout, wording) that changes no protocol, state or block |
| API | `go/api/` | **look**: new or changed endpoints are welcome; check them against the review points |
| Spec | `docs/chatgamelab.typ` | **glance** for recording a small design decision; **decide** for a new idea or a changed concept (roles, rights, flows, what a thing is) |
| Generated | `*.gen.*`, `gen/`, `frontend/src/api/generated/` | the rating of the input it was generated from |
| Language files | `frontend/src/i18n/locales/`, `go/lang/locales/` | **safe** when Translations is green |
| Frontend | `frontend/` | **safe** for polishing (layout, styles, components, wording) |
| Docs, tooling | `*.md`, `docs/` (besides the spec), `roadmap/`, `homepage/`, `scripts/` | **glance** |
| Anything else | | **look**, and name the file so the area table can learn it |

## Blockers

A blocker stops the merge whatever the file's rating: the review leads with
it, `file:line`, and the verdict is "fix" until it is fixed; the rating
counts from then on.

- **Every check has passed**, on the branch as step 2 left it. A failing
  check is a blocker, whatever its cause, even breakage the base brought in;
  a skipped check is fine. The review waits for running checks and never
  rates a pull request whose CI has not finished.
- **Every user-facing text comes from the language files**, engine player
  texts, `aria-label`s and error messages included (`docs/rules/ui-text.md`).
  A hard-coded text in any language is a blocker.

## Review points

Check these wherever they apply; a hit raises the file's rating to at least
**look** and goes into the review with `file:line`.

- **Rights live in the core.** The frontend sends wishes and shows what the
  API returns: a role check or a client-side filter in `frontend/` is a hit.
  An endpoint reaches data only through the core's functions.
- **Concepts follow the spec.** Code that changes who may do what, a role, or
  a user flow either implements the spec or changes it in the same pull
  request (`docs/rules/spec-alignment.md`).
- **A player's choices are kept in the browser, through one mechanism**
  (`frontend/src/features/play/lib/remembered.ts`, shared by the start
  panel and the playback-engine), so the player doesn't press the same
  button in every game. A new kept choice joins it rather than storing on
  its own. It is a default, never an override: a wish for this session
  (the start panel, `data-sound`, `?ptt=`) wins over it, and the start
  panel shows it.
- **A new stream, port or event carries something no existing one does.**
  Before accepting one in the engine, check what the provider already
  delivers and what the engine already carries (the adapter's events, the
  block's ports, `StreamNames`), and whether another genre puts the same
  thing on an existing stream. A difference in how a thing is shown
  (filling in, quieter, hideable) is no reason for its own stream. A port
  is named for what it carries, never reused under a name meant for
  something else. A hit is **decide**.
- **Text and fields are chosen by intent.** The linters catch a font size set
  in place, not a wrong choice: check that a typography component fits what
  the text is, rather than being picked for its size, and that a new
  `eslint-disable` or `stylelint-disable` for a font size gives a reason that
  holds (`docs/rules/semantic-components.md`).
- **It fits the work under way.** Search the open issues, epics, pull requests
  and worktrees for the same feature or data, and read the decisions in their
  comments and hand-offs. A second mechanism for what an epic builds, or a
  decision contradicted (such as a session's id leaving the core, #704), is
  **decide**: name the overlap and what each side should keep.
- **The rules in `docs/rules/`** whose `applies_to` matches a changed file.

## Steps

1. **Read the pull request**: `gh pr view <pr> --json title,body,author,files,baseRefName,labels,statusCheckRollup`,
   the diff (`gh pr diff <pr>`), and the issue it closes with all its
   comments (`gh issue view <n> --comments`). Done when you know what it
   claims to do and every changed file is listed.
2. **Bring it up to date.** A branch behind its base
   (`gh api repos/{owner}/{repo}/compare/<baseRefName>...<headRefOid> --jq .behind_by`
   above 0, or `mergeable` is `CONFLICTING`) or with stale generated files
   (`gen/inputs.sha256`, the generated clients) is routine upkeep, not a
   finding: the reviewer does it, and the review mentions only conflicts
   resolved by hand. In the
   owner's session, in a worktree of the pull request's branch
   (`.worktrees/pr<pr>/`, reused if it exists):
   `git fetch origin && git rebase origin/<baseRefName>`; a conflict in a
   generated file is resolved by `./schemaf.sh codegen`, never by hand;
   then `./schemaf.sh codegen` once more and commit what it changes
   (`chore: regenerate after rebase`). The owner granted this: the reviewer
   stages and commits these files itself. Push with
   `git push --force-with-lease`; CI checks the result, no local test run.
   A conflict in a hand-written file is resolved by the reviewer too: where
   the two sides want different things, the base stands (it is merged), and
   the pull request's part is fitted to it, or dropped where the base removed
   what it built on. The resolution goes into the replayed commit (`git add`,
   then `git rebase --continue`), and the review names each such file and how
   it was resolved, so the owner can check it. A fork the owner can't push to, and any
   session but the owner's: say in the review that it needs a rebase, and
   do nothing else. Then wait for the checks with `gh pr checks <pr> --watch`,
   and read the log of each failing one (`gh run view --job <id> --log-failed`)
   to name its cause in the review. Done when the branch sits on its base's
   latest commit with fresh generated files (or the review names why it
   doesn't), and every check has finished.
3. **Rate every file** by the areas, blockers and review points. Read the
   diff of each file rated above **safe**, and the spec passages it
   touches. Done when every file has a rating and every rating above
   **safe** has its reason.
4. **Write the review** for the owner:
   - one line: the pull request's rating and what it does;
   - the blockers, each with `file:line` and the fix;
   - the parts that need the owner, highest risk first, each with its
     rating, `file:line` and what to look at;
   - the rest in one line per area ("frontend polish, 6 files: safe");
   - CI: every check with its result, and whether it touches the seal.
5. **Post the review and the label**, in the owner's session only (see
   "Who runs it"); in any other session, step 4's review is the result.
   - The review goes on the pull request as one comment, written for the
     contributor and the owner alike, starting with the line
     `<!-- cglreview -->`. A new review replaces it: find its id with
     `gh api repos/{owner}/{repo}/issues/<pr>/comments --jq '.[] | select(.body | startswith("<!-- cglreview -->")) | .id'`,
     then `gh api -X PATCH repos/{owner}/{repo}/issues/comments/<id> -F body=@<file>`;
     with none yet, `gh pr comment <pr> --body-file <file>`.
   - The label is the owner's one signal in the pull request list: the
     level's label, or `rv:fix` alone while a blocker stands (back with the
     contributor; nothing for the owner yet). A new review removes every
     `rv:` label the pull request carries, however it got there, and adds
     its own: list them with
     `gh pr view <pr> --json labels --jq '.labels[].name | select(startswith("rv:"))'`,
     then one `gh pr edit <pr> --remove-label <each> --add-label <new>`.

     | Label | Color | Level |
     |---|---|---|
     | `rv:safe` | `0E8A16` | **safe** |
     | `rv:glance` | `C2E0C6` | **glance** |
     | `rv:look` | `FBCA04` | **look** |
     | `rv:decide` | `D93F0B` | **decide** |
     | `rv:critical` | `B60205` | **critical** |
     | `rv:fix` | `5319E7` | a blocker stands |
     | `rv:approved` | `1D76DB` | the owner approved it (step 6) |

     Create a missing label with `gh label create <name> --color <color>`.

   Done when the pull request carries this review's comment and exactly one
   `rv:` label.
6. **Record the owner's approval.** When the owner approves the pull request
   in the session (the parts the review gave them are settled, no blocker
   stands), the review says so and the label shows it: add an
   "Owner decision" section to the review comment with what the owner
   approved and anything checked for them, set its verdict to "ready to
   merge", and replace the `rv:` label with `rv:approved`, as in step 5.
   A later review (a new push) starts over from step 1 and puts its own
   level label back. Done when the comment records the approval and
   `rv:approved` is the pull request's one `rv:` label.

## Learning from the owner

The owner's judgement is the standard this skill approximates. In the owner's
session (see "Who runs it"), when the owner
rates something differently from your review, or names a concern the areas
missed, update this skill in the same session:

Edit the skill on the branch you are working on, the pull request's
worktree (`.worktrees/pr<pr>/`) when there is one, so the change goes in
with that pull request; the main checkout may lag behind the base.

1. Change the rule that produced the wrong rating: an area's paths or
   rating, a review point, or a new area. Keep each rule in one place; edit
   the existing row before adding a new one.
2. Add the case to [`calibration.md`](calibration.md): pull request, what you
   rated, what the owner said, and the rule you changed.
3. Update the review comment and the labels if the rating changed.
4. Tell the owner what you changed. The edit stays unstaged, like every
   change, until the owner stages it.
