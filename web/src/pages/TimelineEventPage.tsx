import { useQuery } from '@tanstack/react-query'
import { Link, useParams } from 'react-router'

import { Breadcrumbs } from '@/components/Breadcrumbs'
import { ErrorState } from '@/components/ErrorState'
import { FavoriteToggle } from '@/components/FavoriteToggle'
import { ReportProblem } from '@/components/ReportProblem'
import { LessonArticle } from '@/components/LessonArticle'
import { RelatedBlock } from '@/components/RelatedBlock'
import { Skeleton } from '@/components/Skeleton'
import { useDocumentTitle } from '@/hooks/useDocumentTitle'
import { fetchTimelineEvent, isNotFoundError } from '@/lib/api'

// TimelineEventPage shows an event with the lesson's article structure and
// its date in type-numeral before the title (DESIGN.md › Telas 11).
export function TimelineEventPage() {
  const eventId = useParams().eventId ?? ''

  const eventQuery = useQuery({
    queryKey: ['timeline', eventId],
    queryFn: () => fetchTimelineEvent(eventId),
    enabled: eventId !== '',
  })

  const notFound = isNotFoundError(eventQuery.error)
  useDocumentTitle(
    notFound ? 'Acontecimento não encontrado' : eventQuery.data?.title,
    'Linha do tempo',
  )

  const backLink = (
    <Link
      to="/linha-do-tempo"
      className="type-ui inline-flex min-h-11 items-center font-bold text-foreground hover:underline"
    >
      <span aria-hidden="true">←&nbsp;</span>Voltar à linha do tempo
    </Link>
  )

  const crumbs = (
    <Breadcrumbs
      items={[
        { label: 'Linha do tempo', href: '/linha-do-tempo' },
        { label: 'Evento', href: '' },
      ]}
    />
  )

  if (eventQuery.isPending) {
    return (
      <div className="space-y-6 lg:space-y-10">
        {crumbs}
        <Skeleton variant="article" label="Carregando o acontecimento…" />
      </div>
    )
  }
  if (notFound) {
    return (
      <section className="space-y-4 border-t-2 border-rule pt-6">
        <h1 className="type-title text-foreground">Acontecimento não encontrado.</h1>
        <p>{backLink}</p>
      </section>
    )
  }
  if (eventQuery.isError) {
    return (
      <div className="space-y-6">
        {crumbs}
        <ErrorState
          title="Não foi possível carregar o acontecimento."
          error={eventQuery.error} onRetry={() => void eventQuery.refetch()}
        />
      </div>
    )
  }

  const event = eventQuery.data
  return (
    <div className="space-y-6 lg:space-y-10">
      <div className="flex flex-wrap items-start justify-between gap-x-6">
        {crumbs}
        <div className="flex flex-wrap items-start gap-x-6">
          <ReportProblem kind="timeline" id={event.id} />
          <FavoriteToggle kind="timeline" id={event.id} />
        </div>
      </div>
      <div className="grid-12">
        <div className="col-span-12 lg:col-span-8 lg:col-start-5">
          <LessonArticle
            title={event.title}
            numeral={event.dateLabel}
            bodyMarkdown={event.bodyMarkdown}
            editorial={event.editorial}
          />
          <RelatedBlock items={event.related} />
        </div>
      </div>
      <nav aria-label="Voltar" className="border-t-2 border-rule pt-4">
        {backLink}
      </nav>
    </div>
  )
}
