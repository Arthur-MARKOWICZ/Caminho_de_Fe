import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'

import { ErrorState } from '@/components/ErrorState'
import { NumberedList } from '@/components/NumberedList'
import { SignInInvite } from '@/components/SignInInvite'
import { Skeleton } from '@/components/Skeleton'
import { useDocumentTitle } from '@/hooks/useDocumentTitle'
import { fetchFavorites, removeFavorite, type Favorite, type FavoriteKind } from '@/lib/api'
import { useSession } from '@/lib/session'
import { favoritePath } from '@/lib/favorites'

// Groups in display order, with their Label.
const groups: { kind: FavoriteKind; label: string }[] = [
  { kind: 'lesson', label: 'Lições' },
  { kind: 'library', label: 'Biblioteca' },
  { kind: 'glossary', label: 'Glossário' },
  { kind: 'timeline', label: 'Linha do tempo' },
]

export function FavoritesPage() {
  useDocumentTitle('Favoritos')
  const session = useSession()
  const favoritesQuery = useQuery({
    queryKey: ['favorites'],
    queryFn: fetchFavorites,
    enabled: session.status === 'authenticated',
  })

  return (
    <div className="space-y-10">
      <h1 className="type-headline text-foreground">Favoritos</h1>
      {session.status === 'anonymous' ? (
        <SignInInvite>Entre para guardar seus favoritos.</SignInInvite>
      ) : session.status === 'loading' || favoritesQuery.isPending ? (
        <Skeleton variant="list" label="Carregando os favoritos…" />
      ) : favoritesQuery.isError ? (
        <ErrorState onRetry={() => void favoritesQuery.refetch()}>
          <p>Não foi possível carregar os favoritos. Confirme que a API local está no ar.</p>
        </ErrorState>
      ) : favoritesQuery.data.favorites.length === 0 ? (
        <p className="type-body max-w-[640px] text-body">
          Nenhum favorito ainda. Use o botão Favorito numa lição, na biblioteca, no glossário
          ou na linha do tempo.
        </p>
      ) : (
        groups.map(({ kind, label }) => {
          const favorites = favoritesQuery.data.favorites.filter((fav) => fav.kind === kind)
          if (favorites.length === 0) {
            return null
          }
          const headingId = `favoritos-${kind}`
          return (
            <section key={kind} aria-labelledby={headingId} className="space-y-3">
              <h2 id={headingId} className="type-label text-foreground">
                {label}
              </h2>
              <NumberedList
                titleAs="h3"
                items={favorites.map((fav) => {
                  const to = favoritePath(fav)
                  const title = fav.title ?? fav.id
                  return {
                    key: `${fav.kind}/${fav.id}`,
                    title,
                    href: to,
                    description: !fav.available
                      ? 'Indisponível: este item saiu do conteúdo'
                      : !to
                        ? 'Lição fora do catálogo'
                        : undefined,
                    aside: <RemoveFavoriteButton favorite={fav} title={title} />,
                  }
                })}
              />
            </section>
          )
        })
      )}
    </div>
  )
}

function RemoveFavoriteButton({ favorite, title }: { favorite: Favorite; title: string }) {
  const queryClient = useQueryClient()
  const remove = useMutation({
    mutationFn: () => removeFavorite(favorite.kind, favorite.id),
    onSettled: () => queryClient.invalidateQueries({ queryKey: ['favorites'] }),
  })

  return (
    // relative z-10: stays above the row's stretched link.
    <button
      type="button"
      className="relative z-10 inline-flex min-h-11 items-center font-bold text-foreground hover:underline disabled:opacity-60"
      disabled={remove.isPending}
      onClick={() => remove.mutate()}
    >
      <span aria-hidden="true">✕&nbsp;</span>
      Remover<span className="sr-only"> {title} dos favoritos</span>
    </button>
  )
}
