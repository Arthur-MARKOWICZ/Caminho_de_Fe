## Context

O banco é PostgreSQL com migrações goose (`00001` com o schema do aprendiz sem dono, `00002` com o conteúdo) e queries sqlc. O Content Runtime expõe `CompleteLesson(id)`, `RecordActivity(...)` e `Progress()` sem `ctx` nem aprendiz, e o roteador chi do `httpapi` registra todas as rotas sem autenticação. `cmd/server` só despacha `content`. Não há dados de aprendiz em produção. Ver `proposal.md` para a motivação.

## Goals / Non-Goals

**Goals:**
- Um `LearnerID` único e explícito do `context` até o SQL, sem estado global de aprendiz.
- Trocar o mecanismo de sessão (por exemplo para JWT) mexendo só no pacote `auth`.
- Revogar sessão e rebaixar admin com efeito imediato.

**Non-Goals:**
- Verificação de e-mail, recuperação de senha, JWT, CMS e telas de administração.
- Rate limit distribuído (um processo só).
- Fundir o progresso de visitante na conta criada depois.

## Decisions

**1. Sessão opaca atrás de `SessionManager`.** Token de 32 bytes aleatórios, guardado como SHA-256 em `session`. A interface tem `Issue`, `Authenticate`, `Revoke` e `RevokeAll`. Só o pacote `auth` lê cookie, header ou tabela. Handlers e runtime recebem um `LearnerID` do `context`. Alternativa: JWT, que foi descartado por não permitir revogação imediata e exigir refresh (desvio consciente de `stack_tecnologica.md`). O contrato OpenAPI não cita o nome do cookie.

**2. Migração `00003`, sem editar `00001`.** Como não há dados, a migração derruba e recria as tabelas do aprendiz com `learner_id UUID REFERENCES learner ON DELETE CASCADE`: `lesson_completion` PK `(learner_id, lesson_id)`, `favorite` PK `(learner_id, kind, item_id)`, `last_activity` PK `learner_id`, `xp_event` com índice único `(learner_id, source_id)` para lição e `quiz_attempt` com índice `(learner_id, quiz_id, id)`. `learner.role` entra aqui, com `CHECK (role IN ('learner','admin'))`. Alternativa: editar a `00001`, que quebraria qualquer banco local já migrado. O `Down` recria as tabelas antigas, o que é aceitável porque o conteúdo do aprendiz é descartável nesse ponto.

**3. `ctx` e `LearnerID` em todo método de progresso.** `func (r *Runtime) CompleteLesson(ctx, learner LearnerID, id)`. `SubmitQuizAttempt` recebe um `LearnerID` que pode ser vazio: corrige sempre e só grava quando há aprendiz, devolvendo `Saved`. Os testes do runtime passam a criar contas de teste em um helper.

**4. Senha com Argon2id.** `golang.org/x/crypto/argon2` com salt aleatório por senha e parâmetros fixos no código, codificados no hash para permitir subir o custo depois. Escolhido em vez de bcrypt, que trunca em 72 bytes e conflita com "sem limite artificial". Mínimo de 10 caracteres, sem regra de composição. O login compara um hash fixo quando o e-mail não existe, para não revelar a existência pela diferença de tempo.

**5. Cookie e `Origin`.** Cookie `HttpOnly; Secure; SameSite=Lax`. Em métodos que alteram estado, se houver `Origin`, ele precisa ser o da aplicação (host configurável). `Authorization: Bearer` não depende de cookie e, portanto, não é alvo de CSRF. Em desenvolvimento local o `Secure` pode ser desligado por flag explícita.

**6. Rate limit em memória.** Token bucket por IP e por e-mail normalizado no login e no cadastro, e por IP no envio de quiz, atrás de uma interface `Limiter` para trocar a implementação. O IP vem de `RemoteAddr`, e `X-Forwarded-For` só é confiado quando o peer está numa lista configurada de proxies (loopback por padrão), por causa do Caddy. A tabela de buckets expira entradas ociosas.

**7. Papel lido do banco a cada requisição.** `requireAdmin` consulta `learner.role` pelo `LearnerID` do `context`. O papel não vai na sessão. O custo é uma consulta por rota admin, aceitável pelo volume. Para o último admin, `demote` roda em transação e trava as linhas de admin com `SELECT ... FOR UPDATE` antes de contar, o que fecha a corrida de dois `demote` simultâneos.

**8. CLI.** `server import-sqlite --file --email` e `server admin promote|demote --email`, no mesmo despachante do `content`. A senha da importação é lida com `golang.org/x/term` sem eco. A importação roda em uma transação, é idempotente em conclusões e favoritos, e recalcula o XP pelas regras atuais em vez de copiar eventos. O SQLite antigo é lido por um driver somente leitura usado só nesse comando.

**9. SPA.** Um provedor de sessão chama `GET /auth/me`. `web/src/lib/api.ts` trata todo 401 `auth_required` em um ponto só, limpando o estado. Componentes de convite substituem concluir, favoritar e progresso quando não há conta. O quiz sem conta usa `saved: false` para mostrar a mensagem.

## Risks / Trade-offs

- [Refatoração grande do runtime quebra muitos testes de uma vez] → Fazer primeiro a migração e o `LearnerID` com um helper de teste, e só depois as rotas e a SPA, mantendo a suíte verde a cada grupo de tarefas.
- [Rate limit em memória zera ao reiniciar e não vale para várias instâncias] → Aceito para uma VPS com um processo; a interface `Limiter` permite trocar.
- [IP errado atrás do proxy bloqueia todos os usuários juntos] → Confiar em `X-Forwarded-For` só de proxy listado, com teste cobrindo os dois casos.
- [Apagar e recriar tabelas na `00003` perde dados de um banco local] → Aceito, porque a issue 16 só criou o schema; o progresso do autor entra pelo `import-sqlite`.
- [Duas dependências novas (`x/crypto`, `x/term`) e um driver SQLite só para a importação] → Pequenas e isoladas; o driver fica restrito ao comando.

## Migration Plan

1. Aplicar `00003` (goose) num banco novo ou local sem dados importantes.
2. Subir o servidor e rodar `import-sqlite --file caminhos.db --email <autor>`, que cria a conta admin.
3. Rollback: `goose down` recria o schema sem dono; o SQLite antigo permanece intacto, então a importação pode ser refeita.

## Open Questions

- Valores iniciais dos limites do rate limit (janela e tentativas), que podem ser ajustados sem mudar as specs.
