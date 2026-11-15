import { useQuery } from '@tanstack/react-query'
import { useState } from 'react'

import { MarkdownBody } from '@/components/MarkdownBody'
import { fetchGlossary } from '@/lib/api'
import { markdownText, matches } from '@/lib/search'

export function GlossaryPage() {
  const [query, setQuery] = useState('')
  const glossaryQuery = useQuery({ queryKey: ['glossary'], queryFn: fetchGlossary })

  if (glossaryQuery.isPending) {
    return <p className="text-muted-foreground">Carregando o glossário…</p>
  }
  if (glossaryQuery.isError) {
    return (
      <p className="text-destructive">
        Não foi possível carregar o glossário. Confirme que a API local está no ar.
      </p>
    )
  }

  const terms = glossaryQuery.data.terms.filter((term) =>
    matches(query, term.term, markdownText(term.definitionMarkdown)),
  )

  return (
    <section className="space-y-6">
      <h1 className="font-heading text-3xl font-semibold tracking-tight">
        Glossário
      </h1>

      <label className="block space-y-1">
        <span className="text-sm font-medium">Buscar no glossário</span>
        <input
          type="search"
          value={query}
          onChange={(event) => setQuery(event.target.value)}
          placeholder="Termo ou definição"
          className="w-full rounded-lg border bg-background px-3 py-2 outline-none focus-visible:ring-2 focus-visible:ring-ring"
        />
      </label>

      {terms.length === 0 ? (
        <p className="text-muted-foreground">Nada encontrado.</p>
      ) : (
        <dl className="divide-y rounded-xl border">
          {terms.map((term) => (
            <div key={term.id} id={term.id} className="space-y-2 px-5 py-4">
              <dt className="font-heading text-lg font-semibold">{term.term}</dt>
              <dd>
                <MarkdownBody markdown={term.definitionMarkdown} className="space-y-2" />
              </dd>
            </div>
          ))}
        </dl>
      )}
    </section>
  )
}
