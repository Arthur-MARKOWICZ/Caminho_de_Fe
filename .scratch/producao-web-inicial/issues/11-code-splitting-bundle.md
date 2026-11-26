# 11: Code-splitting do bundle

**What to build:** A primeira visita carrega só o necessário para a página aberta, melhorando o tempo de carregamento no celular.

**Blocked by:** None (can start immediately).

**Status:** ready-for-agent

Situação atual: `pnpm build` gera um único `index-*.js` de 520 kB (160 kB gzip) e o Vite avisa sobre chunks acima de 500 kB.

- [ ] Rotas carregadas com `lazy()` do React Router (quiz, biblioteca, glossário, linha do tempo, revisão, favoritos)
- [ ] `react-markdown` + `rehype-sanitize` num chunk separado, carregado só onde há markdown
- [ ] Fontes com `font-display: swap` e só os pesos usados
- [ ] Nenhum chunk acima de 250 kB; medir com Lighthouse mobile antes e depois
