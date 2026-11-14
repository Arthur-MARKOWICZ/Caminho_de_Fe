# Tasks

## 1. Pacote de conteúdo: quizzes

- [x] 1.1 Em `contentruntime`, ler a chave `quiz:` do frontmatter (`Lesson.QuizID`) e carregar `content/quizzes/*.yaml` (diretório opcional). Normalizar `true_false` para as opções `true`/`false`, aplicar `pass` com padrão no total, e aplicar todas as validações do delta `content-package` com `ErrInvalidQuiz`. Verificar com `go test ./backend/internal/contentruntime` (fixtures em `t.TempDir()`):
  - lição com quiz e lição sem quiz;
  - quiz ausente, quiz órfão, quiz com dois donos, `pass` fora de `1..total`, gabarito fora das opções, ids repetidos e múltipla escolha com uma opção, todos falhando no `Load`;
  - pacote sem `quizzes/` carregando normalmente;
  - todos os testes existentes passando.
- [x] 1.2 Criar `content/quizzes/primeira-licao.yaml` (1 múltipla escolha + 1 verdadeiro/falso, sobre o próprio app, sem doutrina) e acrescentar `quiz: primeira-licao` ao frontmatter de `content/lessons/primeira-licao.md`. Verificar que o `Load` do pacote do repo passa (`go test` com a fixture do repo) e que o conteúdo segue a skill `editorial`.

## 2. Persistência de tentativas

- [x] 2.1 Adicionar a migração goose `00002_quiz_attempts.sql` (`quiz_attempt`, `quiz_attempt_answer`, índice `(quiz_id, id)`, Down com os drops) e as queries sqlc: inserir tentativa, inserir resposta, listar tentativas e respostas por quiz, e agregados por quiz para o progresso. Verificar que `sqlc generate` gera o código sem diff inesperado e que `go test ./backend/internal/contentruntime` aplica a migração num banco novo e num banco v1 que já existe.

## 3. Content Runtime: correção e progresso

- [x] 3.1 Implementar `GetQuiz` (sem `answer`/`explanation`, `ErrQuizNotFound`). Verificar com `go test` que a visão da fixture não contém gabarito nem explicação e que o verdadeiro/falso expõe exatamente as opções `true`/`false`.
- [x] 3.2 Implementar `SubmitQuizAttempt`: validar o envio (`ErrInvalidAttempt`), corrigir, e gravar tentativa + respostas + conclusão (se aprovado) numa única transação, sem tocar em `last_activity`. Verificar com `go test`:
  - o envio com resposta faltando, repetida ou com opção estranha é rejeitado e não grava nada;
  - um envio 1/2 devolve a opção correta e a explicação de cada pergunta;
  - com `pass` padrão, 1/2 reprova e não conclui;
  - com `pass: 1`, 1/2 aprova e conclui a lição;
  - a reprovação depois da aprovação mantém a conclusão;
  - `last_activity` fica inalterada.
- [x] 3.3 Implementar `ListQuizAttempts`, com a mais nova primeiro e as respostas enriquecidas pelo pacote atual ou marcadas `removed`. Verificar com `go test` o cenário da issue (fixture → correção → `Close` → `Load` no mesmo SQLite): o histórico tem a tentativa com as respostas, a lição está concluída, e uma pergunta removida do YAML antes do reload aparece como `removed` mantendo a nota original.
- [x] 3.4 Fazer `CompleteLesson` devolver `ErrQuizRequired` para lição com quiz, sem gravar nada, mesmo que ela já esteja concluída. Ajustar o teste de idempotência para usar uma lição sem quiz. Verificar com `go test`.
- [x] 3.5 Acrescentar `Quizzes` em `Progress()` (estado `failed`/`passed_with_errors`/`perfect`, a melhor nota, só quizzes com tentativas e presentes no pacote). Verificar com `go test` estes casos:
  - tentativas 1, 3 e 2 com `pass: 2` dão `perfect`;
  - uma tentativa 2/3 dá `passed_with_errors`;
  - uma tentativa reprovada dá `failed` com a melhor nota;
  - store vazio dá lista vazia;
  - depois de um envio perfeito, o quiz sai do subconjunto de revisão.

## 4. Contrato HTTP

- [x] 4.1 Atualizar `openapi/openapi.yaml` com:
  - `Lesson.quizId` nullable;
  - `GET /api/v1/quizzes/{id}`;
  - `POST /api/v1/quizzes/{id}/attempts` (201, 400 `invalid_attempt`, 404 `quiz_not_found`);
  - `GET /api/v1/quizzes/{id}/attempts`;
  - `Progress.quizzes`;
  - 409 `quiz_required` no complete.

  Regenerar `types.gen.go` e `web/src/api/schema.d.ts`. Verificar que os dois artefatos incluem os schemas novos e que `Catalog` não mudou.
- [x] 4.2 Adaptar os handlers chi e verificar com `go test ./backend/internal/httpapi`:
  - o GET do quiz não tem gabarito, e um quiz desconhecido dá 404;
  - o POST válido dá 201 com os resultados, e o inválido dá 400 sem gravar;
  - o GET de tentativas lista a mais nova primeira;
  - o complete de lição com quiz dá 409 `quiz_required`, e o de lição sem quiz continua 204;
  - o `/progress` inclui `quizzes`.
- [x] 4.3 Atualizar o `README.md` da raiz com:
  - o formato de `content/quizzes/*.yaml`, as regras de validação e o `pass` padrão;
  - a regra editorial de trocar o id quando o sentido de uma pergunta mudar;
  - a mudança de que lição com quiz só é concluída pelo quiz.

  Verificar que o exemplo do README carrega se for copiado para uma fixture.

## 5. SPA

- [x] 5.1 Acrescentar no `lib/api.ts` as funções `fetchQuiz`, `submitQuizAttempt` e `fetchQuizAttempts`, e o tratamento do 409. Na `LessonPage`, trocar o botão de concluir por "Fazer quiz" quando houver `quizId` e mostrar a melhor nota e o estado. Verificar com `pnpm --dir web build` e conferindo no navegador que `explorar-o-catalogo` ainda mostra "Marcar como concluída" e `primeira-licao` mostra "Fazer quiz".
- [x] 5.2 Criar a rota `…/licoes/:lessonId/quiz` e a `QuizPage`:
  - radios acessíveis por teclado;
  - envio desabilitado até tudo ser respondido;
  - resultado com placar, acerto por pergunta, opção correta, explicação e "Lição concluída" ou "Tentar de novo";
  - histórico expansível com perguntas removidas marcadas;
  - invalidação de `progress` e das tentativas depois do envio.

  Verificar com `pnpm --dir web build` e conferindo no navegador um envio errado e um certo.
- [x] 5.3 Acrescentar `reviewIds` ao `CatalogList` (marca "Revisar" com `sr-only`), a página `/revisar` (estado, melhor nota, "Refazer quiz", lição fora do catálogo sem link, e "Nada para revisar" quando vazia) e o link "Para revisar" no header. Verificar com `pnpm --dir web build` e conferindo que `web/` não lê `content/` nem o SQLite.

## 6. Integração

- [x] 6.1 Subir o app local num SQLite novo e conferir este roteiro:
  1. `/revisar` mostra "Nada para revisar".
  2. Abrir `primeira-licao` pelo catálogo mostra "Fazer quiz" e nenhum botão de concluir.
  3. Enviar com um erro mostra a correção com explicações, a lição não fica concluída, e `/revisar` lista "Reprovado".
  4. Refazer acertando tudo deixa a lição concluída, as frações aumentam, e ela sai de `/revisar`.
  5. Recarregar a página mantém o histórico com as duas tentativas, a mais nova primeiro.
  6. `explorar-o-catalogo` continua concluindo pelo botão.
  7. `POST /api/v1/lessons/primeira-licao/complete` via curl responde 409.

## Workflow follow-up

- Arquivar antes `esqueleto-web-local-primeira-licao` e `catalogo-de-trilhas`, que estão completas, para o spec principal `content-package` existir antes do merge deste delta.
- Aplicar a change com `/openspec-apply-change` depois da revisão dos artefatos.
- Arquivar a change depois que a implementação for aceita, e marcar a issue 04 como concluída em `.scratch/arquitetura-mvp-offline/issues/`.
