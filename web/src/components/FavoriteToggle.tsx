import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Link, useLocation } from 'react-router'

import {
  addFavorite,
  fetchFavorites,
  removeFavorite,
  type FavoriteKind,
} from '@/lib/api'
import { useSession } from '@/lib/session'
import { cn } from '@/lib/utils'

type FavoriteToggleProps = {
  kind: FavoriteKind
  id: string
  // label names the item for screen readers when the button sits in a list.
  label?: string
  className?: string
}

// FavoriteToggle is a text toggle "☆ Favoritar" (DESIGN.md › Telas 5): its
// name stays "Favoritar" and aria-pressed carries the state, as the
// WAI-ARIA toggle pattern expects. The star (☆ empty, ★ filled) is the
// visual mark of the state and is hidden from screen readers.
export function FavoriteToggle({ kind, id, label, className }: FavoriteToggleProps) {
  const queryClient = useQueryClient()
  const session = useSession()
  const location = useLocation()
  const signedIn = session.status === 'authenticated'
  const favoritesQuery = useQuery({
    queryKey: ['favorites'],
    queryFn: fetchFavorites,
    enabled: signedIn,
  })
  const isFavorite =
    favoritesQuery.data?.favorites.some((fav) => fav.kind === kind && fav.id === id) ?? false

  const toggle = useMutation({
    mutationFn: () => (isFavorite ? removeFavorite(kind, id) : addFavorite(kind, id)),
    onSettled: () => queryClient.invalidateQueries({ queryKey: ['favorites'] }),
  })

  if (session.status === 'anonymous') {
    return (
      <Link
        to="/entrar"
        state={{ from: `${location.pathname}${location.search}` }}
        className={cn(
          'type-ui inline-flex min-h-11 shrink-0 items-center gap-1.5 text-muted-foreground hover:text-foreground hover:underline',
          className,
        )}
      >
        <span aria-hidden="true">☆</span>
        Entre para favoritar
        {label ? <span className="sr-only">: {label}</span> : null}
      </Link>
    )
  }

  return (
    <button
      type="button"
      aria-pressed={isFavorite}
      disabled={!signedIn || favoritesQuery.isPending || toggle.isPending}
      onClick={() => toggle.mutate()}
      className={cn(
        'type-ui inline-flex min-h-11 shrink-0 items-center gap-1.5 text-muted-foreground hover:text-foreground hover:underline aria-pressed:text-foreground disabled:opacity-60',
        className,
      )}
    >
      <span aria-hidden="true">{isFavorite ? '★' : '☆'}</span>
      Favoritar
      {label ? <span className="sr-only">: {label}</span> : null}
    </button>
  )
}
