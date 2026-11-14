# Proposal

## Why

O ciclo de aprendizado do MVP (abrir trilha → estudar lição → quiz → ver progresso) para no meio: hoje o aprendiz só lê e marca a lição como concluída. A issue 04 fecha o ciclo com quizzes do pacote, correção automática com explicação e histórico local de tentativas. Como o SQLite da issue 03 já existe, as tentativas têm onde morar.

## What Changes

- **Pacote:** a lição pode apontar para um quiz opcional (`quiz: <id>` no frontmatter). O quiz fica em `content/quizzes/<id>.yaml`, com perguntas `multiple_choice` e `true_false`. Cada pergunta tem id estável, gabarito e explicação. O quiz pode ter um `pass:` opcional (contagem de acertos), e o padrão é acertar todas. O carregamento falha se o pacote for inconsistente: quiz ausente, quiz sem lição, `pass` fora de `1..total`, gabarito inválido ou ids repetidos.
- **Correção no runtime:** o Content Runtime expõe o quiz sem gabarito. A tentativa é um envio único com uma resposta por pergunta. O runtime corrige e devolve, para cada pergunta, se você acertou, qual era a resposta correta e a explicação.
- **Tentativas no SQLite:** cada envio grava a tentativa (acertos, total, limiar, aprovado, data) e a resposta de cada pergunta. A nota fica congelada no envio, e uma pergunta que depois sumir do pacote aparece como removida no histórico.
- **Quiz e conclusão:** ser aprovado conclui a lição, de forma idempotente e sem alterar a última atividade. Ser reprovado nunca desfaz uma conclusão.
- **BREAKING (comportamento):** `POST /api/v1/lessons/{id}/complete` passa a rejeitar lição com quiz (`409 quiz_required`). Nessas lições, o único caminho para concluir é a aprovação no quiz. Lições sem quiz não mudam.
- **Estado de revisão:** cada lição com quiz ganha um estado derivado das tentativas: reprovado, aprovado com erros ou perfeito. O progresso lista esses estados.
- **SPA:**
  - A lição com quiz troca "Concluir" por "Fazer quiz".
  - A tela do quiz mostra a correção com explicações e o histórico de tentativas.
  - As listas do catálogo marcam as lições a revisar.
  - Há uma página "Para revisar" com um botão "Refazer quiz".
- **Teste no seam:** uma fixture com quiz passa por estas etapas: GET sem gabarito, envio, correção, conclusão, reload, e a tentativa, as respostas e o estado de revisão continuam lá.

Fora deste recorte:
- Outros tipos de pergunta (associação, ordenação, imagem, flashcards).
- Quiz por módulo ou trilha, e mais de um quiz por lição.
- Limite de tentativas, cronômetro e correção pergunta a pergunta.
- XP e conquistas (issue 08).
- Metadados editoriais e referências do quiz na UI (issue 07).
- O banco real de cerca de 100 questões (issue 09).
- Recarregar o pacote sem reiniciar o processo.

## Capabilities

### New Capabilities

- `quiz`: as regras de correção. Cobre os tipos aceitos, o gabarito que nunca é exposto antes do envio, a validação do envio, o resultado por pergunta com explicação, e o limiar de aprovação com padrão em todas as perguntas.

### Modified Capabilities

- `content-package`: a lição pode referenciar um quiz versionado. O pacote define o formato do quiz e a validação no carregamento. Hoje esse spec existe só nas changes `esqueleto-web-local-primeira-licao` e `catalogo-de-trilhas`, que não foram arquivadas. Esta change acrescenta requisitos a ele, sem alterar os existentes.
- `progress`:
  - Tentativas e respostas persistem e formam o histórico.
  - A aprovação conclui a lição.
  - A reprovação nunca desfaz a conclusão.
  - A conclusão manual de uma lição com quiz é uma falha distinguível.
  - O estado de revisão e a lista "para revisar" são derivados das tentativas.
- `content-runtime`: o seam expõe o quiz sem gabarito, corrige o envio, grava a tentativa de forma atômica, lê o histórico e inclui o estado dos quizzes no progresso. O reload preserva tudo isso.
- `local-web-app`:
  - O controle de conclusão manual passa a valer só para lições sem quiz.
  - Entram a tela do quiz com correção e histórico, a marca de revisão nas listas e a página "Para revisar".

## Impact

- **Conteúdo:**
  - Novo diretório `content/quizzes/`.
  - A chave `quiz:` no frontmatter de `primeira-licao`.
  - Um quiz de exemplo sobre o próprio app, sem doutrina.
- **Go:**
  - Migração goose `00002` (`quiz_attempt`, `quiz_attempt_answer`) e as queries sqlc.
  - `contentruntime` ganha o loader de quizzes, `GetQuiz`, `SubmitQuizAttempt` e `ListQuizAttempts`, além de `quizzes` em `Progress`. `CompleteLesson` passa a retornar `ErrQuizRequired`.
- **HTTP (`openapi/openapi.yaml`):**
  - `Lesson.quizId` (nullable).
  - `GET /api/v1/quizzes/{id}`.
  - `POST /api/v1/quizzes/{id}/attempts`.
  - `GET /api/v1/quizzes/{id}/attempts`.
  - `Progress.quizzes`.
  - `409 quiz_required` no complete.
  - Os tipos Go e TS são regenerados.
- **SPA:**
  - Rota `…/licoes/:lessonId/quiz` e rota `/revisar`.
  - Mudanças em `LessonPage` e `CatalogList` (marca "revisar") e um link no header.
- **Dependências:** nenhuma nova.
- **Testes:** `go test ./backend/internal/contentruntime ./backend/internal/httpapi`.
