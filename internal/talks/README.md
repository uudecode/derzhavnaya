# Questions and moderation

Public `/talks/ask` accepts Russian questions without an account. The interface
is localized to RU/EN/FR. Email is optional and remains admin-only. The form asks
permission to publish the chosen name, question, answer and translations; users
may use a pseudonym. No email notifications are sent automatically.

The form also discloses the preliminary AI spam check before consent. Only the
question text is sent, never the separate name/email fields. Personal details
typed inside the question itself remain part of that text.

`/admin/talks` requires an admin session and lists pending, published and hidden
records. It supports search, rich-text editing, preview, moderation and translation
retry. Hiding is reversible; this editor does not delete historical questions.
An answer is required for publication. Revision checks prevent stale edits from
overwriting newer work. The original question date is preserved; the first answer
gets today's Moscow date when the editor leaves its date empty.

Migration 33 adds identity/revision metadata and submission/translation queues.
It preserves the old flag semantics (NULL pending, 0 hidden, 1 published) and all
existing originals/translations. It queues no bulk work. A save queues only
missing or stale EN/FR translations of a published answered question. Hiding
cancels its pending jobs. Old translations remain in the database and are shown
only while their source fields match exactly.

The worker uses `derzhavnaya-translator`, translating HTML text nodes and then
reviewing the translation. Names/question/answer are kept separate; email is never
sent to the model. Retries are limited to three attempts per locale, with leases
and source/lease checks before persisting results. Explicit retry reopens failed
jobs. A model review reduces errors but is not a guarantee of translation quality.

Public submissions use CSRF, a honeypot, idempotency UUIDs and database-backed
limits (3 per browser cookie in 15 minutes; 100 total per hour). These limits bound
automated spam but do not replace moderation. No IP addresses are stored. The
request body is capped before CSRF parsing. Cookies must be enabled.

Migration 34 adds a separate, database-held signing key shared across replicas.
Each form has an HMAC token bound to its browser cookie and request UUID, valid
from 3 seconds to 24 hours after issue. Invalid/expired/too-fast tokens refresh
without losing the entered text. Tokens do not prove a human is present: a bot
that fetches the form and waits can pass. CSRF and honeypot checks remain active.

Only new accepted submissions enter the advisory spam queue; there is no archive
backfill. A separate worker uses `derzhavnaya-translator` with strict JSON, at most
1024 output tokens, at most two attempts per question and 30 attempts per clock
hour across replicas (including retries). Excess work waits for the next hour;
the queue never blocks question submission. Failures stay visibly unassessed.
The verdict and short reason are admin-only, escaped text. Suspicious questions
remain pending; the worker cannot publish, hide or delete them. Sensitive topics,
religious disagreement and profanity alone are not spam. Changed source text
invalidates the assessment; moderation during an API call invalidates its result.

Ordinary `go test ./...` uses an HTTP fake and never spends API credits.
`TALKS_TEST_DSN=postgres://.../talks_editor_test go test ./internal/talks -count=1`
checks a disposable database: concurrent duplicate requests, source preservation,
privacy, moderation, stale edits/translations, rate limits and migration rollback.
The DSN must name exactly `talks_editor_test`; that database is reset by the test.
