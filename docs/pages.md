# Standalone pages

## Standalone pages (olin.now/business)

`pages/<name>.html` is a body fragment; the generator (`cmd/build-site`) wraps it in the store's
head/foot and writes `dist/<name>.html`, which GitHub Pages also serves as
`/<name>`. Leading `<!-- title: -->`, `<!-- description: -->`, `<!-- email-user: -->`
and `<!-- email-domain: -->` lines are metadata, not content; `__EMAIL__` in the body
is replaced by user@domain, so the contact address lives in exactly one place. It is
split in two on purpose: this repo is public and harvesters grep it for `x@y`. On the
live site Cloudflare's email obfuscation rewrites every occurrence, so never paste the
address as plain text anywhere else in the repo. It is a Cloudflare Email Routing alias
(catch-all off) — if it starts drawing spam, rotate the alias rather than filtering.

A sibling `assets/css/<name>.css` is linked after `store.css`. The store's layout is
all CSS variables, so `business.css` is mostly a palette (black, gold, grey) — the
cards, chips and badges are the store's own. The ten offers reuse the skins markup
(`.skins`, `.skin-picker`, `.skin-chip[data-skin]`, `.skin-panel`), which is why the
switching and the `#agentury` / `#hry` / `#eshopy` / `#firmy` / `#skoly` / `#rodokmen` /
`#reality` / `#gastro` / `#rekonstrukce` / `#vecirky` / `#gpu` deep links need no JavaScript of their own. `reality` sells the
TerraReality platform and `gastro` Předávka (both added 2026-10-21), `gpu` provisioning and workloads on an own/rented GPU server (added 2026-10-26, numbers from the L40S sandbox benchmarks, no screenshots); `rekonstrukce` offers a free MegaJob pilot to renovation coordinators (added 2026-11-27; the app is in closed testing, the panel says so and still shows wireframes from `visuals/megajob/…`, JSON-LD offer price 0); `vecirky` sells PartyCockpit as a party show for corporate parties, teambuildings and school events (added 2026-11-17 on a friend's feedback; prices are a first proposal, the first event is at half price because it has never run at a real party), screenshots borrowed from `screenshots/partycockpit/…`; their screenshots are
borrowed from the store by path (`screenshots/terrareality/…`, `screenshots/predavka/…`), so
renaming a raw file there breaks the business page too — the build warns about it. The
Školy panel's SwypeKids shots broke exactly that way when that gallery was renumbered. The catch that comes with it: `show()`
treats every hash as an offer id, so the page must not use other in-page anchors.
App pages link the offers by that id too (`pilot:` in `apps/<slug>/meta.md`, see `docs/apps.md`),
so renaming an offer's `data-skin` means renaming it there as well; `make test` catches a miss.

Pilot prices: `rekonstrukce` has been free from the start; since 2026-12-18 the pilots of `firmy`,
`reality` and `gastro` are free too (price row „zdarma“, JSON-LD offer price 0; `gastro` also says
that the hardware for the pilot is supplied). Setup and running prices did not change.

The build also puts a non-breaking space after one-letter Czech prepositions in
these pages (never in the generated store pages).

Translations are whole files next to the source: `pages/<name>.<lang>.html` for
`en de fr es it nl pl hu uk pt-BR vi ja ko` (menu order is `pageLangs` in `cmd/build-site/pages.go`). Czech keeps
`/business`; every other language is `/business.<lang>` (GitHub Pages serves it with and
without `.html`, so each page declares its canonical URL without it). The build adds per
language: `<html lang>`, meta description, canonical, `hreflang` for all versions plus
`x-default` → English, Open Graph + Twitter tags, the language menu at `__LANGS__`, and
fills `__URL__` / `__LANG__` / `__OGIMAGE__` in the page's JSON-LD. A translation must keep
the source's markup exactly — `scripts/check-page-translation.py <source> <translation>`
enforces it (same elements, classes, ids, links, placeholders, JSON-LD shape and prices);
run it after every edit to the Czech page and re-translate what it flags. Header comments
`title` (≤ 60 chars) and `description` (≤ 160) are per language. The one-letter-preposition
`&nbsp;` pass runs only for `cs` and `pl`, and never inside `<script>` (it would corrupt the
JSON-LD).

`make og` (authoring, needs Chrome) renders `assets/img/og/<name>.<lang>.png` from the
built pages with `scripts/shoot.mjs`; commit the PNGs. Re-run it when a headline changes.
A hand-made 1200×630 `assets/img/og/<name>[.<lang>].jpg` wins over the render and `make og`
skips that page (the Ol1n Pass artwork `pass.jpg`, Czech tagline, serves every language).

The build also writes `dist/sitemap.xml` (store pages by file name, standalone pages by
canonical URL) and `dist/robots.txt` pointing at it.

**IndexNow** (Bing, Yandex, Seznam): the deploy workflow runs `scripts/indexnow.py`. Before
upload, `prepare` hashes every sitemap page into `dist/indexnow-manifest.tsv` (shipped with
the site) and compares it with the live one; after the deploy, `submit` sends only the new
or changed URLs to `api.indexnow.org` and Seznam (all URLs when no live manifest can be
read). The key is public by design: `static/<32 hex>.txt` served from the site root. Both
steps are `continue-on-error`; the counts and HTTP codes are in the run summary.

`business.olin.now` cannot be a second GitHub Pages domain (one `CNAME` per site); it
is a Cloudflare redirect rule to `olin.now/business`.

**`pass` / `pass.en`** (Ol1n Pass landing, added 2026-11-01) is the second standalone page,
but it is **not authored here**: `pages/pass.html`, `pages/pass.en.html`, `assets/css/pass.css`
and `static/pass.json` are copied from the repo `lioilsources/Pass` (`site/` and
`catalog/apps.json` there) by its `make sync-site`. Edit them in that repo and re-sync; a change
made here is overwritten by the next sync. The page draws its app list and the "value of every
unlock today" sum from `pass.json` with a script (the same file the apps' paywalls read), so the
cards need no markup and the translation checker only sees the `.pass-i18n` label spans.

**`static/`** (same date) is copied into `dist/` as is, right after `assets/`: files served from
the site root without a page around them. Today only `pass.json`. The catalog lives at
`olin.now/pass.json` rather than `/pass/apps.json` because a `pass/` directory next to `pass.html`
would shadow the extensionless `/pass` URL on GitHub Pages.

**`pulse` / `pulse.en`** (added 2026-12-11) is the public description of the apps' anonymous
usage statistics: which apps measure, the exact events and properties, what is never sent,
where the data goes, retention and the off switch. It uses the app-subpage prose classes
(`.rules`, `.rule-cards`, `.rules-toc`) and needs no CSS of its own. The source of truth is
`lioilsources/Ol1nTelemetry` (README, `docs/protocol.md`, `lib/src/dictionary.dart`) and the
retention in `lioilsources/StoreMetrics` (README, „Měření“); when the dictionary, the list of
measuring apps or the retention changes, update this page in the same release. No server
hostname or address belongs on it.

**`olin.now/go/<slug>`** (added 2026-12-19) is generated for every app by `cmd/build-site/golinks.go`:
one address, so one printed QR code, for both stores. It reads `appstore:` / `playstore:` from
`meta.md`, sends an iPhone or iPad to the App Store and an Android phone to Google Play, and falls
back to the app's page on a computer or when that store does not have the app. `?src=cafe` becomes
the App Analytics campaign (`ct`) and the Play `utm_source`; without it both say `qr`. The pages are
`noindex` and not in the sitemap. `olin.now/mirror` stays as it is: it is burned into shared photos.

**`petice`** (added 2026-12) is a Czech-only civic petition page and has no translations. The
petition text inside `.petice-text` is frozen: it is registered word for word in the state's
ePetice tool (portal.gov.cz) and printed on `static/petice-arch.html`, and a registered
petition cannot be edited, only closed and started again. Change it in all three places or in
none. The page collects no signatures and no personal data on purpose: the only electronic
signature the petition act recognises is the state tool, and a list of signatories would be
special-category data. `static/petice-arch.html` is the print sheet for paper signatures and
`static/petice-arch.pdf` its headless-Chrome print (one A4 page, 12 rows); reprint the PDF
after every edit of the sheet:
`"$CHROME" --headless=new --no-pdf-header-footer --print-to-pdf=static/petice-arch.pdf "file://$PWD/static/petice-arch.html"`.
There must never be a `petice/` directory in `static/`: it would shadow `/petice`. The page has its own contact alias (`email-user: petice`, a Cloudflare Email Routing
rule added 2026-12-25), so petition mail stays apart from business mail. The index links it from the tab row above the A-Z jump (`iconPetice` in
`socialHTML`); in other languages the tab points at the Czech page.

## Spolu (olin.now/spolu)

`pages/spolu.html` (cs) and `spolu.en.html` list the games that more people can play
together and how: same Wi-Fi, internet, direct (Bluetooth / Wi-Fi Direct) or one screen.
It is a tab on the index next to Ol1n Pass (`socialHTML` in `cmd/build-site/main.go`).
App links stay `<slug>.html` in every translation (the checker wants identical links);
a small script at the end rewrites them to `<slug>.<lang>.html` for non-Czech pages.
Facts come from each app's `meta.md` / README: update the table and the card when a game
gains or loses a mode (Rajón network play and Mutants/Kittens phone-to-phone are "coming").
