import { useQuery } from '@tanstack/react-query'
import { useState } from 'react'

import { ErrorState } from '@/components/ErrorState'
import { NatureBadge } from '@/components/NatureBadge'
import { NumberedList, type NumberedListItem } from '@/components/NumberedList'
import { Skeleton } from '@/components/Skeleton'
import { useDocumentTitle } from '@/hooks/useDocumentTitle'
import { fetchSaints, type SaintList } from '@/lib/api'
import { matches } from '@/lib/search'

// SaintsPage lists the saints in the order the API sends (alphabetical), each
// with its summary, and narrows the list by name on the client.
export function SaintsPage() {
  const saintsQuery = useQuery({ queryKey: ['saints'], queryFn: fetchSaints })
  useDocumentTitle('Santos')

  if (saintsQuery.isPending) {
    return <Skeleton label="Carregando os santos…" rows={5} />
  }
  if (saintsQuery.isError) {
    return (
      <ErrorState
        title="Não foi possível carregar os santos."
        error={saintsQuery.error}
        onRetry={() => void saintsQuery.refetch()}
      />
    )
  }
  return <SaintsList data={saintsQuery.data} />
}

function SaintsList({ data }: { data: SaintList }) {
  const [query, setQuery] = useState('')
  const saints = data.saints.filter((saint) => matches(query, saint.title))

  const items: NumberedListItem[] = saints.map((saint) => ({
    key: saint.id,
    title: saint.title,
    href: `/santos/${encodeURIComponent(saint.id)}`,
    description: saint.summary,
    aside: <NatureBadge nature={saint.nature} />,
  }))

  return (
    <div className="space-y-10">
      <header className="space-y-8">
        <h1 className="type-display text-foreground">Santos</h1>
        {data.saints.length > 0 ? (
          <label className="block max-w-[640px] space-y-2">
            <span className="type-label block text-muted-foreground">Buscar pelo nome</span>
            <input
              type="search"
              value={query}
              onChange={(event) => setQuery(event.target.value)}
              placeholder="Nome do santo"
              className="type-ui block w-full border-0 border-b-2 border-foreground bg-card px-3 py-3 text-foreground placeholder:text-muted-foreground focus:border-primary focus:outline-none"
            />
          </label>
        ) : null}
      </header>
      {data.saints.length === 0 ? (
        <p className="type-title text-foreground">Nenhum santo ainda.</p>
      ) : items.length === 0 ? (
        <p className="type-title text-foreground">Nenhum santo encontrado.</p>
      ) : (
        <NumberedList items={items} label="Santos" />
      )}
    </div>
  )
}
