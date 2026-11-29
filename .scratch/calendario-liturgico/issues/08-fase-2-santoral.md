# 08: Fase 2 — santoral

**What to build:** O calendário passa a incluir as memórias dos santos (obrigatórias e facultativas) do Calendário Romano Geral e as próprias do Brasil, com a precedência correta frente a domingos, solenidades e festas, e cada santo pode ganhar seu texto editorial.

**Labels:** `calendario-liturgico`

**Blocked by:** 01, 02, 03, 04, 05, 06

**Status:** needs-triage

- [ ] Levantamento das memórias obrigatórias e facultativas do Calendário Romano Geral e das próprias do Brasil, com fonte (calendário da CNBB, Missal Romano); Martirológio Romano completo fica fora
- [ ] Inclusão como dados no modelo da 01 (grau, regra de data, cor), sem mudar o esquema
- [ ] Precedência: memória que cai em domingo, solenidade, festa, Semana Santa ou Oitava da Páscoa é omitida ou tratada conforme as *Normas Universais*; memórias facultativas em dias de Quaresma tratadas conforme a norma
- [ ] Testes de tabela conferidos contra a CNBB para anos com conflitos de memórias
- [ ] Calendário e página do dia mostram a memória; bloco da home mostra a memória do dia quando não houver celebração maior
- [ ] Plano editorial para os textos dos santos (prioridade, volume, revisão com `pesquisa-fontes` e `editorial`) — os textos em si podem virar issues separadas
- [ ] Triagem antes de começar: confirmar escopo, volume de textos e se cabe numa issue só
