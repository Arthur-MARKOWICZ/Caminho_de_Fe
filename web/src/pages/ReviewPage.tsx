import { Link } from 'react-router'

import { CatalogQuery } from '@/components/CatalogQuery'
import { NumberedList } from '@/components/NumberedList'
import { SignInInvite } from '@/components/SignInInvite'
import { useDocumentTitle } from '@/hooks/useDocumentTitle'
import {
  continueTarget,
  findTrail,
  firstLessonLocation,
  lessonPath,
  needsReview,
  quizPath,
  quizStateLabel,
  trailPath,
} from '@/lib/catalog'
import { useSession } from '@/lib/session'

export function ReviewPage() {
  useDocumentTitle('Para revisar')
  const signedIn = useSession().status === 'authenticated'

  return (
    <CatalogQuery>
      {(catalog, progress) => {
        const items = progress.quizzes.filter(needsReview)
        const target = items.length === 0 ? continueTarget(catalog, progress) : undefined
        const targetTrail = target ? findTrail(catalog, target.lesson.trailId) : undefined
        // First visit (no activity yet): point at the first trail. With activity
        // and nothing open, everything is complete and there is no link.
        const firstTrail =
          items.length === 0 && !target && !progress.lastActivity ? catalog.trails[0] : undefined
        const linkClass =
          'type-ui inline-flex min-h-11 items-center font-bold text-primary hover:underline'

        return (
          <div className="space-y-10">
            <h1 className="type-headline text-foreground">Para revisar</h1>
            {!signedIn ? (
              <SignInInvite>Entre para acompanhar o que revisar.</SignInInvite>
            ) : items.length === 0 ? (
              <section className="space-y-4 border-t-2 border-rule pt-6">
                <p className="type-title text-foreground">Nada para revisar.</p>
                <p className="type-body max-w-[640px] text-body">
                  Quando você passar num quiz sem acertar tudo, a lição aparece aqui.
                </p>
                {target && targetTrail ? (
                  <p>
                    <Link
                      to={lessonPath(
                        target.lesson.trailId,
                        target.lesson.courseId,
                        target.lesson.moduleId,
                        target.lesson.lessonId,
                      )}
                      className={linkClass}
                    >
                      Continuar {targetTrail.title}
                      <span aria-hidden="true">&nbsp;→</span>
                    </Link>
                  </p>
                ) : firstTrail ? (
                  <p>
                    <Link to={trailPath(firstTrail.id)} className={linkClass}>
                      Começar {firstTrail.title}
                      <span aria-hidden="true">&nbsp;→</span>
                    </Link>
                  </p>
                ) : null}
              </section>
            ) : (
              <NumberedList
                label="Lições para revisar"
                items={items.map((quiz) => {
                  const location = firstLessonLocation(catalog, quiz.lessonId)
                  return {
                    key: quiz.quizId,
                    title: location?.title ?? quiz.lessonId,
                    description: `${quizStateLabel(quiz)} · melhor resultado ${quiz.bestCorrect}/${quiz.bestTotal}`,
                    aside: location ? (
                      <Link
                        to={quizPath(
                          location.trailId,
                          location.courseId,
                          location.moduleId,
                          location.lessonId,
                        )}
                        className="inline-flex min-h-11 items-center text-primary hover:underline"
                      >
                        Refazer quiz<span className="sr-only">: {location.title}</span>
                        <span aria-hidden="true">&nbsp;→</span>
                      </Link>
                    ) : (
                      <span className="font-medium text-muted-foreground">
                        Lição fora do catálogo
                      </span>
                    ),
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
