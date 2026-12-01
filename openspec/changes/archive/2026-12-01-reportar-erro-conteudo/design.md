# Design

## Context

- O servidor já usa PostgreSQL (migrações goose em `internal/db/migrations`, queries sqlc) e o contrato OpenAPI gera `types.gen.go` e os tipos do web.
- Todas as rotas de `/api/v1` passam por `CheckOrigin`, `Identify` (que preenche o aprendiz quando há sessão) e `limitMutations` (120/min por IP). O quiz já tem um limiter próprio via `limitByIP` e `Limits.QuizIP`.
- O Content Runtime expõe `GetLesson`, `GetLibraryEntry`, `GetTimelineEvent`, `GetQuiz` e `ListGlossary`; `ErrNotFound` indica alvo inexistente.
- A CLI do servidor segue o padrão de `accounts.go` (flags de banco via `dbFlags`, `db.Open`).
- O repositório não tem página de política de privacidade; o README guarda o texto de retenção da auditoria como "gancho".

## Goals / Non-Goals

**Goals:**
- Captura simples e anônima, barata de operar, sem criar admin online.
- Reaproveitar limiter, decode, validação do runtime e CLI existentes.

**Non-Goals:**
- Tela de reportes, notificações, status de resolução, resposta ao leitor (issue #15).
- Deduplicar reportes iguais ou moderar texto.

## Decisions

1. **Alvo = `(kind, item_id)`, com `kind` em `lesson|library|glossary|timeline|quiz`.** A pergunta do quiz não é alvo próprio: o leitor cita a pergunta no texto. Alternativa (id da pergunta) aumentaria a validação sem ganho real.
2. **Validar o alvo no runtime antes de gravar.** Um método do runtime resolve `(kind, id)` com os getters existentes; o glossário procura em `ListGlossary`. Custa uma busca em memória por reporte e evita lixo na tabela.
3. **Tabela `content_report`** (`id` identity, `kind`, `item_id`, `problem` com CHECK, `body`, `contact_email` nulo, `learner_id UUID` nulo com `REFERENCES learner(id) ON DELETE SET NULL`, `created_at`). `SET NULL` em vez de `CASCADE`: o reporte editorial continua útil e a conta apagada deixa de estar ligada a ele. Sem coluna de status (fora de escopo).
4. **Limiter próprio `Limits.ReportIP`** (padrão 5 por hora por IP) aplicado com `limitByIP`, além do `limitMutations` geral. O limite de corpo usa `decodeJSON` com 8 KiB, bem abaixo dos 64 KiB.
5. **Texto máximo 2000 caracteres e e-mail máximo 254**, validados no handler (contagem em runas) e com CHECK no banco como segunda linha.
6. **E-mail só em coluna dedicada**, nunca em log: o `accessLog` registra método e caminho, não corpo; um teste confirma que a resposta não o devolve.
7. **CLI `server reports list|export`.** `list` imprime tabela legível; `export` emite JSON Lines no stdout (`--since` opcional fica fora, YAGNI). Lê o banco direto, como `admin promote`.
8. **Web:** um componente `ReportProblem` (botão + diálogo com `<dialog>`) recebe `kind` e `id` e é colocado nas páginas existentes; usa o cliente de API tipado e o padrão de erro compartilhado da issue #27.
9. **Privacidade:** como não existe página de política, esta change adiciona o aviso no formulário e uma seção no README (finalidade, retenção proposta de 12 meses, remoção manual por SQL), a ser repetida na política pública quando ela existir.

## Risks / Trade-offs

- [Spam anônimo] → limiter por IP, teto de tamanho, validação do alvo; sem CAPTCHA por ora.
- [Limiter em memória zera ao reiniciar e não cobre várias instâncias] → aceitável com uma instância só, igual aos demais limiters.
- [E-mail de terceiros digitado por engano] → opcional, só visível ao autor, retenção definida no README.
- [Sem status, o autor não sabe o que já tratou] → aceitável agora; a issue #15 trará isso.

## Migration Plan

Migração aditiva `00006` aplicada na subida do servidor. Rollback: `goose down` remove a tabela; o web antigo simplesmente não tem o botão.
