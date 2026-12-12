.PHONY: help tools rebase pr release prerelease sync check-clean-tree check-on-feature docs translate translate-claude translate-apply translate-accept translate-check published published-check roadmap roadmap-local homepage-local embed-kit

# The release line this copy of the file belongs to. Each major version keeps
# its own copy, so these two lines are what differs from one line to the next:
# 1.X uses development and main, 2.X uses v2/development and v2/main.
DEV  := v2/development
MAIN := v2/main

# First target, so a bare `make` prints this instead of force-pushing.
help:
	@echo "make rebase           rebase onto origin/$(DEV) and force-push (own feature branch only)"
	@echo "make pr [MERGE=1]     merge $(DEV) in, push, open the pull request; MERGE=1 waits for checks and merges"
	@echo "make release [YES=1]  $(DEV) -> $(MAIN), back into $(DEV), then cut the release from $(MAIN); YES=1 skips the prompt"
	@echo "make prerelease       cut a prerelease (x.y.z-dev.N) from $(DEV)"
	@echo "make sync             merge $(MAIN) back into $(DEV) through a pull request"
	@echo "make tools            build the hand-run dev tools (probe, models, seedcovers, debug-relay) into bin/"
	@echo "make docs             render the spec in docs/ to PDF in docs/build/"
	@echo "make translate        translate changed UI texts into every language with OpenAI (before pushing)"
	@echo "make translate-claude the same with your local Claude Code login; also proposes improvements"
	@echo "make translate-apply  apply the improvements ticked in translation/proposals.md"
	@echo "make translate-accept check texts translated by hand (or by an agent) and record them"
	@echo "make translate-check  fail if any UI text still needs translating (what CI runs)"
	@echo "make published        fetch the euro's exchange rate and the models' prices and write the release's files"
	@echo "make published-check  fail if a price in the release's files differs from its source (what CI runs)"
	@echo "make roadmap          rebuild the interactive roadmap from the issues now"
	@echo "make roadmap-local    the interactive roadmap on http://localhost:8765, from the live issues or the last ones read"
	@echo "make homepage-local   the homepage on http://localhost:8766, as Pages serves it; edits show on reload"
	@echo "make embed-kit        a blank website on http://localhost:8000 to try an embedded game on, with a verified page's callback"

# The dev tools run by hand, compiled into bin/ (gitignored). Each is a Go
# command of the workspace (go.work), so it builds from the repo root.
TOOLS := go/engine/cmd/probe go/engine/cmd/models go/engine/cmd/debug-relay go/cmd/seedcovers

tools:
	@mkdir -p bin
	@for t in $(TOOLS); do \
		echo "bin/$$(basename $$t)"; \
		go build -o bin/$$(basename $$t) ./$$t || exit 1; \
	done

# The spec is Typst; the PDFs are build output.
docs:
	@command -v typst >/dev/null || { echo "typst is required: https://typst.app/docs/" >&2; exit 1; }
	@mkdir -p docs/build
	typst compile docs/chatgamelab.typ docs/build/chatgamelab.pdf

# Translation calls OpenAI and costs money, so CI only checks it: a change to
# en.json or de.json is translated by whoever makes it, before pushing.
# The key is OPENAI_API_KEY if set, otherwise the macOS Keychain entry
# "openai-api-key", otherwise the pass entry "openai/api-key".
translate:
	@key="$${OPENAI_API_KEY:-$$(security find-generic-password -s openai-api-key -w 2>/dev/null)}"; \
	key="$${key:-$$(pass show openai/api-key 2>/dev/null)}"; \
	if [ -z "$$key" ]; then \
		echo "No OpenAI key found. Store it once, then run make translate again:" >&2; \
		echo "  macOS Keychain (key copied to the clipboard; the -w prompt cuts keys at 128 characters):" >&2; \
		echo "                  security add-generic-password -U -a \"\$$USER\" -s openai-api-key -w \"\$$(pbpaste)\"" >&2; \
		echo "  pass:           pass insert openai/api-key" >&2; \
		echo "  or export OPENAI_API_KEY for this shell." >&2; \
		if command -v claude >/dev/null; then echo "Or translate with your Claude Code login: make translate-claude" >&2; fi; \
		exit 1; \
	fi; \
	OPENAI_API_KEY="$$key" go run ./translation

# The same with the local Claude Code CLI, on its user's login: no key. Claude
# may also propose improvements to existing texts, each with its reason, into
# translation/proposals.md; tick the ones to take, then make translate-apply.
translate-claude:
	go run ./translation --engine claude

translate-apply:
	go run ./translation --apply

# For texts translated in the files directly (CLAUDE.md, "Translations"):
# checks them and records them as translated.
translate-accept:
	go run ./translation --accept

translate-check:
	go run ./translation --check

# The values others publish (go/engine/published): the release holds them as
# files, written by the fetch a running site uses.
published:
	cd go/engine && go run ./cmd/published

published-check:
	cd go/engine && go run ./cmd/published -check

# Force-pushes: only ever run this on your own feature branch.
rebase:
	@echo "Rebasing to origin/$(DEV)..."
	git fetch origin $(DEV)
	git rebase origin/$(DEV)
	git push --force-with-lease
	@echo "✅ Rebased successfully."

# Whether a pull request may merge is GitHub's question, and mergeStateStatus
# answers it in one word for two situations: BLOCKED is both "a required check
# has yet to report" and "the base branch policy refuses this merge", and only
# the first clears by waiting. So the wait is on the required checks named by
# the base branch's own rules, which says immediately when there is nothing
# left to wait for. `gh pr checks` is watched for the eye and trusted for
# nothing: it reports what sits on the head commit, which for the back-merge is
# main's own release build, green before the pull request existed.
#
# A base branch can still refuse the merge for a rule no amount of waiting will
# satisfy — one that restricts who may update the ref, say. gh names the rule,
# and that is where the run stops.
define wait_and_merge
passed_checks() { \
	gh pr view "$$1" --json statusCheckRollup \
		--jq '.statusCheckRollup[]? | select((.conclusion // .state) == "SUCCESS") | .name // .context' \
		2>/dev/null; \
}; \
broken_checks() { \
	gh pr view "$$1" --json statusCheckRollup \
		--jq '.statusCheckRollup[]? | select(.conclusion == "FAILURE" or .conclusion == "ERROR" or .conclusion == "TIMED_OUT" or .conclusion == "CANCELLED" or .conclusion == "STARTUP_FAILURE" or .state == "FAILURE" or .state == "ERROR") | .name // .context' \
		2>/dev/null; \
}; \
required_checks() { \
	gh api "repos/{owner}/{repo}/rules/branches/$$1" \
		--jq '.[] | select(.type == "required_status_checks") | .parameters.required_status_checks[].context' \
		2>/dev/null | sort -u; \
}; \
unmet_checks() { \
	passed="$$(passed_checks "$$1")"; \
	required_checks "$$2" | while read -r ctx; do \
		[ -n "$$ctx" ] || continue; \
		printf '%s\n' "$$passed" | grep -qxF "$$ctx" || printf '%s\n' "$$ctx"; \
	done; \
}; \
wait_and_merge() { \
	pr="$$1"; \
	base="$$(gh pr view "$$pr" --json baseRefName --jq .baseRefName)"; \
	echo ">> watching #$$pr's checks…"; \
	: "a check run takes a moment to register on a freshly pushed head, and"; \
	: "--watch returns at once while none has"; \
	for i in $$(seq 1 12); do \
		n="$$(gh pr view "$$pr" --json statusCheckRollup \
			--jq '.statusCheckRollup | length' 2>/dev/null)"; \
		[ "$${n:-0}" -gt 0 ] && break; \
		sleep 5; \
	done; \
	gh pr checks "$$pr" --watch --fail-fast || true; \
	echo ">> waiting for #$$pr's required checks to pass…"; \
	for i in $$(seq 1 180); do \
		broken="$$(broken_checks "$$pr")"; \
		if [ -n "$$broken" ]; then \
			echo "#$$pr has checks that did not pass:"; \
			printf '%s\n' "$$broken" | sed 's/^/     /'; \
			return 1; \
		fi; \
		if [ "$$(gh pr view "$$pr" --json mergeStateStatus \
			--jq .mergeStateStatus)" = DIRTY ]; then \
			echo "#$$pr has conflicts — resolve them, then re-run"; \
			return 1; \
		fi; \
		unmet="$$(unmet_checks "$$pr" "$$base")"; \
		[ -z "$$unmet" ] && break; \
		sleep 10; \
	done; \
	if [ -n "$$unmet" ]; then \
		echo "#$$pr is still waiting on these required checks after 30 minutes:"; \
		printf '%s\n' "$$unmet" | sed 's/^/     /'; \
		return 1; \
	fi; \
	echo ">> merging #$$pr…"; \
	gh pr merge "$$pr" --merge --delete-branch=false \
		|| { echo "$$base refused #$$pr — the message above names the rule"; \
		     return 1; }; \
}
endef

# ── pr ───────────────────────────────────────────────────────────────────────
#
# feature branch -> development: merge development in, push, open the pull
# request, and stop there, which leaves room for a review. `make pr MERGE=1`
# carries on and waits for the checks and merges. Getting development onto main
# is `make release`.
#
# The first step is `sync` pointed the other way. origin/development is made an
# ancestor before the pull request opens, so its checks run over the code that
# will actually land rather than over a base the branch has drifted from. A
# feature branch can be rewritten, so `make rebase` reaches the same place more
# cheaply; the merge is what a run that must not touch anyone's checkout can do
# on its own.

check-on-feature:
	@branch="$$(git rev-parse --abbrev-ref HEAD)"; \
	case "$$branch" in $(DEV)|$(MAIN)|HEAD) \
		echo "this runs on a feature branch, not $$branch"; exit 1;; esac

# Resumable: a branch whose pull request is already merged says so and stops,
# rather than opening a second one.
pr: check-clean-tree check-on-feature
	git fetch origin $(DEV)
	@branch="$$(git rev-parse --abbrev-ref HEAD)"; \
	if git merge-base --is-ancestor HEAD origin/$(DEV); then \
		echo "✅ $$branch is already in $(DEV) — nothing to open"; \
		exit 0; \
	fi; \
	if git merge-base --is-ancestor origin/$(DEV) HEAD; then \
		echo ">> origin/$(DEV) is already an ancestor"; \
	else \
		echo ">> merging origin/$(DEV) in…"; \
		git merge origin/$(DEV) -m "chore: merge $(DEV) into $$branch" \
			|| { echo "resolve the conflicts, commit, then re-run"; exit 1; }; \
	fi; \
	git push --set-upstream origin "$$branch"; \
	echo ">> what this pull request takes to $(DEV):"; \
	git -c color.ui=never log --oneline --no-merges origin/$(DEV)..HEAD | cat; \
	gh pr list --head "$$branch" --base $(DEV) --state open --json number \
		--jq '.[0].number' | grep -q . \
		|| gh pr create --base $(DEV) --head "$$branch" --fill \
		|| { echo "could not open the pull request"; exit 1; }; \
	if [ -z "$(MERGE)" ]; then \
		echo "✅ open for review: $$(gh pr view "$$branch" --json url --jq .url)"; \
		echo "   to wait for its checks and merge it:  make pr MERGE=1"; \
		exit 0; \
	fi; \
	$(wait_and_merge); \
	wait_and_merge "$$branch" || exit 1; \
	echo "✅ merged into $(DEV) — 'make release' puts it on $(MAIN)"

# ── release ──────────────────────────────────────────────────────────────────
#
# development -> main, and then main back into development.
#
# That second half is the point, and it is what keeps release tags findable.
# Every release is a "Merge pull request from development" commit created on
# main, and semantic-release tags that commit — which development can never
# reach on its own, being its parent rather than its descendant. Left alone the
# two branches diverge a little at every release, and anything asking git which
# release a commit belongs to walks back past all of them to the last commit
# they happened to share: `git describe` on development reported v1.47.0 while
# main was at v1.56.0, and the gap only ever grows.
#
# Merging main back closes it. The merge carries no files — those merge commits
# have empty diffs against their development parent — so it changes the history
# graph and nothing in the tree.
#
# A repo with only short-lived branches rebases them onto the default branch
# after the merge instead, which is cheaper. development is shared, so
# rewriting it would break everyone else's clone; a merge is the version of
# that step available to a branch you cannot rewrite.

check-clean-tree:
	@git diff --quiet && git diff --cached --quiet \
		|| { echo "working tree is dirty — commit or stash first"; exit 1; }

# Resumable: a run whose merge landed and whose back-merge did not can be
# re-run, and picks up where it stopped rather than trying to open a pull
# request with nothing in it.
#
# Every ref here is an origin/ ref, so this runs from whatever branch you have
# out, mid-edit, and leaves your tree alone. The one thing a checkout of
# development would lend it is somewhere to make the back-merge commit, and
# `sync` brings its own.
#
# It lists what would enter main and asks before opening anything. `make
# release YES=1` answers that prompt, for a run with no terminal to ask at.
release:
	git fetch origin
	@if git rev-parse --verify --quiet refs/heads/$(DEV) >/dev/null \
		&& ! git merge-base --is-ancestor $(DEV) origin/$(DEV); then \
		echo "your local $(DEV) has commits origin lacks — push them first"; \
		exit 1; \
	fi
	@if git merge-base --is-ancestor origin/$(DEV) origin/$(MAIN); then \
		echo ">> already merged into $(MAIN) — going straight to the back-merge"; \
	else \
		notes="$$(git -c color.ui=never log --pretty='%h %s' --no-merges \
			origin/$(MAIN)..origin/$(DEV))"; \
		echo ">> these commits enter $(MAIN):"; \
		echo "$$notes" | sed 's/^/     /'; \
		echo ">> then $(MAIN) is released: a tag, its signed artifact, and every"; \
		echo "   instance on the stable channel offers it to its admins."; \
		if [ -z "$(YES)" ]; then \
			printf ">> really release to $(MAIN)? [y/N] "; \
			read -r reply < /dev/tty || reply=""; \
			case "$$reply" in \
				[yY]|[yY][eE][sS]) ;; \
				*) echo "aborted"; exit 1;; \
			esac; \
		fi; \
		: "--fill reads the local $(DEV) branch, which this target never"; \
		: "checks out or updates, so the range it sees can be empty"; \
		gh pr list --head $(DEV) --base $(MAIN) --state open --json number \
			--jq '.[0].number' | grep -q . \
			|| gh pr create --base $(MAIN) --head $(DEV) \
				--title "release $$(date +%Y-%m-%d)" --body "$$notes" \
			|| { echo "could not open the pull request"; exit 1; }; \
		$(wait_and_merge); \
		wait_and_merge $(DEV) || exit 1; \
	fi
	@$(MAKE) --no-print-directory sync
	scripts/release.sh $(MAIN)
	@echo "✅ released — $(MAIN) is up to date"

# A prerelease of $(DEV) as origin has it, for instances on the prerelease
# channel (docs/workflows/releasing.md).
prerelease:
	scripts/release.sh $(DEV)

# The back-merge on its own: for a release whose pull request someone else
# merged, or which was merged in the browser. Safe to run at any time, and a
# no-op when main is already an ancestor.
#
# development takes no direct push — a repository ruleset requires a pull
# request and passing checks — so the back-merge arrives as one too, opened
# from main into development. GitHub makes the merge commit, which is why
# nothing here is checked out or merged locally and why this runs from any
# branch, mid-edit, without touching the tree.
sync:
	git fetch origin $(MAIN) $(DEV)
	@if git merge-base --is-ancestor origin/$(MAIN) origin/$(DEV); then \
		echo "✅ $(MAIN) is already an ancestor — nothing to merge back"; \
		exit 0; \
	fi; \
	gh pr list --head $(MAIN) --base $(DEV) --state open --json number \
		--jq '.[0].number' | grep -q . \
		|| gh pr create --base $(DEV) --head $(MAIN) \
			--title "chore: merge $(MAIN) back, so release tags stay reachable" \
			--body "Carries no file changes. Puts the release tags on $(MAIN) where git describe on $(DEV) can reach them." \
		|| { echo "could not open the back-merge pull request"; exit 1; }; \
	num="$$(gh pr list --head $(MAIN) --base $(DEV) --state open --json number \
		--jq '.[0].number')"; \
	: "--delete-branch=false, which wait_and_merge passes, matters more here"; \
	: "than anywhere else: the head of this pull request is $(MAIN)"; \
	$(wait_and_merge); \
	wait_and_merge "$$num" || exit 1; \
	echo "✅ merged $(MAIN) back — release tags are reachable from $(DEV)"; \
	: "git refuses this one while $(DEV) is the branch you have out, which"; \
	: "is the case the hint below is for"; \
	git fetch --quiet origin $(DEV) $(DEV):$(DEV) 2>/dev/null \
		|| git fetch --quiet origin $(DEV); \
	if git rev-parse --verify --quiet refs/heads/$(DEV) >/dev/null \
		&& ! git merge-base --is-ancestor origin/$(DEV) $(DEV); then \
		echo "   your $(DEV) checkout is behind it — git pull to catch up"; \
	fi

# Rebuilds the interactive roadmap now, rather than at the next issue change or
# the daily run: needed after a "blocked by" changes, which sends no event. The
# workflow runs from the default branch, which is where GitHub dispatches it.
#
# A run can still be cancelled when a newer one replaces it while waiting; the
# newest run then does the work, so it is followed instead.
roadmap:
	gh workflow run roadmap.yml
	@sleep 3
	@latest() { gh run list --workflow roadmap.yml --limit 1 --json databaseId --jq '.[0].databaseId'; }; \
	id=$$(latest); \
	while :; do \
		gh run watch "$$id" > /dev/null; \
		result=$$(gh run view "$$id" --json conclusion --jq .conclusion); \
		newest=$$(latest); \
		if [ "$$result" = cancelled ] && [ "$$newest" != "$$id" ]; then \
			echo "run $$id was replaced by $$newest; following it"; id=$$newest; continue; \
		fi; \
		echo "roadmap run $$id: $$result"; \
		[ "$$result" = success ]; exit $$?; \
	done

# The interactive roadmap on this machine: the data comes from the issues
# through gh (your login), the page is the current roadmap/index.html, served
# by roadmap/serve.py, which also reloads the data from the page's buttons
# (one issue in about two seconds, all in about five). When issues from an earlier
# run are there it asks whether to read them all fresh; Enter keeps them.
# Ctrl-C stops it.
ROADMAP_LOCAL := $(or $(TMPDIR),/tmp)/cgl-roadmap
roadmap-local:
	@mkdir -p "$(ROADMAP_LOCAL)"
	cp roadmap/index.html roadmap/favicon.svg "$(ROADMAP_LOCAL)/"
	@json="$(ROADMAP_LOCAL)/roadmap.json"; fresh=; \
	if [ -s "$$json" ]; then \
		age=$$(( ($$(date +%s) - $$(date -r "$$json" +%s)) / 60 )); \
		printf "Issues from %s min ago are there. Read them fresh from GitHub (~5 s)? [y/N] " "$$age"; \
		read answer || answer=; case "$$answer" in [yY]*) fresh=--fresh;; esac; \
	fi; \
	(sleep 1 && while ! curl -sf -o /dev/null http://localhost:8765/api/local; do sleep 1; done; \
	 open http://localhost:8765 2>/dev/null || xdg-open http://localhost:8765 2>/dev/null || true) & \
	python3 roadmap/serve.py "$(ROADMAP_LOCAL)" 8765 $$fresh

# The homepage on this machine, laid out as Pages serves it: homepage/ at the
# root with the wordmark, the roadmap under /roadmap/ (with the issues
# of the last make roadmap-local, if any). The files are linked, not copied, so
# an edit shows on reload. Ctrl-C stops it.
HOMEPAGE_LOCAL := $(or $(TMPDIR),/tmp)/cgl-homepage
homepage-local:
	@rm -rf "$(HOMEPAGE_LOCAL)" && mkdir -p "$(HOMEPAGE_LOCAL)/roadmap"
	@for f in homepage/* frontend/public/og-image.png; do \
		ln -s "$(CURDIR)/$$f" "$(HOMEPAGE_LOCAL)/"; done
	@ln -s "$(CURDIR)/roadmap/index.html" "$(CURDIR)/roadmap/favicon.svg" "$(HOMEPAGE_LOCAL)/roadmap/"
	@[ -s "$(ROADMAP_LOCAL)/roadmap.json" ] && ln -s "$(ROADMAP_LOCAL)/roadmap.json" "$(HOMEPAGE_LOCAL)/roadmap/" \
		|| echo "No issues read yet: run make roadmap-local once for the roadmap's data."
	@(sleep 1 && open http://localhost:8766 2>/dev/null || xdg-open http://localhost:8766 2>/dev/null || true) &
	python3 -m http.server 8766 --bind 127.0.0.1 --directory "$(HOMEPAGE_LOCAL)"

embed-kit:
	python3 scripts/embed-kit/kit.py
