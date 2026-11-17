import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useEffect } from 'react'
import { Link, useParams } from 'react-router'

import { CatalogQuery } from '@/components/CatalogQuery'
import { FavoriteToggle } from '@/components/FavoriteToggle'
import { LessonArticle } from '@/components/LessonArticle'
import {
  completeLesson,
  fetchLesson,
  isNotFoundError,
  isQuizRequiredError,
  putActivity,
  type Catalog,
  type Progress,
} from '@/lib/api'
import {
  completedLessonSet,
  isLessonListed,
  needsReview,
  quizPath,
  quizProgressFor,
  quizStateLabel,
} from '@/lib/catalog'

export function LessonPage() {
  const params = useParams()

  return (
    <CatalogQuery>
      {(catalog, progress) => (
        <LessonFromCatalog
          catalog={catalog}
          progress={progress}
          params={params}
        />
      )}
    </CatalogQuery>
  )
}

function LessonFromCatalog({
  catalog,
  progress,
  params,
}: {
  catalog: Catalog
  progress: Progress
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
  const completed = completedLessonSet(progress).has(lessonId)
  const queryClient = useQueryClient()

  useEffect(() => {
    if (!listed || lessonId === '') {
      return
    }
    void putActivity({ trailId, courseId, moduleId, lessonId }).then(() =>
      queryClient.invalidateQueries({ queryKey: ['progress'] }),
    )
  }, [listed, trailId, courseId, moduleId, lessonId, queryClient])

  const lessonQuery = useQuery({
    queryKey: ['lesson', lessonId],
    queryFn: () => fetchLesson(lessonId),
    enabled: listed && lessonId !== '',
    retry: (failureCount, error) =>
      !isNotFoundError(error) && failureCount < 2,
  })

  const complete = useMutation({
    mutationFn: () => completeLesson(lessonId),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['progress'] }),
  })

  if (!listed) {
    return <p className="text-muted-foreground">Lição não encontrada.</p>
  }

  if (lessonQuery.isPending) {
    return <p className="text-muted-foreground">Carregando a lição…</p>
  }

  if (isNotFoundError(lessonQuery.error)) {
    return <p className="text-muted-foreground">Lição não encontrada.</p>
  }

  if (lessonQuery.isError) {
    return (
      <p className="text-destructive">
        Não foi possível carregar a lição. Confirme que a API local está no ar.
      </p>
    )
  }

  if (!lessonQuery.data) {
    return <p className="text-muted-foreground">Lição não encontrada.</p>
  }

  return (
    <div className="space-y-6">
      <LessonArticle
        title={lessonQuery.data.title}
        bodyMarkdown={lessonQuery.data.bodyMarkdown}
        editorial={lessonQuery.data.editorial}
        action={<FavoriteToggle kind="lesson" id={lessonQuery.data.id} />}
      />
      {lessonQuery.data.quizId ? (
        <QuizControl
          quizTo={quizPath(trailId, courseId, moduleId, lessonId)}
          completed={completed}
          quiz={quizProgressFor(progress, lessonId)}
        />
      ) : (
        <>
          <button
            type="button"
            className="rounded-lg border px-4 py-2 font-medium transition-colors hover:bg-accent/50 disabled:opacity-60"
            disabled={completed || complete.isPending}
            onClick={() => complete.mutate()}
          >
            {completed ? 'Concluída' : 'Marcar como concluída'}
          </button>
          {complete.isError ? (
            <p className="text-destructive">
              {isQuizRequiredError(complete.error)
                ? 'Esta lição é concluída pela aprovação no quiz.'
                : 'Não foi possível concluir a lição.'}
            </p>
          ) : null}
        </>
      )}
    </div>
  )
}

function QuizControl({
  quizTo,
  completed,
  quiz,
}: {
  quizTo: string
  completed: boolean
  quiz: ReturnType<typeof quizProgressFor>
}) {
  return (
    <div className="space-y-3">
      <Link
        to={quizTo}
        className="inline-block rounded-lg border px-4 py-2 font-medium text-inherit no-underline transition-colors hover:bg-accent/50"
      >
        {quiz ? 'Refazer quiz' : 'Fazer quiz'}
      </Link>
      <p className="text-sm text-muted-foreground">
        {completed ? 'Lição concluída. ' : 'A lição é concluída quando você é aprovado no quiz. '}
        {quiz
          ? `Melhor resultado: ${quiz.bestCorrect}/${quiz.bestTotal} (${quizStateLabel(quiz)}).`
          : null}
      </p>
      {quiz && needsReview(quiz) ? (
        <p className="text-sm font-medium text-amber-700 dark:text-amber-400">
          Revisar: refaça o quiz para acertar todas as perguntas.
        </p>
      ) : null}
    </div>
  )
}
