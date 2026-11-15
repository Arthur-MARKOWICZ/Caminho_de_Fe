import { useQuery } from '@tanstack/react-query'
import { Link } from 'react-router'

import { Card, CardHeader, CardTitle } from '@/components/ui/card'
import { fetchTimeline, type TimelineEventSummary } from '@/lib/api'
import { centuryKey, centuryLabel, centuryOf } from '@/lib/century'

type CenturyGroup = { key: string; label: string; events: TimelineEventSummary[] }

// groupByCentury groups consecutive events by the century of their start
// year. It keeps the server's chronological order and never reorders.
function groupByCentury(events: TimelineEventSummary[]): CenturyGroup[] {
  const groups: CenturyGroup[] = []
  for (const event of events) {
    const century = centuryOf(event.year)
    const key = centuryKey(century)
    const last = groups.at(-1)
    if (last && last.key === key) {
      last.events.push(event)
    } else {
      groups.push({ key, label: centuryLabel(century), events: [event] })
    }
  }
  return groups
}

export function TimelinePage() {
  const timelineQuery = useQuery({ queryKey: ['timeline'], queryFn: fetchTimeline })

  if (timelineQuery.isPending) {
    return <p className="text-muted-foreground">Carregando a linha do tempo…</p>
  }
  if (timelineQuery.isError) {
    return (
      <p className="text-destructive">
        Não foi possível carregar a linha do tempo. Confirme que a API local está no ar.
      </p>
    )
  }

  const groups = groupByCentury(timelineQuery.data.events)

  return (
    <section className="space-y-8">
      <h1 className="font-heading text-3xl font-semibold tracking-tight">
        Linha do tempo
      </h1>

      {groups.length === 0 ? (
        <p className="text-muted-foreground">Nenhum acontecimento ainda.</p>
      ) : (
        groups.map((group) => (
          <section key={group.key} className="space-y-3">
            <h2 className="font-heading text-xl font-semibold">{group.label}</h2>
            <ol className="space-y-3 border-l pl-4">
              {group.events.map((event) => (
                <li key={event.id}>
                  <Link
                    to={`/linha-do-tempo/${encodeURIComponent(event.id)}`}
                    className="block text-inherit no-underline"
                  >
                    <Card className="transition-colors hover:bg-accent/50">
                      <CardHeader className="space-y-1">
                        <p className="text-sm font-medium text-muted-foreground">
                          {event.dateLabel}
                        </p>
                        <CardTitle className="font-heading text-lg">{event.title}</CardTitle>
                        <p className="text-sm text-foreground/80">{event.summary}</p>
                      </CardHeader>
                    </Card>
                  </Link>
                </li>
              ))}
            </ol>
          </section>
        ))
      )}
    </section>
  )
}
