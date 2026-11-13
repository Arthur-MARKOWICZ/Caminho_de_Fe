import { useQuery } from '@tanstack/react-query'
import type { ReactNode } from 'react'

import { fetchCatalog, type Catalog } from '@/lib/api'

type CatalogQueryProps = {
  children: (catalog: Catalog) => ReactNode
}

export function CatalogQuery({ children }: CatalogQueryProps) {
  const catalogQuery = useQuery({
    queryKey: ['catalog'],
    queryFn: fetchCatalog,
  })

  if (catalogQuery.isPending) {
    return <p className="text-muted-foreground">Carregando o catálogo…</p>
  }

  if (catalogQuery.isError) {
    return (
      <p className="text-destructive">
        Não foi possível carregar o catálogo. Confirme que a API local está no
        ar.
      </p>
    )
  }

  if (!catalogQuery.data) {
    return null
  }

  return children(catalogQuery.data)
}
