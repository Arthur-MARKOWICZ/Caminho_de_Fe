# Proposal

## Why

A issue #25 (revisão editorial para publicação) ainda descreve um pacote inteiro em `draft` por falta de metadados, mas o runtime e o pacote em `main` já classificam **125/125** itens como `published` derivado. O que falta para fechar a issue é revisão humana com accountability (`responsavelEditorial` por um admin), alinhamento da documentação ao modelo de duas camadas (status editorial × estado CMS), e manter a política pública de rascunhos **como está**.

## What Changes

- Revisar o pacote `content/` com a skill `editorial` (fontes, natureza, copyright/citações) em lotes por tema/trilha
- Preencher `responsavelEditorial` em todo item do pacote versionado (assinatura de qualquer admin do sistema que revisou) e atualizar `dataUltimaRevisao` nos itens aprovados
- Exigir no check do pacote do repositório que `responsavelEditorial` esteja presente e não vazio (além do status `published` já exigido)
- Atualizar README e o texto operacional da issue #25 / scratch `07` para refletir: status editorial derivado (responsável opcional para o *status*), estado CMS (`published_version_id`), e política de rascunho inalterada
- **Não** introduzir `-require-published`, badge de rascunho no learner, nem mudança no boot/API pública além do check do pacote do repositório

## Capabilities

### New Capabilities

- (nenhuma)

### Modified Capabilities

- `editorial-metadata`: o pacote versionado no repositório passa a exigir `responsavelEditorial` não vazio em cada item; o status derivado e o comportamento de servir `draft` permanecem como hoje

## Impact

- Arquivos em `content/` (frontmatter / YAML editorial)
- `backend/internal/contentruntime` (`checkPublished` / testes do pacote MVP)
- `README.md` (seção de metadados editoriais; menção ao CMS)
- Issue #25 / notas em `.scratch/producao-web-inicial` (alinhamento descritivo; não é contrato de runtime)
- Sem mudança de contrato OpenAPI das rotas públicas; CMS/`PublishCriteria` já existentes permanecem
