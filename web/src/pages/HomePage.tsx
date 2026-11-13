import { CatalogList } from '@/components/CatalogList'
import { CatalogQuery } from '@/components/CatalogQuery'
import { trailPath } from '@/lib/catalog'

export function HomePage() {
  return (
    <CatalogQuery>
      {(catalog) => (
        <CatalogList
          heading="Trilhas"
          items={catalog.trails}
          itemTo={trailPath}
        />
      )}
    </CatalogQuery>
  )
}
