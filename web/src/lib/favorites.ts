import type { Favorite, FavoriteKind } from '@/lib/api'
import { lessonPath } from '@/lib/catalog'

const kindLabels: Record<FavoriteKind, string> = {
  lesson: 'Lição',
  library: 'Biblioteca',
  glossary: 'Glossário',
  timeline: 'Linha do tempo',
}

export function favoriteKindLabel(kind: FavoriteKind): string {
  return kindLabels[kind]
}

// favoritePath is where an available favorite opens, or undefined when it has
// no screen (left the package, or a lesson outside the catalog).
export function favoritePath(favorite: Favorite): string | undefined {
  if (!favorite.available) {
    return undefined
  }
  const id = encodeURIComponent(favorite.id)
  switch (favorite.kind) {
    case 'lesson': {
      const p = favorite.lessonPath
      return p ? lessonPath(p.trailId, p.courseId, p.moduleId, p.lessonId) : undefined
    }
    case 'library':
      return `/biblioteca/${id}`
    case 'timeline':
      return `/linha-do-tempo/${id}`
    case 'glossary':
      return `/glossario#${id}`
  }
}
