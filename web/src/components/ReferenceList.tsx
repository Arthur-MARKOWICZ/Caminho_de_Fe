import type { Reference } from '@/lib/api'
import { groupReferences } from '@/lib/editorial'

// ReferenceList shows references grouped by kind in source hierarchy order
// (DESIGN.md › Referências). Links open in a new tab, marked with "↗".
export function ReferenceList({ references }: { references: Reference[] }) {
  return (
    <div className="space-y-4">
      {groupReferences(references).map((group) => (
        <div key={group.kind} className="space-y-1.5">
          <p className="type-label text-muted-foreground">{group.label}</p>
          <ul className="list-none space-y-1.5 p-0">
            {group.references.map((ref, index) => (
              <li
                key={`${ref.citation}-${index}`}
                className="font-sans text-[0.8125rem] leading-snug text-muted-foreground"
              >
                {ref.url ? (
                  <a
                    href={ref.url}
                    target="_blank"
                    rel="noopener noreferrer"
                    className="text-foreground underline decoration-1 underline-offset-2 hover:decoration-2"
                  >
                    {ref.citation}
                    <span aria-hidden="true"> ↗</span>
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
