# Proposal

## Why

Issue 73 asks for a guide to pray the Rosary. The prayers exist since issue 68, and `library/simbolos/rosario.md` explains what the Rosary is, but nothing leads the learner through it: which mysteries of the day, which prayer on which bead, which mystery and Bible passage in each decade. The product stays a study path; the guide is study material that walks through the form of the prayer, not a devotional app with reminders or streaks.

## What Changes

- New content kind `devotion`: a versioned Markdown file in `content/devotions/` that describes a devotion as data: an opening, a decade repeated once per mystery, a closing, and optional groups of mysteries tied to days of the week. The Rosary (`terco`) is the first and only devotion shipped.
- Steps point to prayers by identifier, so the text of every prayer is reused from the prayers kind, never copied. Loading fails when a step names a prayer that does not exist.
- Mysteries are data: four groups (gozosos, luminosos, dolorosos, gloriosos), five mysteries each, each with a title and a Bible reference (never the passage text, and no meditation text). Each group declares its weekdays; the client picks the group of the day and lets the learner pick another.
- Contract first: `GET /api/v1/devotions` (summaries) and `GET /api/v1/devotions/{id}` (steps with the prayer text resolved, groups, editorial object). Additive only.
- Web: pages `/devocoes` and `/devocoes/:id`, header entry "Devoções", a step-by-step screen (current bead, next, back, mystery group chooser), usable on a phone and by keyboard and screen reader.
- Android: the same list and guided screen, following the parity rule.
- SEO: metadata for `/devocoes` and `/devocoes/:id`, 404 for an unknown devotion, devotions in `sitemap.xml`.
- Admin: devotions listed, created and edited with the same draft, review and publish flow.
- Content: the devotion `terco` with its 20 mysteries, written with `pesquisa-fontes` and the `editorial` skill, and one new prayer the guide needs: `sinal-da-cruz`, only the short Trinitarian formula (CIC §2157). The closing prayer after the Salve Rainha is out: no open Portuguese wording exists and the project does not translate it.
- Tab icon: `web/public/favicon.svg` already carries the Android launcher drawing (change #90). This change adds the PNG fallbacks (32 and 180 px) generated from that same SVG for browsers that ignore SVG favicons, and declares them in `index.html`.
- `PRODUCT.md` and `docs/paridade-web-android.md` are updated.

Assumptions recorded here (the user can reverse them):
- The Rosary of Mercy and other devotions are out of scope; the `devotion` kind is generic so they can be added later as content only.
- The mystery group of the day follows the weekday only (Mon/Sat joyful, Tue/Fri sorrowful, Wed/Sun glorious, Thu luminous). The Sunday variation by liturgical season is out because the liturgical calendar left the plan (issues 72 and 69).
- Progress through the beads is not saved and does not give XP; closing the page restarts the guide.
- The prayer "Ó meu Jesus" (Fátima) is not used: its rights are reserved (report in `.scratch/oracoes-fontes/`).

## Capabilities

### New Capabilities
- `devotions`: the devotion content kind: file format, steps that reuse prayers, groups of mysteries tied to weekdays, loading rules, runtime and HTTP exposure, and the Rosary shipped in the repository package.

### Modified Capabilities
- `prayers`: the repository package ships eight prayers; `sinal-da-cruz` joins the seven.
- `seo`: devotion routes carry their own metadata, an unknown devotion answers 404, devotions are in the sitemap.
- `local-web-app`: devotion pages with the guided screen, the header link, and the PNG fallbacks of the tab icon.
- `admin-cms-ui`: the admin edits devotions.
- `android-reference-content`: devotion list and guided screen on Android.

## Impact

- Backend: `backend/internal/contentruntime` (new `devotions.go`; `runtime.go`, `validate.go`), `backend/internal/contentstore` (type `devotion`, path `devotions/*.md`), `backend/internal/httpapi` (new `handler_devotions.go`, `handler.go`, `seo.go`, `handler_admin_content.go`), with tests.
- Contract: `openapi/openapi.yaml` (new schemas and paths, `devotion` in `ContentItemType`), regenerated `backend/internal/httpapi/types.gen.go` and `web/src/api/schema.d.ts`; the Android CI job must still pass.
- Web: `App.tsx`, `lib/navigation.ts`, `lib/api.ts`, new `DevotionsPage.tsx` and `DevotionPage.tsx`, admin files under `web/src/admin/content/`, `index.html`, `public/` PNGs, with tests.
- Android: `android/domain`, `android/data`, `android/app` (list, guided screen, Library row, strings).
- Content: `content/devotions/terco.md`, `content/prayers/sinal-da-cruz.md`, a sources note in `docs/`.
- No database migration and no new personal data; the privacy policy does not change. Not searched and not a related-item kind in this change.
