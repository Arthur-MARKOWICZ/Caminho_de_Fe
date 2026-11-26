# 02: Telas de administração, gestão de conteúdo e CMS

**What to build:** Quem tem papel `admin` entra numa área administrativa da SPA, onde administra contas, lê os reportes de erro, acompanha os indicadores de uso e gerencia o conteúdo educacional (trilhas, cursos, módulos, lições, quizzes, glossário, biblioteca e linha do tempo) com fluxo de revisão e publicação, sem precisar editar arquivos e fazer deploy. Corresponde ao "Módulo administrativo" (seção 4.6) de `ideia-do-projeto.md`.

**Blocked by:** 01a — Papel de administrador; 07 — Revisão editorial para publicação (define as regras de `draft`/`published` que o CMS precisa respeitar)

**Status:** needs-human (decisões de arquitetura abaixo antes de quebrar em subissues)

**Tipo:** pós-lançamento. A primeira versão pública sai com o conteúdo vindo de `content/` e publicação por deploy. Esta issue é grande e deve virar subissues depois das decisões.

## Decisões a tomar antes de começar

- **Onde mora o conteúdo editado no CMS.** Hoje o Content Runtime carrega `content/` no boot e "publicar = novo deploy". Opções:
  - (a) o conteúdo passa para o PostgreSQL e `content/` vira só a carga inicial/export;
  - (b) o CMS grava os arquivos de `content/` e faz commit no Git (o repositório continua sendo a fonte da verdade e o histórico de revisões);
  - (c) híbrido: rascunhos no banco, publicação gera os arquivos.
  A escolha muda o Content Runtime (recarga a quente em vez de só no boot), o backup (issue 05) e o controle de revisões.
- **Imagens e arquivos:** `stack_tecnologica.md` deixa object storage fora do acordo. Decidir entre disco da VPS (com backup) ou adiar mídia.
- **Mais de um papel?** Hoje só existe `admin`. Revisão editorial costuma pedir pelo menos "editor" (escreve rascunhos) × "revisor/admin" (publica). Decidir se entra aqui.
- **Atualizar `stack_tecnologica.md`**, que lista "CMS online" como fora do acordo.

## Escopo previsto (vira subissues)

### Área administrativa
- [ ] Rotas `/admin/*` na SPA, visíveis só para `role = admin` (via `GET /auth/me`), e rotas `/api/v1/admin/*` protegidas por `requireAdmin` (01a)
- [ ] Layout próprio seguindo `DESIGN.md`, com navegação entre as seções abaixo

### Contas
- [ ] Listar e buscar contas (e-mail, data de cadastro, último acesso), sem expor dados de progresso além do necessário (LGPD, issue 08)
- [ ] Promover/rebaixar admin (mesma regra do último admin da CLI), revogar todas as sessões de uma conta e excluir uma conta
- [ ] Registro de auditoria das ações administrativas (quem, o quê, quando)

### Reportes e indicadores
- [ ] Ler e marcar como resolvidos os reportes de erro (issue 12), substituindo o "comando CLI ou export"
- [ ] Indicadores de utilização agregados (issue 15), sem rastreamento pessoal

### Gestão de conteúdo (CMS)
- [ ] Criar e editar trilhas, cursos, módulos e lições (Markdown com pré-visualização), quizzes (perguntas, opções, gabarito, explicação), termos do glossário, entradas e categorias da biblioteca e eventos da linha do tempo
- [ ] Associar referências e preencher os metadados editoriais (`responsavelEditorial`, `classificacaoTematica`, natureza doutrina × história × interpretação)
- [ ] Fluxo `rascunho → em revisão → publicado`, com despublicação; o público só vê `published` (regra da issue 07)
- [ ] Controle de revisões: histórico de versões por item, com autor e data, e comparar/restaurar
- [ ] Validação igual à do boot do Content Runtime (ids únicos, referências cruzadas, quiz ligado à lição) antes de salvar ou publicar
- [ ] Gerenciamento de imagens e arquivos (conforme a decisão de armazenamento)

### Testes
- [ ] `requireAdmin` em todas as rotas `/api/v1/admin/*` (aprendiz comum recebe 403)
- [ ] Conteúdo em rascunho nunca aparece nas rotas públicas; publicar torna visível sem reiniciar o servidor
- [ ] Ações administrativas geram registro de auditoria
