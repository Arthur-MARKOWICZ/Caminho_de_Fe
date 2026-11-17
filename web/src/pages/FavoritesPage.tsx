import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Link } from 'react-router'

import { Card, CardHeader, CardTitle } from '@/components/ui/card'
import { fetchFavorites, removeFavorite, type Favorite } from '@/lib/api'
import { favoriteKindLabel, favoritePath } from '@/lib/favorites'

export function FavoritesPage() {
  const favoritesQuery = useQuery({ queryKey: ['favorites'], queryFn: fetchFavorites })

  if (favoritesQuery.isPending) {
    return <p className="text-muted-foreground">Carregando os favoritos…</p>
  }
  if (favoritesQuery.isError) {
    return (
      <p className="text-destructive">
        Não foi possível carregar os favoritos. Confirme que a API local está no ar.
      </p>
    )
  }

  const favorites = favoritesQuery.data.favorites
  return (
    <section className="space-y-6">
      <h1 className="font-heading text-3xl font-semibold tracking-tight">Favoritos</h1>
      {favorites.length === 0 ? (
        <p className="text-muted-foreground">
          Nenhum favorito ainda. Use o botão Favorito numa lição, na biblioteca, no glossário
          ou na linha do tempo.
        </p>
      ) : (
        <ul className="space-y-3">
          {favorites.map((fav) => (
            <li key={`${fav.kind}/${fav.id}`}>
              <FavoriteCard favorite={fav} />
            </li>
          ))}
        </ul>
      )}
    </section>
  )
}

function FavoriteCard({ favorite }: { favorite: Favorite }) {
  const queryClient = useQueryClient()
  const remove = useMutation({
    mutationFn: () => removeFavorite(favorite.kind, favorite.id),
    onSettled: () => queryClient.invalidateQueries({ queryKey: ['favorites'] }),
  })
  const to = favoritePath(favorite)
  const title = favorite.title ?? favorite.id

  return (
    <Card>
      <CardHeader className="flex flex-wrap items-center justify-between gap-3">
        <div className="space-y-1">
          <CardTitle className="font-heading text-lg">
            {to ? (
              <Link to={to} className="text-inherit underline-offset-4 hover:underline">
                {title}
              </Link>
            ) : (
              title
            )}
          </CardTitle>
          <p className="text-sm text-muted-foreground">
            {favoriteKindLabel(favorite.kind)}
            {!favorite.available
              ? ' · Indisponível: este item saiu do conteúdo'
              : !to
                ? ' · Lição fora do catálogo'
                : ''}
          </p>
        </div>
        {!favorite.available ? (
          <button
            type="button"
            className="rounded-lg border px-4 py-2 font-medium transition-colors hover:bg-accent/50 disabled:opacity-60"
            disabled={remove.isPending}
            onClick={() => remove.mutate()}
          >
            Remover<span className="sr-only"> {title} dos favoritos</span>
          </button>
        ) : null}
      </CardHeader>
    </Card>
  )
}
