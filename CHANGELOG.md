# Changelog

Notable changes to Halpwords. The release workflow uses the section for a
version as its release notes.

## Unreleased

### Added

- **Two more worlds: the Mushroom Forest and the Star Observatory.** They
  are floors 13 and 14, with glowing spores and twinkling stars, frogs in
  the night and faint glints of starlight, and their own music. The
  remixed second lap now starts at floor 15. `pkg/proc`: `Themes` gains
  "Mushroom Forest" (index 12) and "Star Observatory" (13), with
  `PropToadstool`, `PropTelescope`, `ParticleSpores` and `ParticleStars`.
  Teacher maps can choose all four new worlds: `maps.Themes` gains
  "Sunken Temple", "Candy Caverns", "Mushroom Forest" and "Star
  Observatory", so the game's `X-Halpwords-Map-Themes` header says 14.
  **Deploy order:** halpwords-server#184 (its CORS allows the header and it
  strips themes an older game doesn't know) before this game; and the web
  game with this change live before halpwords-server#198 lets its editor
  offer the new worlds.
- **Each world has its own music.** A world has its own key, scale, tempo
  range and instruments, so the music tells you where you are. The floor's
  seed still writes the tune: floors in one world share a key and sound but
  keep their own melody, chords and tempo. Battle and boss music play in the
  world's key with its lead. The title, campfire and lament music are as
  before. `internal/audio`: `World`, `Worlds`, `WorldNamed`, and a `World`
  field on `Track`. `make sounds` also writes each world's delve and fight
  loops.
- **Two new worlds: the Sunken Temple and the Candy Caverns.** They are
  floors 11 and 12, after the Sandstone Tomb. Each has its own walls,
  props, particles (rising bubbles, sugar sprinkles), background sound and
  music. Floors 1 to 10 are as before; the remixed second lap now starts
  at floor 13. `pkg/proc`: `Themes` gains "Sunken Temple" (index 10) and
  "Candy Caverns" (11), appended, with `PropPillar`, `PropLollipop`,
  `ParticleBubbles` and `ParticleSprinkles`; `FloorOrder` gains two slots.

- **Boss Raid grading knows the other words.** `pkg/raid` has a new
  `GradeAmong(typed, entry, others, langCode, usedBackspace)`, the shared
  package's `Grade` with the game's rule that a one-letter slip that is the
  answer to another word is a Miss, not a Graze (#71). `Grade` is unchanged;
  halpwords-server should pass the raid list's entries.

- **Type a word list in the game.** On the Word Lists screen, N opens a quick
  editor: a title, a language and one `english = answer` word per line,
  checked as you type, with a one-screen format hint. E edits one of your own
  lists. It works offline and in the web build, and children can use it.
  Lists you type stay on your computer.
- **Importing checks the file first.** A file with lines the game can't use
  (no `=`, an empty answer, a gap-fill answer that isn't in the list, a
  repeated word, an answer too long to type) shows "8 words found, 2 lines
  skipped" with each line and why. Enter imports the good lines, Esc imports
  nothing. A file in the `words` folder that the game can't read is listed
  on the Word Lists screen with a warning (W shows why, E fixes it) instead
  of just an error message.
- **Every floor is a different world.** Ten of them, in this order: The
  Crypt, Mossy Cellars, Flooded Caves, Lava Forge, Ice Halls, Whispering
  Library, Sky Garden, Clockwork Workshop, Amethyst Vaults and Sandstone
  Tomb. Each has its own walls, floor and ceiling, its own fog and light,
  a prop that stands in a few rooms, and its own drifting snow, petals,
  embers, dust or sparkles. Water and lava ripple, and the Sky Garden has
  an open sky. From floor 11 the list starts again with a remix: the same
  names, but different wall variants and more props. The Crypt looks
  exactly as before. Monsters, doors and stairs are no harder to see in
  any world.
- **Teacher maps can choose the new worlds.** A map's theme can be any of
  the ten worlds. A map with no theme looks as it always did. The game
  tells the server how many worlds it knows, and the server leaves the
  rest out of the quests it sends.
- **Arrival card.** Reaching a new floor shows the world's name and a
  short line about it, with "Space to skip". Space or Enter skips it, and
  Esc skips it and opens the menu.
- **A sound for every world.** Each world has its own soft background
  sound, such as crickets, dripping water or a ticking workshop, mixed
  under the floor's music.
- **Calm effects.** A new option in Sound & Screen turns off the drifting
  particles, the moving water and lava, and the torch flicker.
- `pkg/proc`: the worlds. `Themes` has four new worlds appended at indices 6
  to 9 (the list only ever grows), and `Theme` gains `Walls`, `Variants`,
  `Floors`, `Ceiling`, `Frame`, `Fog`, `Light`, `Reach`, `Height`, `Sky`,
  `SpriteLight`, `Prop`, `PropSize`, `PropRooms` and `Particles`, with
  `Look`, `Surface`, `Particles` and the `Prop*` sprites. `ThemeFor` now
  follows `FloorOrder` floor by floor instead of changing every two floors.
  New: `World`, `Lap`, `FloorOrder`, `Theme.Remix`, the texture methods
  (`WallTex`, `FloorTex`, `FloorFrames`, `CeilTex`, `SkyTex`, `DoorTex`,
  `StairsTex`, `TorchTex`), `CeilHeight`, `LightReach`, `LightTint`,
  `SpriteMinLight`, `FrameRamp`, `MonsterHues`, `MonsterBody`, `Frames`,
  `SkyW`, `SkyH`, `PropSizePx` and `Transparent`. The Crypt's textures,
  and the door image halpwords-server draws, are byte for byte what they
  were. `pkg/maps` keeps its six themes, so hand-made maps and older games
  are unaffected.
- `pkg/proc`: other packages can build their own worlds. The types of
  `Surface.Paint`, `Surface.Mods`, `Surface.Anim` and `Theme.Variants` are
  exported as `Painter`, `Modifier` and `Animator`, and so are the
  families, modifiers and animations (`WallBricks`, `FloorLava`,
  `CeilPipes`, `ModMoss`, `AnimRipples` and the rest). A surface with no
  `Paint` uses The Crypt's family, so a `Theme` with only the four ramps
  still draws. No family, `StairsTexture` or `StairsTex` panics on a short
  or empty ramp: a short ramp repeats its lightest colour, and an empty
  `Accent` borrows `Base`. Every texture is unchanged, byte for byte.
- `pkg/proc`: `Theme.SpriteSwap` draws one sprite colour as another in a
  world (the Ice Halls draw the bat's purple body pink), and
  `SpriteMinLight` now always returns a value in [0,1]. The Sky Garden's
  sky gradient no longer runs in straight dither stripes. Nothing else
  changes; The Crypt and the server's door image are untouched.

- **Hear the word after a miss.** A game linked to an account whose plan
  includes pronunciation downloads an audio pack for each assigned list,
  and says the word after a miss in battle and in practice. "Say words"
  in Sound & Screen turns it off.
- `pkg/audiopack`: the audio pack format (`Pack`, `Word`, `Read`, `Write`,
  `Encode`, `Key`, `Find`, `EncodeWAV`, `DecodeWAV`, `MediaType`): a zip
  with a `pack.json` manifest and a 16-bit PCM mono WAV file for each
  word, with limits a reader checks.
- **Halpwords AI.** A game linked to an account whose plan includes AI in
  the game gets floor stories, gap-fill sentences, riddles, monster taunts
  and memory tips from the Halpwords server, with no API key. It is on by
  itself when available; AI Helper offers it as a provider and Off turns
  it off. Only the words being learned are sent. Riddles a grown-up adds
  to an assigned list come with the list.
- `pkg/gameai`: the game's AI content shared with halpwords-server: the
  task names (`Tasks`), the prompts (`DirectorPrompt`, `WordsPrompt`,
  `ClozePrompt`, `RiddlesPrompt`, `TauntsPrompt`, `TipsPrompt`), the request
  and reply shapes of `POST /api/v1/ai/{task}` (`DirectorRequest`,
  `WordsRequest`, `ScriptReply`, `WordsReply`, `TauntsReply`, `TipsReply`),
  and the checks every reply passes (`CheckScript`, `CheckCloze`,
  `CheckRiddle`, `CheckTaunt`, `CheckTip`, and `Keep*` for whole replies).
- **Several learners on one computer.** Each learner has their own folder
  (`profiles/<id>/`) with their hero, word memory, Hall of Fame, word
  lists, settings and link; a game from before moves into the first
  learner's folder on its first start. The title shows who is playing:
  press Tab to switch, add a learner or sign one out. Children sign in at
  school with a login card, or with the class code, their name and 3
  pictures; the same card or pictures open their progress on that
  computer again. `link` gets `SignIn`, `FindClass`, `Way` and
  `KeepOnSignOut`; `save` gets `Folder`.
- `pkg/proc`: the picture set of picture passwords (`Pictures`,
  `PictureAt`, `Picture.Image`, `Picture.Runs`), shared with
  halpwords-server's login cards and sign-in.
- **The web game can move house.** Ready for the move from
  `halpworld.github.io/halpwords` to `play.halpwords.com` (not live yet): a
  *We've moved* page for the old address (`web/moved`, `make build-moved`)
  hands the hero, word memory, own word lists, Hall of Fame and settings
  over in the new address's URL fragment, in parts if a save is very big.
  The game takes them in once, asks before replacing progress that is
  already there, and clears the address. AI helper keys stay behind. The
  cut-over steps are in `docs/RELEASING.md`.
- **Report from the pause menu.** "Report" sends a bug report (game
  version, system, seed, and crash.txt only if you tick the box) or an
  "I was upset by..." report, with an optional note, to the Halpwords
  team. Reports wait in a small queue while offline and are sent
  anonymously unless the game is linked. Set `HALPWORDS_SERVER` to use
  another server.
- **Race** (Play Together): in a race room, the host starts a race and
  every racer plays the same dungeon, from the same seed and word list, to
  floor 3. Hardcore rules, one class, nothing saved. The other racers show
  as small dots on the map, and the race ends with a results screen.
  `link.Play` gets `Race`, `Results` and `Report`.
- `pkg/raid`: the rules of a Boss Raid in halpwords-server's play rooms
  (`TimeLimit`, `BossHP`, `Damage`, `Streak`, `AttackEvery`, `DodgeTime`,
  `Dodged`, `StunTime`), `Grade` (the game's grading with a language's
  default rules) and `BossFor`, whose `Sprite` is the crowned boss.
- `pkg/race`: the rules of a Race in halpwords-server's play rooms
  (`Goal`, `TimeLimit`, `Report`), the `Judge` the server checks each
  racer's reports with (floors in order and not sooner than walking there
  takes, monsters no faster than they fall, cells on the floor, no
  running faster than the hero walks), and the `Reporter` that decides
  when a game reports.
- **Account: link the game to a grown-up's account** on the Halpwords
  website (title screen → Account). A linked game sends answers and play
  sessions in the background, gets assigned word lists (read-only, in Word
  Lists), progress from the grown-up's other games, and settings a grown-up
  set, which Settings then shows locked. It works the same offline, and
  unlinking keeps your progress and removes the game from the website's
  list too. The web version links too, keeping everything in the
  browser's local storage.
- **Assignment quests.** Word lists a grown-up assigns show as quests on
  the title screen (the next one in a banner, all of them under
  Assignments) and at campfires, with a progress bar and a due date.
  Choosing one practises its list, or starts an Adventure with only its
  words, as the grown-up chose. With the AI helper on, the Dungeon
  Director weaves the assignment's words into its floors.
- **Quests and hand-made maps.** *New Adventure → Quest* plays hand-made
  floors in order, with an introduction and an ending. A `.hwquest` (a
  quest) or `.hwmap` (one floor) file dropped on the window is checked and
  kept in the `quests` folder; one quest comes with the game.
- **Play-testing quests in the web game.** `?quest=<address>` in the web
  game's address fetches a quest file from the game's own website and
  starts it, saving nothing (for halpwords-server's map editor).
- `pkg/maps` (new): the `.hwmap` and `.hwquest` formats (`Map`, `Quest`,
  `ParseMap`, `ParseQuest`, `Load`, `Encode`) and their checks
  (`Map.Check`, `Quest.Check`, returning `[]Problem` with the cell), plus
  the names a map can use (`MonsterKinds`, `BossKinds`, `Traits`, `Themes`,
  `PuzzleNames`, `DoorPuzzles`, `ChestPuzzles`) and `FindWord`.
  `pkg/puzzle`: `OneWord` and `MakeWord`, a puzzle about a chosen word.
- **Gap-fill sentences in word lists.** A `>> sentence with ___ | answer`
  line gives a list its own cloze puzzles, used with or without the AI
  helper (not on scored runs). The answer must be one of the list's
  answers.
- **New list header lines**: `id:`, `version:`, `level:`, `source:` and
  `licence:`. Lines whose key starts with `x-` are ignored, so later lists
  won't break this version. Other unknown keys are still an error.
- `pkg/words`: `List` gains `ID`, `Version`, `Level`, `Source`, `Licence`
  and `Cloze []ClozeLine`; `words.Format(list)` writes a list back in the
  text format, so that it parses to the same `List`. `pkg/puzzle`:
  `FromLists`, `Generated.Add`, and `ClozeLine.Answer`.
- `pkg/words`: the Grimoire's numbers, so halpwords-server shows a
  grown-up what the child sees: `GrimoireSort` (`GrimoireWeakest`,
  `GrimoireListOrder`, `GrimoireAZ`, with `String`, `ID` and
  `ParseGrimoireSort`), `Memory.SortGrimoire`, `Memory.NewGrimoire`
  (a `Grimoire` of `GrimoireRow`s), `Distinct`, `Percent` and
  `Card.WatchOut`. And the Greek typing keys: `BetaKey`,
  `BetaCodeChart`, `BetaCodeLetter`, `BetaCodeMark`, `BetaCodeLetters`,
  `BetaCodeMarks`, `BetaCodeMarkGroups` and the `Mark…` constants.
- `pkg/settings`: a player's settings for one language, `Lang` (was
  `profile.LangSettings`), and the battle `Timer` (`Normal`, `Relaxed`,
  `Fast`, `Timers`, `ParseTimer`, `Valid`), with `Preset`. settings.json
  is unchanged. The Grimoire, the Greek typing field and the settings play
  as before.
- `internal/link`: the client for halpwords-server's game API (not used
  by the game yet). It links with a pairing code, keeps its tokens in a
  private `link.json`, queues answers and sessions on disk (at most about
  50,000; older answers fold into daily totals), syncs in the background,
  downloads assigned lists by ETag, merges the server's word memory, and
  works quietly with the server down.

### Changed

- **Shared packages.** `words`, `compete`, `puzzle` and `proc` moved from
  `internal/` to `pkg/`, and the AI safety policy and filter (`Policy`,
  `Clean`) moved from `internal/llm` to `pkg/safety`, so halpwords-server
  can import them. They are now a public API: changes to them are noted
  here. No change to how the game plays.
- `pkg/words`: `List.Source` (the file name) is now `List.File`; `Source`
  is the new `source:` header. `List.Format` (still grouped by tag)
  writes the new lines too.

### Fixed

- **An assigned list's title and group headings no longer go to an AI
  provider.** With your own AI key, the Dungeon Director was told both, and
  either could hold a child's name. It now hears only "Homework quest" and
  the words. `pkg/gameai`: `DirectorPrompt` leaves out the groups, so
  halpwords-server does too once it uses this version.
- CI and release builds use Go 1.26.12, which fixes known security problems in
  Go's standard library.
- **One tab of the web game plays at a time.** Two tabs shared one local
  storage, so a second tab could fork a suspended Hardcore run, take over
  another tab's QR pairing, or write old link tokens over fresh ones (which
  looked like a lost link). The game now takes a Web Lock before it reads or
  writes anything. A second tab says "Halpwords is open in another tab" and
  starts by itself when the first closes. Desktop builds are unchanged.
- **Assigned lists stay behind when the web game moves.** A teacher's or
  grown-up's assigned lists (and their audio) are no longer carried to the
  new address, where they sat unused; the moved game fetches them again
  once it is linked. The *We've moved* page says so. (`move.Exportable`)
- **"Is this you?" says where the learner belongs.** After a QR link it
  reads "Linked to Aoife (school)." or "(family)" when the server says
  which, and never shows a name beyond the learner's own. It works with or
  without the server change, so deploy order doesn't matter.
- **A Scribe's critical hit is judged on the real speed.** `combat.Damage`
  took only the Scribe's boosted speed, so a crit could land at about x1.34
  while the HUD showed x1.3. It now takes both and judges the crit on the
  real one, as PLAN says. Knight and Rogue are unchanged. (#59)
- **English contractions in Reverse puzzles.** `I'm` now matches `I am`,
  `don't` matches `do not`, and so on, in either direction. Shared package
  `pkg/words`: `Grade` with `words.English` expands contractions on both the
  typed text and the answer; no API change, so halpwords-server needs no
  change.
- **Riddles that gave the answer away or fitted two words.** Reworded
  `battle`, `war`, `I say`, `I teach`, `son`, `daughter`, `sister`,
  `brother`, `man` and `woman`. (#45)

- **A server-ended link no longer leaves old play to be sent.** When the
  server answers 401 `invalid_token` to a refresh (a grown-up unlinked the
  game, a family withdrew permission for progress, an adult was removed),
  the game now drops the queue, the runs not yet sent and the learner's
  parked events at once, and shows "The link to the account was lost.
  Your progress is still here; play since the last sync was not sent. Link
  again to keep syncing." The game can't tell these cases apart, so it
  takes the stricter reading. Before the first `/me` it doesn't know the
  learner yet, so it drops every parked entry in the folder. A
  `token_reused` answer (a refresh whose answer was lost) and an expired
  refresh token still park events for 30 days. A queue left behind by an
  unlink that couldn't remove it is dropped at start-up, only when the
  link state is known to be empty. No change to the wire or `pkg/`.
- **The game says when the clock is wrong, and why a run didn't count.**
  The game compares the server's `Date` header with its own clock. When
  they are more than 24 hours apart, a learner on a board sees "The date
  or time here looks wrong. Ask a grown-up to fix it." in Account. When
  the server refuses a run as `stale_run` or `implausible_run`, the title
  screen says once why ("A run didn't count: the computer's clock is
  wrong", "A run waited too long to reach the board" or "A run couldn't
  count on the board", each with "Your XP is safe!"). **Deploy order:** the
  web build can only read `Date` once halpwords-server#175 (CORS exposes
  `Date`) is deployed, so deploy the server first. Desktop builds work
  either way.
- **A learner's name and lock survive a damaged `learners.json`.** Each
  learner's folder now keeps `identity.json`: name, lock, wrong tries and
  lockout, and website learner ID. Rebuilding the list restores them, so a
  damaged or deleted `learners.json` no longer drops a child's lock or
  resets a lockout. A folder without the file still comes back as "Player
  N" with no lock. The file is written on a best effort basis and is
  copied by anyone who can copy `learners.json`, so it is no stronger a
  lock (see the README's privacy notes).
- **A failed save is no longer silent.** If the word memory can't be saved
  during a run, any scene shows "Could not save your progress: storage may
  be full" (once per run of failures), and unlocking a learner whose save
  fails says "Couldn't save: storage may be full."

- **Answers too long to type are never dealt.** The typing field took 40
  letters, so a monster or puzzle with a longer answer could not be
  beaten. It now takes 60 (`words.MaxAnswerRunes`, also a raid's answer
  cap: it was 40, so the server must be deployed first), and monsters,
  puzzles and practice skip an entry whose answer is longer, and a map
  lock that names one makes a random puzzle. `words.TooLong` and
  `List.TooLong` let the server warn a teacher; the map check does. A
  Daily or seeded run deals differently only for a list that has such an
  entry, and `ListHash` is unchanged.

- **Daily and seed runs now give the same monsters on every machine.**
  Monster HP and ATK are now whole-number maths, so they no longer round
  differently on Apple Silicon, and a few monsters have 1 more or 1 less
  HP or ATK than before (accepted, so one set of golden hashes serves every
  platform). `HALPWORDS_SEED` is now masked to a 30-bit seed like other
  seeds, and a floor below 1 is treated as floor 1. (#78, #79, #59)

- **A Daily counts only if it is finished on its own day.** A Daily run
  that ends after midnight, or whose day is unknown, is no longer
  ranked. The game says so when you suspend and at game over, and the
  unranked line fits the panel. (#58)

- **The "We've moved" page keeps secrets out of the address.** The page
  no longer puts the link files (refresh tokens and learner IDs), the
  queued and parked answers, `ai.json` (AI keys), `crash.txt` or the
  reports folder (what a child wrote in a report, and crash text) into
  the `#import=` part of the new address. The page and the game now
  agree on what moves, and a test compares them. Tokens already in the
  history of an old address cannot be taken back; sign out on a shared
  computer. (#66)
- **Importing moved saves is complete.** The saves land at the save
  root, not in the current learner's folder; the game starts over on
  them; and every folder is unlinked after its queued answers are sent,
  so no link file is left to be used again (the game links again at its
  new address). A learner who is not in the import loses their link files
  too. (#66)
- **Answers not yet sent survive a full local storage.** If the browser
  has no room, the game removes the queue file to make room for the
  parked answers instead of losing them, keeps the queue and sign-in
  state on disk if that fails too, and tries again on the next save.
  Another sign-in can no longer send a kept queue as another learner. (#66)

- **Sync keeps going when one part fails.** Lists, assignments, word
  memory, runs, ranks and audio each run even if an earlier one failed;
  the first error is shown. An unlink or a refused token still stops the
  rest. (#56)
- **A totals event is never changed after it was sent.** It is marked and
  saved before the request, so answers added after a failed or slow
  upload make a new event, and a killed game can't change one the server
  may hold. (#55)
- **Assigned lists are fetched again after one was dropped or skipped**,
  and the list tag is used only by the game version that made it. (#41)
- **Audio packs download in the background** with their own limits, don't
  make AI calls or a Play Together room wait, and stop when the learner
  is unlinked. A list whose pack keeps failing is tried less often. (#35)
- **Waking at a shrine undoes words that were first Perfect after it.**
  The hero and the word memory go back together. (#57)
- **Played time counts only exploring, battles and puzzles**, and the
  rankings check no longer fails an honest, quick run. Part 1 of #53; the
  rest of #53 is for the next round.
- **School sign-in is safer and easier to cancel.** The sign-in code is
  bound to this game with a PKCE verifier (an older server ignores it),
  tokens that arrive after Esc are revoked, Esc cancels a request in
  flight, and a rate limit says how long to wait. The remote-unlink note
  no longer says "on the website", and "1 second" is singular. (#67,
  #69, #70)
- **A sign-out on a shared computer no longer opens another child's
  progress.** After a sign-out or removal at school, the game plays as a
  new guest (no lock, no sign-in, a name it gave), or as one who played
  before with no lock and no account. Nobody with a lock is ever opened
  without the card or pictures. If it can't, nobody plays and the Switch
  learner screen comes next. At start-up a learner with a lock, or signed
  in at school, is not resumed; a grown-up's pairing-code learner is.
  (#38)
- **Sign in again keeps to its learner.** Signing in again to a learner
  who needs it opens that learner's folder and keeps their lock; the same
  server learner reopens it, another gets a new learner. Switching away
  cancels a sign-in again that was waiting. A damaged `link.json` or
  `learners.json` fails closed. Learners without a lock stay pickable, as
  before. (#38)
- **Typing S or W in the class name list picks the name you typed.** The
  list moves with the arrow keys only, so the letter jump no longer moves
  the selection a second time. (#46)
- **The keypad's number keys match the sign-in pictures.** Keypad 1 is
  the picture labelled 1, and so on. (#47, item 1; the rest of #47 is
  still open)
- **A lost refresh reply no longer throws away unsent answers.** Only
  `invalid_token` and `token_reused` from `/token` end the link, and a
  refresh is tried up to three times after no answer or a server error.
  When the link is lost, the answers not sent are kept for that learner
  in `link-parked.json` and sent when the same learner links again,
  never as another learner. They expire after 30 days (checked at
  start-up), and are not part of an export. The same events are never
  kept in the queue and the parked file twice. (#39)
- **New link tokens are used even when they can't be saved.** A full disk
  or local storage no longer leaves a used refresh token behind. The game
  writes them again on quitting. (#39)
- **Answers after a quit are no longer dropped as duplicates.** The next
  sequence number is saved after every upload, and when the server says
  the device's `last_seq` in `/me`, the game starts above it (a value
  below 0 or above 2^53 is ignored). The sign-in state is also written on
  close. (#54)
- **A school sign-in code survives a 403 `not_linkable`**, so the pupil
  doesn't start again. (#39)
- **School sign-in waits as long as it takes.** A slow or failed poll no
  longer ends the sign-in: the code is kept until it runs out, a 429 is
  waited out (up to a minute), and an old poll can't undo a newer code
  after Esc. (#37)
- **The sign-in screen finishes when the tokens are saved**, not when the
  first sync ends, and the first sync carries on in the background. Sync
  now shows "Synced." or why it failed, and "Syncing..." no longer stays
  up. (#36, #42)
- **A remote unlink leaves the Play Together room**, background syncs stop
  when a learner is switched or removed, and quitting offline no longer
  waits about 7 seconds. (#42)
- **A wrong article is no longer Perfect.** With articles optional,
  `la chien` for `le chien` is a slip with a "Check the article" tip;
  leaving the article out is still fine. (#43)
- **No Graze for another word's answer.** Typing the answer to a different
  word in the list (`mère` for `père`) is a Miss, and the game says which
  word it was. (#44)
- **Re-linking keeps newer word cards.** Progress made while unlinked is
  kept when the server's card is older. (#40)
- **A word card with a bad box number no longer crashes the game**, from a
  file or from the server. (#52)
- **Starting a new run asks before replacing the saved adventure.** The
  hero picker shows the saved hero and floor, and says when a Hardcore or
  Daily run can't be got back. The answer starts on No. (#48)
- **Closing the game saves your run.** Closing the window or the web page
  writes a suspend, as "Suspend and quit" does, so Continue picks the run
  up. A Hardcore or Daily run can be picked up once; a crash after
  resuming it still loses it. A Hall of Fame name typed when the game
  closes is kept. (#49, #50)
- **Small screen fixes.** Esc in the quest intro goes back to the hero
  picker, the AI Helper text fits the screen, the Hall of Fame Rankings tab
  shows its code box and hint, and a finished race asks for a second Esc
  while it is reconnecting. (#47)
- **Moving the web game never sends the link files.** Each learner's
  tokens, answer queue and parked answers stay behind. (#61)
- Test fixes: the learner tests no longer depend on the machine they run
  on (#63), and the web build's vet passes again (#65).

### Known limits

- **The web game keeps its files in plain text in the browser**, including
  the link tokens and answers not yet sent. On a shared computer, sign out
  or unlink when you finish, and clear the site's data when the computer is
  handed on. (#61)
- **The picture or card lock keeps classmates out at the keyboard.** It is
  not protection against someone who can copy `learners.json`: the
  pictures can be tried offline. (#62)
- **A learner linked with a grown-up's pairing code has no lock.** Anyone
  at a shared computer can pick them in Switch learner. (#64)

## v1.0.0

The first release: every milestone in [PLAN.md](PLAN.md) is done.

### Added

- **Music.** A chiptune composer writes each piece from a seed: a calm tune
  for each floor, drums for battles, a darker, faster theme for bosses, a
  quiet one by campfires, shrines and the merchant, and a lament when the
  hero falls. Tracks cross-fade and loop without a seam.
- **Sound & Screen settings**, on the title screen and in the pause menu:
  music and effect volumes, full screen (also remembered from F11), screen
  shake, and a CRT filter (off, soft or strong) with scanlines, curved glass
  and darker corners.
- **Juice.** Sparks fly off blows, critical hits stop time for a moment and
  hit harder on screen, defeated monsters crumble to dust, gold showers out
  of chests, seals break in a burst of runes, and healing and level ups
  glow. Damage numbers pop in and settle.
- **An app icon**, drawn in code from the game's own art, for macOS,
  Windows, Linux and the web page.
- **Release builds**: a universal macOS app, Windows (x64 and Arm), Linux
  and the web, stamped with their version, with checksums. The web version
  has a loading screen.
- **Crash reports.** If the game crashes it writes `crash.txt` to the user
  folder, to send with a bug report.
- **Bigger starter lists.** Each language now has about 100 words (was
  about 20), in themes: animals, family, home, school, food, the body,
  numbers, colours, verbs, gods, adjectives and the dungeon. Every word has
  a riddle, so the riddle bank has grown from 54 to 180.
- **A balance simulation.** Typing bots of three skills play the dungeon
  with every class; `make balance` prints the tables and tests keep the
  balance within bounds.

### Changed

- **Balance**, from the simulation. The dungeon now gets harder as you go
  deeper, instead of easier:
  - Levels take longer: level *n* needs 8*n* + 4*n*² XP (was 12*n*), so a
    hero is about level 12 on floor 12 rather than 21.
  - Monster attack grows 22% a floor (was 15%); their HP still grows 15%.
  - Bosses have about 40% more HP and 1 more attack, so they are a real
    fight.
  - DEF can take off at most two thirds of a blow.
  - Every class gains DEF on even levels. The Knight starts with DEF 1
    (was 2); the Scribe starts with 30 HP and gains 6 a level (was 28 and
    5); the Rogue starts with DEF 0.
- Monsters on the first three floors ask for words of difficulty 6 or
  more, so a quick typist still needs a few words a fight now that the
  lists hold very short words.
- `make vet` (and CI) runs staticcheck.
- The pause menu is a little more compact, to fit Sound & Screen.
- Quit is not on the title screen in a web browser, where it did nothing.
