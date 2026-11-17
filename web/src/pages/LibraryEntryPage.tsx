import { useQuery } from '@tanstack/react-query'
import { Link, useLocation, useParams } from 'react-router'

import { FavoriteToggle } from '@/components/FavoriteToggle'
import { LessonArticle } from '@/components/LessonArticle'
import { fetchLibrary, fetchLibraryEntry, isNotFoundError } from '@/lib/api'

export function LibraryEntryPage() {
  const entryId = useParams().entryId ?? ''
  const location = useLocation()
  const state = location.state as { librarySearch?: string } | null
  const back = state?.librarySearch ? `/biblioteca?${state.librarySearch}` : '/biblioteca'

  const entryQuery = useQuery({
    queryKey: ['library', entryId],
    queryFn: () => fetchLibraryEntry(entryId),
    enabled: entryId !== '',
    retry: (failureCount, error) => !isNotFoundError(error) && failureCount < 2,
  })
  const libraryQuery = useQuery({ queryKey: ['library'], queryFn: fetchLibrary })

  const backLink = (
    <Link to={back} className="text-sm font-medium text-muted-foreground hover:text-foreground">
      ← Voltar à biblioteca
    </Link>
  )

  if (entryQuery.isPending) {
    return <p className="text-muted-foreground">Carregando a entrada…</p>
  }
  if (isNotFoundError(entryQuery.error)) {
    return (
      <div className="space-y-4">
        <p className="text-muted-foreground">Entrada não encontrada.</p>
        {backLink}
      </div>
    )
  }
  if (entryQuery.isError) {
    return (
      <p className="text-destructive">
        Não foi possível carregar a entrada. Confirme que a API local está no ar.
      </p>
    )
  }

  const entry = entryQuery.data
  const categoryTitle =
    libraryQuery.data?.categories.find((c) => c.id === entry.categoryId)?.title ??
    entry.categoryId

  return (
    <div className="space-y-6">
      {backLink}
      <LessonArticle
        title={entry.title}
        subtitle={categoryTitle}
        bodyMarkdown={entry.bodyMarkdown}
        editorial={entry.editorial}
        action={<FavoriteToggle kind="library" id={entry.id} />}
      />
    </div>
  )
}
