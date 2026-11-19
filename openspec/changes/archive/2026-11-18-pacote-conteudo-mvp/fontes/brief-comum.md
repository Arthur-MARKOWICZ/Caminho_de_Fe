# Brief comum: redação do pacote do MVP

Você redige uma **fatia** do pacote de conteúdo do Caminhos da Fé (app para aprender sobre o Catolicismo).
Raiz do repositório: `/home/arthurmarkowiczlopes/Documents/projeto_pessoal/Caminho_de_fe`.

## Antes de escrever

1. Leia e siga **inteiras** as skills:
   - `.claude/skills/pesquisa-fontes/SKILL.md` e `.claude/skills/pesquisa-fontes/fontes-aprovadas.md` (pesquisa: só a lista branca, registro por afirmação).
   - `.claude/skills/editorial/SKILL.md` (natureza, tom, quizzes, copyright).
2. Leia a seção do `ideia-do-projeto.md` indicada no seu pedido.
3. **Nada vem da memória do modelo.** Toda afirmação de fato, data ou doutrina precisa de uma página da lista branca aberta nesta sessão (WebFetch). Se não achar a fonte, a afirmação não entra.

## Regras gerais

- Escreva só os arquivos com os ids que você recebeu. Não edite `content/catalog.yaml`, `categorias.yaml`, arquivos de outras fatias, código ou git.
- Substitua os placeholders "em redação" que já existem para os seus ids.
- Português do Brasil, acessível para iniciante. Introduza termos técnicos com uma explicação curta.
- **Copyright:** parafraseie. Citação literal da Bíblia ou do Catecismo só curta (até ~1 frase), entre aspas, com a referência. Nunca copie parágrafos. Nunca copie texto de vaticannews.va.
- Quizzes medem **compreensão do que a lição ensina**, nunca fé ou vida espiritual. Nada de pegadinha. Toda pergunta precisa ter resposta na própria lição.
- Separe doutrina, história e interpretação. Se a lição mistura, use a natureza dominante e deixe explícito no texto o que é histórico e o que é ensino ("A Igreja ensina que…", "Historiadores situam…").
- Não ponha títulos de nível, mérito espiritual ou linguagem de recompensa religiosa.

## Campos editoriais (todos os itens)

Preencha:
- `natureza`: `doutrinaria` | `historica` | `interpretativa`.
- `classificacaoTematica`: uma de `introducao`, `historia`, `sacramentos`, `simbolos`, `glossario`.
- `referencias`: lista. Cada uma tem `tipo` (`catecismo` | `biblia` | `concilio` | `magisterio` | `outra`), `citacao` (ex.: `CIC §1213`, `Mt 28,19`, `Lumen Gentium 11`) e `url` absoluta da página aberta. Item `doutrinaria` precisa de ao menos uma referência `catecismo`, `biblia`, `concilio` ou `magisterio`.

**Não preencha** `responsavelEditorial`, `dataPublicacao` nem `dataUltimaRevisao`. O item fica `draft` até o autor aprovar.

## Formatos

Lição (`content/lessons/<id>.md`):

```markdown
---
id: batismo
title: Batismo
natureza: doutrinaria
classificacaoTematica: sacramentos
quiz: batismo
referencias:
  - tipo: catecismo
    citacao: CIC §1213
    url: https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html
---

# Batismo

Texto em Markdown, ~400–800 palavras, com subtítulos (##).
Objetivo de aprendizagem claro no primeiro parágrafo.
```

Quiz (`content/quizzes/<id>.yaml`, mesmo id da lição). Use 3 perguntas (com `pass: 2`) nas lições centrais e 2 (sem `pass`) nas demais:

```yaml
id: batismo
natureza: doutrinaria
classificacaoTematica: sacramentos
referencias:
  - tipo: catecismo
    citacao: CIC §1213
    url: https://www.vatican.va/archive/cathechism_po/index_new/p2s2cap1_1210-1419_po.html
pass: 2
questions:
  - id: porta-dos-sacramentos
    type: multiple_choice
    prompt: Segundo a lição, por que o Batismo é chamado de "porta" dos outros sacramentos?
    options:
      - id: a
        text: ...
      - id: b
        text: ...
      - id: c
        text: ...
    answer: a
    explanation: Explicação curta que cita a lição e a fonte (ex.: CIC §1213).
  - id: verdadeiro-falso-exemplo
    type: true_false
    prompt: Afirmação a julgar.
    answer: false
    explanation: ...
```

Entrada da biblioteca (`content/library/simbolos/<id>.md`):

```markdown
---
id: cruz
title: Cruz
categoria: simbolos
resumo: Uma frase de resumo.
natureza: doutrinaria
classificacaoTematica: simbolos
referencias: [...]
---
Texto ~200–500 palavras: o que é, significado, uso na tradição.
```

Termo do glossário (`content/glossary/<id>.md`):

```markdown
---
id: catecismo
termo: Catecismo
natureza: doutrinaria
classificacaoTematica: glossario
referencias: [...]
---
Definição curta (1–2 frases) e, em seguida, uma explicação de até ~80 palavras.
```

Evento da linha do tempo (`content/timeline/<id>.md`). `ano` é inteiro: negativo = a.C., não existe 0. Opcionais: `anoFim` e `aproximado: true`.

```markdown
---
id: concilio-de-niceia
title: Concílio de Niceia
ano: 325
resumo: Uma frase.
natureza: historica
classificacaoTematica: historia
referencias: [...]
---
Texto ~100–250 palavras.
```

## Registro de fontes (obrigatório)

Escreva `openspec/changes/pacote-conteudo-mvp/fontes/<fatia>.md` no formato da skill `pesquisa-fontes`, com uma tabela por item (id) e uma linha por afirmação:

| # | Afirmação | Fonte (URL exata + §) | Trecho de apoio (≤15 palavras) | Nível | Natureza | Verificação |

Faça a verificação da `pesquisa-fontes` (passo 4). Se você não puder lançar um subagente, reabra você mesmo cada URL e marque a coluna Verificação como `auto`. Uma revisão independente virá depois.

## Validação

Rode `go test -count=1 ./backend/...` na raiz. O pacote precisa carregar (os testes do pacote real estão em skip, mas qualquer erro de formato quebra a carga nos outros testes). Outras fatias são escritas ao mesmo tempo: se o erro apontar um arquivo que não é seu, espere um pouco e rode de novo; não mexa nele.

## Entrega (sua resposta final, curta)

- Arquivos criados ou alterados (só os caminhos).
- Contagem: itens e perguntas.
- Afirmações que ficaram de fora por falta de fonte (uma linha cada).
- Linhas ⚠️ ou pendentes do registro.
- Não cole o conteúdo nem o registro na resposta.
