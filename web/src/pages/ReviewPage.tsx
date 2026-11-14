import { Link } from 'react-router'

import { CatalogQuery } from '@/components/CatalogQuery'
import { Card, CardHeader, CardTitle } from '@/components/ui/card'
import {
  firstLessonLocation,
  needsReview,
  quizPath,
  quizStateLabel,
} from '@/lib/catalog'

export function ReviewPage() {
  return (
    <CatalogQuery>
      {(catalog, progress) => {
        const items = progress.quizzes.filter(needsReview)
        return (
          <section className="space-y-6">
            <h1 className="font-heading text-3xl font-semibold tracking-tight">
              Para revisar
            </h1>
            {items.length === 0 ? (
              <p className="text-muted-foreground">Nada para revisar.</p>
            ) : (
              <ul className="space-y-3">
                {items.map((quiz) => {
                  const location = firstLessonLocation(catalog, quiz.lessonId)
                  return (
                    <li key={quiz.quizId}>
                      <Card>
                        <CardHeader className="flex flex-wrap items-center justify-between gap-3">
                          <div className="space-y-1">
                            <CardTitle className="font-heading text-lg">
                              {location?.title ?? quiz.lessonId}
                            </CardTitle>
                            <p className="text-sm text-muted-foreground">
                              {quizStateLabel(quiz)} · melhor resultado{' '}
                              {quiz.bestCorrect}/{quiz.bestTotal}
                            </p>
                          </div>
                          {location ? (
                            <Link
                              to={quizPath(
                                location.trailId,
                                location.courseId,
                                location.moduleId,
                                location.lessonId,
                              )}
                              className="rounded-lg border px-4 py-2 font-medium text-inherit no-underline transition-colors hover:bg-accent/50"
                            >
                              Refazer quiz
                            </Link>
                          ) : (
                            <span className="text-sm text-muted-foreground">
                              Lição fora do catálogo
                            </span>
                          )}
                        </CardHeader>
                      </Card>
                    </li>
                  )
                })}
              </ul>
            )}
          </section>
        )
      }}
    </CatalogQuery>
  )
}
