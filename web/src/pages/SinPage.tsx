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
import { fetchSin, isNotFoundError, type Sin } from '@/lib/api'

const SOURCES_ID = 'fontes'

// SinPage shows one capital sin as study material: the teaching (explanation,
// temptation note, opposed virtue) and, apart and labelled, the practical
// suggestions. Nothing is tracked: no checkbox, favorite or report.
export function SinPage() {
  const sinId = useParams().sinId ?? ''

  const sinQuery = useQuery({
    queryKey: ['sins', sinId],
    queryFn: () => fetchSin(sinId),
    enabled: sinId !== '',
  })

  const notFound = isNotFoundError(sinQuery.error)
  useDocumentTitle(notFound ? 'Pecado capital não encontrado' : sinQuery.data?.title, 'Pecados capitais')

  const backLink = (
    <Link
      to="/pecados-capitais"
      className="type-ui inline-flex min-h-11 items-center font-bold text-foreground hover:underline"
    >
      <span aria-hidden="true">←&nbsp;</span>Voltar aos pecados capitais
    </Link>
  )
  const crumbs = (
    <Breadcrumbs
      items={[
        { label: 'Pecados capitais', href: '/pecados-capitais' },
        { label: 'Pecado capital', href: '' },
      ]}
    />
  )

  if (sinQuery.isPending) {
    return (
      <div className="space-y-6 lg:space-y-10">
        {crumbs}
        <Skeleton variant="article" label="Carregando o pecado capital…" />
      </div>
    )
  }
  if (notFound) {
    return (
      <section className="space-y-4 border-t-2 border-rule pt-6">
        <h1 className="type-title text-foreground">Pecado capital não encontrado.</h1>
        <p>{backLink}</p>
      </section>
    )
  }
  if (sinQuery.isError) {
    return (
      <div className="space-y-6">
        {crumbs}
        <ErrorState
          title="Não foi possível carregar o pecado capital."
          error={sinQuery.error}
          onRetry={() => void sinQuery.refetch()}
        />
      </div>
    )
  }

  const sin = sinQuery.data
  return (
    <div className="space-y-6 lg:space-y-10">
      {crumbs}
      <div className="grid-12">
        <div className="col-span-12 lg:col-span-8 lg:col-start-5">
          <SinArticle sin={sin} />
          <RelatedBlock items={sin.related} />
        </div>
      </div>
      <nav aria-label="Voltar" className="border-t-2 border-rule pt-4">
        {backLink}
      </nav>
    </div>
  )
}

function SinArticle({ sin }: { sin: Sin }) {
  const suggestions = [
    { title: 'No dia a dia', items: sin.dailyLife },
    { title: 'Como combater', items: sin.steps },
    { title: 'Exame de consciência', items: sin.examination },
  ]
  return (
    <article className="max-w-[640px] space-y-10">
      <header className="space-y-4">
        <div aria-hidden="true" className="h-2.5 w-[120px] bg-primary" />
        <div className="flex flex-wrap items-center gap-2">
          <NatureBadge nature={sin.editorial.nature} />
        </div>
        <h1 className="type-headline text-foreground">{sin.title}</h1>
        <p className="type-title text-foreground">{sin.summary}</p>
      </header>
      <section aria-labelledby="what-heading" className="space-y-3">
        <h2 id="what-heading" className="type-section text-foreground">
          O que é
        </h2>
        <MarkdownBody markdown={sin.bodyMarkdown} />
      </section>
      <section aria-labelledby="temptation-heading" className="space-y-3 border-l-4 border-rule pl-4">
        <h2 id="temptation-heading" className="type-section text-foreground">
          Tentação não é pecado
        </h2>
        <p className="type-body text-body">{sin.temptation}</p>
      </section>
      <section aria-labelledby="virtue-heading" className="space-y-3 border-t-2 border-rule pt-4">
        <h2 id="virtue-heading" className="type-section text-foreground">
          Virtude oposta
        </h2>
        <p>
          <span className="type-title block text-foreground">{sin.virtue.name}</span>
          <span className="type-body text-body">{sin.virtue.about}</span>
        </p>
      </section>
      <section aria-labelledby="suggestions-heading" className="space-y-6 border-t-2 border-rule pt-4">
        <div className="space-y-2">
          <h2 id="suggestions-heading" className="type-section text-foreground">
            Sugestões práticas
          </h2>
          <p className="type-ui text-muted-foreground">São ajudas para a vida diária, não doutrina.</p>
        </div>
        {suggestions.map((group) => (
          <div key={group.title} className="space-y-3">
            <h3 className="type-title text-foreground">{group.title}</h3>
            <ul className="type-body list-disc space-y-2 pl-5 text-body">
              {group.items.map((item) => (
                <li key={item}>{item}</li>
              ))}
            </ul>
          </div>
        ))}
      </section>
      <EditorialBlock editorial={sin.editorial} variant="details" sourcesId={SOURCES_ID} />
    </article>
  )
}
