import { useParams } from 'react-router'

import { CatalogList } from '@/components/CatalogList'
import { CatalogQuery } from '@/components/CatalogQuery'
import { courseFraction, coursePath, findTrail } from '@/lib/catalog'

export function TrailPage() {
  const { trailId = '' } = useParams()

  return (
    <CatalogQuery>
      {(catalog, progress) => {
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
            fractionOf={(courseId) =>
              courseFraction(progress, trail.id, courseId)
            }
          />
        )
      }}
    </CatalogQuery>
  )
}
