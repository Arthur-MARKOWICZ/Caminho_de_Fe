# Design

## Context

- `lesson_completion`, `quiz_attempt`, `quiz_attempt_answer` e `last_activity` já guardam tudo o que a issue 33 pede de conclusão e erro; só falta agregar.
- Não há histórico de leitura nem de acessos anônimos. O `accessLog` registra só método, rota, status e duração, sem IP. O Caddy do deploy não tem `log`.
- `Runtime.LessonPaths()` devolve o caminho de cada lição do catálogo (`/trilhas/<trilha>/...`), o que liga lição a trilha sem consultar o banco.
- A CLI do servidor segue `reports.go` (`dbFlags`, `db.Open`, queries sqlc); o SEO tem `robots`/`sitemap` em `httpapi/seo.go`.
- Não existe página de privacidade; README e specs a citam como destino dos prazos de retenção (12 meses para reportes e auditoria).

## Goals / Non-Goals

**Goals:**
- Responder "quantos estudam, onde concluem, onde erram" sem tabela, serviço ou cookie novos.
- Garantir por construção que a saída não identifica pessoas.
- Publicar a política de privacidade.

**Non-Goals:**
- Visitantes anônimos e "lições mais abertas": exigiriam registrar eventos de leitura ou um analytics externo. Fica documentado na política.
- Painel web, endpoint HTTP, exportação para outras ferramentas.
- Rotina automática de retenção.

## Decisions

1. **CLI `server metrics active|completion|quiz`**, como `reports`. Sem API HTTP: o autor roda no servidor, sem superfície nova a proteger. `--json` emite JSON; o texto é o padrão.
2. **Agregar em SQL, mapear trilha em Go.** Uma query por assunto devolve contagens por `lesson_id`; o código mapeia lição→trilha com `LessonPaths()` (trilha = segundo segmento do caminho). Conclusão de lição fora do catálogo é ignorada. Alternativa (guardar `trail_id` em `lesson_completion`) exigiria migração e backfill sem ganho.
3. **Aprendizes ativos/dia** = `COUNT(DISTINCT learner_id)` sobre a união de `lesson_completion.completed_at` e `quiz_attempt.submitted_at`, agrupado por dia UTC, janela `--days` (padrão 30). Subconta quem só lê; isso é dito na política e no `--help`.
4. **Taxa por trilha:** "iniciaram" = aprendizes com ≥1 lição concluída na trilha; "concluíram" = aprendizes com todas as lições do trilha. Taxa = concluíram/iniciaram. O total de lições vem do mapa do item 2.
5. **Erro por questão** a partir de `quiz_attempt_answer` (`is_correct`) agrupado por `question_id`, junto com o `quiz_id` da tentativa; ordena por fração errada e depois por total; `--limit` padrão 20.
6. **Limiar de 5.** Qualquer contagem < 5 sai como `<5` e as frações derivadas dela são omitidas, para o agregado não apontar uma pessoa quando há poucos aprendizes. É constante no código, sem flag, para não ser desligado por descuido. O mascaramento é uma função pura testada à parte.
7. **Sem identificadores na saída:** as queries nem selecionam `learner_id` além do `COUNT(DISTINCT ...)`. Um teste varre a saída JSON em busca de campos de conta.
8. **Política em `/privacidade`:** página estática do web (texto em TSX, sem CMS), com rota em `App.tsx`, link no rodapé e URL no `sitemap.xml`. Os prazos de 12 meses passam a constar da política; o README aponta para ela em vez de ser a única fonte.
9. **Texto da política precisa ser verdadeiro hoje:** só afirma "sem IP armazenado" porque o `accessLog` não o grava e o Caddy não tem `log`; o limiter por IP vive em memória. Uma tarefa confere isso antes de publicar o texto.

## Risks / Trade-offs

- [Poucos aprendizes: mesmo agregado pode identificar] → limiar de 5 e a política diz que há mascaramento.
- [Mapeamento lição→trilha depende do pacote carregado; lição removida some das taxas] → lição desconhecida é ignorada sem erro.
- [Métrica "ativos" subconta leitores sem ação] → documentado; evoluir para eventos de leitura seria outra change.
- [Política afirma algo que o deploy futuro quebre (ex.: ligar `log` no Caddy)] → nota em `docs/deploy.md` ao lado do Caddyfile.

## Migration Plan

Aditivo: sem migração nem mudança de API. Rollback: reverter o commit; a página `/privacidade` some e o CLI perde o subcomando.
