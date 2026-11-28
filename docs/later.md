# Later: what is written down and not built

Recorded 2026-09-07, four days after the first commit. This file is the one
home for everything the portal does **not** do yet: rooms that were
brainstormed, variants that were designed and set aside, decisions still open,
and ideas pondered for a tight-living community. What *is* built lives in
`README.md` (rooms and stack), the village's context file in its deploy repo (the villager job
each room serves) and `CLAUDE.md` (the invariants). Nothing here is a promise.

**The rule that governs this whole file**: no room ships before the houses ask
for it, after about four weeks of using what exists. Every row below is a
hypothesis until a house says otherwise, in the Tavern itself.

## Designed and set aside

Each of these has a written argument. Build from the argument, never from
memory.

| Item | Where the argument is | What it would cost |
| --- | --- | --- |
| `houses.left_at`, the soft ending of a stay: devices and invite revoked, the row kept and flagged, faded to the bottom of the Houses room, reversible by a steward | `design-membership.md` § Off-season, and ending a stay | One column, a handful of filters. Replaces deletion as the exit only if a deletion ever hurts |
| A "Commons" super-room holding Projects, Campground and a future Archive behind one tile | `design-more-rooms.md` § Navigation, option F | One more tap to every room in it. Earns its place only when Home tiles pass about eight |
| Task due reminders, read off `due_at` and one `reminded_at`, like tool returns | `design-more-rooms.md` § Push | A second nudge loop in `remind.go`. No counter, ever |
| Steward button that clears camp labels older than 12 months | `design-more-rooms.md` § Privacy | One endpoint, one button. Waits for the privacy note |
| Narrowing "any house may edit an event" to the creator and stewards | `CLAUDE.md`, provisional invariant | Waits for a reduced viewer role, which waits for volunteers who are not villagers |
| Sorting contacts by the date a number was added or last updated, beside the alphabetical order. The owner said "maybe later" (2026-09-28) | `CLAUDE.md` § the phone book; `sortContacts` in `Contacts.tsx` | One comparator and a toggle. Under a date order the letters give way — a date has none to thumb |
| Links to the counting rooms' rows — a camp row, a due, a duty — and a page of its own per event (option B), once the 60-day window is decided. The rest of links to one entry is built (2026-10-08) | `design-links.md` § Which kinds, § Address options | A line in `KINDS` (`links.tsx`), a `data-entry` and a landing per room; a page and a `GET` route per kind for B |
| Slovenian case in the run banners. A destination is free text a house typed, so "v " + text prints "v Ribnica" where "v Ribnico" is correct. All three banners have it — the run created, the run moved, the run called off | `server.go`, the run notifications | The case-free form is "smer Ribnica" ("vožnja smer Ribnica"), applied to all three at once so they still read alike. Three strings and their pins in `banner_test.go` and `TestMarketEdits`. The order banners (`runWords` in `server.go`) do not repeat it: the shop a house typed sits after a colon, "zbira naročila: Amazon", "Odpade naročilo hiše Zeleni Volk: Amazon", and the pins in `banner_test.go` and `TestRunKinds` hold them to it |

## Brainstormed rooms, ranked by how often a village would reach for them

Carried over from the owner's planning notes, abstracted. Version labels are
the original guess, not a schedule.

| Idea | Building | Why | Version | Risk |
| --- | --- | --- | --- | --- |
| Seed and seedling exchange, harvest surplus | Market, a seasonal shelf | Spring and August peaks. Same shelf as give-aways with a "seeds" tag | v1 | Low |
| Bulk orders: firewood, feed, gravel, insulation — **built 2026-09-28 as an order run** (`runs.kind = order`): one house places it, the others add their needs before it closes, one delivery | Market, Runs & orders | One delivery, shared freight. **The app records the order, never the money**: no amount, no shares, no who-owes-whom | built | Money among neighbours. A list, not a ledger |
| Visitors board: who hosts guests this weekend | Watchtower | Dogs, gates, strangers on the path | v1 | Low |
| Photo wall, a chronicle | Tavern | The village sees itself grow. Photos already live in the database as BLOBs | v1 | Storage grows with the years |
| Seasonal map skin | Map | The game feel. The map changes with the real season | v1 | Low |
| Fields: growing plans per house | New room | What grows where, what is planted when | v1 | Only if houses garden together |
| Almanac: per-house frost log | New room | Frost pooling is this site's binding constraint. A shared record of first and last frost per place is worth more than any forecast | v1 | Needs a habit, or it stays empty |
| Archive: village knowledge base. Valves, pipes, who to call, how the water system works | New room | Infrastructure knowledge lives in a few heads | v2 | Needs a steward or it rots |
| Skills board: who welds, who has a chainsaw licence | Archive, opt-in cards | Useful the day something breaks | v2 | Privacy. Opt-in only, each house writes its own |
| Duty roster: mowing common ground, snow, water system | **Built** behind the `roster` switch, off by default (`docs/design-more-rooms.md` § Duty roster). The village that built the portal leaves it off | Only if the collective has duties | — | Builds resentment if the roster is not the collective's own idea: a steward writes the duties the village agreed, nothing assigns a house |
| WhatsApp one-time-code login | Gate | Replaces the invite link | v2 or never | Meta's Business API, a per-verification fee |
| Moving into the collective's own website | Deploy | One address for everything | v2 or never | The collective asks for it |
| Renown points, quests, leaderboards | — | **Never, unless the houses ask.** Counted reciprocity turns into debt | — | High |

## Pondered 2026-09-07: what a tight-living community could still want

Ordered by how much each would beat "scroll up in the WhatsApp group". Each
respects the invariants: no tallies, no money, nothing public, nothing on the
cadastre about who sleeps where.

1. **Cold pools on the map.** The priority-flood that found the streams also
   finds the sinks, and a sink is where frost settles. One more JSON file from
   the same terrain pipeline, one more component beside `Water.tsx`, and the
   Almanac has a map before it has a table.
2. **One real thermometer.** The forecast panel is a town away and must never
   become a frost source. A cheap sensor at the cold pool posting to the backend
   would be the one measurement the village owns. It turns the Almanac from a
   diary into an instrument. Hardware, so a separate decision.
3. **State of the commons.** Pump on or off, road passable, gate broken, event
   ground mown. Each shared thing has a current state, a last note and who wrote
   it. It is a need that never closes.
4. **Knowledge pinned to a place.** The Archive as map pins: the main valve, the
   hydrant, the septic lid, the meter. A newcomer taps the map instead of asking
   who remembers. Infrastructure on the map is not tenancy on the map, so the
   cadastre rule holds.
5. **Who is here.** The Watchtower says who is away. The inverse, who is in the
   village this weekend and who hosts guests, answers the dog, the gate and the
   stranger on the path. Same privacy line, same logged-in app, and it folds
   the visitors board into a room that exists.
6. **The year's wheel.** Chimney sweep, winterising the water system, the spring
   clean of the event ground. A recurring event with no assignee. The roster
   risk disappears when nobody is named.
7. **A thing for a day.** A shared trailer or the good chainsaw booked for
   Saturday. The tool shed already knows who holds a thing. A date on the loan
   is one column.
8. **Wildlife log.** "Bear seen by the upper road, Tuesday evening." Not an
   alarm, because an emergency is a phone call. A dated list is local knowledge
   that otherwise lives in a few heads.
9. **Consent, not votes.** Wish options are findings and nothing ranks them. A
   proposal room could work the same way: a thread where only a reasoned
   objection is a state, and no objection after a date means agreed. This is a
   governance decision for the village to make in a room, not a feature to
   ship quietly.
10. **The village book.** The export already holds every post, event and photo.
    A yearly PDF from it is a chronicle nobody had to write.

The best next feature this week is none of these. It is a pinned post in the
Tavern asking the houses what they miss, and then four weeks of listening.

## Open decisions that block nothing today

Questions only the village that built the portal answers — its treasurer, its
codex, a second steward, its push default, and its adoption of the privacy note
below — live in `mokri-potok-portal/.claude/context/village.md` § Open
questions for the collective (moved there 2026-10-21).

| Decision | Who answers | Recorded where once decided |
| --- | --- | --- |
| The one-page privacy note every village's portal owes its houses, with a line about campers, **a line about agents** (an away-notice can be read by a neighbour's assistant, as it can by a neighbour's phone; the argument for putting the Watchtower on the agent surface only works if the village is told), **a line about the phone book** (the contacts room holds numbers of people *outside* the village — a well-driller, a vet, an office — who never joined and cannot switch anything off, and an agent reads those too; the argument for keeping the room to numbers a tradesman hands out anyway, and against it ever growing a field about a person), **a line about birthdays** (a person's name, year and maybe hour of birth; every house and every house's agent reads it, the export carries it, any house may write anyone's down — the form asks for the person's yes, nothing enforces it), **a line about the feedback door** (what a house writes there, and a reply address if given, go to Resend, an email processor, and the builder's inbox; no table keeps them — until email is wired they sit in the container log), **a line about the gate** (since 2026-11-02 the houses' names, crests and colours are on a public page, for anyone who finds the address) and **a line about the calendar feed** (since 2026-11-03 a house may subscribe its Google calendar, and Google then keeps a copy of the village's events and work parties — titles, places, notes, who called them — on its servers; `design-calendar-feed.md`) | The owner, a lawyer confirms; each village's board adopts it for its houses | A new `docs/privacy.md` |
| Links are clickable in task notes (owner's ask, 2026-11-27) and in project and event notes (owner's yes, 2026-11-28), and still plain text in a run's, an away notice's, a contact's, a tool's, a camp row's and a roster turn's notes. Each is `Linkify`, one line. Not in a due's notes without the owner's word: a link there is a payment link, which `CLAUDE.md` § The dues ledger refuses. Put to the owner 2026-11-28 as a yes/no; a no deletes this row | The owner | `Market.tsx`, `Watchtower.tsx`, `Contacts.tsx`, `ToolShed.tsx`, `Camp.tsx`, `Roster.tsx` |
| A project's action row (Share, Edit, Back to planned, ✓ Mark finished) does not wrap, so at 360 px the last button runs past the screen's right edge and is cut (seen 2026-11-28 in the demo, as a steward; not caused by that day's notes change). The fix is to let the row wrap. Put to the owner 2026-11-28; a no deletes this row | The owner | `Projects.tsx`, the project page's header |
| The Market wishlist is parked (owner, 2026-11-27). Before it is unparked: its asker is told a purchase only by a push, and quiet hours drop it, so a purchase marked 21:00–07:00 — or for a house with no phone subscribed, or the kind muted — leaves the asker's list unannounced, and the push's tap opens a list where it is gone; this breaks § Quiet hours' "everything waits in the app". The fix offered: the asker's own bought ask stays on its page as "bought by ‹house›", seen by the asker alone. And what unparking makes it: on for every village as built (`Default: true`, and no steward option — the flag's removal alone would leave an ordinary switch, off by default, that a steward flips and the demo seeds on), or a steward switch after all. Unparked, it owes again what parking took off this list: a line in the privacy note (what a house asks to be bought is read by every house and every house's agent until it is bought; who bought it and whether it was paid back stay with the buyer) and the wishlist in the landing's Market caption. The village's one ask was deleted by hand on the owner's word, 2026-11-27 (`mokri-potok-portal/deploy/infra-log.md` § 12), and its house was not told by the app: the owner tells that house, or the group, that the tab is gone and the ask belongs in Needs | The owner: the house now, the rest when he unparks it | `CLAUDE.md` § The Market's wishlist, `docs/design-more-rooms.md` § The Market's wishlist |
| The gate lists every house with a PIN by name, crest and colour, publicly, so a person taps theirs (owner, 2026-11-02: "might not be secure, but let's do it for now. Maybe later we can find out better ways"). Ways that keep the names off a public page: the house typed instead of tapped; the doors shown only to a browser that once signed in here (a cookie that names no house, only "this browser has been in"); passkeys, which need no house picked at all (`design-sessions.md` F). The privacy note owes the village a line meanwhile: anyone who finds the address reads which houses the village has. Nothing keeps a search engine from it either: a crawler that runs the gate's script fetches `/api/doors`; a `robots.txt` that disallows `/api/` would close that (check the demo's gate, which reads `/api/demo/houses`, need not be crawled). And a village whose house names carry a family's name publishes a list of households beside an aerial photo — the owner checks this village's names once (review, 2026-11-03) | The owner | `CLAUDE.md` § Nothing is public, `design-sessions.md` § The PIN |
| A house cannot see or undo its own PIN lock: only a join by the link clears it, so every lock a stranger makes at the public gate — three taps per house, all ten from one address in about 25 minutes — lands on the steward, and can be made again right after. Proposed (review, 2026-11-03): a phone of the house that is still signed in sees a 🔒 line in Houses and clears the lock with one tap, and the gate's locked text says so. Also: the count never decays, so a housemate's mistype of weeks ago still counts against the next person | The owner | `CLAUDE.md` § Codes and PINs, `auth.go` § PINs |
| The landing's Tavern caption at `portapagi.com` owes the calendar subscription (built 2026-11-03: a house adds the village's events and work parties to its own Google or Apple calendar), by `CLAUDE.md` § The repos' rule that a room's new feature joins its caption at the next landing roll. Not written: `porta-pagi-cloud` was not reachable from the session that built it. Also owed there since 2026-11-02, if the page says how a house gets in: the PIN in place of the pairing code | The assistant, at the next landing roll | `porta-pagi-cloud/site`, §11 of its plan |
| Whether a phone offers to keep the PIN (`current-password` on the gate's PIN field, the house's name as the username) is unverified on an iPhone; the field where a PIN is chosen asks for nothing, so Safari offers no strong password there | Any house with an iPhone | `Pin.tsx` |
| `AUTOINCREMENT` on every table with an id, so a deleted entry's id is never given to the next one. The owner said add it if doable (2026-10-08). It is: a rebuild of 26 tables as one migration run with foreign keys off, which the runner cannot do today, rehearsed on a backup; `design-links.md` § What a link does has the steps. Waits for a turn of its own, as a migration a village must rehearse | The owner: does "26 tables rebuilt, a runner change, rehearsed on a backup" count as "without issues"? A yes is the go | `design-links.md`, `store.go`, the migration |
| Links to one entry are built (2026-10-08; the owner accepted the WhatsApp cost, no button on the away card). Still open: `ghost` (the assistant's pick, built) or `lesser` for the 🔗 button, and whether events get a page of their own once the 60-day window below is decided. Until `AUTOINCREMENT`, a codex section's link carries no day, so a reused section id opens the newer section | The owner | `design-links.md` § Open, then `CLAUDE.md` § A link to one entry |
| The session cookie (rolled 2026-10-08) rests on Apple's documented rule until one phone shows it: the owner's iPhone, a Safari tab, the portal not installed, opened again after a week of other browsing — still signed in, or not. Also not known: whether the home-screen app on iOS shares Safari's cookie jar | The owner, a week after the roll | `design-sessions.md` § A, `CLAUDE.md` § A session is a cookie and a drawer |
| The roster prints a faint 0 for every house, a house with no phone in the portal included, which can never write a turn. Keep it; let a steward enter a turn for such a house, the line saying who entered it; or draw no row until a house has written its first turn (review, 2026-09-28) | The owner | `docs/design-more-rooms.md` § Duty roster, `Roster.tsx` |
| `listEvents` returns only the last 60 days, so a past event older than that leaves the calendar, while `CLAUDE.md` says a past event never does. Found by the demo seed agent, 2026-09-28; looks like a bug, not a decision — fix or reword. Since links to one entry (2026-10-08) a villager sees it: a link to an event older than 60 days says "may have been deleted" for an event that exists | The owner | `server.go` `listEvents`, `CLAUDE.md` § calendar |
| A Slovenian-speaking house checks the room names, the Houses subtitle and the MCP key box (`design-mcp.md` § The Houses room), and since 2026-10-07 the almanac's lines (the full moons' months, the eclipse lines — "Polna luna" over "ščip" is the owner's pick, 2026-10-07, until a Slovenian house says otherwise; the pill for *celestial* reads "nebo", the owner's pick, 2026-10-08) and the birthday words, and since 2026-10-08 the weather's paging words the assistant coined: "Prejšnji dnevi" / "Naslednji dnevi" on the arrows, "Podrobnosti pri ARSO" on a day's link ("na ARSO" or "Podrobnosti: ARSO" may read better), and a day's label "pon. 26." — the weekday and the date joined by a space, not the comma Slovenian dates carry, because "pon., 26." wraps on a 375 px phone; and since 2026-10-10 the licence lines in the steward's settings ("Vas je prerasla brezplačno licenco", "Licenca je potekla") | Any house | `i18n/sl.json` |
| Stewardship on an MCP key. None today: an agent has no confirm dialog and the steward routes are the ones a confirm dialog guards. The owner left it open — "later key might carry stewardship". One line in `requireHouse` | The owner, when an agent needs to export or create a house | `CLAUDE.md` § A door for agents, `design-mcp.md` § Decisions |
| OAuth for MCP clients that demand it (claude.ai connectors). A static key in a header is the whole auth story today | The owner, if a house uses claude.ai and not Claude Code | `design-mcp.md` § Decisions |
| Deletes through MCP. None today: a phone gets a confirm first. Would come as one `delete_*` per table with the route's own owner-or-steward check | The owner, if an agent ever needs one | `design-mcp.md` § The tool surface |
| The demo's first language. `CLAUDE.md` § The demo village and `README.md` say `pt,en`; the demo on the VM (gaias-choice `deploy/app/compose.yaml`) and the local `pagi-demo` preview run `en,pt`, so a visitor lands in English. Found 2026-10-07 when the preview moved here | The owner | `CLAUDE.md` and `README.md` § The demo village, or the two configs |
| What a household without land calls itself | The household, when the first one joins | `design-membership.md` |
| Reordering codex sections in the app. New sections append; the order the import set is the document's | Any house, if a new section ever belongs in the middle | `Codex.tsx`, one `ord` field |
| The offers' `joint` tag beside order runs. A give-away tagged `joint` rings "starts a joint order", but an offer is claimed by one house, so it cannot hold who wants what; an order run can. Either `joint` goes (existing rows read as give-aways, the MCP tag list shrinks) or it is kept for a different thing — the share-out after the delivery, "12 sacks came, 3 spare, who wants one" — and renamed to say so. Nothing removed until then | The owner | `CLAUDE.md` § Push, the Market's offer kinds |
| Since 2026-09-28 the Market's pickers no longer offer `joint` for a new give-away (the orders review: two 📦 pickers for one idea); an existing `joint` row keeps it when edited, and `create_offer` still takes it. Whether it goes for good or comes back as the share-out after a delivery is still the owner's | The owner | `Market.tsx`, `mcp.go` |
| How long an order stays on the list. A run leaves it a day after its cut-off, which fits a car; an order's delivery comes days later, and until then the needs on it show no 📦 on their card. A delivery date, or "leaves the list when the driver marks it arrived", would fix it — the same one-column shape either way | The owner, after the first real order | `server.go` `listRuns` |
| The village's promise that its portal runs with the product repo gone is only literal with the image on the box: a `docker save` tarball beside the nightly backups, refreshed by the same cron. Today the image lives only on GHCR under a mutable tag | The owner, before a second village pays | `porta-pagi-cloud/docs/commercial.md` §13 |
