# 02: Telas de administração, gestão de conteúdo e CMS

**What to build:** Quem tem papel `admin` entra numa área administrativa da SPA, onde administra contas, lê os reportes de erro, acompanha os indicadores de uso e gerencia o conteúdo educacional (trilhas, cursos, módulos, lições, quizzes, glossário, biblioteca e linha do tempo) com fluxo de revisão e publicação, sem precisar editar arquivos e fazer deploy. Admins podem escrever pela tela ou por agentes de IA (Claude e outros) usando a API. Corresponde ao "Módulo administrativo" (seção 4.6) de `ideia-do-projeto.md`.

**Blocked by:** 01a — Papel de administrador (para todas as subissues); 07 — Revisão editorial para publicação (só para publicar conteúdo de verdade, não para construir o CMS)

**Status:** pai das subissues 02a–02h (decisões de arquitetura tomadas; o trabalho acontece nas subissues)

**Tipo:** pós-lançamento. A primeira versão pública sai com o conteúdo vindo de `content/` e publicação por deploy.

## Decisões (explore de 2026-11-26)

- **Quem escreve:** todo admin cria e edita conteúdo, pela tela ou por agentes de IA (Claude e outros). A autoria sai do repositório: tela e agentes usam a mesma porta de escrita, `/api/v1/admin/content/*`.
- **Onde mora o conteúdo:** no PostgreSQL, que passa a ser a fonte da verdade, com histórico de versões no próprio banco. Descartados: CMS fazendo commit no Git (a VPS precisaria de checkout e credenciais, e haveria conflito com o deploy) e o modelo híbrido (duas fontes de verdade).
- **Destino de `content/`:** vira a carga inicial (seed). Um comando `content export` gera `.md`/`.yaml` a partir do conteúdo publicado, para backup legível, diffs e commit periódico no Git. A direção é só banco → arquivo: não existe importação contínua.
- **Agentes de IA:** autenticam com tokens de API por admin, guardados com hash e revogáveis na tela. O token só cria e edita rascunhos e envia para revisão. **Publicar e despublicar exige um admin humano, pela tela (sessão).**
- **Papéis:** só `admin`. Não entra o papel `editor`; a separação "escreve × publica" fica entre token de agente e sessão humana.
- **Mídia:** adiada. O pacote atual não tem nenhuma imagem e o CMS cuida só de texto (Markdown + metadados). Upload de imagens vira uma issue própria quando houver necessidade concreta.
- **Consequências:** o backup do PostgreSQL (issue 05) passa a proteger também o conteúdo. `stack_tecnologica.md` deixa de listar "CMS online" como fora do acordo (feito na 02e).

## Subissues

```
  01a papel admin
        |
        v
  02a shell admin
        |
   +----+--------+-------------+------------------+
   v             v             v                  v
  02b contas    02c reportes  02d indicadores    02e conteúdo no PostgreSQL
  + auditoria   (precisa 12)  (precisa 15)              |
   |                                                    v
   +------------------------------------------->  02f API admin de conteúdo
                                                        |
                                                        v
                                                  02g tokens de agente
                                                        |
                                                        v
                                                  02h telas do CMS
```

- [ ] [02a — Shell da área administrativa](02a-shell-area-admin.md)
- [ ] [02b — Administração de contas e auditoria](02b-admin-contas-auditoria.md)
- [ ] [02c — Reportes de erro no admin](02c-admin-reportes.md)
- [ ] [02d — Indicadores de uso no admin](02d-admin-indicadores.md)
- [ ] [02e — Conteúdo no PostgreSQL](02e-conteudo-no-postgresql.md)
- [ ] [02f — API admin de conteúdo e fluxo de publicação](02f-api-admin-conteudo.md)
- [ ] [02g — Tokens de API para agentes de IA](02g-tokens-agentes-ia.md)
- [ ] [02h — Telas do CMS](02h-telas-cms.md)

## Testes que valem para o conjunto

- [ ] `requireAdmin` em todas as rotas `/api/v1/admin/*` (aprendiz comum recebe 403, sem sessão recebe 401)
- [ ] Conteúdo que não está publicado nunca aparece nas rotas públicas; publicar torna visível sem reiniciar o servidor
- [ ] Toda ação administrativa gera registro de auditoria (quem, o quê, quando, por qual canal)
