# Pilgrims and lawyer archive

Five public pages from the old site are preserved in `data/information/source.json`, including their original encoding and SHA-256. `snapshot.py` reads only these files over SSH from `root@app-00:/mnt/BIG/apps/derzhavnaya.spb.ru/data`.

`prepare.py` uses HTML5 parsing because the SSI templates have an unclosed `head`. An independent streaming HTML parser checks that every word in each legal publication survives removal of repeated headings and presentation markup. The original snapshot preserves punctuation, whitespace and comments as well. A regression test deliberately deletes a quotation and verifies that the independent audit rejects it.

The pilgrims page links to `/gallery/our-pilgrimages`. Migration 23 replaces its contact link with `mailto:mail@derzhavnaya.spb.ru`, the parish address in the old contact page. Its obsolete HTTP ATI form is replaced with an HTTPS link to `https://trace.ati.su/` and corresponding instructions. These five pages contain no active downloadable files or images; an image in the source belongs to a commented-out draft.

Public pages no longer link back to the retired website. `build_links.py` generates the shared URL registry from the migration catalogues; run it after adding migrated content. The rendering guard resolves links to available documents, gallery albums, media, sections and information pages. Unmapped historical references retain their visible text without an outgoing link. Historical snapshots, source hashes and already-applied migration 22 stay unchanged for provenance and reproducibility.

`data/information/pending-legacy-links.json` records the remaining old URL spellings found in the news and library catalogues for the next content migration. It is an audit inventory, not a list of public links; several spellings may refer to the same page, and some are broken source URLs.

The four legal pages reproduce historical publications, including legislation and court decisions from 1997–2002. They are explicitly presented as archive material, not updated legal guidance. English and French translations are marked unofficial. They were prepared directly in the conversation, without a paid translation API.

Translations in `translations.json` and `*.translations.json` correspond to each nonblank HTML text node, in order. The builder checks complete coverage, all numbers, source hashes and identical HTML structure/links. `localized.json` and migration 22 are generated artifacts. PostgreSQL stores the five originals and ten translations in `web.information_page` and `web.information_page_translation`; normal database backups include them. The query falls back to Russian if a translation is missing or bound to a different source hash.

From the repository root (Python requires `beautifulsoup4` and `html5lib`):

```sh
python tools/information/prepare.py
python tools/information/build_migration.py
python -m unittest discover -s tools/information
sqlc generate
go test ./...
```

The seed is a transactional Goose migration, applied during application startup. Take a database backup before deployment. After migration, compare database rows against the two generated JSON files and check all five routes in RU/EN/FR. Eight legacy paths redirect to the canonical routes. Once migration 22 is deployed, future changes must use a new migration rather than editing the applied seed.
