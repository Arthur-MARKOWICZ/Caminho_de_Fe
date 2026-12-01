import { useQuery } from '@tanstack/react-query'
import { useEffect, useState, type ReactNode } from 'react'
import { useSearchParams } from 'react-router'

import { ErrorState } from '@/components/ErrorState'
import { NatureBadge } from '@/components/NatureBadge'
import { NumberedList, type NumberedListItem } from '@/components/NumberedList'
import { Skeleton } from '@/components/Skeleton'
import { useDocumentTitle } from '@/hooks/useDocumentTitle'
import { fetchLibrary, type Library } from '@/lib/api'
import { matches } from '@/lib/search'
import { cn } from '@/lib/utils'

const categoryParam = 'categoria'
const queryParam = 'q'

export function LibraryPage() {
  const libraryQuery = useQuery({ queryKey: ['library'], queryFn: fetchLibrary })
  useDocumentTitle('Biblioteca')

  if (libraryQuery.isPending) {
    return <Skeleton label="Carregando a biblioteca…" rows={5} />
  }
  if (libraryQuery.isError) {
    return (
      <ErrorState
        title="Não foi possível carregar a biblioteca."
        error={libraryQuery.error} onRetry={() => void libraryQuery.refetch()}
      />
    )
  }
  return <LibraryList library={libraryQuery.data} />
}

function LibraryList({ library }: { library: Library }) {
  const [searchParams, setSearchParams] = useSearchParams()
  // Filter state lives in the component so fast typing never reads a stale
  // URL; the URL only mirrors it, so going back from an entry restores it.
  const [requested, setCategory] = useState(() => searchParams.get(categoryParam) ?? '')
  const [query, setQuery] = useState(() => searchParams.get(queryParam) ?? '')
  const category = library.categories.some((c) => c.id === requested) ? requested : ''

  const search = filterSearch(category, query)
  useEffect(() => {
    setSearchParams(new URLSearchParams(search), { replace: true })
  }, [search, setSearchParams])

  const titles = new Map(library.categories.map((c) => [c.id, c.title]))
  const entries = library.entries.filter(
    (entry) =>
      (category === '' || entry.categoryId === category) &&
      matches(query, entry.title, entry.summary),
  )

  const items: NumberedListItem[] = entries.map((entry) => ({
    key: entry.id,
    title: entry.title,
    href: `/biblioteca/${encodeURIComponent(entry.id)}`,
    // The link carries the filter in its state so the entry's "Voltar"
    // returns to this same view.
    linkState: { librarySearch: search },
    description: entry.summary,
    // Every row names its editorial nature (DESIGN.md › Biblioteca); the
    // category is shown only when the list mixes categories.
    aside: (
      <div className="flex flex-col items-end gap-2">
        {category === '' ? (
          <span className="type-label text-muted-foreground">
            {titles.get(entry.categoryId) ?? entry.categoryId}
          </span>
        ) : null}
        <NatureBadge nature={entry.nature} />
      </div>
    ),
  }))

  return (
    <div className="space-y-10">
      <header className="space-y-8">
        <h1 className="type-display text-foreground">Biblioteca</h1>

        <label className="block max-w-[640px] space-y-2">
          <span className="type-label block text-muted-foreground">Buscar na biblioteca</span>
          <input
            type="search"
            value={query}
            onChange={(event) => setQuery(event.target.value)}
            placeholder="Título ou resumo"
            className="type-ui block w-full border-0 border-b-2 border-foreground bg-card px-3 py-3 text-foreground placeholder:text-muted-foreground focus:border-primary focus:outline-none"
          />
        </label>

        <div role="group" aria-label="Classificação temática" className="flex flex-wrap gap-2">
          <FilterTag pressed={category === ''} onClick={() => setCategory('')}>
            Todas
          </FilterTag>
          {library.categories.map((c) => (
            <FilterTag key={c.id} pressed={category === c.id} onClick={() => setCategory(c.id)}>
              {c.title}
            </FilterTag>
          ))}
        </div>
      </header>

      {entries.length === 0 ? (
        <p className="type-title text-foreground">Nada encontrado.</p>
      ) : (
        <NumberedList items={items} label="Verbetes" />
      )}
    </div>
  )
}

// FilterTag is a toggle tag (DESIGN.md › Tags): outlined in ink; pressed is
// filled in ink, so the state reads by form, not by color.
function FilterTag({
  pressed,
  onClick,
  children,
}: {
  pressed: boolean
  onClick: () => void
  children: ReactNode
}) {
  return (
    <button
      type="button"
      aria-pressed={pressed}
      onClick={onClick}
      className={cn(
        'type-label inline-flex min-h-11 items-center border-[1.5px] border-foreground px-3 py-2',
        pressed
          ? 'bg-foreground text-background'
          : 'text-foreground hover:underline',
      )}
    >
      {children}
    </button>
  )
}

function filterSearch(category: string, query: string): string {
  const params = new URLSearchParams()
  if (category !== '') {
    params.set(categoryParam, category)
  }
  if (query !== '') {
    params.set(queryParam, query)
  }
  return params.toString()
}
