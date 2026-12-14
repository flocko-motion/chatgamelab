# Calibration

Cases where the owner rated a pull request differently from `/cglreview`,
and the rule that changed. Newest first. Read them when a pull request
resembles one.

| Date | PR | Skill said | Owner said | Rule changed |
|---|---|---|---|---|
| 2026-12-14 | #671 | conflicts with the base and a stale `gen/inputs.sha256` listed as work for the contributor | routine: the reviewer rebases, regenerates and force-pushes | new step 2 "Bring it up to date"; blocker "sits on the latest base" and review point "Generated files match their inputs" removed |
| 2026-12-03 | #642 | kept `rv:critical` after the owner approved the concept and the implementation check passed | the label should show the approval | new step 6 and label `rv:approved`: the owner's approval replaces the level label |
| 2026-12-03 | #649 | `/cglfix` pushed and watched CI; #642 had made the branch conflict (`gen/inputs.sha256`), so only `core-seal` ran, and that passed for green | "did you see that?" | `/cglfix`: generated-file conflicts are settled by codegen, `behind_by` is checked again before every push, `mergeable` is asked after every push before watching checks; Go tests build the bundle first. Skill edits go into the pull request's worktree, not the main checkout |
| 2026-12-03 | #643 | `/cglfix` reported "merge on green" with the branch conflicting with its base (#660 untracked `dist/`), so CI never ran | "how can you rate that as fixed?" | `/cglfix` checks `behind_by`/`mergeable` and CI itself, merges the base in first, and hands over only once all checks pass; behind-base fix is a merge, not a rebase; Engine area covers `frontend/engine/`, Build output area dropped (#660) |
| 2026-12-03 | #641 | `rv:safe` posted while Frontend Checks still ran; they then failed (engine test step from #660, Node 24) | "how can this be safe?" | two new **Blockers**: the branch sits on the latest base, and every check has passed; step 1 waits for CI and checks `behind_by` |
| 2026-12-03 | #643 | labels `rv:safe` and `rv:fix` together | contradictory: "safe but don't merge?" | one `rv:` label per pull request; a blocker shows `rv:fix` alone, the level label comes once it is fixed |
| 2026-12-03 | #643 | committed engine bundle (`go/engine/web/dist/`) not checkable against `src/`: **glance** | a non-issue: the build (a schemaf update) regenerates node output fresh | new **Build output** area: safe, freshness left out of the review |
| 2026-12-03 | #643 | hard-coded `aria-label "Enlarge the picture"` in the playback page: **look**, "merge now and follow up" offered | a no-go: user-facing text must come from the language files | i18n moved from the review points to a new **Blockers** section; the review lists blockers first, verdict "fix" |
