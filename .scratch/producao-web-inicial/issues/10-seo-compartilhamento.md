# 10: SEO e compartilhamento

**What to build:** Lições, verbetes e eventos podem ser encontrados por buscadores e geram uma prévia boa quando compartilhados em WhatsApp/redes.

**Blocked by:** 04 — Deploy na VPS com Caddy, HTTPS e domínio

**Status:** ready-for-agent

A SPA renderiza tudo no cliente, então buscadores e prévias de link veem só `<div id="root">`.

- [ ] `meta description`, Open Graph e Twitter Card padrão no `index.html`
- [ ] O Go injeta `<title>`, `description` e `og:*` por rota de conteúdo (lição, biblioteca, glossário, evento) ao servir o `index.html` — sem SSR completo
- [ ] `robots.txt` e `sitemap.xml` gerados a partir do catálogo
- [ ] URLs canônicas
- [ ] Imagem OG padrão com a identidade do DESIGN.md
- [ ] Avaliar pré-renderização do corpo das lições para indexação (decisão registrada)
