# CRAVE

A game for two people who are already together. One device passed between them, or
two devices in two places with a room code. Nothing is dealt from a ready-made deck
of dares: every card is written by one of them, in their own words, and the game
decides the shape of the night around those cards.

Windows desktop application: a real window, not a browser tab. No account, no
server of ours, no telemetry.

- Version: see `VERSION`
- Build: `go build ./cmd/crave`
- Tests: `go test ./...`
- Windows release: `scripts/build.sh` (produces `dist/CRAVE.exe` and the source zip)

---

## How a night runs

1. **Who leads.** One of them takes the night, or the dice decide. Nobody sees the
   other's answer until it is settled.
2. **The picker builds the card.** Three rows: the kind of card, the scene, the place.
   Each row is a choice, and any row left on `Chance` is picked for them. The card is
   one beat, not four unrelated draws: who, does what, to whom, where.
3. **The card turns in two stages.** The title first, then the whole thing when it is
   opened. The title is the promise, and it is the same title after the card opens.
4. **The night is a ladder.** Card 1 is gentle. The rung sets the band (1-4 gentle,
   5-8 middle, 9+ hard) and chance only moves the card inside the band. Every card
   raises the rung by one.
5. **Skipping costs.** A skipped card raises the rung and adds a band to the next
   card, so passing does not get anyone out of it.
6. **Both of you get something.** The turn passes to the other one after every card.
7. **It stops when they stop it.** Nothing ends the night for them, and the state is
   saved after every action, so closing the app and opening it again puts them back
   on the same card.

The card text is Egyptian Arabic, written by hand in `internal/cards/ar.go`: three
cards for every kind at every band, no place names inside the text (the place is shown
next to the card instead), and a title that is a hook rather than a label.

---

## The dealer

Everything in this section is a rule the code actually applies. The file that owns
each rule is named, so the two can be read side by side.

### 1. Open types — `internal/game/dealer.go`, `openTypes`

The library is split into 29 play types (`internal/cards/types.go`). A night draws
its type from the open ones only: a type is open unless the couple turned it off with
an "off" switch. If every type is off, all 29 are opened again rather than dealing
nothing.

```
open = [t for t in types if not off["kink:" + t.id]]
if open is empty: open = types
```

### 2. Scene construction — `internal/game/dealer.go`, `sceneVars` and `buildNight`

Each type declares scene variables: for bondage, the hands, the body, the sight, the
time, alone-or-not, what she does, how it ends. Each variable has options, and each
option carries **tags** (`hands-behind`, `kneeling`, `cannot-see`, `timed`, `alone`,
`suspended`, `visible`, `fast`, `slow`, ...).

One option per variable is drawn at random. The chosen tags form the night's tag set,
and that set is what everything downstream reads. Types without their own variables
use the generic set (tempo, distance, how it ends).

**Couplings.** Some combinations are impossible and are thrown away and redrawn:
a body that is `suspended` cannot also be `standing`. The place must not contradict
the scene either: `suspended` rules out the kitchen and the bed, and `visible` rules
out the dark bedroom.

```
for attempt in 1..40:
    type   = random(open)
    vars   = sceneVars[type] or genericVars
    scene  = [random(var.options) for var in vars]
    tags   = union of the chosen options' tags
    if "suspended" in tags and "standing" in tags: continue
    if coverage(type) < 4: continue
    place  = random(themes where not contradicts(tags))
    pacing = random(shapes where not contradicts(tags))
    return night(type, scene, place, pacing)
return fallback_night      # slow, close, the house, no scene variables
```

### 3. Coverage floor and its re-draw — `buildNight`

A type is only usable if the library can actually carry a night of it. The floor is
**four cards of that type**, counted across the catalogue and the questions. A type
under the floor is dropped and the whole draw restarts, up to forty attempts; after
that the night falls back to a fixed slow night rather than failing.

```
coverage(t) = count(catalogue where kink == t) + count(questions where kink == t)
if coverage(t) < 4: redraw
```

The real library is far above the floor: 1,241 cards over 29 types, the thinnest type
holding 33. `internal/cards/library_test.go` asserts both numbers on every test run,
so the floor cannot be quietly eroded by a bad edit.

### 4. Pacing — `internal/game/shapes.go`, `pickPacing`

Six pacings, each a rule for what kind of card may be dealt:

| Pacing | What it does to the draw |
| --- | --- |
| A short fuse | only acts, and nothing below level 1 |
| A slow one | level cap rises with trust: ≤1 under trust 4, ≤2 under trust 7, then anything |
| All talk | questions, and choices that stay at level 0 |
| Not tonight | heat under 8: questions and choices only; above: acts up to level 1 |
| One | the card is played twice, once each way |
| A trade | each of them plays a card the other one wrote |

The pacing is not repeated until all six have been used (`UsedShapes`); when the list
is exhausted it is cleared and starts again.

### 5. Tag gating — `internal/game/shapes.go`, `allowed` and `kinkOK`

A card is playable only if every gate passes:

```
kinkOK:  card.kink is one of the night's types (or, if the card has no kink,
         its text matches one of the types' word lists)
typeAllows: same test on the text, for cards with no kink
subAllows:  if the couple narrowed a type to a branch, the card's branch must be one of them
off switches: acts / questions / choices can each be switched off,
              and "nothing hard" removes every card at level 2
pacing rule: the table above
```

The two are separated on purpose: the type decides *what the night is about*, the
pacing decides *how far it goes tonight*.

### 6. The draw inside a beat — `internal/game/shapes.go`, `dealShapeCard`

```
candidates = own cards + shared cards + library cards
candidates = [c for c in candidates if allowed(c) and c.id not in UsedCards]
if pacing == "trade" and playing the trade back: candidates = [last card only]
if candidates is empty: try again without the trade restriction
```

**No repeat inside a night.** Every card dealt is appended to `UsedCards`, and a card
in that list is never dealt again that night. `UsedCards` is part of the saved state,
so resuming does not re-deal what has already been played.

**Fallback chain.** If a gate leaves nothing at all, the dealer widens step by step
instead of stalling: a catalogue card matching the pacing's tone, then any catalogue
card, then any question, then any card that is merely allowed (type and level gates
dropped, consent switches kept), and finally one neutral question that is not from the
library. Consent switches are never dropped: a card they turned off is never dealt.
`internal/game/nil_test.go` deals 500 nights and fails if any of them has no card.

### 7. Private and shared — `internal/server/server.go`, `visible`

Every card carries who wrote it (`by`) and whether it is shared. When the state is
sent to one person, it is filtered first:

```
keep = cards where by == "library" or by == me or shared
```

A card written as private is never in the payload the other person's device receives,
so it cannot be read by inspecting the traffic or the page: it is not there. On one
device the two libraries are switched with the "as ..." control, and the same filter
runs on the server side of that switch.

### 8. Weighting — `internal/game/memory.go`

The memory of previous nights nudges the draw:

```
weight(card) = 3 * times_liked - 2 * times_skipped + (2 if never played)
```

The dealer takes the highest weight among the candidates, with the no-repeat list
applied first. A banned card is never a candidate at all.

### 9. Persistence — `internal/store`

One JSON file per thing, written to a temporary file and renamed into place, so a
crash mid-write never leaves half a file. `state.json` holds the night, including the
card in hand, the pacing, the place, the leader and `UsedCards`. `internal/game`
tests cover the deal; the resume path is checked by hand: kill the process mid-night,
reopen, and the same card is on screen.

---

## Layout

```
cmd/crave/          the Windows window, the log, DPI, and the command line
internal/cards/     the card type, the 29 types, the library data, dedupe, tagging
internal/game/      the night: state, dealer, scene, gating, pacing, persistence rules
internal/store/     writing and reading JSON files safely
internal/server/    HTTP, the room code, the relay, photos, the private/shared filter
internal/ui/        the page, the drawings and the audio, embedded once
```

The dependency direction is one way: `cards` ← `game` ← `server` ← `cmd`. The library
does not know about the night, and the night does not know about HTTP.

## Tests

```
go test ./...
```

- `internal/cards`: library depth (every type ≥ 32 cards, 1,000+ total, no duplicates,
  every card tagged with a known type).
- `internal/game`: per-type counts, three full nights dealt end to end, a private card
  never dealt in 20 deals, and 500 nights that must all produce a card.

## Content rules

- No incest or family content anywhere: not in the library, not in a theme, not in an
  ending.
- Nothing is generated inside the game. The drawings ship with it.
- No voice recordings. Music only.
- English only, one language throughout.
- Every theme has its own palette, so a night looks like its place.

## Versioning

`VERSION` is the single source. `scripts/build.sh` stamps it into the binary and names
the artefacts; the app shows it on the first screen. Tags are `v<major>.<minor>.<patch>`.
