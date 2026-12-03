# Proposal

## Why

O autor não sabe quantas pessoas estudam, quais trilhas são concluídas nem onde os aprendizes erram (issue 33). Também não existe política de privacidade pública, e vários textos do README e dos specs a citam como "gancho". Queremos medir o uso sem rastrear pessoas e sem nenhum serviço novo na VPS.

## What Changes

- Novo subcomando `server metrics` (como `server reports`) que lê agregados direto do PostgreSQL: aprendizes ativos por dia, conclusão por trilha e erro por questão de quiz.
- Saída só com contagens; nunca lista aprendizes, e contagens abaixo de um limiar mínimo aparecem como `<5`.
- Nenhuma tabela nova, nenhum evento de leitura e nenhum analytics externo: tudo vem de `lesson_completion`, `quiz_attempt`, `quiz_attempt_answer` e `last_activity`.
- Nova página pública `/privacidade`, linkada no rodapé e no sitemap, que consolida o que o site guarda, por quanto tempo e como as métricas são feitas.
- Fora do escopo (e dito na política): visitantes anônimos, "lições mais abertas" (substituído por "mais concluídas" e "onde pararam"), qualquer métrica por pessoa.

## Capabilities

### New Capabilities
- `usage-metrics`: agregados anônimos de uso consultados pelo autor via CLI.
- `privacy-policy`: página pública com a política de privacidade e retenção.

### Modified Capabilities

## Impact

- Backend: `backend/cmd/server/metrics.go`, `main.go` (uso e despacho), queries sqlc em `backend/internal/db/queries/metrics.sql`, método do Content Runtime para ligar lição a trilha.
- Web: página `PrivacyPage`, rota em `App.tsx`, link no rodapé, entrada no sitemap.
- Docs: README (CLI), política passa a ser a fonte dos prazos de retenção.
- Sem mudança de API HTTP nem migração.
