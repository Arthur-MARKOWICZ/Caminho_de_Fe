import { useQuery } from '@tanstack/react-query'
import { Link, useParams } from 'react-router'

import { Breadcrumbs } from '@/components/Breadcrumbs'
import { DevotionGuide } from '@/components/DevotionGuide'
import { EditorialBlock } from '@/components/EditorialBlock'
import { ErrorState } from '@/components/ErrorState'
import { MarkdownBody } from '@/components/MarkdownBody'
import { NatureBadge } from '@/components/NatureBadge'
import { Skeleton } from '@/components/Skeleton'
import { useDocumentTitle } from '@/hooks/useDocumentTitle'
import { fetchDevotion, isNotFoundError } from '@/lib/api'

const SOURCES_ID = 'fontes'

// DevotionPage shows one devotion as study material: the guide that walks the
// form of the prayer step by step, the explanation, then the sources ("Para
// aprofundar"). No favorite, no report button, no XP and nothing saved.
export function DevotionPage() {
  const devotionId = useParams().devotionId ?? ''

  const devotionQuery = useQuery({
    queryKey: ['devotions', devotionId],
    queryFn: () => fetchDevotion(devotionId),
    enabled: devotionId !== '',
  })

  const notFound = isNotFoundError(devotionQuery.error)
  useDocumentTitle(notFound ? 'Devoção não encontrada' : devotionQuery.data?.title, 'Devoções')

  const backLink = (
    <Link
      to="/devocoes"
      className="type-ui inline-flex min-h-11 items-center font-bold text-foreground hover:underline"
    >
      <span aria-hidden="true">←&nbsp;</span>Voltar às devoções
    </Link>
  )
  const crumbs = (
    <Breadcrumbs
      items={[
        { label: 'Devoções', href: '/devocoes' },
        { label: 'Devoção', href: '' },
      ]}
    />
  )

  if (devotionQuery.isPending) {
    return (
      <div className="space-y-6 lg:space-y-10">
        {crumbs}
        <Skeleton variant="article" label="Carregando a devoção…" />
      </div>
    )
  }
  if (notFound) {
    return (
      <section className="space-y-4 border-t-2 border-rule pt-6">
        <h1 className="type-title text-foreground">Devoção não encontrada.</h1>
        <p>{backLink}</p>
      </section>
    )
  }
  if (devotionQuery.isError) {
    return (
      <div className="space-y-6">
        {crumbs}
        <ErrorState
          title="Não foi possível carregar a devoção."
          error={devotionQuery.error}
          onRetry={() => void devotionQuery.refetch()}
        />
      </div>
    )
  }

  const devotion = devotionQuery.data
  return (
    <div className="space-y-6 lg:space-y-10">
      {crumbs}
      <div className="grid-12">
        <div className="col-span-12 lg:col-span-8 lg:col-start-5">
          <article className="max-w-[640px] space-y-10">
            <header className="space-y-4">
              <div aria-hidden="true" className="h-2.5 w-[120px] bg-primary" />
              <div className="flex flex-wrap items-center gap-2">
                <NatureBadge nature={devotion.editorial.nature} />
              </div>
              <h1 className="type-headline text-foreground">{devotion.title}</h1>
              <p className="type-title text-foreground">{devotion.summary}</p>
            </header>
            <MarkdownBody markdown={devotion.bodyMarkdown} />
            <DevotionGuide devotion={devotion} />
            <EditorialBlock editorial={devotion.editorial} variant="details" sourcesId={SOURCES_ID} />
          </article>
        </div>
      </div>
      <nav aria-label="Voltar" className="border-t-2 border-rule pt-4">
        {backLink}
      </nav>
    </div>
  )
}
