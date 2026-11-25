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

// trailHasSingleCourse is true when the trail lists exactly one course. The
// trail page then shows that course's modules directly, and generated links
// skip the course level (the course route itself stays valid).
export function trailHasSingleCourse(trail: CatalogTrail): boolean {
  return trail.courses.length === 1
}

// courseLinkPath is the link to show for a course of the trail: the trail
// page when the course is the only one, the course page otherwise.
export function courseLinkPath(trail: CatalogTrail, courseId: string): string {
  return trailHasSingleCourse(trail)
    ? trailPath(trail.id)
    : coursePath(trail.id, courseId)
}

// NextLessonScope says where nextLesson starts looking: a lesson path (its
// module), a module, a course (its first module) or a whole trail.
export type NextLessonScope =
  | ActivityPath
  | { trailId: string; courseId?: string; moduleId?: string }

// nextLesson returns the first lesson not yet completed, in catalog order,
// starting at the module given by the scope (from the module's first lesson).
// When that module is complete it moves on to the following modules of the
// same trail, across courses, and then wraps around to the start of that
// trail. Only a complete trail (or a scope the catalog does not list) yields
// undefined.
export function nextLesson(
  catalog: Catalog,
  progress: Progress,
  from: NextLessonScope,
): LessonLocation | undefined {
  const trail = findTrail(catalog, from.trailId)
  if (!trail) {
    return undefined
  }
  const modules = trail.courses.flatMap((course) =>
    course.modules.map((mod) => ({ course, mod })),
  )
  let start = 0
  if (from.courseId !== undefined || from.moduleId !== undefined) {
    start = modules.findIndex(
      ({ course, mod }) =>
        (from.courseId === undefined || course.id === from.courseId) &&
        (from.moduleId === undefined || mod.id === from.moduleId),
    )
    if (start < 0) {
      return undefined
    }
  }
  const completed = completedLessonSet(progress)
  for (const { course, mod } of [...modules.slice(start), ...modules.slice(0, start)]) {
    const lesson = mod.lessons.find((item) => !completed.has(item.id))
    if (lesson) {
      return {
        trailId: trail.id,
        courseId: course.id,
        moduleId: mod.id,
        lessonId: lesson.id,
        title: lesson.title,
      }
    }
  }
  return undefined
}

// ContinueTarget is the one "next step" suggestion (Home, Para revisar): the
// last activity itself while it is not complete ('continue'), or the next
// open lesson after it — in its trail or, when that trail is finished, in
// another trail ('next').
export type ContinueTarget = {
  kind: 'continue' | 'next'
  lesson: LessonLocation
}

// continueTarget applies the single "next step" rule:
//  1. no last activity → undefined (the caller shows its welcome state);
//  2. last activity listed and not complete → 'continue' with it;
//  3. otherwise the next open lesson of its trail (wrapping around);
//  4. otherwise another trail: the following trails first, then the earlier
//     ones (catalog order when the activity's trail is no longer listed);
//     a trail not started yet wins over one already started;
//  5. nothing open anywhere → undefined.
// A last activity the catalog no longer lists goes straight to step 4.
export function continueTarget(
  catalog: Catalog,
  progress: Progress,
): ContinueTarget | undefined {
  const last = progress.lastActivity
  if (!last) {
    return undefined
  }
  const completed = completedLessonSet(progress)
  const title = lessonTitle(catalog, last)
  if (title !== undefined) {
    if (!completed.has(last.lessonId)) {
      return {
        kind: 'continue',
        lesson: {
          trailId: last.trailId,
          courseId: last.courseId,
          moduleId: last.moduleId,
          lessonId: last.lessonId,
          title,
        },
      }
    }
    const next = nextLesson(catalog, progress, last)
    if (next) {
      return { kind: 'next', lesson: next }
    }
  }
  // A last activity the catalog no longer lists searches in catalog order.
  const index =
    title === undefined ? -1 : catalog.trails.findIndex((trail) => trail.id === last.trailId)
  const others =
    index < 0
      ? catalog.trails
      : [...catalog.trails.slice(index + 1), ...catalog.trails.slice(0, index)]
  const started = (trail: CatalogTrail) =>
    trail.courses.some((course) =>
      course.modules.some((mod) => mod.lessons.some((lesson) => completed.has(lesson.id))),
    )
  for (const pass of [others.filter((trail) => !started(trail)), others]) {
    for (const trail of pass) {
      const lesson = nextLesson(catalog, progress, { trailId: trail.id })
      if (lesson) {
        return { kind: 'next', lesson }
      }
    }
  }
  return undefined
}

// lessonNumberLabel renders a 1-based position as two digits ("01").
export function lessonNumberLabel(position: number): string {
  return String(position).padStart(2, '0')
}

export type Crumb = { label: string; href: string }

// CrumbPath is the place a page shows: any prefix of a lesson path, plus
// `quiz` for the quiz screen of the lesson.
export type CrumbPath = {
  trailId: string
  courseId?: string
  moduleId?: string
  lessonId?: string
  quiz?: boolean
}

// breadcrumbsFor builds Início / Trilha / [Curso] / Módulo / Lição NN /
// [Quiz]. The course level is left out when its title equals the trail's,
// unless the course is the page itself. Levels the catalog does not list
// end the trail early. The last crumb is the current page: render it as
// text with aria-current="page" (see Breadcrumbs).
export function breadcrumbsFor(catalog: Catalog, path: CrumbPath): Crumb[] {
  const crumbs: Crumb[] = [{ label: 'Início', href: '/' }]
  const trail = findTrail(catalog, path.trailId)
  if (!trail) {
    return crumbs
  }
  crumbs.push({ label: trail.title, href: trailPath(trail.id) })
  const course =
    path.courseId === undefined ? undefined : findCourse(trail, path.courseId)
  if (!course) {
    return crumbs
  }
  const courseIsPage = path.moduleId === undefined
  if (courseIsPage || course.title !== trail.title) {
    crumbs.push({ label: course.title, href: courseLinkPath(trail, course.id) })
  }
  const mod =
    path.moduleId === undefined ? undefined : findModule(course, path.moduleId)
  if (!mod) {
    return crumbs
  }
  crumbs.push({
    label: mod.title,
    href: modulePath(trail.id, course.id, mod.id),
  })
  if (path.lessonId === undefined) {
    return crumbs
  }
  const index = mod.lessons.findIndex((item) => item.id === path.lessonId)
  if (index < 0) {
    return crumbs
  }
  crumbs.push({
    label: `Lição ${lessonNumberLabel(index + 1)}`,
    href: lessonPath(trail.id, course.id, mod.id, path.lessonId),
  })
  if (path.quiz) {
    crumbs.push({
      label: 'Quiz',
      href: quizPath(trail.id, course.id, mod.id, path.lessonId),
    })
  }
  return crumbs
}
