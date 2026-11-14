import { Check, RotateCcw } from 'lucide-react'
import { Link } from 'react-router'

import {
  Card,
  CardAction,
  CardHeader,
  CardTitle,
} from '@/components/ui/card'

type CatalogListItem = {
  id: string
  title: string
}

type Fraction = {
  completed: number
  total: number
}

type CatalogListProps = {
  heading: string
  items: readonly CatalogListItem[]
  itemTo: (id: string) => string
  fractionOf?: (id: string) => Fraction | undefined
  completedIds?: ReadonlySet<string>
  reviewIds?: ReadonlySet<string>
}

export function CatalogList({
  heading,
  items,
  itemTo,
  fractionOf,
  completedIds,
  reviewIds,
}: CatalogListProps) {
  return (
    <section className="space-y-6">
      <h1 className="font-heading text-3xl font-semibold tracking-tight">
        {heading}
      </h1>
      <ul className="space-y-3">
        {items.map((item) => {
          const fraction = fractionOf?.(item.id)
          const completed = completedIds?.has(item.id) ?? false
          const review = reviewIds?.has(item.id) ?? false
          return (
            <li key={item.id}>
              <Link
                to={itemTo(item.id)}
                className="block text-inherit no-underline"
              >
                <Card className="transition-colors hover:bg-accent/50">
                  <CardHeader>
                    <CardTitle className="font-heading text-lg">
                      {item.title}
                    </CardTitle>
                    {fraction || completed || review ? (
                      <CardAction className="flex items-center gap-2">
                        {fraction ? (
                          <span className="text-sm text-muted-foreground">
                            {fraction.completed}/{fraction.total}
                          </span>
                        ) : null}
                        {completed ? (
                          <span className="inline-flex items-center text-muted-foreground">
                            <Check aria-hidden className="size-4" />
                            <span className="sr-only">Concluída</span>
                          </span>
                        ) : null}
                        {review ? (
                          <span className="inline-flex items-center gap-1 text-sm text-amber-700 dark:text-amber-400">
                            <RotateCcw aria-hidden className="size-4" />
                            Revisar
                          </span>
                        ) : null}
                      </CardAction>
                    ) : null}
                  </CardHeader>
                </Card>
              </Link>
            </li>
          )
        })}
      </ul>
    </section>
  )
}
