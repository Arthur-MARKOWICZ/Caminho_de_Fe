# 07: Revisão editorial para publicação

**What to build:** Pacote versionado revisado, com `responsavelEditorial` em todo item e check do repositório exigindo editor não vazio.

**Blocked by:** None.

**Status:** done (change OpenSpec `revisao-editorial-publicacao`)

**Diagnóstico final:** `content/` tem **125/125** itens com status editorial derivado `published` e `responsavelEditorial` preenchido (admin). CMS continua escondendo rascunhos CMS via `published_version_id`. Política pública de draft editorial = **status quo** (sem `-require-published`, sem badge no learner). O check do pacote do repositório exige editor não vazio além do `published` derivado.

- [x] Revisar o pacote com a skill `editorial` (fontes, natureza, direitos autorais)
- [x] Preencher `responsavelEditorial` (admin) e atualizar `dataUltimaRevisao` nos aprovados
- [x] Manter política de draft = status quo
- [ ] Idealmente, revisão por alguém com formação (catequista/padre/teólogo) — opcional / pós-lançamento
- [x] Extender o check do pacote do repositório para exigir `responsavelEditorial` não vazio
