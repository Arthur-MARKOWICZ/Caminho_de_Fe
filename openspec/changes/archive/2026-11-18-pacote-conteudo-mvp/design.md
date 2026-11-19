# Design

## Context

- `content/` hoje tem só o esboço: as trilhas `esboco` e `navegacao`, 2 lições, 1 quiz, 3 eventos, 3 termos e 2 entradas de biblioteca, todos `draft`.
- `backend/internal/contentruntime/runtime_test.go` (11 usos de `repoContentDir`) e `backend/internal/httpapi/handler_test.go` (3 usos) carregam o `content/` real e fixam ids do esboço. Os outros testes já montam fixtures próprios em `t.TempDir()`.
- O runtime já valida tudo o que o pacote real precisa:
  - `natureza`, `referencias` e campos de revisão, com o status derivado (`editorial-metadata`).
  - Os quizzes `multiple_choice` e `true_false`, em que cada quiz pertence a exatamente uma lição.
  - As categorias da biblioteca em `categorias.yaml`.
  - Na timeline, `ano` negativo (a.C.), `anoFim` e `aproximado`. O ano 0 é recusado.
- O fluxo editorial é definido pelas skills `editorial` (redação, natureza, metadados, tom) e `pesquisa-fontes` (lista branca, registro por afirmação, verificação por subagente).
- O autor decidiu que a issue só fecha com tudo `published` depois da revisão dele. Ele pediu subagentes por tipo de conteúdo, um revisor, um avaliador do revisor e um relatório só com os problemas.

Motivação e escopo: `proposal.md`. Requisitos: os deltas `content-package`, `editorial-metadata` e `content-runtime`.

## Goals / Non-Goals

**Goals:**
- Os testes deixam de depender do conteúdo editorial.
- Toda afirmação do pacote tem uma fonte aprovada, aberta e registrada.
- O autor decide só sobre o que foi apontado, com o contexto na mesma linha do relatório.
- A janela de contexto do agente principal fica pequena: cada fatia e cada revisão roda num subagente, e o principal só lê os relatórios.

**Non-Goals:**
- Automatizar a checagem de fontes em teste. Os testes checam só estrutura, cobertura e status. A correção do conteúdo é trabalho do fluxo editorial.
- Mudar o loader para aceitar novos campos, como relações entre itens ou imagens.

## Decisions

### 1. Fixture de teste em `testdata/`, antes de qualquer conteúdo

O esboço atual é copiado sem mudanças para `backend/internal/contentruntime/testdata/fixture/`. `repoContentDir` (contentruntime) e o helper equivalente em `httpapi` passam a apontar para lá. Os testes continuam iguais e devem passar sem alteração além do caminho.

Alternativa descartada: reescrever os testes contra o pacote real. Eles quebrariam a cada revisão editorial e misturariam o comportamento do runtime com o conteúdo.

### 2. Checagens do pacote real em teste Go

Um `package_mvp_test.go` em `contentruntime` carrega o `content/` real. Uma função de teste `checkMVPPackage(rt)` devolve a lista de problemas, e cada problema nomeia o item. Ela confere:
- As três trilhas: `introducao`, `historia` e `sacramentos`.
- Entre 30 e 50 lições únicas e pelo menos 90 perguntas.
- Toda lição com quiz de pelo menos 2 perguntas.
- Os sete sacramentos presentes na trilha `sacramentos`, por ids fixos de lição.
- A categoria `simbolos` com pelo menos 6 entradas.
- Pelo menos 15 eventos na timeline.
- Todo item `published`.
- Todo item `doutrinaria` com referência primária (`catecismo`, `biblia`, `concilio` ou `magisterio`).

Os cenários "detectam" (trilha ausente, rascunho, doutrina com fonte só secundária) rodam numa cópia do pacote em `t.TempDir()` com uma mutação.

Alternativa descartada: um comando `cmd/checkcontent`. Seria código de produção para algo que só o `go test` precisa.

### 3. Esqueleto do catálogo e ids fixados antes da redação

O agente principal escreve primeiro `content/catalog.yaml`, `content/library/categorias.yaml` e uma tabela de ids por fatia. Os subagentes só criam arquivos com os ids que receberam, o que evita colisões e catálogo quebrado. O id do quiz é igual ao id da lição.

Esqueleto inicial (os subagentes podem fundir ou dividir lições dentro da faixa de volume, mas a mudança volta para o agente principal antes de entrar no catálogo):

```
introducao (Introdução ao Catolicismo)
  fundamentos: o-que-e-o-catolicismo, quem-e-jesus-cristo, o-que-e-a-igreja,
               fundamentos-da-fe-crista, a-santissima-trindade
  revelacao:   a-biblia, escritura-e-tradicao, o-magisterio
  estrutura:   estrutura-da-igreja, igreja-particular-e-paroquia
historia (História da Igreja)
  origens:     jesus-e-os-apostolos, primeiras-comunidades, perseguicoes,
               constantino-e-a-liberdade-religiosa, primeiros-concilios
  medieval:    a-igreja-medieval, cruzadas, universidades
  moderna:     reforma-protestante, concilio-de-trento, expansao-missionaria
  contemporanea: concilio-vaticano-ii, a-igreja-hoje
sacramentos (Os sete sacramentos)
  visao-geral: o-que-sao-sacramentos, classificacao-dos-sacramentos
  iniciacao:   batismo, confirmacao, eucaristia, eucaristia-na-missa
  cura:        penitencia-e-reconciliacao, uncao-dos-enfermos
  servico:     ordem, matrimonio
```

São 10 + 13 + 10 = 33 lições, com espaço para crescer até ~40 se uma fatia pedir (por exemplo, uma lição de dúvidas frequentes por grupo de sacramentos).

Os símbolos ficam em `library/simbolos/`, escolhidos entre os da seção 5.3: cruz, crucifixo, ichthys, cordeiro-de-deus, pomba, sagrado-coracao, alfa-e-omega, rosario e cores-liturgicas.

`classificacaoTematica` usa um vocabulário fixo: `introducao`, `historia`, `sacramentos`, `simbolos` e `glossario`.

### 4. Redação por subagentes, uma fatia cada

| Fatia | Saída | Depende de |
|---|---|---|
| A Introdução | lições e quizzes | esqueleto |
| B História | lições e quizzes | esqueleto |
| C Sacramentos | lições e quizzes | esqueleto |
| D Linha do tempo | `timeline/*.md` | esqueleto (coerente com B, mas sem ler B) |
| E Símbolos | `library/simbolos/*.md` | esqueleto |
| F Glossário | `glossary/*.md` | A, B, C prontas (colhe os termos usados) |

Divido por trilha, e não por tipo, porque cada quiz pertence a uma lição e cada pergunta precisa medir o que a lição ensina. Quem escreve a lição escreve o quiz dela. A–E rodam em paralelo, e F roda depois.

Cada subagente recebe um brief com:
- os ids;
- a seção correspondente do `ideia-do-projeto.md`;
- as skills `pesquisa-fontes` e `editorial`, que ele deve ler e seguir;
- os formatos de frontmatter, com exemplo;
- a regra de copyright: paráfrase, citação curta com link para vatican.va e nunca blocos longos da Bíblia ou do CIC.

Cada subagente entrega:
- Os arquivos com `natureza`, `referencias` e `classificacaoTematica` preenchidos. As datas ficam vazias (e `responsavelEditorial` também), então o item fica `draft`.
- O registro de fontes `openspec/changes/pacote-conteudo-mvp/fontes/<fatia>.md`, no formato da `pesquisa-fontes`, já passado pela verificação dele.
- Um resumo curto: arquivos criados e linhas `NÃO VERIFICADO` ou ⚠️ pendentes.

O agente principal lê só esse resumo e roda `go test` para validar a carga.

Volume dos quizzes: 3 perguntas por lição nas lições centrais e 2 nas demais, para somar ~100. O limite de aprovação fica no padrão (todas as perguntas), salvo em quizzes de 3 perguntas, que usam `pass: 2`.

### 5. Revisão em duas camadas

**Revisor** (subagente novo). Recebe os arquivos de `content/` e os registros `fontes/*.md`. Para cada item, confere:
- se cada afirmação está sustentada pela URL registrada (abre com WebFetch, só na lista branca);
- se a natureza está correta (`interpretativa` nunca apresentada como doutrina);
- se o quiz mede o que a lição ensina, sem pegadinha;
- o tom para iniciante;
- o copyright;
- se não há valor espiritual ligado a XP.

Escreve `revisao/revisor.md` com apontamentos numerados (`R-001`…), cada um com `arquivo:linha`, trecho, fonte, gravidade 🔴/🟡 e sugestão. Também lista os itens que passaram sem apontamento.

**Avaliador** (subagente novo, sem ver o raciocínio do revisor, só a saída dele). Faz três coisas:
- Reconfere cada `R-xxx` e o marca como confirmado, falso positivo ou gravidade errada.
- Revisa por conta própria uma amostra de ~20% dos itens que o revisor deu como limpos, com prioridade para os `doutrinaria` e para os eventos com datas, e registra o que o revisor deixou passar (`A-001`…).
- Dá um parecer de calibragem: o revisor é confiável neste lote?

Escreve `revisao/avaliador.md`.

Alternativa descartada: um só revisor. O autor pediu explicitamente a segunda camada. Além disso, um revisor só, do mesmo modelo que redigiu, tende a confirmar o próprio viés.

**Divisão em grupos (decidida na implementação):** com 125 itens e ~1.500 linhas de registro, um único revisor estouraria o contexto. Revisor e avaliador rodam então em três grupos paralelos, cada um com seu par: G1 Introdução + Glossário, G2 História + Linha do tempo (para cruzar datas) e G3 Sacramentos + Símbolos. Cada grupo escreve `revisao/revisor-gN.md` e `revisao/avaliador-gN.md`. O roteiro comum fica em `revisao/roteiro-revisao.md`.

### 6. Relatório de decisão para o autor

O agente principal junta tudo em `revisao/relatorio.md`, agrupado por fatia. Entram:
- os apontamentos confirmados;
- os achados novos do avaliador;
- os casos em que revisor e avaliador discordam, com as duas posições.

Cada linha traz `arquivo:linha`, o trecho atual, o que a fonte diz (com link), o problema, a correção sugerida e uma coluna **Decisão** vazia.

Ao final vai uma **amostra de calibragem**: 1 em cada 10 itens sem apontamento, sorteados, para o autor confirmar que o filtro está bom. A amostra é uma suposição do agente, e o autor pode dispensá-la.

O autor responde por linha: aceitar sugestão, manter, ou dizer outra coisa. O agente aplica as decisões. Os itens alterados passam por uma nova rodada curta do revisor, só no que mudou, com no máximo 2 rodadas. Se ainda sobrar problema, volta para o autor.

### 7. Publicação

Depois do "aprovado" do autor para uma fatia, o agente preenche `dataPublicacao` e `dataUltimaRevisao` com a data da aprovação. Por decisão do autor (D-06), `responsavelEditorial` fica vazio, e a regra do status derivado muda para não exigir esse campo: `published` passa a depender só de classificação, das duas datas e de ao menos uma referência. A mudança fica em `parseEditorial`, na descrição do OpenAPI (tipos regerados) e no delta de `editorial-metadata`. O teste de publicação (Decisão 2) passa a valer para o `content/` inteiro só no fim, quando todas as fatias estiverem aprovadas.

### 8. Remoção do esboço

O esboço sai de `content/` na mesma etapa em que o esqueleto real entra. Ele continua existindo só no fixture de teste.

## Risks / Trade-offs

- **[Conteúdo inventado ou mal atribuído]** → Usar só a lista branca da `pesquisa-fontes`, com registro por afirmação, verificação pelo subagente da própria fatia, revisor, avaliador e decisão do autor. Afirmação sem fonte não entra.
- **[O autor assina o que não leu]** → Ele aprova por exceção, de forma consciente. A amostra de calibragem e o parecer do avaliador indicam quando o filtro falha. Nesse caso o lote volta inteiro para revisão manual.
- **[História tem pouca fonte aprovada]** → O Nível 3 é estreito (só Perspectiva Teológica), e vatican.va cobre concílios e papas. Afirmação sem fonte sai do texto. A faixa de 30–50 lições permite enxugar a trilha.
- **[Subagentes divergem em estilo ou nos termos]** → O brief é comum, com exemplos, e o glossário (F) roda por último, padronizando os termos.
- **[Bíblia e Catecismo têm direitos de tradução]** → Paráfrase e citação curta com link. O revisor marca 🔴 qualquer bloco longo.
- **[Datas da timeline divergem da trilha de História]** → O revisor cruza os anos entre `timeline/` e as lições de História.
- **[Ids do esboço no banco local do autor]** → Favoritos aparecem como indisponíveis, e conclusões antigas deixam de contar nas frações, como as specs já preveem. O XP já ganho continua no ledger. Se quiser começar do zero, o autor pode apagar o `.db` local.
- **[Contexto do agente principal]** → Ele só lê resumos e relatórios, nunca os registros inteiros.

## Migration Plan

1. Mover o fixture e manter os testes verdes.
2. Esqueleto real mais remoção do esboço. Os testes de escopo e publicação ficam com `t.Skip` até o fim.
3. Redação (A–E em paralelo, F depois), revisão em duas camadas, relatório, decisões, correções e publicação.
4. Remover o `t.Skip`, verificar o loop manualmente no app e arquivar a change.

Rollback: reverter os commits de `content/`. O fixture de teste não depende do conteúdo.

