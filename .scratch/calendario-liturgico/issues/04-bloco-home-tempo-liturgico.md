# 04: Bloco do tempo litúrgico na home

**What to build:** Ao abrir a home, o aprendiz vê em que tempo litúrgico a Igreja está, a celebração do dia quando houver, e conteúdos para estudar nesta época.

**Labels:** `calendario-liturgico`

**Blocked by:** 03 — API do calendário litúrgico

**Status:** blocked; vale passar pela skill `impeccable` no desenho

- [ ] Mostra tempo e semana ("1ª semana do Advento") e a cor litúrgica como indicador pequeno, sempre com o nome da cor escrito
- [ ] Celebração do dia, quando houver, com link para a página dela (se tiver texto publicado)
- [ ] Até 3 conteúdos ligados, com o tipo de cada um (lição, termo, entrada, evento)
- [ ] Sem conteúdo ligado: só o resumo do tempo e o link para o calendário
- [ ] No Tempo Comum sem celebração: uma linha discreta com link para o calendário
- [ ] A cor não muda o tema do site nem os tokens do DESIGN.md; contraste AA em light e dark
- [ ] Se a API falhar, o bloco some sem quebrar a home
- [ ] Testes de componente: tempo forte com celebração, tempo forte sem conteúdo ligado, Tempo Comum, erro da API
