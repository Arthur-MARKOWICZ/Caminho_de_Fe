# Spec Delta

## Purpose

Publica o Caminhos da Fé na VPS compartilhada com HTTPS no host acordado, processo isolado da internet direta, Postgres local, segredos fora do Git e procedimento de deploy documentado e verificável.

## ADDED Requirements

### Requirement: Public site serves the agreed HTTPS host
O site em produção SHALL responder em `https://caminho-de-fe.arthurmlopes.systems` com certificado válido e redirecionamento de HTTP para HTTPS.

#### Scenario: Browser reaches the site over HTTPS
- **WHEN** um cliente acessa `https://caminho-de-fe.arthurmlopes.systems`
- **THEN** recebe a SPA/API atrás de TLS válido no hostname acordado

#### Scenario: Plain HTTP is upgraded
- **WHEN** um cliente acessa o mesmo host via HTTP
- **THEN** é redirecionado para HTTPS

### Requirement: Reverse proxy terminates TLS with hardening at the edge
O reverse proxy de borda SHALL fornecer HTTPS automático, HSTS e compressão de resposta; HSTS NÃO é responsabilidade do processo Go.

#### Scenario: Edge enables HSTS and compression
- **WHEN** a resposta passa pelo proxy de produção
- **THEN** HSTS está presente e a compressão de conteúdo está habilitada conforme a configuração de produção

### Requirement: Application and database are not exposed publicly
O processo da aplicação e o PostgreSQL de produção SHALL escutar apenas em interfaces locais (loopback ou rede interna do orquestrador), sem portas de app ou banco publicadas na internet.

#### Scenario: App port is not reachable from the public internet
- **WHEN** um cliente externo tenta conectar diretamente à porta do app ou do Postgres
- **THEN** a conexão não é aceita na interface pública da VPS

### Requirement: Process restarts and respects shared-host limits
O app em produção SHALL reiniciar automaticamente após falha ou reboot, e SHALL ter limites de memória/CPU compatíveis com a VPS compartilhada com outros projetos.

#### Scenario: Process comes back after reboot
- **WHEN** a VPS reinicia
- **THEN** o app volta a atender atrás do proxy sem intervenção manual

### Requirement: Secrets stay outside the repository
Credenciais de produção (`DATABASE_URL` e demais segredos necessários) SHALL viver fora do Git, em arquivo ou mecanismo de ambiente com permissão restrita na VPS.

#### Scenario: Repository does not contain production secrets
- **WHEN** o repositório é inspecionado
- **THEN** não há senhas de produção, `DATABASE_URL` real nem chaves privadas commitadas

### Requirement: Dedicated database role and database
A produção SHALL usar usuário e banco PostgreSQL dedicados ao Caminhos da Fé, com autenticação por senha forte e escuta só local.

#### Scenario: App connects with dedicated credentials
- **WHEN** o app sobe em produção
- **THEN** autentica no Postgres com credenciais dedicadas e obtém acesso ao banco do projeto

### Requirement: Deploy procedure and rollback are documented
O repositório SHALL documentar em `docs/deploy.md` como fazer deploy (manual e via GitHub Actions), quais secrets/variáveis o workflow espera (somente nomes), onde ficam logs e dados, e como reverter para a versão anterior.

#### Scenario: Operator follows deploy.md
- **WHEN** um operador executa o procedimento documentado de deploy
- **THEN** consegue publicar uma nova versão e sabe como reverter se o smoke falhar

### Requirement: Deploy is runnable via GitHub Actions
O repositório SHALL expor um workflow de deploy no GitHub Actions, separado do workflow de CI, acionável por `workflow_dispatch` e por push à branch padrão somente depois que o CI correspondente tiver passado. Pull requests NÃO SHALL disparar deploy automático. O workflow SHALL entregar a aplicação na VPS de produção e falhar se o smoke de `/healthz` no host público não passar.

#### Scenario: Manual deploy from Actions
- **WHEN** um operador dispara o workflow de deploy com `workflow_dispatch` na branch padrão
- **THEN** o job constrói/entrega a versão, aplica na VPS e conclui com sucesso só se `/healthz` no host público estiver saudável

#### Scenario: Main deploy gated by CI
- **WHEN** um push chega à branch padrão e o CI dessa revisão passou
- **THEN** o workflow de deploy pode rodar para essa revisão; se o CI tiver falhado, o deploy NÃO é tratado como sucesso

#### Scenario: Pull requests do not auto-deploy
- **WHEN** um pull request é aberto ou atualizado
- **THEN** nenhum job de deploy para produção é executado automaticamente por esse evento

### Requirement: Post-deploy smoke verifies health and learner progress
Após um deploy bem-sucedido, um smoke test SHALL confirmar `/healthz` saudável e o fluxo cadastro → login → lição → quiz → logout → login de novo com progresso mantido.

#### Scenario: Healthz is healthy after deploy
- **WHEN** o smoke pós-deploy consulta `/healthz` no host público
- **THEN** a resposta indica processo e banco saudáveis

#### Scenario: Progress survives a new session
- **WHEN** o smoke conclui uma lição/quiz com conta e entra de novo
- **THEN** o progresso dessa conta continua presente
