# Tasks

## 1. Alinhar documentação

- [x] 1.1 Atualizar a seção de metadados editoriais do `README.md` (status derivado sem exigir `responsavelEditorial`; CMS/`published_version_id` como o que esconde rascunho; remover “admin futuro”) e verificar que o texto bate com `openspec/specs/editorial-metadata/spec.md` e com este change
- [x] 1.2 Atualizar o checklist descritivo da issue #25 e/ou `.scratch/producao-web-inicial/issues/07-revisao-editorial-publicacao.md` para o diagnóstico atual (pacote já `published` derivado; falta revisão + editor; política de draft = status quo) e verificar que não afirma mais “tudo é draft”

## 2. Revisão editorial do pacote

- [ ] 2.1 Revisar com a skill `editorial` o lote `classificacaoTematica: introducao` (lições + quizzes pareados); corrigir 🔴/🟡; em cada item aprovado preencher `responsavelEditorial` (admin) e `dataUltimaRevisao`; verificar amostragem de frontmatter e que o lote não regrediu refs/natureza
- [ ] 2.2 Revisar o lote `historia` (lições, quizzes, eventos de timeline ligados) do mesmo modo e verificar o mesmo critério
- [ ] 2.3 Revisar o lote `sacramentos` (lições + quizzes) do mesmo modo e verificar o mesmo critério
- [ ] 2.4 Revisar glossário (`glossario`) e biblioteca (`simbolos`) do mesmo modo e verificar o mesmo critério
- [ ] 2.5 Confirmar que **todos** os 125 itens em `content/` (exceto `catalog.yaml` / `categorias.yaml`) têm `responsavelEditorial` não vazio — script ou grep de auditoria sem falsos negativos

## 3. Check do pacote do repositório

- [ ] 3.1 Estender `checkPublished` para falhar quando `Editor` estiver vazio/whitespace, com teste cobrindo item sem editor e pacote completo passando; verificar `go test ./backend/internal/contentruntime/ -run 'MVP|Published|checkPublished|ParseEditorial' -count=1` (com `-short` se o ambiente não tiver Postgres)

## 4. Integração

- [ ] 4.1 Rodar a verificação do pacote MVP / publicação do repositório e confirmar verde com o `content/` revisado; verificar que fixtures de teste sem editor continuam carregando como `draft` sem quebrar a suíte unitária editorial
