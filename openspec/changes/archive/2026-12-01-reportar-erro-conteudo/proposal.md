# Proposal

## Why

O conteúdo tem política editorial explícita (fontes, revisão, doutrina vs. história), mas hoje o leitor que acha um erro não tem como avisar o autor. A correção pública é a forma mais barata de revisão contínua (issue #30, bloqueios #21 e #34 já fechados).

## What Changes

- Botão discreto "Reportar um problema" nas páginas de lição, verbete da biblioteca, termo do glossário, evento da linha do tempo e no resultado do quiz, abrindo um formulário curto (tipo do problema + texto + e-mail opcional).
- Novo `POST /api/v1/reports`, aberto a anônimos, que grava o reporte no PostgreSQL com rate limit por IP, limite de tamanho e validação de que o alvo existe no conteúdo carregado.
- `learner_id` é gravado só quando há sessão; sem sessão o reporte segue anônimo.
- Subcomando de CLI do servidor para o autor listar e exportar reportes, sem tela administrativa online.
- Aviso de privacidade no formulário e no README sobre o e-mail opcional e o prazo de retenção.

Fora de escopo: tela de reportes no admin (issue #15), notificação por e-mail ao autor, resposta ao leitor, marcação de reporte como resolvido.

## Capabilities

### New Capabilities
- `content-reports`: o leitor aponta um possível erro num conteúdo e o autor o lê depois, por CLI.

### Modified Capabilities

## Impact

- Backend: migração `00006`, queries sqlc, método no Content Runtime, handler e rota em `httpapi`, contrato OpenAPI e tipos gerados, novo `Limits.ReportIP`, subcomando `reports` em `cmd/server`.
- Web: componente de reporte e uso nas páginas de conteúdo e no resultado do quiz.
- Dados pessoais novos: e-mail opcional de retorno; `README.md` (seção de privacidade) é atualizado. Não há página de política de privacidade no repositório hoje.
