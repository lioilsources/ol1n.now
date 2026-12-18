# ol1n.now

Statický "app store" pro distribuci vlastních aplikací (Windows / macOS / Linux + mobil),
alternativa Google Play / Apple Store. Hostováno na **GitHub Pages** s custom doménou
`olin.now` (CNAME); HTTPS dodává Cloudflare (proxied, SSL mode Full). Žádný backend.
Repo se jmenuje `ol1n.now`, doména je `olin.now`.

## Jak to funguje

1. **`apps/<slug>/meta.md`** je zdroj pravdy o každé aplikaci — YAML front-matter
   (název, repo, platformy, store odkazy) + markdown popis.
2. **`make fetch`** zjistí nejnovější GitHub release artefakty každé appky
   (per platforma napříč tagy) a zapíše manifest `dist/downloads/<slug>.tsv`.
   Binárky se **nehostují** — download tlačítka odkazují přímo na release URL
   (repos jsou public; obchází to 100 MB/soubor a ~1 GB limit Pages).
3. **`make screenshots`** vezme raw screenshoty z `apps/<slug>/screenshots/raw/`
   a resizne je na přesné rozměry vyžadované obchody do `dist/screenshots/<slug>/`.
4. **`make build`** vygeneruje statický web do `dist/` (Go program `cmd/build-site`, pár sekund).
5. **`make deploy`** spustí workflow „Build & Deploy store“, který `make all` postaví na CI
   z `origin/main` a publikuje přes GitHub Pages (`olin.now` na rootu; `CNAME` soubor v buildu
   drží custom doménu). Nejdřív commit a push; větev `gh-pages` je mrtvá, nepushuj na ni.

`make all` = fetch + screenshots + build. `make serve` spustí lokální náhled.

### Doména / hosting
- Cloudflare zóna `olin.now`: `CNAME @ → lioilsources.github.io` (proxied), SSL mode **Full (strict)**.
- GitHub repo Settings → Pages → Custom domain: `olin.now` (drženo `CNAME` souborem).

## Přidání aplikace

Vytvoř `apps/<slug>/meta.md` (zkopíruj existující), vyplň front-matter a popis.
Volitelně přidej `apps/<slug>/icon.png` (čtvercová ikona). Hotovo — build ji objeví sám.

### Front-matter pole

| Pole | Význam |
|------|--------|
| `slug` | URL slug (= jméno adresáře) |
| `name` | Zobrazované jméno |
| `repo` | `owner/repo` na GitHubu (odkud se tahají release artefakty) |
| `tagline` | Krátký popisek na kartě |
| `featured` | `true` = badge „Doporučeno" |
| `pilot` | id nabídky na `/business` (`data-skin` jejího panelu, např. `gastro`): karta na úvodní stránce a stránka appky dostanou štítek „Hledám pilot“, stránka appky navíc tlačítko „Chci pilot“ na tu nabídku (volitelné) |
| `desktop` | CSV platforem: `macos,windows,linux` |
| `mobile` | CSV platforem: `android,ios` |
| `artifacts` | CSV bucketů pro `make fetch`; default `macos,windows,linux,android`. `mod` = platformově neutrální `.zip` (Luanti mod) |
| `play` | URL hry hratelné v prohlížeči (Babylon.js port pod `/play/`), tlačítko „▶ Hrát v prohlížeči“ přeložené přes `dl.play` (volitelné) |
| `web` | URL živé webové appky, tlačítko s názvem hostitele (volitelné) |
| `appstore` / `playstore` / `testflight` / `contentdb` | URL na obchody (volitelné) |
| `langs` | CSV jazyků aplikace, např. `cs,ja`; default `cs` (viz [Jazyky](#jazyky)) |
| `icon_src` | cesta k největší čtvercové ikoně v repu aplikace (pro `make store-icons`) |
| `visuals` | věta nad galerií vizuálů (`{n}` = počet); smí být i v `i18n/<lang>.md` |

## Jazyky

Základní jazyk je čeština a drží si holé URL (`kirian.html`). Každý další jazyk
dostane vedle něj stránku s příponou (`kirian.ja.html`, `kirian-skins.ja.html`),
takže žádný dosud sdílený odkaz se nehne. Z téhož zdroje se generuje `<html lang>`,
`<link rel="alternate">` i přepínač s vlaječkami vedle zpětného odkazu.

**Překlady si řídí každá aplikace sama.** Přihlásí se přes `langs: cs,ja` ve
front-matteru a všechno si drží ve svém `apps/<slug>/i18n/`. Aplikace, která nic
nedeklaruje, se staví jen česky a její výstup zůstává bajt po bajtu stejný —
přidání jazyka jedné aplikaci se ostatních vůbec nedotkne.

Tři vrstvy, slévají se v tomhle pořadí (pozdější vyhrává):

| Soubor | Co v něm je |
|--------|-------------|
| `templates/i18n/cs.tsv` | základní katalog — všechny klíče, které web používá |
| `templates/i18n/<lang>.tsv` | tytéž klíče v daném jazyce; co chybí, spadne zpět na češtinu |
| `apps/<slug>/i18n/<lang>.tsv` | vlastní soubor aplikace: přepis kteréhokoli klíče + překlad galerie |

`apps/<slug>/i18n/<lang>.md` je přeložené `meta.md` — front-matter jen pro pole,
která se mění (`tagline`), a tělo, které nahradí popis.

Galerie se překládá na úrovni dat, ne šablony: řádky s klíčem
`label.<původní text>` přepíšou textové sloupce `skins.tsv` a `assets.tsv` do
`dist/skins/<slug>/{skins,assets}.<lang>.tsv`. Klíčem je zdrojový řetězec (ne
číslo řádku), takže `make import-skins` může galerii kdykoli přegenerovat z
herního repa, aniž by překlad zneplatnil; buňka bez řádku projde beze změny —
což je přesně to, co vlastní jména (`Falcon X`, `Bouncer`, názvy skinů) chtějí.

Web zná **45 jazyků** (sada App Store bez regionálních variant, kódy BCP 47:
`nb`, `pt-PT`, `zh-Hans`, `zh-Hant`). Každý má katalog `templates/i18n/<lang>.tsv`
se všemi klíči z `cs.tsv`, vlaječku `assets/img/flag-<lang>.svg` a vlastní název v
`langNames` (`cmd/build-site/i18n.go`). Poznámky k překládání (formáty `%s`, šipky v RTL)
jsou v hlavičce `cs.tsv`; nový klíč patří do `cs.tsv` i do všech ostatních katalogů.

- **RTL:** `ar`, `he`, `ur` dostanou `<html dir="rtl">` (`lang_rtl`); `store.css`
  používá logické vlastnosti (`inset-inline-end`, `padding-inline-start` …), takže se
  zrcadlí samo. Šipky „zpět/dál“ jsou v jejich katalozích otočené.
- **Písma:** jen systémová; `store.css` má pro CJK, arabštinu, urdštinu, hebrejštinu,
  thajštinu a indická písma vlastní fallbacky přes `:lang()`.
- **Index:** `index.html` zůstává český; pro každý jazyk, který má aspoň jedna aplikace,
  vznikne `index.<lang>.html`. Karta aplikace s tím jazykem je přeložená a vede na
  `<slug>.<lang>.html`, ostatní mají český tagline a vedou na českou stránku. Na všech
  indexech je jazykové menu a `<link rel="alternate">`.
- Jazyk, který appka deklaruje, ale nemá k němu `i18n/<lang>.md`, ukáže český popis
  označený `lang="cs"`.
- Lightbox (`store.js`) bere popisky z `data-lb-*` na patičce; čeština je zabudovaná.

Podstránky vizuálů, flotil a `apps/<slug>/pages/` se dál staví jen česky
(nadpisy jsou ve skriptu); upoutávky na ně na stránce aplikace jsou přeložené.

## Ikony do obchodů

`make store-icons` (jen lokálně, na CI ne) stáhne pro každou aplikaci s `repo:` a
`icon_src:` ikonu přes `gh api` a vyrobí do `store-screenshots/<slug>/icons/`:

- `appstore-1024.png` — 1024×1024, sRGB, **bez alfa kanálu** (zploštěno na barvu levého
  horního rohu, u průhledného rohu na bílou),
- `play-512.png` — 512×512, 32bit PNG.

Zdroj menší než 1024 px se zvětší s hláškou `WARN`, nečtvercový se doplní na čtverec.
`make store-icons APP="kirian lexify"` omezí běh na vybrané aplikace,
`UPDATE_SITE_ICON=1` navíc přepíše `apps/<slug>/icon.png` (512×512, jen ze zdroje
≥ 512 px). `store-screenshots/` je v `.gitignore`; nahrávání do obchodů je ruční.

## Screenshoty

Hoď raw obrázky do `apps/<slug>/screenshots/raw/{desktop,mobile}/<platform>/`.
`make screenshots` z nich vyrobí přesné store rozměry. Cílové rozměry jsou
konstanty na začátku `scripts/resize-screenshots.sh`.

## Skiny (Kirian)

Kirian má navíc galerii skinů: sekce „Skiny" na `kirian.html` a podstránka
`kirian-skins.html` s výběrem skinu, sprity po kategoriích (lodě, nepřátelé, boss,
asteroidy, efekty, game center, pozadí), SFX tlačítky a hudebním playlistem.

Zdroj pravdy je herní repo **`lioilsources/Kiran`** — `SKINS.md`,
`lib/services/skin_registry.dart` a `assets/skins/<id>/`. Web-ready assety se
generují lokálně a **commitují** do `apps/kirian/skins/`:

```bash
KIRAN_SRC=/cesta/ke/Kiran make import-skins
```

`scripts/import-skins.sh` zmenší sprity do WebP a přetranskóduje `.ogg` na `.m4a`
(Safari a iOS `.ogg` nepřehrají), rozřadí je do kategorií podle názvu souboru
a vygeneruje dva manifesty:

| Soubor | Sloupce |
|--------|---------|
| `apps/kirian/skins/skins.tsv` | `id name year theme vessels bloom crt tint notes wiki pixelart` |
| `apps/kirian/skins/assets.tsv` | `skin ord category file label meta1 meta2` |

Knoflíky (rozměry, kvality, bitrate, seznam hudebních stop `MUSIC_TRACKS`) jsou
konstanty na začátku `scripts/import-skins.sh`. `make build` už jen kopíruje
`apps/<slug>/skins/` do `dist/skins/<slug>/`; sekce i podstránka se vygenerují
**jen** když existuje `dist/skins/<slug>/skins.tsv`, takže ostatní aplikace
zůstávají beze změny.

## Flotily a manévry (OrbitronTactics)

OrbitronTactics má galerii flotil: sekce „Flotily" na `orbitrontactics.html`
a podstránka `orbitrontactics-fleets.html` s výběrem flotily, loděmi v bílé
i černé variantě, manévry po typech lodí a zvuky souboje.

Zdroj pravdy je herní repo **`lioilsources/OrbitronTactics`** — `assets/fleets/`,
`assets/audio/` a katalog manévrů v `lib/core/maneuvers/`. Web-ready assety se
generují lokálně a **commitují** do `apps/orbitrontactics/fleets/`:

```bash
ORBITRON_SRC=/cesta/k/OrbitronTactics make import-fleets
```

`scripts/import-fleets.sh` zmenší sprity do WebP, poskládá z bílých lodí náhled
flotily, přetranskóduje `.ogg` na `.m4a` a spustí `tools/dump_maneuvers.dart`
ve hře, který vysype katalog manévrů:

| Soubor | Sloupce |
|--------|---------|
| `fleets.tsv` | `id name theme notes default` |
| `assets.tsv` | `fleet ord category file label w h` (kategorie `preview`, `white`, `black`) |
| `common.tsv` | `category ord file label secs —` (zvuky a hudba, sdílené všemi flotilami) |
| `maneuvers.tsv` | `id ship family tier name description energy duration pattern unlock price untouchable tags shots` |
| `maneuvers.json` | navzorkované dráhy letu pro animaci na plátně |

Dráhy se **vzorkují v Dartu** přes `Maneuver.poseAt`, ne dopočítávají
v JavaScriptu — galerie má ukazovat to, co engine doopravdy letí, a druhá
implementace easingu by se rozešla s první při první změně křivky. Gesto (mřížka
3×3) kreslí generátor (`cmd/build-site`) do SVG, animaci plátna `assets/js/store.js`.

Bez Dartu import proběhne, jen si nechá už zacommitovaný dump manévrů.

## Stránka pro firmy (olin.now/business)

Ručně psaná stránka s nabídkami pro agentury, herní studia, e-shopy, firmy
v terénu, školy a zájemce o rodokmen. Zdroj je `pages/business.html` (jen tělo
stránky), vzhled `assets/css/business.css`. `make build` ji zabalí do stejné
hlavičky a patičky jako obchod a zapíše do `dist/business.html`.

- Kontaktní adresa je na jednom místě: řádky `<!-- email-user: … -->` a
  `<!-- email-domain: … -->` na začátku souboru. Je rozdělená schválně, aby ve
  veřejném repu nebyl řetězec `x@y`, který sbírají roboti. V textu se na ni
  odkazuje zástupkou `__EMAIL__`; na živém webu ji maskuje Cloudflare.
- `business.css` se načítá po `store.css` a přepisuje hlavně proměnné s barvami
  (černá, zlatá, šedá). Karty, čipy a písmo jsou z obchodu.
- Přepínač nabídek je stejný kód jako přepínač skinů v `store.js`. Na konkrétní
  nabídku vede kotva: `/business#agentury`, `#hry`, `#eshopy`, `#firmy`,
  `#skoly`, `#rodokmen`.

Další stránka vznikne přidáním `pages/<jmeno>.html` a případně
`assets/css/<jmeno>.css`.

### Překlady a SEO

Stránka pro firmy je ve čtrnácti jazycích: čeština (`/business`) a `pages/business.<jazyk>.html`
pro `en de fr es it nl pl hu uk pt-BR vi ja ko` (adresa `/business.en` atd.). Build ke každé verzi doplní
kanonickou adresu, `hreflang` na všechny ostatní, značky Open Graph, JSON-LD se službami
a cenami a jazykové menu s vlajkami. Po každé úpravě české stránky spusť

```bash
scripts/check-page-translation.py pages/business.html pages/business.en.html   # a tak dál
```

Skript ohlídá, že překlad má stejné prvky, odkazy, ceny a zástupné značky; co nahlásí,
je potřeba přeložit znovu. `make og` vyrobí náhledové obrázky pro sdílení
(`assets/img/og/`, potřebuje Chrome). Build zapisuje i `sitemap.xml` a `robots.txt`.

## Závislosti

- Go (verze podle `go.mod`, jen standardní knihovna) pro `make build`
- `bash`, `awk`, `sed` (běžné; pomocné skripty)
- `gh` CLI (pro `make fetch` a `make store-icons`)
- ImageMagick `magick` (pro `make screenshots`, `make import-skins`, `make import-fleets`) — `brew install imagemagick`
  (pro skiny je potřeba WebP delegát: `magick -list format | grep WEBP`)
- `ffmpeg` (videa v galerii + audio skinů a flotil) — `brew install ffmpeg`
- Dart SDK (jen `make import-fleets` — vysypání katalogu manévrů)
- `python3` (pro `make serve`)
