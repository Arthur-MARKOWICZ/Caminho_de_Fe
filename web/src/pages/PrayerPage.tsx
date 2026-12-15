import { useQuery } from '@tanstack/react-query'
import { Link, useParams } from 'react-router'

import { Breadcrumbs } from '@/components/Breadcrumbs'
import { ErrorState } from '@/components/ErrorState'
import { PrayerArticle } from '@/components/PrayerArticle'
import { RelatedBlock } from '@/components/RelatedBlock'
import { Skeleton } from '@/components/Skeleton'
import { useDocumentTitle } from '@/hooks/useDocumentTitle'
import { fetchPrayer, isNotFoundError } from '@/lib/api'

// PrayerPage shows one prayer as an object of study: the text with its verses,
// the Latin text and the origin only when the prayer has them, then sources
// and "Para aprofundar". No favorite and no report button (issue 74 and a
// follow-up own those).
export function PrayerPage() {
  const prayerId = useParams().prayerId ?? ''

  const prayerQuery = useQuery({
    queryKey: ['prayers', prayerId],
    queryFn: () => fetchPrayer(prayerId),
    enabled: prayerId !== '',
  })

  const notFound = isNotFoundError(prayerQuery.error)
  useDocumentTitle(notFound ? 'Oração não encontrada' : prayerQuery.data?.title, 'Orações')

  const backLink = (
    <Link
      to="/oracoes"
      className="type-ui inline-flex min-h-11 items-center font-bold text-foreground hover:underline"
    >
      <span aria-hidden="true">←&nbsp;</span>Voltar às orações
    </Link>
  )
  const crumbs = (
    <Breadcrumbs
      items={[
        { label: 'Orações', href: '/oracoes' },
        { label: 'Oração', href: '' },
      ]}
    />
  )

  if (prayerQuery.isPending) {
    return (
      <div className="space-y-6 lg:space-y-10">
        {crumbs}
        <Skeleton variant="article" label="Carregando a oração…" />
      </div>
    )
  }
  if (notFound) {
    return (
      <section className="space-y-4 border-t-2 border-rule pt-6">
        <h1 className="type-title text-foreground">Oração não encontrada.</h1>
        <p>{backLink}</p>
      </section>
    )
  }
  if (prayerQuery.isError) {
    return (
      <div className="space-y-6">
        {crumbs}
        <ErrorState
          title="Não foi possível carregar a oração."
          error={prayerQuery.error}
          onRetry={() => void prayerQuery.refetch()}
        />
      </div>
    )
  }

  const prayer = prayerQuery.data
  return (
    <div className="space-y-6 lg:space-y-10">
      {crumbs}
      <div className="grid-12">
        <div className="col-span-12 lg:col-span-8 lg:col-start-5">
          <PrayerArticle
            title={prayer.title}
            bodyMarkdown={prayer.bodyMarkdown}
            latin={prayer.latin}
            origin={prayer.origin}
            editorial={prayer.editorial}
          />
          <RelatedBlock items={prayer.related} />
        </div>
      </div>
      <nav aria-label="Voltar" className="border-t-2 border-rule pt-4">
        {backLink}
      </nav>
    </div>
  )
}
