import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { render } from '@testing-library/react'
import { MemoryRouter } from 'react-router'
import { vi } from 'vitest'

import App from '@/App'
import type {
  Account,
  Catalog,
  Devotion,
  DevotionList,
  Editorial,
  Favorite,
  Glossary,
  Lesson,
  Library,
  LibraryEntry,
  Prayer,
  PrayerList,
  Saint,
  SaintList,
  Virtue,
  VirtueList,
  Progress,
  Quiz,
  QuizAttemptResult,
  QuizProgress,
  Timeline,
  TimelineEvent,
  XPProgress,
} from '@/lib/api'

// Fixture: one module listing three lessons.
// - com-erros: quiz passed with errors (completed, to review)
// - perfeita: quiz perfect (completed, not to review)
// - sem-quiz: no quiz, no attempts
export const catalog: Catalog = {
  trails: [
    {
      id: 't1',
      title: 'Trilha',
      courses: [
        {
          id: 'c1',
          title: 'Curso',
          modules: [
            {
              id: 'm1',
              title: 'Módulo',
              lessons: [
                { id: 'com-erros', title: 'Lição com erros', readingMinutes: 1, hasQuiz: true },
                { id: 'perfeita', title: 'Lição perfeita', readingMinutes: 1, hasQuiz: true },
                { id: 'sem-quiz', title: 'Lição sem quiz', readingMinutes: 1, hasQuiz: false },
              ],
            },
          ],
        },
      ],
    },
  ],
}

export function quizProgress(
  lessonId: string,
  state: QuizProgress['state'],
  bestCorrect: number,
  bestTotal: number,
): QuizProgress {
  return { quizId: lessonId, lessonId, state, bestCorrect, bestTotal }
}

export const noXP: XPProgress = { total: 0, level: 1, levelStart: 0, nextLevelAt: 100 }

export function progressWith(
  quizzes: QuizProgress[],
  completedLessonIds: string[] = [],
  xp: XPProgress = noXP,
): Progress {
  return {
    completedLessonIds,
    lastActivity: null,
    trails: [],
    quizzes,
    xp,
  }
}

export const learnerAccount: Account = { id: 'u1', email: 'ana@example.com', role: 'learner' }

export function draftEditorial(nature: Editorial['nature'] = 'interpretativa'): Editorial {
  return { nature, references: [], status: 'draft' }
}

export function lesson(id: string, quizId: string | null): Lesson {
  return { id, title: id, bodyMarkdown: 'Corpo.', quizId, readingMinutes: 1, editorial: draftEditorial(), related: [] }
}

// renderApp renders the real routes at `path` with fetch answering the
// catalog, progress, and lesson endpoints from the given fixtures.
export function renderApp(
  path: string,
  progress: Progress,
  lessons: Lesson[] = [],
  content: {
    library?: Library
    libraryEntries?: LibraryEntry[]
    glossary?: Glossary
    timeline?: Timeline
    timelineEvents?: TimelineEvent[]
    prayers?: PrayerList
    prayerDetails?: Prayer[]
    saints?: SaintList
    saintDetails?: Saint[]
    virtues?: VirtueList
    virtueDetails?: Virtue[]
    devotions?: DevotionList
    devotionDetails?: Devotion[]
    quizzes?: Quiz[]
    favorites?: Favorite[]
    attemptResult?: QuizAttemptResult
    // session: the signed-in account; null (anonymous) answers 401 auth_required
    // on every learner route. Defaults to a signed-in learner.
    session?: Account | null
    // handle: answers requests first (e.g. admin routes); undefined falls through.
    handle?: (url: string, init?: RequestInit) => Response | undefined
  } = {},
) {
  // Favorites behave like the API: PUT adds an available item, DELETE removes it.
  let favorites = [...(content.favorites ?? [])]
  let session: Account | null = content.session === undefined ? learnerAccount : content.session

  const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
    const url = String(input)
    const method = init?.method ?? 'GET'
    const json = (body: unknown, status = 200) =>
      new Response(JSON.stringify(body), {
        status,
        headers: { 'Content-Type': 'application/json' },
      })

    if (url === '/api/v1/auth/me') {
      return session ? json(session) : json({ error: 'auth_required' }, 401)
    }
    if (url === '/api/v1/auth/login' || url === '/api/v1/auth/register') {
      const body = JSON.parse(String(init?.body)) as { email: string }
      if (body.email === 'errada@example.com') {
        return json({ error: 'invalid_credentials' }, 401)
      }
      session = { ...learnerAccount, email: body.email }
      return json(session, url.endsWith('register') ? 201 : 200)
    }
    if (url === '/api/v1/auth/logout') {
      session = null
      return new Response(null, { status: 204 })
    }
    const handled = content.handle?.(url, init)
    if (handled) {
      return handled
    }
    const learnerRoute =
      /^\/api\/v1\/(progress|activity|favorites)/.test(url) ||
      /^\/api\/v1\/lessons\/[^/]+\/complete$/.test(url) ||
      (/^\/api\/v1\/quizzes\/[^/]+\/attempts$/.test(url) && method === 'GET')
    if (learnerRoute && !session) {
      return json({ error: 'auth_required' }, 401)
    }
    if (method === 'PUT' && url === '/api/v1/activity') {
      return new Response(null, { status: 204 })
    }
    if (url === '/api/v1/favorites') {
      return json({ favorites })
    }
    const favoriteMatch = url.match(/^\/api\/v1\/favorites\/([^/]+)\/([^/]+)$/)
    if (favoriteMatch) {
      const kind = favoriteMatch[1] as Favorite['kind']
      const id = decodeURIComponent(favoriteMatch[2])
      favorites = favorites.filter((fav) => !(fav.kind === kind && fav.id === id))
      if (method === 'PUT') {
        favorites = [
          { kind, id, title: id, available: true, addedAt: new Date().toISOString(), lessonPath: null },
          ...favorites,
        ]
      }
      return new Response(null, { status: 204 })
    }
    if (url === '/api/v1/catalog') {
      return json(catalog)
    }
    if (url === '/api/v1/progress') {
      return json(progress)
    }
    if (url === '/api/v1/library') {
      return json(content.library ?? { categories: [], entries: [] })
    }
    if (url === '/api/v1/glossary') {
      return json(content.glossary ?? { terms: [] })
    }
    if (url === '/api/v1/timeline') {
      return json(content.timeline ?? { events: [] })
    }
    const eventMatch = url.match(/^\/api\/v1\/timeline\/([^/]+)$/)
    if (eventMatch) {
      const found = content.timelineEvents?.find((item) => item.id === eventMatch[1])
      return found ? json(found) : json({ error: 'timeline_event_not_found' }, 404)
    }
    if (url === '/api/v1/prayers') {
      return json(content.prayers ?? { prayers: [] })
    }
    const prayerMatch = url.match(/^\/api\/v1\/prayers\/([^/]+)$/)
    if (prayerMatch) {
      const found = content.prayerDetails?.find((item) => item.id === prayerMatch[1])
      return found ? json(found) : json({ error: 'prayer_not_found' }, 404)
    }
    if (url === '/api/v1/saints') {
      return json(content.saints ?? { saints: [] })
    }
    const saintMatch = url.match(/^\/api\/v1\/saints\/([^/]+)$/)
    if (saintMatch) {
      const found = content.saintDetails?.find((item) => item.id === saintMatch[1])
      return found ? json(found) : json({ error: 'saint_not_found' }, 404)
    }
    if (url === '/api/v1/virtues') {
      return json(content.virtues ?? { virtues: [] })
    }
    const virtueMatch = url.match(/^\/api\/v1\/virtues\/([^/]+)$/)
    if (virtueMatch) {
      const found = content.virtueDetails?.find((item) => item.id === virtueMatch[1])
      return found ? json(found) : json({ error: 'virtue_not_found' }, 404)
    }
    if (url === '/api/v1/devotions') {
      return json(content.devotions ?? { devotions: [] })
    }
    const devotionMatch = url.match(/^\/api\/v1\/devotions\/([^/]+)$/)
    if (devotionMatch) {
      const found = content.devotionDetails?.find((item) => item.id === devotionMatch[1])
      return found ? json(found) : json({ error: 'devotion_not_found' }, 404)
    }
    const attemptsMatch = url.match(/^\/api\/v1\/quizzes\/([^/]+)\/attempts$/)
    if (attemptsMatch) {
      if (method === 'POST' && content.attemptResult) {
        return json(content.attemptResult, 201)
      }
      return json({ attempts: [] })
    }
    const quizMatch = url.match(/^\/api\/v1\/quizzes\/([^/]+)$/)
    if (quizMatch) {
      const found = content.quizzes?.find((item) => item.id === quizMatch[1])
      return found ? json(found) : json({ error: 'quiz_not_found' }, 404)
    }
    const entryMatch = url.match(/^\/api\/v1\/library\/([^/]+)$/)
    if (entryMatch) {
      const found = content.libraryEntries?.find((item) => item.id === entryMatch[1])
      return found ? json(found) : json({ error: 'library_entry_not_found' }, 404)
    }
    const lessonMatch = url.match(/^\/api\/v1\/lessons\/([^/]+)$/)
    if (lessonMatch) {
      const found = lessons.find((item) => item.id === lessonMatch[1])
      return found ? json(found) : json({ error: 'lesson_not_found' }, 404)
    }
    return json({ error: 'unexpected' }, 500)
  })
  vi.stubGlobal('fetch', fetchMock)

  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })
  return render(
    <QueryClientProvider client={queryClient}>
      <MemoryRouter initialEntries={[path]}>
        <App />
      </MemoryRouter>
    </QueryClientProvider>,
  )
}
