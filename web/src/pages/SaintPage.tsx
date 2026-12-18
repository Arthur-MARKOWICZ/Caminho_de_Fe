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
import { fetchSaint, isNotFoundError, type Saint } from '@/lib/api'

const SOURCES_ID = 'fontes'

// SaintPage shows one saint as an object of study: epoch, what the saint is
// known for, patronage, the life (history), the tradition in a block of its
// own, the works and the associated prayer only described, then sources and
// "Para aprofundar". No favorite and no report button.
export function SaintPage() {
  const saintId = useParams().saintId ?? ''

  const saintQuery = useQuery({
    queryKey: ['saints', saintId],
    queryFn: () => fetchSaint(saintId),
    enabled: saintId !== '',
  })

  const notFound = isNotFoundError(saintQuery.error)
  useDocumentTitle(notFound ? 'Santo não encontrado' : saintQuery.data?.title, 'Santos')

  const backLink = (
    <Link
      to="/santos"
      className="type-ui inline-flex min-h-11 items-center font-bold text-foreground hover:underline"
    >
      <span aria-hidden="true">←&nbsp;</span>Voltar aos santos
    </Link>
  )
  const crumbs = (
    <Breadcrumbs
      items={[
        { label: 'Santos', href: '/santos' },
        { label: 'Santo', href: '' },
      ]}
    />
  )

  if (saintQuery.isPending) {
    return (
      <div className="space-y-6 lg:space-y-10">
        {crumbs}
        <Skeleton variant="article" label="Carregando o santo…" />
      </div>
    )
  }
  if (notFound) {
    return (
      <section className="space-y-4 border-t-2 border-rule pt-6">
        <h1 className="type-title text-foreground">Santo não encontrado.</h1>
        <p>{backLink}</p>
      </section>
    )
  }
  if (saintQuery.isError) {
    return (
      <div className="space-y-6">
        {crumbs}
        <ErrorState
          title="Não foi possível carregar o santo."
          error={saintQuery.error}
          onRetry={() => void saintQuery.refetch()}
        />
      </div>
    )
  }

  const saint = saintQuery.data
  return (
    <div className="space-y-6 lg:space-y-10">
      {crumbs}
      <div className="grid-12">
        <div className="col-span-12 lg:col-span-8 lg:col-start-5">
          <SaintArticle saint={saint} />
          <RelatedBlock items={saint.related} />
        </div>
      </div>
      <nav aria-label="Voltar" className="border-t-2 border-rule pt-4">
        {backLink}
      </nav>
    </div>
  )
}

function SaintArticle({ saint }: { saint: Saint }) {
  return (
    <article className="max-w-[640px] space-y-10">
      <header className="space-y-4">
        <div aria-hidden="true" className="h-2.5 w-[120px] bg-primary" />
        <div className="flex flex-wrap items-center gap-2">
          <NatureBadge nature={saint.editorial.nature} />
        </div>
        <h1 className="type-headline text-foreground">{saint.title}</h1>
        {saint.epoch ? <p className="type-label text-muted-foreground">{saint.epoch}</p> : null}
        <p className="type-title text-foreground">{saint.knownFor}</p>
        {saint.patronage.length > 0 ? (
          <section aria-labelledby="patronage-heading" className="space-y-2">
            <h2 id="patronage-heading" className="type-label text-muted-foreground">
              Patrono de
            </h2>
            <ul className="type-ui flex flex-wrap gap-x-4 gap-y-1 text-foreground">
              {saint.patronage.map((item) => (
                <li key={item}>{item}</li>
              ))}
            </ul>
          </section>
        ) : null}
      </header>
      <section aria-labelledby="life-heading" className="space-y-3">
        <h2 id="life-heading" className="type-section text-foreground">
          Vida
        </h2>
        <MarkdownBody markdown={saint.bodyMarkdown} />
      </section>
      {saint.tradition ? (
        <section aria-labelledby="tradition-heading" className="space-y-3 border-l-4 border-rule pl-4">
          <h2 id="tradition-heading" className="type-section text-foreground">
            Segundo a tradição
          </h2>
          <MarkdownBody markdown={saint.tradition} />
        </section>
      ) : null}
      {saint.works.length > 0 ? (
        <section aria-labelledby="works-heading" className="space-y-3 border-t-2 border-rule pt-4">
          <h2 id="works-heading" className="type-section text-foreground">
            Obras
          </h2>
          <ul className="space-y-3">
            {saint.works.map((work) => (
              <li key={work.title}>
                <span className="type-title block text-foreground">{work.title}</span>
                <span className="type-body text-body">{work.about}</span>
              </li>
            ))}
          </ul>
        </section>
      ) : null}
      {saint.prayer ? (
        <section aria-labelledby="prayer-heading" className="space-y-3 border-t-2 border-rule pt-4">
          <h2 id="prayer-heading" className="type-section text-foreground">
            Oração associada
          </h2>
          <p>
            <span className="type-title block text-foreground">{saint.prayer.name}</span>
            <span className="type-body text-body">{saint.prayer.about}</span>
          </p>
        </section>
      ) : null}
      <EditorialBlock editorial={saint.editorial} variant="details" sourcesId={SOURCES_ID} />
    </article>
  )
}
