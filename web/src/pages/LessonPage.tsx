import { useQuery } from '@tanstack/react-query'
import { useParams } from 'react-router'

import { CatalogQuery } from '@/components/CatalogQuery'
import { LessonArticle } from '@/components/LessonArticle'
import {
  fetchLesson,
  isNotFoundError,
  type Catalog,
} from '@/lib/api'
import { isLessonListed } from '@/lib/catalog'

export function LessonPage() {
  const params = useParams()

  return (
    <CatalogQuery>
      {(catalog) => <LessonFromCatalog catalog={catalog} params={params} />}
    </CatalogQuery>
  )
}

function LessonFromCatalog({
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
    <LessonArticle
      title={lessonQuery.data.title}
      bodyMarkdown={lessonQuery.data.bodyMarkdown}
    />
  )
}
