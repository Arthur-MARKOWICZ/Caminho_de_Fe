# Proposal

## Why

Issue 104 asks for a "Virtudes" section: what each virtue is according to the Catechism (CIC §1803-1845) and concrete ways to live it day to day. Today the app has saints, prayers and devotions, but nothing that leads the learner from doctrine to daily practice.

## What Changes

- New content kind `virtue`: Markdown files in `content/virtues/`, one per virtue. Seven ship: prudência, justiça, fortaleza, temperança (cardinal) and fé, esperança, caridade (theological).
- The body carries what the Church teaches; practical examples, what opposes the virtue (lack and, where it makes sense, excess), a purpose for the week and examination-of-conscience questions are structured fields, shown apart and labelled as suggestions.
- Links to saints, prayers and glossary through the existing related items; links to sacraments as links in the body to the existing lessons.
- Contract first: `GET /api/v1/virtues` and `GET /api/v1/virtues/{id}`. Additive only.
- Web: `/virtudes`, `/virtudes/:id`, header entry "Virtudes", SEO metadata, 404 and sitemap.
- Android: same list and detail screen (parity rule).
- Admin: virtues are listed, created and edited with the existing draft, review and publish flow.
- Content written with `pesquisa-fontes` and `editorial`, in own words, with a sources note in `docs/virtudes-fontes.md`.

Decided by the user: the purpose of the week is **text only**. Nothing is marked, tracked or stored, so there is no personal data, migration or privacy-policy change.

Assumptions (the user can reverse them):
- Virtues are not searched, favorited or reportable and give no XP, like devotions.
- Lessons, saints and other content do not point back to a virtue (`virtue` is not a related-item target).
- Gifts of the Holy Spirit (#105) and capital sins (#106) are separate changes.

## Capabilities

### New Capabilities
- `virtues`: the virtue content kind, its file format, loading rules, API exposure and the seven virtues shipped in the repository.

### Modified Capabilities
- `related-content`: a virtue may declare related items.
- `editorial-metadata`: virtues follow the same nature, editorial and publication rules.
- `seo`: virtue routes have metadata, 404 and sitemap entries.
- `local-web-app`: virtue pages and header link.
- `admin-cms-ui`: the admin edits virtues.
- `android-reference-content`: virtue list and detail on Android.

## Impact

- Backend: `backend/internal/contentruntime` (new `virtues.go`, `runtime.go`, `validate.go`, `related.go`), `contentstore`, `httpapi` (new handler, `handler.go`, `seo.go`, `handler_admin_content.go`).
- Contract: `openapi/openapi.yaml`, regenerated Go and web types.
- Web: routes, header, `lib/api.ts`, two pages, admin content tables.
- Android: `domain`, `data`, `app`.
- Content and docs: `content/virtues/*.md`, `docs/virtudes-fontes.md`, `docs/paridade-web-android.md`, `PRODUCT.md`.
- No database migration and no new dependency.
