import { useQuery } from '@tanstack/react-query'
import { useEffect, useState } from 'react'
import { Link, useLocation } from 'react-router'

import { ErrorState } from '@/components/ErrorState'
import { Skeleton } from '@/components/Skeleton'
import { useDocumentTitle } from '@/hooks/useDocumentTitle'
import { fetchTimeline, type TimelineEventSummary } from '@/lib/api'
import { centuryAnchor, centuryNumeral, groupByCentury, type CenturyGroup } from '@/lib/century'
import { cn } from '@/lib/utils'

export function TimelinePage() {
  const timelineQuery = useQuery({ queryKey: ['timeline'], queryFn: fetchTimeline })
  useDocumentTitle('Linha do tempo')

  if (timelineQuery.isPending) {
    return <Skeleton label="Carregando a linha do tempo…" rows={4} />
  }
  if (timelineQuery.isError) {
    return (
      <ErrorState
        title="Não foi possível carregar a linha do tempo."
        error={timelineQuery.error} onRetry={() => void timelineQuery.refetch()}
      />
    )
  }
  return <Timeline events={timelineQuery.data.events} />
}

type Group = CenturyGroup<TimelineEventSummary>

// useVisibleCentury follows which century group is on screen (by its
// anchor id): the first one, in page order, that crosses the band just below
// the sticky strip. Without IntersectionObserver (tests, old browsers) it
// stays on the first group.
function useVisibleCentury(anchors: string[]) {
  const [active, setActive] = useState(anchors[0])
  const joined = anchors.join(' ')

  useEffect(() => {
    if (typeof IntersectionObserver === 'undefined' || joined === '') {
      return
    }
    const ids = joined.split(' ')
    const visible = new Map<string, boolean>()
    const observer = new IntersectionObserver(
      (entries) => {
        for (const entry of entries) {
          visible.set(entry.target.id, entry.isIntersecting)
        }
        const first = ids.find((id) => visible.get(id))
        if (first) {
          setActive(first)
        }
      },
      { rootMargin: '-96px 0px -55% 0px' },
    )
    for (const id of ids) {
      const element = document.getElementById(id)
      if (element) {
        observer.observe(element)
      }
    }
    return () => observer.disconnect()
  }, [joined])

  return [active, setActive] as const
}

function Timeline({ events }: { events: TimelineEventSummary[] }) {
  const groups = groupByCentury(events)
  const [active, setActive] = useVisibleCentury(
    groups.map((group) => centuryAnchor(group.century)),
  )
  const { hash } = useLocation()

  // React Router does not scroll to anchors ("/linha-do-tempo#seculo-iv").
  useEffect(() => {
    if (hash) {
      document.getElementById(decodeURIComponent(hash.slice(1)))?.scrollIntoView?.({
        block: 'start',
      })
    }
  }, [hash])

  return (
    <div className="space-y-10">
      <h1 className="type-display text-foreground">Linha do tempo</h1>

      {groups.length === 0 ? (
        <p className="type-title text-foreground">Nenhum acontecimento ainda.</p>
      ) : (
        <>
          <nav
            aria-label="Séculos"
            className="z-10 bg-background py-3 lg:sticky lg:top-0"
          >
            <ol className="flex gap-[3px] overflow-x-auto pb-1">
              {groups.map((group) => {
                const anchor = centuryAnchor(group.century)
                const current = anchor === active
                return (
                  <li key={group.key} className="min-w-[4.5rem] flex-1">
                    <a
                      href={`#${anchor}`}
                      aria-current={current ? 'true' : undefined}
                      onClick={() => setActive(anchor)}
                      className="group flex min-h-11 flex-col justify-end gap-2 no-underline"
                    >
                      <span
                        aria-hidden="true"
                        className={cn(
                          'block w-full',
                          current ? 'h-2.5 bg-primary' : 'h-1 bg-foreground',
                        )}
                      />
                      <span
                        className={cn(
                          'type-ui font-bold whitespace-nowrap group-hover:underline',
                          current ? 'text-primary' : 'text-muted-foreground',
                        )}
                      >
                        <span className="sr-only">Século</span>{' '}
                        {centuryNumeral(group.century)}
                      </span>
                    </a>
                  </li>
                )
              })}
            </ol>
          </nav>

          {groups.map((group) => (
            <CenturySection key={group.key} group={group} />
          ))}
        </>
      )}
    </div>
  )
}

function CenturySection({ group }: { group: Group }) {
  const anchor = centuryAnchor(group.century)
  const { century } = group
  return (
    <section
      id={anchor}
      aria-labelledby={`${anchor}-titulo`}
      className="grid-12 scroll-mt-24 border-t-2 border-rule pt-4"
    >
      <h2 id={`${anchor}-titulo`} className="col-span-12 mb-4 text-foreground md:col-span-3">
        <span className="type-label block text-muted-foreground">Século</span>{' '}
        <span className="type-headline block">
          {centuryNumeral({ ...century, beforeChrist: false })}
          {century.beforeChrist ? (
            <>
              {' '}
              <span className="type-title">a.C.</span>
            </>
          ) : null}
        </span>
      </h2>
      <ol className="col-span-12 md:col-span-9">
        {group.events.map((event) => (
          <li
            key={event.id}
            className="group relative grid grid-cols-[5.5rem_minmax(0,1fr)] gap-x-5 border-b border-border py-5 first:pt-0 has-[a:focus-visible]:outline-2 has-[a:focus-visible]:outline-offset-2 has-[a:focus-visible]:outline-ring md:grid-cols-[8rem_minmax(0,1fr)]"
          >
            <p className="type-ui pt-1 font-extrabold text-foreground tabular-nums">
              {event.dateLabel}
            </p>
            <div className="min-w-0">
              <h3 className="type-title text-foreground group-hover:underline">
                <Link
                  to={`/linha-do-tempo/${encodeURIComponent(event.id)}`}
                  className="outline-none after:absolute after:inset-0 after:content-['']"
                >
                  {event.title}
                </Link>
              </h3>
              <p className="type-ui mt-1 text-muted-foreground">{event.summary}</p>
            </div>
          </li>
        ))}
      </ol>
    </section>
  )
}
