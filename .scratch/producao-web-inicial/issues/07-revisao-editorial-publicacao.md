# 07: Revisão editorial para publicação

**What to build:** Todo conteúdo exibido publicamente passou por revisão editorial e está com status `published` no runtime; o que não passou não aparece (ou aparece claramente marcado).

**Blocked by:** None (can start immediately).

**Status:** needs-human (revisão de conteúdo e decisão sobre rascunhos)

Situação atual: **nenhum** arquivo do pacote tem `responsavelEditorial` (0/33 lições, 0/33 quizzes, 0/30 termos, 0/20 eventos, 0/9 entradas). Pelas regras do runtime, tudo é `draft`. Algumas entradas também podem não ter referência.

- [ ] Revisar o pacote com a skill `editorial` (fontes, natureza doutrina × história × interpretação, direitos autorais de citações do Catecismo/Bíblia)
- [ ] Preencher `responsavelEditorial` e `classificacaoTematica` onde faltar, e garantir ao menos uma referência por item
- [ ] Decidir o comportamento público dos rascunhos: esconder, mostrar com aviso, ou bloquear o boot em modo produção (`-require-published`)
- [ ] Idealmente, revisão por alguém com formação (catequista/padre/teólogo) antes do lançamento, registrada no próprio responsável editorial
- [ ] Teste no Content Runtime para a regra escolhida (ex.: modo produção não expõe `draft`)
