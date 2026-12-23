import { useQuery } from '@tanstack/react-query'
import { Link, useParams } from 'react-router'

import { Breadcrumbs } from '@/components/Breadcrumbs'
import { EditorialBlock } from '@/components/EditorialBlock'
import { ErrorState } from '@/components/ErrorState'
import { MarkdownBody } from '@/components/MarkdownBody'
import { NatureBadge } from '@/components/NatureBadge'
import { RelatedBlock } from '@/components/RelatedBlock'
import { Skeleton } from '@/components/Skeleton'
import { useDocumentTitle } from '@/hooks/useDocumentTitle'
import { fetchVirtue, isNotFoundError, type Virtue } from '@/lib/api'

const SOURCES_ID = 'fontes'

// VirtuePage shows the Church's teaching first and, apart from it, the
// practical suggestions. Nothing is marked, favorited or reported.
export function VirtuePage() {
  const virtueId = useParams().virtueId ?? ''

  const virtueQuery = useQuery({
    queryKey: ['virtues', virtueId],
    queryFn: () => fetchVirtue(virtueId),
    enabled: virtueId !== '',
  })

  const notFound = isNotFoundError(virtueQuery.error)
  useDocumentTitle(notFound ? 'Virtude não encontrada' : virtueQuery.data?.title, 'Virtudes')

  const backLink = (
    <Link to="/virtudes" className="type-ui inline-flex min-h-11 items-center font-bold text-foreground hover:underline">
      <span aria-hidden="true">←&nbsp;</span>Voltar às virtudes
    </Link>
  )
  const crumbs = (
    <Breadcrumbs
      items={[
        { label: 'Virtudes', href: '/virtudes' },
        { label: 'Virtude', href: '' },
      ]}
    />
  )

  if (virtueQuery.isPending) {
    return (
      <div className="space-y-6 lg:space-y-10">
        {crumbs}
        <Skeleton variant="article" label="Carregando a virtude…" />
      </div>
    )
  }
  if (notFound) {
    return (
      <section className="space-y-4 border-t-2 border-rule pt-6">
        <h1 className="type-title text-foreground">Virtude não encontrada.</h1>
        <p>{backLink}</p>
      </section>
    )
  }
  if (virtueQuery.isError) {
    return (
      <div className="space-y-6">
        {crumbs}
        <ErrorState
          title="Não foi possível carregar a virtude."
          error={virtueQuery.error}
          onRetry={() => void virtueQuery.refetch()}
        />
      </div>
    )
  }

  const virtue = virtueQuery.data
  return (
    <div className="space-y-6 lg:space-y-10">
      {crumbs}
      <div className="grid-12">
        <div className="col-span-12 lg:col-span-8 lg:col-start-5">
          <VirtueArticle virtue={virtue} />
          <RelatedBlock items={virtue.related} />
        </div>
      </div>
      <nav aria-label="Voltar" className="border-t-2 border-rule pt-4">
        {backLink}
      </nav>
    </div>
  )
}

function VirtueArticle({ virtue }: { virtue: Virtue }) {
  const { opposites } = virtue
  return (
    <article className="max-w-[640px] space-y-10">
      <header className="space-y-4">
        <div aria-hidden="true" className="h-2.5 w-[120px] bg-primary" />
        <NatureBadge nature={virtue.editorial.nature} />
        <h1 className="type-headline text-foreground">{virtue.title}</h1>
        <p className="type-title text-foreground">{virtue.summary}</p>
      </header>
      <MarkdownBody markdown={virtue.bodyMarkdown} />
      <section aria-labelledby="practice-heading" className="space-y-6 border-t-2 border-rule pt-4">
        <h2 id="practice-heading" className="type-section text-foreground">
          Sugestões práticas
        </h2>
        <dl className="space-y-3">
          {virtue.practices.map((practice) => (
            <div key={`${practice.area}:${practice.example}`}>
              <dt className="type-title text-foreground">{practice.area}</dt>
              <dd className="type-body text-body">{practice.example}</dd>
            </div>
          ))}
        </dl>
        {opposites ? (
          <div className="space-y-3">
            <h3 className="type-label text-muted-foreground">O que se opõe</h3>
            <dl className="space-y-3">
              <div>
                <dt className="type-title text-foreground">Por falta</dt>
                <dd className="type-body text-body">{opposites.lack}</dd>
              </div>
              {opposites.excess ? (
                <div>
                  <dt className="type-title text-foreground">Por excesso</dt>
                  <dd className="type-body text-body">{opposites.excess}</dd>
                </div>
              ) : null}
            </dl>
          </div>
        ) : null}
        <div className="space-y-2">
          <h3 className="type-label text-muted-foreground">Propósito da semana</h3>
          <p className="type-body text-body">{virtue.purpose}</p>
        </div>
        <div className="space-y-2">
          <h3 className="type-label text-muted-foreground">Exame de consciência</h3>
          <ul className="type-body list-disc space-y-1 pl-5 text-body">
            {virtue.examination.map((question) => (
              <li key={question}>{question}</li>
            ))}
          </ul>
        </div>
      </section>
      <EditorialBlock editorial={virtue.editorial} variant="details" sourcesId={SOURCES_ID} />
    </article>
  )
}
