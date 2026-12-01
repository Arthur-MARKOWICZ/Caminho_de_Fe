# Tasks

## 1. Loaders sobre `fs.FS` (refactor puro)

- [x] 1.1 Trocar `filepath.Glob`, `filepath.WalkDir`, `os.Stat` e `os.ReadFile` dos seis loaders (lições, quizzes, catálogo, biblioteca, glossário, linha do tempo) pelos equivalentes de `io/fs` sobre um `fs.FS`, com caminhos em `/` (design §2). `Load(dir, store)` passa a chamar os loaders com `os.DirFS(dir)`. Verificar que `go test ./backend/...` passa sem mudar nenhum teste, e que as mensagens de erro continuam citando o caminho relativo do arquivo.
- [x] 1.2 Extrair `contentruntime.Build(fsys fs.FS) (*Package, error)`, que faz o parse e a validação inteira sem banco, e fazer `Load` usá-la. Verificar com um teste novo que `Build(os.DirFS(fixture))` dá certo e que `Build` sobre um pacote com quiz faltando devolve o mesmo sentinela de antes (`errors.Is`).

## 2. `Package` imutável e recarga atômica

- [x] 2.1 Mover os campos de conteúdo do `Runtime` para `Package` e guardá-lo num `atomic.Pointer[Package]`. Cada método público lê o ponteiro uma vez e usa só aquele valor (design §4). Verificar que `go test ./backend/...` passa e que `go test -race` não acusa nada nos testes do `contentruntime`.
- [x] 2.2 Introduzir a interface `Source { Published(ctx) (fs.FS, error) }`, o construtor `Open(ctx, store, source)` e o erro `ErrNoContent` (snapshot sem nenhum arquivo). Manter `Load(dir, store)` por enquanto, como `Open` com uma fonte de diretório. Verificar com teste que `Open` com fonte vazia devolve `ErrNoContent`.
- [x] 2.3 Implementar `Reload(ctx)` com mutex: snapshot → `Build` → `Store` só em caso de sucesso. Verificar com testes usando uma fonte em memória (`fstest.MapFS`) que:
  - um título alterado aparece depois do `Reload`;
  - um `Reload` com lição apontando para quiz inexistente devolve erro que cita o quiz e mantém o conteúdo anterior;
  - leituras concorrentes durante `Reload` passam no `go test -race`.

## 3. Content store no PostgreSQL

- [x] 3.1 Criar a migração `00002_content.sql` com `content_item` e `content_version` (design §1): CHECK de `origin`, FK da versão para o item, garantia de que a versão publicada pertence ao item, índice por `path` em `content_version`, e `Down` completo. Verificar em `db/open_test.go` que um banco vazio migra, que Down seguido de Up funciona e que publicar a versão de outro item é recusado pelo banco.
- [x] 3.2 Escrever as queries sqlc (inserir item e versão, publicar, despublicar, listar publicadas com corpo, contar itens, versões por item) e regenerar o código. Verificar que `sqlc generate` não deixa diff pendente e que `go build ./backend/...` passa.
- [x] 3.3 Criar o pacote `backend/internal/contentstore` com a fonte `Published(ctx)`, que monta o `fs.FS` em memória a partir das versões publicadas. Verificar com teste que itens despublicados e versões não publicadas não entram no snapshot.
- [x] 3.4 Implementar `Seed(ctx, db, dir)` (design §5): lista os arquivos, recusa caminhos fora dos padrões aceitos nomeando-os, valida com `Build(os.DirFS(dir))` e grava tudo numa transação com trava, recusando banco que já tem conteúdo. Verificar com testes os cenários do requisito "Seed imports a package into an empty content store" e o de arquivo desconhecido.
- [x] 3.5 Implementar `Replace(ctx, db, dir)`, que devolve as contagens adicionados/alterados/despublicados/inalterados. Verificar com testes os cenários do requisito "Seed with replace brings package changes into the store", inclusive a republicação sem versão nova de um item que volta igual ao pacote, e que o histórico de versões é mantido ("Items keep a history of versions").
- [x] 3.6 Implementar `Export(ctx, db, dir)`, que recusa diretório não vazio e escreve os corpos publicados nos seus caminhos. Verificar com testes: ida e volta byte a byte com a fixture, item despublicado ausente, diretório não vazio recusado e banco inalterado depois do export.

## 4. Runtime servido pelo banco

- [x] 4.1 Criar o helper de teste `contenttest.Load(t, dir)`: `dbtest.Config` → `contentstore.Seed` → `contentruntime.Open` com a fonte do banco, e `Close` no cleanup. Mais uma variante que devolve o erro, para os testes de pacote inválido. Verificar com teste do próprio helper.
- [x] 4.2 Trocar todas as chamadas a `Load(dir, store)`, `mustLoad` e `loadAt` em `contentruntime` e `httpapi` pelo helper, e remover `Load` e a fonte de diretório. Verificar que `go test ./backend/...` passa sem mudar nenhuma asserção, e que `grep -rn "os.ReadFile\|os.DirFS" backend/internal/contentruntime` só encontra testes.
- [x] 4.3 Adicionar o teste de equivalência (design §8): para a fixture e para o pacote do repositório, `Build(os.DirFS(dir))` e `Build(snapshot depois do seed)` dão `Package`s iguais. Mais um teste de ida e volta seed → export byte a byte com o pacote do repositório. Verificar que os dois passam.
- [x] 4.4 Adicionar testes de `httpapi` para os cenários de publicação: termo despublicado ausente de `GET /glossary`, versão mais nova não publicada não servida, e título novo servido depois de `Reload` sem recriar o servidor. Verificar que passam.

## 5. Linha de comando e servidor

- [x] 5.1 Reestruturar `cmd/server/main.go` com despacho de subcomandos (design §7): `content seed [--replace] --dir`, `content export --dir` e, sem subcomando, o servidor. Todos usam `-database-url`/`DATABASE_URL`. Remover `-content`/`CONTENT_DIR`. Verificar em `main_test.go`: subcomando desconhecido sai com código ≠ 0 e uso; `-content` deixou de existir; `--replace` imprime as quatro contagens.
- [x] 5.2 O servidor abre o Runtime com a fonte do banco e traduz `ErrNoContent` em saída ≠ 0 com a mensagem que manda rodar `content seed`, antes de escutar a porta. Verificar com teste do `main` contra um banco migrado sem conteúdo.
- [x] 5.3 Tratar `SIGHUP` chamando `Reload` e registrar no log o sucesso ou o erro, sem derrubar o servidor. Verificar com teste que envia o sinal ao próprio processo (ou chama o handler do sinal) e confere o conteúdo novo e a mensagem de erro de um conteúdo inválido.

## 6. Operação e documentação

- [x] 6.1 Atualizar o `Dockerfile` (sai `ENV CONTENT_DIR`; `content/` continua copiado como fonte do seed) e o comentário do volume em `compose.yaml` (design §9). Verificar com `docker compose up -d --build`: o app sai pedindo o seed; `docker compose run --rm app content seed --dir /app/content` popula; o app sobe e `GET /api/v1/catalog` responde.
- [x] 6.2 Atualizar o README: primeiro uso com `content seed`, atualizar depois de editar `content/` (`--replace` + `docker compose kill -s HUP app`), `content export`, e o aviso de que, depois da API de escrita (02f), editar `content/` deixa de ser o caminho. Verificar seguindo os comandos do README num banco limpo.
- [x] 6.3 Atualizar `stack_tecnologica.md` (tirar "CMS online" da lista de fora do acordo e registrar que o conteúdo mora no PostgreSQL) e a issue `.scratch/producao-web-inicial/issues/02e-conteudo-no-postgresql.md` (o estado explícito de publicação e os critérios editoriais como pré-condição passam para a 02f; aqui ficou só a versão publicada; nota sobre o `--replace` como ponte). Verificar relendo os dois arquivos.

## 7. Verificação integrada

- [x] 7.1 Num banco limpo: `content seed` com o pacote do repositório; editar uma lição numa cópia do pacote; `content seed --replace` com a cópia; `SIGHUP`; conferir pela SPA a lição nova; `content export` e `diff -r` com a cópia sem diferenças. Verificar também que `go test -race ./backend/...` e `go vet ./backend/...` passam.

## Workflow follow-up

- Coordenar com a issue 01 a numeração da migração (quem fizer merge por último renumera).
- Arquivar a change depois da revisão (`/openspec-archive-change`).
