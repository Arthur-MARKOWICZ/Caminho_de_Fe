# Caminhos da Fé

MVP local: um aplicativo web que abre no navegador da sua máquina, **sem backend remoto**. A API e o Content Runtime estão em **Go**; a interface é uma SPA **Vite + React + TypeScript**.

O conteúdo editorial vive em `content/` (`catalog.yaml` e `lessons/*.md`) e só o processo Go o lê. O progresso do aprendiz (conclusões e última atividade) fica num SQLite local. A home lista as trilhas do catálogo e pode mostrar **Continuar**; o React consome `GET /api/v1/catalog`, `GET /api/v1/lessons/{id}` e `GET /api/v1/progress` e não acessa o filesystem editorial nem o arquivo SQLite.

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

## Testes do Content Runtime

```bash
go test ./backend/internal/contentruntime
```
