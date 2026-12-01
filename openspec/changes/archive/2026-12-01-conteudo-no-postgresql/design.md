# Design

## Context

O motivo está em `proposal.md` (Why). O estado atual que define a abordagem:

- `contentruntime.Load(contentDir, store)` lê o pacote com `filepath.Glob`, `filepath.WalkDir` e `os.ReadFile` em seis loaders (lições, quizzes, catálogo, biblioteca, glossário, linha do tempo). Os parsers e a validação trabalham sobre os bytes de cada arquivo; só a descoberta dos arquivos depende do disco. Depois abre o learner store (`db.Open`).
- O pacote carregado fica em campos simples do `Runtime` (`lessons`, `quizzes`, `catalog`, `library`, `glossary`, `timeline`), escritos uma vez e nunca mais.
- O status editorial é derivado do frontmatter (`editorial.go`) e aparece na API (`editorial-metadata`).
- São cerca de 74 chamadas de `Load` nos testes, via `mustLoad`/`loadAt` em `contentruntime` e chamadas diretas em `httpapi`. As fixtures ficam em `contentruntime/testdata/fixture` e em diretórios montados em `t.TempDir()`.
- `cmd/server/main.go` só tem flags, sem subcomandos. A issue 01 vai trazer `import-sqlite` e `admin promote/demote`.
- O pacote do repositório tem 127 arquivos `.md`/`.yaml`, 648 KB, sem mídia.
- A migração `00001_initial.sql` (learner store) já existe. A issue 01, em paralelo, também vai criar uma migração nova.

## Goals / Non-Goals

**Goals:**
- Trocar a fonte do conteúdo sem mudar nenhum parser nem nenhuma regra de validação: o banco devolve os mesmos bytes que o arquivo tinha.
- Deixar o modelo pronto para a 02f acrescentar rascunhos, estados de revisão e autoria com migrações novas, sem reescrever esta.
- Fazer toda a suíte de testes passar pelo caminho do banco, para que "nada muda para o público" seja verificado por todos os testes existentes.

**Non-Goals:**
- Modelo relacional por tipo de conteúdo (tabelas de perguntas, opções etc.).
- Estados `draft`/`in_review`, autoria e auditoria (02f).
- Recarga coordenada entre várias instâncias.

## Decisions

### 1. Cada versão guarda o texto do arquivo, identificado pelo caminho no pacote

Duas tabelas na migração `00002_content.sql`:

```
content_item                          content_version
------------------------------        ----------------------------------
path        TEXT PK                   id          BIGINT IDENTITY PK
published_version_id BIGINT NULL  --> path        TEXT FK -> content_item
created_at  TIMESTAMPTZ               body        TEXT NOT NULL
                                      origin      TEXT CHECK (seed|replace)
                                      created_at  TIMESTAMPTZ
```

- `path` é o caminho relativo dentro do pacote (`lessons/a-biblia.md`, `library/simbolos/cruz.md`, `catalog.yaml`). O tipo do item é derivado do caminho. `published_version_id` é NULL quando o item está despublicado, e uma FK composta (ou uma CHECK via trigger) garante que a versão publicada é do próprio item.
- **Por quê:** os parsers atuais continuam valendo sem mudança. O export é byte a byte (inclusive comentários do `catalog.yaml`). O diff entre versões, que a 02f e a 02h vão mostrar, é um diff de texto legível. E um agente de IA escreve Markdown com frontmatter naturalmente.
- **Alternativa considerada:** tabelas por tipo, ou um JSONB por versão. Permitiriam consultas por campo, mas o Runtime monta tudo em memória e não precisa delas. Além disso, exigiriam um serializador de volta para arquivos (o export deixaria de ser byte a byte) e duplicariam a validação. Se a 02h precisar de formulários, eles fazem parse e serialização do texto. O formato guardado não muda.
- `origin` é uma CHECK que a 02f amplia (`session`, `token`) numa migração própria, junto com a coluna de autor (a tabela `learner` ainda não existe).
- Caminhos aceitos: `catalog.yaml`, `lessons/*.md`, `quizzes/*.yaml`, `glossary/*.md`, `timeline/*.md`, `library/categorias.yaml` e `library/**/*.md`. O seed recusa, nomeando, qualquer outro arquivo do diretório, para que nada seja perdido sem aviso.

### 2. Os loaders passam a ler de um `fs.FS`

`Glob`, `WalkDir` e `ReadFile` trocam para `fs.Glob`, `fs.WalkDir` e `fs.ReadFile` sobre um `fs.FS`. Daí sai uma função pura, sem banco:

```
contentruntime.Build(fsys fs.FS) (*Package, error)   // parse + validação inteira
```

- O seed valida com `Build(os.DirFS(dir))`. O Runtime monta o conteúdo com `Build(snapshot)`, onde o snapshot é um `fs.FS` em memória com as versões publicadas (`testing/fstest.MapFS` da biblioteca padrão, ou um mapa equivalente de poucas linhas).
- **Por quê:** é a menor mudança que torna "mesmas regras para arquivos e banco" verdadeiro por construção. A troca para `fs.FS` é um refactor puro e pode ser feita e testada antes de qualquer tabela.

### 3. Pacote `contentstore` separado do Runtime, sem ciclo

```
cmd/server --> contentstore --> contentruntime.Build   (validar no seed)
     |              |
     |              +--> db (queries sqlc)
     v
contentruntime.Open(ctx, store, source)
     source: interface { Published(ctx) (fs.FS, error) }  <-- contentstore implementa
```

- `contentstore` cuida de seed, replace, export e snapshot. `contentruntime` só conhece a interface `Source`. O `cmd` faz a ligação.
- `Open` substitui `Load`: abre o learner store, pede o snapshot e chama `Build`. Sem nenhum item publicado, devolve um erro sentinela (`ErrNoContent`), que o `main` traduz para "rode `content seed`".

### 4. Recarga atômica: `atomic.Pointer[Package]`

- Os campos de conteúdo do `Runtime` vão para um `Package` imutável, guardado num `atomic.Pointer`. Cada método público lê o ponteiro uma única vez no começo e usa só aquele `Package`. Assim uma requisição nunca mistura dois conteúdos (por exemplo, `CompleteLesson` valida contra o mesmo catálogo do começo ao fim).
- `Reload(ctx)`: pega um mutex (uma recarga de cada vez), lê o snapshot, roda `Build` e, só se der certo, faz `Store`. Em caso de erro, devolve o erro e não toca no ponteiro.
- **Gatilho nesta change:** `SIGHUP` no servidor, com log de sucesso ou do erro. É o par natural do `content seed --replace`, que roda em outro processo. A 02f chama `Reload` direto depois de publicar.
- **Alternativa considerada:** `LISTEN/NOTIFY` do PostgreSQL. Resolve várias instâncias, mas hoje há uma só. Fica anotado como evolução.

### 5. Seed e replace

- `content seed --dir <pacote>`: `Build(os.DirFS(dir))` primeiro. Se falhar, nada é escrito. Depois, numa transação: confere que `content_item` está vazia (`LOCK TABLE ... IN EXCLUSIVE MODE` para não haver dois seeds ao mesmo tempo), insere item e versão (`origin = seed`) e publica.
- `content seed --replace --dir <pacote>`: valida o pacote do mesmo jeito. Numa transação, para cada arquivo: item novo cria versão e publica; texto diferente do publicado cria versão e publica; item despublicado com texto igual ao da última versão só é republicado (sem versão nova). Itens fora do pacote são despublicados. No fim, imprime `adicionados / alterados / despublicados / inalterados`.
- Como o pacote inteiro é validado antes, e o conjunto publicado depois do replace é exatamente o pacote, o resultado é sempre válido.

### 6. Export

- `content export --dir <saida>`: recusa diretório não vazio, para não misturar arquivos antigos. Escreve o corpo publicado de cada item no seu caminho (criando subdiretórios) e só lê do banco.

### 7. Linha de comando

- `main` passa a despachar subcomandos pelo primeiro argumento: `content seed`, `content export` ou nenhum (servidor). Cada subcomando tem o seu `flag.FlagSet` e usa as mesmas `-database-url`/`DATABASE_URL`. É a mesma estrutura que a issue 01 vai usar para `import-sqlite` e `admin`.
- Sai `-content`/`CONTENT_DIR` do servidor.

### 8. Testes: tudo passa pelo banco

- Um helper `contenttest.Load(t, dir) *contentruntime.Runtime` (pacote de teste em `internal/`) faz: `dbtest.Config(t)` → `contentstore.Seed(dir)` → `contentruntime.Open`. As chamadas a `Load(dir, store)` e os `mustLoad`/`loadAt` passam a usá-lo, de forma mecânica.
- Os testes que esperam falha ao carregar um pacote inválido continuam funcionando: o seed valida com `Build` e devolve o mesmo erro (mesmos sentinelas com `errors.Is`).
- Teste de equivalência: para o pacote do repositório e para a fixture, `Build(os.DirFS(dir))` e `Build(snapshot depois do seed)` devem dar `Package`s iguais (`reflect.DeepEqual`). Junto com os testes de contrato do `httpapi`, que não mudam, isso cobre "respostas públicas não mudam".
- Teste de ida e volta: seed do repositório → export → comparação byte a byte.

### 9. Docker e compose

- A imagem continua copiando `content/` para `/app/content`, mas agora só como fonte do seed. `ENV CONTENT_DIR` sai.
- O `compose.yaml` mantém o volume `./content:/app/content:ro`, com o comentário atualizado: serve para `docker compose run --rm app content seed --replace --dir /app/content`, seguido de `docker compose kill -s HUP app` (ou de um restart).
- O README documenta: primeiro uso (`content seed`), atualizar depois de editar `content/` (`--replace` + HUP) e exportar.

## Risks / Trade-offs

- [Numeração de migrações em conflito com a issue 01, que também cria uma `00002`] → Quem fizer merge por último renumera a sua migração antes do merge. As duas são independentes (nenhuma FK cruzada nesta change).
- [Refactor grande no Runtime (ponteiro atômico em todos os métodos)] → Fazer em passos: primeiro `fs.FS` com os testes verdes, depois `Package` + ponteiro com os testes verdes, só então o banco.
- [Testes mais lentos, porque cada teste faz um seed] → As fixtures são pequenas e o seed é uma transação com inserção em lote. O pacote do repositório (127 arquivos) só é usado por poucos testes.
- [Duas fontes de verdade enquanto a 02f não existe (`content/` editado à mão e banco)] → O `--replace` torna o pacote a verdade a cada execução, de forma explícita. O README avisa que, depois da 02f, editar `content/` deixa de ser o caminho.
- [Despublicar pelo `--replace` um item que outro item referencia, por exemplo um quiz removido com a lição ainda no pacote] → Impossível: o pacote inteiro é validado antes, e o conjunto publicado vira exatamente o pacote.
- [Um conteúdo inválido no banco impede o servidor de subir] → É o comportamento desejado (igual ao de hoje com arquivos). A recuperação é `content seed --replace` a partir de um pacote válido ou de um `content export` anterior.

## Migration Plan

1. Deploy da migração `00002_content.sql` (o goose roda na partida, mas o servidor novo recusa subir sem conteúdo). Portanto, em cada ambiente: `content seed --dir content/` primeiro, depois subir o servidor novo.
2. Ainda não há produção (issue 04), então o efeito prático é no desenvolvimento local e no compose.
3. **Rollback:** a versão anterior do servidor ignora as tabelas novas e volta a ler `content/`. O `Down` da migração apaga as duas tabelas.

## Notas da implementação

- **`OpenDB` ao lado de `Open`:** o servidor abre o banco uma vez e o passa ao `contentstore` (fonte) e ao Runtime (`contentruntime.OpenDB(ctx, sqlDB, source)`), em vez de dois pools. `Open(ctx, cfg, source)` continua existindo como atalho.
- **`lessons/` passou a ser opcional em `Build`**, como os outros diretórios: o banco não guarda diretórios vazios, e um pacote sem nenhum documento já é recusado antes, com `ErrNoContent`.
- **Testes do próprio `contentruntime`:** eles não podem importar `contenttest`/`contentstore` (ciclo de import: `contentstore` importa `contentruntime`). Por isso usam um helper interno (`seed_test.go`) que grava as linhas com as queries geradas e lê as versões publicadas do banco. Os testes de `httpapi` e do `cmd` usam `contenttest`, que passa pelo `contentstore` de verdade.
