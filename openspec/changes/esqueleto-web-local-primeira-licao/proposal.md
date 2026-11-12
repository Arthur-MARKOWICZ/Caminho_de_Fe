# Proposal

## Why

O Caminhos da Fé ainda não tem aplicação: não há como abrir o produto no navegador nem provar o seam que vai carregar conteúdo editorial. Sem esse esqueleto, as issues seguintes (catálogo, progresso, quiz) não têm onde se apoiar, e a stack já acordada em `stack_tecnologica.md` permanece só no papel.

## What Changes

- Criar o monorepo mínimo do MVP (`backend/`, `web/`, `content/`, `openapi/`) conforme a stack acordada: binário Go (`chi` + `net/http`) servindo API e estáticos; SPA Vite + React + TypeScript.
- Registrar a stack do MVP de forma mínima no README do repositório (Go + Vite/React, uso local no browser, sem backend remoto).
- Introduzir um pacote de conteúdo versionado com **uma lição fixture** (arquivos no repositório, não CMS).
- Implementar o **Content Runtime** no Go como seam único: carrega o pacote e expõe a lição; o React não parseia arquivos editoriais.
- Exibir essa lição no browser local (Markdown da API renderizado na UI).
- Cobrir o comportamento externo do Content Runtime com pelo menos um teste: fixture → lição visível na seam.

Fora deste recorte (issues seguintes): catálogo de trilhas, progresso SQLite, quizzes, glossário, linha do tempo, favoritos/XP, volume editorial do MVP, empacotamento desktop/mobile, auth e hospedagem online.

## Capabilities

### New Capabilities

- `local-web-app`: abrir o Caminhos da Fé no navegador em modo local, sem servidor remoto, e mostrar a lição obtida pelo Content Runtime.
- `content-package`: pacote editorial versionado no repositório como fonte da verdade; neste recorte, o subconjunto mínimo para uma lição fixture.
- `content-runtime`: seam único entre o pacote versionado e o app de aprendizado; neste recorte, carregar e expor uma lição a partir de fixture.

### Modified Capabilities

- Nenhuma (não há specs principais ainda).

## Impact

- Repositório hoje sem `backend/`, `web/`, `content/` nem `openapi/` — greenfield alinhado a `stack_tecnologica.md`.
- Contrato HTTP inicial (OpenAPI) só para obter a lição fixture; o cliente React consome a API, não o filesystem editorial.
- Dependências novas: Go (chi, oapi-codegen), Vite/React/TypeScript, pnpm, Tailwind + shadcn/ui, react-markdown, testes Go no Content Runtime.
- SQLite, catálogo completo e schema editorial amplo **não** entram nesta change (issues 02, 03 e 07).
- Conteúdo fixture é pedagógico de fumaça, não o pacote real do MVP (issue 09).
