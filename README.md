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
