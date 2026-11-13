import type {
  ActivityPath,
  Catalog,
  CatalogCourse,
  CatalogModule,
  CatalogTrail,
  Progress,
} from '@/lib/api'

export function findTrail(
  catalog: Catalog,
  trailId: string,
): CatalogTrail | undefined {
  return catalog.trails.find((trail) => trail.id === trailId)
}

export function findCourse(
  trail: CatalogTrail,
  courseId: string,
): CatalogCourse | undefined {
  return trail.courses.find((course) => course.id === courseId)
}

export function findModule(
  course: CatalogCourse,
  moduleId: string,
): CatalogModule | undefined {
  return course.modules.find((mod) => mod.id === moduleId)
}

export function isLessonListed(
  catalog: Catalog,
  path: {
    trailId: string
    courseId: string
    moduleId: string
    lessonId: string
  },
): boolean {
  const trail = findTrail(catalog, path.trailId)
  if (!trail) {
    return false
  }
  const course = findCourse(trail, path.courseId)
  if (!course) {
    return false
  }
  const mod = findModule(course, path.moduleId)
  if (!mod) {
    return false
  }
  return mod.lessons.some((lesson) => lesson.id === path.lessonId)
}

export function lessonTitle(
  catalog: Catalog,
  path: ActivityPath,
): string | undefined {
  const trail = findTrail(catalog, path.trailId)
  if (!trail) {
    return undefined
  }
  const course = findCourse(trail, path.courseId)
  if (!course) {
    return undefined
  }
  const mod = findModule(course, path.moduleId)
  return mod?.lessons.find((lesson) => lesson.id === path.lessonId)?.title
}

export function completedLessonSet(progress: Progress): Set<string> {
  return new Set(progress.completedLessonIds)
}

export function trailFraction(progress: Progress, trailId: string) {
  return progress.trails.find((trail) => trail.id === trailId)
}

export function courseFraction(
  progress: Progress,
  trailId: string,
  courseId: string,
) {
  return trailFraction(progress, trailId)?.courses.find(
    (course) => course.id === courseId,
  )
}

export function moduleFraction(
  progress: Progress,
  trailId: string,
  courseId: string,
  moduleId: string,
) {
  return courseFraction(progress, trailId, courseId)?.modules.find(
    (mod) => mod.id === moduleId,
  )
}

export function trailPath(trailId: string): string {
  return `/trilhas/${encodeURIComponent(trailId)}`
}

export function coursePath(trailId: string, courseId: string): string {
  return `${trailPath(trailId)}/cursos/${encodeURIComponent(courseId)}`
}

export function modulePath(
  trailId: string,
  courseId: string,
  moduleId: string,
): string {
  return `${coursePath(trailId, courseId)}/modulos/${encodeURIComponent(moduleId)}`
}

export function lessonPath(
  trailId: string,
  courseId: string,
  moduleId: string,
  lessonId: string,
): string {
  return `${modulePath(trailId, courseId, moduleId)}/licoes/${encodeURIComponent(lessonId)}`
}
