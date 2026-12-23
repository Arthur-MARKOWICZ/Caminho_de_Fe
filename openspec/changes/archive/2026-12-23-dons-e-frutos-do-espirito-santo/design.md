# Design

## Context

See `proposal.md`. Observed in the repository:
- The library already has categories declared in `content/library/categorias.yaml`, Markdown entries with `categoria`, `resumo`, editorial keys and `relacionados`, list and detail API, web and Android screens, search, SEO and admin.
- `relacionados` accepts glossary, library, timeline, prayer and saint; a lesson is not a valid target, but a lesson can point to a library entry.
- The deploy runs `content seed --add-missing`: it adds documents by path and never changes an existing one. It validates the resulting published set and aborts the deploy on failure.

## Goals / Non-Goals

**Goals:** content only, no new kind, contract, migration or client code.

**Non-Goals:** see "Out of scope" in the proposal.

## Decisions

1. **Library categories, not a new content kind** (author's choice). The entries are prose with references; nothing needs structured fields. A new kind would repeat the saints work across runtime, contract, web, admin and Android.
2. **Ids**: `dom-<nome>` for gifts, `fruto-<nome>` for fruits, plus `dons-e-virtudes`; files under `content/library/dons/` and `content/library/frutos/`. Names follow the Portuguese Catechism on vatican.va, confirmed during research.
3. **Entry shape** for gifts: explanation, "Na Bíblia e no Catecismo", "Sugestões para o dia a dia", "Sugestão de oração". Fruits: explanation, references and one short suggestion. `natureza: doutrinaria`, Bible by reference only.
4. **Prayers are written by the project** in two or three sentences and labelled as suggestions, so no protected or translated prayer text enters the package. They stay inside the entry, not in the prayers kind.
5. **Virtues**: the difference is explained in prose citing CIC §1803 ff. Checked when applied: issue 104 shipped the `virtues` kind, but `virtue` is not a valid `relacionados` target (`related.go`), so the links are a follow-up.
6. **Production rollout**: add the two categories in the admin and publish before merging (an empty category is valid), merge, then add the `relacionados` line to the lesson in the admin. Alternative: teach `--add-missing` to merge categories; rejected for a one-off. `--replace` is rejected because it would overwrite admin edits.

## Risks / Trade-offs

- [Categories not added before merge] → the import fails and the deploy stops with the old version running; add them and re-run.
- [The approved sources say little about some fruits] → short entry limited to what they support; CIC §1832 and the Bible references are the floor.
- [Catechism order is lost] → the overview entry lists the gifts and fruits in that order.
- [The `change virtudes-no-dia-a-dia` in progress touches the same lesson or catalog] → rebase before merge.
