import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'
import { Link, useParams } from 'react-router'

import { CatalogQuery } from '@/components/CatalogQuery'
import { EditorialBlock } from '@/components/EditorialBlock'
import {
  fetchLesson,
  fetchQuiz,
  fetchQuizAttempts,
  isNotFoundError,
  submitQuizAttempt,
  type Catalog,
  type Quiz,
  type QuizAttempt,
  type QuizAttemptResult,
} from '@/lib/api'
import { isLessonListed, lessonPath } from '@/lib/catalog'

export function QuizPage() {
  const params = useParams()

  return (
    <CatalogQuery>
      {(catalog) => <QuizFromCatalog catalog={catalog} params={params} />}
    </CatalogQuery>
  )
}

function QuizFromCatalog({
  catalog,
  params,
}: {
  catalog: Catalog
  params: Readonly<Record<string, string | undefined>>
}) {
  const trailId = params.trailId ?? ''
  const courseId = params.courseId ?? ''
  const moduleId = params.moduleId ?? ''
  const lessonId = params.lessonId ?? ''
  const listed = isLessonListed(catalog, {
    trailId,
    courseId,
    moduleId,
    lessonId,
  })

  const lessonQuery = useQuery({
    queryKey: ['lesson', lessonId],
    queryFn: () => fetchLesson(lessonId),
    enabled: listed && lessonId !== '',
    retry: (failureCount, error) =>
      !isNotFoundError(error) && failureCount < 2,
  })
  const quizId = lessonQuery.data?.quizId ?? ''
  const quizQuery = useQuery({
    queryKey: ['quiz', quizId],
    queryFn: () => fetchQuiz(quizId),
    enabled: quizId !== '',
  })

  if (!listed || isNotFoundError(lessonQuery.error)) {
    return <p className="text-muted-foreground">Lição não encontrada.</p>
  }
  if (lessonQuery.isPending) {
    return <p className="text-muted-foreground">Carregando o quiz…</p>
  }
  if (lessonQuery.isError) {
    return (
      <p className="text-destructive">
        Não foi possível carregar a lição. Confirme que a API local está no ar.
      </p>
    )
  }
  if (!quizId) {
    return <p className="text-muted-foreground">Esta lição não tem quiz.</p>
  }
  if (quizQuery.isPending) {
    return <p className="text-muted-foreground">Carregando o quiz…</p>
  }
  if (quizQuery.isError || !quizQuery.data) {
    return (
      <p className="text-destructive">
        Não foi possível carregar o quiz. Confirme que a API local está no ar.
      </p>
    )
  }

  return (
    <div className="space-y-10">
      <header className="space-y-2">
        <Link
          to={lessonPath(trailId, courseId, moduleId, lessonId)}
          className="text-sm text-muted-foreground hover:text-foreground"
        >
          ← Voltar para a lição
        </Link>
        <h1 className="font-heading text-3xl font-semibold tracking-tight">
          Quiz: {lessonQuery.data.title}
        </h1>
        <p className="text-sm text-muted-foreground">
          {quizQuery.data.pass === quizQuery.data.questions.length
            ? 'Acerte todas as perguntas para concluir a lição.'
            : `Acerte pelo menos ${quizQuery.data.pass} de ${quizQuery.data.questions.length} perguntas para concluir a lição.`}
        </p>
        <EditorialBlock editorial={quizQuery.data.editorial} />
      </header>
      <QuizForm key={quizQuery.data.id} quiz={quizQuery.data} />
      <AttemptHistory quiz={quizQuery.data} />
    </div>
  )
}

function QuizForm({ quiz }: { quiz: Quiz }) {
  const queryClient = useQueryClient()
  const [answers, setAnswers] = useState<Record<string, string>>({})
  const [result, setResult] = useState<QuizAttemptResult | null>(null)

  const submit = useMutation({
    mutationFn: () =>
      submitQuizAttempt(
        quiz.id,
        quiz.questions.map((question) => ({
          questionId: question.id,
          optionId: answers[question.id],
        })),
      ),
    onSuccess: (data) => {
      setResult(data)
      void queryClient.invalidateQueries({ queryKey: ['progress'] })
      void queryClient.invalidateQueries({
        queryKey: ['quiz-attempts', quiz.id],
      })
    },
  })

  const allAnswered = quiz.questions.every((question) => answers[question.id])
  const resultByQuestion = new Map(
    result?.results.map((res) => [res.questionId, res]) ?? [],
  )

  function retry() {
    setAnswers({})
    setResult(null)
    submit.reset()
  }

  return (
    <form
      className="space-y-8"
      onSubmit={(event) => {
        event.preventDefault()
        if (allAnswered && !result) {
          submit.mutate()
        }
      }}
    >
      {quiz.questions.map((question, index) => {
        const res = resultByQuestion.get(question.id)
        return (
          <fieldset key={question.id} className="space-y-3">
            <legend className="font-medium">
              {index + 1}. {question.prompt}
            </legend>
            <div className="space-y-2">
              {question.options.map((option) => {
                const isCorrectOption = res?.correctOptionId === option.id
                const isWrongChoice =
                  res !== undefined &&
                  res.chosenOptionId === option.id &&
                  !res.isCorrect
                return (
                  <label
                    key={option.id}
                    className={[
                      'flex cursor-pointer items-center gap-3 rounded-lg border px-4 py-2',
                      isCorrectOption
                        ? 'border-emerald-600 bg-emerald-50 dark:bg-emerald-950'
                        : '',
                      isWrongChoice
                        ? 'border-destructive bg-destructive/10'
                        : '',
                    ].join(' ')}
                  >
                    <input
                      type="radio"
                      name={question.id}
                      value={option.id}
                      checked={answers[question.id] === option.id}
                      disabled={result !== null}
                      onChange={() =>
                        setAnswers((prev) => ({
                          ...prev,
                          [question.id]: option.id,
                        }))
                      }
                    />
                    <span>{option.text}</span>
                    {isCorrectOption ? (
                      <span className="ml-auto text-sm font-medium text-emerald-700 dark:text-emerald-400">
                        Resposta correta
                      </span>
                    ) : null}
                    {isWrongChoice ? (
                      <span className="ml-auto text-sm font-medium text-destructive">
                        Sua resposta
                      </span>
                    ) : null}
                  </label>
                )
              })}
            </div>
            {res ? (
              <p className="text-sm">
                <span
                  className={
                    res.isCorrect
                      ? 'font-medium text-emerald-700 dark:text-emerald-400'
                      : 'font-medium text-destructive'
                  }
                >
                  {res.isCorrect ? 'Você acertou. ' : 'Você errou. '}
                </span>
                {res.explanation}
              </p>
            ) : null}
          </fieldset>
        )
      })}

      {result ? (
        <div className="space-y-3 rounded-lg border p-4" role="status">
          <p className="font-medium">
            Você acertou {result.correct} de {result.total}.
          </p>
          <p className="text-sm font-medium">
            +{result.xpAwarded} XP
            {result.xpAwarded === 0
              ? ' — você só ganha XP quando supera sua melhor nota neste quiz.'
              : ''}
          </p>
          {result.passed ? (
            <p className="text-emerald-700 dark:text-emerald-400">
              Aprovado. Lição concluída.
              {result.correct < result.total
                ? ' Ela fica marcada para revisar até você acertar tudo.'
                : ''}
            </p>
          ) : (
            <p className="text-muted-foreground">
              Ainda não foi desta vez. Leia as explicações e tente de novo.
              {result.lessonCompleted ? ' A lição continua concluída.' : ''}
            </p>
          )}
          <button
            type="button"
            className="rounded-lg border px-4 py-2 font-medium transition-colors hover:bg-accent/50"
            onClick={retry}
          >
            Tentar de novo
          </button>
        </div>
      ) : (
        <div className="space-y-2">
          <button
            type="submit"
            className="rounded-lg border px-4 py-2 font-medium transition-colors hover:bg-accent/50 disabled:opacity-60"
            disabled={!allAnswered || submit.isPending}
          >
            Enviar respostas
          </button>
          {!allAnswered ? (
            <p className="text-sm text-muted-foreground">
              Responda todas as perguntas para enviar.
            </p>
          ) : null}
          {submit.isError ? (
            <p className="text-destructive">
              Não foi possível enviar as respostas.
            </p>
          ) : null}
        </div>
      )}
    </form>
  )
}

function AttemptHistory({ quiz }: { quiz: Quiz }) {
  const historyQuery = useQuery({
    queryKey: ['quiz-attempts', quiz.id],
    queryFn: () => fetchQuizAttempts(quiz.id),
  })

  return (
    <section className="space-y-4">
      <h2 className="font-heading text-xl font-semibold">Suas tentativas</h2>
      {historyQuery.isPending ? (
        <p className="text-muted-foreground">Carregando o histórico…</p>
      ) : historyQuery.isError ? (
        <p className="text-destructive">Não foi possível carregar o histórico.</p>
      ) : historyQuery.data.attempts.length === 0 ? (
        <p className="text-muted-foreground">Nenhuma tentativa ainda.</p>
      ) : (
        <ul className="space-y-2">
          {historyQuery.data.attempts.map((attempt) => (
            <li key={attempt.id}>
              <AttemptItem attempt={attempt} />
            </li>
          ))}
        </ul>
      )}
    </section>
  )
}

function AttemptItem({ attempt }: { attempt: QuizAttempt }) {
  return (
    <details className="rounded-lg border px-4 py-2">
      <summary className="cursor-pointer">
        {new Date(attempt.submittedAt).toLocaleString('pt-BR')} —{' '}
        {attempt.correct}/{attempt.total}{' '}
        {attempt.passed ? '(aprovado)' : '(reprovado)'}
      </summary>
      <ul className="mt-3 space-y-2 text-sm">
        {attempt.answers.map((answer) => (
          <li key={answer.questionId}>
            {answer.removed ? (
              <span className="text-muted-foreground">
                Pergunta removida do pacote —{' '}
                {answer.isCorrect ? 'você acertou' : 'você errou'}.
              </span>
            ) : (
              <>
                <span className="font-medium">{answer.prompt}</span>
                <br />
                <span
                  className={
                    answer.isCorrect
                      ? 'text-emerald-700 dark:text-emerald-400'
                      : 'text-destructive'
                  }
                >
                  Você marcou: {answer.chosenText ?? answer.chosenOptionId}
                </span>
                {!answer.isCorrect ? (
                  <span className="text-muted-foreground">
                    {' '}
                    · Correta: {answer.correctText ?? answer.correctOptionId}
                  </span>
                ) : null}
              </>
            )}
          </li>
        ))}
      </ul>
    </details>
  )
}
