import type { MouseEvent, ReactNode } from 'react'

import { EditorialBlock } from '@/components/EditorialBlock'
import { MarkdownBody } from '@/components/MarkdownBody'
import { NatureBadge } from '@/components/NatureBadge'
import type { Editorial } from '@/lib/api'
import { cn } from '@/lib/utils'

const SOURCES_ID = 'fontes'

type LessonArticleProps = {
  title: string
  bodyMarkdown: string
  editorial: Editorial
  // meta: metadata tags after the nature ("9 min", a category).
  meta?: string[]
  // numeral: shown in type-numeral before the title (the year of a
  // timeline event).
  numeral?: string
  // children: the end of the article, after the sources (actions).
  children?: ReactNode
  className?: string
}

// LessonArticle is the reading column shared by lessons, library entries and
// timeline events (DESIGN.md › Telas 5, 9 e 11): signal bar, one row of tags
// (nature · meta · "N fontes ↓"), the title once as h1, the numbered body and,
// at the end, the sources and revision data.
export function LessonArticle({
  title,
  bodyMarkdown,
  editorial,
  meta = [],
  numeral,
  children,
  className,
}: LessonArticleProps) {
  const sources = editorial.references.length

  function jumpToSources(event: MouseEvent<HTMLAnchorElement>) {
    const target = document.getElementById(SOURCES_ID)
    if (!target) {
      return
    }
    event.preventDefault()
    target.focus()
    target.scrollIntoView?.({ block: 'start' })
  }

  return (
    <article className={cn('max-w-[640px] space-y-10', className)}>
      <header className="space-y-4">
        <div aria-hidden="true" className="h-2.5 w-[120px] bg-primary" />
        <div className="flex flex-wrap items-center gap-2">
          <NatureBadge nature={editorial.nature} />
          {meta.map((item) => (
            <span
              key={item}
              className="type-label inline-flex items-center border-[1.5px] border-border px-2 py-[3px] text-muted-foreground"
            >
              {item}
            </span>
          ))}
          {sources > 0 ? (
            <a
              href={`#${SOURCES_ID}`}
              onClick={jumpToSources}
              className="type-label inline-flex items-center border-[1.5px] border-border px-2 py-[3px] text-muted-foreground hover:border-foreground hover:text-foreground"
            >
              {sources} {sources === 1 ? 'fonte' : 'fontes'}
              <span aria-hidden="true">&nbsp;↓</span>
            </a>
          ) : null}
        </div>
        {numeral ? (
          <p className="type-numeral pt-2 text-foreground">
            {numeral}
          </p>
        ) : null}
        <h1 className="type-headline text-foreground">
          {title}
        </h1>
      </header>
      <MarkdownBody markdown={bodyMarkdown} variant="article" omitTitle={title} />
      <EditorialBlock editorial={editorial} variant="details" sourcesId={SOURCES_ID} />
      {children}
    </article>
  )
}
