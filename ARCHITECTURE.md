# Architecture

How ChatGameLab is built: the bridge between the spec (`docs/chatgamelab.typ`)
and the code. The engine has its own: `go/engine/ARCHITECTURE.md`.

## Baseline

All code must conform to the built-in `brokkr` linters (`brokkr lint`).
That floor is enforced automatically.

## Project rules

### The secure core decides who may see and change what (#344)

- **Layers.** schemaf establishes who the caller is; the core (`go/core`)
  decides what they may see and change; everything else consumes the core.
- **The caller travels in the ctx.** schemaf's `OnRequest` hook runs
  `core.Resolve` once per request; it builds the caller from the hook's
  `*api.Admission`, the only way to one. Every core function works for the
  caller in its ctx; no code hands a caller around. Handlers pass `ctx` and
  decide nothing. Being the one entry of every route, `Resolve` also marks
  the account's day as active (see the usage page below).
- **The rules are one table.** `go/core/internal/rules/rules.go`: per role,
  grouped by context, one grant per line as `{Action, Entity, Relation}`. Not
  listed means refused; admin is no exception. Code never checks a role.
- **Contexts are the caller's situation**: always, in or outside a workshop,
  the workshop's settings, still registering, and a suspended organisation
  (its members' only context, so only its grants hold). A grant holds
  in one context; a caller holds the grants of every context they are in.
- **Entities split into sections where visibility differs** (`GameCard`,
  `GameContent`, `GameSettings`). No field is in two sections. A loaded entity
  is its base section; others unlock with `AsX()`, a check of flags the query
  computed, no further lookup.
- **List and Read are separate rights.** Listing may be narrower than reading.
  A `Via` relation (a share link, a session id) opens one entity and is never
  listable.
- **Gates join table and SQL.** `go/core/gates.go` turns grants into a query's
  parameters, one line per grant; each relation is one SQL fragment, written
  once, switched on by its flag. `gates_test.go` fails when the table grants a
  relation no gate opens.
- **Wishes only narrow.** Filters, search, sorting and paging come from the
  caller and narrow what the gates let through. An unknown wish is refused.
- **Every list is one contract.** A list (`core.Lister`: its `ListSpec` and
  its one query) answers a `core.ListQuery` with a `core.Page`, through
  `core.List`, which refuses an unknown wish, naming the known ones. Every
  list endpoint embeds `ListParams` and answers `Page[XView]`; its filters
  and orders are enums in the API, so the generated clients carry them.
- **Rights come with the item.** What the caller may do with an item is a
  `may*` flag on it, computed by the gate the action checks; clients read the
  flags and work out no right themselves.
- **The API owns the wire format.** `go/api/wire` converts the core's types
  into JSON, through their public getters and unlocked sections only. A view
  is flat; `hasX` says which sections it holds.
- **Database access.** Queries live in `go/db/queries/`, the core's as
  `v2_*.sql`. Only the core reads them, through `core/internal/store`.
  Hand-written files in `go/db` are v1; an entity is ported when its file is
  gone.
- **Legacy bridge.** `core.LegacyCaller` and its siblings hand v1 code the
  caller as `obj.User`. Each call marks code not yet ported.
- **Readability over performance.** The core is the code people review for
  rights; it is written to be read.

### Embedding plays in the platform's frame (#340)

- **One frame for every host.** An embedded game is the playback-engine in an
  iframe on the host page; the host page never reaches into it, so it never
  reads a player's conversation. A host styles it through the handed-over
  CSS contract (`docs/embedding.md`).
- **The core decides who may frame it.** The playback-engine page's
  `Content-Security-Policy` comes from `core.EmbedFraming`: `frame-ancestors`
  is `'self'`, or the site of the embed link's verified page on any port
  (`scheme://host:*`) once an admin approved it (the only embedding there
  is); framed elsewhere, `img-src` and `font-src` keep handed-over CSS to the
  platform, `data:` and the verified site. An approval holds for the site:
  only a change of scheme or host withdraws it.
- **The host's yes is an access decision**, so the core asks it
  (`core.EmbedPlay`): it posts to the callback in its own records, follows no
  redirect and gives up after a few seconds.

### Notifications are rules over current data (#578)

- **The facts stay where they are.** A notification type is a rule in the
  core (`core/notification.go`) that reads the current data and compares it
  with the user's last acknowledgement of that type; the database holds
  only that acknowledgement (per user, type and optional subject). Without
  one, the start is the user's role's creation.
- **A type is held through the grant that opens its target**: new
  organisations through listing every organisation, waiting pages through
  approving them, an organisation's page decisions through listing its
  page. The grant table stays as it is.
- **Acknowledging names how far**: an entry carries the time of its newest
  fact, and acknowledging stores that time (at most now), so a fact that
  arrives meanwhile stays news. Acknowledging never moves back.
- **The web app polls**: on load, every minute while the tab is visible and
  after an acknowledgement. The bell renders the server's codes and counts
  as i18n texts.

### Usage is two tables that outlive what they count (#502)

- **`play` counts playing, `usage` counts paying.** `play` has one row per
  session started: start time, game, the organisation and workshop it was
  played in, the link it came through, its turns. `usage` has what a share
  paid, per model: a session's total under the day it started (purpose
  `play`), and everything outside sessions summed per day (purpose `edit`).
  Both hold counts and ids of things only, apart from every account, name
  and text.
- **They hold plain ids.** Game, workshop, organisation and link are ids
  without a foreign key, so the rows stay when those are deleted. Key and
  share are foreign keys: both are deleted softly (`deleted_at`; a key's
  secret is wiped, a deleted account's keys lose owner and name), so usage
  always leads to a share and its key.
- **Every payer is a share.** The payer chain (`core/payer.go`) answers
  with a share for every source, the site's free use included (a share with
  `site`, set by the admin's choice of key). A session holds the share that
  pays it now; resuming on another payer sets it anew.
- **The engine reports totals, the store keeps differences.** A session's
  usage is the engine's running total per model, priced and classed by the
  engine's model table. With every saved state the session store
  (`core/internal/sessionstore`) writes the row of the share paying now as
  that total less what the session's other shares hold, so a session that
  changed its payer counts once. Editing reports once per call
  (`Payer.RecordUsage`) and adds to the day's row. Writing usage never stops
  a session or a call: a failed write is logged, and the next save holds the
  totals again.
- **One query sums both** (`core.Usage`, `GET /api/usage`). The gate opens
  everything for `{Read, Usage, Everywhere}`, what the caller's own keys
  paid for `{Read, Usage, PaidByOwnKey}`, what was played in the caller's
  organisation for `{Read, Usage, OfOwnOrganisation}` and what the shares of
  that organisation paid for `{Read, Usage, PaidByOwnOrganisation}`; the
  caller's wishes (time span, purpose, key, share, organisation, workshop,
  game, link) only narrow, and the groupings split the sum. Sessions and
  turns are counted once per group, whichever models a session used.
- **A key shows to whoever may know it.** The query decides per row of
  usage whether its key shows: to the admin, to its owner, to the
  organisation its share belongs to, and as the site's key where it paid in
  the caller's organisation. Usage of any other key is summed under a key
  and share without id, without its platform, model and paying
  organisation, and a wish for a key, a share or a paying organisation finds
  only keys that show.
- **The query names what it groups by.** Beside the id of an organisation,
  workshop, game or key, a row carries its name and whether it is deleted.
  The names come through the gates that open the entries' cards, so a row
  names what the caller may read anyway; a key is named to whoever sees all
  usage, to its owner and to the organisation it is shared with.
- **Euros are worked out when asked.** The tables hold US dollars. The query
  sums per month and turns each month's dollars into euros at that month's
  exchange rate (`engine/published`), then adds the months up; the answer
  names the oldest day a rate it used is of.

### A payer's caveats are the common minimum of its limits (#506)

- **Limits and preferences are two things.** A limit caps what a payer pays
  for: the tiers it allows and whether images and audio are allowed. A
  preference only says which tier to start at. Limits come from the key's
  budget state, from the share (`game_share.ai_quality_tier`, an
  organisation's and the site's `free_use_ai_quality_tier`, each a cap: every
  tier up to it) and from the current workshop (`allowed_tiers`,
  `allows_images`, `allows_audio`, on whichever key pays). The preferences
  are the site default, the workshop's tier and the person's own tier, the
  most specific winning. Players are not asked before a game starts.
- **The caveats are the common minimum** (`core.OfferFor`): every tier and
  the platform's toggles, narrowed by each limit. Limits without a common
  tier make no offer, and so does a spent budget; the payer chain then goes
  on to the next payer. A genre that needs a toggle the caveats leave out
  goes to the next payer as well.
- **A budget is a limit on a key, computed, never stored.** A key holds two
  optional amounts in whole euros a month (Europe/Berlin), the second above
  the first (`core.Budget.check`, and a check constraint): from the first it
  plays economically (economy tier, text only), from the second it pays
  nothing that month. Its state is worked out from what it paid this month
  (`usage`, all shares and purposes, a session under its start day) each
  time it is asked; the sum is the core's own, ungated, and reaches no
  endpoint. The key's card shows its spending through the gated usage query.
- **Checked before each turn** (`session.BeforeTurn`): the platform builds
  the payers anew before each typed input, on connecting and in the live
  socket's guard, and adapts the running session to the first that can pay;
  a begun turn finishes. With no payer the turn is refused and the session
  stays resumable.
- **The owner is told, the player is not.** The bell's `keyEconomical` and
  `keySpent` are rules over the current state, one entry per key. Where a
  game is played (starting, resuming, before a turn) the platform hands the
  payers to `core.NoteBudgets`, which mails the owner once per state and
  month (`api_key.budget_mailed_*`), in the owner's language; a list of
  games mails nothing. Players learn only that features went away
  (`features_reduced`), that the game runs at a lower tier
  (`tier_lowered`), or that no key pays.

### The usage page is one view with a scope (#504, #505, #541)

- **One page, four scopes.** `/usage` (`features/usage`) shows usage for a
  key, an organisation, a workshop (named in the address) or the whole site.
  A scope is a filter of the usage query and the groupings its sum splits
  into (`lib/scope.ts`); an organisation has two parts, play in it and what
  its keys paid outside it (`outsideInstitutionId`).
- **The page asks, the core decides.** Every sum, every level opened and
  every split by class of model is one call of the usage query with the
  scope's filter, the month and one grouping. The page shows the rows it
  gets as they come, and a scope the caller may not see answers empty. The links to the page follow the server's `mayReadUsage` on
  an organisation and a workshop.
- **What lies in an area is a second query.** `GET /api/usage/counts` and
  `GET /api/usage/people` (`core/activity.go`) count and list the persons,
  workshops, games and organisations of the whole site, an organisation or
  a workshop for a period; a key's scope has no area. The gate is
  `{Read, Activity}`: everywhere for the admin, the members of and guests in
  the own organisation for head and staff. A caller who may not read the
  area gets no counts, and the page leaves the block out.
- **Activity is marked in `core.Resolve`.** Once the caller is resolved, the
  core marks today (UTC, as `usage.day`) for the caller's account in
  `account_activity`, one row per account and day, gone with the account,
  where the caller holds `{Create, Activity, Own}`: every role but a
  guest's. Activity counts from `system_settings.activity_since`, the day
  the table was made. An in-memory map of each account's last marked day
  keeps it to one `INSERT … ON CONFLICT DO NOTHING` per account and day; a
  restart or a second instance only writes one insert more. `play` keeps no
  account: sessions and costs stay anonymous.

### Feedback outlives the session

- A response to a form belongs to that form, not to the session, game or account it came
  from: it keeps what it needs of them as a copy, and goes only with its form
  or by its readers' hand.
- A session's id can open the session, so it never leaves the core with a
  response; readers get a hash of it.
- A shared session's transcript and log come from the server, never from a
  client. A session that cannot be loaded is not shared, and the player is
  told: consent given is never dropped silently.
- A debug snapshot is a response without a form: one per session, beside the
  response to its form, in the same table. It always holds transcript and log,
  and goes only by an admin's hand: without a form it is no organisation's. Its
  id is its own, since the player pastes it into messages.
- The form is the web app's. On the play page it lies over the
  playback-engine's frame; an embedded game loads it into its own frame, as a
  page of its own. Either holds the game meanwhile
  (`go/engine/ARCHITECTURE.md`).

### Insights are part of playing (#455)

- **Every player has them.** Insights (spec: Insights) show the workings of
  a session to whoever plays it, on the platform as on the standalone
  server, at every screen width. They are the transparency the platform
  teaches with.
- **The secure core decides who sees them.** Inspecting a session is playing
  it and reading its game's content; the session guard (`core.OpenSession`
  with `InspectSession`) checks both. Insights show in production as in dev
  mode.
- **Changing what a session runs on is playing it.** Any player of the
  session edits its prompts (`core.OpenSession` with `PlaySession`). Its
  guardrail only staff and heads edit, in their own session
  (`core.MayEditGuardrail`); the guardrail's route hands the page that right
  as `mayEdit`, and the edit route checks it again.
- **Text length and style belong to the player.** They are stored on the
  account, a guest's too, and only the player changes them
  (`TextPreference` in the grant table): on the start panel, or during
  play, where the engine's change is kept as the preference. A new session
  takes, for each of the two, the player's own, then the embedding page's,
  then the workshop's default (for an embed, the game's workshop), then
  Normal.
- **Adapting the prompts before a session starts** is for admins, heads and
  staff (`core.MayPresetPrompts`): a game's view says so as
  `mayPresetPrompts`, the portal's play page then offers its advanced
  settings beside starting and continuing, and the session's creation
  refuses adapted prompts to anyone else.

### The API client carries calls through a lost connection (#627)

- **schemaf's generated client owns the connection.** It holds a call while
  the server is away and sends it again, a write under one idempotency key,
  so the server runs it once. Every call goes through it, file uploads and
  downloads included (`clientFetch`); nothing in the web app calls `fetch`.
- **TanStack Query neither retries nor pauses for the network.** It repeats a
  query once after a server error, and never a mutation: a repeat would be a
  new call with a new key.
- **One overlay follows the connection's state**, a modal `<dialog>`, so the
  browser itself freezes the page behind it, the game's frame included, and
  the page stays mounted.
- **Stored answers live in the server's memory**: a write interrupted by a
  restart may run again.
- **What still fails is typed** (`ApiError`, `ServerError`,
  `ConnectionLostError`); `errorCodeOf` is the one place that turns it into
  the code whose text the user reads.

### Node-built code is built where Go compiles it (#652)

- **Node-built code that Go embeds is frontend code.** The playback-engine's
  sources live in `frontend/engine/`, with the frontend's packages and
  lockfile. `build:go` in `frontend/package.json` bundles them into
  `go/engine/web/dist`, which Go embeds and serves; the folder is gitignored.
- **schemaf builds it before Go compiles**: in `./schemaf.sh dev`, `test`, the
  app's subcommands and the release image. CI builds it before every job that
  compiles Go, and the engine's Makefile before every target that does.
