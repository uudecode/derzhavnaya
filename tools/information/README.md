# Pilgrims and lawyer archive

## Administration

`/admin/pages` edits all existing information pages (contacts, Helios, history,
ruined churches, relics, pilgrims and lawyer pages). Routes, sections and original
source paths stay fixed. There is no page creation, deletion or hiding action:
these addresses are linked by navigation and historical redirects.

Migration 40 adds an optimistic revision counter and enables information-page
jobs in the shared resumable translation queue. It does not alter existing text,
source hashes or translations and does not queue the archive. Saving unchanged
HTML preserves its exact original bytes and source hash. A changed title/body gets
a new source fingerprint, invalidates previous translations and cancels stale
jobs. Until a replacement is complete, readers see Russian. Concurrent stale
saves return 409 and keep the submitted text in the form.

The visual editor supports links, basic formatting and image alt text. Preview
uses the public sanitizer/link rendering pipeline without saving or calling an
LLM. Uploads reuse the library media pipeline and immutable `library/` objects
(30 MB limit, supported book/document/image/audio formats). Images are inserted
at the cursor, other files as download links. Saving publishes immediately;
uploaded objects are public even before the page is saved.

EN/FR translation is an explicit paid action per language through
`derzhavnaya-translator`, with review and resumable fragment progress. The
information-page prompt preserves historical context and contact/payment data;
deterministic checks protect digits, URLs, email addresses and wallet prefixes.
Links, tables and image URLs remain local. Cancelling prevents publication by an
in-flight job, but a provider may still charge for an already submitted request.

Run `go test ./...` and `go vet ./...`. For migration and preservation checks, set
`INFORMATION_EDITOR_TEST_DSN` to an **isolated** database named
`information_editor_test` (the test resets its schemas), then run
`go test ./internal/library -run TestInformationEditorStore -count=1`.
The test audits every seeded page/translation, unchanged saves, edits through the
sanitizer, stale saves/workers, hash matching, explicit translation and rollback.
`TestInformationEditor` covers access, CSRF, preview, upload and paid opt-in with
fixtures; no paid API is needed. Back up the two information tables before
deployment and compare their content checksums (excluding `revision`) afterwards.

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

## Contacts and Helios

Migration 24 adds `/contacts` and `/helios`, with English and French translations prepared directly in the conversation. The complete source snapshots, image manifest, prepared pages and translations are in `data/information/community`. The owner confirmed the address, bank details and every WebMoney identifier on 2026-12-08. Transport routes are reproduced from the original publication with a reminder to check the route before travelling. Helios is presented as a historical article by its then director, without assigning an unsupported publication date.

`snapshot_community.py` reads the two source pages and three photographs from the old host. `prepare_community.py` checks source hashes and uses the independent streaming text audit for both pages, including the article trapped in an unclosed `head`. The old JavaScript email obfuscation is replaced with a normal mailto link; no source JavaScript is executed. Image objects use immutable `library/<sha256>.jpg` keys and the existing library upload tool and sanitizer. Original image bytes are retained; all three alt texts are translated.

```sh
python tools/information/prepare_community.py
python tools/information/build_community.py
python tools/information/build_links.py
python -m unittest discover -s tools/information
go test ./...
```

The community builder verifies all numbers and official Cyrillic route suffixes, source versions and complete translation coverage. Tests also check all WebMoney wallet identifiers, image/link structure, and that a deliberately removed paragraph fails the independent text audit. The database migration expands the section constraint, inserts two originals and four translations, and supports rollback without removing the existing information pages. `/contact.html`, `/road.html` and the new routes with trailing slashes redirect to their canonical pages. Links in other migrated content now resolve the old contact page to `/contacts`.

## Church history

Migration 25 adds `/history` in RU/EN/FR. The original `history.html` is a 22-paragraph parish chronicle covering 2000–2006, not an up-to-date account; the page states its period. `data/information/history` preserves the source, prepared text and direct translations. Run `snapshot_history.py` only to read a new snapshot from the old host, then `prepare_history.py`, `build_history.py` and `build_links.py` to regenerate the seed and link registry.

The independent streaming audit checks every source word despite the unclosed SSI `head`. All dates and numbers are preserved. Eight photo-album links point to the migrated gallery, and the home link points to `/`. The source has no inline photographs. Three references to the icon of Tsarevich Alexei retain their complete wording without links because their destination, `svytany.html`, has not yet been migrated. `/history.html` and `/history/` redirect to `/history`. Tests cover complete text, dates, links, translation word boundaries, active navigation, and the audit's rejection of a deliberately removed paragraph.

## Ruined churches

Migration 26 adds `/ruined`, an illustrated archive covering 22 churches and chapels. It preserves all source prose and 34 photograph captions from `rh.html`; descriptions of buildings, parish personnel and service times are explicitly historical, not current guidance. English and French translations were prepared directly without an external translation API. All 187 nonblank text nodes in each language are checked for coverage and numeric preservation. Image alt text is derived from the translated caption, including the full caption where the source split it across a link.

`data/information/ruined` contains the raw snapshot, the 68-file image manifest (34 originals and 34 thumbnails), catalogue, three translation parts and generated localized rows. Run `snapshot_ruined.py` to refresh the read-only snapshot, then `prepare_ruined.py`, `build_ruined.py`, and `build_links.py`. Use the existing `tools/library/upload.py` with this catalogue's assets to upload immutable `library/<sha256>.jpg` objects. Existing gallery mappings take precedence in the shared legacy registry, while this page uses its own verified library objects.

The importer replaces magnifying-glass popups with linked figures and preserves the caption text in its original position. The same lightbox partial and script serve both the gallery and this article; without JavaScript, each photo link opens the original image. All 22 headings appear in the article contents. Three erroneous September URLs for the pilgrimage of 7 October 2006 are corrected to the already migrated October album. Other links lead to migrated library articles or gallery albums. `/rh.html` and `/ruined/` redirect to `/ruined`.

Tests check full source text with an independent streaming parser, detect deliberately dropped paragraphs and captions, compare all dates, verify every image pair and translated caption, and exercise rendering, the contents, the active menu and the lightbox markup in all three languages. Before deployment, take a database backup and verify the public image bytes. After the startup migration, compare stored rows and all three rendered articles against the catalogue and localized data.
