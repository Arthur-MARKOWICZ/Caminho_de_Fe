# Caminhos da Fé

MVP local: um aplicativo web que abre no navegador da sua máquina, **sem backend remoto**. A API e o Content Runtime estão em **Go**; a interface é uma SPA **Vite + React + TypeScript**.

O conteúdo editorial vive em `content/` (`catalog.yaml`, `lessons/*.md` e `quizzes/*.yaml`) e só o processo Go o lê. O progresso do aprendiz (conclusões, última atividade e tentativas de quiz) fica num SQLite local. A home lista as trilhas do catálogo e pode mostrar **Continuar**; o React consome `GET /api/v1/catalog`, `GET /api/v1/lessons/{id}` e `GET /api/v1/progress` e não acessa o filesystem editorial nem o arquivo SQLite.

## Requisitos

- Go 1.22+
- Node.js 22+ e [pnpm](https://pnpm.io/)
- Um navegador

## Modo canônico (um processo)

Na raiz do repositório:

```bash
pnpm --dir web install
pnpm --dir web build
go run ./backend/cmd/server
```

Abra [http://127.0.0.1:8080](http://127.0.0.1:8080). Esse processo serve a SPA em `web/dist` e a API em `/api/*`.

Caminhos (relativos ao diretório de onde o comando roda):

| Flag        | Default     | Função                          |
|-------------|-------------|---------------------------------|
| `-content`  | `content`   | Pacote editorial                |
| `-db`       | `data/caminho-de-fe.sqlite` | SQLite do progresso local |
| `-web`      | `web/dist`  | Build estático da SPA           |
| `-addr`     | `127.0.0.1:8080` | Endereço HTTP              |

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
  - `published`: quando há `responsavelEditorial`, `classificacaoTematica`, as duas datas e ao menos uma referência;
  - `draft`: em todos os outros casos.

  A API expõe o status no objeto `editorial`, mas a SPA não mostra o status nem esconde rascunhos. Ele fica reservado para a futura área de administração.
- Na SPA, as páginas da lição, da entrada da biblioteca, do evento e do quiz mostram a natureza, as datas, o responsável e as referências. As referências aparecem na ordem Catecismo, Bíblia, Concílio, Magistério e Outras. No glossário, cada termo mostra a natureza, e as referências ficam recolhidas.

O processo **não sobe** se:
- `natureza` estiver ausente ou tiver outro valor;
- uma referência tiver `tipo` desconhecido ou `citacao` vazia;
- uma `url` não for absoluta `http(s)`;
- uma data não for um dia real no formato `AAAA-MM-DD`;
- `dataUltimaRevisao` for anterior a `dataPublicacao`.

## Modo de desenvolvimento (Vite + proxy)

Terminal 1, na raiz:

```bash
go run ./backend/cmd/server
```

Terminal 2:

```bash
pnpm --dir web install
pnpm --dir web dev
```

O Vite sobe em [http://127.0.0.1:5173](http://127.0.0.1:5173) e encaminha `/api` para `http://127.0.0.1:8080`.

## Testes

Backend (Content Runtime, persistência e HTTP):

```bash
go test ./backend/...
```

SPA (Vitest + Testing Library em jsdom, com a API simulada):

```bash
pnpm --dir web test
```
