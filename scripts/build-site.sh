#!/usr/bin/env bash
# Generate the static store site from apps/*/meta.md into dist/.
# LEGACY: superseded by the Go generator in cmd/build-site (`make build`), which
# writes the same bytes. Kept for one release as `make build-legacy` to compare.
# Pure bash (3.2-compatible) + sed/awk. No external generators.
set -eu

HERE="$(cd "$(dirname "$0")" && pwd)"
# shellcheck source=lib.sh
. "$HERE/lib.sh"
# shellcheck source=i18n.sh
. "$HERE/i18n.sh"

ROOT="$OLN_ROOT"
DIST="$ROOT/dist"
APPS="$ROOT/apps"
TPL="$ROOT/templates"
TAB="$(printf '\t')"

# short content hash of a file (portable: macOS `md5`, Linux `md5sum`) for cache-busting
hashf() { if command -v md5 >/dev/null 2>&1; then md5 -q "$1"; else md5sum "$1" | cut -d' ' -f1; fi | cut -c1-8; }
CSSVER="$(hashf "$ROOT/assets/css/store.css")"
JSVER="$(hashf "$ROOT/assets/js/store.js")"

# translator-supplied text going into an attribute
attr() { printf '%s' "$1" | sed -e 's/&/\&amp;/g' -e 's/"/\&quot;/g' -e 's/</\&lt;/g' -e 's/>/\&gt;/g'; }

# emit_head <title> [<link rel="alternate"> lines]
# awk and not sed: a title like "Ananas&Bananas" is data, and every regex-based
# substitution in this file would have to escape it. The __ALTS__ line is
# dropped whole when the page has no translations.
emit_head() {
  # ENVIRON and not -v: awk runs backslash escapes over a -v value, and the
  # alternates arrive as several lines
  _hdir=""; if lang_rtl "$I18N_LANG"; then _hdir=' dir="rtl"'; fi
  HEAD_TITLE="$1" HEAD_ALTS="${2:-}" HEAD_CSSVER="$CSSVER" HEAD_LANG="$I18N_LANG" HEAD_DIR="$_hdir" \
  awk '
    function repl(str, from, to,   out, i) {
      while ((i = index(str, from)) > 0) { out = out substr(str, 1, i - 1) to; str = substr(str, i + length(from)) }
      return out str
    }
    /__ALTS__/ { if (ENVIRON["HEAD_ALTS"] != "") print ENVIRON["HEAD_ALTS"]; next }
    {
      $0 = repl($0, "__TITLE__", ENVIRON["HEAD_TITLE"])
      $0 = repl($0, "__CSSVER__", ENVIRON["HEAD_CSSVER"])
      $0 = repl($0, "__LANG__", ENVIRON["HEAD_LANG"])
      $0 = repl($0, "__DIR__", ENVIRON["HEAD_DIR"])
      print repl($0, "__BASE__", "")
    }
  ' "$TPL/head.html"
}
# The lightbox (store.js) builds its toolbar in script, so its labels ride on
# the footer as data attributes. The base language emits none: store.js has the
# Czech strings built in, and the Czech pages stay as they were.
emit_foot() {
  _fdata=""
  if [ "$I18N_LANG" != "$I18N_BASE" ]; then
    for _fk in dialog hint zoom_out zoom_in fit close open; do
      _fdata="$_fdata data-lb-$(printf '%s' "$_fk" | tr _ -)=\"$(attr "$(t "lb.$_fk")")\""
    done
  fi
  FOOT_JSVER="$JSVER" FOOT_DATA="$_fdata" FOOT_ALT="$(attr "$(t foot.logo_alt)")" awk '
    function repl(str, from, to,   out, i) {
      while ((i = index(str, from)) > 0) { out = out substr(str, 1, i - 1) to; str = substr(str, i + length(from)) }
      return out str
    }
    {
      $0 = repl($0, "__JSVER__", ENVIRON["FOOT_JSVER"])
      $0 = repl($0, "__FOOTDATA__", ENVIRON["FOOT_DATA"])
      $0 = repl($0, "__LOGO_ALT__", ENVIRON["FOOT_ALT"])
      print repl($0, "__BASE__", "")
    }
  ' "$TPL/foot.html"
}

# ---- languages ----
# An app declares the languages it ships in its front-matter (`langs: cs,ja`)
# and keeps the translations in its own apps/<slug>/i18n/. An app that declares
# nothing is built in the base language only, which is why adding Japanese to
# one app leaves every other app's output byte-identical.
app_langs() {
  _l="$(fm_get "$1" langs)"
  [ -n "$_l" ] || _l="$I18N_BASE"
  printf '%s' "$_l" | tr ',' ' ' | tr -s ' '
}

# suffix on the gallery manifests of the language being built (see i18n_gallery)
GSFX=""

# page_name <slug> [subpage] [lang] -> kirian.html / kirian-skins.html / kirian-skins.ja.html
# The base language keeps the bare URL, so every link that has ever been
# shared still lands where it did.
page_name() {
  _pn="$1"; [ -z "${2:-}" ] || _pn="$_pn-$2"
  _pl="${3:-$I18N_LANG}"
  if [ "$_pl" = "$I18N_BASE" ]; then printf '%s.html' "$_pn"; else printf '%s.%s.html' "$_pn" "$_pl"; fi
}

# lang_switch_html <slug> <subpage> <lang>... -> the flag row, or nothing at
# all for a single-language app
lang_switch_html() {
  _slug="$1"; _sub="$2"; shift 2
  [ $# -gt 1 ] || return 0
  # a row of flags stops fitting a phone after a few languages; past that the
  # current one is a pill and the rest drop down, like on the business page
  if [ $# -gt 3 ]; then
    printf '<details class="lang-menu"><summary><img src="assets/img/flag-%s.svg" alt="" width="18" height="12"><span>%s</span></summary><ul>' \
      "$I18N_LANG" "$(esc "$(lang_name "$I18N_LANG")")"
    for _l in "$@"; do
      printf '<li><a href="%s" hreflang="%s" lang="%s"' "$(page_name "$_slug" "$_sub" "$_l")" "$_l" "$_l"
      [ "$_l" = "$I18N_LANG" ] && printf ' aria-current="true"'
      printf '><img src="assets/img/flag-%s.svg" alt="" width="18" height="12">%s</a></li>' "$_l" "$(esc "$(lang_name "$_l")")"
    done
    printf '</ul></details>'
    return 0
  fi
  printf '<nav class="lang-switch" aria-label="%s">' "$(esc "$(t nav.lang)")"
  for _l in "$@"; do
    printf '<a href="%s" hreflang="%s" lang="%s"' "$(page_name "$_slug" "$_sub" "$_l")" "$_l" "$_l"
    [ "$_l" = "$I18N_LANG" ] && printf ' aria-current="true"'
    printf '><img src="assets/img/flag-%s.svg" alt="" width="18" height="12">%s</a>' \
      "$_l" "$(esc "$(lang_name "$_l")")"
  done
  printf '</nav>'
  return 0
}

# alts_html <slug> <subpage> <lang>... -> <link rel="alternate"> block for the head
alts_html() {
  _slug="$1"; _sub="$2"; shift 2
  [ $# -gt 1 ] || return 0
  for _l in "$@"; do
    printf '  <link rel="alternate" hreflang="%s" href="%s">\n' "$_l" "$(page_name "$_slug" "$_sub" "$_l")"
  done
  printf '  <link rel="alternate" hreflang="x-default" href="%s">' "$(page_name "$_slug" "$_sub" "$I18N_BASE")"
  return 0
}

# page_top_html <back href> <back label> <lang switch html>
page_top_html() {
  printf '<div class="page-top"><a class="back-link" href="%s">%s</a>%s</div>\n' "$1" "$(esc "$2")" "$3"
}

# tr_meta <meta> <lang> -> the translated meta.md if the app wrote one, else the original
tr_meta() {
  _tm="$(dirname "$1")/i18n/$2.md"
  if [ "$2" != "$I18N_BASE" ] && [ -f "$_tm" ]; then printf '%s' "$_tm"; else printf '%s' "$1"; fi
}

# fm_get_l <translated meta> <base meta> <key> -> translated value, else the base one.
# A translation file only has to carry the fields it actually changes.
fm_get_l() {
  _v="$(fm_get "$1" "$3")"
  [ -n "$_v" ] || _v="$(fm_get "$2" "$3")"
  printf '%s' "$_v"
}

# inner HTML for an .icon box: <img> if an icon exists, else first letter
icon_html() {
  _slug="$1"; _name="$2"
  if [ -f "$DIST/icons/$_slug.png" ]; then
    printf '<img src="icons/%s.png" alt="%s">' "$_slug" "$_name"
  else
    printf '%s' "$(printf '%s' "$_name" | cut -c1)"
  fi
}

# platform badges from desktop/mobile front-matter fields
badges_html() { badges_from "$2" "$(fm_get "$1" desktop)" "$(fm_get "$1" mobile)"; }

# badges_from <featured> <desktop csv> <mobile> -> the same badges without
# re-reading meta.md (the localized indexes call it once per app and language)
badges_from() {
  _featured="$1"; _d="$2"; _m="$3"; _out=""
  [ "$_featured" = "true" ] && _out="$_out<span class=\"badge featured\">$(esc "$(t badge.featured)")</span>"
  if [ -n "$_d" ]; then
    OLDIFS="$IFS"; IFS=','
    for p in $_d; do
      case "$p" in macos) l="macOS";; windows) l="Windows";; linux) l="Linux";; *) l="$p";; esac
      _out="$_out<span class=\"badge\">$l</span>"
    done
    IFS="$OLDIFS"
  fi
  [ -n "$_m" ] && _out="$_out<span class=\"badge\">$(esc "$(t badge.mobile)")</span>"
  printf '%s' "$_out"
  return 0
}

# download buttons from the manifest dist/downloads/<slug>.tsv
# (links point directly at GitHub Release assets; nothing is re-hosted).
# $2 non-empty = the app has store links, so an empty manifest is not
# "builds coming soon" and the dl.empty line is withheld.
downloads_html() {
  _slug="$1"; _manifest="$DIST/downloads/$_slug.tsv"; _any=0
  if [ -f "$_manifest" ]; then
    # `_`-prefixed loop vars: this runs in the caller's shell, and the final
    # read at EOF blanks every variable it names (`name` used to belong to the
    # per-app loop).
    while IFS="$TAB" read -r _plat _dlname _url _size _tag; do
      [ -n "${_plat:-}" ] || continue
      case "$_plat" in
        macos|windows|linux|android|mod) l="$(t "dl.$_plat")";; *) l="$_plat";;
      esac
      printf '<a class="dl-btn" href="%s" download>⬇ %s <span class="dl-meta">%s · %s</span></a>\n' \
        "$_url" "$l" "$_tag" "$_size"
      _any=1
    done < "$_manifest"
  fi
  [ "$_any" = 0 ] && [ -z "${2:-}" ] && printf '<p class="dl-empty">%s</p>\n' "$(esc "$(t dl.empty)")"
  return 0
}

# external store links. App Store and Google Play are home-screen style icons
# (assets/img/store-<key>.svg, label underneath); the rest stay plain buttons.
# The icons sit in one `.store-icons` group so they wrap as a unit and never
# end up scattered between the download buttons on a phone.
store_links_html() {
  _meta="$1"; _icons=""
  for kv in "play:" "web:" "appstore:App Store" "playstore:Google Play" "testflight:TestFlight" "contentdb:ContentDB"; do
    key="${kv%%:*}"; label="${kv#*:}"
    url="$(fm_get "$_meta" "$key")"
    [ -n "$url" ] || continue
    # play: the game itself runs in the browser (Babylon.js port under /play/);
    # one localized "Play in browser" button, independent of store links
    if [ "$key" = play ]; then
      printf '<a class="dl-btn" href="%s">▶ %s</a>\n' "$url" "$(esc "$(t dl.play)")"
      continue
    fi
    # web: a live web app; the button shows host and path without the scheme
    # and trailing slash ("slop.ol1n.com", "lioilsources.github.io/BabylonWars")
    if [ "$key" = web ]; then
      _host="${url#*://}"; _host="${_host%/}"
      printf '<a class="dl-btn" href="%s">🌐 %s</a>\n' "$url" "$_host"
      continue
    fi
    case "$key" in
      appstore|playstore)
        _icons="$_icons$(printf '<a class="store-icon" href="%s" title="%s"><img src="assets/img/store-%s.svg" alt="" width="64" height="64"><span>%s</span></a>' \
          "$url" "$label" "$key" "$label")" ;;
      *) printf '<a class="dl-btn secondary" href="%s">%s</a>\n' "$url" "$label" ;;
    esac
  done
  [ -n "$_icons" ] && printf '<div class="store-icons">%s</div>\n' "$_icons"
  return 0
}

# Hand-written pages name screenshots by their raw file name (.png/.jpg); the
# web copies are WebP (resize-screenshots.sh). Point each link at the .webp
# copy when it exists and the original does not.
webp_links() {
  grep -oE 'screenshots/[^"'"'"' )]+\.(png|jpe?g)' "$1" | sort -u | while read -r _p; do
    case "$_p" in *.poster.jpg) continue ;; esac
    _w="${_p%.*}.webp"
    if [ -f "$DIST/$_w" ] && [ ! -f "$DIST/$_p" ]; then
      _pe="$(printf '%s' "$_p" | sed 's/[.[\*^$/]/\\&/g')"
      sed -i.bak "s/$_pe/$(printf '%s' "$_w" | sed 's/[&/]/\\&/g')/g" "$1" && rm -f "$1.bak"
    fi
  done
  return 0
}

# screenshot gallery for a kind (desktop|mobile) from dist/screenshots/<slug>/<kind>/
shots_html() {
  _slug="$1"; _kind="$2"; _dir="$DIST/screenshots/$_slug/$_kind"; _any=0
  if [ -d "$_dir" ]; then
    printf '<div class="shots %s">' "$_kind"
    for f in "$_dir"/*; do
      [ -f "$f" ] || continue
      b="$(basename "$f")"
      case "$b" in
        *.poster.jpg) continue ;;   # emitted as its video's poster, not a standalone tile
        *.mp4)
          _stem="${b%.mp4}"
          printf '<video class="shot-video" src="screenshots/%s/%s/%s" poster="screenshots/%s/%s/%s.poster.jpg" loop playsinline controls preload="metadata"></video>' \
            "$_slug" "$_kind" "$b" "$_slug" "$_kind" "$_stem" ;;
        *)
          printf '<img src="screenshots/%s/%s/%s" alt="" loading="lazy">' "$_slug" "$_kind" "$b" ;;
      esac
      _any=1
    done
    printf '</div>\n'
  fi
  [ "$_any" = 0 ] && printf '<p class="shots-empty">%s</p>\n' "$(esc "$(t "shots.empty.$_kind")")"
  return 0
}

# ---- skins gallery (dist/skins/<slug>/, produced by scripts/import-skins.sh) ----
# The whole feature is gated on this manifest existing, so apps without skins
# render byte-identically to before.
skins_have() { [ -f "$DIST/skins/$1/skins.tsv" ]; }

# `read -r a b c` with IFS=TAB silently collapses runs of tabs (tab is IFS
# whitespace), so an empty column shifts every later field. Manifest rows do
# have empty columns (a skin with no wiki link), so they are re-delimited with
# a non-whitespace byte, which read treats as one delimiter per occurrence.
# 0x1f (US) and not 0x01: bash uses 0x01 internally (CTLESC) and read
# silently refuses to split on it.
SEP="$(printf '\037')"
tsv_rows() { tr "$TAB" "$SEP" < "$1"; }

esc() { printf '%s' "$1" | html_escape; }

# "Galaga (1981)" -> "Galaga"  (the year is shown in its own element)
short_name() { printf '%s' "${1%% (*}"; }

# mmss <seconds> -> "1:07"
mmss() { printf '%d:%02d' "$(( $1 / 60 ))" "$(( $1 % 60 ))"; }

# one preview card; used by both the teaser (<a>) and the subpage picker (<button>)
skin_card_inner() {
  printf '<img src="skins/%s/%s/preview/preview.webp" alt="" width="384" height="384" loading="lazy" decoding="async"><span class="n">%s</span><span class="y">%s</span>' \
    "$1" "$2" "$(esc "$(short_name "$3")")" "$(esc "$4")"
}

# teaser section on the app detail page: preview cards linking into the subpage
skins_teaser_html() {
  _slug="$1"; _tsv="$DIST/skins/$_slug/skins$GSFX.tsv"
  _n="$(wc -l < "$_tsv" | tr -d ' ')"
  printf '<section class="section"><h2>%s</h2>\n' "$(esc "$(t skins.title)")"
  printf '<p class="skins-intro">%s</p>\n' "$(esc "$(tf skins.teaser_intro "$_n")")"
  printf '<div class="skin-picker">'
  while IFS="$SEP" read -r s_id s_name s_year s_theme s_vessels s_bloom s_crt s_tint s_notes s_wiki s_px; do
    [ -n "${s_id:-}" ] || continue
    printf '<a class="skin-chip" href="%s#%s">' "$(page_name "$_slug" skins)" "$s_id"
    skin_card_inner "$_slug" "$s_id" "$s_name" "$s_year"
    printf '</a>'
  done <<EOF
$(tsv_rows "$_tsv")
EOF
  printf '</div>\n'
  printf '<p class="skins-more"><a href="%s">%s</a></p>\n' "$(page_name "$_slug" skins)" "$(esc "$(t skins.more)")"
  printf '</section>\n'
  return 0
}

# one category grid; emits nothing at all when the category has no rows
# (that is what makes the `default` skin's missing backgrounds/ a non-event)
skin_assets_html() {
  _slug="$1"; _sk="$2"; _cat="$3"; _h="$4"; _g="${5:-}"
  _rows="$(awk -F"$TAB" -v s="$_sk" -v c="$_cat" -v OFS="$SEP" '$1 == s && $3 == c { $1 = $1; print }' "$DIST/skins/$_slug/assets$GSFX.tsv")"
  [ -n "$_rows" ] || return 0
  printf '<div class="skin-cat"><h3>%s</h3><div class="sprite-grid %s">' "$_h" "$_g"
  printf '%s\n' "$_rows" | while IFS="$SEP" read -r sk ord cat file label w h; do
    _cls=""
    case "$file" in */roster.webp) _cls=" wide" ;; esac
    printf '<figure class="sprite%s"><img src="skins/%s/%s/%s" alt="%s" width="%s" height="%s" loading="lazy" decoding="async"><figcaption>%s</figcaption></figure>' \
      "$_cls" "$_slug" "$sk" "$file" "$(esc "$label")" "$w" "$h" "$(esc "$label")"
  done
  printf '</div></div>\n'
  return 0
}

# SFX trigger buttons / music playlist. The <a href> is both the no-JS fallback
# and the JS track source, so the list exists exactly once.
skin_audio_html() {
  _slug="$1"; _sk="$2"; _cat="$3"; _h="$4"
  _rows="$(awk -F"$TAB" -v s="$_sk" -v c="$_cat" -v OFS="$SEP" '$1 == s && $3 == c { $1 = $1; print }' "$DIST/skins/$_slug/assets$GSFX.tsv")"
  [ -n "$_rows" ] || return 0
  printf '<div class="skin-cat"><h3>%s</h3>' "$_h"
  if [ "$_cat" = sfx ]; then
    printf '<div class="sfx-grid" data-audio="sfx">'
    printf '%s\n' "$_rows" | while IFS="$SEP" read -r sk ord cat file label secs rest; do
      printf '<a class="sfx-btn" href="skins/%s/%s/%s" data-src="skins/%s/%s/%s"><span class="i">▶</span>%s</a>' \
        "$_slug" "$sk" "$file" "$_slug" "$sk" "$file" "$(esc "$label")"
    done
    printf '</div>'
  else
    printf '<div class="audio" data-audio="music">'
    # the play button flips to "pause" in store.js, so its two labels ride
    # along on the element instead of being hard-coded in the script
    printf '<div class="player" hidden data-play="%s" data-pause="%s">' \
      "$(esc "$(t player.play)")" "$(esc "$(t player.pause)")"
    printf '<button type="button" class="p-prev" aria-label="%s">⏮</button>' "$(esc "$(t player.prev)")"
    printf '<button type="button" class="p-play" aria-label="%s">▶</button>' "$(esc "$(t player.play)")"
    printf '<button type="button" class="p-next" aria-label="%s">⏭</button>' "$(esc "$(t player.next)")"
    printf '<span class="p-title"></span><progress class="p-bar" max="100" value="0"></progress></div>'
    printf '<ol class="tracklist">'
    printf '%s\n' "$_rows" | while IFS="$SEP" read -r sk ord cat file label secs rest; do
      printf '<li><a href="skins/%s/%s/%s" data-src="skins/%s/%s/%s">%s <span class="d">%s</span></a></li>' \
        "$_slug" "$sk" "$file" "$_slug" "$sk" "$file" "$(esc "$label")" "$(mmss "$secs")"
    done
    printf '</ol></div>'
  fi
  printf '</div>\n'
  return 0
}

# full subpage body: picker + one panel per skin
skins_page_html() {
  _slug="$1"; _appname="$2"; _tsv="$DIST/skins/$_slug/skins$GSFX.tsv"
  _n="$(wc -l < "$_tsv" | tr -d ' ')"
  printf '<section class="skins" id="skins">\n'
  printf '<h1>%s</h1>\n' "$(esc "$(t skins.title)")"
  printf '<p class="skins-intro">%s</p>\n' "$(esc "$(tf skins.page_intro "$_n" "$_appname")")"

  printf '<div class="skin-picker" role="tablist" aria-label="%s">' "$(esc "$(t skins.title)")"
  while IFS="$SEP" read -r s_id s_name s_year s_theme s_vessels s_bloom s_crt s_tint s_notes s_wiki s_px; do
    [ -n "${s_id:-}" ] || continue
    printf '<button type="button" class="skin-chip" role="tab" data-skin="%s" id="tab-%s" aria-selected="false" aria-controls="panel-%s">' \
      "$s_id" "$s_id" "$s_id"
    skin_card_inner "$_slug" "$s_id" "$s_name" "$s_year"
    printf '</button>'
  done <<EOF
$(tsv_rows "$_tsv")
EOF
  printf '</div>\n'

  while IFS="$SEP" read -r s_id s_name s_year s_theme s_vessels s_bloom s_crt s_tint s_notes s_wiki s_px; do
    [ -n "${s_id:-}" ] || continue
    printf '<div class="skin-panel" id="panel-%s" role="tabpanel" aria-labelledby="tab-%s" data-skin="%s" data-pixelart="%s">\n' \
      "$s_id" "$s_id" "$s_id" "$s_px"
    printf '<header class="skin-head"><h2>%s</h2>' "$(esc "$s_name")"
    printf '<p class="skin-theme">%s' "$(esc "$s_theme")"
    [ -n "$s_vessels" ] && [ "$s_vessels" != 0 ] && printf ' · %s' "$(esc "$(vessels_label "$s_vessels")")"
    printf '</p><div class="badges">'
    [ -n "$s_bloom" ] && [ "$s_bloom" != "—" ] && printf '<span class="badge">%s</span>' "$(esc "$(tf skins.bloom "$s_bloom")")"
    [ -n "$s_crt" ]   && [ "$s_crt"   != "—" ] && printf '<span class="badge">%s</span>' "$(esc "$(tf skins.crt "$s_crt")")"
    [ -n "$s_tint" ]  && [ "$s_tint"  != "—" ] && printf '<span class="badge">%s</span>' "$(esc "$(tf skins.tint "$s_tint")")"
    [ "$s_px" = 1 ] && printf '<span class="badge">%s</span>' "$(esc "$(t skins.pixelart)")"
    printf '</div>'
    if [ -n "$s_notes" ] || [ -n "$s_wiki" ]; then
      printf '<p class="skin-notes">%s' "$(esc "$s_notes")"
      [ -n "$s_notes" ] && [ -n "$s_wiki" ] && printf ' · '
      [ -n "$s_wiki" ] && printf '<a href="%s" rel="noopener">%s</a>' "$(esc "$s_wiki")" "$(esc "$(t skins.wiki)")"
      printf '</p>'
    fi
    printf '</header>\n'

    skin_assets_html "$_slug" "$s_id" preview     "$(t cat.preview)"     hero
    skin_assets_html "$_slug" "$s_id" vessels     "$(t cat.vessels)"
    skin_assets_html "$_slug" "$s_id" enemies     "$(t cat.enemies)"
    skin_assets_html "$_slug" "$s_id" boss        "$(t cat.boss)"
    skin_assets_html "$_slug" "$s_id" asteroids   "$(t cat.asteroids)"
    skin_assets_html "$_slug" "$s_id" fx          "$(t cat.fx)"
    skin_assets_html "$_slug" "$s_id" ui          "$(t cat.ui)"           ui
    skin_assets_html "$_slug" "$s_id" backgrounds "$(t cat.backgrounds)"  bg
    skin_audio_html  "$_slug" "$s_id" sfx         "$(t cat.sfx)"
    skin_audio_html  "$_slug" "$s_id" music       "$(t cat.music)"
    printf '</div>\n'
  done <<EOF
$(tsv_rows "$_tsv")
EOF

  printf '<p class="skins-disclaimer">%s</p>\n' "$(esc "$(tf skins.disclaimer "$_appname")")"
  printf '</section>\n'
  return 0
}

# plural_ship <n> -> loď / lodě / lodí
plural_ship() {
  case "$1" in
    1) echo "loď" ;;
    2|3|4) echo "lodě" ;;
    *) echo "lodí" ;;
  esac
}

# "6 lodí" is Czech grammar, not a format string — the count picks the case.
# Languages that do not inflect just take a format out of the catalog.
vessels_label() {
  case "$I18N_LANG" in
    cs) printf '%s %s' "$1" "$(plural_ship "$1")" ;;
    *)  tf skins.vessels "$1" ;;
  esac
}

# i18n_gallery <slug> <lang> <catalog.tsv>
# Writes dist/skins/<slug>/{skins,assets}.<lang>.tsv, the manifests the page
# functions read for that language. Rows are keyed on the source string
# (`label.<text>`), which is what lets `make import-skins` regenerate the
# gallery from the game repo without invalidating the translation; a cell with
# no row passes through, which is what we want for ship and enemy names.
i18n_gallery() {
  _gslug="$1"; _glang="$2"; _gcat="$3"; _gdir="$DIST/skins/$_gslug"
  for _gf in skins assets; do
    [ -f "$_gdir/$_gf.tsv" ] || continue
    if [ -f "$_gcat" ]; then
      awk -F"$TAB" -v OFS="$TAB" -v cat="$_gcat" -v which="$_gf" '
        function tr(v) { return (v in m) ? m[v] : v }
        FILENAME == cat {
          if (NF >= 2 && substr($1, 1, 6) == "label.") m[substr($1, 7)] = $2
          next
        }
        which == "skins"  { $4 = tr($4); $6 = tr($6); $7 = tr($7); $8 = tr($8); $9 = tr($9) }
        which == "assets" { $5 = tr($5) }
        { print }
      ' "$_gcat" "$_gdir/$_gf.tsv" > "$_gdir/$_gf.$_glang.tsv"
    else
      cp "$_gdir/$_gf.tsv" "$_gdir/$_gf.$_glang.tsv"
    fi
  done
  return 0
}

# ---- prepare dist ----
mkdir -p "$DIST" "$DIST/icons"
rm -f "$DIST"/*.html
rm -rf "$DIST/assets"
cp -R "$ROOT/assets" "$DIST/assets"
# static/ holds files served from the site root exactly as committed (pass.json,
# the Ol1n Pass catalog that the apps' paywalls read). Nothing in it is generated
# here; the Pass repo writes it with `make sync-site`.
[ -d "$ROOT/static" ] && cp -R "$ROOT/static"/. "$DIST"/
touch "$DIST/.nojekyll"
# GitHub Pages custom domain (served at root). Edit repo-root CNAME to change it.
[ -f "$ROOT/CNAME" ] && cp "$ROOT/CNAME" "$DIST/CNAME"

# copy per-app icons. A missing icon is not fatal - icon_html falls back to the
# app's first letter - but that fallback is silent and has shipped to the live
# store more than once, so say it out loud.
for m in "$APPS"/*/meta.md; do
  [ -e "$m" ] || continue
  d="$(dirname "$m")"; slug="$(fm_get "$m" slug)"
  if [ -f "$d/icon.png" ]; then
    cp "$d/icon.png" "$DIST/icons/$slug.png"
  else
    echo "  warning: $slug has no icon.png - store will show a letter tile" >&2
  fi
done

# ---- visuals gallery (dist/visuals/<slug>/, produced by import-visuals.sh) ----
# Same gating idea as skins, but a much flatter model: skins are a product
# feature with audio and per-skin settings, visuals are just categorised
# artwork, so two manifests and no per-item entity.
visuals_have() { [ -f "$DIST/visuals/$1/cats.tsv" ]; }

# rows of one category, as SEP-delimited lines
visuals_rows() {
  awk -F"$TAB" -v c="$2" -v OFS="$SEP" '$1 == c { $1 = $1; print }' "$DIST/visuals/$1/assets.tsv" \
    | sort -t"$SEP" -k2,2n
}

visuals_grid_html() {
  _slug="$1"; _cat="$2"; _grid="${3:-}"
  printf '<div class="sprite-grid %s">' "$_grid"
  while IFS="$SEP" read -r v_cat v_ord v_file v_label v_w v_h; do
    [ -n "${v_file:-}" ] || continue
    printf '<figure class="sprite%s"><img src="visuals/%s/%s/%s" alt="%s" width="%s" height="%s" loading="lazy" decoding="async"><figcaption>%s</figcaption></figure>' \
      "$([ "$_grid" = wide ] && printf ' wide')" "$_slug" "$_cat" "$v_file" \
      "$(esc "$v_label")" "$v_w" "$v_h" "$(esc "$v_label")"
  done <<EOF
$(visuals_rows "$_slug" "$_cat")
EOF
  printf '</div>'
  return 0
}

# cats.tsv column 4 says how a category is laid out; the page never guesses it
# from the category id, so a new app brings its own layout with its manifest.
#   pixel -> small tiles, never smoothed      art -> larger tiles
#   small -> the same small tiles, smoothed
#   portrait / hero -> cropped to the tile    wide / sheet -> one per row
visuals_px()   { [ "$1" = pixel ] && printf 1 || printf 0; }
visuals_grid() { case "$1" in pixel) ;; *) printf '%s' "$1" ;; esac; }

# teaser on the app page: the head of the first category, then a link to the
# subpage. The sentence above it is the app's own (`visuals:` in meta.md, with
# {n} for the number of pieces) - what a gallery holds is not something the
# store can word for every app.
visuals_teaser_html() {
  _slug="$1"; _meta="$2"; _bmeta="${3:-$2}"
  _total="$(grep -c . "$DIST/visuals/$_slug/assets.tsv" || true)"
  _first="$(head -1 "$DIST/visuals/$_slug/cats.tsv")"
  _cat="$(printf '%s' "$_first" | cut -f1)"; _kind="$(printf '%s' "$_first" | cut -f4)"
  _grid="$(visuals_grid "$_kind")"
  case "$_kind" in sheet|wide) _max=1 ;; hero|portrait) _max=6 ;; *) _max=8 ;; esac
  # `visuals:` is the app's own sentence; a translated meta.md may carry it, and
  # when it does not, the Czech one is marked as such (an RTL page would
  # otherwise reorder its punctuation)
  _intro="$(fm_get "$_meta" visuals)"; _ilang=""
  if [ -z "$_intro" ]; then
    _intro="$(fm_get "$_bmeta" visuals)"
    [ "$I18N_LANG" = "$I18N_BASE" ] || _ilang=" lang=\"$I18N_BASE\" dir=\"ltr\""
  fi
  _intro="$(printf '%s' "$_intro" | sed "s/{n}/$_total/g")"
  printf '<section class="section"><h2>%s</h2>\n' "$(esc "$(t visuals.title)")"
  [ -n "$_intro" ] && printf '<p class="skins-intro"%s>%s</p>\n' "$_ilang" "$(esc "$_intro")"
  printf '<div class="visuals-cat" data-pixelart="%s"><div class="sprite-grid%s">' \
    "$(visuals_px "$_kind")" "${_grid:+ $_grid}"
  _n=0
  while IFS="$SEP" read -r v_cat v_ord v_file v_label v_w v_h; do
    [ -n "${v_file:-}" ] || continue
    _n=$((_n + 1)); [ "$_n" -le "$_max" ] || continue
    printf '<figure class="sprite"><img src="visuals/%s/%s/%s" alt="%s" width="%s" height="%s" loading="lazy" decoding="async"><figcaption>%s</figcaption></figure>' \
      "$_slug" "$_cat" "$v_file" "$(esc "$v_label")" "$v_w" "$v_h" "$(esc "$v_label")"
  done <<EOF
$(visuals_rows "$_slug" "$_cat")
EOF
  printf '</div></div>\n'
  printf '<p class="skins-more"><a href="%s-visuals.html">%s</a></p>\n' "$_slug" "$(esc "$(t visuals.more)")"
  printf '</section>\n'
  return 0
}

visuals_page_html() {
  _slug="$1"; _appname="$2"
  printf '<section class="skins" id="visuals">\n'
  printf '<h1 class="skin-head">%s — vizuály</h1>\n' "$(esc "$_appname")"
  while IFS="$SEP" read -r c_id c_title c_note c_kind; do
    [ -n "${c_id:-}" ] || continue
    # Sprites are hard-edged pixel art and must not be smoothed; the painted
    # arenas must not be pixelated.
    printf '<div class="skin-cat visuals-cat" data-pixelart="%s" id="%s">' "$(visuals_px "$c_kind")" "$c_id"
    printf '<h3>%s</h3>' "$(esc "$c_title")"
    [ -n "${c_note:-}" ] && printf '<p class="skin-notes">%s</p>' "$(esc "$c_note")"
    visuals_grid_html "$_slug" "$c_id" "$(visuals_grid "$c_kind")"
    printf '</div>\n'
  done <<EOF
$(tsv_rows "$DIST/visuals/$_slug/cats.tsv")
EOF
  printf '</section>\n'
  return 0
}

# ---- app subpages (apps/<slug>/pages/<name>.html -> dist/<slug>-<name>.html) ----
# Hand-written prose an app page has no room for - today the OrbitronTactics
# rules. A body fragment with `<!-- title: -->` and `<!-- intro: -->` header
# comments; the app page gets a section with that intro and a link. Two
# placeholders keep diagrams out of the prose:
#   __BOARD:<id>__     an 8x8 board from pages/boards.tsv (rows of one id)
#   __GESTURE:<dots>__ a maneuver gesture on the 3x3 pad, e.g. 1-4-7
# A translation is pages/<name>.<lang>.html; the page then gets the language menu.
page_meta() { sed -n "s/^<!-- $2: \(.*\) -->\$/\1/p" "$1" | head -1; }
# Only base-language files; a translation is pages/<name>.<lang>.html next to it.
app_pages() {
  for _f in "$APPS/$1"/pages/*.html; do
    [ -f "$_f" ] || continue
    case "$(basename "$_f" .html)" in *.*) continue ;; esac
    printf '%s\n' "$_f"
  done
  return 0
}
# app_page_file <base page> <lang> -> the page in that language, or nothing
app_page_file() {
  if [ "$2" = "$I18N_BASE" ]; then printf '%s' "$1"
  elif [ -f "${1%.html}.$2.html" ]; then printf '%s' "${1%.html}.$2.html"; fi
  return 0
}
# app_page_langs <base page> <lang>... -> the languages that page exists in
app_page_langs() {
  _apf="$1"; shift
  for _l in "$@"; do [ -n "$(app_page_file "$_apf" "$_l")" ] && printf '%s ' "$_l"; done
  return 0
}

# board_svg <boards.tsv> <id>
#   marks: self|ally|enemy (a piece), move, jump, capture, field. Row 0 is
#   white's back rank and white sits at the bottom, hence y = 7 - row.
#   U+FE0E after the glyph: without it iOS draws the pawn as an emoji.
board_svg() {
  awk -F"$TAB" -v id="$2" '
    BEGIN {
      g["pawn"] = "♟"; g["knight"] = "♞"; g["bishop"] = "♝"
      g["rook"] = "♜"; g["queen"] = "♛"; g["king"] = "♚"
      printf "<svg class=\"board\" viewBox=\"0 0 8 8\" role=\"img\" aria-label=\"Šachovnice 8×8\">"
      for (r = 0; r < 8; r++) for (c = 0; c < 8; c++)
        printf "<rect class=\"%s\" x=\"%d\" y=\"%d\" width=\"1\" height=\"1\"/>", ((r + c) % 2 ? "sq d" : "sq"), c, r
    }
    $1 == id { n++; row[n] = $2; col[n] = $3; mark[n] = $4; piece[n] = $5; color[n] = $6 }
    END {
      # fields and move marks under the pieces
      for (i = 1; i <= n; i++) {
        x = col[i]; y = 7 - row[i]
        if (mark[i] == "field")
          printf "<rect class=\"pf\" x=\"%.2f\" y=\"%.2f\" width=\"0.76\" height=\"0.76\" rx=\"0.16\"/>", x + 0.12, y + 0.12
        else if (mark[i] == "move")
          printf "<circle class=\"mv\" cx=\"%.1f\" cy=\"%.1f\" r=\"0.17\"/>", x + 0.5, y + 0.5
        else if (mark[i] == "jump")
          printf "<circle class=\"mv\" cx=\"%.1f\" cy=\"%.1f\" r=\"0.17\"/><circle class=\"jp\" cx=\"%.1f\" cy=\"%.1f\" r=\"0.34\"/>", x + 0.5, y + 0.5, x + 0.5, y + 0.5
        else if (mark[i] == "capture")
          printf "<rect class=\"cap\" x=\"%.2f\" y=\"%.2f\" width=\"0.88\" height=\"0.88\" rx=\"0.14\"/>", x + 0.06, y + 0.06
      }
      for (i = 1; i <= n; i++) {
        if (mark[i] != "self" && mark[i] != "ally" && mark[i] != "enemy") continue
        printf "<text class=\"pc %s%s\" x=\"%.1f\" y=\"%.2f\">%s&#xFE0E;</text>", color[i], (mark[i] == "self" ? " self" : ""), col[i] + 0.5, 7 - row[i] + 0.79, g[piece[i]]
      }
      printf "</svg>"
    }' "$1"
}

# body of one app subpage, placeholders filled in
app_page_body() {
  _file="$1"; _boards="$(dirname "$1")/boards.tsv"
  grep -v -E '^<!-- (title|intro): .* -->$' "$_file" | while IFS= read -r _line; do
    while [[ "$_line" =~ __BOARD:([a-z0-9-]+)__ ]]; do
      _line="${_line%%"${BASH_REMATCH[0]}"*}$(board_svg "$_boards" "${BASH_REMATCH[1]}")${_line#*"${BASH_REMATCH[0]}"}"
    done
    while [[ "$_line" =~ __GESTURE:([0-9-]+)__ ]]; do
      _line="${_line%%"${BASH_REMATCH[0]}"*}$(gesture_svg "${BASH_REMATCH[1]}")${_line#*"${BASH_REMATCH[0]}"}"
    done
    printf '%s\n' "$_line"
  done
  return 0
}

# link sections on the app page, one per subpage that exists in this language
app_pages_teaser_html() {
  _slug="$1"; _tl="${2:-$I18N_BASE}"
  app_pages "$_slug" | while IFS= read -r _b; do
    _f="$(app_page_file "$_b" "$_tl")"
    [ -n "$_f" ] || continue
    _name="$(basename "${_b%.html}")"
    printf '<section class="section"><h2>%s</h2>\n' "$(esc "$(page_meta "$_f" title)")"
    printf '<p class="skins-intro">%s</p>\n' "$(esc "$(page_meta "$_f" intro)")"
    printf '<p class="skins-more"><a href="%s">%s →</a></p>\n</section>\n' \
      "$(page_name "$_slug" "$_name" "$_tl")" "$(esc "$(page_meta "$_f" title)")"
  done
  return 0
}

# ---- fleets gallery (dist/fleets/<slug>/, produced by scripts/import-fleets.sh) ----
# Third gallery shape. Skins are whole themes and visuals are flat artwork;
# fleets are ten interchangeable sprite sets over one shared game — so the
# per-fleet panels are joined by a shared section (maneuvers, sounds, music)
# that does not belong to any one fleet.
fleets_have() { [ -f "$DIST/fleets/$1/fleets.tsv" ]; }

fl_rows()     { tsv_rows "$DIST/fleets/$1/fleets.tsv"; }
fl_assets()   { awk -F"$TAB" -v f="$2" -v c="$3" -v OFS="$SEP" '$1 == f && $3 == c { $1 = $1; print }' "$DIST/fleets/$1/assets.tsv"; }
fl_common()   { awk -F"$TAB" -v c="$2" -v OFS="$SEP" '$1 == c { $1 = $1; print }' "$DIST/fleets/$1/common.tsv"; }
fl_mans()     { awk -F"$TAB" -v u="$2" -v OFS="$SEP" '$2 == u { $1 = $1; print }' "$DIST/fleets/$1/maneuvers.tsv"; }

UNIT_IDS="pawn knight bishop rook queen king"

unit_label() {
  case "$1" in
    pawn) echo "Pěšec" ;; knight) echo "Jezdec" ;; bishop) echo "Střelec" ;;
    rook) echo "Věž" ;;   queen)  echo "Dáma" ;;  king)   echo "Král" ;;
    *)    echo "$1" ;;
  esac
}
# the battle element each unit shoots with (BattleElement in the game)
unit_element() {
  case "$1" in
    pawn) echo "kinetický" ;; knight) echo "vodní" ;; bishop) echo "ohnivý" ;;
    rook) echo "ledový" ;;    queen|king) echo "elektrický" ;;
    *)    echo "" ;;
  esac
}

# 400 -> "0,40 s"  (Czech decimal comma)
secs() { awk -v ms="$1" 'BEGIN { printf "%.2f", ms / 1000 }' | tr . ,; }

# plural_win <n> -> výhra / výhry / výher
plural_win() { case "$1" in 1) echo "výhra" ;; 2|3|4) echo "výhry" ;; *) echo "výher" ;; esac; }

# unlock_label <starter|wins:N|pack:ID>
unlock_label() {
  case "$1" in
    starter) echo "od začátku" ;;
    wins:*)  _w="${1#wins:}"; echo "$_w $(plural_win "$_w")" ;;
    pack:*)  echo "balíček $(printf '%s' "${1#pack:}" | tr '[:lower:]' '[:upper:]')" ;;
    *)       echo "$1" ;;
  esac
}

# gesture_svg <dash-joined dots> — the 3x3 lock-screen pattern that starts the
# maneuver, drawn with the same 0.2/0.3 dot layout as the game's PatternGlyph.
gesture_svg() {
  awk -v dots="$1" 'BEGIN {
    n = split(dots, d, "-")
    printf "<svg class=\"gesture\" viewBox=\"0 0 1 1\" aria-hidden=\"true\">"
    for (i = 0; i < 9; i++)
      printf "<circle class=\"d\" cx=\"%.2f\" cy=\"%.2f\" r=\"0.035\"/>", \
             0.2 + 0.3 * (i % 3), 0.2 + 0.3 * int(i / 3)
    printf "<polyline class=\"g\" points=\""
    for (i = 1; i <= n; i++)
      printf "%s%.2f,%.2f", (i > 1 ? " " : ""), 0.2 + 0.3 * (d[i] % 3), 0.2 + 0.3 * int(d[i] / 3)
    printf "\"/>"
    for (i = 1; i <= n; i++)
      printf "<circle class=\"%s\" cx=\"%.2f\" cy=\"%.2f\" r=\"%s\"/>", (i == n ? "h" : "v"), \
             0.2 + 0.3 * (d[i] % 3), 0.2 + 0.3 * int(d[i] / 3), (i == n ? "0.075" : "0.055")
    printf "</svg>"
  }'
}

# one sprite grid for a fleet's white or black ships
fleet_ships_html() {
  _slug="$1"; _fl="$2"; _cat="$3"; _h="$4"
  _rows="$(fl_assets "$_slug" "$_fl" "$_cat")"
  [ -n "$_rows" ] || return 0
  printf '<div class="skin-cat"><h3>%s</h3><div class="sprite-grid">' "$_h"
  printf '%s\n' "$_rows" | while IFS="$SEP" read -r a_fl a_ord a_cat a_file a_label a_w a_h; do
    printf '<figure class="sprite"><img src="fleets/%s/%s/%s" alt="%s" width="%s" height="%s" loading="lazy" decoding="async"><figcaption>%s</figcaption></figure>' \
      "$_slug" "$a_fl" "$a_file" "$(esc "$a_label")" "$a_w" "$a_h" "$(esc "$a_label")"
  done
  printf '</div></div>\n'
  return 0
}

# shared SFX buttons / music playlist — same markup (and the same single audio
# channel in store.js) as the skins gallery
fleet_audio_html() {
  _slug="$1"; _cat="$2"; _h="$3"; _note="$4"
  _rows="$(fl_common "$_slug" "$_cat")"
  [ -n "$_rows" ] || return 0
  printf '<div class="skin-cat"><h3>%s</h3>' "$_h"
  [ -n "$_note" ] && printf '<p class="skin-notes">%s</p>' "$(esc "$_note")"
  if [ "$_cat" = sfx ]; then
    printf '<div class="sfx-grid" data-audio="sfx">'
    printf '%s\n' "$_rows" | while IFS="$SEP" read -r c_cat c_ord c_file c_label c_secs c_rest; do
      printf '<a class="sfx-btn" href="fleets/%s/common/%s" data-src="fleets/%s/common/%s"><span class="i">▶</span>%s</a>' \
        "$_slug" "$c_file" "$_slug" "$c_file" "$(esc "$c_label")"
    done
    printf '</div>'
  else
    printf '<div class="audio" data-audio="music">'
    # the play button flips to "pause" in store.js, so its two labels ride
    # along on the element instead of being hard-coded in the script
    printf '<div class="player" hidden data-play="%s" data-pause="%s">' \
      "$(esc "$(t player.play)")" "$(esc "$(t player.pause)")"
    printf '<button type="button" class="p-prev" aria-label="%s">⏮</button>' "$(esc "$(t player.prev)")"
    printf '<button type="button" class="p-play" aria-label="%s">▶</button>' "$(esc "$(t player.play)")"
    printf '<button type="button" class="p-next" aria-label="%s">⏭</button>' "$(esc "$(t player.next)")"
    printf '<span class="p-title"></span><progress class="p-bar" max="100" value="0"></progress></div>'
    printf '<ol class="tracklist">'
    printf '%s\n' "$_rows" | while IFS="$SEP" read -r c_cat c_ord c_file c_label c_secs c_rest; do
      printf '<li><a href="fleets/%s/common/%s" data-src="fleets/%s/common/%s">%s <span class="d">%s</span></a></li>' \
        "$_slug" "$c_file" "$_slug" "$c_file" "$(esc "$c_label")" "$(mmss "$c_secs")"
    done
    printf '</ol></div>'
  fi
  printf '</div>\n'
  return 0
}

# the maneuvers of one unit: a card per maneuver, gesture drawn server-side,
# flight path animated by store.js from fleets/<slug>/maneuvers.json
fleet_maneuvers_html() {
  _slug="$1"; _u="$2"
  _rows="$(fl_mans "$_slug" "$_u")"
  [ -n "$_rows" ] || return 0
  printf '<div class="man-grid">'
  printf '%s\n' "$_rows" | while IFS="$SEP" read -r m_id m_ship m_fam m_tier m_name m_desc m_energy m_dur m_pat m_unlock m_price m_unt m_tags m_shots; do
    printf '<article class="man-card" data-man="%s" data-unit="%s">' "$(esc "$m_id")" "$m_ship"
    printf '<div class="man-anim"><canvas class="man-canvas" width="340" height="340" role="img" aria-label="Dráha manévru %s"></canvas></div>' \
      "$(esc "$m_name")"
    printf '<div class="man-body"><div class="man-head">'
    gesture_svg "$m_pat"
    printf '<div><h4>%s</h4><p class="man-unlock">%s</p></div></div>' \
      "$(esc "$m_name")" "$(unlock_label "$m_unlock")"
    printf '<p class="man-desc">%s</p>' "$(esc "$m_desc")"
    printf '<ul class="man-stats">'
    printf '<li title="Energie">⚡ %s</li>' "$m_energy"
    printf '<li title="Trvání">%s s</li>' "$(secs "$m_dur")"
    [ "$m_shots" != 0 ] && printf '<li title="Výstřely">%s ×</li>' "$m_shots"
    [ -n "$m_unt" ] && printf '<li class="hl" title="Střely procházejí skrz">nezasažitelný</li>'
    case "$m_tags" in *shield*)  printf '<li class="hl" title="Zvedá štít">štít</li>' ;; esac
    case "$m_tags" in *control*) printf '<li title="Řízení zůstává na pilotovi">volné řízení</li>' ;; esac
    case "$m_tags" in *mirror*)  printf '<li title="Zrcadlené gesto letí zrcadlený manévr">zrcadlitelný</li>' ;; esac
    [ -n "$m_price" ] && printf '<li title="Cena v kreditech">%s kr.</li>' "$m_price"
    printf '</ul></div></article>'
  done
  printf '</div>\n'
  return 0
}

# teaser section on the app detail page
fleets_teaser_html() {
  _slug="$1"; _n="$(grep -c . "$DIST/fleets/$_slug/fleets.tsv")"
  _m="$(if [ -f "$DIST/fleets/$_slug/maneuvers.tsv" ]; then grep -c . "$DIST/fleets/$_slug/maneuvers.tsv"; else echo 0; fi)"
  printf '<section class="section"><h2>%s</h2>\n' "$(esc "$(t fleets.title)")"
  if [ "$_m" != 0 ]; then
    printf '<p class="skins-intro">%s</p>\n' "$(esc "$(tf fleets.teaser_intro_man "$_n" "$_m")")"
  else
    printf '<p class="skins-intro">%s</p>\n' "$(esc "$(tf fleets.teaser_intro "$_n")")"
  fi
  printf '<div class="skin-picker">'
  while IFS="$SEP" read -r f_id f_name f_theme f_note f_def; do
    [ -n "${f_id:-}" ] || continue
    printf '<a class="skin-chip" href="%s-fleets.html#%s"><img src="fleets/%s/%s/preview/preview.webp" alt="" width="384" height="384" loading="lazy" decoding="async"><span class="n">%s</span></a>' \
      "$_slug" "$f_id" "$_slug" "$f_id" "$(esc "$f_name")"
  done <<EOF
$(fl_rows "$_slug")
EOF
  printf '</div>\n'
  printf '<p class="skins-more"><a href="%s-fleets.html">%s</a></p>\n' "$_slug" "$(esc "$(t fleets.more)")"
  printf '</section>\n'
  return 0
}

fleets_page_html() {
  _slug="$1"; _appname="$2"
  _n="$(grep -c . "$DIST/fleets/$_slug/fleets.tsv")"
  printf '<section class="skins fleets" id="fleets" data-slug="%s">\n' "$_slug"
  printf '<h1>Flotily</h1>\n'
  printf '<p class="skins-intro">%s flotil pro %s. Každá překresluje všech šest typů lodí v bílé i černé variantě — flotila je čistě vizuální, pohyb figur ani souboj se s ní nemění.</p>\n' \
    "$_n" "$(esc "$_appname")"

  printf '<div class="skin-picker" role="tablist" aria-label="Flotily">'
  while IFS="$SEP" read -r f_id f_name f_theme f_note f_def; do
    [ -n "${f_id:-}" ] || continue
    printf '<button type="button" class="skin-chip" role="tab" data-skin="%s" id="tab-%s" aria-selected="false" aria-controls="panel-%s">' \
      "$f_id" "$f_id" "$f_id"
    printf '<img src="fleets/%s/%s/preview/preview.webp" alt="" width="384" height="384" loading="lazy" decoding="async"><span class="n">%s</span>' \
      "$_slug" "$f_id" "$(esc "$f_name")"
    [ "$f_def" = 1 ] && printf '<span class="y">výchozí</span>'
    printf '</button>'
  done <<EOF
$(fl_rows "$_slug")
EOF
  printf '</div>\n'

  while IFS="$SEP" read -r f_id f_name f_theme f_note f_def; do
    [ -n "${f_id:-}" ] || continue
    printf '<div class="skin-panel" id="panel-%s" role="tabpanel" aria-labelledby="tab-%s" data-skin="%s">\n' \
      "$f_id" "$f_id" "$f_id"
    printf '<header class="skin-head"><h2>%s</h2><p class="skin-theme">%s</p>' \
      "$(esc "$f_name")" "$(esc "$f_theme")"
    [ -n "$f_note" ] && printf '<p class="skin-notes">%s</p>' "$(esc "$f_note")"
    printf '</header>\n'
    fleet_ships_html "$_slug" "$f_id" white "Bílá flotila"
    fleet_ships_html "$_slug" "$f_id" black "Černá flotila"
    printf '</div>\n'
  done <<EOF
$(fl_rows "$_slug")
EOF

  # ---- shared across fleets ----
  if [ -f "$DIST/fleets/$_slug/maneuvers.tsv" ]; then
    _mn="$(grep -c . "$DIST/fleets/$_slug/maneuvers.tsv")"
    printf '<section class="maneuvers" id="manevry">\n'
    printf '<h2>Manévry</h2>\n'
    printf '<p class="skins-intro">%s manévrů: dvanáct rodin, které umí každá loď po svém, plus jeden vlastní. Spouští se gestem nakresleným do mřížky 3×3 — jako odemykání Androidu — a stojí energii, která se sama dobíjí. Dráhy níž jsou vzorkované přímo z herního katalogu, takže loď na plátně letí to, co letí v souboji.</p>\n' "$_mn"
    printf '<div class="unit-picker" role="tablist" aria-label="Typy lodí">'
    for u in $UNIT_IDS; do
      printf '<button type="button" class="unit-chip" role="tab" data-unit="%s" aria-selected="false">' "$u"
      printf '<img data-unit-img="%s" src="fleets/%s/vanguard/white/%s.webp" alt="" width="256" height="256" loading="lazy" decoding="async">' \
        "$u" "$_slug" "$u"
      printf '<span class="n">%s</span><span class="y">%s</span></button>' \
        "$(unit_label "$u")" "$(unit_element "$u")"
    done
    printf '</div>\n'
    for u in $UNIT_IDS; do
      printf '<div class="unit-panel" data-unit="%s">' "$u"
      fleet_maneuvers_html "$_slug" "$u"
      printf '</div>\n'
    done
    printf '</section>\n'
  fi

  printf '<section class="fleet-audio">\n<h2>Zvuk souboje</h2>\n'
  fleet_audio_html "$_slug" sfx "Zvuky (SFX)" \
    "Zvuk výstřelu i exploze určuje element lodi, ne flotila: pěšec střílí kineticky, jezdec vodou, střelec ohněm, věž ledem, dáma a král elektřinou."
  fleet_audio_html "$_slug" music "Hudba" \
    "Souboji hraje téma útočící lodi."
  printf '</section>\n'
  printf '</section>\n'
  return 0
}

# ---- decks gallery (dist/decks/<slug>/, produced by scripts/import-decks.sh) ----
# Fourth gallery shape: Lexify's card decks. Each deck is drawn in two art
# styles, so a deck panel shows ten sample cards, five in either style. It
# reuses the skins markup (.skins, .skin-chip[data-skin], .skin-panel), which
# gives it the picker, #deep links and keyboard handling for free — and, being
# the only .skins root on the app page, it can live there instead of on a
# subpage.
decks_have() { [ -f "$DIST/decks/$1/decks.tsv" ]; }

# plural_card <n> -> kartička / kartičky / kartiček
plural_card() { case "$1" in 1) echo "kartička" ;; 2|3|4) echo "kartičky" ;; *) echo "kartiček" ;; esac; }

# tr_or <key> <fallback> -> the catalog string, or the fallback when no catalog
# has the key. Deck titles and style names come from the import in Czech; the
# other languages carry them as app keys (apps/lexify/i18n/<lang>.tsv).
tr_or() {
  _tv="$(t "$1")"
  if [ "$_tv" = "$1" ]; then printf '%s' "$2"; else printf '%s' "$_tv"; fi
}

# "50 kartiček" is Czech grammar, like plural_ship; other languages get a format
cards_label() {
  case "$I18N_LANG" in
    cs) printf '%s %s' "$1" "$(plural_card "$1")" ;;
    *)  tf decks.cards "$1" ;;
  esac
}

decks_html() {
  _slug="$1"; _dir="$DIST/decks/$_slug"
  _n="$(grep -c . "$_dir/decks.tsv" || true)"
  printf '<section class="section skins decks" id="decks"><h2>%s</h2>\n' "$(esc "$(t decks.title)")"
  printf '<p class="skins-intro">%s</p>\n' "$(esc "$(tf decks.intro "$_n")")"

  printf '<div class="skin-picker" role="tablist" aria-label="%s">' "$(esc "$(t decks.title)")"
  while IFS="$SEP" read -r d_id d_title d_count d_free d_cover; do
    [ -n "${d_id:-}" ] || continue
    printf '<button type="button" class="skin-chip" role="tab" data-skin="%s" id="tab-%s" aria-selected="false" aria-controls="panel-%s">' \
      "$d_id" "$d_id" "$d_id"
    printf '<img src="decks/%s/%s/%s" alt="" width="384" height="384" loading="lazy" decoding="async"><span class="n">%s</span><span class="y">%s</span>' \
      "$_slug" "$d_id" "$d_cover" "$(esc "$(tr_or "deck.$d_id" "$d_title")")" \
      "$(esc "$([ "$d_free" = 1 ] && t decks.free || cards_label "$d_count")")"
    printf '</button>'
  done <<EOF
$(tsv_rows "$_dir/decks.tsv")
EOF
  printf '</div>\n'

  # Translation switch. words.tsv's header names the languages. The page's own
  # language is the bold word, so it is not offered again; English leads (the
  # no-JS default) because it is the one most visitors can read, and store.js
  # unhides the switch.
  _sw=""; _wfile=/dev/null
  if [ -f "$_dir/words.tsv" ]; then
    _wfile="$_dir/words.tsv"
    for _l in en $(head -1 "$_wfile" | cut -f3- | tr "$TAB" ' '); do
      case " $_sw $I18N_LANG " in *" $_l "*) continue ;; esac
      _sw="$_sw $_l"
    done
    printf '<div class="tr-pick" role="group" aria-label="%s" hidden><span class="tr-label">%s</span>' \
      "$(esc "$(t decks.tr)")" "$(esc "$(t decks.tr)"):"
    _first=1
    for _l in $_sw; do
      printf '<button type="button" data-tr="%s" lang="%s" aria-pressed="%s"><img src="assets/img/flag-%s.svg" alt="" width="18" height="12">%s</button>' \
        "$_l" "$_l" "$([ "$_first" = 1 ] && printf true || printf false)" "$_l" "$(esc "$(lang_name "$_l")")"
      _first=0
    done
    printf '</div>\n'
  fi

  while IFS="$SEP" read -r d_id d_title d_count d_free d_cover; do
    [ -n "${d_id:-}" ] || continue
    printf '<div class="skin-panel" id="panel-%s" role="tabpanel" aria-labelledby="tab-%s" data-skin="%s">\n' "$d_id" "$d_id" "$d_id"
    printf '<header class="skin-head"><h3>%s</h3><div class="badges">' "$(esc "$(tr_or "deck.$d_id" "$d_title")")"
    printf '<span class="badge">%s</span>' "$(esc "$(cards_label "$d_count")")"
    if [ "$d_free" = 1 ]; then printf '<span class="badge featured">%s</span>' "$(esc "$(t decks.free_badge)")"; fi
    printf '</div></header>\n'
    while IFS="$SEP" read -r s_deck s_ord s_id s_label s_desc; do
      [ "${s_deck:-}" = "$d_id" ] || continue
      s_desc="$(tr_or "style.$s_id.desc" "$s_desc")"
      printf '<div class="skin-cat"><h4>%s</h4>' "$(esc "$(tr_or "style.$s_id" "$s_label")")"
      if [ -n "$s_desc" ]; then printf '<p class="skin-notes">%s</p>' "$(esc "$s_desc")"; fi
      printf '<div class="sprite-grid cards">'
      # The cards of one style, rendered by awk in one pass: 140 cards times a
      # dozen words each would otherwise be thousands of `esc` subshells per
      # language. The bold word is in the page language, the spans follow the
      # switch order; Czech falls back to the import's label, so a card missing
      # from words.tsv still reads on the base page.
      awk -F"$TAB" -v d="$d_id" -v s="$s_id" -v page="$I18N_LANG" -v order="$_sw" -v slug="$_slug" '
          function h(v) { gsub(/&/, "\\&amp;", v); gsub(/</, "\\&lt;", v); gsub(/>/, "\\&gt;", v); gsub(/"/, "\\&quot;", v); return v }
          function word(l, row,   n, f) {
            if (l in col && row != "") { n = split(row, f, "\t"); if (f[col[l]] != "") return f[col[l]] }
            return l == "cs" ? $5 : ""
          }
          FILENAME != ARGV[2] {
            if (FNR == 1) { for (i = 3; i <= NF; i++) col[$i] = i } else w[$1 SUBSEP $2] = $0
            next
          }
          $1 == d && $2 == s {
            k = $4; sub(/\.webp$/, "", k); row = ((d SUBSEP k) in w) ? w[d SUBSEP k] : ""
            m = h(word(page, row))
            out = sprintf("<figure class=\"sprite\"><img src=\"decks/%s/%s/%s/%s\" alt=\"%s\" width=\"384\" height=\"384\" loading=\"lazy\" decoding=\"async\"><figcaption><b>%s</b>", slug, d, s, $4, m, m)
            n = split(order, o, " ")
            for (i = 1; i <= n; i++) {
              t = word(o[i], row)
              if (t != "") out = out sprintf("<span lang=\"%s\"%s>%s</span>", o[i], (i == 1 ? "" : " hidden"), h(t))
            }
            printf "%s\t%s</figcaption></figure>\n", $3, out
          }' "$_wfile" "$_dir/cards.tsv" \
        | sort -t"$TAB" -k1,1n | cut -f2- | tr -d '\n'
      printf '</div></div>\n'
    done <<EOF
$(tsv_rows "$_dir/styles.tsv")
EOF
    printf '</div>\n'
  done <<EOF
$(tsv_rows "$_dir/decks.tsv")
EOF
  printf '</section>\n'
  return 0
}

# copy per-app skin galleries if provided (already web-ready; see scripts/import-skins.sh)
for d in "$APPS"/*/skins; do
  [ -d "$d" ] || continue
  slug="$(basename "$(dirname "$d")")"
  mkdir -p "$DIST/skins"
  rm -rf "$DIST/skins/$slug"
  cp -R "$d" "$DIST/skins/$slug"
done

# same, for visuals galleries (scripts/import-visuals.sh)
for d in "$APPS"/*/visuals; do
  [ -d "$d" ] || continue
  slug="$(basename "$(dirname "$d")")"
  mkdir -p "$DIST/visuals"
  rm -rf "$DIST/visuals/$slug"
  cp -R "$d" "$DIST/visuals/$slug"
done

# and fleet galleries (scripts/import-fleets.sh)
for d in "$APPS"/*/fleets; do
  [ -d "$d" ] || continue
  slug="$(basename "$(dirname "$d")")"
  mkdir -p "$DIST/fleets"
  rm -rf "$DIST/fleets/$slug"
  cp -R "$d" "$DIST/fleets/$slug"
done

# and deck galleries (scripts/import-decks.sh)
for d in "$APPS"/*/decks; do
  [ -d "$d" ] || continue
  slug="$(basename "$(dirname "$d")")"
  mkdir -p "$DIST/decks"
  rm -rf "$DIST/decks/$slug"
  cp -R "$d" "$DIST/decks/$slug"
  # hand-checked translations live beside decks/, which import-decks.sh rewrites
  if [ -f "$APPS/$slug/words.tsv" ]; then cp "$APPS/$slug/words.tsv" "$DIST/decks/$slug/words.tsv"; fi
done

# Apps in alphabetical order of their name, Czech style: accents do not count,
# except that č ř š ž follow c r s z. Done by hand because CI may lack a cs_CZ
# locale for sort(1).
name_key() {
  printf '%s' "$1" | LC_ALL=C sed -e 's/Č/c~/g;s/č/c~/g;s/Ř/r~/g;s/ř/r~/g;s/Š/s~/g;s/š/s~/g;s/Ž/z~/g;s/ž/z~/g;s/Á/a/g;s/á/a/g;s/Ď/d/g;s/ď/d/g;s/É/e/g;s/é/e/g;s/Ě/e/g;s/ě/e/g;s/Í/i/g;s/í/i/g;s/Ň/n/g;s/ň/n/g;s/Ó/o/g;s/ó/o/g;s/Ť/t/g;s/ť/t/g;s/Ú/u/g;s/ú/u/g;s/Ů/u/g;s/ů/u/g;s/Ý/y/g;s/ý/y/g' | LC_ALL=C tr 'A-Z' 'a-z'
}
ORDER_LIST="$(for m in "$APPS"/*/meta.md; do
  [ -e "$m" ] || continue
  printf '%s\t%s\n' "$(name_key "$(fm_get "$m" name)")" "$m"
done | LC_ALL=C sort -t "$TAB" -k1,1)"

# ---- build per-app pages + accumulate index cards ----
# The inner loop is the app's language list: every page an app has is built
# once per language it declares, and the index (one shared page) is built from
# the base language only.
CARDS=""; AZ_SEEN=""
# Index cards of the other languages, one file per app and language, plus the
# pieces of the Czech card that a language the app does not ship falls back to.
CARDTMP="$(mktemp -d "${TMPDIR:-/tmp}/oln-cards.XXXXXX")"
trap 'rm -rf "$CARDTMP"' EXIT
INDEX_LANGS="$I18N_BASE"; INDEX_SLUGS=""
while IFS="$TAB" read -r ord meta; do
  [ -n "${meta:-}" ] || continue
  appdir="$(dirname "$meta")"
  slug="$(fm_get "$meta" slug)"
  name="$(fm_get "$meta" name)"
  featured="$(fm_get "$meta" featured)"
  icon="$(icon_html "$slug" "$name")"
  langs="$(app_langs "$meta")"
  INDEX_LANGS="$INDEX_LANGS $langs"; INDEX_SLUGS="$INDEX_SLUGS $slug"
  # A-Z jump row on the index: the first card of each initial carries id="az-<letter>".
  # The initial is that of the sort key, so Č counts as C and Š as S.
  azid=""; az="$(printf '%s' "$ord" | cut -c1)"
  case "$az" in
    [a-z]) case " $AZ_SEEN " in *" $az "*) ;; *) AZ_SEEN="$AZ_SEEN $az"; azid=" id=\"az-$az\"" ;; esac ;;
  esac
  printf '%s' "$azid" > "$CARDTMP/$slug.az"
  {
    printf '%s\n' "$featured" "$(fm_get "$meta" desktop)" "$(fm_get "$meta" mobile)"
    printf '%s\n' "$(fm_get "$meta" name)" "$(fm_get "$meta" tagline)" "$icon"
  } > "$CARDTMP/$slug.fb"

  for lang in $langs; do
    # base catalog first, then the language, then whatever this app overrides:
    # an app can reword the chrome for itself without touching any other app
    i18n_load "$lang" "$TPL/i18n/$I18N_BASE.tsv" "$TPL/i18n/$lang.tsv" "$appdir/i18n/$lang.tsv"
    lmeta="$(tr_meta "$meta" "$lang")"
    lname="$(fm_get_l "$lmeta" "$meta" name)"
    tagline="$(fm_get_l "$lmeta" "$meta" tagline)"
    badges="$(badges_html "$meta" "$featured")"
    # a language the app declares but has no meta translation for yet shows
    # the Czech text; say so, for screen readers and for the RTL layout
    clang=""
    if [ "$lang" != "$I18N_BASE" ] && [ "$lmeta" = "$meta" ]; then clang=" lang=\"$I18N_BASE\" dir=\"ltr\""; fi

    GSFX=""
    if [ "$lang" != "$I18N_BASE" ]; then
      GSFX=".$lang"
      if skins_have "$slug"; then i18n_gallery "$slug" "$lang" "$appdir/i18n/$lang.tsv"; fi
    fi

    lsw_app="$(lang_switch_html "$slug" "" $langs)"
    alt_app="$(alts_html "$slug" "" $langs)"

    # index card — one per app, in the base language
    if [ "$lang" = "$I18N_BASE" ]; then
      CARDS="$CARDS<a class=\"app-card\"$azid href=\"$(page_name "$slug")\">
  <div class=\"icon\">$icon</div>
  <h3 class=\"name\">$lname</h3>
  <p class=\"tagline\">$tagline</p>
  <div class=\"badges\">$badges</div>
</a>
"
    else
      printf '%s' "<a class=\"app-card\"$azid href=\"$(page_name "$slug")\">
  <div class=\"icon\">$icon</div>
  <h3 class=\"name\">$lname</h3>
  <p class=\"tagline\"$clang>$tagline</p>
  <div class=\"badges\">$badges</div>
</a>
" > "$CARDTMP/$slug.$lang"
    fi

    # Smart App Banner: Safari on iPhone offers the App Store install bar.
    _asid="$(fm_get "$meta" appstore | sed -n 's|.*/id\([0-9][0-9]*\).*|\1|p')"
    _head_app="$alt_app"
    [ -n "$_asid" ] && _head_app="$_head_app
  <meta name=\"apple-itunes-app\" content=\"app-id=$_asid\">"

    # detail page
    {
      emit_head "$(tf title.app "$lname")" "$_head_app"
      page_top_html "$(page_name index "" "$lang")" "$(t nav.all_apps)" "$lsw_app"
      cat <<HERO
<section class="app-hero">
  <div class="icon">$icon</div>
  <div>
    <h1>$lname</h1>
    <p class="tagline"$clang>$tagline</p>
    <div class="badges">$badges</div>
  </div>
</section>
HERO
      printf '<section class="section"><h2>%s</h2><div class="downloads">\n' "$(esc "$(t sec.downloads)")"
      store_links="$(store_links_html "$meta")"
      downloads_html "$slug" "$store_links"
      [ -n "$store_links" ] && printf '%s\n' "$store_links"
      echo '</div></section>'
      # explicit `if` (not `&&`): under `set -e` a failing guard as the last
      # command of this group would truncate the page
      app_pages_teaser_html "$slug" "$lang"
      if skins_have "$slug"; then skins_teaser_html "$slug"; fi
      if visuals_have "$slug"; then visuals_teaser_html "$slug" "$lmeta" "$meta"; fi
      if fleets_have "$slug"; then fleets_teaser_html "$slug"; fi
      if decks_have "$slug"; then decks_html "$slug"; fi
      printf '<section class="section"><h2>%s</h2>\n' "$(esc "$(t sec.shots_desktop)")"
      shots_html "$slug" desktop
      echo '</section>'
      printf '<section class="section"><h2>%s</h2>\n' "$(esc "$(t sec.shots_mobile)")"
      shots_html "$slug" mobile
      echo '</section>'
      printf '<section class="section"><h2>%s</h2><div class="app-desc"%s>\n' "$(esc "$(t sec.description)")" "$clang"
      fm_body "$lmeta" | md_to_html
      echo '</div></section>'
      emit_foot
    } > "$DIST/$(page_name "$slug")"
    echo "  built $(page_name "$slug")"

    back_href="$(page_name "$slug")"
    back_label="$(tf nav.back_to "$lname")"

    # skins subpage — flat URL at dist/ root, so __BASE__ stays empty and
    # `rm -f dist/*.html` already cleans it
    if skins_have "$slug"; then
      {
        emit_head "$(tf title.skins "$lname")" "$(alts_html "$slug" skins $langs)"
        page_top_html "$back_href" "$back_label" "$(lang_switch_html "$slug" skins $langs)"
        skins_page_html "$slug" "$lname"
        emit_foot
      } > "$DIST/$(page_name "$slug" skins)"
      echo "  built $(page_name "$slug" skins)"
    fi

    # visuals and fleets are single-language today: their chrome still lives in
    # the scripts, so they are built for the base language only
    if [ "$lang" = "$I18N_BASE" ] && visuals_have "$slug"; then
      {
        emit_head "$lname — vizuály — olin.now"
        page_top_html "$back_href" "$back_label" ""
        visuals_page_html "$slug" "$lname"
        emit_foot
      } > "$DIST/$slug-visuals.html"
      echo "  built $slug-visuals.html"
    fi

    # hand-written subpages: the base language always, other languages where
    # pages/<name>.<lang>.html exists (with the language menu across them)
    app_pages "$slug" | while IFS= read -r pg_base; do
      pg="$(app_page_file "$pg_base" "$lang")"
      [ -n "$pg" ] || continue
      pg_name="$(basename "${pg_base%.html}")"
      pg_langs="$(app_page_langs "$pg_base" $langs)"
      {
        emit_head "$lname — $(page_meta "$pg" title) — olin.now" "$(alts_html "$slug" "$pg_name" $pg_langs)"
        page_top_html "$back_href" "$back_label" "$(lang_switch_html "$slug" "$pg_name" $pg_langs)"
        printf '<article class="rules">\n<h1>%s — %s</h1>\n' "$(esc "$lname")" "$(esc "$(page_meta "$pg" title)")"
        app_page_body "$pg"
        printf '</article>\n'
        emit_foot
      } > "$DIST/$(page_name "$slug" "$pg_name")"
      echo "  built $(page_name "$slug" "$pg_name")"
    done

    if [ "$lang" = "$I18N_BASE" ] && fleets_have "$slug"; then
      {
        emit_head "$lname — flotily a manévry — olin.now"
        page_top_html "$back_href" "$back_label" ""
        fleets_page_html "$slug" "$lname"
        emit_foot
      } > "$DIST/$slug-fleets.html"
      echo "  built $slug-fleets.html"
    fi
  done
done <<EOF
$ORDER_LIST
EOF

# ---- standalone pages (pages/<name>.html -> dist/<name>.html) ----
# Hand-written body fragments wrapped in the store's head/foot. A sibling
# assets/css/<name>.css, when present, is linked after store.css: the store's
# layout is all CSS variables, so a page re-skins itself by redefining them
# (business.html is the store in black and gold). Leading `<!-- key: value -->`
# lines carry the title, the meta description and the contact address. The
# address is kept as two halves (email-user, email-domain) so that no harvestable
# `x@y` string sits in this public repo; on the live site Cloudflare obfuscates it.
#
# Translations are whole files next to the source, pages/<name>.<lang>.html,
# held to its markup by scripts/check-page-translation.py. The base language
# keeps the bare URL like the store's apps do; each language gets a canonical
# URL without .html (GitHub Pages serves both forms), hreflang alternates, Open
# Graph tags and a language menu in place of __LANGS__. The body may also use
# __URL__, __LANG__ and __OGIMAGE__ (the JSON-LD does).
PAGE_LANGS="cs en de fr es it nl pl hu uk pt-BR vi ja ko"   # menu order
SITE="https://$(tr -d '[:space:]' < "$ROOT/CNAME" 2>/dev/null)"
[ "$SITE" = "https://" ] && SITE="https://olin.now"
page_file()  { if [ "$2" = "$I18N_BASE" ]; then printf '%s.html' "$1"; else printf '%s.%s.html' "$1" "$2"; fi; }
page_canon() { if [ "$2" = "$I18N_BASE" ]; then printf '%s/%s' "$SITE" "$1"; else printf '%s/%s.%s' "$SITE" "$1" "$2"; fi; }
og_locale()  { case "$1" in cs) echo cs_CZ ;; en) echo en_GB ;; de) echo de_DE ;; fr) echo fr_FR ;;
  es) echo es_ES ;; it) echo it_IT ;; pl) echo pl_PL ;; pt-BR) echo pt_BR ;; ja) echo ja_JP ;;
  nl) echo nl_NL ;; hu) echo hu_HU ;; uk) echo uk_UA ;; vi) echo vi_VN ;; ko) echo ko_KR ;; *) echo "$1" ;; esac; }
PAGE_OUTS=""; PAGE_URLS=""

for page in "$ROOT"/pages/*.html; do
  [ -e "$page" ] || continue
  pname="$(basename "$page" .html)"
  case "$pname" in *.*) continue ;; esac   # a translation, built with its source
  langs="$I18N_BASE"
  for l in $PAGE_LANGS; do
    [ "$l" != "$I18N_BASE" ] && [ -f "$ROOT/pages/$pname.$l.html" ] && langs="$langs $l"
  done
  # a visitor whose language is not on the list gets English, not Czech
  xdef="$I18N_BASE"; case " $langs " in *" en "*) xdef=en ;; esac
  css=""
  [ -f "$ROOT/assets/css/$pname.css" ] && \
    css="<link rel=\"stylesheet\" href=\"assets/css/$pname.css?v=$(hashf "$ROOT/assets/css/$pname.css")\">"

  for l in $langs; do
    src="$ROOT/pages/$(page_file "$pname" "$l")"
    out="$(page_file "$pname" "$l")"
    canon="$(page_canon "$pname" "$l")"
    ptitle="$(page_meta "$src" title)"
    pdesc="$(page_meta "$src" description)"
    pmail="$(page_meta "$src" email-user)@$(page_meta "$src" email-domain)"
    ogimg=""
    for o in "assets/img/og/$pname.$l.png" "assets/img/og/$pname.png"; do
      [ -f "$ROOT/$o" ] && { ogimg="$SITE/$o"; break; }
    done

    head="  <meta name=\"description\" content=\"$(attr "$pdesc")\">
  <link rel=\"canonical\" href=\"$canon\">"
    if [ "$langs" != "$I18N_BASE" ]; then
      for a in $langs; do head="$head
  <link rel=\"alternate\" hreflang=\"$a\" href=\"$(page_canon "$pname" "$a")\">"; done
      head="$head
  <link rel=\"alternate\" hreflang=\"x-default\" href=\"$(page_canon "$pname" "$xdef")\">"
    fi
    head="$head
  <meta name=\"theme-color\" content=\"#000000\">
  <meta property=\"og:type\" content=\"website\">
  <meta property=\"og:site_name\" content=\"olin.now\">
  <meta property=\"og:title\" content=\"$(attr "$ptitle")\">
  <meta property=\"og:description\" content=\"$(attr "$pdesc")\">
  <meta property=\"og:url\" content=\"$canon\">
  <meta property=\"og:locale\" content=\"$(og_locale "$l")\">"
    for a in $langs; do [ "$a" = "$l" ] || head="$head
  <meta property=\"og:locale:alternate\" content=\"$(og_locale "$a")\">"; done
    [ -n "$ogimg" ] && head="$head
  <meta property=\"og:image\" content=\"$ogimg\">
  <meta property=\"og:image:width\" content=\"1200\">
  <meta property=\"og:image:height\" content=\"630\">
  <meta name=\"twitter:card\" content=\"summary_large_image\">"
    [ -n "$css" ] && head="$head
  $css"

    menu=""
    if [ "$langs" != "$I18N_BASE" ]; then
      menu="<details class=\"lang-menu\"><summary><img src=\"assets/img/flag-$l.svg\" alt=\"\" width=\"18\" height=\"12\"><span>$(lang_name "$l")</span></summary><ul>"
      for a in $langs; do
        cur=""; [ "$a" = "$l" ] && cur=' aria-current="true"'
        menu="$menu<li><a href=\"$(page_file "$pname" "$a")\" hreflang=\"$a\" lang=\"$a\"$cur><img src=\"assets/img/flag-$a.svg\" alt=\"\" width=\"18\" height=\"12\">$(lang_name "$a")</a></li>"
      done
      menu="$menu</ul></details>"
    fi

    # emit_head writes the language into <html lang>; the catalog is for the footer
    i18n_load "$l" "$TPL/i18n/$I18N_BASE.tsv" "$TPL/i18n/$l.tsv"
    {
      emit_head "$ptitle" "$head"
      grep -v -e '^<!-- title: ' -e '^<!-- description: ' -e '^<!-- email-' "$src" \
        | P_EMAIL="$pmail" P_LANGS="$menu" P_URL="$canon" P_LANG="$l" P_OG="$ogimg" awk '
            function repl(str, from, to,   out, i) {
              while ((i = index(str, from)) > 0) { out = out substr(str, 1, i - 1) to; str = substr(str, i + length(from)) }
              return out str
            }
            { $0 = repl($0, "__EMAIL__", ENVIRON["P_EMAIL"]); $0 = repl($0, "__LANGS__", ENVIRON["P_LANGS"])
              $0 = repl($0, "__URL__", ENVIRON["P_URL"]);     $0 = repl($0, "__LANG__", ENVIRON["P_LANG"])
              print repl($0, "__OGIMAGE__", ENVIRON["P_OG"]) }' \
        | case "$l" in
            # Czech and Polish typography: a one-letter preposition or
            # conjunction never ends a line. Applied twice because matches
            # cannot overlap ("a v lese"), and never inside <script>, where an
            # entity would land in the JSON-LD as literal text.
            cs|pl) sed -e '/<script/,/<\/script>/!{' \
                       -e 's/ \([ksvzouaiwKSVZOUAIW]\) / \1\&nbsp;/g' \
                       -e 's/\&nbsp;\([ksvzouaiwKSVZOUAIW]\) /\&nbsp;\1\&nbsp;/g' -e '}' ;;
            *) cat ;;
          esac
      emit_foot
    } > "$DIST/$out"
    webp_links "$DIST/$out"
    # These pages borrow the store's screenshots by path; a renamed raw file
    # would otherwise ship as a broken image without anyone noticing.
    grep -o 'src="[^"]*"' "$DIST/$out" | sed 's/^src="//; s/"$//; s/?.*//' | while read -r _src; do
      case "$_src" in http*|/*|data:*) continue ;; esac
      [ -f "$DIST/$_src" ] || echo "  warning: $out references missing $_src" >&2
    done
    PAGE_OUTS="$PAGE_OUTS $out"; PAGE_URLS="$PAGE_URLS $canon"
    echo "  built $out"
  done
done
I18N_LANG="$I18N_BASE"

# A-Z jump row: every letter is shown so the row never shifts; a letter no app
# starts with is a dimmed, unfocusable span.
az_nav_html() {
  printf '<nav class="az-jump" aria-label="%s">' "$(esc "$(t nav.az)")"
  for _l in a b c d e f g h i j k l m n o p q r s t u v w x y z; do
    _u="$(printf '%s' "$_l" | tr 'a-z' 'A-Z')"
    case " $AZ_SEEN " in
      *" $_l "*) printf '<a href="#az-%s">%s</a>' "$_l" "$_u" ;;
      *) printf '<span aria-hidden="true">%s</span>' "$_u" ;;
    esac
  done
  printf '</nav>'
}

# Channels in the index header: a QR code to scan from a computer screen, and
# on a phone (where a QR is useless) the same links as plain buttons.
social_html() {
  printf '<div class="social">'
  printf '<a href="https://www.youtube.com/@Ol%%C3%%ADVo%%C5%%99echovsk%%C3%%BD" rel="me noopener"><img src="assets/img/qr-youtube.svg" width="88" height="88" alt=""><span>YouTube</span></a>'
  printf '<a href="https://www.tiktok.com/@lioilsocial" rel="me noopener"><img src="assets/img/qr-tiktok.svg" width="88" height="88" alt=""><span>TikTok</span></a>'
  printf '</div>\n'
}

# ---- build index ----
# One index per language that at least one app ships: index.html stays the
# Czech one, index.<lang>.html lists every app with the card in that language,
# or with the Czech card (and a link to the Czech page) for an app that does
# not ship it. Without any translated app the Czech index has no menu at all.
INDEX_LANGS="$(lang_sort $INDEX_LANGS | tr '\n' ' ')"
for lang in $INDEX_LANGS; do
  i18n_load "$lang" "$TPL/i18n/$I18N_BASE.tsv" "$TPL/i18n/$lang.tsv"
  menu="$(lang_switch_html index "" $INDEX_LANGS)"
  {
    emit_head "Ananas&Bananas — olin.now" "$(alts_html index "" $INDEX_LANGS)"
    social_html
    printf '<div class="page-top index-top">%s%s</div>\n' "$(az_nav_html)" "$menu"
    echo '<section class="app-grid">'
    if [ "$lang" = "$I18N_BASE" ]; then
      printf '%s' "$CARDS"
    else
      for slug in $INDEX_SLUGS; do
        if [ -f "$CARDTMP/$slug.$lang" ]; then cat "$CARDTMP/$slug.$lang"; continue; fi
        { IFS= read -r fb_feat; IFS= read -r fb_desk; IFS= read -r fb_mob
          IFS= read -r fb_name; IFS= read -r fb_tag; IFS= read -r fb_icon; } < "$CARDTMP/$slug.fb"
        printf '<a class="app-card"%s href="%s" hreflang="%s">\n  <div class="icon">%s</div>\n  <h3 class="name">%s</h3>\n  <p class="tagline" lang="%s" dir="ltr">%s</p>\n  <div class="badges">%s</div>\n</a>\n' \
          "$(cat "$CARDTMP/$slug.az")" "$(page_name "$slug" "" "$I18N_BASE")" "$I18N_BASE" "$fb_icon" "$fb_name" "$I18N_BASE" "$fb_tag" \
          "$(badges_from "$fb_feat" "$fb_desk" "$fb_mob")"
      done
    fi
    echo '</section>'
    emit_foot
  } > "$DIST/$(page_name index "" "$lang")"
  echo "  built $(page_name index "" "$lang")"
done
I18N_LANG="$I18N_BASE"

# App pages, subpages and teasers embed screenshots by path too.
for _h in "$DIST"/*.html; do webp_links "$_h"; done

# ---- canonical links ----
# GitHub Pages serves every page as both /x.html and /x, and Cloudflare also
# serves it over plain http, so search engines see duplicates. Every page that
# has no canonical yet (the standalone pages set their own) points to its
# https URL as listed in the sitemap below.
for f in "$DIST"/*.html; do
  grep -q 'rel="canonical"' "$f" && continue
  b="$(basename "$f")"
  if [ "$b" = index.html ]; then cu="$SITE/"; else cu="$SITE/$b"; fi
  CANON_URL="$cu" awk '
    { print }
    !done && /<meta name="viewport"/ { print "  <link rel=\"canonical\" href=\"" ENVIRON["CANON_URL"] "\">"; done = 1 }
  ' "$f" > "$f.tmp" && mv "$f.tmp" "$f"
done

# ---- sitemap.xml + robots.txt ----
# Store pages under the file names they are linked by; standalone pages under
# their canonical URLs (their hreflang alternates are in each page's head).
{
  echo '<?xml version="1.0" encoding="UTF-8"?>'
  echo '<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">'
  printf '  <url><loc>%s/</loc></url>\n' "$SITE"
  for f in "$DIST"/*.html; do
    b="$(basename "$f")"
    case "$b" in index.html) continue ;; esac
    case " $PAGE_OUTS " in *" $b "*) continue ;; esac
    grep -q 'name="robots" content="noindex"' "$f" && continue
    printf '  <url><loc>%s/%s</loc></url>\n' "$SITE" "$b"
  done
  for u in $PAGE_URLS; do printf '  <url><loc>%s</loc></url>\n' "$u"; done
  echo '</urlset>'
} > "$DIST/sitemap.xml"
# /cdn-cgi/l/ is Cloudflare's email-obfuscation link: it answers crawlers with
# 404, which Search Console then reports. The .m4a files are game music linked
# from the skin pages; Seznam counts every one of them as a page with an error.
printf 'User-agent: *\nAllow: /\nDisallow: /cdn-cgi/l/\nDisallow: /*.m4a$\n\nSitemap: %s/sitemap.xml\n' "$SITE" > "$DIST/robots.txt"
echo "  built sitemap.xml, robots.txt"
echo "Done -> $DIST"
