import { useQuery } from '@tanstack/react-query'
import { useParams } from 'react-router'

import { Breadcrumbs } from '@/components/Breadcrumbs'
import { CatalogQuery } from '@/components/CatalogQuery'
import { NotFound } from '@/components/NotFound'
import { NumberedList, type NumberedListItem } from '@/components/NumberedList'
import { useDocumentTitle } from '@/hooks/useDocumentTitle'
import { fetchCatalog, type CatalogCourse, type CatalogTrail, type Progress } from '@/lib/api'
import {
  breadcrumbsFor,
  completedLessonSet,
  findCourse,
  findTrail,
  modulePath,
} from '@/lib/catalog'

// lessonCountLabel: "1 lição", "3 lições".
function lessonCountLabel(count: number): string {
  return count === 1 ? '1 lição' : `${count} lições`
}

// moduleListItems turns a course's modules into numbered rows with the lesson
// count and progress; the module of the last activity is marked as current.
function moduleListItems(
  trail: CatalogTrail,
  course: CatalogCourse,
  progress: Progress,
): NumberedListItem[] {
  const completed = completedLessonSet(progress)
  const last = progress.lastActivity
  return course.modules.map((mod) => {
    const current =
      last?.trailId === trail.id &&
      last.courseId === course.id &&
      last.moduleId === mod.id
    const count = lessonCountLabel(mod.lessons.length)
    return {
      key: mod.id,
      title: mod.title,
      href: modulePath(trail.id, course.id, mod.id),
      description: current ? `${count} · você está aqui` : count,
      progress: {
        completed: mod.lessons.filter((lesson) => completed.has(lesson.id)).length,
        total: mod.lessons.length,
      },
      status: current ? 'current' : undefined,
    }
  })
}

// CourseModuleList lists a course's modules. Shared by the course page and the
// trail page (a single-course trail shows its modules directly).
export function CourseModuleList({
  trail,
  course,
  progress,
}: {
  trail: CatalogTrail
  course: CatalogCourse
  progress: Progress
}) {
  return <NumberedList label="Módulos" items={moduleListItems(trail, course, progress)} />
}

export function CoursePage() {
  const { trailId = '', courseId = '' } = useParams()
  const { data: catalogData } = useQuery({ queryKey: ['catalog'], queryFn: fetchCatalog })
  const titleTrail = catalogData ? findTrail(catalogData, trailId) : undefined
  const titleCourse = titleTrail ? findCourse(titleTrail, courseId) : undefined
  // The context is the trail; a course named like its trail says "Curso"
  // instead, so its title differs from the trail page's. A missing course
  // gets its own title (the page's effect runs after NotFound's).
  const notFound = catalogData !== undefined && !titleCourse
  useDocumentTitle(
    notFound ? 'Curso não encontrado' : titleCourse?.title,
    notFound || !titleTrail || !titleCourse
      ? undefined
      : titleTrail.title !== titleCourse.title
        ? titleTrail.title
        : 'Curso',
  )

  return (
    <CatalogQuery>
      {(catalog, progress) => {
        const trail = findTrail(catalog, trailId)
        const course = trail ? findCourse(trail, courseId) : undefined
        if (!trail || !course) {
          return <NotFound />
        }

        return (
          <div className="space-y-10">
            <Breadcrumbs items={breadcrumbsFor(catalog, { trailId: trail.id, courseId: course.id })} />
            <h1 className="type-display text-foreground">{course.title}</h1>
            <CourseModuleList trail={trail} course={course} progress={progress} />
          </div>
        )
      }}
    </CatalogQuery>
  )
}
