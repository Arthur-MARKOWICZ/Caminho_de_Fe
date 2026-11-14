import { useParams } from 'react-router'

import { CatalogList } from '@/components/CatalogList'
import { CatalogQuery } from '@/components/CatalogQuery'
import {
  completedLessonSet,
  findCourse,
  findModule,
  findTrail,
  lessonPath,
  reviewLessonSet,
} from '@/lib/catalog'

export function ModulePage() {
  const { trailId = '', courseId = '', moduleId = '' } = useParams()

  return (
    <CatalogQuery>
      {(catalog, progress) => {
        const trail = findTrail(catalog, trailId)
        const course = trail ? findCourse(trail, courseId) : undefined
        const mod = course ? findModule(course, moduleId) : undefined
        if (!trail || !course || !mod) {
          return (
            <p className="text-muted-foreground">Módulo não encontrado.</p>
          )
        }

        return (
          <CatalogList
            heading={mod.title}
            items={mod.lessons}
            itemTo={(lessonId) =>
              lessonPath(trail.id, course.id, mod.id, lessonId)
            }
            completedIds={completedLessonSet(progress)}
            reviewIds={reviewLessonSet(progress)}
          />
        )
      }}
    </CatalogQuery>
  )
}
