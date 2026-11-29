# 02h: Telas do CMS

**What to build:** O admin cria e edita todo o conteúdo pela tela, revisa o que os agentes de IA e outros admins enviaram, publica, despublica e consulta o histórico de cada item, sem editar arquivos nem fazer deploy.

**Parent:** 02 — Telas de administração, gestão de conteúdo e CMS

**Blocked by:** 02f — API admin de conteúdo; 02g — Tokens de API (tela de gerenciamento de tokens)

**Status:** ready-for-agent (depois da 02f e da 02g); vale passar pela skill `impeccable` no desenho das telas

- [ ] Lista de conteúdo por tipo, com estado (rascunho, em revisão, publicado, despublicado), autor e canal da última edição
- [ ] Fila "em revisão" como tela principal de trabalho: o que agentes e admins enviaram, mais antigo primeiro
- [ ] Editor de lição em Markdown com pré-visualização igual à página pública
- [ ] Formulários de quiz (perguntas, opções, gabarito, explicação), glossário, biblioteca, linha do tempo e catálogo (ordem de trilhas, cursos, módulos e lições)
- [ ] Referências e metadados editoriais com os critérios de publicação visíveis (o que falta para poder publicar)
- [ ] Revisão: ver o diff entre o rascunho e a versão publicada; publicar, ou devolver com nota
- [ ] Histórico de versões, comparar duas versões e restaurar como rascunho
- [ ] Erro de conflito (409) explicado, com opção de recarregar a versão mais nova
- [ ] Tela de tokens de agente (criar, mostrar uma vez, listar, revogar)
- [ ] Sem upload de imagem (mídia adiada, ver decisões da issue 02)
- [ ] Testes de componente para o fluxo de revisão e para o conflito de edição
