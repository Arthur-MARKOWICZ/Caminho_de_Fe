# 07: Liturgia no CMS

**What to build:** O admin cria, edita, revisa e publica os textos de tempos e celebrações pelo CMS, e marca a que tempos/celebrações cada lição, termo, entrada ou evento está ligado, sem editar arquivos.

**Labels:** `calendario-liturgico`

**Blocked by:** 02 — Tipo de conteúdo `liturgia` e campo `liturgia`; 02h — Telas do CMS (`producao-web-inicial`)

**Status:** blocked

- [ ] Tipo `liturgia` na lista de conteúdo do CMS, com o mesmo fluxo de rascunho → revisão → publicação, diff e histórico dos demais tipos
- [ ] Ao criar texto, o id é escolhido da lista de tempos/celebrações do calendário (não digitado livre); itens que já têm texto aparecem marcados
- [ ] Campo `liturgia` nos formulários de lição, glossário, biblioteca e linha do tempo: seleção múltipla de tempos/celebrações, agrupada por tempo
- [ ] API admin (02f) aceita e valida o campo e o tipo novo, recusando id inexistente
- [ ] Agentes de IA com token (02g) podem enviar textos `liturgia` para revisão como os outros tipos
- [ ] Testes de componente do seletor de liturgia e do fluxo de publicação do tipo novo
