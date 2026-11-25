import { NatureBadge } from '@/components/NatureBadge'
import { ReferenceList } from '@/components/ReferenceList'
import type { Editorial } from '@/lib/api'
import { formatEditorialDate } from '@/lib/editorial'
import { cn } from '@/lib/utils'

type EditorialBlockProps = {
  editorial: Editorial
  // variant 'full' (default) shows nature, revision data and references
  // together. 'details' is the end of an article (DESIGN.md › Telas 5): the
  // nature is already a tag at the top, so it shows the "Fontes" and the
  // revision data only, and renders nothing when there is neither.
  variant?: 'full' | 'details'
  // id of the "Fontes" heading, the target of the "N fontes ↓" anchor.
  sourcesId?: string
  className?: string
}

// EditorialBlock shows nature, revision data, and references of a content
// item. The editorial status is intentionally not shown to learners.
export function EditorialBlock({
  editorial,
  variant = 'full',
  sourcesId,
  className,
}: EditorialBlockProps) {
  const facts: [string, string][] = []
  if (editorial.publishedOn) {
    facts.push(['Publicado em', formatEditorialDate(editorial.publishedOn)])
  }
  if (editorial.lastReviewedOn) {
    facts.push(['Revisado em', formatEditorialDate(editorial.lastReviewedOn)])
  }
  if (editorial.editor) {
    facts.push(['Responsável editorial', editorial.editor])
  }
  const hasReferences = editorial.references.length > 0

  if (variant === 'details' && !hasReferences && facts.length === 0) {
    return null
  }

  return (
    <section
      aria-label="Informações editoriais"
      className={cn('space-y-4', variant === 'details' && 'border-t-2 border-rule pt-4', className)}
    >
      {variant === 'full' ? <NatureBadge nature={editorial.nature} /> : null}
      {hasReferences ? (
        <div className="space-y-3">
          <h2
            id={sourcesId}
            tabIndex={sourcesId ? -1 : undefined}
            className={cn(
              'text-foreground',
              variant === 'details' ? 'type-section' : 'type-label',
            )}
          >
            {variant === 'details' ? 'Fontes' : 'Referências'}
          </h2>
          <ReferenceList references={editorial.references} />
        </div>
      ) : null}
      {facts.length > 0 ? (
        <dl className="type-ui flex flex-wrap gap-x-6 gap-y-1 text-muted-foreground">
          {facts.map(([label, value]) => (
            <div key={label} className="flex gap-1">
              <dt>{label}:</dt>
              <dd className="text-foreground">{value}</dd>
            </div>
          ))}
        </dl>
      ) : null}
    </section>
  )
}
