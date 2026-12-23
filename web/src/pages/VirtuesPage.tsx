import { useQuery } from '@tanstack/react-query'

import { ErrorState } from '@/components/ErrorState'
import { NatureBadge } from '@/components/NatureBadge'
import { NumberedList } from '@/components/NumberedList'
import { Skeleton } from '@/components/Skeleton'
import { useDocumentTitle } from '@/hooks/useDocumentTitle'
import { fetchVirtues } from '@/lib/api'

const groups = [
  { group: 'cardeal', label: 'Cardeais' },
  { group: 'teologal', label: 'Teologais' },
] as const

// VirtuesPage lists the virtues by group, in the order the API sends.
export function VirtuesPage() {
  const virtuesQuery = useQuery({ queryKey: ['virtues'], queryFn: fetchVirtues })
  useDocumentTitle('Virtudes')

  if (virtuesQuery.isPending) {
    return <Skeleton label="Carregando as virtudes…" rows={5} />
  }
  if (virtuesQuery.isError) {
    return (
      <ErrorState
        title="Não foi possível carregar as virtudes."
        error={virtuesQuery.error}
        onRetry={() => void virtuesQuery.refetch()}
      />
    )
  }

  const { virtues } = virtuesQuery.data
  return (
    <div className="space-y-10">
      <h1 className="type-display text-foreground">Virtudes</h1>
      {virtues.length === 0 ? <p className="type-title text-foreground">Nenhuma virtude ainda.</p> : null}
      {groups.map(({ group, label }) => {
        const items = virtues
          .filter((virtue) => virtue.group === group)
          .map((virtue) => ({
            key: virtue.id,
            title: virtue.title,
            href: `/virtudes/${encodeURIComponent(virtue.id)}`,
            description: virtue.summary,
            aside: <NatureBadge nature={virtue.nature} />,
          }))
        return items.length > 0 ? (
          <section key={group} className="space-y-4">
            <h2 className="type-section text-foreground">{label}</h2>
            <NumberedList items={items} label={label} />
          </section>
        ) : null
      })}
    </div>
  )
}
