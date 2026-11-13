import { Link } from 'react-router'

import {
  Card,
  CardHeader,
  CardTitle,
} from '@/components/ui/card'

type CatalogListItem = {
  id: string
  title: string
}

type CatalogListProps = {
  heading: string
  items: readonly CatalogListItem[]
  itemTo: (id: string) => string
}

export function CatalogList({ heading, items, itemTo }: CatalogListProps) {
  return (
    <section className="space-y-6">
      <h1 className="font-heading text-3xl font-semibold tracking-tight">
        {heading}
      </h1>
      <ul className="space-y-3">
        {items.map((item) => (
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
                </CardHeader>
              </Card>
            </Link>
          </li>
        ))}
      </ul>
    </section>
  )
}
