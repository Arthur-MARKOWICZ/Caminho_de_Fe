# Proposal

## Why

O app Android só tem Início, entrar/criar conta e conta; as outras quatro abas e todo link de Início abrem "em breve". Hoje o app não permite estudar nada. Pela regra de `docs/paridade-web-android.md` e pela issue 76, o aprendiz deve ter no celular as mesmas telas e conteúdos da web. Esta change entrega as changes 2 e 3 da issue 76 juntas, por decisão do usuário.

## What Changes

- **Aprendizado:** telas de trilha, curso, módulo e lição (texto em Markdown, "Para aprofundar", lição anterior/próxima, marcar como concluída), quiz com correção e tentativa nova, aba **Revisar**, registro da última atividade e XP/nível.
- **Conteúdo de referência:** **Busca**, **Biblioteca** (lista com categorias e verbete), **Glossário**, **Linha do tempo** (lista e evento) e **Orações** (lista e oração), abertos pela aba Biblioteca e pelo Início.
- **Favoritos:** aba **Favoritos** por tipo e botão de favoritar em lição, verbete, termo e evento.
- **Reportar problema** em todo conteúdo que a web permite, e **Privacidade** abrindo `/privacidade` no navegador.
- **Início:** os blocos "Continuar", trilhas e faixa de revisão passam a abrir as telas reais em vez do "em breve".
- **Paridade:** checklist rota-web → tela-Android em `docs/paridade-web-android.md`, atualizado nesta change.
- Sem mudanças no backend nem no `openapi/openapi.yaml`; o app usa os endpoints que já existem.

Fora de escopo: admin (só web), tablet/paisagem, deep links, offline, publicação na Play Store.

## Capabilities

### New Capabilities
- `android-learning`: leitura e estudo no app: trilha → curso → módulo → lição, quiz com correção, Revisar, última atividade e XP.
- `android-reference-content`: Busca, Biblioteca, Glossário, Linha do tempo e Orações no app, incluindo "Para aprofundar" e o texto Markdown comum.
- `android-favorites-reports`: Favoritos, botão de favoritar, reportar problema e link de Privacidade no app.

### Modified Capabilities
- `android-app`: a barra de navegação deixa de ter destinos "em breve"; Início passa a levar às telas reais; entram regras de Markdown seguro e de links internos.

## Impact

- `android/app`: novas telas Compose, navegação, ViewModels e strings; `android/data`: métodos de repositório para lição, quiz, atividade, busca, biblioteca, glossário, linha do tempo, orações, favoritos e reportes (o cliente gerado já os tem); `android/domain`: modelos e a lógica de lição/quiz portada de `web/src/lib/catalog.ts`.
- Nova dependência de renderização de Markdown no `:app` (ver design.md).
- Testes JVM (JUnit, Robolectric, MockWebServer) e job `android` do CI, sem mudança de workflow.
- `docs/paridade-web-android.md` e `openspec/specs/android-app`.
