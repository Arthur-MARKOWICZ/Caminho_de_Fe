import { useQuery } from '@tanstack/react-query'

import { ErrorState } from '@/components/ErrorState'
import { NatureBadge } from '@/components/NatureBadge'
import { NumberedList, type NumberedListItem } from '@/components/NumberedList'
import { Skeleton } from '@/components/Skeleton'
import { useDocumentTitle } from '@/hooks/useDocumentTitle'
import { fetchPrayers } from '@/lib/api'

// PrayersPage lists the traditional prayers in the order the API sends
// (alphabetical), each with its summary and editorial nature.
export function PrayersPage() {
  const prayersQuery = useQuery({ queryKey: ['prayers'], queryFn: fetchPrayers })
  useDocumentTitle('Orações')

  if (prayersQuery.isPending) {
    return <Skeleton label="Carregando as orações…" rows={5} />
  }
  if (prayersQuery.isError) {
    return (
      <ErrorState
        title="Não foi possível carregar as orações."
        error={prayersQuery.error}
        onRetry={() => void prayersQuery.refetch()}
      />
    )
  }

  const items: NumberedListItem[] = prayersQuery.data.prayers.map((prayer) => ({
    key: prayer.id,
    title: prayer.title,
    href: `/oracoes/${encodeURIComponent(prayer.id)}`,
    description: prayer.summary,
    aside: <NatureBadge nature={prayer.nature} />,
  }))

  return (
    <div className="space-y-10">
      <h1 className="type-display text-foreground">Orações</h1>
      {items.length === 0 ? (
        <p className="type-title text-foreground">Nenhuma oração ainda.</p>
      ) : (
        <NumberedList items={items} label="Orações" />
      )}
    </div>
  )
}
