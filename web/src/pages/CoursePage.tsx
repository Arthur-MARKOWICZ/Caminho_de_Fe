import { useParams } from 'react-router'

import { CatalogList } from '@/components/CatalogList'
import { CatalogQuery } from '@/components/CatalogQuery'
import { findCourse, findTrail, modulePath } from '@/lib/catalog'

export function CoursePage() {
  const { trailId = '', courseId = '' } = useParams()

  return (
    <CatalogQuery>
      {(catalog) => {
        const trail = findTrail(catalog, trailId)
        const course = trail ? findCourse(trail, courseId) : undefined
        if (!trail || !course) {
          return <p className="text-muted-foreground">Curso não encontrado.</p>
        }

        return (
          <CatalogList
            heading={course.title}
            items={course.modules}
            itemTo={(moduleId) => modulePath(trail.id, course.id, moduleId)}
          />
        )
      }}
    </CatalogQuery>
  )
}
