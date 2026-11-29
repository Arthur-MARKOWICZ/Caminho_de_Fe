# 05: Página do calendário e de cada tempo/celebração

**What to build:** O aprendiz abre o calendário, vê o ano litúrgico atual organizado por tempo, navega para o ano anterior ou seguinte e abre a página de qualquer tempo ou celebração para ler sobre ela e chegar aos conteúdos ligados.

**Labels:** `calendario-liturgico`

**Blocked by:** 03 — API do calendário litúrgico

**Status:** blocked; vale passar pela skill `impeccable` no desenho

## Calendário
- [ ] Rota do calendário mostra o ano litúrgico atual por padrão, com ciclo dominical (A/B/C) e ferial (I/II) no topo
- [ ] Agrupado por tempo; cada linha com data, nome da celebração, grau e cor (indicador + nome)
- [ ] Celebração com texto publicado vira link; sem texto, aparece sem link
- [ ] O dia de hoje fica destacado
- [ ] Navegação para o ano anterior e o seguinte, respeitando a faixa 1970–2100
- [ ] Entrada no menu de navegação junto com biblioteca, glossário e linha do tempo

## Página do tempo/celebração
- [ ] Texto, selo de natureza editorial, bloco editorial e referências, iguais às outras páginas de conteúdo
- [ ] Próximas datas em que ocorre
- [ ] Lista de conteúdos ligados
- [ ] Id sem texto publicado ou inexistente: estado vazio/404 coerente com o resto do app

## Testes
- [ ] Testes de componente das duas páginas, da navegação entre anos e dos limites da faixa
- [ ] Responsivo (celular e desktop) e light/dark
