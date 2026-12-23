# Proposal

## Why

Issue 105 asks for content on the seven gifts of the Holy Spirit (CIC §1830-1831): what each one is, where it comes from in Scripture and the Catechism, how to live it, a prayer, and how a gift differs from a virtue. The author decided that the twelve fruits (CIC §1832) are included. The lesson on Confirmação says the sacrament increases the gifts but the learner has nowhere to read what they are.

## What Changes

- Two new library categories, `dons` and `frutos`, after `simbolos`.
- `dons`: one entry per gift (sabedoria, entendimento, conselho, fortaleza, ciência, piedade, temor de Deus), each with an explanation in the project's own words, Bible and Catechism references, practical examples and a prayer; plus one entry on the gifts and how they differ from the virtues.
- `frutos`: one shorter entry per fruit of CIC §1832, twelve in all.
- Doctrine is kept apart from practical suggestion: examples and prayers sit under headings that say they are suggestions, and a prayer written by the project is never presented as a prayer of the Church.
- Links: gift entries relate to the glossary term `crisma`; the lesson `confirmacao` relates to the overview entry.
- Written with the `pesquisa-fontes` and `editorial` skills, with an audit trail in `docs/dons-fontes.md`.

Decisions taken with the author: fruits are in scope, and the content lives in the existing Biblioteca, not in a new section. So there is **no** new OpenAPI contract, endpoint, page or screen, which narrows the wording of the issue: the library contract, web pages and Android screens already serve categories and entries. Parity holds without code on either client.

Out of scope: a header menu entry, ordering by the Catechism (the library orders by title inside a category), links to virtue items (`virtue` is not yet a valid related target), favorites or reports beyond what library entries already have.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `library`: the repository package ships the gifts and fruits categories and their entries.

## Impact

- Content: `content/library/categorias.yaml`, twenty new files under `content/library/`, `content/lessons/confirmacao.md`.
- Tests: one repository package check in `backend/internal/contentruntime/package_mvp_test.go`.
- Docs: `docs/dons-fontes.md`.
- **Production**: the deploy seed (`--add-missing`) does not change existing documents, so `categorias.yaml` and the lesson must be edited in the admin; the categories must exist there **before** the merge, or the deploy stops at the import.
