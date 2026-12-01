# http-hardening Specification

## Purpose
Torna o processo HTTP do Caminhos da Fé seguro e operável na internet: timeouts, limites de corpo, cabeçalhos, cache de estáticos, health check, shutdown gracioso, access log e rate limit nas mutações.

## Requirements

### Requirement: HTTP server enforces request timeouts
O processo SHALL escutar com um servidor HTTP que aplica limites de tempo de leitura de cabeçalhos, leitura do corpo, escrita da resposta e conexão ociosa, de modo que conexões lentas não travem o processo indefinidamente.

#### Scenario: Slow header read is cut off
- **GIVEN** o servidor está escutando
- **WHEN** um cliente abre a conexão e demora além do limite de cabeçalhos para completar a requisição
- **THEN** o servidor encerra essa conexão sem bloquear as demais

### Requirement: Process shuts down gracefully on stop signals
Em `SIGTERM` ou `SIGINT`, o processo SHALL parar de aceitar conexões novas, concluir (ou expirar) as em andamento, fechar o runtime/banco e sair, sem perder escritas já confirmadas ao cliente.

#### Scenario: SIGTERM drains in-flight work
- **GIVEN** o servidor está atendendo pedidos
- **WHEN** recebe `SIGTERM` ou `SIGINT`
- **THEN** deixa de aceitar conexões novas, espera o drenagem das ativas até um prazo, fecha o runtime e termina

#### Scenario: SIGHUP still reloads content
- **GIVEN** o servidor está no ar
- **WHEN** recebe `SIGHUP`
- **THEN** tenta recarregar o conteúdo publicado e continua escutando (sem shutdown)

### Requirement: Request bodies are size-limited
Todo endpoint que lê um corpo SHALL rejeitar corpos maiores que o limite com 413 e um erro JSON, sem consumir o restante do corpo além do limite.

#### Scenario: Oversized JSON body returns 413
- **WHEN** um `POST` ou `PUT` de autenticação, atividade, tentativa de quiz, favorito ou escrita admin envia um corpo acima do limite
- **THEN** a resposta é 413 com erro JSON e o corpo não é processado como sucesso

### Requirement: Security response headers are always set
Toda resposta HTTP do processo SHALL incluir `Content-Security-Policy` (sem `unsafe-eval`), `X-Content-Type-Options: nosniff`, `Referrer-Policy`, `Permissions-Policy` e `X-Frame-Options: DENY`. HSTS NÃO é responsabilidade deste processo.

#### Scenario: API response carries security headers
- **WHEN** qualquer rota `/api/v1/*` responde
- **THEN** os cabeçalhos de segurança listados estão presentes e a CSP não permite `unsafe-eval`

#### Scenario: Theme boot needs no inline script
- **WHEN** a página inicial da SPA é servida
- **THEN** o boot de tema carrega por arquivo estático, sem script inline no HTML

### Requirement: Static assets and API use correct Cache-Control
Arquivos sob `/assets/` com nome hashado SHALL ser servidos com `Cache-Control: public, max-age=31536000, immutable`. `index.html` SHALL usar `no-cache`. Respostas sob `/api/` SHALL usar `no-store`.

#### Scenario: Hashed asset is immutable
- **WHEN** um cliente pede um arquivo em `/assets/` com hash no nome
- **THEN** a resposta inclui `Cache-Control: public, max-age=31536000, immutable`

#### Scenario: index.html is revalidated
- **WHEN** um cliente pede `index.html` (diretamente ou via fallback da SPA)
- **THEN** a resposta inclui `Cache-Control` com `no-cache`

#### Scenario: Learner API is not stored
- **WHEN** qualquer rota `/api/*` responde
- **THEN** a resposta inclui `Cache-Control: no-store`

### Requirement: Health check probes process and database
O processo SHALL expor `GET /healthz` que confirma que o processo está vivo e que o PostgreSQL responde a uma consulta simples. Sucesso SHALL ser 200; falha do banco SHALL ser 503.

#### Scenario: Healthy process and database
- **GIVEN** o banco responde
- **WHEN** `GET /healthz` é chamado
- **THEN** a resposta é 200

#### Scenario: Database unreachable
- **GIVEN** o banco não responde
- **WHEN** `GET /healthz` é chamado
- **THEN** a resposta é 503

### Requirement: Access log is structured and privacy-safe
Cada requisição HTTP SHALL produzir um log estruturado com método, rota, status e duração. O log MUST NOT registrar IP completo, cookie, token, senha ou e-mail.

#### Scenario: Successful request is logged without PII
- **WHEN** uma requisição autenticada completa
- **THEN** o log contém método, rota, status e duração e não contém IP completo, cookie, token, senha nem e-mail

### Requirement: Panics become JSON 500 responses
Um panic no tratamento de uma requisição SHALL ser recuperado e resultar em resposta 500 com erro JSON, sem derrubar o processo.

#### Scenario: Handler panic is recovered
- **WHEN** um handler entra em panic
- **THEN** o cliente recebe 500 com erro JSON e o processo continua escutando

### Requirement: Mutating API methods are rate-limited by client IP
`POST`, `PUT` e `DELETE` sob `/api/v1` (incluindo `/api/v1/admin/*`) SHALL ser limitados por IP do cliente em memória. Exceder o limite SHALL responder 429. Os limites específicos de login, cadastro e quiz permanecem e NÃO são removidos.

#### Scenario: Burst of mutations from one IP is throttled
- **WHEN** o mesmo IP envia mais mutações do que o limite na janela
- **THEN** as excedentes respondem 429

#### Scenario: Admin mutations share the generic limit
- **WHEN** um IP dispara `POST`/`PUT`/`DELETE` em `/api/v1/admin/*` além do limite
- **THEN** a resposta é 429

#### Scenario: Existing auth and quiz limits still apply
- **WHEN** login, cadastro ou envio de quiz estouram seus limites próprios
- **THEN** a resposta continua 429 conforme esses limites, independentemente do limite genérico

### Requirement: Listen address comes from flag or environment
O endereço de escuta SHALL ser configurável por flag e pela variável de ambiente `ADDR`, no mesmo padrão das demais configs do servidor (`WEB_DIR`, `DATABASE_URL`).

#### Scenario: ADDR environment sets the listen address
- **GIVEN** `ADDR` está definida e a flag correspondente não foi passada
- **WHEN** o servidor sobe
- **THEN** ele escuta nesse endereço
