import { NatureBadge } from '@/components/NatureBadge'
import { ReferenceList } from '@/components/ReferenceList'
import type { Editorial } from '@/lib/api'
import { formatEditorialDate } from '@/lib/editorial'

// EditorialBlock shows nature, revision data, and references of a content
// item. The editorial status is intentionally not shown to learners.
export function EditorialBlock({ editorial }: { editorial: Editorial }) {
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

  return (
    <section aria-label="Informações editoriais" className="space-y-3 text-sm">
      <NatureBadge nature={editorial.nature} />
      {facts.length > 0 ? (
        <dl className="flex flex-wrap gap-x-6 gap-y-1 text-muted-foreground">
          {facts.map(([label, value]) => (
            <div key={label} className="flex gap-1">
              <dt>{label}:</dt>
              <dd>{value}</dd>
            </div>
          ))}
        </dl>
      ) : null}
      {editorial.references.length > 0 ? (
        <div className="space-y-2">
          <h2 className="text-sm font-semibold">Referências</h2>
          <ReferenceList references={editorial.references} />
        </div>
      ) : null}
    </section>
  )
}
