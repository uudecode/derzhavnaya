# Legacy archive and domain cutover

This stage preserves 51 additional public pages, 250 media files (101,448,309
bytes), and the old URL registry. It does not change DNS or remove the old server.
The archive is explicitly historical and retains the original language.

`source.json` contains original public HTML bytes, their encoding and SHA-256;
`catalogue.json` contains the cleaned pages and immutable media manifest. No
private directories, login data or unanswered questions are included.

## Rebuild and verify

From the repository root, with BeautifulSoup and html5lib available:

    python tools/cutover/prepare.py
    python tools/information/build_links.py
    go test ./...

`TestRemainingArchivePreservesOriginalText` tokenizes the original source
independently of the importer, then checks word counts after the actual Go HTML
sanitizer. This covers unclosed heads and noscript fallback text. The migration
test uses only the explicitly named disposable `cutover_migration_test` database:

    CUTOVER_MIGRATION_DSN=postgres://.../cutover_migration_test go test ./internal/web/handlers -run TestArchiveMigration

It checks up/down/up, exact stored content, unchanged existing information pages,
and exclusion of unpublished news and questions from the sitemap.

To refresh the source snapshot, run `snapshot.py` on app-00, supplying JSON on
stdin: `known` is the list of registry paths, and `include` is the list of
`source_path` values from this archive. The latter prevents already imported
archive pages from disappearing from a subsequent snapshot. Root is fixed to
`/mnt/BIG/apps/derzhavnaya.spb.ru/data`.

Upload the catalogue's `assets` with `tools/library/upload.py` on app-00. It
defaults to verification; `--apply` uploads only missing immutable objects and
checks their stored SHA-256. Verify public downloads and byte ranges for media
before deploying. Future source updates require a new migration once 00032 has
been deployed.

## Source limitations

- Three Putilovo photos (2005-05-06_19, _21, _22) and their thumbnails are already
  absent on the source server. Their references cannot be restored from this
  snapshot; available captions remain.
- A malformed nested href in `links-derzhavnaya.html` is repaired using the URL
  present in that same source line. Other external links are historical and may
  no longer work.
- The Gatchina video article has inconsistent years in its original title and
  prose. Both are retained without inventing a correction.
- Nine audio/video recordings are indexed, including one audio file no longer
  linked from any old HTML page. Original filenames identify them.
- Google HTML verification and the Yandex TXT file are empty on the old server;
  their paths/bytes are preserved, but this does not establish functional search
  ownership verification. The other Yandex HTML file has its original content.
- `/kalendar.html` is intentionally not restored: that service was disabled at
  the owner's request. No private `/litchno/` content is migrated.

## Remaining cutover work

Public question submission and moderation are added separately in migration 33;
see `internal/talks/README.md`. Keep the old site available until the remaining
editorial screens are ready. Before changing the domain, compare live
MySQL/PostgreSQL counts again, capture new content added during migration, verify
DNS/TLS/media and search ownership, and retain a restorable old-site backup.
