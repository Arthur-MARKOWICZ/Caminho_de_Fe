import { useQuery } from '@tanstack/react-query'

import { ErrorState } from '@/components/ErrorState'
import { NatureBadge } from '@/components/NatureBadge'
import { NumberedList, type NumberedListItem } from '@/components/NumberedList'
import { Skeleton } from '@/components/Skeleton'
import { useDocumentTitle } from '@/hooks/useDocumentTitle'
import { fetchDevotions } from '@/lib/api'

// DevotionsPage lists the devotions in the order the API sends (alphabetical),
// each with its summary.
export function DevotionsPage() {
  const devotionsQuery = useQuery({ queryKey: ['devotions'], queryFn: fetchDevotions })
  useDocumentTitle('Devoções')

  if (devotionsQuery.isPending) {
    return <Skeleton label="Carregando as devoções…" rows={3} />
  }
  if (devotionsQuery.isError) {
    return (
      <ErrorState
        title="Não foi possível carregar as devoções."
        error={devotionsQuery.error}
        onRetry={() => void devotionsQuery.refetch()}
      />
    )
  }

  const items: NumberedListItem[] = devotionsQuery.data.devotions.map((devotion) => ({
    key: devotion.id,
    title: devotion.title,
    href: `/devocoes/${encodeURIComponent(devotion.id)}`,
    description: devotion.summary,
    aside: <NatureBadge nature={devotion.nature} />,
  }))

  return (
    <div className="space-y-10">
      <header className="space-y-4">
        <h1 className="type-display text-foreground">Devoções</h1>
        <p className="type-body max-w-[640px] text-body">
          Guias para aprender a forma de uma oração, passo a passo.
        </p>
      </header>
      {items.length === 0 ? (
        <p className="type-title text-foreground">Nenhuma devoção ainda.</p>
      ) : (
        <NumberedList items={items} label="Devoções" />
      )}
    </div>
  )
}
