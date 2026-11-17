import { Link } from 'react-router'

import { CatalogList } from '@/components/CatalogList'
import { CatalogQuery } from '@/components/CatalogQuery'
import { LevelCard } from '@/components/LevelCard'
import { Card, CardHeader, CardTitle } from '@/components/ui/card'
import { lessonPath, lessonTitle, trailFraction, trailPath } from '@/lib/catalog'

export function HomePage() {
  return (
    <CatalogQuery>
      {(catalog, progress) => (
        <div className="space-y-8">
          {progress.lastActivity ? (
            <Link
              to={lessonPath(
                progress.lastActivity.trailId,
                progress.lastActivity.courseId,
                progress.lastActivity.moduleId,
                progress.lastActivity.lessonId,
              )}
              className="block text-inherit no-underline"
            >
              <Card className="transition-colors hover:bg-accent/50">
                <CardHeader>
                  <CardTitle className="font-heading text-lg">
                    Continuar
                    {lessonTitle(catalog, progress.lastActivity)
                      ? `: ${lessonTitle(catalog, progress.lastActivity)}`
                      : ''}
                  </CardTitle>
                </CardHeader>
              </Card>
            </Link>
          ) : null}
          <LevelCard xp={progress.xp} />
          <CatalogList
            heading="Trilhas"
            items={catalog.trails}
            itemTo={trailPath}
            fractionOf={(id) => trailFraction(progress, id)}
          />
        </div>
      )}
    </CatalogQuery>
  )
}
