# Design

## Context

See proposal.md for motivation. Today:

- Derived editorial status is `published` when theme + both dates + ≥1 reference are present; `responsavelEditorial` does not affect status (`parseEditorial` / spec atual).
- `checkPublished` in the content runtime enforces repo-package `published` status and primary refs for `doutrinaria`, but not the editor field.
- CMS (`admin-e-cms`) already gates what the public sees via `published_version_id`; drafts/in_review never appear on public routes. `PublishCriteria` already blocks CMS publish without theme/dates/refs.
- The repository package already has 125/125 items at derived `published`, with `responsavelEditorial` empty on all of them.
- README still documents the pre–D-06 rule (editor required for status) and pretends the admin area is future work.

## Goals / Non-Goals

**Goals:**

- Make repo-package accountability machine-checkable (`responsavelEditorial` non-empty) without changing how status is derived.
- Land human editorial review outcomes into `content/` (and bump `dataUltimaRevisao` when an item is accepted).
- Align README (and issue #25 wording) with the two-layer model and the status-quo draft policy.

**Non-Goals:**

- Boot/`-require-published` or any new production gate that refuses to serve derived `draft`.
- Learner UI badge or filtering by derived editorial status.
- Auto-filling `responsavelEditorial` from the CMS session `author_id` on publish (process fills YAML; optional future hook).
- Requiring a theologian/catechist identity in the field (any system admin is enough).

## Decisions

1. **Extend `checkPublished`, do not change `parseEditorial`.**  
   Status derivation stays as-is so fixtures and incomplete CMS drafts keep working. The repo publication check grows one more predicate: `strings.TrimSpace(ed.Editor) != ""`.  
   *Alternative considered:* make editor required for derived `published` — rejected; would break fixtures and contradict D-06 / current OpenAPI note.

2. **Editor value = reviewing admin display name (or stable admin label).**  
   Any system admin may sign. Prefer a human-readable name already used in the product (account display name) over a bare user id in the YAML the learner may see. Exact string is chosen at review time; consistency across a batch is enough.  
   *Alternative:* hard-code `"Equipe editorial"` for everything — weaker accountability; allowed only as interim if a single admin owns the whole pass.

3. **Review workflow is content-first, check-second.**  
   Apply skill `editorial` by theme batches (introdução → história → sacramentos → glossário/símbolos → quizzes paired with lessons). Only after an item is accepted: set `responsavelEditorial` and set `dataUltimaRevisao` to the review day. Do not mass-stamp editors before reading.  
   *Alternative:* stamp all 125 then review — rejected; would fake the check.

4. **Docs fix is part of the change, not a follow-up.**  
   README status bullets and “admin futuro” paragraph update in the same change so operators stop reading the issue’s stale diagnosis.

5. **Draft policy: explicit non-change.**  
   Public visibility remains CMS-only. Spec requirement “Draft is still served” stays. No new flag.

## Risks / Trade-offs

- [Review volume / 125 items] → Mitigate with theme batches and a short finding format (🔴/🟡/🟢); quizzes can reuse the paired lesson’s source check when explanations only restate the lesson.
- [Zero `interpretativa` may hide mislabeled pastoral summaries] → Editorial pass must flag nature mismatches; re-label when needed (may temporarily affect derived status only if refs/theme/dates regress — they should not).
- [Check fails CI until all editors are filled] → Land check + content in the same change/PR, or land content first then flip the check in the final commit of the same PR.
- [Admin name in public API editorial object] → Acceptable; field is already exposed when present. Avoid emails/secrets in the string.

## Migration Plan

1. Review and update `content/` (editors + review dates + any nature/ref fixes).
2. Extend `checkPublished` + tests; confirm MVP package test green.
3. Update README; comment/update issue #25 checklist to the new reality.
4. If production DB was seeded from the old package, re-seed or publish via CMS so live content matches the repo (`content seed --replace` or per-item publish) — ops step, same as other content changes.

Rollback: revert the content and check commits; derived status behavior never changed, so runtime rollback risk is low.

## Open Questions

None that block specs or tasks. Optional later: wire CMS publish to suggest/default `responsavelEditorial` from the session admin — out of scope here.
