#!/usr/bin/env bash
# Resolve the latest download links for each app and write a manifest the site
# links to directly. We do NOT re-host binaries: GitHub's 100 MB/file and Pages'
# ~1 GB limits make that impossible, and all repos are public so the release
# asset URLs work for any visitor.
#
# For each platform bucket we pick the NEWEST matching asset across recent
# releases (artifacts are scattered across prerelease tags).
#
#   output: dist/downloads/<slug>.tsv
#           lines: platform<TAB>filename<TAB>url<TAB>size<TAB>tag
#           size is preformatted ("56 KB" / "787 MB") — a mod zip rounds to
#           "0 MB" if the column is whole megabytes.
#
# Requires: gh (authenticated), jq.
set -eu

HERE="$(cd "$(dirname "$0")" && pwd)"
. "$HERE/lib.sh"

ROOT="$OLN_ROOT"
DIST="$ROOT/dist"
APPS="$ROOT/apps"
PER_PAGE=30
OUT="$DIST/downloads"

command -v gh >/dev/null || { echo "error: gh CLI not found" >&2; exit 1; }
command -v jq >/dev/null || { echo "error: jq not found" >&2; exit 1; }

mkdir -p "$OUT"

# Space-separated ERE patterns (matched against lowercased asset filename) per
# bucket, in PREFERENCE order — the first pattern with a match wins.
#
# `mod` is platform-agnostic (a Luanti mod is a zip that works everywhere the
# engine runs). Its pattern would also match the macOS/Windows zips the Flutter
# apps ship, so it is opt-in only: an app gets it by setting `artifacts: mod`
# in meta.md. Without that key the default buckets apply and nothing changes.
DEFAULT_BUCKETS="macos windows linux android"
bucket_patterns() {
  case "$1" in
    macos)   echo 'macos|mac-os|mac_os|\.dmg' ;;
    windows) echo 'windows|win64|win-x64|win32|\.exe$|\.msi$' ;;
    # prefer an x86_64 AppImage (most Linux PCs; Commander also ships aarch64), then any
    # AppImage, else tar.gz
    linux)   echo '(x86_64|amd64|x64).*\.appimage$' '\.appimage$' 'linux|\.tar\.gz$' ;;
    android) echo '\.apk$' ;;
    mod)     echo '\.zip$' ;;
  esac
}

fetch_app() {
  repo="$1"; slug="$2"; buckets="$3"
  manifest="$OUT/$slug.tsv"
  rm -f "$manifest"

  json="$(gh api "repos/$repo/releases?per_page=$PER_PAGE" 2>/dev/null || true)"
  # A repo this token cannot read — private, renamed, gone — answers 404 with an
  # error OBJECT on stdout and a non-zero exit that `|| true` hides. That object
  # is neither empty nor "[]", so an emptiness check waves it through, and the
  # jq below then dies with `Cannot index string with string "draft"` (exit 5),
  # which under `set -e` takes the whole deploy down with it. Adding the private
  # `storyteller` did exactly that on 2026-09-26. Check the shape instead.
  if [ "$(printf '%s' "$json" | jq -r 'type' 2>/dev/null)" != "array" ]; then
    echo "  - $slug: no releases visible (private, or no such repo)"
    return 0
  fi
  if [ "$json" = "[]" ]; then
    echo "  - $slug: no releases yet"
    return 0
  fi

  # rows newest-first: tag<TAB>name<TAB>url<TAB>sizeBytes ; drafts excluded
  rows="$(printf '%s' "$json" | jq -r '
    map(select(.draft | not)) | .[] | .tag_name as $t
    | (.assets // [])[] | [$t, .name, .browser_download_url, (.size|tostring)] | @tsv
  ')"
  [ -n "$rows" ] || { echo "  - $slug: releases have no assets"; return 0; }

  got=0
  for bucket in $buckets; do
    # Find the newest release with anything for this bucket FIRST, and only
    # then apply the format preference inside that release. Scanning by
    # pattern across all releases instead let an old AppImage outrank a newer
    # tar.gz, and the store served Linux users a version everyone else had
    # already moved past (kirian v2.7.4 vs v2.8.0, 2026-08-26).
    combined=""
    for pat in $(bucket_patterns "$bucket"); do
      combined="${combined:+$combined|}($pat)"
    done
    newest="$(printf '%s\n' "$rows" | awk -F'\t' -v p="$combined" 'tolower($2) ~ p {print $1; exit}')"
    [ -n "$newest" ] || continue
    line=""
    for pat in $(bucket_patterns "$bucket"); do
      line="$(printf '%s\n' "$rows" | awk -F'\t' -v p="$pat" -v t="$newest" '$1 == t && tolower($2) ~ p {print; exit}')"
      [ -n "$line" ] && break
    done
    [ -n "$line" ] || continue
    tag="$(printf '%s' "$line" | cut -f1)"
    name="$(printf '%s' "$line" | cut -f2)"
    url="$(printf '%s' "$line" | cut -f3)"
    bytes="$(printf '%s' "$line" | cut -f4)"
    size="$(awk -v b="$bytes" 'BEGIN{ if (b >= 1048576) printf "%.0f MB", b/1048576; else printf "%.0f KB", b/1024 }')"
    printf '%s\t%s\t%s\t%s\t%s\n' "$bucket" "$name" "$url" "$size" "$tag" >> "$manifest"
    echo "  ✓ $slug/$bucket: $name ($size, $tag)"
    got=$((got+1))
  done
  [ "$got" -gt 0 ] || echo "  - $slug: no artifacts matched ($buckets)"
}

echo "Resolving download links -> $OUT/"
for m in "$APPS"/*/meta.md; do
  [ -e "$m" ] || continue
  slug="$(fm_get "$m" slug)"
  repo="$(fm_get "$m" repo)"
  [ -n "$repo" ] || { echo "  - $slug: no repo in meta.md, skipping"; continue; }
  buckets="$(fm_get "$m" artifacts | tr ',' ' ')"
  [ -n "$buckets" ] || buckets="$DEFAULT_BUCKETS"
  # `artifacts: none` — the app is distributed through the stores only
  # (appstore:/playstore: in meta.md); no release asset gets a download button.
  if [ "$buckets" = "none" ]; then
    rm -f "$OUT/$slug.tsv"
    echo "  - $slug: artifacts: none (store links only)"
    continue
  fi
  fetch_app "$repo" "$slug" "$buckets"
done
echo "Done."
