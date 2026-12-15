#!/usr/bin/env bash
# Resize raw screenshots into (1) web-gallery copies shown on the store site and
# (2) exact store-upload dimensions for Google Play / Apple App Store.
#
#   input : apps/<slug>/screenshots/raw/<kind>/<platform>/*.{png,jpg,jpeg,mp4,mov,webm,m4v}
#           kind = desktop|mobile ; platform = macos|windows|linux|android|ios|ipad
#   output: dist/screenshots/<slug>/<kind>/<stem>.webp         (gallery, downscaled)
#           dist/screenshots/<slug>/<kind>/full/<stem>.webp    (lightbox, near-original)
#           store-screenshots/<slug>/<target>/<name>           (exact store size, images only;
#                                                       outside dist/, never published;
#                                                       STORE_SHOTS=0 skips them, as CI does)
#           dist/screenshots/<slug>/<kind>/<stem>.mp4          (web H.264, videos)
#           dist/screenshots/<slug>/<kind>/<stem>.poster.jpg   (video poster/thumbnail)
#
# Requires: ImageMagick `magick`; ffmpeg (only if raw/ contains videos).
set -eu

HERE="$(cd "$(dirname "$0")" && pwd)"
. "$HERE/lib.sh"

ROOT="$OLN_ROOT"
DIST="$ROOT/dist"
APPS="$ROOT/apps"
# store-upload copies stay local: no page links them and they would double the
# Pages artifact (GitHub Pages caps a site at 1 GB)
STORE_OUT="$ROOT/store-screenshots"
STORE_SHOTS="${STORE_SHOTS:-1}"

# ImageMagick 7 = `magick`; IM6 (e.g. Ubuntu apt) = `convert`. Both take the
# same -resize/-extent syntax used below.
MAGICK="$(command -v magick || command -v convert || true)"
[ -n "$MAGICK" ] || { echo "error: ImageMagick not found (brew install imagemagick / apt install imagemagick)" >&2; exit 1; }
# ffmpeg is optional — only needed when raw/ contains videos (mp4/mov/webm/m4v)
FFMPEG="$(command -v ffmpeg || true)"

# ---- target dimensions (edit here when store specs change) ----
# gallery (downscale only, preserve aspect)
GALLERY_DESKTOP="1920x1080"      # cap; landscape
GALLERY_MOBILE="800x1500"        # cap; portrait
# what the lightbox opens (store.js swaps <kind>/x.png for <kind>/full/x.png);
# the gallery copy is sized for the strip and is unreadable once zoomed
FULL="2600x2600"                 # cap; either orientation
# store-exact (fill + center-crop to exact px)
PLAY_PHONE="1080x1920"           # Google Play phone
APPSTORE_IPHONE_69="1320x2868"   # Apple iPhone 6.9"
APPSTORE_IPHONE_67="1290x2796"   # Apple iPhone 6.7"
APPSTORE_IPAD_13="2064x2752"     # Apple iPad 13"
MAC_APPSTORE="2880x1800"         # Mac App Store

# Web copies (gallery + full) are WebP: PNG screenshots made the Pages artifact
# ~360 MB and deploys kept timing out in "syncing_files"; WebP q82 is ~7x
# smaller with no visible difference. An ImageMagick without the WebP coder
# keeps the source format, and the site generator only rewrites links to .webp
# copies that exist.
if "$MAGICK" -list format 2>/dev/null | grep -Eq '^ *WEBP\*? +WEBP +rw'; then
  WEB_EXT=webp
else
  WEB_EXT=""
  echo "  ! ImageMagick cannot write WebP; web copies stay PNG/JPEG" >&2
fi
WEBP_OPTS="-quality 82 -define webp:method=5"

# fit <in> <out> <WxH>   downscale only, preserve aspect (no upscale, no crop)
fit() { "$MAGICK" "$1" -resize "${3}>" "$2"; }
# webfit <in> <out> <WxH>  like fit, WebP-encoded when the output ends in .webp
webfit() {
  case "$2" in
    *.webp) "$MAGICK" "$1" -resize "${3}>" $WEBP_OPTS "$2" ;;
    *)      fit "$1" "$2" "$3" ;;
  esac
}
# fill <in> <out> <WxH>  cover + center-crop to exact pixels; a landscape source
# (game shot on its side) gets the target turned too, the stores take both
fill() {
  size="$3"
  if [ "$("$MAGICK" "$1[0]" -format '%[fx:w>h]' info:)" = 1 ]; then size="${3#*x}x${3%x*}"; fi
  "$MAGICK" "$1" -resize "${size}^" -gravity center -extent "$size" "$2"
}
# vid <in> <out.mp4>     web H.264 + AAC (<=1280px wide, <=15s, faststart)
# -nostdin on both: the file list below is fed to `while read` on stdin, and
# ffmpeg reads stdin for its interactive keys - it swallowed the head of the
# next path, so the video after a video came out as "/runner/work/..." and the
# deploy died on "No such file" (first seen with two clips in one folder).
vid() { "$FFMPEG" -nostdin -y -loglevel error -i "$1" -t 15 \
  -vf "scale='min(1280,iw)':-2" -c:v libx264 -profile:v high -pix_fmt yuv420p \
  -crf 28 -preset veryfast -c:a aac -b:a 128k -movflags +faststart "$2"; }
# poster <in> <out.jpg>  first frame, used as the <video> poster / thumbnail
poster() { "$FFMPEG" -nostdin -y -loglevel error -i "$1" -frames:v 1 -vf "scale='min(1280,iw)':-2" "$2"; }

count=0
process_app() {
  slug="$1"
  rawroot="$APPS/$slug/screenshots/raw"
  [ -d "$rawroot" ] || return 0
  outroot="$DIST/screenshots/$slug"
  storeroot="$STORE_OUT/$slug"
  # clean previous output for this app
  rm -rf "$outroot" "$storeroot"

  found=0
  while IFS= read -r img; do
    [ -n "$img" ] || continue
    found=1
    rel="${img#"$rawroot"/}"                 # kind/platform/name
    kind="$(printf '%s' "$rel" | cut -d/ -f1)"
    platform="$(printf '%s' "$rel" | cut -d/ -f2)"
    name="$(basename "$img")"
    stem="${name%.*}"
    ext="$(printf '%s' "${name##*.}" | tr 'A-Z' 'a-z')"
    mkdir -p "$outroot/$kind"

    # videos: transcode to web mp4 + poster; no store-exact variants
    case "$ext" in
      mp4|mov|webm|m4v)
        if [ -z "$FFMPEG" ]; then
          echo "  ! $slug/$rel: ffmpeg not found, skipping video (brew install ffmpeg)"
          continue
        fi
        vid    "$img" "$outroot/$kind/$stem.mp4"
        poster "$img" "$outroot/$kind/$stem.poster.jpg"
        count=$((count+1)); echo "  ✓ $slug/$rel (video)"
        continue
        ;;
    esac

    # (1) gallery copy + lightbox copy (same file name, see store.js fullOf)
    web="$name"; [ -n "$WEB_EXT" ] && web="$stem.$WEB_EXT"
    case "$kind" in
      mobile) webfit "$img" "$outroot/$kind/$web" "$GALLERY_MOBILE" ;;
      *)      webfit "$img" "$outroot/$kind/$web" "$GALLERY_DESKTOP" ;;
    esac

    mkdir -p "$outroot/$kind/full"
    webfit "$img" "$outroot/$kind/full/$web" "$FULL"

    # (2) store-exact copies by platform
    [ "$STORE_SHOTS" = 0 ] || case "$platform" in
      android)
        mkdir -p "$storeroot/play-phone"
        fill "$img" "$storeroot/play-phone/$stem.png" "$PLAY_PHONE" ;;
      ios)
        mkdir -p "$storeroot/appstore-iphone-6.9" "$storeroot/appstore-iphone-6.7"
        fill "$img" "$storeroot/appstore-iphone-6.9/$stem.png" "$APPSTORE_IPHONE_69"
        fill "$img" "$storeroot/appstore-iphone-6.7/$stem.png" "$APPSTORE_IPHONE_67" ;;
      ipad)
        mkdir -p "$storeroot/appstore-ipad-13"
        fill "$img" "$storeroot/appstore-ipad-13/$stem.png" "$APPSTORE_IPAD_13" ;;
      macos)
        mkdir -p "$storeroot/mac-appstore"
        fill "$img" "$storeroot/mac-appstore/$stem.png" "$MAC_APPSTORE" ;;
    esac

    count=$((count+1))
    echo "  ✓ $slug/$rel"
  done <<EOF
$(find "$rawroot" -type f \( -iname '*.png' -o -iname '*.jpg' -o -iname '*.jpeg' -o -iname '*.mp4' -o -iname '*.mov' -o -iname '*.webm' -o -iname '*.m4v' \) 2>/dev/null | sort)
EOF

  [ "$found" = 1 ] || echo "  - $slug: no raw screenshots"
}

echo "Resizing screenshots -> $DIST/screenshots/"
for m in "$APPS"/*/meta.md; do
  [ -e "$m" ] || continue
  process_app "$(fm_get "$m" slug)"
done
echo "Done. $count image(s) processed."
