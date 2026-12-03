import { useQuery } from '@tanstack/react-query'
import { Link, useLocation, useParams } from 'react-router'

import { Breadcrumbs } from '@/components/Breadcrumbs'
import { ErrorState } from '@/components/ErrorState'
import { FavoriteToggle } from '@/components/FavoriteToggle'
import { ReportProblem } from '@/components/ReportProblem'
import { LessonArticle } from '@/components/LessonArticle'
import { RelatedBlock } from '@/components/RelatedBlock'
import { Skeleton } from '@/components/Skeleton'
import { useDocumentTitle } from '@/hooks/useDocumentTitle'
import { fetchLibrary, fetchLibraryEntry, isNotFoundError } from '@/lib/api'

// LibraryEntryPage shows a library entry with the lesson's article structure,
// without the module summary (DESIGN.md › Telas 9).
export function LibraryEntryPage() {
  const entryId = useParams().entryId ?? ''
  const location = useLocation()
  const state = location.state as { librarySearch?: string } | null
  const back = state?.librarySearch ? `/biblioteca?${state.librarySearch}` : '/biblioteca'

  const entryQuery = useQuery({
    queryKey: ['library', entryId],
    queryFn: () => fetchLibraryEntry(entryId),
    enabled: entryId !== '',
  })
  const libraryQuery = useQuery({ queryKey: ['library'], queryFn: fetchLibrary })

  const notFound = isNotFoundError(entryQuery.error)
  useDocumentTitle(notFound ? 'Entrada não encontrada' : entryQuery.data?.title, 'Biblioteca')

  const backLink = (
    <Link
      to={back}
      className="type-ui inline-flex min-h-11 items-center font-bold text-foreground hover:underline"
    >
      <span aria-hidden="true">←&nbsp;</span>Voltar à biblioteca
    </Link>
  )

  const crumbs = (
    <Breadcrumbs
      items={[
        { label: 'Biblioteca', href: back },
        { label: 'Verbete', href: '' },
      ]}
    />
  )

  if (entryQuery.isPending) {
    return (
      <div className="space-y-6 lg:space-y-10">
        {crumbs}
        <Skeleton variant="article" label="Carregando a entrada…" />
      </div>
    )
  }
  if (notFound) {
    return (
      <section className="space-y-4 border-t-2 border-rule pt-6">
        <h1 className="type-title text-foreground">Entrada não encontrada.</h1>
        <p>{backLink}</p>
      </section>
    )
  }
  if (entryQuery.isError) {
    return (
      <div className="space-y-6">
        {crumbs}
        <ErrorState
          title="Não foi possível carregar a entrada."
          error={entryQuery.error} onRetry={() => void entryQuery.refetch()}
        />
      </div>
    )
  }

  const entry = entryQuery.data
  const categoryTitle =
    libraryQuery.data?.categories.find((c) => c.id === entry.categoryId)?.title ??
    entry.categoryId

  return (
    <div className="space-y-6 lg:space-y-10">
      <div className="flex flex-wrap items-start justify-between gap-x-6">
        {crumbs}
        <div className="flex flex-wrap items-start gap-x-6">
          <ReportProblem kind="library" id={entry.id} />
          <FavoriteToggle kind="library" id={entry.id} />
        </div>
      </div>
      <div className="grid-12">
        <div className="col-span-12 lg:col-span-8 lg:col-start-5">
          <LessonArticle
            title={entry.title}
            bodyMarkdown={entry.bodyMarkdown}
            editorial={entry.editorial}
            meta={[categoryTitle]}
          />
          <RelatedBlock items={entry.related} />
        </div>
      </div>
      <nav aria-label="Voltar" className="border-t-2 border-rule pt-4">
        {backLink}
      </nav>
    </div>
  )
}
