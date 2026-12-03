# Contributing to ChatGameLab

This is the whole path a change takes, from your machine to the live site.
It is written for someone who has not done it here before, including web
designers who touch only the frontend.

## Before anything else

You need Git. Not deep knowledge — but branching, committing and pushing have
to be things you can do without stopping to think. On a Mac,
[GitHub Desktop](https://desktop.github.com/) or
[Sourcetree](https://www.sourcetreeapp.com/) give you all of it through a
window rather than a terminal.

You also need [`gh`](https://cli.github.com), the GitHub command line tool, for
the `make` commands below. `gh auth login` once and it remembers.

Setup, dependencies and how to run the thing locally are in
[README.md](README.md). This file is only about how a change travels.

## What to read before you change something

- **[The spec](docs/chatgamelab.typ)** says what the product is and does.
- **[Rules](docs/rules/)** are what to keep in mind beyond the spec, one rule
  per file. Each names the files it applies to; before you change such a
  file, read the rules that match it. Reviews check a change against them.
- **[Workflows](docs/workflows/)** are recipes for reaching a goal, such as
  [opening the seal](docs/workflows/opening-the-seal.md) on the secure core.
- **[AGENTS.md](AGENTS.md)** is the entry point for AI agents (`CLAUDE.md`
  links to it). It is short and worth a read for people too.

## Things that save everyone time

**Small changes, often.** The single best thing you can do for review speed.

**Say what a change is for.** In the pull request description, and in the
commit message.

**Check the development site after your change lands.** It is the cheapest
place to find out you were wrong.

**Ask.** A question before you build something is much cheaper than a review
that concludes it was the wrong thing.

## The Process 

```
your branch  →  pull request  →  checks  →  review  →  v2/development
                                                            ↓
                                                 prerelease, by the lead  →  dev server (its admin upgrades)
                                                            ↓
                                                   release, by the lead
                                                            ↓
                                                         v2/main  →  every instance (its admin upgrades)
```


### Clone the Repo 

When you want to work on chatgamelab, you first need to clone the repo locally 
and create your personal branch in which you will do your changes. That is called a 
*feature branch*. 

### Creat a Feature Branch

When you work on changes, you do that on a branch that you create yourself. You 
branch it off from the `development` branch using the command: 
`git checkout -b yourbranchname development`

A branch name starts with a prefix that says what the branch is about:

| Prefix | For |
|---|---|
| `feat/` | a new feature |
| `fix/` | a bugfix |
| `docs/` | documentation only |
| `refactor/` | restructuring code without changing what it does |
| `ci/` | the build, test and deploy pipeline |
| `chore/` | housekeeping, such as dependency updates |
| `claude/` | reserved for Claude Code on the web, which names its own branches |

After the prefix comes a short description in lowercase words joined by
hyphens. So e.g. `fix/broken-upload` would be the perfect branch name for
fixing a broken upload function.

GitHub enforces this: pushing a new branch with any other name is rejected
with "push declined due to repository rule violations". If that happens,
rename the branch with `git branch -m fix/your-name` and push again. Apart
from the prefixes, the only branch names allowed are the release lines below.

### Release lines

Each major version has its own pair of long-lived branches:

| Version | Development | Main |
|---|---|---|
| 1.X | `development` | `main` |
| 2.X | `v2/development` | `v2/main` |
| 3.X and later | `v3/development` | `v3/main` |

A major version brings breaking changes. Each line can therefore carry its
own CI, deployment and test setup without affecting the others. Branch your
work off the `development` of the line it is for, and open the pull request
against that same branch. A fix that several lines need is made on the oldest
of them and then merged forward into the newer ones.

Before you start working on your branch, run `make rebase` once. That syncs 
your branch against the current state of the project, so that you don't  
work on an old version. 

### Pull Request

Once your done you make a *pull request* to ask for your changes to be 
accepted into the project.

#### Creating a pull request 

You can either push your branch and create the pull request on github.com in the 
browser or you run this script in the repo: 

`make pr`

It runs a script which does everything that's needed. It pushes (uploads) 
your branch, creates the request to merge (Pull Request) and runs the automatic 
checks. 

Always make sure to provide an understandable description what you did. Don't flood
the description with AI generated details, nobody needs that. Write something short 
and on the point. 

#### The automated checks run

The automatic checks make sure, that your change doesn't break anything. 
Those tests are of course not perfect, they only test what they were programmed to test, 
that is running the typical use cases. 

Opening the pull request starts them automatically:

| Check | What it does |
|---|---|
| **Backend Tests** | the Go test suite, minus the tests that call an AI provider |
| **Frontend Checks** | TypeScript type checking, then a production build |
| **Translations** | fails if any UI text still needs translating; runs the Go unit tests when Backend Tests is skipped |
| **Generated Files** | fails if the generated files don't match their inputs (`./schemaf.sh codegen`) |
| **Run Tests** | passes only if every check that ran did |

A pull request runs only the checks its files need: a change to the language
files alone runs Translations; a change to the frontend alone runs Frontend
Checks and Translations; a change to documentation alone runs none.

If you changed a UI text in `en.json` or `de.json`, run `make translate` before
you push. It translates the change into every other language with OpenAI,
using the key in `OPENAI_API_KEY`. Commit the files it
changes. CI only checks, with `make translate-check`, because translating costs
money.

They take a few minutes. A failure is not a judgement about you — it usually
means something in the repository moved and your branch has not caught up, or a
type is wrong somewhere you did not look. Push a fix to the same branch and
they run again. Nothing needs reopening.

Occasionally a check fails for a reason that has nothing to do with the change
— a network timeout pulling a container image, say. Re-run it from the pull
request page before going looking for a bug.

#### Approval from Project Owner 

Once the tests pass, your PR (Pull Request) is visible on Github and the project 
owner (Florian Metzger-Noel) will get a notification that you want his review 
and want to merge your contribution. 

Once he confirmes, your changes are merged and are now in the *Development Branch*

### The Development Branch

**`v2/development`** is where your change lands once your pull request is
merged. The lead cuts prereleases from it (`make prerelease`); the development
server at *dev.cgl.fmnoel.de* follows the prerelease channel, and its admin
upgrades it from the app, under Server settings › Updates. There you try out
your change in a real environment.

The development server exists so that stakeholders can try out a version and
judge whether it is ready for a release.

### Releasing

When `v2/development` is ready and the stakeholders agree, the lead releases
it with `make release`: `v2/development` goes into `v2/main`, which is
released (`docs/workflows/releasing.md`). Every instance offers the release to
its admins, who upgrade with a click. The version shows on the website.


