import type {
  ActivityPath,
  Catalog,
  CatalogCourse,
  CatalogModule,
  CatalogTrail,
  Progress,
  QuizProgress,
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

export function quizPath(
  trailId: string,
  courseId: string,
  moduleId: string,
  lessonId: string,
): string {
  return `${lessonPath(trailId, courseId, moduleId, lessonId)}/quiz`
}

export function quizProgressFor(
  progress: Progress,
  lessonId: string,
): QuizProgress | undefined {
  return progress.quizzes.find((quiz) => quiz.lessonId === lessonId)
}

export function needsReview(quiz: QuizProgress): boolean {
  return quiz.state === 'failed' || quiz.state === 'passed_with_errors'
}

export function reviewLessonSet(progress: Progress): Set<string> {
  return new Set(
    progress.quizzes.filter(needsReview).map((quiz) => quiz.lessonId),
  )
}

export function quizStateLabel(quiz: QuizProgress): string {
  switch (quiz.state) {
    case 'failed':
      return 'Reprovado'
    case 'passed_with_errors':
      return 'Aprovado com erros'
    case 'perfect':
      return 'Acertou tudo'
  }
}

export type LessonLocation = ActivityPath & { title: string }

// firstLessonLocation returns the first catalog path that lists the lesson.
export function firstLessonLocation(
  catalog: Catalog,
  lessonId: string,
): LessonLocation | undefined {
  for (const trail of catalog.trails) {
    for (const course of trail.courses) {
      for (const mod of course.modules) {
        const lesson = mod.lessons.find((item) => item.id === lessonId)
        if (lesson) {
          return {
            trailId: trail.id,
            courseId: course.id,
            moduleId: mod.id,
            lessonId,
            title: lesson.title,
          }
        }
      }
    }
  }
  return undefined
}
