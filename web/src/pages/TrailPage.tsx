import { useQuery } from '@tanstack/react-query'
import { useParams } from 'react-router'

import { Breadcrumbs } from '@/components/Breadcrumbs'
import { CatalogQuery } from '@/components/CatalogQuery'
import { NotFound } from '@/components/NotFound'
import { NumberedList } from '@/components/NumberedList'
import { useDocumentTitle } from '@/hooks/useDocumentTitle'
import { fetchCatalog } from '@/lib/api'
import {
  breadcrumbsFor,
  completedLessonSet,
  courseLinkPath,
  findTrail,
  lessonNumberLabel,
  trailHasSingleCourse,
} from '@/lib/catalog'
import { CourseModuleList } from '@/pages/CoursePage'

function countLabel(count: number, one: string, many: string): string {
  return `${count} ${count === 1 ? one : many}`
}

export function TrailPage() {
  const { trailId = '' } = useParams()
  const { data: catalogData } = useQuery({ queryKey: ['catalog'], queryFn: fetchCatalog })
  const titleTrail = catalogData ? findTrail(catalogData, trailId) : undefined
  // The page's own title wins over NotFound's (the parent effect runs last).
  useDocumentTitle(catalogData && !titleTrail ? 'Trilha não encontrada' : titleTrail?.title)

  return (
    <CatalogQuery>
      {(catalog, progress) => {
        const trail = findTrail(catalog, trailId)
        if (!trail) {
          return <NotFound />
        }

        const position = catalog.trails.indexOf(trail) + 1
        const modules = trail.courses.flatMap((course) => course.modules)
        const lessons = modules.flatMap((mod) => mod.lessons)
        const completed = completedLessonSet(progress)
        const single = trailHasSingleCourse(trail)
        const last = progress.lastActivity

        return (
          <div className="space-y-10">
            <Breadcrumbs items={breadcrumbsFor(catalog, { trailId: trail.id })} />
            <header className="grid grid-cols-[auto_minmax(0,1fr)] items-start gap-x-5 md:gap-x-8">
              <p aria-hidden="true" className="type-numeral text-foreground">
                {lessonNumberLabel(position)}
              </p>
              <div className="min-w-0 space-y-4">
                <h1 className="type-display text-foreground">{trail.title}</h1>
                <p className="type-lead text-body">
                  {single
                    ? countLabel(modules.length, 'módulo', 'módulos')
                    : countLabel(trail.courses.length, 'curso', 'cursos')}{' '}
                  · {countLabel(lessons.length, 'lição', 'lições')}.
                </p>
              </div>
            </header>
            {single ? (
              <CourseModuleList trail={trail} course={trail.courses[0]} progress={progress} />
            ) : (
              <NumberedList
                label="Cursos"
                items={trail.courses.map((course) => {
                  const courseLessons = course.modules.flatMap((mod) => mod.lessons)
                  const current =
                    last?.trailId === trail.id && last.courseId === course.id
                  return {
                    key: course.id,
                    title: course.title,
                    href: courseLinkPath(trail, course.id),
                    description: countLabel(course.modules.length, 'módulo', 'módulos'),
                    progress: {
                      completed: courseLessons.filter((lesson) => completed.has(lesson.id))
                        .length,
                      total: courseLessons.length,
                    },
                    status: current ? 'current' : undefined,
                  }
                })}
              />
            )}
          </div>
        )
      }}
    </CatalogQuery>
  )
}
