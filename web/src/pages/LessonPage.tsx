import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useEffect } from 'react'
import { Link, useParams } from 'react-router'

import { Breadcrumbs } from '@/components/Breadcrumbs'
import { CatalogQuery } from '@/components/CatalogQuery'
import { ErrorState } from '@/components/ErrorState'
import { FavoriteToggle } from '@/components/FavoriteToggle'
import { ReportProblem } from '@/components/ReportProblem'
import { LessonArticle } from '@/components/LessonArticle'
import { RelatedBlock } from '@/components/RelatedBlock'
import { LessonToc } from '@/components/LessonToc'
import { SignInInvite } from '@/components/SignInInvite'
import { Skeleton } from '@/components/Skeleton'
import { useDocumentTitle } from '@/hooks/useDocumentTitle'
import {
  completeLesson,
  fetchLesson,
  fetchQuiz,
  isNotFoundError,
  isQuizRequiredError,
  putActivity,
  type Catalog,
  type Progress,
} from '@/lib/api'
import {
  breadcrumbsFor,
  completedLessonSet,
  findCourse,
  findModule,
  findTrail,
  isLessonListed,
  lessonPath,
  needsReview,
  quizPath,
  quizProgressFor,
  quizStateLabel,
  type LessonLocation,
} from '@/lib/catalog'
import { useSession } from '@/lib/session'

export function LessonPage() {
  const params = useParams()

  return (
    <CatalogQuery>
      {(catalog, progress) => (
        <LessonFromCatalog
          catalog={catalog}
          progress={progress}
          params={params}
        />
      )}
    </CatalogQuery>
  )
}

// trailLessons lists every lesson of the trail in catalog order, across
// courses and modules, for the previous/next navigation.
function trailLessons(catalog: Catalog, trailId: string): LessonLocation[] {
  const trail = findTrail(catalog, trailId)
  if (!trail) {
    return []
  }
  return trail.courses.flatMap((course) =>
    course.modules.flatMap((mod) =>
      mod.lessons.map((lesson) => ({
        trailId: trail.id,
        courseId: course.id,
        moduleId: mod.id,
        lessonId: lesson.id,
        title: lesson.title,
      })),
    ),
  )
}

function locationPath(location: LessonLocation): string {
  return lessonPath(location.trailId, location.courseId, location.moduleId, location.lessonId)
}

function LessonFromCatalog({
  catalog,
  progress,
  params,
}: {
  catalog: Catalog
  progress: Progress
  params: Readonly<Record<string, string | undefined>>
}) {
  const trailId = params.trailId ?? ''
  const courseId = params.courseId ?? ''
  const moduleId = params.moduleId ?? ''
  const lessonId = params.lessonId ?? ''
  const listed = isLessonListed(catalog, {
    trailId,
    courseId,
    moduleId,
    lessonId,
  })
  const completedSet = completedLessonSet(progress)
  const completed = completedSet.has(lessonId)
  const queryClient = useQueryClient()
  const signedIn = useSession().status === 'authenticated'

  const trail = findTrail(catalog, trailId)
  const course = trail ? findCourse(trail, courseId) : undefined
  const mod = course ? findModule(course, moduleId) : undefined
  const catalogLesson = listed ? mod?.lessons.find((item) => item.id === lessonId) : undefined

  useDocumentTitle(catalogLesson ? catalogLesson.title : 'Lição não encontrada', catalogLesson && trail?.title)

  useEffect(() => {
    if (!signedIn || !listed || lessonId === '') {
      return
    }
    void putActivity({ trailId, courseId, moduleId, lessonId }).then(() =>
      queryClient.invalidateQueries({ queryKey: ['progress'] }),
    )
  }, [signedIn, listed, trailId, courseId, moduleId, lessonId, queryClient])

  const lessonQuery = useQuery({
    queryKey: ['lesson', lessonId],
    queryFn: () => fetchLesson(lessonId),
    enabled: listed && lessonId !== '',
  })

  // The quiz is fetched only to say how many questions it has; the action
  // works without it ("Fazer o quiz →").
  const quizId = lessonQuery.data?.quizId ?? null
  const quizQuery = useQuery({
    queryKey: ['quiz', quizId],
    queryFn: () => fetchQuiz(quizId ?? ''),
    enabled: quizId !== null,
    retry: false,
  })

  const complete = useMutation({
    mutationFn: () => completeLesson(lessonId),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['progress'] }),
  })

  if (!listed || !trail || !course || !mod || !catalogLesson) {
    return <LessonNotFound />
  }

  if (isNotFoundError(lessonQuery.error)) {
    return <LessonNotFound />
  }

  const lessons = trailLessons(catalog, trailId)
  const index = lessons.findIndex(
    (item) => item.moduleId === moduleId && item.courseId === courseId && item.lessonId === lessonId,
  )
  const previous = index > 0 ? lessons[index - 1] : undefined
  const next = index >= 0 && index < lessons.length - 1 ? lessons[index + 1] : undefined

  let reading
  if (lessonQuery.isPending) {
    reading = <Skeleton variant="article" label="Carregando a lição…" />
  } else if (lessonQuery.isError) {
    reading = (
      <ErrorState title="Não foi possível carregar a lição." error={lessonQuery.error} onRetry={() => void lessonQuery.refetch()} />
    )
  } else {
    const lesson = lessonQuery.data
    const quiz = quizProgressFor(progress, lessonId)
    const questionCount = quizQuery.data?.questions.length ?? quiz?.bestTotal
    reading = (
      <>
      <LessonArticle
        title={lesson.title}
        bodyMarkdown={lesson.bodyMarkdown}
        editorial={lesson.editorial}
        meta={[`${lesson.readingMinutes} min`]}
      >
        {lesson.quizId ? (
          <QuizControl
            quizTo={quizPath(trailId, courseId, moduleId, lessonId)}
            completed={completed}
            quiz={quiz}
            questionCount={questionCount}
          />
        ) : (
          <div className="space-y-3 border-t-2 border-rule pt-6">
            {!signedIn ? <SignInInvite className="border-t-0 pt-0" /> : (
            <button
              type="button"
              className={
                completed
                  ? 'type-ui inline-flex min-h-12 items-center border-[1.5px] border-foreground px-4 py-3 text-foreground disabled:opacity-100'
                  : 'type-ui inline-flex min-h-12 items-center bg-primary px-4 py-3.5 font-extrabold text-primary-foreground hover:bg-primary-hover disabled:opacity-60'
              }
              disabled={completed || complete.isPending}
              onClick={() => complete.mutate()}
            >
              {completed ? (
                <>
                  <span aria-hidden="true">✓&nbsp;</span>Concluída
                </>
              ) : (
                'Marcar como concluída'
              )}
            </button>
            )}
            {complete.isError ? (
              <p role="alert" className="type-ui text-foreground">
                <span aria-hidden="true">✕ </span>
                {isQuizRequiredError(complete.error)
                  ? 'Esta lição é concluída pela aprovação no quiz.'
                  : 'Não foi possível concluir a lição.'}
              </p>
            ) : null}
          </div>
        )}
      </LessonArticle>
      <RelatedBlock items={lesson.related} />
      </>
    )
  }

  return (
    <div className="space-y-6 lg:space-y-10">
      <div className="flex flex-wrap items-start justify-between gap-x-6">
        <Breadcrumbs items={breadcrumbsFor(catalog, { trailId, courseId, moduleId, lessonId })} />
        <div className="flex flex-wrap items-start gap-x-6">
          <ReportProblem kind="lesson" id={lessonId} />
          <FavoriteToggle kind="lesson" id={lessonId} />
        </div>
      </div>
      <div className="grid-12 gap-y-8">
        <LessonToc
          className="col-span-12 lg:col-span-3"
          moduleTitle={mod.title}
          currentId={lessonId}
          lessons={mod.lessons.map((item) => ({
            id: item.id,
            title: item.title,
            href: lessonPath(trailId, courseId, moduleId, item.id),
            completed: completedSet.has(item.id),
          }))}
        />
        <div className="col-span-12 lg:col-span-8 lg:col-start-5">{reading}</div>
      </div>
      {previous || next ? (
        <nav
          aria-label="Lição anterior e próxima"
          className="flex flex-wrap justify-between gap-x-6 gap-y-4 border-t-2 border-rule pt-4"
        >
          {previous ? (
            <Link
              to={locationPath(previous)}
              className="group flex min-h-11 max-w-[45%] flex-col text-foreground"
            >
              <span className="type-ui font-bold group-hover:underline">
                <span aria-hidden="true">← </span>Lição anterior
              </span>
              <span className="type-ui text-muted-foreground">{previous.title}</span>
            </Link>
          ) : (
            <span />
          )}
          {next ? (
            <Link
              to={locationPath(next)}
              className="group ml-auto flex min-h-11 max-w-[45%] flex-col text-right text-foreground"
            >
              <span className="type-ui font-bold group-hover:underline">
                Próxima lição<span aria-hidden="true"> →</span>
              </span>
              <span className="type-ui text-muted-foreground">{next.title}</span>
            </Link>
          ) : null}
        </nav>
      ) : null}
    </div>
  )
}

function LessonNotFound() {
  return (
    <section className="space-y-4 border-t-2 border-rule pt-6">
      <h1 className="type-title text-foreground">Lição não encontrada.</h1>
      <p>
        <Link
          to="/"
          className="type-ui inline-flex min-h-11 items-center font-bold text-primary hover:underline"
        >
          Voltar ao início →
        </Link>
      </p>
    </section>
  )
}

function QuizControl({
  quizTo,
  completed,
  quiz,
  questionCount,
}: {
  quizTo: string
  completed: boolean
  quiz: ReturnType<typeof quizProgressFor>
  questionCount: number | undefined
}) {
  const verb = quiz ? 'Refazer o quiz' : 'Fazer o quiz'
  const count =
    questionCount === undefined
      ? ''
      : ` (${questionCount} ${questionCount === 1 ? 'pergunta' : 'perguntas'})`
  return (
    <div className="space-y-3 border-t-2 border-rule pt-6">
      <Link
        to={quizTo}
        className="type-ui flex min-h-12 w-full items-center justify-between gap-6 bg-primary px-4 py-3.5 font-extrabold text-primary-foreground hover:bg-primary-hover sm:inline-flex sm:w-auto"
      >
        <span>
          {verb}
          {count}
        </span>
        <span aria-hidden="true">→</span>
      </Link>
      <p className="type-ui text-muted-foreground">
        {completed ? 'Lição concluída. ' : 'A lição é concluída quando você é aprovado no quiz. '}
        {quiz
          ? `Melhor resultado: ${quiz.bestCorrect}/${quiz.bestTotal} (${quizStateLabel(quiz)}).`
          : null}
      </p>
      {quiz && needsReview(quiz) ? (
        <p className="type-ui font-bold text-foreground">
          Revisar: refaça o quiz para acertar todas as perguntas.
        </p>
      ) : null}
    </div>
  )
}
