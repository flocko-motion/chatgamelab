# Engine architecture

ChatGameLab's game engine: a Go module that runs one AI-driven game session,
embedded in the platform or served on its own. The platform owns accounts,
workshops, sharing and authoring; the engine owns everything from a resolved
session spec onwards.

This document sits between the spec and the code. The spec
(`docs/chatgamelab.typ`) says what the platform does; this outlines how the
engine is built to do it; the code holds the details.

## Two layers: blocks and genres

The engine is a **generic game engine**: a pipeline of blocks. A block is one
mechanism: it knows its own inputs, outputs, calls and state, the player and
the game's own messages, and nothing of the blocks around it or of the genre
they make. A **genre** is one use of the blocks, wired by hand into a kind of
game. Turns, the opening, Outline then Expand, the player
reading while the next call waits: these are patterns of a genre, Adventure,
built on blocks that know none of them.

| Layer | Its words | Lives in |
| --- | --- | --- |
| Blocks | player, the player's input, the game's own message, call, reply, exchange, transcript, continuation, seat (a block's place in a shared thread's order of calls), context window, spoken, failure output, switch | `internal/blocks`, `internal/adapters` |
| Genres | turn, opening, Outline, Expand, Rephrase, narration, the story | `internal/genre` |

- **A block's rules are stated in its own words.** A rule that needs a
  genre's word belongs to the genre: in its wiring, its prompts, or a
  parameter it passes the block.
- **A block's description names no genre.** What a genre does with a block,
  its prompts, its wiring, the parameters it sets, is told under that genre.
- **A block depends on no other block**: it never asks which blocks share its
  thread, which seat is last, or what follows its output.

## Blocks

The engine ships a library of **building blocks**, each wrapping one mechanism
and configured by prompt into whatever role a genre needs:

| Block | Mechanism | Roles |
| --- | --- | --- |
| **Tool call** | one single-shot call, text in; text out, or with a schema JSON whose fields wires take | rephrase, condense, translate, describe a voice |
| **Tool call on a stream** | a tool call on streamed text: an injected indicator finds the spans to process, each goes to one call, and the answer replaces exactly that span; the rest passes on at once, in order. Its own memory, empty at the start, answers a span it has answered before | the live characters' sounds in the game's language |
| **Tool call that takes audio** | one clip of speech in, a structured result out | rephrase of a spoken action, hearing the player's words |
| **Threaded call** | a call on a continuing conversation, spoken while narration is on; its message is its prompt, or, when it answers, the player's input; a cue on its opening input goes once, as the game's own message | Expand, sharing Outline's thread, and narration; NPC-Rounds' character |
| **Threaded call with a structured result** | a threaded call whose reply is JSON of a schema | Outline: its outline, image prompt and status |
| **Image generation** | prompt in, image out | scene illustration |
| **Gallery image** | a picture it is given, out once; the image generation's output and gate cycle, with no call | the NPC genres' picture |
| **Live session** | a long-lived, full-duplex speech-to-speech connection; the character's words stream out, each utterance closed | NPC-Live's conversation |
| **Observer** | reads a live conversation's transcript, both sides with their timing, and directs it, on a log of its own | NPC-Live's director |

A new short transformation is a prompt on an existing block, which keeps the
library small. Player inputs are source nodes and outputs are sink blocks
without a model call, one node per stream, so a genre's event schema reads
straight off its graph.

## Wiring

A genre is **Go code that wires blocks together**: a small, fixed, compiled-in
set, written by hand.

- **Ports are typed by the data they carry**, and the compiler checks every
  edge.
- **The wiring defines the transport.** Streamed text is a port kind of its
  own, apart from whole text: a block taking whole text waits for the whole, a
  block taking the stream gets each piece. Adventure's Expand streams the
  player's text, so the prose appears as it is written; while narration is on
  its turns are spoken, and the audio reaches the player beside the text, as
  it comes. A spoken reply's first frame is the discard: the reply before is
  read on until then, and stops where the new voice starts.
- **A wire can take one field of a structured reply** (`ConnectField`): a
  tool call with a schema answers JSON, and each wire from it names the field
  it carries, a text as it is, a tree as JSON, so one reply feeds several
  blocks, each its part. A field the schema lacks fails where the graph is
  built; the drawing labels the wire with its field.
- **Fan-out** gives each consumer its own stream; **a cycle is a back edge**
  like any other. NPC-Live's observer loop is one.
- **A per-genre test checks completeness**: every required input and output is
  wired, and every block is reachable from an input.
- **A failure is a block's, never a turn's.** Every block that makes a model
  call has a failure output: after its retries, a failed call sends the input
  it was given there, and nothing on its normal outputs; on a shared thread it
  hands the thread's turn on. The genre wires each failure output to an error
  sink built with a code, which tells the player and lets the game go on, or
  to the problem sink, which ends the session. Before the game, what a failed
  call leads to depends on what its result is to the game: substance, which
  the game is made of, ends the start; texture, which only adds fidelity (every
  voice step), falls back and the game plays on. A texture call is `Optional`:
  its failure is journalled as a warning and needs no wire, or goes straight
  into the block that falls back, so it stops waiting. The completeness check
  refuses any other failure output left unwired. The provider's
  reason stays on the block's state report, for the graph view, which draws
  failure edges apart as a pale red line. The tool call on a stream keeps its
  stream going instead: a span whose call fails, or does not answer in time,
  passes on as it came, so it has no failure output.
- A handful of genres justify neither a DSL nor a generic scheduler, so the
  graph stays Go and keeps its type safety.

### Prompts and the guardrail

What the blocks run on is text the genre gives them, and it may change while
the game runs.

- **Every genre prompt belongs to the blocks that run on it.** The wiring
  says, per prompt, which blocks those are and how a changed text reaches
  them; a test fails for a prompt without one. A block reads its text at each
  call, so a change applies from its next call, and a call under way keeps
  the text it began with. An edited prompt is filled like the genre's own,
  templates included.
- **The guardrail is one session-wide value**, the session's youth-protection
  rule. It is no input and no part of the drawing: each block that keeps to
  it reads it when it calls and words it its own way, as the genre says. The
  wiring lists those blocks and how a changed guardrail reaches them.
- **A change during play acts from now on.** What was done stays: work done
  once, such as preparation, is not made again, and a live conversation
  keeps the guardrail it opened with; the next one takes the new.

- **Text length and language style are part of the prompts.** Every genre
  prompt is a template filled with the session's length and style: the length
  sets how many words, the style adds its line, and calls on a long
  thread carry a short reminder of it. A change during play fills the prompts
  anew and reaches the blocks as an edited prompt does; an open live
  conversation is told of it in a direction. A prompt the player edited keeps
  the player's words.

### Init, gate, loop

A genre's graph is **P-shaped**: an init stem that runs once, a **gate**, and
the loop. The gate waits for the blocks wired into it to report
working-then-ready and sends the cue that opens the game. What gates is a
wiring decision: NPC-Live gates on the game's picture and releases the player's
voice with the gate; Adventure gates on its preparation and releases the
player's input once the opening's prose is done; NPC-Rounds gates on the
picture, and its cue has the character speak first.

Every block reports its state changes, and every report reaches the client,
which draws the wiring once and then tracks phases. That drawing, with the
details of a selected block or wire beside it, is **insights**: what each
block is doing, what it has carried and spent, and, for a block on a thread,
how full the thread is.

Insights are a lab as well as a view. A block's details list the genre
prompts it runs on, a block on a thread its thread's too, each with its
text now and the genre's own; any player changes one there, and the blocks
that run on it take the new text from their next call. The session's
guardrail has a tab of its own, as it belongs to no block: the text the
blocks keep to now, the one resolved, where it came from, the blocks that
keep to it and how often each threaded block repeats it. Whoever serves the
engine says whether the reader may change it (`mayEdit`); a server without
roles lets everyone.

The drawing is placed by hand. Each genre keeps a layout beside its wiring
(`adventure_layout.go`, `npclive_layout.go`) that gives every block its place,
in a reading order a person chose; the topology carries the places, and a test
fails when a block has none. On a dev server the blocks can be dragged
anywhere and the layout copied back as Go source. Failure sinks (role `failure`: only
failures reach them) and the wires to them are left out of the drawing; any
block can fail, and drawing every failure buries the flow of a turn. Outputs (role `sink`)
are drawn as small symbols hanging off the block that feeds them, the way a
circuit diagram draws ground, so they need no place in the layout.

A dev server's page also records its session from before the live
connection opens, the last frames both ways and every change of phase,
connection and notice, and keeps trying to reach the debug relay
(`cmd/debug-relay`) on this machine, through which Claude reads a stuck
session as it stands and runs code in the page.

Every session keeps a **journal** (`ports.Journal`), the engine's own record
of what happened: block phases and failed calls, the live conversation's
life (invited, opened, closed with the provider's reason, how it ended),
pages attaching and leaving, problems at level warning or error. Blocks that
note into it get it from the graph at Start (`ports.Journaling`). Each entry
is stored with the session, as a `journal` event beside its history, and a
resumed session takes the journal back, so a session reported broken can be
read back whole. The latest 2000 entries are served at `/journal` and each new
one arrives as a `journal` event on a channel of its own, which drops rather
than waits: a reloaded page and the debug relay both see what came before,
and Insights shows the problems.

Every session also runs a **recorder**, which keeps one ordered timeline of
what crosses the wires and what passes between blocks and models: text whole,
no audio. It listens at the graph and the adapter slots, so no block knows of
it, and its lines are stored with the session.

**`Session.Report` answers a session as two texts**: the transcript, what the
player saw, and the log, the timeline headed by the debug details. Neither
holds a whole key or the session's ID, which would let its reader play on; a
hash (`PublicSessionID`) names the session. The log holds the game's prompts,
so the engine has no route to it: whoever embeds the engine decides who
reads. The platform has one on a dev server only, which the debug relay reads
as `/log` and `/transcript`.

## Genres

A **genre** is what a game stores: a container of two **halves**, its
subgenres, named `<genre>-live` and `<genre>-rounds`. Both halves play the same
game and only read it differently, so the editor shows the genre's fields, the
same for both. A half is what the engine wires: each subgenre is one wiring,
with its own needs and its own prompts. A genre may have a single half.

| Genre | Live | Rounds |
| --- | --- | --- |
| `adventure` | — | `adventure-rounds`: Adventure |
| `npc` | `npc-live`: NPC-Live | `npc-rounds`: NPC-Rounds |
| `discussion` | `discussion-live`: two live characters | — |

- **The half is picked at launch** (`PickSubgenre`), from the halves whose
  needs an offer meets: the one that fits, where one does; the player's mode,
  `live` or `rounds`, where both do. A mode is a wish, never a lock, so a mode
  that does not fit gives way to the half that does. Both fitting and no mode
  plays the genre's first half, live; none fitting is refused with `genre`.
  The platform may name halves it switched off, which are left out; a genre
  with every half off is refused with `switched_off`.
- **A half may declare extras** (`Subgenre.extras`), such as one being tried
  out: a name and whether it is on by default. Halves and extras alike are
  switches the platform sets (`Switches`), and it stores only those it set.
  The extras on when a session starts are stored in its spec and stay.
- **The half is fixed for the session**: the spec stores it, and a resumed
  session plays it again. A spec whose genre is a half's name plays that half
  (`npc-live`); a former genre's name stands for its genre (`npc-duo` for
  `discussion`), as in a game file (`GenreNamed`).

### Adventure

`adventure-rounds`, the only half of `adventure`.

**Rephrase → outline → expand**, because a single-shot "what happens next" call
is too willing to do what the player asked. Rephrase turns the input into third
person with an uncertain outcome; Outline models a plausible world reacting to
it; Expand turns the outline into prose.

- **Preparation** runs two tool calls in parallel before the gate opens:
  condensing a scenario over 500 characters, and adapting the image style to
  the youth-protection rule. Both are skipped when no offer allows pictures;
  either failing ends the start. Their results are kept, so a resumed session
  never makes them again.
- **The status fields' labels** come from a third tool call before the gate,
  for a game with status fields in a session with a language: it answers one
  label per field in the player's language, and a name already in it stays
  as it is. The labels are for the player's eyes only; the prompts, the
  stored status and the theme's emojis keep the game's own names. The reply
  is kept, so a resumed session never asks again, and reaches the page on
  the `labels` stream; like the other two, a failed call ends the start.
- **The world has the initiative.** The gate sends the Initialization Prompt
  straight to Outline, skipping Rephrase, and the opening runs through Outline
  and Expand into narration, a picture and the initial status. The opening's
  dice are rolled at launch and stored with the spec.
- **The picture prompt** is built without a model call from one reply's image
  prompt and outline, the game's description, the condensed or full scenario
  and the adapted style, inside the scene frame.
- **The player types or speaks**, on two inputs always wired. A typed line
  goes to Rephrase, and at once to the player's line on the `said` stream. A
  spoken clip goes to Rephrase's spoken twin on the hearing model, whose reply
  is a schema the genre owns: what was heard, the player's words verbatim in
  their language, for the player's line, and the action, rephrased as
  Rephrase does, for Outline. The `said` stream is kept in the history like
  the prose, so a reload replays both speakers.
- **The story thread** is one thread that Outline and Expand share, Outline
  in the first seat and Expand in the second, so the next turn's Outline
  waits for Expand. Its System Message is the game engine prompt, the
  scenario, how the game starts, and the youth-protection rule; the opening
  carries the rule always. Outline's schema is the outline, the image prompt
  and the status, one property per status field of the session, every one in
  every reply. Expand's replies are tidied: prose taken out of JSON, a JSON
  block cut off its end, markdown emphasis dropped. Its summary request, one
  of the genre's prompts, asks for the story so far: the world and its places, the characters and their
  state, what the player holds, open threads and promises, the tone.
- **A failed call during play** costs the turn: Rephrase, Outline and Expand
  lead to the `turn_failed` error sink, the picture to `image_failed`. A clip
  of which nothing came through, the spoken Rephrase failing or hearing no
  words, leads to `voice_failed` and starts no turn.

```mermaid
graph TB
    TYPED["Player input text"]
    SPOKEN["Player input audio
    (one clip per press)"]
    PREPROCESS(["Rephrase
    (tooling model)"])
    HEAR(["Rephrase audio
    (hearing model, takes audio)"])
    SAID(("Player's line
    (said)"))

    TYPED --> PREPROCESS
    TYPED --> SAID
    SPOKEN --> HEAR
    HEAR -- heard --> SAID

    OUTLINE(["Outline
    (story model — starts/continues the thread)"])
    PREPROCESS --> OUTLINE
    HEAR -- action --> OUTLINE

    OUTTEXT["outline text"]
    PROPS["properties map"]
    IMGPROMPT["image prompt"]
    OUTLINE --> OUTTEXT
    OUTLINE --> PROPS
    OUTLINE --> IMGPROMPT

    EXPAND(["Expand
    (story model — same thread,
    spoken while narration is on)"])
    IMAGE(["Image
    (image model, optional)"])
    VETO(["Veto / fact-check
    (deferred)"])

    OUTTEXT --> EXPAND
    IMGPROMPT --> IMAGE
    OUTTEXT -.-> VETO

    OUT(("Turn output"))
    EXPAND -- text --> OUT
    EXPAND -. "audio (optional)" .-> OUT
    IMAGE --> OUT
    PROPS --> OUT
```

Both inputs, the image and Expand's audio are always wired. The session's
`images` toggle switches the image block on and off; `audio-in` switches the
spoken Rephrase, so speech is refused while it is off, though a clip already
sent is heard; `audio-out` has Expand's turns spoken, and the story thread runs
on the tier's speech model meanwhile, so the model that writes the prose
speaks it.

### NPC-Live

`npc-live`, the live half of `npc`.

The game's picture from the gallery is shown and gates the conversation:
nothing is painted, so the conversation starts at once. Beside it, a tool call
writes the character's first words from the scenario and how the game begins;
the gate waits for them too, and the live session says them through its speech
input as soon as the conversation starts, after the opening instruction. An
instruction alone waits for the model's turn, and the character is to speak
first. A greeting that fails is a problem, here and in Discussion: the game
does not start without its first words. The loop is currently a
single live session, keeping the player's voice and the reply directly
connected.

The transcript names the character's sounds in English, in square brackets
(`[laugh]`), whatever language it speaks. In a game in another language, a
tool call on a stream between the live session and the page names each sound
in the game's language (`[lacht]`), from the tooling model, once per sound and
game; the voice never waits for it. The director, the conversation's memory
and Insights read the transcript, with the provider's English.

The player speaks, or types a line. A typed line goes into the conversation
as GPT-Live's typed input, a note in its thinking that the character answers
aloud, and joins the transcript as the player's. Thinking does not stop
speech under way, so a line typed while the character speaks is followed by a
fixed instruction to stop and answer it; the player's words never go into an
instruction. The live session hands the
player's words to `said`, on a port of their own: spoken ones as they are
transcribed, a typed one whole. GPT-Live marks no end of the player's line,
so the session closes it when the character speaks, the player types, or the
conversation ends.

Control comes from the side: an **observer**, shown as the director, reads
the conversation and steps in only in an emergency: the conversation dies,
leaves its track, or the character drops its role. While it runs, the
director listens and does nothing. It fits any live pipeline.

- **It reads both sides.** The live session hands it the transcript of the
  player and the character, each fragment with the provider's timestamps.
- **It reads in flushes.** Fragments collect in a pool. On a fixed beat, three
  seconds by default, so it reads exchanges rather than scraps, everything that arrived more than one beat ago leaves the
  pool, sorted by the provider's timestamps, with neighbouring fragments of one
  speaker joined into a line. While the observer is busy, lines collect; when
  it is free, it reads all of them at once. A flush may end mid-sentence: the
  next one carries on, and the observer can act before a sentence ends. A
  fragment that arrives after later ones have left is sent with the next
  flush, marked as belonging earlier, and counted.
- **It notices silence.** While nobody speaks, once the conversation has
  begun, a notice joins the lines after two seconds: how long nobody has
  spoken, and how long ago each side last did. Each further notice waits
  twice as long, until someone speaks. The observer judges from it: the
  player spoke last and nothing followed, or both are quiet, or the
  character spoke last and the player is thinking.
  For a patient player, each notice adds that their long pauses are normal
  and need no nudge. The session makes the player patient while the page
  reports push-to-talk on its socket. The microphone itself is gated in the
  browser: the connection stays open, and it sends silence while the button
  is up.
- **It stands down for a gone player.** A player who has said nothing for as
  long as the live session waits before letting a silent conversation go (a
  minute by default), counted from their last words or from the opening, may
  be gone. The observer stops nudging: no notices, no calls, nothing sent. The
  conversation falls quiet, and the live session's idle close pauses the game.
  The player's next words end it.
- **It thinks aloud and directs by prefix.** It runs on the tier's tooling
  model at low reasoning effort, one call at a time, on a log of its own:
  the transcript, the notices, what the player injected and its own earlier
  replies, the newest kept when the log grows long, because a character
  softens across several exchanges. What it writes is its monologue, kept on
  the log and shown in insights. A line starting `[DIRECTION]` is a
  direction, passed to the live session as an instruction; `[BACKGROUND]` is
  a thought of the character's own. Background is its usual means: it never
  interrupts. A direction interrupts and stays in force, so it is rare: held
  until both sides have paused (1.5 s by default), never sent again with the
  same aim, the next one waiting until the character has answered, and at
  most two in a row. A player's unfinished sentence is held back until it
  ends or they pause.
- **It injects three kinds**, on an edge of their own: a *direction*, an
  instruction the character follows, which may interrupt it; *background*,
  knowledge the character may use without saying it now; and *speech*, a line
  the character says in its own words. On GPT-Live they are the session's
  instructions, thinking and commentary, each up to 500 tokens.
- **It answers the character's requests.** A live model hands over what it
  cannot say at once and waits: a *request*, on a port of its own (GPT-Live's
  delegation, a word that stays in the adapter). A request does not say what
  it is about, and can come before the player's words are transcribed. So the
  observer lets the transcript settle for a moment, then works the answer out
  from the conversation in a call of its own, beside the beat. The answer is a
  speech that quotes the request's id. The model writes notes first: the
  language, what the character keeps back, the calculation. Only what it
  marks as the answer is sent, so the notes never reach the player.
  Meanwhile the watch holds back, as what it sends could contradict the
  answer; a rules reminder still goes in.
- **A request never stalls the conversation.** Unanswered after seven
  seconds, or at once where nothing is wired to answer, as in NPC-Duo, the
  live session answers it itself: the character says it cannot find that out
  and carries on. That too is speech, as background would not be said, and
  the character waits to speak. The live session sends each request again
  once it is settled, with the answer, who gave it and the wait.
- **It carries the rules where a call cannot.** In Adventure the
  youth-protection rule goes with each call; a live conversation has no
  calls to attach it to, so the director does it: when it marks the rules
  at risk (`[RULES]`), the observer sends the platform's rule whole to the
  character as background, its own knowledge, which does not interrupt it,
  at most once every two minutes. It never words such a correction itself:
  the live model keeps rules as well as the director would; it only needs
  them brought back to mind.
- **Its system message** is the genre's observer prompt, the platform's
  guardrail and the designer's scenario, each labelled by its author.
- **A player can inject by hand.** In insights, the observer takes text typed
  by the player, of any of the three kinds, sent straight to the live session
  and into the observer's pool, marked as the player's, so the observer sees
  it. The guardrail keeps its own channel, so an injection adds to it and
  never replaces it.
- **Insights shows where it stands**, read again every second while it is
  selected: whether it is thinking and for how long, how long ago each side
  spoke, what waits in the pool and for the model, directions in a row, its
  figures (fragments, beats, lines, late fragments and how late, notices,
  calls and their time, what it sent and dropped, requests), and its log. A
  request is one entry there: what the player last said, the answer, who gave
  it and how long the character waited. The beat can
  be changed during play on a dev server.

The scenario and the guardrail reach the model through separate channels of the
live session, so designer text and the platform's constraint stay apart.

### NPC-Rounds

`npc-rounds`, the rounds half of `npc`: the character in turns, the chatbot.
It reads the same game as NPC-Live: the scenario, the game start, the voice
style and the cover.

- **The game's picture shows first** and gates the game: the gallery image,
  with no `images` toggle and nothing painted.
- **The character speaks first.** The gate's cue, the genre's opening prompt,
  goes to the character's opening input as the game's own message; the
  System Message carries the scenario and how the game begins, so the first
  words are written from them. A resumed session never opens twice.
- **One threaded conversation on the story model**, the character's only seat.
  Its System Message is the character prompt, the scenario and how the game
  begins, both labelled as the author's, the voice style for spoken answers,
  the player's language and the youth-protection rule. The character answers:
  each line the player sends is the call's message, as the player's own.
  Replies are tidied as Expand's are. Its summary request asks for who the
  character is and where it stands, what the player has said and tried, what
  it has conceded and still holds back.
- **The player types or speaks**, on two inputs always wired, as in Adventure:
  a typed line goes to the character and to `said` at once; a spoken clip goes
  to the hearing call, whose reply is the player's words verbatim, for the
  character and for `said`. Nothing heard leads to `voice_failed`.
- **No observer.** The constraints travel with the calls instead: the
  youth-protection rule, worded as in Adventure, and the genre's
  `hold-the-line` prompt, which keeps the character to what its scenario says
  it must not concede, at the character's constraint frequency; the opening
  always carries them.
- **Toggles**: `audio-out` has the answers spoken, the conversation running on
  the tier's speaking model meanwhile, in the character's cast voice;
  `audio-in` switches the hearing call. It needs no toggle.
- **A failed answer** leads to `turn_failed`, and the game goes on.
- **The thread is persisted** like Adventure's story thread: a session resumes
  and reads back its whole conversation, and the thread compacts near its
  model's window.

## AI platforms

The engine publishes a **catalogue** of the AI platforms it runs: what a person
needs to understand when choosing a platform and a tier. Its settings are
written into the engine.

- **A platform** has an id, a name, whether it accepts a user's own API key, and
  four **toggles**, each saying whether a feature exists on it: `images`,
  `audio-out` (narration), `audio-in` (voice input) and `audio-live`
  (full-duplex speech).
- **A half declares the toggles it needs**, so the genres a platform can run
  follow from its toggles: a genre runs where one of its halves does. A live
  half needs `audio-live`; a rounds half needs none. A launch of a half on a
  platform that lacks what it needs is refused.
- **A tier decides quality, never whether a feature exists.** The tiers are
  `low`, `medium` and `high`, labelled Economy, Balanced and High; `max` is
  read as `high`.
- **Each tier lists a model per model type**, with the parameters it is called
  with, such as a picture's size and quality or a voice's name.
  `tooling` and `story` are always listed; each toggle that is on adds one:

| Toggle | Model type | Used by |
| --- | --- | --- |
| — | **tooling** | rephrase, translate, observer, the live characters' sounds |
| — | **story** | Outline and Expand, on one continuing conversation; NPC-Rounds' character |
| `images` | **image** | image generation |
| `audio-out` | **speech** | the story model, speaking: Outline and Expand, or NPC-Rounds' character, while narration is on |
| `audio-in` | **hearing** | the tool call that takes audio: Rephrase of a spoken action, NPC-Rounds' hearing |
| `audio-live` | **live** | the live-session block |

Tiers have capabilities and model choices: a model and its parameters are set
in the tier table. Beside the tiers, each platform has a **model table**,
keyed by model id, saying what each model is: the kinds it takes and makes
(text, audio, image) and its price, dated, with its source; for a story or
speech model also its context window, dated, with its source.
`catalogueProblems` checks that the tables hold together: every model a tier
names is in the model table, takes and makes what its type needs, such as the
hearing model audio, and every story and speech model has a window. A test
runs it on the code's tables.

- **A configurable platform takes the admin's overrides** (`Configurable`,
  OpenAI's): `engine.SetOverrides` gives a tier's task another model, keeping
  the slot's parameters, and replaces a model's entry in the model table or
  adds one; a price read from the price list stays (Usage and cost). Every catalogue read applies them, so a session launched after a
  change runs on it and one already running keeps what it settled on.
  `engine.CheckOverrides` refuses overrides the tables would not hold
  together with, so a model enters a tier only from the model table and
  cannot leave it while a tier runs it. `engine.DefaultPlatforms` is the
  catalogue as the code sets it; the platform stores the overrides and hands
  them over at start and after each change.
- **`engine.ProbeModel`** asks a model whether it answers, with the smallest
  request its type takes, on an offer's key: a word for a tooling or story
  model, the cheapest picture for an image model; other types are not probed
  yet.

- **An offer** is one way a session may run: a platform, a key and the
  **caveats** on using it, named by a unique ID such as the shared key's.
  Everything names an offer by its ID, never by position. Caveats select what
  is allowed and never change a model or a parameter.
- **Caveats** are an allowance, the toggles allowed at each tier the offer may
  be used at, and a default tier and toggles inside it. The allowance alone
  says what a player may wish for.
- **A wish** (`Wish`) is what the player asks for before the game starts, from
  the platform's start panel or an embed's address: a tier, images on or off,
  sound on or off, each optional. On an offer it becomes a preference: the
  offer's default with what the wish names changed.
- **Settling** picks the session's offer, tier and toggles from the offers and
  the preference, or, without one, the default of the first offer that can run
  the genre, at launch. What is settled always meets the genre's needs; a
  session keeps its platform.
- **The preference is the player's wish**: a platform, an offer's ID, a tier
  and toggles. It is persisted with the spec and fitted to the current
  offers on every settle, since a share can change during a game: the same
  offer or another on the same platform, the nearest allowed tier that runs
  the genre, toggles not allowed switched off and those the genre needs
  switched on. A wish outside the caveats is fitted the same way.
- **Adapting** is how the platform changes the offers of a running session,
  before each turn. The same offer and choice change nothing; another one
  settles anew. Toggles the session had that the new settlement leaves out
  are switched off and named in a `features_reduced` error event, and a tier
  below the one the session ran at in a `tier_lowered` event naming both; a
  resumed session reports both against its stored preference the same way.
  The playback-engine tells the player once, in the story, what went:
  pictures, sound or both, or which tier it runs at now. Offers that cannot
  run the game end it with the `genre` problem, told as at start-up;
  the reason goes to the journal.
- **Toggles are switches in a fixed graph.** The settled toggles are their
  starting positions; during play a toggle may go off at any time and on when
  the offer allows it at the session's tier. A block whose toggle is off does
  no work and bills nothing, and what it made before stays.
- **`engine.Validate`** reports a spec's errors and warnings, each with a field
  path. Launch and resume refuse any error; a platform may call it ahead of a
  launch.

The catalogue is exposed as `engine.Platforms()`, as the transport's
`GET platforms`, and printed by `cmd/models`. Beside it, `GET genres` lists each
genre with the toggles it cannot run without at all (those every half needs),
the game fields it reads, whether a half makes a voice of its own, and its
halves: each with its mode, the toggles it needs and its own prompts as
written, for a launch that adapts the chosen half's; and `GET themes` the
playback-engine's looks, for the game editor. The editor shows a genre's
fields and no others: an Adventure reads the scenario, the game start, the
image style, the status fields and the voice style; an NPC the scenario, the
game start, the image style its cover is drawn in, and the voice style.

- **The voice style** is how a game's voice sounds, in the designer's words,
  labelled as theirs. NPC-Live gives it to the character with the scenario;
  an Adventure puts it in the System Message for its spoken turns, where the
  narrator follows it.
- **A genre names the voices it speaks in, its voice slots**, each with the
  block that speaks it (`Graph.Speaks`): Adventure's `narrator`, the NPC
  halves' `character`, Discussion's `a` and `b`. `GET genres` lists them with
  their choices, per half read off its graph (`Subgenre.VoiceSlots`) and per
  genre the halves' together, one slot per name: `male`, `female` and
  `any` for every slot, as each is cast from the speaking model's built-in
  voices; `custom` only where a block that makes a voice feeds the speaker.
  The spec carries the game's choice per slot (`voices`); a slot it names
  nothing for is `any`, and a slot or choice the genre lacks only warns.
- **Each speaking genre casts its voices once, before the gate.** A tool
  call reads the scenario, the voice style and what each slot is, and picks
  the built-in voice that fits best, the game's language first; a gender
  choice narrows the reply's enum to voices of that gender. The voices come
  from the settled platform's catalogue (`Platform.Voices`, per speaking
  model type: GPT-Live's for live, gpt-realtime's for speech; the mock tags
  its own). Adventure's `cast` gives the narrator's voice to Expand, whose
  thread speaks every turn in it (`ThreadTurn.Voice`; gpt-realtime opens a
  fresh session when the voice changes); Discussion's `cast` names both
  characters and casts them; NPC-Live's `voice-brief` casts the character;
  NPC-Rounds' `cast` gives the character's voice to its thread, as
  Adventure's does, and a `custom` choice is cast as `any` there.
  The cast is kept (`Keep`), and the speaker keeps the voice in its state,
  so a resumed session speaks in it from its first word. A speaker wired to
  be given a voice waits a moment for it before its first call or
  conversation, as the browser may outrun preparation. A cast that fails
  leaves each speaker in the voice it is built with, the first of its gender,
  or, for an NPC-Live character left to any or custom, the first that speaks
  the game's language (in Discussion the second's another than the first's): the cast's failure
  is wired into each speaker's voice as none, so the speaker stops waiting.
- **NPC-Live speaks in a voice made from it where the game chose `custom`.**
  With any other choice the `voice` block makes nothing, and the voice the
  brief cast speaks. The author's voice style may
  say anything ("a fantasy troll"), which a provider's safety system refuses
  to make a voice of; a tool call (`voice-brief`) first rewrites it as an
  adult human voice's qualities, with no character, creature or person
  named, and chooses the built-in voice that fits it best. Its `voice` block,
  before the gate, gives the conversation a custom GPT-Live voice made from
  that description (prompt-to-voice), once per key and voice style, kept
  under the author's words: a voice belongs to
  the provider account behind the key, and any game with the same voice
  style on that key reuses it, a copy included. The platform keeps the
  voices (an `engine.VoiceStore` on each offer); the engine asks it first,
  claims making a missing one so a second session waits rather than makes
  another, and records it. Before it makes one it clears room: voices named
  as ours (`cgl:`) that the store no longer knows go first, as nothing can
  use them; then, while ours on the key are at the cap (90, under the
  provider's 100 to an organisation), the one unused longest. A voice the
  account's owner made elsewhere is never deleted; an account full of them
  speaks in the built-in voice. Without a
  voice style, a store or a voice it can make, the built-in voice the brief
  chose speaks, the voice style still in the instructions; the journal says
  which. Without a brief, failed or late, the built-in voice speaks at once
  and nothing is made: the provider gets only the brief's description. The
  brief's failure is wired straight into the `voice` block.
- **A refused voice is replaced by the engine, not the adapter.** A provider
  may no longer have a voice made before. The adapter answers
  `ErrVoiceRefused`, and the conversation opens in the voice the brief cast,
  wired to it as its fallback, then in the one it is built with, then in the
  provider's default. The journal warns with the provider's reason and the
  voice that speaks instead; the log has each request with the voice it
  really asked for.
- **What a voice step carries on after is journalled**, with the reason: an
  error of the store or the provider is never dropped. A sample, which has no
  session, warns in the server's log.
- **Only the player's inputs are sources.** A node with no input that the
  player does not feed, such as the gallery image or the voice, is a block
  like any other, and is drawn as one.
- **The game's settings are inputs, not blocks.** Every field of the game a
  block reads, as its author set it in the editor, is declared on the graph
  (`Graph.Setting`), whether the block gets it through a wire or with its
  configuration; a constant text made from them (`OnceText`) counts as one.
  Each is drawn as a gear above the block that reads it, named by its field,
  and shows its value when picked: the player's inputs are a keyboard or a
  microphone, the author's a gear.

- **`engine.CheckOffer`** asks an offer's provider whether the key works and
  the account behind it can pay, with the smallest call it bills: `1+1=` on
  the lowest tier's tooling model, a fraction of a cent. It tells a rejected
  key, an account with no credit left (`no_credit`) and a provider that does
  not answer or is busy apart. The platform calls it before creating a
  session, when a key is added and when its owner checks it; the mock always
  passes.
- **No credit is no failure that passes.** A provider's refusal for want of
  credit (402, or a 429 naming the credit as used up) is its own error,
  never retried, unlike a rate limit.

Conversation continuity — the thread, the live conversation — is per-block
state, keyed by the block's name. A thread several blocks share is exported
once, under its own name.

### Threads

A threaded call continues a conversation the provider holds: OpenAI's
Responses API names the previous response, Mistral's Conversations API
appends to a stored conversation. The engine keeps the continuation, the
model and offer it was made on, and the whole transcript. A continuation that
cannot be used, on another offer or model, past OpenAI's 30-day retention, or
one the provider no longer knows, gives way to a fresh provider thread seeded
with the transcript, so a session never ends because a provider forgot its
thread.

- **One call at a time**, in seat order: each block that joins a thread takes
  the next seat, and calls when it holds the turn.
- **The System Message is sent once**, as the thread's first message: on
  OpenAI a developer message at the start of the first call's input, since
  OpenAI carries no `instructions` over a previous response while input
  messages are stored; on Mistral the conversation's instructions as it
  starts. A fresh provider thread seeded from the transcript begins with it
  again. The genre writes it. A System Message changed during play, by an
  edited prompt or guardrail, gives way at the next call to a fresh provider
  thread seeded from the transcript and led by the new one.
- **Each call's message is a block's**: the player's input, or the game's own
  message, such as a block's prompt, sent as a developer
  message on OpenAI and as the user's on Mistral.
- **The youth-protection rule travels with the calls**, worded "NARRATION
  RULES must be respected: …": on OpenAI in a developer message of its own,
  right before the call's message, so designer text never shares it; on
  Mistral, which has no developer role, appended to the user message. How
  often a threaded block's calls carry it is its **constraint frequency**,
  from 1, every call, to 10, counted per block from the transcript; the
  System Message and each block's first call always carry it. A spec sets it
  by block name, and it may change during play, stored with the spec.
- **On Mistral**, appending takes neither a model nor instructions, and an
  input may only be a user's or an assistant's message. A conversation stays
  on the model it started with.
- **A stream that breaks partway** is made again from the same continuation,
  as the provider never completed that response; the pieces already sent are
  dropped first. An exhausted retry or a hard failure fails the call, and the
  block's failure edge decides what follows.
- **A block may tidy a finished reply**, with a function the genre sets. A
  reply that changed replaces the open utterance; one with nothing left is
  made again, up to three times.
- **A call may be structured**: the thread adapter takes an optional JSON
  schema, sent in the provider's strict mode, so one thread carries
  structured and plain calls. Every call
  states its format, a plain one as text, so a format never carries over to
  the next call.
- **A plain call may be spoken**: the model says its reply, the transcript
  streams as text and the audio, 24 kHz PCM16, beside it. The reply the
  thread keeps is the transcript, so the transcript stays text. A thread on a
  model that cannot speak answers in text.
- **A thread runs on the model its slot holds.** A switch applies from the
  next call: the continuation made on the other model is dropped, and a fresh
  provider thread is seeded with the transcript, for one uncached call per
  switch.
- **On OpenAI's speaking models**, gpt-realtime, the thread runs over the
  Realtime API's server-side WebSocket. The continuation is the session, held
  open between calls; the session's 60-minute limit, a dropped connection or
  an engine restart reseed a fresh one from the transcript. The System Message
  is the session's instructions; the youth-protection rule and the game's own
  message are system messages, the player's a user message, and a response
  sets no instructions of its own. Realtime has no JSON schema format, so a
  structured call is a forced function call, named after the schema with the
  schema as its parameters, and the caller checks its arguments against the
  schema; a reply not kept is deleted from the session.
- **The thread compacts itself near its model's context window**, right
  after a call whose input passed half the window of the model it ran on,
  whichever block made it. The thread hands the turn on once compaction is
  done, so the next call waits; the block that made the call stays working
  meanwhile and pays for the summary. Input that carried audio, as a Realtime
  session holds spoken replies, is answered by a fresh provider thread seeded
  from the transcript, all text. Input without audio is answered by a
  summary: one plain call on the thread itself sends the summary request, a
  parameter the genre sets, as the game's own message; the reply goes to the
  engine only, and the transcript keeps only the blocks' exchanges. A fresh provider
  thread is then seeded with the System Message, the summary as the game's
  own message, and the last six exchanges word for word. The thread's state
  keeps the whole transcript, the summary and where the exchanges after it
  begin, so every later seed, after a restore or a model switch included,
  starts from the summary; a later compaction folds the summary into a new
  one. A compaction that fails leaves the thread as it was, and it tries
  again after its next call. A thread without a window or a summary request
  never compacts; a live session handles its own context.
- **A block on a thread reports how full it is**: its last call's input, and
  the window of the model it ran on. Insights shows it as a share of the
  window, and offers to **compact on demand**: the block asks its thread to
  summarise at once, between calls, whatever its fill, working meanwhile and
  paying for the summary, so how well a summary keeps a game can be tried at
  any point.

### A structured result

A structured call's schema is a call parameter the genre sets, which no spec
overrides. Each call sends its input with the current values of the block's
props, so the thread's memory is not trusted for them.

- **Parsing is part of the call.** A reply is tidied first: a markdown fence
  and any text around the JSON object go. The Realtime API has no strict mode,
  so a slightly broken reply is repaired: a field the schema lacks is left
  out, a number or boolean becomes text, and a missing prop gets its current
  value, noted in the journal as a warning. One that still does not parse
  against the schema, a refusal or one cut short is a bad reply: it is never
  kept on the thread, and the call is made again from the same continuation.
- **Three bad replies fail the call.** Nothing goes on the block's outputs;
  the thread's turn skips the seats after it, which get no input; the block
  is ready again; and its failure edge decides what follows. This budget is apart from the network's retries.
- **`cmd/probe`** (`make probe`) measures, on real keys and by hand, how
  reliably each platform's story models answer a structured call, streamed,
  fresh, appended and on a fresh thread seeded with the transcript: valid,
  invalid, refused, cut short, failed, whether it streamed, latency and cost.
  For the speaking models it also follows spoken turns: the lag between
  transcript and audio, and whether earlier audio inflates the input. With
  `-hearing` it has the hearing models hear clips of speech and silence: valid
  replies, how faithful "heard" is, silence heard as nothing, latency and cost
  per spoken minute. It gives stats, no verdict.

## The session spec

A session launches from a spec and the offers it may run on; the engine
resolves nothing against platform data.

- **Scenario and guardrail** — the designer's text and the platform's
  youth-protection rule, already resolved, with where the guardrail came
  from: the level of the platform's fallback chain and its name.
- **Starting message and description** — how the game starts, in the
  designer's words, and the game's idea in a sentence.
- **Dice and constraint frequencies** — Adventure's opening values, rolled at
  launch, and how often each threaded block repeats the youth-protection
  rule.
- **Genre prompts** — the mechanics, belonging to the genre as a named map. A
  spec may replace any of them, and a change during play is stored as such a
  replacement.
- **The guardrail as changed during play**, kept to in place of the resolved
  one; the resolved one stays beside it.
- **Genre, half and mode** — the game's genre; the half it plays, picked at
  launch where the spec names none and fixed after; and the player's wish,
  live or rounds, it was picked by.
- **Title, image style**, and the game's ID, for the session's log.
- **Theme** — the playback-engine's look, one of its presets; empty is the
  default look. Listed by `GET themes`.
- **Language** — the player's, fixed at creation and carried to the
  playback-engine. The genres' prompts have the model play in it; the game's
  scenario, starting message and description stay in the designer's words.
- **Text length and language style** — the player's choice, and beside it what
  holds for each of the two without one, resolved by whoever serves the
  engine.
- **Status labels** — the status fields' names in the player's language, by
  the game's own names, stored once the genre has them and carried to the
  playback-engine on the topology, for display only.
- **The player's preference** — the wish described above, naming an offer by
  its ID, once the player has chosen.
- **The voices**: the game's choice for each voice slot.

The spec is what is stored. **Offers are live inputs** beside it, like
persistence: `Launch`, `Resume` and `Validate` take them as an argument, and
`Adapt` replaces them. Each is a platform, a key provider and caveats; the key
provider is an injected function, so nothing stored holds a secret and a
rotated key takes effect on the next call. An offer with errors, or without an
ID of its own, is left out with a warning; no usable offer refuses the launch.
Only the standalone launcher and the engine's tests supply the mock's offer.
A launcher's game file keeps the two apart: `{ "spec": …, "offers": […] }`.

The platform assembles a spec from its cascade; a standalone launcher or a third
party assembles one by hand. The engine treats both the same.

## Sessions and persistence

**Auth authorises launching a session; the session id plays it.** The id is a
bearer handle scoped to one session, so an embedded playback-engine can hold it while the
key stays on the server.

- **A session is its spec, its state and its event log.** The spec is fixed at
  launch, apart from what changes during play: the player's preference, the
  constraint frequencies, the text length and style, edited prompts and an
  edited guardrail. The state holds what blocks export, such as conversation continuity and status values, and what the
  session has spent.
- **History is the ordered log of what a player reads back**: text, pictures,
  status and errors, replayed through the same client path as live events.
  Live audio, narration, phases and usage are not part of it. Streamed text
  is kept as one event per finished utterance, followed by its close, so a
  reload replays whole utterances; a discarded one is never kept.
- **Storage is injected** as `engine.Persist`: save an event, save the state,
  load the state, load the history. The state is saved at launch, before it
  returns, and at checkpoints while the session runs; each history event as it
  happens. The engine ships a memory store, which a session launched without
  a store gets.
- **A block remembers what it must** through `ports.Resumable`: the graph
  collects each block's state as a string by its name at every checkpoint
  and hands it back on a resume; what the string holds is the block's. Work a
  block does once per session (a line sent, a picture shown) embeds the
  shared `once`. A tool call that writes something once, such as the first
  words, keeps its reply (`Keep`) and answers a resumed session from memory.
- **The gate remembers who reported done** while it waits, so a session
  resumed during preparation waits only for the rest; a block done before
  says so (`Done`), which counts and shows no work.
- **`Resume` restores a session by its ID** from the loaded state and history,
  on fresh offers. A schema version mismatch, or a block the wiring no longer
  has, refuses the resume as stale. Sessions are disposable; Games and Users
  keep real migrations.
- **A live conversation is not re-attached** after a restart: it comes back
  paused, and the player resumes it with one press from the kept transcript,
  as after idling.
- **A refusal names its problem** — no key, a genre the key cannot run, no
  plays left, a rejected
  key, an unreachable provider, a stale or unknown session — so the playback-engine can say why. A key rejected during play is
  reported on the `problem` stream, distinct from a lost connection.
- **A session starts at once.** It settles at launch on its preference or the
  first runnable offer's default; the platform asks the player before it
  creates the session.
- **Every settlement is announced** on the `settled` stream with the
  preference, so the platform stores it with the spec; an in-game toggle
  change is announced the same way.
- **A running session adapts** when the platform passes it new offers: the
  preference is fitted again, the blocks' adapters are replaced in place, and
  the player is told what changed. An offer on another platform ends the
  session.

## Code boundary and deployment

The engine is a sibling module of the server, and the compiler keeps its
internals out of reach of any other module.

- **Public surface**: a launched or resumed session, driven by plain Go calls
  and read as a stream of events.
- **One HTTP transport, used two ways.** The core serves no HTTP. The
  transport is one schemaf endpoint per route, each configured with the engine,
  at `/api/engine/…` in both uses.
  - **Embedded**: the platform declares an endpoint of its own for every
    engine route, same method, path and types, which applies its access policy
    and calls the engine's endpoint. They appear in its OpenAPI spec and its
    generated clients; a test keeps the two route lists equal.
  - **Standalone**: a small dev server serves the engine's endpoints from a
    hand-assembled spec, on a plain mux, through schemaf's endpoint pipeline.

  The transport deals in sessions; authentication, roles and share links
  belong to whoever serves it.
- **A refusal is schemaf's error response** `{"error", "code"}`, its code the
  problem and its status the problem's: unknown 404, denied 403, stale 410,
  unreachable 502, failed 500, any other 422.
- **Creating goes through the transport, doing the serving side's work.**
  `POST sessions` names a game or a share token, the player's language and a
  one-time key, may name a mode, live or rounds, and may adapt the chosen
  half's prompts by name, which the serving
  side allows or refuses; the serving side supplies the function that launches the
  session (the platform from its game and key cascade, the standalone launcher
  from its game file). A repeat of the one-time key within ten minutes answers
  the same session, and only to the caller who made it: the serving side names
  who is asking, and anyone else is refused without learning the ID.
- **A session not in memory is restored lazily** through a resume function the
  serving side supplies, by the first request that names it.
- **The playback-engine is embedded** in the module, served at
  `/api/engine/playback-engine/`, and calls every route through the platform's
  generated client, based at the page's origin.

chatgamelab.eu runs embedded, so every request passes the platform's checks
before reaching the engine, and a revoked key or withdrawn share takes effect on
the next request despite the frozen spec.

A live conversation runs between the browser and the provider, so a platform
restart drops only the engine's watch over it. A live session is pinned to one
process, which matters once a standalone engine runs more than one replica.

## Usage and cost

Blocks report **cumulative totals** on a port of their own, in four units: text
per token (cached input apart), a speaking or hearing model's audio per token
(in, cached in and out, apart from its text), audio by its length, a live
conversation's open time or a heard clip where the provider bills per minute,
and pictures per picture. The engine prices them from the platform's model
table and reports per block and per model, with a flag for whether every model
was priced.

A block counts from the moment it starts. A resumed session carries what it
had spent in its stored state, and a report is that and the blocks' totals
together: a session's usage is its total over every run.

Every model in the model table has a **class**, set by hand like its price:
`text` (takes and makes text only), `image` (makes pictures), `text-and-audio`
(speaks or hears besides its text) or `live` (holds a live conversation). A
report per model carries the model's class and the date its price was read; a
model the table lacks is of the class `unknown` and unpriced. An admin's entry
for a model names its class too; one that names none keeps the code's, or
takes the class its media suggest.

A report says its cost in **euros** beside the dollars the prices are in: per
block, per model, per class and in all, with the oldest date a price of its
models was read. The engine converts, at the exchange rate of the month the
session started in (UTC); the session keeps its start with its spec, so a
resumed one converts as before. The platform records a play as started at
that same moment, and its usage query converts a session at the month it
started in, so the insights and an overview go by the same rate. A month whose rate is not published yet, as in its first
days, takes the last known one until its own arrives. The euros a reader
shows are the report's.

### Published values

The exchange rate and most prices are values someone else publishes. One
component (`published`) holds them, and treats every source the same way:

- **A fetch function** per source reads the publisher.
- **A file in the release** (`published/release/`), written by that fetch
  function and embedded in the build, is where every site starts.
- **A running site** fetches at its start and once a day, in the background,
  and keeps the result in memory. When the publisher does not answer, the
  last known values stay, and the site asks again the next day.
- **A fetched value more than tenfold off the release's** is dropped and
  logged; the release's value stays.

Each source has its own form and its own query:

- **The exchange rate**: the European Central Bank's reference rate of the US
  dollar to the euro, one rate a month, the first the bank publishes in it.
  The release holds every month since usage is recorded; a site fetches the
  months after. The query is the rate of a month; a month the history lacks,
  as in a month's first days, takes the last month known. Whoever sums usage
  converts each row at the rate of its month.
- **The model prices**: models.dev, an open price list. It prices a model for
  text in, cached text in and text out, at the base price. A model's entry in
  its model table names its id in the price list; such a model's price, date
  and source are the fetched ones, and the date is the day of the fetch. The
  model table keeps by hand what a model takes and makes, its context window,
  and the price of a model the list lacks. An admin's override sets such a
  hand-kept price only.

`cmd/published` writes the release's files with the sources' fetch functions,
and with `-check` fails where a price in a file differs from its source. The
check passes when the exchange rates lack a month, and passes with a warning
when a source does not answer.

## Protocol

**The session-scoped event stream is the protocol**, carried according to the
genre's interaction model: a voice genre uses one duplex connection for audio
and events; a turn-based genre reads events as server-sent events, one JSON
event per message, and sends actions as requests. A genre's wired output
sinks define its event types. Utterance boundaries travel in-band: on the
`text` stream an empty value closes the utterance, the discard marker drops
the one still open, and a value starting with the replace marker replaces its
text with the rest. A value starting with the open marker names the utterance
that follows, and an `image` value drawn for an utterance is a JSON object of
that name and the image, so a late picture still finds its scene; any other
`image` value is the image alone. On the `audio` stream an empty frame drops the speech
still playing and queued, so a reply made again speaks from its start. A
`said` stream carries the player's lines, typed or as heard, filling in like
`text`, an empty value closing each line; the playback-engine draws each as
the player's bubble. A typed line and one heard from a clip come whole and
closed at once (the `out-said` sink of the turn-based genres closes each
line it gets); NPC-Live's speech comes as it is transcribed. A
`props` value is the status values as a JSON object, by the game's own
names; a `labels` value names them in the player's language, a JSON object
by the same names, which the playback-engine shows in place of each name it
covers. An `error` value the
game goes on after is a JSON object of a code, such as `turn_failed`,
`image_failed` or `voice_failed`, which the playback-engine says in the
player's language, the text the failed block was given, and the params
the code names, such as `tier_lowered`'s `from` and `to`. **The engine sends
codes**, and the playback-engine chooses the words: a known condition is a code with a text of the
page's; an unexpected failure (`equip_failed`, or an error the page does not
know) is a lead in the player's language with the engine's words after it,
untranslated, for whoever debugs.

**Push-to-talk sends one clip per press**: the playback-engine records PCM16
at 24 kHz mono while the button is held and sends it on release as one binary
frame on the session's WebSocket, which the engine takes as one utterance. A
recording stops and sends at 30 seconds; a press under 0.3 seconds sends
nothing. A clip refused, as while voice input is off, comes back as the
`voice_failed` error; a typed line refused, as once the game is over, as
`input_refused` with the line, which the playback-engine gives
back to send again. An adapter wraps the clip as WAV where its provider
wants a file.

**Live audio is browser-direct, watched through a sideband:**

```text
browser ──── WebRTC media + data channel ────> provider
   │                                              │
   └── connection offer ──> engine ── sideband ───┘
```

The engine brokers the connection and attaches to the session separately,
receiving transcripts, usage and close reasons and sending control events. The
key and the provider's session id stay on the server.

**An idle conversation is closed**, since a live session bills while open, and
resumed on request: from a fork of the provider's stored session, or from a
fresh session seeded with the transcript the engine kept.

**A dropped conversation carries on by itself.** When the provider ends it
unasked, such as a lost connection, the engine invites the page again at once
and the page connects; the new conversation is seeded the same way. An
invitation says whether it waits for the player's press (after a pause, a
conversation that could not be opened, or several drops in a row with nothing
said) or is answered at once. Only a close the engine asked for, or the
model's safety filter, ends the conversation. A session resumed after the game
had begun opens its gate at once: what it waited for may not run again.

A reloading page rebuilds from the session's topology, state and history; what
is said meanwhile follows once the history stands.

**Every page gets its own copy of the session's events.** A session hands
each event to every subscriber on a channel of its own, so an old tab and a
reloaded one never take events from each other, and it never waits: an event
nobody subscribes to is only kept in the history, and a subscriber a whole
buffer behind is cut off, its socket closed, rather than skipped over. A page
cut off reconnects and rebuilds. The history holds no speech, so speech made
before the first page's socket opens waits in the hub: that socket gets it
first, and a later one, as after a reload, does not. Whoever owns a thing times
it out:

- a page's socket on the server is pinged, and closed when a ping goes
  unanswered, which unsubscribes it;
- the page waits for the heartbeat the socket sends, and closes and reopens a
  socket gone silent, or one that looks stale as the tab comes back;
- the engine's list of sessions unloads a session no page has been open on
  for a while, after its last checkpoint; the next request restores it.

## Frontend

The playback-engine is **plain HTML, CSS and TypeScript, with no framework**: a game turn
is a timeline of concurrently timed streams, which wants imperative sequencing.
A dependency is welcome when it takes data and paints, and kept out when it
wants to own when things render.

- **The headless core is the playback-engine.** It owns the whole session state, so a
  full game plays without a browser; the UI paints that state and pipes input
  back. Spoken audio is handed to a speaker, which the page supplies and plays
  each frame through as it arrives, back to back; the headless core counts the
  frames.
- **Its sources are frontend code** in `frontend/engine/`, with the frontend's
  packages. `build:go` in `frontend/package.json` bundles them into
  `go/engine/web/dist`, which Go embeds; schemaf runs it before Go compiles,
  in `dev`, `test` and the release image. The bundle is gitignored build
  output.
- **One playback-engine** serves the platform and every embedder, through the same
  iframe.
- **Every word it says is a text of the platform's**, under `playbackEngine`
  in the language files, looked up by key (`src/texts.ts`) in the session's
  language. The markup holds only the elements; `ui/labels.ts` gives them
  their words at start-up and again once the session's language is known. The tab is
  titled by the game, or by the site's name (`/api/site`) until it is known.
  A theme preset's waiting line is a text by the preset's name; a line the
  game's designer wrote is said as written. Anything the page does not
  recognise is kept in its state for debugging.
- **A genre declares its display options** in its wiring (`Wiring.Display`): a
  name and its values, the first being the default. They reach the page on the
  topology, and it builds a row of its Settings for each. They change how the
  game is shown, never the game, so the choice stays in the browser, kept for
  each genre. Their words are texts under `display`, by name. NPC-Live's
  `conversation` is shown as `subtitles`, as `dialogue` or, with the extra
  `avatar`, by a head that speaks the lines (experimental), which only a game
  that has a head offers, and then as its default; embedded on
  another website, where there are no Settings, it is always the dialogue.
- **The playback-engine starts and resumes sessions itself.** Opened with a
  session ID it resumes that one; opened with `new` and a game or a share token
  it creates one, passing on a host page's `player` and `request` IDs with a
  share token. It then replaces its own URL with the session's, keeping its
  format, stylesheet and language, without a reload, and tells a same-origin
  parent page by `postMessage({ type: "session", id })`. A page opened with
  wishes passes them on: `mode` (`live` or `rounds`), `tier`, `images` and
  `sound` (`on` or `off`), as an embed's `data-mode`, `data-tier`,
  `data-images` and `data-sound` set them; a missing one means the default.
  On another website, `feedback=on` (`data-feedback`) shows the feedback
  button where a form applies.
  It remembers the session in its own
  browser storage per game or share, so a host page reloaded with `new` offers
  to continue or start anew. Every launch error is shown on its launch panel,
  with a way to try again or start anew. The headless playback-engine follows the same
  flow.
- **The platform's page can hold the game** while something of its own lies
  over it, with a `cgl-hold` message to the frame. A live conversation is let
  go through the pause and picked up when the hold ends; one the player
  paused stays paused. The page says `cgl-ready` once it hears holds, and
  hears them only from a parent on its own origin.
- **Feedback starts in the game.** Its bar has a feedback button where a form
  applies to the session. In the web app a press sends `cgl-feedback` to the
  page around the frame, on its own origin only, which opens its form and
  holds the game. The page also says with `cgl-speaking` whether the narrator
  of a game in turns is speaking; the question that comes by itself, before
  the form, waits for the end. An enlarged picture or scene takes the whole
  screen for the web app's document, not for the frame's, so what the web app
  lays over the game is seen there too. Without the web app around it, the game lays the web app's
  feedback page over itself and holds itself meanwhile.
- **What concerns the running game is in its own bar**, beside the web app's
  top bar, which is global navigation. The web app says with `cgl-game-entry`
  whether the player may edit the game or only view it, and the bar has a
  button for that; a press sends `cgl-game`, and the web app opens its editor over
  the game and holds it. Without word from the web app there is no button.
- **Framed by another website it is just the game.** A parent on another
  origin marks the page `body[data-embedded]`: no header, no Insights, and a
  layout by the frame's size alone, in CSS (controls only, the conversation,
  the game with pictures and values). A host's CSS arrives as a `cgl-css`
  message from the parent frame or as an `https` stylesheet in `css=`, and
  lands after the page's own styles; it styles against the `data-part` names
  and `--cgl-*` variables of `docs/embedding.md`, which are a contract.
  The loader (`src/loader.ts`, served as `embed.js`) builds the frame and
  hands the host's `<style data-cgl>` blocks over; the serving side's
  Content-Security-Policy says who may frame the page and where CSS may load
  from.

## A game's end

A game can be over: final, for a reason (`OverReason`), unlike a problem, which
the session gets past by itself or once someone fixes it. A block that must end
the game says so with the reason, as the live session does when the
provider's safety filter closes the conversation (`content_policy`). The
session stores the end with its state, puts the reason on the `over` stream
and into the history, kept as its last line, and refuses play from then on
(`over`). A resumed game that is over restores its history and starts nothing.
The playback-engine draws no controls for it and ends the feed with the
reason in the player's language.

## Testing

A mock platform implements every adapter with canned, paced output, so genre and
pipeline tests run in-process with no key or network, and it can script a
drifting character for an observer to direct. An integration test plays a
session end to end with the headless playback-engine.

## Build state

### Built

- The block graph: typed ports, the gate, state reporting, per-genre validity
  tests.
- NPC-Live end to end on real adapters: gallery image, live session with sideband,
  idle close and resume, cost reporting.
- The observer: both sides of the transcript with their timing, the pool on
  its beat, silence notices, its log and model calls on the tooling model,
  directions and background by prefix within their limit, the character's
  requests answered, with the fallback, injections typed
  by the player passed on and logged, its state in insights.
- The HTTP transport, the standalone launcher, and the headless playback-engine with its
  insights view.
- The mock platform.
- Persistence, resume with schema-version refusal, the create endpoint and
  the key check.
- Embedded in the platform: it mounts the transport behind its access policy,
  creates sessions from its key cascade and stores them on its tables.
- The tool call, and the threaded call on OpenAI and Mistral: Adventure's
  Outline answers its structured result and Expand streams its prose, both on
  the story model's thread.
- Adventure's prompts: the game master's system message,
  rephrase, the opening, the two narration prompts, the scene frame, the
  two preparation prompts and the story thread's summary request, filled in
  for the session when the wiring is built.
- Narration: Expand's turns spoken on OpenAI's gpt-realtime models over the
  Realtime API, the story thread switching model with `audio-out`, and the
  playback-engine playing the audio as it comes.
- Adventure wired to its spec: the System Message once, the youth-protection
  rule with every call at its frequency, preparation, the world's opening with
  its dice, the real image block with its picture prompt, tidied replies, and
  failure edges on every block that calls a model.
- The story thread compacting itself near its model's context window: a
  reseed from text after spoken input, a summary otherwise; its fill shown in
  insights, and compaction on demand from there.
- The recorder of every wire and model call, and the report: a session's
  transcript and log.
- Prompts and the guardrail changed during play, from insights: each genre
  prompt by any player, the guardrail and how often it repeats by whoever the
  serving side lets, from the next call on.
- Voice input on Adventure: push-to-talk in the playback-engine, one clip per
  press over the session's connection, heard and rephrased in one call on
  OpenAI's gpt-audio-1.5 or Mistral's Voxtral, the player's line on `said`.
- Genres in pairs: a genre holds a live and a rounds half, picked at launch,
  asked of the player in the playback-engine where both fit.
- NPC-Rounds: the cover, the character's first words from the gate's cue,
  typed and spoken turns answered on one threaded conversation with the
  constraints and the character's line at its frequency, spoken with
  `audio-out`, resumed with its thread.

### Missing

- **Re-attaching to a live conversation** after a platform restart.
- **Locking down the browser's data channel** to the commands the playback-engine needs.
- **A veto block**, once the spec settles whether a turn can be rejected.
- **A story behind a voice** — outline-and-expand as the backend model of a
  live conversation, in place of the observer's short answers. Fixed at session creation, and
  billed on top of the voice minutes.
