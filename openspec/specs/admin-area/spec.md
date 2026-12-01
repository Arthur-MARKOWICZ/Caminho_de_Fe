# admin-area Specification

## Purpose
Define a área administrativa da aplicação: onde o admin entra, quem a vê e como o servidor protege todas as rotas administrativas de uma só vez.

## Requirements

### Requirement: Admin area is reachable only by admins
A SPA SHALL expor a área administrativa em `/admin`. Um admin logado SHALL ver um link "Administração" e a página inicial do admin. Quem não tem sessão SHALL ser levado ao login; um aprendiz SHALL ver uma página de acesso negado e nunca o link.

#### Scenario: Admin sees the link and enters
- **GIVEN** uma sessão de admin
- **WHEN** a SPA é aberta e o admin acessa `/admin`
- **THEN** o link "Administração" aparece e a página inicial do admin é exibida

#### Scenario: Learner is denied
- **GIVEN** uma sessão de aprendiz
- **WHEN** ele abre `/admin` diretamente
- **THEN** vê "acesso negado" e o link "Administração" não existe em nenhuma tela

#### Scenario: Visitor goes to login
- **GIVEN** nenhuma sessão
- **WHEN** `/admin` é aberto
- **THEN** o visitante é levado ao login

### Requirement: Admin code is loaded on demand
O código das telas administrativas SHALL ser carregado somente quando uma rota `/admin/*` é visitada, sem entrar no pacote inicial do aprendiz.

#### Scenario: Learner bundle excludes admin screens
- **WHEN** um aprendiz navega por qualquer tela pública
- **THEN** nenhum arquivo do código administrativo é requisitado

### Requirement: Every admin API route is guarded as a group
Toda rota sob `/api/v1/admin/*` SHALL exigir papel `admin`, aplicado ao grupo inteiro e não rota a rota. Sem sessão a resposta SHALL ser 401 `auth_required`; para um aprendiz, 403 `forbidden`.

#### Scenario: Visitor on admin API
- **WHEN** qualquer rota `/api/v1/admin/*` é chamada sem sessão
- **THEN** a resposta é 401 `auth_required`

#### Scenario: Learner on admin API
- **GIVEN** uma sessão de aprendiz
- **WHEN** qualquer rota `/api/v1/admin/*` é chamada
- **THEN** a resposta é 403 `forbidden`

#### Scenario: Route added later is protected
- **WHEN** uma rota nova é registrada sob `/api/v1/admin`
- **THEN** ela já responde 401/403 conforme o caso, sem configuração adicional
