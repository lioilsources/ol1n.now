# App catalog

Per-app notes: store links, release quirks, where the content comes from.

## App Catalog

Current apps (in `apps/`): audioscanner, beenhere (Been Here), behanek (Běhánek), djfy, doggiowars, doodlebugs,
elftonplayer (Elfton Player, repo `ol1nplay`), hajanek (Hajánek), handwrittenstickers, immunorun (repo `BioDefenseRogue`), kindlify, kirian (Kiran), kittens,
lexify, mangaprompts, memeshorts, mirrorbooth, mutants, ol1nllm, orbitrontactics,
poetrystream, puff, storyteller, swypekids, terrareality, ugcfactory, ugcmarket (Ol1n Market), webtoon,
chess4princesses (Šachové království), rattleramp (repo `ChrestysSkatepark`),
fotballsimulator (Fotball Simulator), kaceny (Kačeny; default branch `master`), smpl16 (SMPL16, repo `Sample16`),
metropole (Metropole, repo `GTT`), sjezd (Sjezd; web only, `play:` → GitHub Pages, icon from `public/icon.svg` via `npm run icons`).

Five were added on 2026-10-04 for their artwork rather than for a build, and their pages
lean on the visuals gallery. None has a real app screenshot: what sits in
`screenshots/raw/desktop/sheets/` are the projects' own mockups and review contact sheets
(the ones `$DEV_ROOT/review-hub.html` links to), captured from the sheet HTML with
`scripts/shoot.mjs` at 1440×900 @2x. Each app's `i18n/cs.tsv` therefore renames
`sec.shots_desktop` to say so ("Makety a revizní archy"), instead of passing a sheet off as
a desktop build. The memeshorts sheet is shot only as far down as the flux-schnell rows —
the anime rows below them are the unverified-licence line — and its two Wan 2.2 clips are
under `raw/mobile/clips/`. Their icons are derived from their
own art (the Flutter projects still carry the default logo). **kittens**, **mutants** and
**handwrittenstickers** have no release yet. **immunorun** links a pre-release APK
(`v1.0.0`). **memeshorts** is a Go CLI with no GitHub repo at all — `repo:` is empty, so
`make fetch` skips it, and its `i18n/cs.tsv` rewords `dl.empty` so the page does not
promise builds.

**ol1nllm** is invitation only: every build carries a Cloudflare Access service
token, so its releases hold no files (Ol1nLLM PR #59) and iOS/Android go out through
TestFlight and Firebase invites. `desktop:` is empty and `i18n/<lang>.tsv` rewords
`dl.empty` in every language; the GitHub link stays (the repo is public, the token is not
in it).

**storyteller** was private until 2026-09-26 and is now public, so `make fetch` resolves it
like any other app. Its default branch is **`master`**, not `main` — as is fotballsimulator's, the only two in the
catalog.

While it was private it **took the whole deploy down**, and the trap is worth keeping in mind
before adding another private repo here: `gh api` answers a 404 with an error *object* on
stdout and a non-zero exit that `|| true` hides. The object is neither empty nor `[]`, so the
emptiness check waved it through and the `jq` after it died with `Cannot index string with
string "draft"` — exit 5, `make: *** [fetch] Error 5`, Pages never published (run 100,
2026-09-26). `fetch_app` now checks that the response `type` is `array` before touching it, so
an unreadable repo costs that app its download buttons and nothing more.

**ugcfactory** got its first public release only on 2026-09-25 (`v1.0.0`); until then it had
no release workflow at all (just `firebase-android.yml` + `testflight.yml`) and its page
showed "Buildy brzy k dispozici" while advertising `desktop: macos`. Its `release-macos.yml`
is the odd one out: the Flutter root is **`app/`**, not the repo root, it pins no Flutter
version (matching that repo's other workflows), and it has `workflow_dispatch` so the build
can be smoke-tested without burning a tag. It ships macOS only — `app/windows` and
`app/linux` do not exist.

**Pilot call-out.** `pilot: <offer id>` in the front-matter marks an app that is looking for
its first pilot customer (added 2026-12-18: terrareality → `reality`, megajob → `rekonstrukce`,
predavka → `gastro`, pmtracker → `firmy`). The app's card on the index and the app page's hero
get the badge `badge.pilot` („Hledám pilot“); the hero also gets the button `pilot.cta`
(„Chci pilot“) to that offer on the business page:
`business.html#<id>` in Czech, `business.<lang>.html#<id>` where the offers are translated,
`business.en.html#<id>` (with `hreflang="en"`) in every other language. The id is the
`data-skin` of the offer's panel, because that is what `show()` in `store.js` matches the hash
against — the panel's element id (`#panel-<id>`) opens the first offer instead. An id no panel
carries is dropped with a build warning, and `TestPilotOffersExist` fails on it (`make test`).
Remove the key when the pilot is found. Code: `cmd/build-site/pilot.go`.

**Store links.** `appstore:` / `playstore:` in the front-matter render after the download
buttons as home-screen style tiles (`assets/img/store-{appstore,playstore}.svg`, hand-drawn
look-alikes, name underneath, `.store-icon` in `store.css`); `testflight:` / `contentdb:`
stay plain secondary buttons. **kirian**, **poetrystream** and **puff** are on
Google Play, so their Android APK is not offered any more: kirian and poetrystream set
`artifacts: macos,windows,linux`, puff (mobile only) sets `artifacts: none`, which makes
`make fetch` write no manifest at all. An app with store links and no manifest shows
just the store buttons — `downloads_html` withholds "Buildy brzy k dispozici" when
`store_links_html` has anything. App Store ids (seller "Olin Vorechovsky"): kirian
6774868017, poetrystream 6767237393 ("Poesie Simona Clinae"), puff 6808586613, lexify
6784602743, mirrorbooth 6767824892 ("Mirror Booth Photos"); the `apps.apple.com/app/id…`
form is used so Apple picks the visitor's storefront. Play ids: `com.ab.kiran`,
`com.ab.PoetryStreamSC`, `com.ol1n.puff` (developer "A+B"). Toonfork (`webtoon`) is on Play as `com.ol1n.webtoon` since 2026-11-12
and sets `artifacts: macos`, so the APK button is gone. Lexify and MirrorBooth are
not on Play (2026-10-19), so they keep the APK button.

All are standalone binaries except **doggiowars**, which runs inside Luanti (ex-Minetest) —
no per-platform executable, so it sets `artifacts: mod` (a platform-agnostic `.zip` bucket in
`fetch-artifacts.sh`, opt-in because that pattern would otherwise match the Flutter apps'
macOS/Windows zips) and can carry a `contentdb:` link.

As of `DoggioWars@v2.0.0` it is a **standalone game, not a mod**: it installs into `games/`
rather than `mods/` and no longer needs Minetest Game. Install instructions must say so.

The unpacked folder has to be named **`doggiowars_game`**. For a game the folder name is the
game id, except Luanti strips a `_game` suffix — the same reason `minetest_game` has the id
`minetest` — so the id stays `doggiowars` and existing worlds keep loading.

There is exactly **one** ContentDB package, `lioilsources/doggiowars_game`, titled
"DoggioWars" and typed `game` (approved 2026-08-14; before that its page 403'd as a draft).
The old mod package was renamed into it rather than left standing beside it, so
`/packages/lioilsources/doggiowars/` is a 302 to the game and no rival "Doggio Wars" package
exists — the author's profile and `api/packages/?author=lioilsources` both list this one and
nothing else.

Since v2.4.0 the repo has a **release workflow** (`.github/workflows/release.yml`, first run
2026-09-25): pushing an **annotated** `v*` tag ships to both places, and the tag's message
becomes the release description on each. `git tag -a v2.4.0 -m "…" && git push origin v2.4.0`
is the whole procedure. What it does, and what still has to be done by hand:

1. **GitHub Release** (what the store links to): the workflow runs
   `git archive --format=zip --prefix=doggiowars_game/ <tag> -o doggiowars-<tag>.zip` and
   attaches it. The `doggiowars_game/` prefix is what makes the folder name
   unmistakable on unpack. `git archive` honours `.gitattributes` `export-ignore`, which is
   how `Prompts/` and `play.sh` stay out; `roblox/` deliberately ships.
2. **ContentDB** is only published automatically once the repo has a `CONTENTDB_TOKEN`
   secret — it has **none today**, so that step exits 0 with a warning and the game reaches
   Luanti players a day late over the daily poll below (that is what happened to v2.4.0).
   Set it with `gh secret set CONTENTDB_TOKEN -R lioilsources/DoggioWars` (ContentDB →
   Settings → API Tokens) to make it immediate.
   ContentDB builds its own zip from git. Its git update detection polls **once a day**
   (no webhook on the repo), so a fresh tag shows up there a day late; the UI's Create
   Release, or `POST /api/packages/lioilsources/doggiowars_game/releases/new/` with
   `{"method":"git","title":"vX.Y.Z","ref":"vX.Y.Z"}` and a Bearer token, publishes it at
   once. The POST returns immediately with `commit: null` and `size: 0` plus a `task` URL —
   the import runs asynchronously, so read the release back from
   `api/packages/.../releases/` to confirm the commit and size landed.

**terrareality** (added 2026-10-16) is not a store app but a web platform plus a Flutter app,
both unreleased: `repo:` is empty (`lioilsources/terrareality` has no releases, so `make fetch` skips it), `desktop: Web`
only produces the badge, and its `i18n/{cs,en}.tsv` reword `sec.downloads` / `dl.empty` so the page
says it is not public yet. Its screenshots (`raw/desktop/web`, `raw/mobile/web`, numbered in the order
of the description) were taken with Playwright from a local dev stack of the `m8-launch` branch
against a separate throwaway database: fictional names, `example.com` e-mails, offline (mock) AI, and
flat photos from Unsplash (Unsplash License) uploaded as listing photos. The phone shots are the web
at 390 px, not the Flutter app. The page text is sourced from that repo's `PLAN.md`,
`docs/04-user-testing.md` and `docs/runbooks/launch.md`; refresh the status section when the pilot
moves.

**predavka** (Předávka, added 2026-10-18) is a client pitch for a kitchen/floor coordination
prototype (repo `lioilsources/Kitchen`, public, no releases). `repo:` is empty on purpose so the
page carries no GitHub link, and `i18n/cs.tsv` rewords `sec.downloads` / `dl.empty` (installed on
site, not downloadable). Its screenshots are the real displays — the built-in web pages and the
Flutter app's web build — fed by `go run ./tools/scenarios -serve :8093 -scenario rush -app
apps/display/build/web` in that repo (scenarios `empty`, `few`, `rush`, clock frozen), shot with
`scripts/shoot.mjs` at 1280×800 @2x and 402×874 @3x. `pages/features.html` ("Jak to funguje")
borrows them by path; its status section lists what the pilot still has to verify — update it
when the pilot happens. The page promises "no monthly server fee"; since 2026-12-18 the sentence after it
says that operation and maintenance are charged monthly and links the `gastro` offer (in `meta.md`,
all 44 `i18n/<lang>.md` and `pages/features.html`; the link goes to `business.<lang>.html#gastro`
where the offers are translated, else to the English page). No amount on the app page: the price
lives in the offer only.

**megajob** (MegaJob, added 2026-11-27) is a renovation coordination tool (plan in the MegaJob
project's `Prompts/`). Since 2026-12-18 the page no longer says that the app does not exist: the
app is in closed testing (TestFlight). Since 2026-12-31 the app repo has a tester prerelease
(`v0.1.0-alpha.1`) with an APK: `artifacts:` stays empty, so `make fetch` takes the APK through
the default buckets and the page shows an „Android (APK)“ download button, and the status text
says the Android test version can be downloaded on the page. The IPA and AAB assets are not
linked. There is still no store listing, so the store keys stay empty and there is no store
badge. The status text says only „přihlášení“ with no method (no SMS code, no phone
number): the sign-in method is changing to e-mail (owner's decision of 2026-12-19). Real screenshots are not on the page
yet; they will be shot from the demo job described in the MegaJob repo's `docs/demo.md`.
Everything pictured is still a wireframe:
the visuals gallery and `pages/features.html` are rendered from `apps/megajob/wireframes/`
(see `docs/galleries.md`), the screenshot sections stay empty on purpose, and names and
addresses in the drafts are made up. `icon.png` is a placeholder (white M on #2f6fed).
No MegaJob prices on the page — only „základ zdarma, placené doplňky“.

**pmtracker** (PMTracker): the list „Co zatím nečekat“ in `meta.md` and in all 44
`i18n/<lang>.md` states what the tester build really lacks (checked against the app repo on
2026-12-18). Every limitation is one bullet so it can be dropped on its own, in all 45 files at
once. „Zapomenuté měření se samo nezastaví“ was dropped on 2026-12-19, when the auto-stop
started running on the backend the tester build uses (the session ends by itself after 12 hours
and the entry is flagged). The next one expected to go is „Verze pro iPhone zatím pro testery není“ once an
iOS build reaches testers. The page makes no promise about an offline mode in that list.

**commander** (Commander, added 2026-12-01) is a product that does not exist yet: a two-panel
file manager driven by dragging commands (plan `COMMANDER_PLAN.md` in the Commander project's
`Prompts/`, the source of every text on the page). `repo:` is the public app repo
(no releases yet, so the page shows „Buildy brzy k dispozici“ and no store badge); the nine
questions in „Řekni, co ti chybí“ of `pages/features.html` open a new GitHub Discussion in the
Ideas category with a prefilled title. Everything on the
page is a draft rendered from `apps/commander/wireframes/` (see `docs/galleries.md`); the
screenshot sections stay empty on purpose and file names in the drafts are made up.
`icon.png` is a placeholder (two teal panels on #0000AA). The page avoids the trademarked name
of the classic DOS commander („klasické commandery“). `play:` is the web demo (practice files, wasm) deployed by the app repo's CI to its GitHub Pages.

**webtoon** (added 2026-10-18) is an unreleased project (Go backend + Flutter app + Python
prototype in the public repo `lioilsources/Webtoon`, no releases), so `repo:` is empty and
`desktop: Web` only produces the badge; `i18n/cs.tsv` rewords downloads and the empty desktop
section (the app is laid out for phone width — a desktop shot would just be stretched cards).
Its 20 phone shots (`raw/mobile/web/NN-*.png`, numbered in the order of the editor subpage) were
taken with `scripts/shoot.mjs` from the Flutter **web** build at 402 px @3x against a local
backend with the five kids worlds imported as episode 1; touch `swipe` steps scroll the Flutter
reader (its canvas ignores `window.scrollBy`). Taps are CSS coordinates read off a first shot —
a layout change in the app moves them. Episode 2 in the shots has only a script (ComfyUI was
off), and the page says so.

The visuals come from the Webtoon checkout's gitignored `out/` (see `import_webtoon` for what is
left out and why — no named-artist preset, no skin-tight sheet, no IP-Adapter tests).
`visuals/stripy/<story>.webp` are composed strips that are **not in `assets.tsv`**: the
`stripy` and `gamebook` subpages read them by path, and they reach `dist/` only because the
build copies the whole `visuals/` folder. Three subpages: `stripy` (the strips in `<details>`),
`gamebook` (episode 1 of Záhada v lese plus, under each choice, the episode-2 storyboard the
LLM wrote — verbatim, including its mistakes) and `editor` (screen-by-screen walkthrough,
`.feat-shots` borrowing `screenshots/webtoon/mobile/*.png` by path). Their CSS is the `.wt-*`
block in `store.css`; no script. When episode 2 gets panels, the gamebook branches can show
them instead of the script.

**chess4princesses**, **rattleramp** and **fotballsimulator** (added 2026-10-25) are early
alphas. Chess ships an APK on GitHub Releases since v1.0.2 (iOS goes to TestFlight only; its
shots 12–16 of the hall of fame, replay and toy armies come from a throwaway web build, see
`docs/screenshots.md`); RattleRamp ships
`v0.x-alpha` pre-releases with a macOS zip + APK, Fotball an APK (both also push to TestFlight,
which the page does not link). Fotball's `master` default branch is the second one in the
catalog. Fotball still carries the default Flutter icon, so it gets the letter tile.
RattleRamp is a landscape tablet game for the U Chřestýše bar kiosk, so its shots sit under
`raw/desktop/tablet/` and the empty mobile section is reworded. The Fotball repo is a Godot
project; the store builds and screenshots are of its Flutter port in `flutter_app/`.

**ugcmarket** (Ol1n Market, added 2026-11-16) is the web store `market.ol1n.com` that sells the
models UGC Factory makes. Source repo `lioilsources/RobloxMarket` (not on GitHub yet), so `repo:` is
empty; `desktop: Web` only produces the badge and `i18n/<lang>.tsv` rewords `sec.downloads` /
`dl.empty` (bought on the web, nothing to install). The public name is "Ol1n Market": Roblox brand
rules forbid "Roblox" in a store name, so the slug and the text say "compatible with Roblox Studio"
and keep the not-affiliated sentence. The icon was generated on SPARK (Qwen-Image, 2026-11-16).
A customer guide (`pages/guide.html`) will be exported from that repo's `web/src/lib/guide/`;
do not hand-edit it here.

**smpl16** (SMPL16, added 2026-11-20) is a 16-pad phone sampler, repo `lioilsources/Sample16`
(Flutter app in `smpl16/`, bundle id `com.ol1n.smpl16`). No GitHub release yet: builds go to
Firebase App Distribution (group Alfa) and TestFlight only, so `i18n/cs.tsv` rewords
`sec.downloads` / `dl.empty`; `artifacts: android` because a tagged `release-android.yml` would
attach the APK (plus AAB, and the iOS workflow an IPA). `icon.png` is `smpl16/assets/icon/icon.png`
from that repo at 512 px (designed 2026-11-20, SVG + generator next to it). Its five shots
(`raw/mobile/android/NN-<what>.png`, 402×874 @3x) are rendered without a device by
`smpl16/test/screenshots_test.dart` there: `SCREENSHOT_DIR=<dir> SCREENSHOT_FONT_DIR=<dir>
flutter test test/screenshots_test.dart`. The UI is set in `monospace`, which the test engine
lacks, so the font dir must hold DejaVuSansMono(-Bold).ttf (npm `dejavu-fonts-ttf`), which also
covers the ● ■ ▶ ✕ ∞ glyphs a phone takes from fallback fonts. The pad sounds are WAVs
synthesised by the test (waveforms through the app's own `WaveformService`), playback and
recording state are fixed provider overrides — the page says so.

## Elfton Player

**elftonplayer** (Elfton Player, added 2026-10-11) lives in the repo `lioilsources/ol1nplay` and
keeps that code name everywhere but on screen. It is a Windows program: `desktop: windows`, and
its release workflow ships one zip (Flutter UI + Go engine + FFmpeg DLLs) plus the Android remote
as an APK. The screenshots sit under `raw/desktop/macos/` because they come from the macOS
development build (`flutter drive` against a demo engine — `test_driver/shots_app_test.dart` in
that repo), and the description says so. There is no phone screenshot yet, and as of `v0.1.0` the
ASIO/WASAPI output has never played on a real DAC — the page says that too; drop the sentence
once it has.

**metropole** (added 2026-11-24) is a portrait driving game whose web client (Babylon.js) is
live on GitHub Pages, so `play:` links it; Android is on Google Play (`playstore:`), iOS is not out
yet. `artifacts: none`: the page links the web client and the store, not the builds in GitHub
Releases. As of 2026-12-20 Google Play has 0.8.0, so the page says the seven newest cities and races
are web only; drop that sentence (cs and en) once 0.9 is in production there. The phone shots
(`raw/mobile/web/`) are the live web build shot headless at 430×860 @2x with the perf overlay
and the boost hint hidden; the UI in them is English (the headless browser's locale).
Every number on the page (rewards, fares, fines, 22 cities, 62 minigames, 80 cars, 25+ landmarks per city) is
hand-copied from that repo's `content/tuning.yaml`, `content/minigames/catalog.yaml` and
`specs/economy.md` / `specs/travel.md` as of 2026-12-20 and drifts with them. Languages: cs, en.


**commander** sets `artifacts: windows,linux`: its macOS DMG stays off the page until it is
signed. It ships Linux AppImages for x86_64 and aarch64, so the linux bucket prefers an
`x86_64`/`amd64`/`x64` AppImage (before that the store served whichever finished uploading
first, an aarch64 one, 2026-12-04). The repo also carries a `libmpv-lgpl-…` pre-release whose
archives are named `libmpv-lgpl-{mac,w64,gnu}-<arch>.tar.xz` on purpose, so no bucket ever
offers them as the app.

**pravdomer** is in TestFlight only, so its page names no store and `i18n/<lang>.tsv` rewords
`dl.empty`; its builds talk to a private server, so `artifacts:` stays empty. The naproti,
chemomat and rymomat pages come from their own app sessions; 2026-12-07 added only their
screenshots. All four sets of shots were rendered without a device by golden-style harnesses in
**scratch copies** (nothing committed to the app repos): chemomat via its own
`app/test/store_shots_test.dart` (`--dart-define=SHOTS=true`, iphone_69 cs; landscape-only game,
so 2868×1320), the other three by throwaway `screenshots_test.dart` harnesses at 402×874 @3x.
Naproti's shots use the app's placeholder art (no art pack released yet) and pravdomer's article
and scores are invented fixtures. In the test, text without an explicit `fontFamily` (chemomat
atoms, naproti dice) renders as boxes, so those copies set Roboto by hand.

**bestiarena** (Bestiarena, added 2026-12-28) is a 1v1 3D fighting game in Unreal Engine 5.9 for Apple
silicon Macs. Its GitHub Release v1.0.0 is still a draft (ad-hoc signed, not notarized) and `make fetch`
skips drafts, so the page shows „Buildy brzy k dispozici“ with `artifacts:` empty; the macOS ZIP appears
by itself on the first deploy after the release is published. No licence on the page until the owner
decides one. The icon is a crop of a gameplay still and the clip is 15 s of the trailer (48–63 s).

**kosmomat** (KosmoMat, repo `lioilsources/Kosmomat`) is in development and not in the stores:
`artifacts: android` offers the alpha APK from the GitHub pre-release. The app still carries the
default Flutter icon, so `icon.png` is a placeholder drawn for the page (planet with an orbit);
replace it once the app has its own icon. Screenshots are from the iOS simulator (cs).
