import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Star } from 'lucide-react'

import {
  addFavorite,
  fetchFavorites,
  removeFavorite,
  type FavoriteKind,
} from '@/lib/api'
import { cn } from '@/lib/utils'

type FavoriteToggleProps = {
  kind: FavoriteKind
  id: string
  // label names the item for screen readers when the button sits in a list.
  label?: string
  className?: string
}

// FavoriteToggle is a toggle button: its name stays "Favorito" and
// aria-pressed carries the state, as the WAI-ARIA toggle pattern expects.
export function FavoriteToggle({ kind, id, label, className }: FavoriteToggleProps) {
  const queryClient = useQueryClient()
  const favoritesQuery = useQuery({ queryKey: ['favorites'], queryFn: fetchFavorites })
  const isFavorite =
    favoritesQuery.data?.favorites.some((fav) => fav.kind === kind && fav.id === id) ?? false

  const toggle = useMutation({
    mutationFn: () => (isFavorite ? removeFavorite(kind, id) : addFavorite(kind, id)),
    onSettled: () => queryClient.invalidateQueries({ queryKey: ['favorites'] }),
  })

  return (
    <button
      type="button"
      aria-pressed={isFavorite}
      disabled={favoritesQuery.isPending || toggle.isPending}
      onClick={() => toggle.mutate()}
      className={cn(
        'inline-flex shrink-0 items-center gap-1.5 rounded-lg border px-2.5 py-1.5 text-sm font-medium font-sans transition-colors hover:bg-accent/50 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring disabled:opacity-60',
        className,
      )}
    >
      <Star
        aria-hidden="true"
        className={cn('size-4', isFavorite ? 'fill-amber-400 text-amber-500' : 'text-muted-foreground')}
      />
      Favorito
      {label ? <span className="sr-only">: {label}</span> : null}
    </button>
  )
}
