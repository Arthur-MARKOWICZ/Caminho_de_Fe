import { useQuery } from '@tanstack/react-query'
import type { ReactNode } from 'react'

import {
  fetchCatalog,
  fetchProgress,
  type Catalog,
  type Progress,
} from '@/lib/api'

type CatalogQueryProps = {
  children: (catalog: Catalog, progress: Progress) => ReactNode
}

export function CatalogQuery({ children }: CatalogQueryProps) {
  const catalogQuery = useQuery({
    queryKey: ['catalog'],
    queryFn: fetchCatalog,
  })
  const progressQuery = useQuery({
    queryKey: ['progress'],
    queryFn: fetchProgress,
  })

  if (catalogQuery.isPending || progressQuery.isPending) {
    return <p className="text-muted-foreground">Carregando o catálogo…</p>
  }

  if (catalogQuery.isError || progressQuery.isError) {
    return (
      <p className="text-destructive">
        Não foi possível carregar o catálogo. Confirme que a API local está no
        ar.
      </p>
    )
  }

  if (!catalogQuery.data || !progressQuery.data) {
    return null
  }

  return children(catalogQuery.data, progressQuery.data)
}
