import { useQuery } from '@tanstack/react-query'
import type { ReactNode } from 'react'

import { ErrorState } from '@/components/ErrorState'
import { Skeleton } from '@/components/Skeleton'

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
    return <Skeleton label="Carregando o catálogo…" />
  }

  if (catalogQuery.isError || progressQuery.isError) {
    return (
      <ErrorState
        onRetry={() => {
          if (catalogQuery.isError) {
            void catalogQuery.refetch()
          }
          if (progressQuery.isError) {
            void progressQuery.refetch()
          }
        }}
      >
        <p>
          Não foi possível carregar o catálogo. Confirme que a API local está
          no ar.
        </p>
      </ErrorState>
    )
  }

  if (!catalogQuery.data || !progressQuery.data) {
    return null
  }

  return children(catalogQuery.data, progressQuery.data)
}
