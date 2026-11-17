import { useQuery } from '@tanstack/react-query'
import { useEffect, useState } from 'react'
import { useLocation } from 'react-router'

import { FavoriteToggle } from '@/components/FavoriteToggle'
import { MarkdownBody } from '@/components/MarkdownBody'
import { NatureBadge } from '@/components/NatureBadge'
import { ReferenceList } from '@/components/ReferenceList'
import { fetchGlossary } from '@/lib/api'
import { markdownText, matches } from '@/lib/search'

export function GlossaryPage() {
  const [query, setQuery] = useState('')
  const glossaryQuery = useQuery({ queryKey: ['glossary'], queryFn: fetchGlossary })
  const { hash } = useLocation()
  const loaded = glossaryQuery.isSuccess

  // React Router does not scroll to anchors; do it once the terms are rendered.
  useEffect(() => {
    if (!loaded || !hash) {
      return
    }
    const target = document.getElementById(decodeURIComponent(hash.slice(1)))
    target?.scrollIntoView?.({ block: 'start' })
    target?.focus({ preventScroll: true })
  }, [loaded, hash])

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
            <div
              key={term.id}
              id={term.id}
              tabIndex={-1}
              className="space-y-2 px-5 py-4 outline-none focus-visible:ring-2 focus-visible:ring-ring"
            >
              <dt className="flex flex-wrap items-center gap-2 font-heading text-lg font-semibold">
                {term.term}
                <NatureBadge nature={term.editorial.nature} className="font-sans" />
                <FavoriteToggle kind="glossary" id={term.id} label={term.term} className="ml-auto" />
              </dt>
              <dd className="space-y-2">
                <MarkdownBody markdown={term.definitionMarkdown} className="space-y-2" />
                {term.editorial.references.length > 0 ? (
                  <details className="text-sm">
                    <summary className="cursor-pointer font-medium text-muted-foreground">
                      Referências
                    </summary>
                    <div className="pt-2">
                      <ReferenceList references={term.editorial.references} />
                    </div>
                  </details>
                ) : null}
              </dd>
            </div>
          ))}
        </dl>
      )}
    </section>
  )
}
