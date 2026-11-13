import { useParams } from 'react-router'

import { CatalogList } from '@/components/CatalogList'
import { CatalogQuery } from '@/components/CatalogQuery'
import { coursePath, findTrail } from '@/lib/catalog'

export function TrailPage() {
  const { trailId = '' } = useParams()

  return (
    <CatalogQuery>
      {(catalog) => {
        const trail = findTrail(catalog, trailId)
        if (!trail) {
          return (
            <p className="text-muted-foreground">Trilha não encontrada.</p>
          )
        }

        return (
          <CatalogList
            heading={trail.title}
            items={trail.courses}
            itemTo={(courseId) => coursePath(trail.id, courseId)}
          />
        )
      }}
    </CatalogQuery>
  )
}
