import { useQuery } from '@tanstack/react-query'
import { Link, useParams } from 'react-router'

import { Breadcrumbs } from '@/components/Breadcrumbs'
import { CatalogQuery } from '@/components/CatalogQuery'
import { NotFound } from '@/components/NotFound'
import { NumberedList, type NumberedListItem } from '@/components/NumberedList'
import { useDocumentTitle } from '@/hooks/useDocumentTitle'
import { fetchCatalog } from '@/lib/api'
import {
  breadcrumbsFor,
  completedLessonSet,
  findCourse,
  findModule,
  findTrail,
  lessonNumberLabel,
  lessonPath,
  needsReview,
  nextLesson,
  quizProgressFor,
} from '@/lib/catalog'

export function ModulePage() {
  const { trailId = '', courseId = '', moduleId = '' } = useParams()
  const { data: catalogData } = useQuery({ queryKey: ['catalog'], queryFn: fetchCatalog })
  const titleTrail = catalogData ? findTrail(catalogData, trailId) : undefined
  const titleCourse = titleTrail ? findCourse(titleTrail, courseId) : undefined
  const titleModule = titleCourse ? findModule(titleCourse, moduleId) : undefined
  // A missing module gets its own title (the page's effect runs after NotFound's).
  useDocumentTitle(
    catalogData && !titleModule ? 'Módulo não encontrado' : titleModule?.title,
    titleModule ? titleTrail?.title : undefined,
  )

  return (
    <CatalogQuery>
      {(catalog, progress) => {
        const trail = findTrail(catalog, trailId)
        const course = trail ? findCourse(trail, courseId) : undefined
        const mod = course ? findModule(course, moduleId) : undefined
        if (!trail || !course || !mod) {
          return <NotFound />
        }

        const completed = completedLessonSet(progress)
        const doneCount = mod.lessons.filter((lesson) => completed.has(lesson.id)).length
        const minutes = mod.lessons.reduce((sum, lesson) => sum + lesson.readingMinutes, 0)
        // The next lesson only counts inside this module (nextLesson moves on
        // to the following module once this one is complete).
        const candidate = nextLesson(catalog, progress, {
          trailId: trail.id,
          courseId: course.id,
          moduleId: mod.id,
        })
        const next =
          candidate?.courseId === course.id && candidate.moduleId === mod.id
            ? candidate
            : undefined
        const nextIndex = next ? mod.lessons.findIndex((lesson) => lesson.id === next.lessonId) : -1
        const last = progress.lastActivity
        const resuming =
          next !== undefined &&
          last?.trailId === trail.id &&
          last.courseId === course.id &&
          last.moduleId === mod.id &&
          last.lessonId === next.lessonId

        const items: NumberedListItem[] = mod.lessons.map((lesson) => {
          const done = completed.has(lesson.id)
          const isNext = lesson.id === next?.lessonId
          const quiz = quizProgressFor(progress, lesson.id)
          const review = quiz !== undefined && needsReview(quiz)
          const support = [
            isNext ? 'Próxima' : undefined,
            review
              ? `Quiz ${quiz.bestCorrect}/${quiz.bestTotal} · revisar`
              : lesson.hasQuiz && !done
                ? 'com quiz'
                : undefined,
          ].filter(Boolean)
          return {
            key: lesson.id,
            title: lesson.title,
            href: lessonPath(trail.id, course.id, mod.id, lesson.id),
            description: support.length > 0 ? support.join(' · ') : undefined,
            aside: `${lesson.readingMinutes} min`,
            status: isNext ? 'current' : done ? 'done' : undefined,
            statusText: isNext ? 'Próxima lição' : done ? 'Concluída' : undefined,
          }
        })

        return (
          <div className="space-y-10">
            <Breadcrumbs
              items={breadcrumbsFor(catalog, {
                trailId: trail.id,
                courseId: course.id,
                moduleId: mod.id,
              })}
            />
            <header className="space-y-4">
              <h1 className="type-headline text-foreground">{mod.title}</h1>
              <p className="type-ui text-muted-foreground">
                {mod.lessons.length === 1 ? '1 lição' : `${mod.lessons.length} lições`} ·{' '}
                {doneCount === 1 ? '1 concluída' : `${doneCount} concluídas`} · ~{minutes} min
              </p>
            </header>
            <NumberedList label="Lições" items={items} />
            {next ? (
              <Link
                to={lessonPath(next.trailId, next.courseId, next.moduleId, next.lessonId)}
                className="type-ui inline-flex min-h-12 w-full items-center justify-between gap-6 bg-primary px-4 py-3.5 font-extrabold text-primary-foreground hover:bg-primary-hover sm:w-auto sm:min-w-72"
              >
                <span>
                  {resuming ? 'Retomar' : 'Começar'} lição {lessonNumberLabel(nextIndex + 1)}
                </span>
                <span aria-hidden="true">→</span>
              </Link>
            ) : (
              <p className="type-ui text-muted-foreground">
                <span aria-hidden="true">✓ </span>Todas as lições deste módulo estão concluídas.
              </p>
            )}
          </div>
        )
      }}
    </CatalogQuery>
  )
}
