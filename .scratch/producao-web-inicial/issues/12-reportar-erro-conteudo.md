# 12: Reportar erro no conteúdo

**What to build:** Em qualquer lição, verbete, evento ou pergunta, o leitor pode apontar um possível erro (doutrinário, histórico ou de digitação), e o autor recebe isso para revisão.

**Blocked by:** 03 — Endurecer o servidor HTTP; 16 — Migração do SQLite para PostgreSQL

**Status:** ready-for-agent

Importante para um conteúdo com política editorial explícita: a correção pública é a forma mais barata de revisão contínua.

- [ ] Botão discreto "Reportar um problema" nas páginas de conteúdo e no resultado do quiz
- [ ] Formulário curto: tipo do problema + texto livre (opcional: e-mail para retorno)
- [ ] `POST /api/v1/reports` grava `(kind, id, tipo, texto, learner_id opcional, created_at)` no PostgreSQL, com rate limit e limite de tamanho
- [ ] Forma simples de o autor ler os reportes (comando CLI ou export) sem criar admin online
- [ ] Política de privacidade atualizada se houver e-mail
