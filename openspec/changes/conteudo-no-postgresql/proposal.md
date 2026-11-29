# Proposal

## Why

O CMS da issue 02 vai deixar todo admin, e os agentes de IA que ele usa, escrever conteúdo pela API, sem acesso ao repositório. Para isso o conteúdo precisa sair dos arquivos lidos uma vez no boot e passar a morar no PostgreSQL, com histórico de versões e recarga sem reiniciar o servidor. Esta change (subissue 02e) faz só essa troca de fonte, sem mudar nada do que o público vê, para que a API de escrita (02f) e as telas (02h) sejam construídas sobre uma base já testada.

## What Changes

- **Conteúdo no PostgreSQL:** cada documento do pacote (lição, quiz, termo do glossário, entrada e categorias da biblioteca, evento da linha do tempo, catálogo) passa a ser um item no banco, guardado no mesmo formato de texto do arquivo, com histórico de versões. Cada item aponta para a versão publicada (a que o público vê).
- **O Content Runtime lê do banco:** monta o conteúdo a partir das versões publicadas, com os mesmos parsers e a mesma validação de hoje. As rotas públicas devolvem exatamente o mesmo que antes.
- **Recarga a quente:** o Runtime ganha uma recarga que monta e valida o conteúdo novo por inteiro e só então troca o que está no ar. Se a validação falhar, o conteúdo anterior continua sendo servido.
- **`content seed`:** importa `content/` num banco sem conteúdo, com todos os itens publicados (como hoje, tudo o que está no pacote é servido).
- **`content seed --replace` (ponte provisória):** enquanto a API de escrita (02f) não existe, é assim que uma mudança em `content/` chega ao banco. Cria uma versão nova só para os arquivos que mudaram, despublica os que sumiram e mantém o histórico. Depois da 02f, fica só como ferramenta de recuperação.
- **`content export`:** gera os arquivos no formato atual a partir das versões publicadas, para backup legível, diffs e commit periódico no Git. A direção é só banco → arquivo.
- **BREAKING (operação):** o servidor deixa de ler `content/` e a flag `-content`/`CONTENT_DIR` sai. Sem conteúdo publicado no banco, o servidor não sobe e manda rodar `content seed`. O `compose.yaml` e o `Dockerfile` deixam de montar `content/` no app; o seed vira um passo explícito.
- **`stack_tecnologica.md`:** "CMS online" sai da lista de fora do acordo, com o registro desta decisão.
- **A API HTTP não muda.** Contrato, payloads e o status editorial derivado (`editorial-metadata`) continuam iguais.

Fora deste recorte:
- Rascunho, revisão, publicação e despublicação por item, autoria das versões e auditoria (02f).
- Tokens de agente (02g) e telas (02h).
- Decidir o comportamento público dos itens com status editorial `draft` (issue 07).
- Mídia (adiada na issue 02).
- Aviso de recarga entre várias instâncias do servidor (hoje há uma só).

## Capabilities

### New Capabilities
- `content-store`: onde o conteúdo educacional mora e como chega ao público. Cobre os itens e as versões no PostgreSQL, a versão publicada que o Runtime serve, a recarga atômica com recusa de conteúdo inválido, a recusa em subir sem conteúdo, e os comandos `content seed`, `content seed --replace` e `content export`.

### Modified Capabilities
(nenhuma) As regras do pacote (`content-package`, `editorial-metadata`) continuam valendo, agora aplicadas ao conjunto publicado que vem do banco. O comportamento das rotas públicas e do Runtime (`content-runtime`) não muda.

## Impact

- **Código:**
  - `backend/internal/contentruntime/`: os loaders passam a ler de um `fs.FS` em vez de um diretório; `Load` dá lugar a uma abertura que recebe a fonte do conteúdo; o pacote carregado fica atrás de um ponteiro atômico; nova recarga.
  - `backend/internal/db/`: migração nova com as tabelas de conteúdo e queries sqlc para ler as versões publicadas e gravar o seed.
  - `backend/cmd/server/main.go`: subcomandos `content seed` e `content export`; o servidor lê o conteúdo do banco.
  - Helpers de teste do Content Runtime e do `httpapi`, para popular o conteúdo das fixtures no banco.
- **Operação:** `compose.yaml`, `Dockerfile` e README ganham o passo de seed. O backup do PostgreSQL (issue 05) passa a proteger também o conteúdo.
- **Documentação:** `stack_tecnologica.md` e a issue 02e (status editorial explícito fica para a 02f).
- **Dependências:** nenhuma nova.
