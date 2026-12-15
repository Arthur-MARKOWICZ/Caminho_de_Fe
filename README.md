# Caminhos da Fé

MVP local: um aplicativo web que abre no navegador da sua máquina, **sem backend remoto**. A API e o Content Runtime estão em **Go**; a interface é uma SPA **Vite + React + TypeScript**.

O conteúdo editorial é escrito no formato de `content/` (`catalog.yaml`, `lessons/*.md`, `quizzes/*.yaml` etc.), mas o servidor o lê do **PostgreSQL**: `content/` é a carga inicial do banco (veja [Conteúdo no banco](#conteúdo-no-banco)). O progresso do aprendiz (conclusões, última atividade, tentativas de quiz, favoritos e XP) fica num **PostgreSQL** indicado por `DATABASE_URL`. O processo aplica as migrações ao subir e não sobe sem um banco acessível. A home lista as trilhas do catálogo e pode mostrar **Continuar**; o React consome `GET /api/v1/catalog`, `GET /api/v1/lessons/{id}` e `GET /api/v1/progress` e não acessa o filesystem editorial nem o banco.

> O progresso que estava no SQLite (`data/caminho-de-fe.sqlite` no modo `go run`, ou o volume Docker `caminho_de_fe_progresso` no modo compose) não é copiado automaticamente. O arquivo e o volume ficam intactos (o compose não usa nem apaga mais esse volume) e podem ser importados para uma conta com o comando `import-sqlite` (veja [Contas e administração](#contas-e-administração)).

## Android

O app Android (`android/`, Kotlin e Jetpack Compose) espelha a web para o aprendiz. A regra de paridade, as exceções e como verificar estão em [docs/paridade-web-android.md](docs/paridade-web-android.md). Testes: `cd android && ./gradlew test` (JVM, sem emulador; precisa de JDK 17+ e do Android SDK com `platforms;android-37.0`).

## Requisitos

- Go 1.26+
- Node.js 22+ e [pnpm](https://pnpm.io/)
- PostgreSQL 17+ (o jeito mais simples é o serviço `postgres` do `compose.yaml`, via Docker)
- Um navegador

## Modo canônico (um processo)

Na raiz do repositório, suba o banco e depois o processo:

```bash
docker compose up -d postgres
export DATABASE_URL=postgres://caminhos:caminhos@127.0.0.1:5433/caminhos
pnpm --dir web install
pnpm --dir web build
go run ./backend/cmd/server content seed --dir content   # só na primeira vez
go run ./backend/cmd/server
```

Abra [http://127.0.0.1:8080](http://127.0.0.1:8080). Esse processo serve a SPA em `web/dist` e a API em `/api/*`.

O Postgres do compose escuta só em `127.0.0.1:5433` (a 5432 costuma estar ocupada por outro Postgres local; troque com `CAMINHOS_PG_PORT`). As credenciais `caminhos`/`caminhos` são só de desenvolvimento. Qualquer outro PostgreSQL serve: basta apontar `DATABASE_URL` para ele.

Opções (os caminhos são relativos ao diretório de onde o comando roda; a flag vence a variável):

| Flag | Variável | Default | Função |
|---|---|---|---|
| `-database-url` | `DATABASE_URL` | (obrigatória) | PostgreSQL do conteúdo e do progresso |
| `-db-max-conns` | `DB_MAX_CONNS` | `5` | Máximo de conexões com o banco |
| `-web` | `WEB_DIR` | `web/dist` | Build estático da SPA |
| `-addr` | | `127.0.0.1:8080` | Endereço HTTP |
| `-insecure-cookie` | `INSECURE_COOKIE=1` | desligada | Tira o atributo `Secure` do cookie de sessão. Necessário para entrar por `http://` em desenvolvimento local; nunca em produção |
| `-app-origin` | `APP_ORIGIN` | (vazio) | `Origin` aceita em pedidos que alteram estado, separadas por vírgula (ex.: `https://caminhos.example.com`). Vazio: só a `Origin` com o mesmo host do pedido |

Sem `DATABASE_URL`, ou com o banco fora do ar, o processo encerra com código 1 e uma mensagem; a senha nunca aparece no log. Sem conteúdo publicado no banco, ou com um conteúdo que quebra as regras do pacote, ele também encerra, e a mensagem manda rodar `content seed`.

## Conteúdo no banco

Cada arquivo do pacote vira um item no PostgreSQL, identificado pelo caminho (`lessons/a-biblia.md`), com todas as versões do texto guardadas e uma delas publicada. O servidor só serve as versões publicadas, validadas com as mesmas regras de sempre.

| Comando | O que faz |
|---|---|
| `server content seed --dir content` | Importa o pacote num banco sem conteúdo. Valida tudo antes e recusa um banco que já tem conteúdo. |
| `server content seed --add-missing --dir content` | Adiciona e publica só os documentos cujo caminho o banco ainda não tem; não altera, republica nem despublica nada existente (nem versões editadas no admin). Valida o pacote e o resultado antes de gravar; não combina com `--replace`. É o que o deploy roda a cada vez. Imprime quantos itens foram adicionados e quantos já existiam. |
| `server content seed --replace --dir content` | Torna o conteúdo publicado igual ao pacote: versão nova só para o que mudou, despublica o que sumiu e mantém o histórico. Imprime quantos itens foram adicionados, alterados, despublicados e mantidos. |
| `server content export --dir saida` | Escreve o conteúdo publicado em arquivos, no formato de `content/` (byte a byte), num diretório vazio. Não muda o banco. |

Com `go run`, troque `server` por `go run ./backend/cmd/server`. Todos usam `-database-url`/`DATABASE_URL`.

Documentos novos entram com `content seed --add-missing`. Depois de editar um documento que já existe em `content/`, rode `content seed --replace` e mande `SIGHUP` ao servidor (`kill -HUP <pid>`) para ele recarregar sem reiniciar. Um conteúdo inválido não é aplicado: o servidor registra o erro e continua servindo o anterior.

> `--replace` é a ponte de carga em lote. A edição do dia a dia passa pela área admin e pela API (seção [Autoria de conteúdo](#autoria-de-conteúdo-cms)); `content export` gera os arquivos para backup e para o Git.

## Contas e administração

O progresso pertence a uma conta (cadastro por e-mail e senha de pelo menos 10 caracteres). Toda conta nova é `learner`; o papel `admin` só se concede pela linha de comando abaixo. Para entrar pelo navegador em `http://127.0.0.1`, suba o servidor com `-insecure-cookie` (ou `INSECURE_COOKIE=1`).

| Comando | O que faz |
|---|---|
| `server admin promote --email autor@example.com` | Torna a conta administradora. |
| `server admin demote --email autor@example.com` | Devolve a conta ao papel `learner`. Recusa rebaixar o último administrador, mesmo com dois rebaixamentos ao mesmo tempo. O papel é lido do banco a cada pedido, então vale na requisição seguinte. |
| `server import-sqlite --file data/caminho-de-fe.sqlite --email autor@example.com` | Copia conclusões, última atividade, tentativas de quiz (com as respostas) e favoritos do SQLite antigo para a conta. Se a conta não existir, cria como `admin` e pede a senha no terminal, sem eco. O XP é recalculado pelas regras atuais (os eventos antigos não são copiados). Roda numa transação e pode ser repetido: não duplica conclusões, favoritos nem tentativas. |

Todos usam `-database-url`/`DATABASE_URL`. O `import-sqlite` lê o arquivo antigo só para leitura e precisa de um terminal (a senha não vem de flag nem de variável).

### Administração de contas e auditoria (API e tela)

Em `/admin/contas` (e `GET /api/v1/admin/accounts`) o admin busca contas por e-mail e pode promover, rebaixar, revogar sessões e excluir. A listagem traz só e-mail, papel, data de cadastro e último acesso, nunca progresso, favoritos nem XP. Pela API, ninguém rebaixa nem exclui a si mesmo e o último administrador não pode ser rebaixado nem excluído (a CLI acima continua podendo rebaixar a si mesma). Excluir apaga a conta e, em cascata, progresso, favoritos, XP e sessões.

Toda ação administrativa grava exatamente um registro em `admin_audit` (conta autora, canal, ação, tipo e id do alvo, resumo e data) na mesma transação da ação; `/admin/auditoria` (`GET /api/v1/admin/audit`) só lê, filtrando por ação e conta.

**Retenção da auditoria.** O registro guarda o id da conta autora e o id do alvo, nunca e-mail, senha nem dado de aprendizado, e sobrevive à exclusão das contas. Prazo de retenção proposto: **12 meses** a partir da data do registro, depois removidos (a finalidade é segurança e prestação de contas da administração). Ainda não há rotina automática de remoção; até existir, a limpeza é manual (`DELETE FROM admin_audit WHERE created_at < now() - interval '12 months'`). O prazo consta da política pública em `/privacidade`; se mudar aqui, mude lá. **Pendente:** a rotina automática ainda não existe, então a limpeza manual acima precisa ser rodada periodicamente para cumprir a política.

## Reportes de erro no conteúdo

Cada lição, verbete, termo do glossário, evento da linha do tempo e resultado de quiz tem o botão "Reportar um problema" (`POST /api/v1/reports`). Aceita visitantes sem conta; com sessão, o reporte guarda a conta. Limites: texto de até 2000 caracteres e 5 envios por hora por IP.

**Privacidade.** A finalidade é só revisar e corrigir o conteúdo. O e-mail de retorno é opcional, fica numa coluna própria, não aparece em nenhuma resposta da API nem no registro de acesso, e só o autor o lê para responder. Ao apagar uma conta o reporte permanece, sem ligação com ela. Prazo de retenção proposto: **12 meses** a partir da data do reporte. Ainda não há rotina automática; até existir, a limpeza é manual:

```sql
DELETE FROM content_report WHERE created_at < now() - interval '12 months';
```

O prazo consta da política pública em `/privacidade`; se mudar aqui, mude lá. **Pendente:** a rotina automática ainda não existe, então a limpeza manual acima precisa ser rodada periodicamente para cumprir a política.

**Ler e triar os reportes.** O admin lê e muda o estado (`open`, `resolved`, `dismissed`, com nota opcional) em `/admin/reportes` ou por `GET /api/v1/admin/reports` e `POST /api/v1/admin/reports/{id}/state`; cada mudança grava `report.state` na auditoria. O antigo comando `server reports` foi removido.

## Métricas de uso

Agregados anônimos lidos direto do banco (só leitura, sem tabela nem serviço novos; `-database-url`/`DATABASE_URL`):

```bash
go run ./backend/cmd/server metrics active [--days 30]      # aprendizes distintos por dia (UTC)
go run ./backend/cmd/server metrics completion              # por trilha: iniciaram, concluíram, taxa; conclusões por lição
go run ./backend/cmd/server metrics quiz [--limit 20]       # questões da mais errada para a menos errada
```

`--json` troca o texto por JSON. A saída nunca traz id nem e-mail de conta, e qualquer contagem abaixo de 5 sai como `<5` (frações derivadas dela são omitidas); o limiar é fixo no código. `active` conta só quem concluiu lição ou enviou quiz no dia: quem apenas lê, e visitantes sem conta, não aparecem. Lições que saíram do catálogo são ignoradas em `completion`. O que isso cobre está dito na política pública em `/privacidade`.

## Autoria de conteúdo (CMS)

O admin cria, edita e publica conteúdo pela tela `/admin/conteudo` ou pela API `/api/v1/admin/content/*` (descrita no `openapi/openapi.yaml`). Toda a área exige sessão de admin.

**Estados.** Cada versão de um item (lição, quiz, glossário, biblioteca, linha do tempo, catálogo) está em `draft`, `in_review`, `published`, `unpublished` ou `superseded` (versão antiga, só no histórico). Há no máximo um rascunho aberto por item. Fluxo: salvar rascunho (`PUT item`, com `baseVersionId`; se outra edição passou na frente, a resposta é 409 e a tela oferece recarregar) → enviar para revisão (`item/submit`) → publicar (`item/publish`) ou devolver com nota (`item/return`, nota obrigatória). `item/unpublish` tira o item do ar; histórico, comparação e restauração (`item/history`, `item/compare`, `item/restore`) não mexem no que está publicado: restaurar cria um rascunho. Transição fora da tabela responde `invalid_transition`.

**Publicação.** Publicar valida o pacote inteiro com a versão candidata no lugar da publicada (ids duplicados, referências quebradas, critérios editoriais), com erros por campo. Se falhar, nada muda. Se passar, a publicação e a auditoria gravam na mesma transação e o runtime recarrega depois do commit, então as rotas públicas refletem a mudança sem reiniciar. Rascunhos, itens em revisão e despublicados nunca aparecem na API pública. Publicar e despublicar só valem com sessão humana.

**Auditoria.** Salvar rascunho, enviar, devolver, publicar, despublicar e restaurar gravam `content.*` em `admin_audit` (conta, canal `session` ou `token <id>`), visível em `/admin/auditoria`. Cada versão guarda autor e canal.

**Tokens de agente.** Em `/admin/tokens` o admin cria tokens (`cdf_...`, mostrados uma vez) que deixam um agente de IA ler o conteúdo e escrever rascunhos (criar, editar, enviar para revisão); publicar e o resto do `/admin` ficam só para a sessão humana. Veja [docs/agentes.md](docs/agentes.md). Indicadores de uso também saem em `/admin/indicadores` (`GET /api/v1/admin/metrics/*`), com a mesma máscara `<5` da CLI.

**Fora desta entrega.** Mídia/upload de imagens.

## Quizzes

Uma lição pode ter **um** quiz opcional. A lição aponta para ele no frontmatter (`quiz: <id>`) e o quiz fica em `content/quizzes/<id>.yaml`:

```yaml
id: primeira-licao
natureza: interpretativa   # obrigatória; ver "Metadados editoriais"
pass: 1            # opcional: acertos mínimos para aprovar; padrão = todas as perguntas
questions:
  - id: onde-ficam-as-licoes
    type: multiple_choice
    prompt: Onde ficam as lições?
    options:
      - id: arquivos
        text: Em arquivos no repositório
      - id: cms
        text: Num CMS online
    answer: arquivos
    explanation: O conteúdo vem de arquivos versionados.
  - id: ensina-doutrina
    type: true_false
    prompt: Esta lição ensina doutrina.
    answer: false     # true ou false, sem lista de opções
    explanation: A lição avisa que ainda não há doutrina nela.
```

O processo **não sobe** se o pacote estiver inconsistente: lição apontando para quiz inexistente, quiz que nenhuma lição usa (ou que duas usam), tipo desconhecido, `answer` fora das opções, ids repetidos, múltipla escolha com menos de duas opções, explicação vazia, chave desconhecida ou `pass` fora de `1..número de perguntas`.

Regras de uso:

- A correção acontece no Go; `GET /api/v1/quizzes/{id}` não devolve gabarito nem explicações.
- Cada envio grava a tentativa e a resposta de cada pergunta. A nota fica congelada: editar o YAML depois não muda tentativas antigas, e uma pergunta removida aparece como "removida" no histórico.
- **Lição com quiz só é concluída pela aprovação no quiz.** `POST /api/v1/lessons/{id}/complete` responde `409 quiz_required` para ela; lições sem quiz seguem com o botão de concluir. Reprovar nunca desfaz uma conclusão.
- A página **Para revisar** lista os quizzes reprovados ou aprovados com erros (pela melhor tentativa).
- Regra editorial: o histórico mostra o texto **atual** da pergunta. Se o sentido de uma pergunta mudar, troque o `id` dela em vez de só editar o texto.

## Biblioteca e glossário

Material de consulta fora das trilhas: não tem quiz e não conta como progresso. Os dois diretórios são opcionais; sem eles, a biblioteca e o glossário ficam vazios.

**Biblioteca** — `content/library/categorias.yaml` declara as categorias (a ordem do arquivo é a ordem na tela) e cada entrada é um markdown em `content/library/**/*.md`:

```yaml
# content/library/categorias.yaml
- id: simbolos
  title: Símbolos
```

```markdown
<!-- content/library/simbolos/cruz.md -->
---
id: cruz
title: Cruz
categoria: simbolos
resumo: Sinal central da fé cristã.
natureza: doutrinaria
---

## Significado

Texto da entrada em markdown. O título já vem de `title:`; não o repita como `#` no corpo.
```

As subpastas só organizam os arquivos e não têm significado: a categoria vem sempre de `categoria:`. Cada entrada tem exatamente uma categoria.

**Glossário** — um arquivo por termo em `content/glossary/<id>.md`, com a definição em markdown no corpo:

```markdown
---
id: eucaristia
termo: Eucaristia
natureza: doutrinaria
---
Definição em markdown.
```

O processo **não sobe** se:
- o nome do arquivo (sem `.md`) for diferente do `id`;
- um id se repetir na biblioteca (mesmo em subpastas diferentes) ou no glossário;
- uma categoria se repetir;
- alguma entrada usar uma categoria não declarada;
- houver entradas sem `categorias.yaml`;
- algum campo obrigatório ou o corpo estiver vazio.

Rotas: `GET /api/v1/library`, `GET /api/v1/library/{id}` e `GET /api/v1/glossary`. O glossário já vem ordenado por termo, ignorando acento e maiúscula. A busca e o filtro de categoria acontecem na SPA.

## Linha do tempo

Acontecimentos em ordem cronológica, fora das trilhas: não têm quiz e não contam como progresso. O diretório é opcional; sem ele, a linha do tempo fica vazia.

Cada evento é um markdown em `content/timeline/<id>.md` (pasta plana, sem subpastas), com a explicação no corpo:

```markdown
---
id: concilio-de-trento
title: Concílio de Trento
ano: 1545
anoFim: 1563
aproximado: false
resumo: Concílio convocado durante a Reforma.
natureza: historica
---

Explicação em markdown.
```

- `ano` é um inteiro, e um número negativo significa antes de Cristo (`-4` é 4 a.C.). Não existe ano 0.
- `anoFim` é opcional e marca um intervalo. Ele precisa ser maior ou igual a `ano`.
- `aproximado` é opcional e vale `false` por padrão.

A data exibida é gerada a partir desses campos. Não escreva a data em texto:

| Frontmatter | Data exibida |
|---|---|
| `ano: 313` | 313 |
| `ano: 30`, `aproximado: true` | c. 30 |
| `ano: 1545`, `anoFim: 1563` | 1545–1563 |
| `ano: -4`, `aproximado: true` | c. 4 a.C. |
| `ano: -63`, `anoFim: -37` | 63–37 a.C. |
| `ano: -4`, `anoFim: 30` | 4 a.C.–30 d.C. |

A ordem é por `ano`, depois evento pontual antes de intervalo, depois `anoFim`, e por fim pelo `id`. Na tela, os eventos ficam agrupados pelo século do `ano`. Um intervalo aparece no século em que começa.

O processo **não sobe** se:
- o nome do arquivo (sem `.md`) for diferente do `id`;
- `ano` estiver ausente, for 0 ou não for um inteiro;
- `anoFim` for 0 ou menor que `ano`;
- `title`, `resumo` ou o corpo estiver vazio.

Rotas: `GET /api/v1/timeline` (lista ordenada, sem o corpo) e `GET /api/v1/timeline/{id}` (com o corpo, ou 404 `timeline_event_not_found`).

## Metadados editoriais

Todo conteúdo do pacote declara de onde vem e que tipo de afirmação faz. Isso vale para lições, entradas da biblioteca, termos do glossário, eventos da linha do tempo e quizzes. As mesmas chaves ficam no frontmatter dos `.md` e na raiz do YAML dos quizzes:

```yaml
natureza: doutrinaria          # obrigatória: doutrinaria | historica | interpretativa
referencias:                   # opcional; na tela, agrupadas por tipo
  - tipo: catecismo            # catecismo | biblia | concilio | magisterio | outra
    citacao: "§1213"
    url: https://www.vatican.va/archive/cathechism_po/index_new/prima-pagina-cic_po.html
  - tipo: biblia
    citacao: Mt 28,19          # url é opcional
responsavelEditorial: Equipe editorial   # opcional
classificacaoTematica: Sacramentos       # opcional
dataPublicacao: 2026-05-01               # opcional, AAAA-MM-DD
dataUltimaRevisao: 2026-06-10            # opcional, AAAA-MM-DD
```

- Cada quiz tem **uma** `natureza`, que vale para o quiz inteiro. As perguntas não têm natureza própria.
- **Status editorial.** O runtime calcula o status de cada conteúdo:
  - `published`: quando há `classificacaoTematica`, as duas datas e ao menos uma referência; `responsavelEditorial` é opcional e **não** altera o status;
  - `draft`: em todos os outros casos. Um item `draft` continua carregando e sendo servido normalmente (sem `-require-published`).

  A API expõe o status no objeto `editorial`. A SPA do aprendiz não mostra esse status nem filtra por ele. O que esconde rascunhos CMS (`draft` / `in_review` / `unpublished`) das rotas públicas é o `published_version_id` — ver [Autoria de conteúdo (CMS)](#autoria-de-conteúdo-cms).
- Na SPA, as páginas da lição, da entrada da biblioteca, do evento e do quiz mostram a natureza, as datas, o responsável e as referências. As referências aparecem na ordem Catecismo, Bíblia, Concílio, Magistério e Outras. No glossário, cada termo mostra a natureza, e as referências ficam recolhidas.

O processo **não sobe** se:
- `natureza` estiver ausente ou tiver outro valor;
- uma referência tiver `tipo` desconhecido ou `citacao` vazia;
- uma `url` não for absoluta `http(s)`;
- uma data não for um dia real no formato `AAAA-MM-DD`;
- `dataUltimaRevisao` for anterior a `dataPublicacao`.

## Favoritos

Você pode favoritar lições (`lesson`), entradas da biblioteca (`library`), termos do glossário (`glossary`) e eventos da linha do tempo (`timeline`).
- Cada favorito é identificado pelo par `(tipo, id)` e fica no banco do progresso.
- Favoritar duas vezes e desfavoritar o que não é favorito não dão erro.
- Uma lição favoritada abre no **primeiro** caminho em que aparece no `catalog.yaml`.
- Se o item sair do pacote, o favorito continua na lista como "Indisponível" e pode ser removido.

Rotas:
- `GET /api/v1/favorites`.
- `PUT /api/v1/favorites/{kind}/{id}`: 204, 400 `invalid_favorite_kind` ou 404 `favorite_target_not_found`.
- `DELETE /api/v1/favorites/{kind}/{id}`: 204 mesmo se o item não era favorito.

## XP e níveis

O XP mede só o progresso de estudo. Ele não tem valor espiritual, e a SPA mostra apenas "Nível N".

| Ação | XP |
|---|---|
| Lição concluída (pelo botão ou pela aprovação no quiz) | +30, uma vez por lição |
| Tentativa de quiz | a nota `round(100 × acertos / total)` (meio para cima) **menos** a melhor nota anterior desse quiz, se for positiva |

- Cada quiz rende no máximo 100 XP. A sequência de notas 50 → 67 → 100 → 100 paga 50, 17, 33 e 0.
- Tentativas reprovadas também pagam pela melhora.
- A primeira tentativa perfeita de uma lição com quiz rende 130 (100 + 30).
- Chegar ao nível _n_ exige `50·n·(n−1)` de XP acumulado: Nível 2 = 100, Nível 3 = 300, Nível 4 = 600, Nível 5 = 1000.
- Abrir conteúdo e favoritar não dão XP.

Cada ganho fica gravado numa tabela append-only (`xp_event`), na mesma transação da ação. Por isso o XP nunca diminui:
- Editar ou remover conteúdo não muda o XP já ganho.
- Mudar estas regras no código não reescreve o XP já ganho, só vale para ações novas.

`GET /api/v1/progress` traz `xp: {total, level, levelStart, nextLevelAt}`, e o resultado de uma tentativa traz `xpAwarded`.

## Docker (opcional)

O `compose.yaml` tem dois serviços: `postgres` (o banco do progresso) e `app` (o mesmo processo do modo canônico numa imagem com binário Go, SPA buildada e `content/` como fonte do seed). Com os dois, dá para rodar sem instalar Go, Node nem PostgreSQL:

```bash
docker compose up -d --build postgres
docker compose run --rm app content seed --dir /app/content   # só na primeira vez
docker compose up --build
```

O `app` só sobe depois que o `postgres` estiver saudável, e sem conteúdo no banco ele sai pedindo o seed.

Abra [http://127.0.0.1:8080](http://127.0.0.1:8080). Para usar outra porta, rode com `CAMINHOS_PORT=9000 docker compose up --build`.

- **Só local:** a porta é publicada apenas em `127.0.0.1`, porque o MVP não tem autenticação.
- **Progresso e conteúdo:** o PostgreSQL guarda o progresso (conclusões, tentativas, favoritos e XP) e o conteúdo no volume `pgdata`, que sobrevive a `docker compose down` e a rebuilds. Só `docker compose down -v` apaga o volume, e com ele tudo; depois é preciso rodar o seed de novo.
- **Conteúdo:** fica no PostgreSQL (volume `pgdata`). A pasta `content/` do repositório é montada só para leitura em `/app/content` para o seed. Depois de editar um arquivo, rode `docker compose run --rm app content seed --replace --dir /app/content` e `docker compose kill -s HUP app`. Se o pacote estiver inconsistente, o `--replace` recusa e nada muda.
- **Código:** mudanças no Go ou na SPA só entram na imagem com `docker compose up --build`.
- **Imagem:** o build tem três estágios (Node para a SPA, Go para o binário, distroless para rodar) e o resultado roda sem shell e com usuário sem privilégios.

## Modo de desenvolvimento (Vite + proxy)

Terminal 1, na raiz (com o `postgres` do compose de pé):

```bash
DATABASE_URL=postgres://caminhos:caminhos@127.0.0.1:5433/caminhos go run ./backend/cmd/server
```

Terminal 2:

```bash
pnpm --dir web install
pnpm --dir web dev
```

O Vite sobe em [http://127.0.0.1:5173](http://127.0.0.1:5173) e encaminha `/api` para `http://127.0.0.1:8080`.

## Testes

Backend (Content Runtime, persistência e HTTP), contra um PostgreSQL real:

```bash
docker compose up -d postgres
TEST_DATABASE_URL=postgres://caminhos:caminhos@127.0.0.1:5433/caminhos go test ./backend/...
```

Cada teste cria um schema próprio nesse banco e o apaga ao terminar, então os testes não se enxergam nem sujam o progresso de desenvolvimento. Sem `TEST_DATABASE_URL`, os testes que usam banco **falham** com a instrução acima. Para pular só esses testes, rode com `-short`.

SPA (Vitest + Testing Library em jsdom, com a API simulada):

```bash
pnpm --dir web test
```
