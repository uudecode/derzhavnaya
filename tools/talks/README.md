# Public questions and answers

## Direct translation in Codex

As of 2026-12-06, external model API translation is paused. New translations
are written directly in the subscribed Codex conversation, in small batches.
`data/talks/subscription/batch-*.json` records translations, exact source hashes,
review notes and validation results. These are reviewed by the same assistant;
they must not be described as having a separate model editor pass.

Merge them into the saved completed subset without contacting any model service:

```powershell
python tools/talks/merge_subscription.py data/talks/source.json .temp/talks/completed.json data/talks/subscription .temp/talks/completed.json
```

This validates every original field and translation, refuses source changes or
conflicting existing translations, and keeps record order. Repeating it is safe.
The completed subset is not the full catalogue; import it only with `--partial`.
Usage snapshots are account-wide rounded percentages, not exact batch costs.

As of 2026-12-06, 768 completed records (1536 EN/FR rows) are stored in the
production database. Migration 21 was applied with the import, with the Goose
ledger updated in the same transaction. The 37 reused API drafts in the second
subscription session received a direct source-to-target review in Codex.

To prepare another partial import without calling a model:

```powershell
python tools/talks/build_import.py data/talks/source.json .temp/talks/completed.json .temp/talks/import.sql --partial
```

This checks all published originals, including records not translated yet, and
imports only the completed subset. Existing differing translations cause a full
rollback. Take a fresh backup and verify exact database readback after applying.

## Serving and full archive import

The live pages read reviewed EN/FR translations from `web.talk_translation`.
Russian originals stay in `public.hram_talk`. A translation is used only while
its source name, question and answer still match; otherwise the complete entry
falls back to Russian with `lang="ru"`. Both list and permalink queries require
`flag=1`. Pagination uses the answer date, falling back to the question date and
then a fixed date for undated records, with ID as the tie breaker.

`export.sql` exports only public fields of published records. Do not export the
email column, pending submissions or moderation/history tables to a model.
`data/talks/source.json` is the independent, untouched source snapshot.

From the repository root:

The model commands below are for a future explicitly authorized API run; the
current subscription-only work must not execute them (except `--plan`).

```powershell
python tools/talks/translate.py data/talks/source.json data/talks/catalogue.json --plan
python tools/talks/translate.py data/talks/source.json data/talks/catalogue.json --limit 1
python tools/talks/translate.py data/talks/source.json data/talks/catalogue.json
python tools/talks/validate.py data/talks/source.json data/talks/catalogue.json
python tools/talks/build_import.py data/talks/source.json data/talks/catalogue.json .temp/talks/import.sql
python -m unittest discover -s tools/talks -p 'test_*.py'
go test ./...
go vet ./...
```

Translation is offline and resumable. It uses the existing SSH/LiteLLM bridge;
credentials remain on app-00. Each batch keeps question/answer pairs together,
supplies the companion field as context, and receives a separate bilingual
editor pass. Automated checks cover record IDs, empty fields, numbers, URLs,
HTML structure and remaining Russian prose. Request signatures prevent reuse
of a cache generated with a different prompt or source. `--start-batch` and
`--end-batch` prepare only a selected range; a full run assembles the archive.

Validation exceptions are specific to a field and source hash and include a
reason for manual review. They allow quoted Cyrillic inscriptions or digits
mistyped inside Russian words, without disabling the other checks. They do not
change source text. Automated editing and these checks do not replace a human
review of every theological nuance.

Before applying SQL, take a PostgreSQL backup of `public.hram_talk`,
`web.talk_translation` (if present) and the migration ledger. Apply migration 21
through the application's normal Goose deployment. The import then locks the
source and checks the complete published snapshot, inserts translations, and
verifies every existing translation. A different existing translation causes a
transaction rollback rather than overwriting an edit. Identical repeated imports
are safe. Verify exact database readback and RU/EN/FR pages after import.

No runtime API call, background translation job, or change to the original
MySQL site is involved.
