import { EditorialBlock } from '@/components/EditorialBlock'
import { MarkdownBody } from '@/components/MarkdownBody'
import { NatureBadge } from '@/components/NatureBadge'
import type { Editorial } from '@/lib/api'
import { versesClass } from '@/lib/prayer'

const SOURCES_ID = 'fontes'

type PrayerArticleProps = {
  title: string
  bodyMarkdown: string
  // latin and origin render their block only when they are not empty.
  latin?: string
  origin?: string
  editorial: Editorial
}

// PrayerArticle is the reading column of a prayer, shared by the prayer page
// and the admin preview: the text with its verses, then the Latin text, the
// origin and the sources, each only when present.
export function PrayerArticle({ title, bodyMarkdown, latin, origin, editorial }: PrayerArticleProps) {
  return (
    <article className="max-w-[640px] space-y-10">
      <header className="space-y-4">
        <div aria-hidden="true" className="h-2.5 w-[120px] bg-primary" />
        <div className="flex flex-wrap items-center gap-2">
          <NatureBadge nature={editorial.nature} />
        </div>
        <h1 className="type-headline text-foreground">{title}</h1>
      </header>
      <MarkdownBody markdown={bodyMarkdown} className={versesClass} />
      {latin ? (
        <section aria-labelledby="latin-heading" className="space-y-3 border-t-2 border-rule pt-4">
          <h2 id="latin-heading" className="type-section text-foreground">
            Em latim
          </h2>
          <p lang="la" className={`type-body text-body ${versesClass}`}>
            {latin}
          </p>
        </section>
      ) : null}
      {origin ? (
        <section aria-labelledby="origin-heading" className="space-y-3 border-t-2 border-rule pt-4">
          <h2 id="origin-heading" className="type-section text-foreground">
            Origem
          </h2>
          <MarkdownBody markdown={origin} />
        </section>
      ) : null}
      <EditorialBlock editorial={editorial} variant="details" sourcesId={SOURCES_ID} />
    </article>
  )
}
