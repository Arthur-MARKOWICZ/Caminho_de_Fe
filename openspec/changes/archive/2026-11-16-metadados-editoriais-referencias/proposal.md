# Proposal

## Why

A política editorial do projeto exige que cada conteúdo declare a sua natureza (doutrinária, histórica ou interpretativa), as referências que o sustentam e os dados de revisão. É isso que permite ao aprendiz separar ensino oficial de interpretação. Hoje lições, biblioteca, glossário e linha do tempo já trazem `natureza` no frontmatter, mas o runtime descarta o campo, e o resto dos metadados nem tem formato. As issues 01, 05 e 06 adiaram esse trabalho para a issue 07. A issue 09, que traz o conteúdo real com doutrina, depende dele.

## What Changes

**Pacote: metadados editoriais em todos os tipos de conteúdo**

- Lições, entradas da biblioteca, termos do glossário, eventos da linha do tempo e quizzes passam a aceitar um mesmo conjunto de chaves editoriais no topo do arquivo (frontmatter nos `.md`, raiz do YAML nos quizzes):
  - `natureza`: **obrigatória**, com os valores `doutrinaria`, `historica` ou `interpretativa`;
  - `referencias`: opcional, uma lista de itens estruturados `{ tipo, citacao, url? }`, em que `tipo` é um de `catecismo`, `biblia`, `concilio`, `magisterio` ou `outra`;
  - `responsavelEditorial`, `dataPublicacao`, `dataUltimaRevisao` (datas `AAAA-MM-DD`) e `classificacaoTematica`: todos opcionais.
- Cada quiz tem uma única `natureza`, no nível do quiz, e não uma por explicação.

**Validação no carregamento**

- O carregamento falha quando:
  - `natureza` está ausente ou tem valor desconhecido. **BREAKING** para pacotes sem `natureza`; todos os arquivos de `content/` já têm o campo, exceto o quiz `primeira-licao`, que passa a ter;
  - uma referência tem `tipo` desconhecido, `citacao` vazia ou `url` que não seja `http(s)` absoluta;
  - uma data é inválida, ou `dataUltimaRevisao` é anterior a `dataPublicacao`.

**Status editorial derivado**

- O runtime calcula para cada conteúdo um status: `publicado` quando estão presentes todos os campos de revisão e pelo menos uma referência, e `rascunho` nos outros casos.
- O status é exposto na API para a futura área de administração. A SPA do aprendiz não mostra o status nem esconde rascunhos.

**Runtime e HTTP**

- Lição, entrada da biblioteca, evento da linha do tempo, quiz e cada termo do glossário passam a carregar um objeto `editorial` (natureza, referências, campos de revisão e status) nas respostas que já existem:
  - `GET /api/v1/lessons/{id}`
  - `GET /api/v1/library/{id}`
  - `GET /api/v1/timeline/{id}`
  - `GET /api/v1/quizzes/{id}`
  - `GET /api/v1/glossary`
- As listagens resumidas (catálogo, biblioteca e linha do tempo) não mudam.

**SPA**

- As páginas de detalhe da lição, da entrada da biblioteca, do evento e do quiz mostram um bloco editorial com:
  - o selo de natureza;
  - as referências agrupadas por tipo, na ordem da hierarquia de fontes e com link quando houver `url`;
  - as datas de publicação e de revisão e o responsável, quando houver.
- O glossário não tem página de detalhe. Cada termo da lista mostra um selo de natureza compacto, e as referências ficam recolhidas.

**Teste no seam**

- Um fixture com metadados completos, outro só com `natureza` e casos inválidos passam pelo `Load`. O teste confere que os campos chegam pelo runtime e pelos handlers com o status certo, e que os casos inválidos falham no carregamento.

**Fora deste recorte**

- A tela de administração e qualquer filtro por status.
- A natureza por explicação de questão e a natureza por afirmação dentro do texto.
- Busca ou filtro por natureza ou por referência.
- Metadados de licença de mídia.
- Conteúdo real com doutrina e referências (issue 09).
- A validação de que uma `url` aponta para um domínio aprovado (isso continua no processo editorial, pelas skills `pesquisa-fontes` e `editorial`).

## Capabilities

### New Capabilities

- `editorial-metadata`: os metadados editoriais de um conteúdo. Cobre:
  - o formato das chaves no pacote, comum a todos os tipos de conteúdo, inclusive quizzes;
  - as regras de validação no carregamento;
  - a forma estruturada das referências;
  - a derivação do status `rascunho`/`publicado`;
  - a exposição desses dados pelo runtime em cada documento de conteúdo.

### Modified Capabilities

- `local-web-app`: as páginas de detalhe da lição, da biblioteca, do evento e do quiz passam a mostrar o bloco editorial, e o glossário mostra o selo de natureza por termo.

## Impact

- **Conteúdo:** `content/quizzes/primeira-licao.yaml` ganha `natureza`. Os demais arquivos já têm o campo e ficam como rascunho.
- **Go (`contentruntime`):**
  - Tipos novos: um bloco editorial comum, a referência, o status e o erro `ErrInvalidEditorial`.
  - Parse e validação compartilhados, chamados pelos loaders de lição, biblioteca, glossário, linha do tempo e quiz. O parser do quiz usa `KnownFields(true)`, então precisa conhecer as chaves novas.
  - Os helpers de fixture dos testes passam a escrever `natureza`.
- **HTTP (`openapi/openapi.yaml`):**
  - Schemas `Editorial` e `Reference`.
  - Propriedade `editorial` obrigatória em `Lesson`, `LibraryEntry`, `TimelineEvent`, `Quiz` e `GlossaryTerm`.
  - Regeneração de `types.gen.go` e de `web/src/api/schema.d.ts`.
- **SPA:** um componente de bloco editorial e um selo de natureza, usados em quatro páginas de detalhe e no glossário, com teste em vitest.
- **Dependências:** nenhuma nova. Não há migração SQLite, porque são metadados de conteúdo carregados em memória.
- **Documentação:** o `README.md` passa a explicar as chaves editoriais e o status.
- **Relação com outras changes:**
  - Os requisitos de biblioteca, glossário e linha do tempo ainda estão em changes não arquivadas (`biblioteca-glossario` e `linha-do-tempo-inicial`).
  - Por isso esta change concentra a regra transversal na capability nova e não modifica aquelas specs.
