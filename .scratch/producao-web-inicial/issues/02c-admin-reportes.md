# 02c: Reportes de erro no admin

**What to build:** O admin lê os reportes de erro de conteúdo enviados pelos aprendizes, abre o item reportado e marca o reporte como resolvido ou descartado, sem precisar de comando de CLI ou export.

**Parent:** 02 — Telas de administração, gestão de conteúdo e CMS

**Blocked by:** 02a — Shell da área administrativa; 12 — Reportar erro de conteúdo

**Status:** ready-for-agent (depois da 02a e da 12)

- [ ] Listar reportes com filtro por estado (aberto, resolvido, descartado) e por tipo de conteúdo
- [ ] Link do reporte para o item (página pública agora; editor do CMS quando a 02h existir)
- [ ] Mudar o estado com uma nota opcional; a ação vai para a auditoria (02b)
- [ ] Substituir o caminho "comando CLI ou export" descrito na issue 12
- [ ] Testes: só admin lê reportes; mudar o estado gera auditoria
