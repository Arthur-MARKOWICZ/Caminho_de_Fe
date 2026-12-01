# Tasks

## 1. Shell da área administrativa (02a)

- [x] 1.1 Montar `/api/v1/admin` no router com `RequireAdmin` no grupo inteiro e uma rota de teste; verificar com teste httptest: 401 sem sessão, 403 para aprendiz, 200 para admin, e que uma rota registrada depois já nasce protegida
- [x] 1.2 Criar as rotas `/admin/*` na SPA com `lazy` e guarda por `role` de `GET /auth/me` (login, acesso negado, página inicial); verificar com testes de componente para visitante, aprendiz e admin
- [x] 1.3 Mostrar o link "Administração" só para admin e aplicar o layout do `DESIGN.md` com navegação lateral; verificar com teste de que o aprendiz não vê o link e que o chunk admin não é requisitado em telas públicas (inspeção do build)

## 2. Auditoria (02b)

- [x] 2.1 Migração `admin_audit` (conta, canal, ação, tipo/id do alvo, resumo, data) com `Down`; verificar subindo e descendo a migração no banco de teste
- [x] 2.2 Função de registro chamada dentro da transação da ação, com `Actor` (conta + canal) vindo do `context`; verificar com teste de que ação e registro são atômicos
- [x] 2.3 `GET /api/v1/admin/audit` com paginação e filtros por ação e conta, somente leitura; verificar com testes de filtro, 405 em escrita e 403 para aprendiz
- [x] 2.4 Atualizar OpenAPI e regenerar tipos; verificar que `go build` e a geração do web passam sem diff pendente

## 3. Administração de contas (02b)

- [x] 3.1 `GET /api/v1/admin/accounts` com busca por e-mail e paginação, sem dados de progresso; verificar com teste de que nenhum campo de progresso, favorito ou XP aparece
- [x] 3.2 Ações promover, rebaixar, revogar sessões e excluir, reaproveitando `Promote`/`Demote`, `RevokeAll` e a exclusão de conta, cada uma com um registro de auditoria; verificar com teste de que cada ação gera exatamente um registro
- [x] 3.3 Recusar rebaixar/excluir o último admin e a própria conta pela API; verificar com testes cobrindo os três casos
- [x] 3.4 Telas de contas e de auditoria na área admin; verificar com testes de componente de busca, ação e filtro
- [x] 3.5 Documentar a retenção da auditoria junto à política de privacidade (ou registrar o gancho na issue 08); verificar que o texto consta no documento

## 4. Modelo de autoria de conteúdo (02f)

- [x] 4.1 Migração em `content_version` com `state`, `author_id`, `channel`, `base_version_id`, `note` e índice único parcial de um rascunho por item, convertendo as versões existentes; verificar com teste de migração sobre banco semeado, incluindo `Down`
- [x] 4.2 Máquina de estados com tabela de transições e erro `invalid_transition`; verificar com teste de tabela de todas as transições válidas e inválidas
- [x] 4.3 Operações do store: criar/editar rascunho com `baseVersionId` (409 em conflito), enviar, devolver com nota, listar histórico, comparar e restaurar como rascunho; verificar com testes de store, incluindo conflito e que restaurar não publica
- [x] 4.4 Garantir que `Published` ignora rascunhos, itens em revisão e despublicados; verificar com os testes de contrato públicos passando sem alteração mais um teste novo para cada estado

## 5. Publicação e API admin de conteúdo (02f)

- [x] 5.1 Reaproveitar a validação do boot e os critérios editoriais como função que valida o pacote com a versão candidata no lugar da publicada; verificar com testes de ids duplicados, referência quebrada e falta de referência, com erros por campo
- [x] 5.2 Publicar/despublicar em transação com auditoria e recarga do runtime depois do commit, mantendo o público inalterado se a validação falhar; verificar com teste de ciclo completo visível nas rotas públicas sem reiniciar e teste de publicação inválida
- [x] 5.3 Rotas `/api/v1/admin/content/*` (criar, editar, enviar, devolver, publicar, despublicar, histórico, comparar, restaurar) com publicar/despublicar exigindo sessão humana; verificar com testes de handler, incluindo 409
- [x] 5.4 Descrever tudo no OpenAPI, com erros estruturados e explicativos, e regenerar os tipos; verificar que o spec valida e o código gerado compila

## 6. Telas do CMS (02h)

- [x] 6.1 Listas por tipo e fila "em revisão" (mais antigo primeiro) com estado, autor e canal; verificar com teste de componente de ordenação e colunas
- [x] 6.2 Editor de lição em Markdown com pré-visualização igual à página pública, reutilizando o renderizador público; verificar com teste de que a saída coincide com a da página da lição
- [x] 6.3 Formulários de quiz, glossário, biblioteca, linha do tempo e catálogo, com referências, metadados e pendências de publicação visíveis; verificar com testes de componente de validação e de exibição das pendências
- [x] 6.4 Revisão com diff, publicar e devolver com nota; verificar com teste de componente do fluxo de revisão
- [x] 6.5 Histórico, comparação, restauração e tratamento do 409 com opção de recarregar; verificar com teste de componente do conflito de edição
- [x] 6.6 Passar o desenho das telas pela skill `impeccable` e ajustar; verificar visualmente no preview e que o chunk admin continua separado do bundle do aprendiz

## 7. Integração final

- [x] 7.1 Teste de ponta a ponta no backend: admin cria rascunho, envia, publica por sessão, a rota pública reflete a mudança e a auditoria tem os três registros
- [x] 7.2 Rodar a suíte completa (Go e web), `openspec validate admin-e-cms --strict` e atualizar README e `stack_tecnologica.md` com o fluxo de autoria; verificar tudo verde
- [x] 7.3 Marcar 01a, 02a, 02b, 02f e 02h como concluídas nos arquivos de issue; verificar que 02c, 02d e 02g seguem pendentes

## Workflow follow-up

- Arquivar esta change depois da revisão.
- Planejar 02g (tokens de agente) quando houver demanda concreta.
- Planejar 02c e 02d em changes próprias quando as issues 12 e 15 estiverem resolvidas.
