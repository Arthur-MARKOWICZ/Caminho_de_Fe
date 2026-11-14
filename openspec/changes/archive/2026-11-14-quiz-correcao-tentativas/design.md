# Design

## Context

Estado atual:
- `contentruntime.Load(contentDir, dbPath)` lê `content/lessons/*.md` e `content/catalog.yaml`, abre o SQLite (`modernc.org/sqlite`), aplica goose e expõe `GetLesson`, `GetCatalog`, `CompleteLesson`, `RecordActivity` e `Progress`.
- O schema v1 tem `lesson_completion` e `last_activity`.
- Os handlers chi em `internal/httpapi` só adaptam o runtime. O contrato fica em `openapi/openapi.yaml`, com tipos gerados para Go e TS.
- A SPA usa React Router e TanStack Query. O `CatalogQuery` entrega catálogo e progresso às páginas, e a `LessonPage` tem o botão de concluir.

Motivação: `proposal.md`. Requisitos: os deltas `quiz`, `content-package`, `progress`, `content-runtime` e `local-web-app`.

Restrições:
- O Content Runtime continua sendo o seam único.
- Catálogo e lição continuam sendo documentos de conteúdo.
- Não há dependências novas.

## Goals / Non-Goals

**Goals:**
- Carregar e validar quizzes junto com o pacote, falhando cedo no carregamento.
- Corrigir no Go e gravar a tentativa, as respostas e a conclusão numa única transação.
- Derivar o estado de revisão das tentativas gravadas, sem coluna de estado mutável.

**Non-Goals:**
- Um cache de quizzes no SQLite. O quiz vive em memória, como as lições.
- Embaralhar perguntas ou opções.
- Normalizar o texto das perguntas no banco.
- Mostrar tentativas "em andamento".

## Decisions

### 1. Formato do quiz: YAML em `content/quizzes/`, referenciado pela lição

```yaml
# content/quizzes/primeira-licao.yaml
id: primeira-licao
pass: 2            # opcional; padrão = número de perguntas
questions:
  - id: onde-vive
    type: multiple_choice
    prompt: Onde fica o conteúdo das lições?
    options:
      - { id: arquivos, text: Em arquivos versionados no repositório }
      - { id: cms, text: Num CMS online }
    answer: arquivos
    explanation: …
  - id: precisa-internet
    type: true_false
    prompt: O MVP precisa de internet para funcionar.
    answer: false
    explanation: …
```

A lição ganha `quiz: primeira-licao` no frontmatter.

Como o carregamento funciona:
- O `Load` lê `content/quizzes/*.yaml`. O diretório é opcional: se não existir, o pacote não tem quizzes.
- Os quizzes são validados depois das lições, com as regras do delta `content-package`, e qualquer violação falha o `Load` com o erro `ErrInvalidQuiz`.
- O mapa interno guarda o `lessonID` dono de cada quiz.

Como o verdadeiro/falso é normalizado:
- No carregamento, a pergunta `true_false` vira duas opções fixas: `{id: "true", text: "Verdadeiro"}` e `{id: "false", text: "Falso"}`.
- O gabarito vira `"true"` ou `"false"`.
- A partir daí, a correção, a persistência e a UI tratam todas as perguntas como escolha entre opções. Só o `type` continua sendo exposto, para a UI saber como renderizar.

Alternativas consideradas:
- Quiz embutido no frontmatter da lição: mistura um YAML grande com Markdown e dificulta revisar no Git.
- Arquivo `.quiz.yaml` ao lado da lição: impede reaproveitar o glob de lições.
- Quiz como item do catálogo: rejeitado na exploração, porque o quiz é por lição.

### 2. Quiz sem dono falha o carregamento; dono único

Todo quiz precisa ser referenciado por exatamente uma lição. Assim, `GET /quizzes/{id}` sempre sabe qual lição concluir, e um erro de digitação no `quiz:` ou no `id` aparece no start, não em produção.

Alternativa considerada: ignorar quizzes órfãos, como acontece com lições órfãs. Isso esconderia erros de digitação, e um quiz sem lição não tem o que concluir.

### 3. Schema v2: tentativa + respostas, nota congelada

```sql
-- 00002_quiz_attempts.sql
CREATE TABLE quiz_attempt (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    quiz_id      TEXT NOT NULL,
    lesson_id    TEXT NOT NULL,
    correct      INTEGER NOT NULL,
    total        INTEGER NOT NULL,
    pass         INTEGER NOT NULL,
    passed       INTEGER NOT NULL CHECK (passed IN (0, 1)),
    submitted_at TEXT NOT NULL
);
CREATE INDEX quiz_attempt_quiz ON quiz_attempt (quiz_id, id);

CREATE TABLE quiz_attempt_answer (
    attempt_id       INTEGER NOT NULL REFERENCES quiz_attempt (id) ON DELETE CASCADE,
    question_id      TEXT NOT NULL,
    chosen_option_id TEXT NOT NULL,
    correct_option_id TEXT NOT NULL,
    is_correct       INTEGER NOT NULL CHECK (is_correct IN (0, 1)),
    PRIMARY KEY (attempt_id, question_id)
);
```

Como as colunas congelam a tentativa:
- `pass`, `passed` e `total` ficam gravados para que a nota não mude quando o YAML mudar.
- `correct_option_id` também é gravado, para o histórico mostrar a resposta certa da época mesmo que a pergunta seja removida.
- O texto das perguntas e das opções não é gravado. O histórico mostra o texto do pacote atual quando o id ainda existe, e "pergunta removida" quando não existe.
- O `lesson_id` é gravado para que as consultas de progresso não dependam do pacote atual.
- A ordem do histórico usa o `id` autoincremental, que é estável mesmo com dois envios no mesmo segundo.

Alternativas consideradas:
- Guardar só o placar: rejeitado na exploração.
- Snapshot do texto em JSON: mais fiel, mas duplica conteúdo editorial no banco do aprendiz. Fica para a fase online, se for preciso.

### 4. Seam: `GetQuiz`, `SubmitQuizAttempt`, `ListQuizAttempts`; `CompleteLesson` rejeita lição com quiz

- **`Lesson.QuizID`** (string vazia quando não há quiz): é conteúdo e entra no `GetLesson`.
- **`GetQuiz(id) (QuizView, error)`:** devolve as perguntas e opções sem `answer` nem `explanation`. Quiz desconhecido devolve `ErrQuizNotFound`.
- **`SubmitQuizAttempt(ctx, id, answers []Answer{QuestionID, OptionID}) (AttemptResult, error)`:**
  - As respostas chegam como lista, não como mapa, para que uma pergunta respondida duas vezes possa ser detectada e rejeitada. Um mapa esconderia a repetição.
  - Como os outros métodos novos, recebe `ctx` como primeiro argumento, e o handler passa `r.Context()`.
  1. Valida o envio. Se faltar pergunta, se uma pergunta vier repetida, ou se houver opção ou pergunta estranha, devolve `ErrInvalidAttempt`.
  2. Corrige contra o pacote em memória.
  3. Abre uma transação (`sql.Tx` + `queries.WithTx`). Insere `quiz_attempt` e as `quiz_attempt_answer` e, se aprovado, `InsertLessonCompletion` (o `INSERT OR IGNORE` que já existe). Faz o commit.
  4. Devolve o resultado por pergunta (escolhida, correta, acerto, explicação), o placar, `passed`, e `lessonCompleted` (o estado depois do envio).
  5. Nunca toca em `last_activity`.
- **`ListQuizAttempts(ctx, id)`:** devolve as tentativas da mais nova para a mais antiga, cada uma com as respostas, enriquecidas com o texto do pacote atual ou com `removed=true`.
- **`CompleteLesson(id)`:** se a lição tem `QuizID`, devolve `ErrQuizRequired` antes de qualquer escrita. Isso vale mesmo que a lição já esteja concluída, para a regra ser uma só.
- **`Progress()`:** ganha `Quizzes []QuizProgress{QuizID, LessonID, State, BestCorrect, BestTotal}`.
  - Uma query simples (`ListQuizAttemptScores`) lê `id, quiz_id, correct, total, passed` de todas as tentativas, da mais antiga para a mais nova.
  - O agregado é feito em Go, numa passada: alguma tentativa com `correct = total` define perfeito, e alguma com `passed` define aprovado.
  - A melhor nota é a tentativa com a maior razão `correct/total`, comparada por multiplicação cruzada para evitar ponto flutuante. Em empate, ganha a mais recente.
  - Só entram quizzes com pelo menos uma tentativa. Tentativas de quizzes que sumiram do pacote são descartadas em Go, com base nos ids carregados.
  - O `LessonID` vem do pacote atual, não da coluna `lesson_id`.

  Alternativa considerada: uma query agregada com `GROUP BY quiz_id` e `MAX(correct = total)`. Ela foi descartada porque escolher a melhor tentativa por razão, com desempate pela mais recente, exige subconsulta ou window function, com sintaxe que muda entre SQLite e PostgreSQL. Com o volume do MVP (dezenas de tentativas), ler as linhas e agregar em Go é trivial e mantém o SQL portável.

A lista "para revisar" não tem uma operação própria no runtime. É o subconjunto de `Progress().Quizzes` com estado `failed` ou `passed_with_errors`. Assim o requisito fica no seam, e a SPA só filtra por estado.

Alternativas consideradas:
- Corrigir na SPA: violaria "Grading MUST NOT depend on the client".
- Um endpoint `/review` separado: uma segunda leitura com os mesmos dados. Fica para quando houver mais tipos de revisão (issue 08).

### 5. HTTP

Mudanças no OpenAPI:

| Operação | Sucesso | Erros |
|---|---|---|
| `GET /api/v1/lessons/{id}` | `Lesson` + `quizId: string \| null` | — |
| `GET /api/v1/quizzes/{id}` | 200 `Quiz {id, lessonId, pass, questions[{id, type, prompt, options[{id, text}]}]}` | 404 `quiz_not_found` |
| `POST /api/v1/quizzes/{id}/attempts` body `{answers: [{questionId, optionId}]}` | 201 `AttemptResult {id, submittedAt, correct, total, pass, passed, lessonCompleted, results[{questionId, chosenOptionId, correctOptionId, isCorrect, explanation}]}` | 404 `quiz_not_found`, 400 `invalid_attempt` |
| `GET /api/v1/quizzes/{id}/attempts` | 200 `{attempts: [{id, submittedAt, correct, total, passed, answers[{questionId, prompt?, chosenOptionId, chosenText?, correctOptionId, correctText?, isCorrect, removed}]}]}` | 404 `quiz_not_found` |
| `POST /api/v1/lessons/{id}/complete` | 204 (lição sem quiz) | 404 `lesson_not_found`, **409 `quiz_required`** |
| `GET /api/v1/progress` | `+ quizzes: [{quizId, lessonId, state: failed\|passed_with_errors\|perfect, bestCorrect, bestTotal}]` | — |

Detalhes do contrato:
- Uma resposta repetida no array é um envio inválido e devolve 400.
- Depois do POST da tentativa, a SPA invalida as queries `['progress']` e `['quiz-attempts', id]`.

Alternativa considerada: rotas aninhadas na lição (`/lessons/{id}/quiz`). Rejeitada porque o quiz tem identidade própria no pacote e porque a fase online pode querer listar quizzes.

### 6. UI

Mudanças na tela da lição (`LessonPage`):
- Se `lesson.quizId` existir, mostra um link "Fazer quiz" para `…/licoes/:lessonId/quiz`, no lugar do botão de concluir.
- Mostra o estado: concluída, a revisar com a melhor nota, ou o resumo da melhor nota.

A `QuizPage` (rota filha da lição, mantendo o caminho do catálogo):
- Carrega `GET /quizzes/{id}`.
- Renderiza cada pergunta como um grupo de radio. Verdadeiro/falso usa as mesmas opções normalizadas.
- O botão de enviar fica desabilitado até todas as perguntas terem resposta.
- Depois do envio, mostra o resultado: placar, verde/vermelho por pergunta, a opção correta, a explicação, "Lição concluída" ou "Tentar de novo".
- "Tentar de novo" limpa as respostas e volta para o formulário.
- Abaixo fica o histórico, com tentativas expansíveis.
- Abrir o quiz não grava atividade, porque a página da lição já gravou.

Outras mudanças:
- **`CatalogList`:** ganha uma prop opcional `reviewIds`. Ela mostra a marca "Revisar" (ícone + `sr-only`) ao lado do check que já existe.
- **`/revisar`:**
  - É uma página que filtra `progress.quizzes` por estado e resolve o caminho de cada lição pelo primeiro lugar em que ela aparece no catálogo.
  - Cada item mostra o título, "Reprovado" ou "Aprovado com erros", a melhor nota e "Refazer quiz".
  - Uma lição que não aparece no catálogo é listada sem link.
  - Sem itens, a página mostra "Nada para revisar".
- **Header:** ganha um link "Para revisar".

Alternativas consideradas:
- Quiz inline na página da lição: deixa a página longa e mistura leitura com avaliação.
- Um modal: piora o teclado e a acessibilidade.

### 7. Conteúdo de exemplo

`primeira-licao` ganha um quiz curto, com 1 múltipla escolha e 1 verdadeiro/falso, sobre o próprio app e sem doutrina, com natureza interpretativa como a lição. Isso permite validar o fluxo de ponta a ponta. A consequência é que a `primeira-licao` deixa de ter "Concluir" manual. A `explorar-o-catalogo` fica sem quiz e cobre o caminho antigo. Os testes do runtime usam fixtures próprias em `t.TempDir()`. O pacote do repo é verificado só na integração.

## Risks / Trade-offs

- **[A conclusão manual de lição com quiz agora dá 409]**
  - Impacto: conclusões manuais antigas da `primeira-licao` continuam no banco, e o requisito diz que elas não são revistas.
  - Mitigação: a SPA esconde o botão, e o README documenta a mudança.
- **[Texto da revisão vem do pacote atual]**
  - Impacto: se você editar o enunciado sem trocar o id, o histórico mostra o texto novo junto com a resposta antiga.
  - Mitigação: aceito no MVP. A regra editorial é trocar o id quando o sentido da pergunta mudar, e isso está documentado na seção "Quizzes" do `README.md` da raiz.
- **[A tentativa grava a conclusão: duas escritas]**
  - Impacto: uma falha no meio deixaria a tentativa sem a conclusão.
  - Mitigação: uma única transação SQLite.
- **[O estado vem de ler todas as tentativas e agregar em Go]**
  - Impacto: o custo cresce com o número total de tentativas. O volume do MVP é trivial.
  - Mitigação: se crescer na fase online, trocar por uma query agregada no PostgreSQL. O índice `(quiz_id, id)` já atende o histórico por quiz.
- **[Validação estrita do pacote]**
  - Impacto: um quiz mal escrito impede o start.
  - Mitigação: a mensagem de erro inclui o arquivo, a pergunta e a regra violada. É o mesmo padrão do catálogo.

## Migration Plan

- Goose aplica a `00002` no start. As tabelas são novas, e as linhas que já existem não são migradas.
- O rollback é o Down da `00002` (drop das duas tabelas) mais a reversão do código. `lesson_completion` não é tocada no rollback, e conclusões feitas pela aprovação permanecem.
