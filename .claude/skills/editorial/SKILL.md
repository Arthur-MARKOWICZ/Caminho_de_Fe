---
name: editorial
description: >-
  Review and author educational Catholic content for Caminhos da Fé with source
  hierarchy, doctrine-vs-history labeling, revision metadata, and copyright
  checks. Use when writing or reviewing lessons, glossary entries, quizzes,
  timeline events, sacrament explainers, references, or admin content drafts;
  also when the user says "editorial", "revisão editorial", or "checar fontes".
---

# Editorial — Caminhos da Fé

Apply this skill whenever creating or reviewing educational content. Do not invent doctrine. Prefer verified sources. Distinguish nature of claims.

## Source hierarchy (prefer in this order)

1. Catecismo da Igreja Católica
2. Bíblia Sagrada (translations licensed for the project)
3. Documentos do Concílio Vaticano II
4. Documentos oficiais da Santa Sé / Magistério
5. Obras históricas e teológicas de referência (secondary)

Official references to prefer when linking:

- Vaticano: https://www.vatican.va/
- Catecismo: https://www.vatican.va/archive/cathechism_po/index_new/prima-pagina-cic_po.html
- Bíblia: https://www.vatican.va/archive/bible/index_po.htm
- Concílio Vaticano II: https://www.vatican.va/archive/hist_councils/ii_vatican_council/index_po.htm

If a claim cannot be grounded in the hierarchy above, mark it as **interpretativa** or omit it until a source is found.

When a claim needs a source from outside the repository, research it with the `pesquisa-fontes` skill first: it limits web research to the approved list in `.claude/skills/pesquisa-fontes/fontes-aprovadas.md` (or to the sources the user sent) and produces a verified source log to build `referencias` from.

## Nature labels (required on every content unit)

Every lesson, glossary term, timeline event, quiz explanation, or media caption must declare one primary nature:

| Nature | Use when |
|---|---|
| **doutrinária** | Official teaching of the Church (Catecismo, Magistério, conciliar documents) |
| **histórica** | Verifiable historical facts (dates, places, people, events) |
| **interpretativa** | Academic/theological interpretation, pastoral framing, or non-official summary |

Never present interpretativa content as doutrinária. In UI copy and markdown, keep the label visible to editors (and to learners when the product design requires it).

## Revision metadata (required)

Before content is treated as publishable, ensure:

- `referencias` (bibliographic / URLs from the hierarchy)
- `dataPublicacao`
- `dataUltimaRevisao`
- `classificacaoTematica`
- `natureza` (`doutrinaria` | `historica` | `interpretativa`)

`responsavelEditorial` is optional (the project may publish without naming an editor).

Missing fields → content stays **draft**, not published.

Optional `relacionados` (lessons, library entries, timeline events, prayers, saints): a YAML list of `tipo:id` shown as "Para aprofundar". Allowed kinds: `glossary`, `library`, `timeline`, `prayer`, `saint` (a lesson is never a target). One-way, no repeats, target must exist or the package fails to load:

```yaml
relacionados:
  - glossary:eucaristia
  - timeline:concilio-de-trento
```

## Language and audience

- First learning levels: accessible Portuguese; avoid unexplained jargon.
- Introduce technical terms with a short gloss or glossary link.
- Quizzes evaluate **understanding of content**, never faith or spirituality.
- Gamification language must not imply spiritual merit for XP/badges.

## Content types — editorial checks

### Lessons / modules
- One clear learning objective
- Claims cited or labeled
- Related glossary terms and references linked
- No conflation of history and doctrine without labels

### Glossary
- Short definition + deeper explanation
- At least one primary source when nature is doutrinária
- Related terms listed

### Quizzes
- Each item maps to a taught lesson or glossary entry
- Correct answer has a short explanation with nature + source when doctrinal
- No trick questions that depend on contested interpretations without labeling them

### Timeline / map / symbols
- Dates and attributions marked histórica when factual
- Symbolic meanings marked doutrinária or interpretativa as appropriate
- Images: license check (public domain, project license, or properly attributed)

### Sacrament explorers
- Educational structure only — never simulate administering a real sacrament
- Elements, steps, and meanings cited from Catecismo / liturgical sources

## Copyright and media

- Do not paste copyrighted biblical translations or long magisterial texts beyond fair-use/short citation without project license clearance.
- Prefer linking to official Vatican pages for full texts.
- Images and icons need license or public-domain status recorded in metadata.

## Review workflow

When asked to review:

1. Classify each substantive claim (doutrinária / histórica / interpretativa).
2. Check sources against the hierarchy; flag unsupported claims.
3. Check revision metadata completeness.
4. Check tone/audience fit for the intended level.
5. Check copyright/media risk.
6. Return findings as:

```
🔴 Bloqueia publicação — must fix
🟡 Melhorar antes do publish — should fix
🟢 Opcional — nice to have
```

When asked to draft content: produce the draft **plus** the metadata block and nature label; leave publication decision to the human editorial reviewer.

## Out of scope for this skill

- Implementing UI/API code (hand off to OpenSpec / engineering skills)
- Declaring new doctrine
- Pastoral counseling or spiritual direction
