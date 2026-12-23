# Proposal

## Why

Issue 106 asks for content on the seven capital sins and how to fight them in daily life. The learner can read about the sacraments and prayers, but nothing explains these seven vices, the virtue opposed to each, or how to take them to the examination of conscience and to Confession.

The product stays a study path: the pages are study material with practical suggestions, not a tracker of faults.

## What Changes

- New content kind `sin`: one Markdown file per capital sin in `content/sins/`, with the explanation as the body plus `ordem`, `resumo`, `tentacao` (temptation versus sin), `virtude` (name and about), `cotidiano`, `passos`, `exame` and the usual editorial keys and `relacionados`.
- Doctrine and practical suggestion are kept apart: the body and the temptation note explain the teaching; daily-life examples, steps and examination questions are shown labelled as suggestions.
- Contract first: `GET /api/v1/sins` (summaries, in the traditional order) and `GET /api/v1/sins/{id}`. Additive only.
- Web: pages `/pecados-capitais` and `/pecados-capitais/:id`, header entry "Pecados capitais", editorial block and "Para aprofundar".
- Android: the same two screens, reachable from Biblioteca, plus the search label and internal links.
- Search finds capital sins. SEO metadata, 404 and sitemap for the new routes. Admin creates and edits them with the same draft, review and publish flow.
- Content: the seven files (soberba, avareza, inveja, ira, luxúria, gula, preguiça), written with `pesquisa-fontes` and `editorial`, checked against CIC §1866, each linking to the Ato de Contrição and to the lesson on Penance and Reconciliation.

Decided by the user: own content kind, not library articles and not a kind shared with the virtues of issue 104.

Assumptions (reversible):
- The opposed virtue is text on the sin page. No link to virtue pages, so this change does not depend on issue 104.
- Examination questions are read only: no checkboxes, answers or history, so no personal data is stored.
- Out of scope: favorites, "Reportar um problema", XP, images, and other content declaring a capital sin as related item.

## Capabilities

### New Capabilities
- `capital-sins`: the capital sin content kind: file format, loading rules, tone and doctrine separation, runtime and HTTP exposure, ordering, editorial rules and the seven sins shipped in the repository package.

### Modified Capabilities
- `search`: capital sins are searched, result kind `sin`, ranked last on ties.
- `seo`: capital sin routes carry metadata, unknown ones answer 404, published ones are in the sitemap.
- `local-web-app`: list and detail pages and the header link.
- `admin-cms-ui`: the admin edits capital sins with a form.
- `android-reference-content`: list and detail screens reachable from Biblioteca.

## Impact

- Backend: `backend/internal/contentruntime` (new `sins.go`; `runtime.go`, `search.go`, `validate.go`), `backend/internal/contentstore` (`publish.go`, `store.go`), `backend/internal/httpapi` (new `handler_sins.go`; `handler.go`, `seo.go`, `handler_admin_content.go`), with tests.
- Contract: `openapi/openapi.yaml`, regenerated `types.gen.go` and `web/src/api/schema.d.ts`.
- Web: `App.tsx`, `lib/navigation.ts`, `lib/api.ts`, `SearchPage.tsx`, two new pages, admin files under `web/src/admin/content/`, with tests.
- Android: `domain`, `data`, `app`, with tests.
- Content and docs: `content/sins/*.md`, `docs/pecados-capitais-fontes.md`, `PRODUCT.md`, `docs/paridade-web-android.md`.
- No database migration and no new personal data.
- Issues 104 and 105 are in progress in parallel and touch the same files; expect merge conflicts.
