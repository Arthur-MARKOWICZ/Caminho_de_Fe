import { useQuery } from '@tanstack/react-query'
import { useEffect, useState } from 'react'
import { useLocation, useParams } from 'react-router'

import { ErrorState } from '@/components/ErrorState'
import { FavoriteToggle } from '@/components/FavoriteToggle'
import { MarkdownBody } from '@/components/MarkdownBody'
import { NotFound } from '@/components/NotFound'
import { NatureBadge } from '@/components/NatureBadge'
import { ReportProblem } from '@/components/ReportProblem'
import { ReferenceList } from '@/components/ReferenceList'
import { Skeleton } from '@/components/Skeleton'
import { useDocumentTitle } from '@/hooks/useDocumentTitle'
import { fetchGlossary, type Glossary, type GlossaryTerm } from '@/lib/api'
import { firstSentence, initialLetter, markdownText, matches } from '@/lib/search'
import { cn } from '@/lib/utils'

const alphabet = 'ABCDEFGHIJKLMNOPQRSTUVWXYZ'.split('')

function letterAnchor(letter: string): string {
  return letter === '#' ? 'letra-outros' : `letra-${letter.toLowerCase()}`
}

type LetterGroup = { letter: string; terms: GlossaryTerm[] }

// groupByLetter keeps the server's alphabetical order (accents ignored) and
// starts a new group whenever the initial letter changes.
function groupByLetter(terms: GlossaryTerm[]): LetterGroup[] {
  const groups: LetterGroup[] = []
  for (const term of terms) {
    const letter = initialLetter(term.term)
    const group = groups.find((g) => g.letter === letter)
    if (group) {
      group.terms.push(term)
    } else {
      groups.push({ letter, terms: [term] })
    }
  }
  return groups
}

export function GlossaryPage() {
  const glossaryQuery = useQuery({ queryKey: ['glossary'], queryFn: fetchGlossary })
  const { termId } = useParams()
  useDocumentTitle('Glossário')

  if (glossaryQuery.isPending) {
    return <Skeleton label="Carregando o glossário…" rows={5} />
  }
  if (glossaryQuery.isError) {
    return (
      <ErrorState
        title="Não foi possível carregar o glossário."
        error={glossaryQuery.error} onRetry={() => void glossaryQuery.refetch()}
      />
    )
  }
  if (termId !== undefined && !glossaryQuery.data.terms.some((term) => term.id === termId)) {
    return <NotFound />
  }
  return <GlossaryIndex glossary={glossaryQuery.data} />
}

function GlossaryIndex({ glossary }: { glossary: Glossary }) {
  const [query, setQuery] = useState('')
  const [open, setOpen] = useState<ReadonlySet<string>>(() => new Set())
  const { hash } = useLocation()
  const { termId } = useParams()
  // "/glossario/bispo" or the legacy "/glossario#bispo" name the focused term.
  const target = termId ?? decodeURIComponent(hash.slice(1))

  // The target term opens and clears a search that would hide it. Adjusted
  // while rendering, so the effect below already finds the expanded term in the DOM.
  const [handledTarget, setHandledTarget] = useState('')
  if (target !== handledTarget) {
    setHandledTarget(target)
    const id = target
    if (glossary.terms.some((term) => term.id === id)) {
      setOpen((prev) => new Set(prev).add(id))
      setQuery('')
    }
  }

  // React Router does not scroll to anchors; do it once the terms are rendered.
  useEffect(() => {
    if (!target) {
      return
    }
    const element = document.getElementById(target)
    element?.scrollIntoView?.({ block: 'start' })
    element?.focus({ preventScroll: true })
  }, [target])

  function toggle(id: string) {
    setOpen((prev) => {
      const next = new Set(prev)
      if (!next.delete(id)) {
        next.add(id)
      }
      return next
    })
  }

  const terms = glossary.terms.filter((term) =>
    matches(query, term.term, markdownText(term.definitionMarkdown)),
  )
  const groups = groupByLetter(terms)
  const present = new Set(groups.map((group) => group.letter))
  const letters = present.has('#') ? [...alphabet, '#'] : alphabet

  return (
    <div className="space-y-10">
      <header className="space-y-8">
        <h1 className="type-display text-foreground">Glossário</h1>

        <label className="block max-w-[640px] space-y-2">
          <span className="type-label block text-muted-foreground">Buscar no glossário</span>
          <input
            type="search"
            value={query}
            onChange={(event) => setQuery(event.target.value)}
            placeholder="Termo ou definição"
            className="type-ui block w-full border-0 border-b-2 border-foreground bg-card px-3 py-3 text-foreground placeholder:text-muted-foreground focus:border-primary focus:outline-none"
          />
        </label>

        <nav aria-label="Índice alfabético">
          <ol className="flex flex-wrap border-t-2 border-rule">
            {letters.map((letter) => (
              <li key={letter}>
                {present.has(letter) ? (
                  <a
                    href={`#${letterAnchor(letter)}`}
                    className="type-title flex min-h-11 min-w-11 items-center justify-center text-foreground no-underline hover:underline"
                  >
                    {letter}
                  </a>
                ) : (
                  <span
                    aria-hidden="true"
                    className="type-title flex min-h-11 min-w-11 items-center justify-center text-border"
                  >
                    {letter}
                  </span>
                )}
              </li>
            ))}
          </ol>
        </nav>
      </header>

      {groups.length === 0 ? (
        <p className="type-title text-foreground">Nada encontrado.</p>
      ) : (
        groups.map((group) => {
          const anchor = letterAnchor(group.letter)
          return (
            <section
              key={group.letter}
              id={anchor}
              tabIndex={-1}
              aria-labelledby={`${anchor}-titulo`}
              className="grid-12 scroll-mt-6 border-t-2 border-rule pt-4 outline-none"
            >
              <h2
                id={`${anchor}-titulo`}
                className="type-numeral col-span-12 text-foreground md:col-span-3"
              >
                {group.letter}
              </h2>
              <ul className="col-span-12 md:col-span-9">
                {group.terms.map((term) => (
                  <TermItem
                    key={term.id}
                    term={term}
                    open={open.has(term.id)}
                    onToggle={() => toggle(term.id)}
                  />
                ))}
              </ul>
            </section>
          )
        })
      )}
    </div>
  )
}

function TermItem({
  term,
  open,
  onToggle,
}: {
  term: GlossaryTerm
  open: boolean
  onToggle: () => void
}) {
  const panelId = `${term.id}-verbete`
  return (
    <li
      id={term.id}
      tabIndex={-1}
      className="scroll-mt-6 border-b border-border py-5 first:pt-0 focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-ring"
    >
      <div className="flex flex-wrap items-center gap-x-4 gap-y-2">
        <h3 className="type-section text-foreground">
          <button
            type="button"
            aria-expanded={open}
            aria-controls={open ? panelId : undefined}
            onClick={onToggle}
            className="inline-flex min-h-11 items-center gap-2 text-left hover:underline"
          >
            <span>{term.term}</span>
            <span
              aria-hidden="true"
              className={cn('inline-block text-muted-foreground', open && 'rotate-180')}
            >
              ▾
            </span>
          </button>
        </h3>
        <NatureBadge nature={term.editorial.nature} />
      </div>

      {open ? (
        <div id={panelId} className="mt-3 space-y-5">
          <MarkdownBody markdown={term.definitionMarkdown} />
          {term.editorial.references.length > 0 ? (
            <section aria-label={`Referências de ${term.term}`} className="max-w-[640px]">
              <h4 className="type-label mb-2 text-muted-foreground">Referências</h4>
              <ReferenceList references={term.editorial.references} />
            </section>
          ) : null}
          <div className="flex flex-wrap gap-x-6">
            <FavoriteToggle kind="glossary" id={term.id} label={term.term} />
            <ReportProblem kind="glossary" id={term.id} label={term.term} />
          </div>
        </div>
      ) : (
        <p className="type-body mt-1 max-w-[640px] text-body">
          {firstSentence(term.definitionMarkdown)}
        </p>
      )}
    </li>
  )
}
