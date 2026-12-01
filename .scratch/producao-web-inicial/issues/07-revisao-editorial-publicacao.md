# 07: Revisão editorial para publicação

**What to build:** Pacote versionado revisado humanamente, com `responsavelEditorial` preenchido em todo item; o status editorial derivado `published` (tema + datas + ≥1 ref) já existe no runtime — o que falta é accountability e revisão, não “tornar published”.

**Blocked by:** None (can start immediately).

**Status:** needs-human (revisão de conteúdo + preenchimento de editor)

**Diagnóstico atual (não é “tudo draft”):** o pacote em `content/` já classifica **125/125** itens como `published` derivado (`classificacaoTematica` + `dataPublicacao` + `dataUltimaRevisao` + ≥1 referência). `responsavelEditorial` está vazio em todos. CMS já esconde rascunhos CMS das rotas públicas via `published_version_id`. Política pública de draft editorial = **status quo** (sem `-require-published`, sem badge no learner).

- [ ] Revisar o pacote com a skill `editorial` (fontes, natureza doutrina × história × interpretação, direitos autorais de citações do Catecismo/Bíblia)
- [ ] Em cada item aprovado: preencher `responsavelEditorial` (admin que revisou) e atualizar `dataUltimaRevisao`
- [ ] Manter política de draft = status quo (CMS/`published_version_id`; não introduzir `-require-published` nem filtragem no learner)
- [ ] Idealmente, revisão por alguém com formação (catequista/padre/teólogo) antes do lançamento, registrada no próprio responsável editorial
- [ ] Extender o check do pacote do repositório para exigir `responsavelEditorial` não vazio (além do `published` derivado já exigido)
