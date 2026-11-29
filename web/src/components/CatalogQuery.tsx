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
import { useSession } from '@/lib/session'

// Without a session there is no progress: the catalog reads as untouched.
const anonymousProgress: Progress = {
  completedLessonIds: [],
  lastActivity: null,
  trails: [],
  quizzes: [],
  xp: { total: 0, level: 1, levelStart: 0, nextLevelAt: 100 },
}

type CatalogQueryProps = {
  children: (catalog: Catalog, progress: Progress) => ReactNode
}

export function CatalogQuery({ children }: CatalogQueryProps) {
  const catalogQuery = useQuery({
    queryKey: ['catalog'],
    queryFn: fetchCatalog,
  })
  const session = useSession()
  const authenticated = session.status === 'authenticated'
  const progressQuery = useQuery({
    queryKey: ['progress'],
    queryFn: fetchProgress,
    enabled: authenticated,
  })

  if (catalogQuery.isPending || session.status === 'loading' || (authenticated && progressQuery.isPending)) {
    return <Skeleton label="Carregando o catálogo…" />
  }

  if (catalogQuery.isError || (authenticated && progressQuery.isError)) {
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

  if (!catalogQuery.data) {
    return null
  }
  if (!authenticated) {
    return children(catalogQuery.data, anonymousProgress)
  }
  if (!progressQuery.data) {
    return null
  }

  return children(catalogQuery.data, progressQuery.data)
}
