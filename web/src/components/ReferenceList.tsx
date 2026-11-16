import type { Reference } from '@/lib/api'
import { groupReferences } from '@/lib/editorial'

// ReferenceList shows references grouped by kind in source hierarchy order.
export function ReferenceList({ references }: { references: Reference[] }) {
  return (
    <div className="space-y-2">
      {groupReferences(references).map((group) => (
        <div key={group.kind}>
          <p className="text-xs font-semibold uppercase tracking-wide text-muted-foreground">
            {group.label}
          </p>
          <ul className="list-none space-y-0.5 p-0">
            {group.references.map((ref, index) => (
              <li key={`${ref.citation}-${index}`}>
                {ref.url ? (
                  <a href={ref.url} target="_blank" rel="noopener noreferrer" className="underline">
                    {ref.citation}
                  </a>
                ) : (
                  ref.citation
                )}
              </li>
            ))}
          </ul>
        </div>
      ))}
    </div>
  )
}
