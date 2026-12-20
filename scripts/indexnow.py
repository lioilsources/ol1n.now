#!/usr/bin/env python3
"""IndexNow for olin.now: tell Bing, Yandex, Seznam & co. which pages changed.

Two steps, both run by .github/workflows/deploy.yml around the Pages deploy:

  indexnow.py prepare [DIST] [OUT]
      Before upload. Hashes every page listed in DIST/sitemap.xml and writes
      DIST/indexnow-manifest.tsv (url TAB sha256), which ships with the site.
      Compares it with the manifest of the live site and writes the URLs that
      are new or changed to OUT (default: run/indexnow-urls.txt). When the live
      manifest cannot be read (first run, outage), every sitemap URL is listed.

  indexnow.py submit [OUT]
      After the deploy. POSTs the listed URLs to api.indexnow.org and Seznam in
      batches of at most 10000 (the protocol limit).

The key is public by design: static/<key>.txt is served from the site root and
the search engines fetch it to verify the submission. Both steps print a short
report (also to $GITHUB_STEP_SUMMARY on CI) and exit non-zero on failure; the
workflow marks them continue-on-error so a failed ping never fails a deploy.
"""
import hashlib
import json
import os
import re
import sys
import time
import urllib.error
import urllib.request
import xml.etree.ElementTree as ET

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
# api.indexnow.org shares with every participating engine; Seznam is pinged
# directly as well, as the original inline step did.
ENDPOINTS = ("https://api.indexnow.org/indexnow", "https://search.seznam.cz/indexnow")
MANIFEST = "indexnow-manifest.tsv"
BATCH = 10000
UA = "olin.now-deploy (IndexNow)"


def summary(text):
    print(text)
    path = os.environ.get("GITHUB_STEP_SUMMARY")
    if path:
        with open(path, "a", encoding="utf-8") as f:
            f.write(text + "\n")


def site_url():
    with open(os.path.join(ROOT, "CNAME"), encoding="utf-8") as f:
        host = f.read().strip()
    return host, "https://" + host


def find_key():
    static = os.path.join(ROOT, "static")
    for name in sorted(os.listdir(static)):
        m = re.fullmatch(r"([0-9a-f]{32})\.txt", name)
        if not m:
            continue
        with open(os.path.join(static, name), encoding="utf-8") as f:
            if f.read().strip() == m.group(1):
                return m.group(1)
    raise SystemExit("error: no IndexNow key file static/<32 hex>.txt")


def url_to_file(dist, site, url):
    # Mirrors build-site.sh: "/" is index.html, store pages keep their .html
    # name, standalone pages are listed by their extensionless canonical URL.
    path = url[len(site):].lstrip("/") if url.startswith(site) else ""
    if path == "":
        path = "index.html"
    elif not path.endswith(".html"):
        path += ".html"
    return os.path.join(dist, path)


def read_sitemap(dist):
    ns = {"s": "http://www.sitemaps.org/schemas/sitemap/0.9"}
    tree = ET.parse(os.path.join(dist, "sitemap.xml"))
    return [loc.text.strip() for loc in tree.getroot().findall("s:url/s:loc", ns)]


def fetch_live_manifest(site):
    # Cache-busting query: Cloudflare sits in front of Pages.
    req = urllib.request.Request(
        f"{site}/{MANIFEST}?t={int(time.time())}", headers={"User-Agent": UA}
    )
    try:
        with urllib.request.urlopen(req, timeout=30) as r:
            body = r.read().decode("utf-8")
    except (urllib.error.URLError, OSError) as e:
        print(f"live manifest unavailable ({e}); submitting every URL")
        return None
    live = {}
    for line in body.splitlines():
        parts = line.split("\t")
        if len(parts) == 2:
            live[parts[0]] = parts[1]
    return live


def prepare(dist, out):
    host, site = site_url()
    urls = read_sitemap(dist)
    rows = {}
    for url in urls:
        f = url_to_file(dist, site, url)
        try:
            with open(f, "rb") as fh:
                rows[url] = hashlib.sha256(fh.read()).hexdigest()
        except OSError:
            rows[url] = "missing"
    with open(os.path.join(dist, MANIFEST), "w", encoding="utf-8") as fh:
        for url, h in rows.items():
            fh.write(f"{url}\t{h}\n")

    live = fetch_live_manifest(site)
    if live is None:
        changed = list(rows)
    else:
        changed = [u for u, h in rows.items() if live.get(u) != h]

    os.makedirs(os.path.dirname(os.path.abspath(out)), exist_ok=True)
    with open(out, "w", encoding="utf-8") as fh:
        fh.write("".join(u + "\n" for u in changed))
    basis = "no live manifest, all URLs" if live is None else "vs live manifest"
    summary(f"IndexNow prepare: {len(changed)} of {len(rows)} URLs to submit ({basis})")


def post(endpoint, body):
    req = urllib.request.Request(
        endpoint,
        data=body,
        method="POST",
        headers={"Content-Type": "application/json; charset=utf-8", "User-Agent": UA},
    )
    try:
        with urllib.request.urlopen(req, timeout=60) as r:
            return r.status, ""
    except urllib.error.HTTPError as e:
        return e.code, e.read().decode("utf-8", "replace")[:300]
    except (urllib.error.URLError, OSError) as e:
        return 0, str(e)


def submit(out):
    host, site = site_url()
    key = find_key()
    try:
        with open(out, encoding="utf-8") as fh:
            urls = [l.strip() for l in fh if l.strip()]
    except OSError:
        summary(f"IndexNow submit: no URL list at {out} (prepare did not run?)")
        return 1
    if not urls:
        summary("IndexNow submit: nothing changed, no request sent")
        return 0
    failed = 0
    for i in range(0, len(urls), BATCH):
        batch = urls[i : i + BATCH]
        body = json.dumps(
            {
                "host": host,
                "key": key,
                "keyLocation": f"{site}/{key}.txt",
                "urlList": batch,
            }
        ).encode("utf-8")
        for endpoint in ENDPOINTS:
            status, detail = post(endpoint, body)
            ok = status in (200, 202)
            failed += not ok
            line = f"IndexNow submit: {len(batch)} URLs -> {endpoint} HTTP {status}"
            summary(line + ("" if ok else f" (FAILED) {detail}"))
            if not ok and os.environ.get("GITHUB_ACTIONS"):
                print(f"::warning::{line} {detail}")
    return 1 if failed else 0


def main(argv):
    if len(argv) < 2 or argv[1] not in ("prepare", "submit"):
        print(__doc__)
        return 2
    default_out = os.path.join(ROOT, "run", "indexnow-urls.txt")
    if argv[1] == "prepare":
        dist = argv[2] if len(argv) > 2 else os.path.join(ROOT, "dist")
        prepare(dist, argv[3] if len(argv) > 3 else default_out)
        return 0
    return submit(argv[2] if len(argv) > 2 else default_out)


if __name__ == "__main__":
    sys.exit(main(sys.argv))
