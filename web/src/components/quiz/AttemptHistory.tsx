/**
 * AttemptHistory — "Suas tentativas" de um quiz, da mais recente à mais
 * antiga, cada uma num disclosure com as respostas.
 *
 * Props
 * - quizId: string
 *
 * Acerto com ✓ em verde (só no quiz); erro com ✕ em tinta, nunca em
 * vermelho.
 */
import { useQuery } from '@tanstack/react-query'

import { fetchQuizAttempts, type QuizAttempt } from '@/lib/api'
import { cn } from '@/lib/utils'

export function AttemptHistory({ quizId }: { quizId: string }) {
  const historyQuery = useQuery({
    queryKey: ['quiz-attempts', quizId],
    queryFn: () => fetchQuizAttempts(quizId),
  })

  if (historyQuery.isPending) {
    return <p className="type-ui text-muted-foreground">Carregando o histórico…</p>
  }
  if (historyQuery.isError) {
    return (
      <p className="type-ui text-foreground">
        <span aria-hidden="true">✕ </span>
        Não foi possível carregar o histórico.
      </p>
    )
  }
  if (historyQuery.data.attempts.length === 0) {
    return <p className="type-ui text-muted-foreground">Nenhuma tentativa ainda.</p>
  }
  return (
    <ul className="border-b border-border">
      {historyQuery.data.attempts.map((attempt) => (
        <li key={attempt.id} className="border-t border-border">
          <AttemptItem attempt={attempt} />
        </li>
      ))}
    </ul>
  )
}

function AttemptItem({ attempt }: { attempt: QuizAttempt }) {
  return (
    <details className="py-2">
      <summary className="type-ui inline-flex min-h-11 cursor-pointer items-center tabular-nums text-foreground">
        {new Date(attempt.submittedAt).toLocaleString('pt-BR')} —{' '}
        {attempt.correct}/{attempt.total}{' '}
        {attempt.passed ? '(aprovado)' : '(reprovado)'}
      </summary>
      <ul className="type-ui mt-2 space-y-3 pb-2">
        {attempt.answers.map((answer) => (
          <li key={answer.questionId} className="grid grid-cols-[30px_1fr] gap-x-3">
            <span
              aria-hidden="true"
              className={cn('font-extrabold', answer.isCorrect ? 'text-correct' : 'text-foreground')}
            >
              {answer.isCorrect ? '✓' : '✕'}
            </span>
            {answer.removed ? (
              <span className="text-muted-foreground">
                Pergunta removida do pacote —{' '}
                {answer.isCorrect ? 'você acertou' : 'você errou'}.
              </span>
            ) : (
              <span>
                <span className="font-bold text-foreground">{answer.prompt}</span>
                <br />
                <span className="text-body">
                  Você marcou: {answer.chosenText ?? answer.chosenOptionId}
                </span>
                {!answer.isCorrect ? (
                  <span className="text-muted-foreground">
                    {' '}
                    · Correta: {answer.correctText ?? answer.correctOptionId}
                  </span>
                ) : null}
              </span>
            )}
          </li>
        ))}
      </ul>
    </details>
  )
}
