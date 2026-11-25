import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useEffect, useState } from 'react'
import { Link, useParams, useSearchParams } from 'react-router'

import { Breadcrumbs } from '@/components/Breadcrumbs'
import { CatalogQuery } from '@/components/CatalogQuery'
import { ErrorState } from '@/components/ErrorState'
import { NatureBadge } from '@/components/NatureBadge'
import { NotFound } from '@/components/NotFound'
import { QuizQuestionStep } from '@/components/quiz/QuizQuestionStep'
import { QuizResult } from '@/components/quiz/QuizResult'
import { Skeleton } from '@/components/Skeleton'
import { useDocumentTitle } from '@/hooks/useDocumentTitle'
import {
  fetchLesson,
  type ActivityPath,
  fetchQuiz,
  isNotFoundError,
  submitQuizAttempt,
  type Catalog,
  type Progress,
  type Quiz,
  type QuizAttemptResult,
} from '@/lib/api'
import {
  breadcrumbsFor,
  isLessonListed,
  lessonPath,
  lessonTitle,
  nextLesson,
  trailPath,
} from '@/lib/catalog'

export function QuizPage() {
  const params = useParams()

  return (
    <CatalogQuery>
      {(catalog, progress) => (
        <QuizFromCatalog catalog={catalog} progress={progress} params={params} />
      )}
    </CatalogQuery>
  )
}

function QuizFromCatalog({
  catalog,
  progress,
  params,
}: {
  catalog: Catalog
  progress: Progress
  params: Readonly<Record<string, string | undefined>>
}) {
  const path: ActivityPath = {
    trailId: params.trailId ?? '',
    courseId: params.courseId ?? '',
    moduleId: params.moduleId ?? '',
    lessonId: params.lessonId ?? '',
  }
  const listed = isLessonListed(catalog, path)
  const catalogTitle = lessonTitle(catalog, path)

  const lessonQuery = useQuery({
    queryKey: ['lesson', path.lessonId],
    queryFn: () => fetchLesson(path.lessonId),
    enabled: listed && path.lessonId !== '',
    retry: (failureCount, error) =>
      !isNotFoundError(error) && failureCount < 2,
  })
  const quizId = lessonQuery.data?.quizId ?? ''
  const quizQuery = useQuery({
    queryKey: ['quiz', quizId],
    queryFn: () => fetchQuiz(quizId),
    enabled: quizId !== '',
  })

  const title = lessonQuery.data?.title ?? catalogTitle
  const notFound = !listed || isNotFoundError(lessonQuery.error)
  // This effect runs after NotFound's own title, so the page names it too.
  useDocumentTitle(notFound ? 'Página não encontrada' : title ? `Quiz: ${title}` : undefined)

  if (notFound) {
    return <NotFound />
  }
  if (lessonQuery.isPending) {
    return <Skeleton label="Carregando o quiz…" variant="list" rows={3} />
  }
  if (lessonQuery.isError) {
    return (
      <ErrorState onRetry={() => void lessonQuery.refetch()}>
        <p>Não foi possível carregar a lição. Confirme que a API local está no ar.</p>
      </ErrorState>
    )
  }

  const lessonHref = lessonPath(path.trailId, path.courseId, path.moduleId, path.lessonId)
  const lessonName = lessonQuery.data.title

  let body
  if (!quizId) {
    body = (
      <div className="space-y-4">
        <h1 className="type-title text-foreground">Esta lição não tem quiz.</h1>
      </div>
    )
  } else if (quizQuery.isPending) {
    body = <Skeleton label="Carregando o quiz…" variant="list" rows={3} />
  } else if (quizQuery.isError) {
    body = (
      <ErrorState onRetry={() => void quizQuery.refetch()}>
        <p>Não foi possível carregar o quiz. Confirme que a API local está no ar.</p>
      </ErrorState>
    )
  } else {
    body = (
      <QuizRunner
        key={quizQuery.data.id}
        quiz={quizQuery.data}
        lessonTitle={lessonName}
        lessonHref={lessonHref}
        catalog={catalog}
        progress={progress}
        path={path}
      />
    )
  }

  return (
    <div className="max-w-[640px] space-y-8">
      <div className="space-y-4">
        <Breadcrumbs items={breadcrumbsFor(catalog, { ...path, quiz: true })} />
        <div className="flex flex-wrap items-center justify-between gap-3">
          <Link
            to={lessonHref}
            className="type-ui inline-flex min-h-11 items-center text-muted-foreground hover:text-foreground"
          >
            ← Voltar para a lição
          </Link>
          {quizQuery.data ? <NatureBadge nature={quizQuery.data.editorial.nature} /> : null}
        </div>
      </div>
      {body}
    </div>
  )
}

// questionStep reads `?q=` (1-based) as a 0-based index. Anything invalid
// falls back to the first question, and the URL cannot skip past the first
// unanswered question.
function questionStep(
  raw: string | null,
  quiz: Quiz,
  answers: Record<string, string>,
): number {
  const requested = raw !== null && /^\d+$/.test(raw) ? Number(raw) - 1 : 0
  if (requested < 0 || requested >= quiz.questions.length) {
    return 0
  }
  const firstUnanswered = quiz.questions.findIndex((question) => !answers[question.id])
  return firstUnanswered < 0 ? requested : Math.min(requested, firstUnanswered)
}

function QuizRunner({
  quiz,
  lessonTitle,
  lessonHref,
  catalog,
  progress,
  path,
}: {
  quiz: Quiz
  lessonTitle: string
  lessonHref: string
  catalog: Catalog
  progress: Progress
  path: ActivityPath
}) {
  const queryClient = useQueryClient()
  const [searchParams, setSearchParams] = useSearchParams()
  const [answers, setAnswers] = useState<Record<string, string>>({})
  const [result, setResult] = useState<QuizAttemptResult | null>(null)
  const [focusQuestion, setFocusQuestion] = useState(false)

  const rawStep = searchParams.get('q')
  const step = questionStep(rawStep, quiz, answers)
  const total = quiz.questions.length
  const question = quiz.questions[step]

  // A `?q` other than the question shown (invalid, out of range, or past the
  // first unanswered one) is rewritten in place, so the URL never names a
  // different question and answering never jumps ahead on its own. Without
  // `?q` the first question shows and the URL stays as it is.
  useEffect(() => {
    if (result === null && rawStep !== null && rawStep !== String(step + 1)) {
      setSearchParams(
        (prev) => {
          const nextParams = new URLSearchParams(prev)
          nextParams.set('q', String(step + 1))
          return nextParams
        },
        { replace: true },
      )
    }
  }, [rawStep, step, result, setSearchParams])

  const submit = useMutation({
    mutationFn: () =>
      submitQuizAttempt(
        quiz.id,
        quiz.questions.map((item) => ({
          questionId: item.id,
          optionId: answers[item.id],
        })),
      ),
    onSuccess: (data) => {
      setResult(data)
      void queryClient.invalidateQueries({ queryKey: ['progress'] })
      void queryClient.invalidateQueries({ queryKey: ['quiz-attempts', quiz.id] })
    },
  })

  function goTo(index: number, options?: { replace?: boolean }) {
    setFocusQuestion(true)
    setSearchParams(
      (prev) => {
        const nextParams = new URLSearchParams(prev)
        nextParams.set('q', String(index + 1))
        return nextParams
      },
      { replace: options?.replace ?? false },
    )
  }

  // Retrying replaces the current entry instead of stacking another one.
  function retry() {
    setAnswers({})
    setResult(null)
    submit.reset()
    goTo(0, { replace: true })
  }

  const passText =
    quiz.pass === total
      ? 'Acerte todas as perguntas para concluir a lição.'
      : `Acerte pelo menos ${quiz.pass} de ${total} perguntas para concluir a lição.`

  // The lesson just passed counts as completed even before the progress
  // refetch arrives, so the next lesson is never this one.
  const next = result?.passed
    ? nextLesson(
        catalog,
        {
          ...progress,
          completedLessonIds: [...progress.completedLessonIds, path.lessonId],
        },
        { trailId: path.trailId, courseId: path.courseId, moduleId: path.moduleId },
      )
    : undefined

  const announcement = result
    ? `Você acertou ${result.correct} de ${result.total}. ${
        result.passed ? 'Aprovado.' : 'Ainda não foi desta vez.'
      }`
    : ''

  return (
    <>
      <p aria-live="polite" className="sr-only">
        {announcement}
      </p>
      {result ? (
        <QuizResult
          lessonTitle={lessonTitle}
          quiz={quiz}
          result={result}
          lessonHref={lessonHref}
          next={
            next
              ? {
                  title: next.title,
                  href: lessonPath(next.trailId, next.courseId, next.moduleId, next.lessonId),
                }
              : undefined
          }
          trailHref={trailPath(path.trailId)}
          onRetry={retry}
        />
      ) : question ? (
        <QuizQuestionStep
          key={question.id}
          lessonTitle={lessonTitle}
          question={question}
          index={step}
          total={total}
          passText={passText}
          answer={answers[question.id]}
          onAnswer={(optionId) => {
            setAnswers((prev) => ({ ...prev, [question.id]: optionId }))
            submit.reset()
          }}
          onPrevious={step > 0 ? () => goTo(step - 1) : undefined}
          onNext={() => {
            if (step < total - 1) {
              goTo(step + 1)
            } else {
              submit.mutate()
            }
          }}
          submitting={submit.isPending}
          submitError={submit.isError}
          focusOnMount={focusQuestion}
        />
      ) : (
        <h1 className="type-title text-foreground">Este quiz não tem perguntas.</h1>
      )}
    </>
  )
}
