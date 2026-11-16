import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { render } from '@testing-library/react'
import { MemoryRouter } from 'react-router'
import { vi } from 'vitest'

import App from '@/App'
import type {
  Catalog,
  Editorial,
  Glossary,
  Lesson,
  Library,
  LibraryEntry,
  Progress,
  Quiz,
  QuizProgress,
  Timeline,
  TimelineEvent,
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
                { id: 'com-erros', title: 'Lição com erros' },
                { id: 'perfeita', title: 'Lição perfeita' },
                { id: 'sem-quiz', title: 'Lição sem quiz' },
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

export function progressWith(
  quizzes: QuizProgress[],
  completedLessonIds: string[] = [],
): Progress {
  return {
    completedLessonIds,
    lastActivity: null,
    trails: [],
    quizzes,
  }
}

export function draftEditorial(nature: Editorial['nature'] = 'interpretativa'): Editorial {
  return { nature, references: [], status: 'draft' }
}

export function lesson(id: string, quizId: string | null): Lesson {
  return { id, title: id, bodyMarkdown: 'Corpo.', quizId, editorial: draftEditorial() }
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
    quizzes?: Quiz[]
  } = {},
) {
  const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
    const url = String(input)
    const method = init?.method ?? 'GET'
    const json = (body: unknown, status = 200) =>
      new Response(JSON.stringify(body), {
        status,
        headers: { 'Content-Type': 'application/json' },
      })

    if (method === 'PUT' && url === '/api/v1/activity') {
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
    const attemptsMatch = url.match(/^\/api\/v1\/quizzes\/([^/]+)\/attempts$/)
    if (attemptsMatch) {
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
