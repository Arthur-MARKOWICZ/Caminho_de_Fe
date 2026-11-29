import { useQuery } from '@tanstack/react-query'
import { Link } from 'react-router'

import { CatalogQuery } from '@/components/CatalogQuery'
import { LevelCard } from '@/components/LevelCard'
import { NumberedList } from '@/components/NumberedList'
import { SignInInvite } from '@/components/SignInInvite'
import { useDocumentTitle } from '@/hooks/useDocumentTitle'
import { useSession } from '@/lib/session'
import { fetchFavorites, type Catalog, type Progress } from '@/lib/api'
import {
  completedLessonSet,
  continueTarget,
  findCourse,
  findModule,
  findTrail,
  firstLessonLocation,
  lessonPath,
  needsReview,
  trailPath,
  type ContinueTarget,
} from '@/lib/catalog'

const actionLink = 'type-ui inline-flex min-h-11 items-center font-bold text-primary hover:underline'

function lessonsLabel(count: number): string {
  return count === 1 ? '1 lição' : `${count} lições`
}

export function HomePage() {
  useDocumentTitle('Início')

  return (
    <CatalogQuery>
      {(catalog, progress) => <HomeContent catalog={catalog} progress={progress} />}
    </CatalogQuery>
  )
}

function HomeContent({ catalog, progress }: { catalog: Catalog; progress: Progress }) {
  const target = continueTarget(catalog, progress)
  const completed = completedLessonSet(progress)
  const reviews = progress.quizzes.filter(needsReview)
  const currentTrailId = progress.lastActivity?.trailId
  const signedIn = useSession().status === 'authenticated'

  return (
    <div className="space-y-14">
      <h1 className="sr-only">Início</h1>

      <div className="grid-12 gap-y-10">
        {target || !progress.lastActivity ? (
          <div className="col-span-12 lg:col-span-7">
            {target ? (
              <ContinueBlock catalog={catalog} target={target} />
            ) : (
              <WelcomeBlock catalog={catalog} />
            )}
          </div>
        ) : null}
        {signedIn ? (
          <LevelCard xp={progress.xp} className="col-span-12 lg:col-span-4 lg:col-start-9" />
        ) : (
          <SignInInvite className="col-span-12 lg:col-span-4 lg:col-start-9" />
        )}
      </div>

      {reviews.length > 0 ? (
        <p className="type-ui flex flex-wrap items-center gap-x-2 border-y border-border py-3 text-muted-foreground">
          <span className="font-bold text-foreground">
            {lessonsLabel(reviews.length)} para revisar
          </span>
          {reviews.slice(0, 2).map((quiz) => (
            <span key={quiz.quizId}>
              <span aria-hidden="true">· </span>
              {firstLessonLocation(catalog, quiz.lessonId)?.title ?? quiz.lessonId} (
              {quiz.bestCorrect}/{quiz.bestTotal})
            </span>
          ))}
          {reviews.length > 2 ? <span>· e mais {reviews.length - 2}</span> : null}
          <span aria-hidden="true">·</span>
          <Link to="/revisar" className={actionLink}>
            Revisar<span aria-hidden="true">&nbsp;→</span>
          </Link>
        </p>
      ) : null}

      <section aria-labelledby="trilhas" className="space-y-3">
        <h2 id="trilhas" className="type-label text-foreground">
          Trilhas
        </h2>
        <NumberedList
          titleAs="h3"
          items={catalog.trails.map((trail) => {
            const modules = trail.courses.flatMap((course) => course.modules)
            const lessons = modules.flatMap((mod) => mod.lessons)
            return {
              key: trail.id,
              title: trail.title,
              href: trailPath(trail.id),
              description: modules.map((mod) => mod.title).join(' · '),
              progress: {
                completed: lessons.filter((lesson) => completed.has(lesson.id)).length,
                total: lessons.length,
              },
              status: trail.id === currentTrailId ? 'current' : undefined,
            }
          })}
        />
      </section>

      {signedIn ? <HomeFooter reviewCount={reviews.length} /> : null}
    </div>
  )
}

function ContinueBlock({ catalog, target }: { catalog: Catalog; target: ContinueTarget }) {
  const { lesson } = target
  const trail = findTrail(catalog, lesson.trailId)
  const course = trail ? findCourse(trail, lesson.courseId) : undefined
  const mod = course ? findModule(course, lesson.moduleId) : undefined
  const index = mod ? mod.lessons.findIndex((item) => item.id === lesson.lessonId) : -1
  const minutes = index >= 0 ? mod?.lessons[index].readingMinutes : undefined
  const resume = target.kind === 'continue'

  return (
    <section aria-labelledby="continuar" className="border-t-[10px] border-primary pt-4">
      <p className="type-label text-foreground">{resume ? 'Continuar' : 'Próxima lição'}</p>
      <h2 id="continuar" className="type-display mt-3 text-foreground">
        {lesson.title}
      </h2>
      <p className="type-ui mt-5 flex flex-wrap items-center gap-x-2 text-muted-foreground">
        {[
          trail?.title,
          mod?.title,
          mod && index >= 0 ? `Lição ${index + 1}/${mod.lessons.length}` : undefined,
          minutes !== undefined ? `${minutes} min` : undefined,
        ]
          .filter(Boolean)
          .map((part, position) => (
            <span key={position}>
              {position > 0 ? <span aria-hidden="true">· </span> : null}
              {part}
            </span>
          ))}
        <span aria-hidden="true">·</span>
        <Link
          to={lessonPath(lesson.trailId, lesson.courseId, lesson.moduleId, lesson.lessonId)}
          className={actionLink}
        >
          {resume ? 'Retomar' : 'Começar'}
          <span className="sr-only">: {lesson.title}</span>
          <span aria-hidden="true">&nbsp;→</span>
        </Link>
      </p>
    </section>
  )
}

function WelcomeBlock({ catalog }: { catalog: Catalog }) {
  const first = catalog.trails[0]
  return (
    <section className="border-t-2 border-rule pt-4">
      <p className="type-label text-foreground">Boas-vindas</p>
      <p className="type-lead mt-3 max-w-[640px] text-body">
        Comece pela trilha 01
        {first ? (
          <>
            :{' '}
            <Link to={trailPath(first.id)} className="text-foreground underline underline-offset-4">
              {first.title}
            </Link>
          </>
        ) : null}
        .
      </p>
    </section>
  )
}

// HomeFooter: "2 lições para revisar · 4 favoritos", each a link. The
// favorites count appears once the list loads; failures just leave it out.
function HomeFooter({ reviewCount }: { reviewCount: number }) {
  const favoritesQuery = useQuery({ queryKey: ['favorites'], queryFn: fetchFavorites })
  const favoriteCount = favoritesQuery.data?.favorites.length

  return (
    <p className="type-ui flex flex-wrap items-center gap-x-2 text-muted-foreground">
      <Link to="/revisar" className="inline-flex min-h-11 items-center hover:text-foreground hover:underline">
        <span className="font-bold text-foreground">{reviewCount}</span>&nbsp;
        {reviewCount === 1 ? 'lição' : 'lições'} para revisar
      </Link>
      {favoriteCount !== undefined ? (
        <>
          <span aria-hidden="true">·</span>
          <Link
            to="/favoritos"
            className="inline-flex min-h-11 items-center hover:text-foreground hover:underline"
          >
            <span className="font-bold text-foreground">{favoriteCount}</span>&nbsp;
            {favoriteCount === 1 ? 'favorito' : 'favoritos'}
          </Link>
        </>
      ) : null}
    </p>
  )
}
