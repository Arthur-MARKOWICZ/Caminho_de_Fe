import { useQuery } from '@tanstack/react-query'

import { ErrorState } from '@/components/ErrorState'
import { NatureBadge } from '@/components/NatureBadge'
import { NumberedList, type NumberedListItem } from '@/components/NumberedList'
import { Skeleton } from '@/components/Skeleton'
import { useDocumentTitle } from '@/hooks/useDocumentTitle'
import { fetchSins } from '@/lib/api'

// SinsPage lists the capital sins in the order the API sends (the traditional one).
export function SinsPage() {
  const sinsQuery = useQuery({ queryKey: ['sins'], queryFn: fetchSins })
  useDocumentTitle('Pecados capitais')

  if (sinsQuery.isPending) {
    return <Skeleton label="Carregando os pecados capitais…" rows={5} />
  }
  if (sinsQuery.isError) {
    return (
      <ErrorState
        title="Não foi possível carregar os pecados capitais."
        error={sinsQuery.error}
        onRetry={() => void sinsQuery.refetch()}
      />
    )
  }

  const items: NumberedListItem[] = sinsQuery.data.sins.map((sin) => ({
    key: sin.id,
    title: sin.title,
    href: `/pecados-capitais/${encodeURIComponent(sin.id)}`,
    description: sin.summary,
    aside: <NatureBadge nature={sin.nature} />,
  }))

  return (
    <div className="space-y-10">
      <h1 className="type-display text-foreground">Pecados capitais</h1>
      {items.length === 0 ? (
        <p className="type-title text-foreground">Nenhum pecado capital ainda.</p>
      ) : (
        <NumberedList items={items} label="Pecados capitais" />
      )}
    </div>
  )
}
