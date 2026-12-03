# Design

## Context

O pacote de conteúdo é pequeno e fica inteiro em memória (`Package`: lições, biblioteca, glossário, linha do tempo), imutável e trocado por `Reload`. `foldKey` já dobra caixa e acento. `seo.go` já tem `lessonPaths` com o caminho completo de cada lição. Ver proposal.md para a motivação.

## Goals / Non-Goals

**Goals:** busca correta e determinística sobre o pacote em memória, sem dependência nova e sem armazenamento extra.

**Non-Goals:** relevância por pontuação, dropdown ao vivo, operadores, busca em quizzes, tolerância a erro de digitação.

## Decisions

- **Índice dentro do `Package`.** `Build` monta uma lista de documentos `{kind, id, title, summary, body, path}` mais as versões dobradas (`foldKey`) de cada campo. Como o `Package` é imutável e o `Reload` troca o ponteiro, o índice nasce e morre com o pacote, sem invalidação. Alternativa: índice invertido ou FTS no PostgreSQL; descartado, pois o pacote é pequeno e a substring exige varredura de qualquer forma.
- **Casamento por `strings.Contains` no texto dobrado.** Decisão do usuário (substring, não prefixo de palavra). Custo linear no tamanho do pacote por requisição, aceitável nesse porte.
- **Campos por tipo.** Lição: título e corpo (sem resumo, então o rank vai de título para corpo). Biblioteca: título, resumo e corpo. Glossário: termo e definição. Linha do tempo: título, resumo e corpo.
- **Ordenação sem pontuação.** Chave `(melhor campo, tipo, foldKey(título), id)`. Determinística e explicável.
- **Trecho.** Acha-se o termo no campo dobrado e corta-se o texto original em torno dele. `foldKey` mapeia runa para runa, então os offsets em runas valem nos dois textos; offsets em bytes não valem (`á` tem 2 bytes e `a` tem 1). O Markdown vira texto simples com `plainText` (já existe em `seo.go`, hoje no pacote `httpapi`), então o trecho é montado no runtime com um helper pequeno ou o `plainText` é movido para onde os dois usem.
- **Caminho da lição.** Mover a lógica de `lessonPaths` para o runtime (ou expô-la) e usá-la no índice e no SEO, para não haver duas fontes.
- **Contrato primeiro.** `GET /api/v1/search?q=` no OpenAPI, tipos gerados, handler fino em `httpapi` chamando `Runtime.Search`. Erro `invalid_query` (400) para termo curto.
- **Página `/busca`.** Rota própria em `App.tsx`; o formulário do cabeçalho é um `<form role="search">` com `GET` para a página, e a página lê `q` da URL (fonte única da verdade, recarregar funciona). Reaproveita `ErrorState` e `Skeleton`.
- **SEO.** `Disallow: /busca` no `robots.txt`. Não há suporte a `noindex` por rota hoje; `robots.txt` basta e é o menor desvio. Limite conhecido: `Disallow` não impede a indexação por link externo; subir para meta `noindex` se virar problema.

## Risks / Trade-offs

- Substring gera ruído com termos curtos → mínimo de 2 caracteres e limite de 50 resultados com `total`.
- Varredura por requisição pode pesar se o pacote crescer muito → medir; trocar por índice invertido só se necessário.
- Rota pública sem limite próprio → o corte de 50 resultados e o tamanho do pacote limitam o custo; confirmar se o hardening global já cobre `GET`s.
- `foldKey` cobre só letras do português e comuns do latim; outras letras acentuadas não casam sem acento.
