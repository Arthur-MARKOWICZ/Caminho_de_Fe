import { Link } from 'react-router'

import type { components } from '@/api/schema'

type RelatedItem = components['schemas']['RelatedItem']

const kindLabel: Record<RelatedItem['kind'], string> = {
  glossary: 'Glossário',
  library: 'Biblioteca',
  timeline: 'Linha do tempo',
  prayer: 'Oração',
  saint: 'Santo',
}

// RelatedBlock lists the content's related items in the order the API sends.
export function RelatedBlock({ items }: { items: RelatedItem[] }) {
  if (items.length === 0) return null
  return (
    <section aria-labelledby="related-heading" className="space-y-3 border-t-2 border-rule pt-4">
      <h2 id="related-heading" className="type-label text-muted-foreground">
        Para aprofundar
      </h2>
      <ul>
        {items.map((item) => (
          <li key={`${item.kind}/${item.id}`} className="py-2">
            <span className="type-label block text-muted-foreground">{kindLabel[item.kind]}</span>
            <Link to={item.path} className="type-title text-foreground hover:underline">
              {item.title}
            </Link>
          </li>
        ))}
      </ul>
    </section>
  )
}
