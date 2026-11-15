import { useQuery } from '@tanstack/react-query'
import { useEffect, useState, type ReactNode } from 'react'
import { Link, useSearchParams } from 'react-router'

import { Card, CardHeader, CardTitle } from '@/components/ui/card'
import { fetchLibrary, type Library } from '@/lib/api'
import { matches } from '@/lib/search'
import { cn } from '@/lib/utils'

const categoryParam = 'categoria'
const queryParam = 'q'

export function LibraryPage() {
  const libraryQuery = useQuery({ queryKey: ['library'], queryFn: fetchLibrary })

  if (libraryQuery.isPending) {
    return <p className="text-muted-foreground">Carregando a biblioteca…</p>
  }
  if (libraryQuery.isError) {
    return (
      <p className="text-destructive">
        Não foi possível carregar a biblioteca. Confirme que a API local está no ar.
      </p>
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

  return (
    <section className="space-y-6">
      <h1 className="font-heading text-3xl font-semibold tracking-tight">
        Biblioteca
      </h1>

      <div className="space-y-4">
        <div role="group" aria-label="Categorias" className="flex flex-wrap gap-2">
          <FilterButton pressed={category === ''} onClick={() => setCategory('')}>
            Todas
          </FilterButton>
          {library.categories.map((c) => (
            <FilterButton
              key={c.id}
              pressed={category === c.id}
              onClick={() => setCategory(c.id)}
            >
              {c.title}
            </FilterButton>
          ))}
        </div>

        <label className="block space-y-1">
          <span className="text-sm font-medium">Buscar na biblioteca</span>
          <input
            type="search"
            value={query}
            onChange={(event) => setQuery(event.target.value)}
            placeholder="Título ou resumo"
            className="w-full rounded-lg border bg-background px-3 py-2 outline-none focus-visible:ring-2 focus-visible:ring-ring"
          />
        </label>
      </div>

      {entries.length === 0 ? (
        <p className="text-muted-foreground">Nada encontrado.</p>
      ) : (
        <ul className="space-y-3">
          {entries.map((entry) => (
            <li key={entry.id}>
              <Link
                to={`/biblioteca/${encodeURIComponent(entry.id)}`}
                state={{ librarySearch: search }}
                className="block text-inherit no-underline"
              >
                <Card className="transition-colors hover:bg-accent/50">
                  <CardHeader className="space-y-1">
                    <p className="text-sm font-medium text-muted-foreground">
                      {titles.get(entry.categoryId) ?? entry.categoryId}
                    </p>
                    <CardTitle className="font-heading text-lg">{entry.title}</CardTitle>
                    <p className="text-sm text-foreground/80">{entry.summary}</p>
                  </CardHeader>
                </Card>
              </Link>
            </li>
          ))}
        </ul>
      )}
    </section>
  )
}

function FilterButton({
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
        'rounded-full border px-3 py-1 text-sm font-medium transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring',
        pressed ? 'bg-primary text-primary-foreground' : 'hover:bg-accent/50',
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
