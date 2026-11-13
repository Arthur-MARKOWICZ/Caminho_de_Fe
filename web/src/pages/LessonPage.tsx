import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useEffect } from 'react'
import { useParams } from 'react-router'

import { CatalogQuery } from '@/components/CatalogQuery'
import { LessonArticle } from '@/components/LessonArticle'
import {
  completeLesson,
  fetchLesson,
  isNotFoundError,
  putActivity,
  type Catalog,
  type Progress,
} from '@/lib/api'
import { completedLessonSet, isLessonListed } from '@/lib/catalog'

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
      />
      <button
        type="button"
        className="rounded-lg border px-4 py-2 font-medium transition-colors hover:bg-accent/50 disabled:opacity-60"
        disabled={completed || complete.isPending}
        onClick={() => complete.mutate()}
      >
        {completed ? 'Concluída' : 'Marcar como concluída'}
      </button>
      {complete.isError ? (
        <p className="text-destructive">Não foi possível concluir a lição.</p>
      ) : null}
    </div>
  )
}
