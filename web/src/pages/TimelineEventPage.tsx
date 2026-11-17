import { useQuery } from '@tanstack/react-query'
import { Link, useParams } from 'react-router'

import { FavoriteToggle } from '@/components/FavoriteToggle'
import { LessonArticle } from '@/components/LessonArticle'
import { fetchTimelineEvent, isNotFoundError } from '@/lib/api'

export function TimelineEventPage() {
  const eventId = useParams().eventId ?? ''

  const eventQuery = useQuery({
    queryKey: ['timeline', eventId],
    queryFn: () => fetchTimelineEvent(eventId),
    enabled: eventId !== '',
    retry: (failureCount, error) => !isNotFoundError(error) && failureCount < 2,
  })

  const backLink = (
    <Link
      to="/linha-do-tempo"
      className="text-sm font-medium text-muted-foreground hover:text-foreground"
    >
      ← Voltar à linha do tempo
    </Link>
  )

  if (eventQuery.isPending) {
    return <p className="text-muted-foreground">Carregando o acontecimento…</p>
  }
  if (isNotFoundError(eventQuery.error)) {
    return (
      <div className="space-y-4">
        <p className="text-muted-foreground">Acontecimento não encontrado.</p>
        {backLink}
      </div>
    )
  }
  if (eventQuery.isError) {
    return (
      <p className="text-destructive">
        Não foi possível carregar o acontecimento. Confirme que a API local está no ar.
      </p>
    )
  }

  const event = eventQuery.data
  return (
    <div className="space-y-6">
      {backLink}
      <LessonArticle
        title={event.title}
        subtitle={event.dateLabel}
        bodyMarkdown={event.bodyMarkdown}
        editorial={event.editorial}
        action={<FavoriteToggle kind="timeline" id={event.id} />}
      />
    </div>
  )
}
