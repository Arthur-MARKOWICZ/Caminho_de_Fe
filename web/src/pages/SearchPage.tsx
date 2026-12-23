import { useQuery } from '@tanstack/react-query'
import { Link, useSearchParams } from 'react-router'

import { ErrorState } from '@/components/ErrorState'
import { Skeleton } from '@/components/Skeleton'
import { useDocumentTitle } from '@/hooks/useDocumentTitle'
import { fetchSearch, type SearchResultKind } from '@/lib/api'

const MIN_QUERY = 2

const kindLabel: Record<SearchResultKind, string> = {
  lesson: 'Lição',
  library: 'Biblioteca',
  glossary: 'Glossário',
  timeline: 'Linha do tempo',
  prayer: 'Oração',
  saint: 'Santo',
  sin: 'Pecado capital',
}

export function SearchPage() {
  const [params] = useSearchParams()
  const q = (params.get('q') ?? '').trim()
  const tooShort = [...q].length < MIN_QUERY
  useDocumentTitle(q === '' ? 'Busca' : `Busca: ${q}`)
  const query = useQuery({
    queryKey: ['search', q],
    queryFn: () => fetchSearch(q),
    enabled: !tooShort,
  })

  return (
    <div className="space-y-8">
      <h1 className="type-display text-foreground">Busca</h1>
      {tooShort ? (
        <p className="type-body text-body">Digite ao menos {MIN_QUERY} caracteres para buscar.</p>
      ) : query.isPending ? (
        <Skeleton label="Buscando…" variant="list" rows={4} />
      ) : query.isError ? (
        <ErrorState
          title="Não foi possível fazer a busca."
          error={query.error}
          onRetry={() => void query.refetch()}
        />
      ) : query.data.results.length === 0 ? (
        <p className="type-title text-foreground">Nada encontrado para “{q}”.</p>
      ) : (
        <>
          <p className="type-ui text-muted-foreground" role="status">
            {query.data.total > query.data.results.length
              ? `${query.data.total} resultados; mostrando os ${query.data.results.length} primeiros.`
              : query.data.total === 1
                ? '1 resultado.'
                : `${query.data.total} resultados.`}
          </p>
          <ul aria-label="Resultados" className="border-t-2 border-rule">
            {query.data.results.map((r) => (
              <li key={`${r.kind}/${r.id}`} className="space-y-1 border-b border-border py-4">
                <span className="type-label block text-muted-foreground">{kindLabel[r.kind]}</span>
                <Link to={r.path} className="type-title text-foreground hover:underline">
                  {r.title}
                </Link>
                <p className="type-body max-w-[640px] text-body">{r.snippet}</p>
              </li>
            ))}
          </ul>
        </>
      )}
    </div>
  )
}
