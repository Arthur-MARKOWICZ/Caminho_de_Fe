# 02a: Shell da área administrativa

**What to build:** Um admin logado vê um link "Administração" e entra em `/admin`, uma área com layout e navegação próprios. As seções (contas, reportes, indicadores, conteúdo) aparecem conforme as subissues forem entregues. Quem não é admin nunca vê o link e, se abrir `/admin` direto, recebe uma página de acesso negado.

**Parent:** 02 — Telas de administração, gestão de conteúdo e CMS

**Blocked by:** 01a — Papel de administrador (`role` em `GET /auth/me` e `requireAdmin`)

**Status:** concluída (change OpenSpec `admin-e-cms`)

- [x] Rotas `/admin/*` na SPA, carregadas sob demanda (code splitting, ver issue 11), para o código do admin não pesar no bundle do aprendiz
- [x] Guarda de rota a partir do `role` de `GET /auth/me`: sem sessão leva ao login; aprendiz vê "acesso negado"
- [x] Layout seguindo `DESIGN.md` (Grade Suíça), com navegação lateral e página inicial do admin
- [x] Prefixo `/api/v1/admin/*` montado no router com `requireAdmin` aplicado ao grupo inteiro, para nenhuma rota nova esquecer a proteção
- [x] Testes: o grupo `/api/v1/admin/*` responde 401 sem sessão e 403 para aprendiz; a SPA não mostra o link nem a área para aprendiz
