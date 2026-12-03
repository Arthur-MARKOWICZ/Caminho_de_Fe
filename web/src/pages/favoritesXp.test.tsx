import { cleanup, fireEvent, screen, waitFor, within } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'

import type {
  Favorite,
  LibraryEntry,
  Quiz,
  QuizAttemptResult,
  TimelineEvent,
} from '@/lib/api'
import {
  draftEditorial,
  lesson,
  progressWith,
  renderApp,
} from '@/test/renderApp'

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})

const empty = progressWith([])
const lessonUrl = '/trilhas/t1/cursos/c1/modulos/m1/licoes'

function fetchCalls(method: string): string[] {
  return vi
    .mocked(fetch)
    .mock.calls.filter(([, init]) => (init?.method ?? 'GET') === method)
    .map(([input]) => String(input))
}

function favorite(kind: Favorite['kind'], id: string, overrides: Partial<Favorite> = {}): Favorite {
  return {
    kind,
    id,
    title: `Título ${id}`,
    available: true,
    addedAt: '2026-11-17T00:00:00.000000Z',
    lessonPath: null,
    ...overrides,
  }
}

describe('favorite toggle', () => {
  it('favorites and unfavorites a lesson, exposing the state with aria-pressed', async () => {
    renderApp(`${lessonUrl}/sem-quiz`, empty, [lesson('sem-quiz', null)])

    const toggle = await screen.findByRole('button', { name: 'Favoritar' })
    await waitFor(() => expect(toggle.hasAttribute('disabled')).toBe(false))
    expect(toggle.getAttribute('aria-pressed')).toBe('false')

    fireEvent.click(toggle)
    await waitFor(() => expect(toggle.getAttribute('aria-pressed')).toBe('true'))
    expect(fetchCalls('PUT')).toContain('/api/v1/favorites/lesson/sem-quiz')

    fireEvent.click(toggle)
    await waitFor(() => expect(toggle.getAttribute('aria-pressed')).toBe('false'))
    expect(fetchCalls('DELETE')).toContain('/api/v1/favorites/lesson/sem-quiz')
  })

  it('names each glossary toggle after its term', async () => {
    renderApp('/glossario', empty, [], {
      glossary: {
        terms: [
          { id: 'trilha', term: 'Trilha', definitionMarkdown: 'Caminho.', editorial: draftEditorial() },
        ],
      },
      favorites: [favorite('glossary', 'trilha')],
    })

    // The favorite lives in the expanded entry.
    fireEvent.click(await screen.findByRole('button', { name: 'Trilha' }))
    const toggle = await screen.findByRole('button', { name: /^Favoritar:?\s*Trilha$/ })
    await waitFor(() => expect(toggle.getAttribute('aria-pressed')).toBe('true'))
    fireEvent.click(toggle)
    await waitFor(() => expect(fetchCalls('DELETE')).toContain('/api/v1/favorites/glossary/trilha'))
  })
})

describe('favorite toggle on other detail screens', () => {
  const entry: LibraryEntry = {
    id: 'cruz',
    title: 'Cruz',
    categoryId: 'simbolos',
    summary: 'Sinal central.',
    bodyMarkdown: 'Texto da cruz.',
    editorial: draftEditorial(),
    related: [],
  }
  const event: TimelineEvent = {
    id: 'niceia',
    title: 'Concílio de Niceia',
    summary: 'Resumo.',
    year: 325,
    approximate: false,
    dateLabel: '325',
    bodyMarkdown: 'Explicação.',
    editorial: draftEditorial('historica'),
    related: [],
  }

  it.each([
    ['library entry', '/biblioteca/cruz', '/api/v1/favorites/library/cruz'],
    ['timeline event', '/linha-do-tempo/niceia', '/api/v1/favorites/timeline/niceia'],
  ])('favorites a %s from its screen', async (_name, path, apiUrl) => {
    renderApp(path, empty, [], {
      library: { categories: [{ id: 'simbolos', title: 'Símbolos' }], entries: [] },
      libraryEntries: [entry],
      timelineEvents: [event],
    })

    const toggle = await screen.findByRole('button', { name: 'Favoritar' })
    await waitFor(() => expect(toggle.hasAttribute('disabled')).toBe(false))
    fireEvent.click(toggle)
    await waitFor(() => expect(toggle.getAttribute('aria-pressed')).toBe('true'))
    expect(fetchCalls('PUT')).toContain(apiUrl)
  })
})

describe('glossary anchor', () => {
  it('focuses the term named in the URL hash once the glossary loads', async () => {
    renderApp('/glossario#modulo', empty, [], {
      glossary: {
        terms: [
          { id: 'licao', term: 'Lição', definitionMarkdown: 'Unidade.', editorial: draftEditorial() },
          { id: 'modulo', term: 'Módulo', definitionMarkdown: 'Grupo.', editorial: draftEditorial() },
        ],
      },
    })

    await screen.findByText('Módulo')
    await waitFor(() => expect(document.activeElement?.id).toBe('modulo'))
    expect(screen.getByRole('button', { name: 'Módulo' }).getAttribute('aria-expanded')).toBe('true')
  })
})

describe('favorites page', () => {
  it('lists every kind with its label and link', async () => {
    renderApp('/favoritos', empty, [], {
      favorites: [
        favorite('lesson', 'sem-quiz', {
          lessonPath: { trailId: 't1', courseId: 'c1', moduleId: 'm1', lessonId: 'sem-quiz' },
        }),
        favorite('library', 'cruz'),
        favorite('glossary', 'trilha'),
        favorite('timeline', 'niceia'),
      ],
    })

    const link = (name: string) => screen.findByRole('link', { name })
    expect((await link('Título sem-quiz')).getAttribute('href')).toBe(`${lessonUrl}/sem-quiz`)
    expect((await link('Título cruz')).getAttribute('href')).toBe('/biblioteca/cruz')
    expect((await link('Título trilha')).getAttribute('href')).toBe('/glossario/trilha')
    expect((await link('Título niceia')).getAttribute('href')).toBe('/linha-do-tempo/niceia')
    const main = screen.getByRole('main')
    for (const label of ['Lições', 'Biblioteca', 'Glossário', 'Linha do tempo']) {
      expect(within(main).getByRole('heading', { level: 2, name: label })).toBeTruthy()
    }
    expect(within(main).getAllByRole('button', { name: /^Remover/ })).toHaveLength(4)
  })

  it('shows an unavailable favorite without a link and removes it', async () => {
    renderApp('/favoritos', empty, [], {
      favorites: [favorite('timeline', 'sumiu', { title: null, available: false })],
    })

    const item = (await screen.findByText('sumiu')).closest('li')
    if (!item) {
      throw new Error('no list item')
    }
    expect(within(item).getByText(/Indisponível/)).toBeTruthy()
    expect(within(item).queryByRole('link')).toBeNull()

    fireEvent.click(within(item).getByRole('button', { name: /Remover/ }))
    await screen.findByText(/Nenhum favorito ainda/)
    expect(fetchCalls('DELETE')).toContain('/api/v1/favorites/timeline/sumiu')
  })

  it('says when there are no favorites', async () => {
    renderApp('/favoritos', empty)
    expect(await screen.findByText(/Nenhum favorito ainda/)).toBeTruthy()
  })
})

describe('level and XP', () => {
  it('shows the level, total XP and what is missing on home', async () => {
    renderApp('/', progressWith([], ['sem-quiz'], { total: 30, level: 1, levelStart: 0, nextLevelAt: 100 }))

    expect(await screen.findByRole('heading', { name: 'Nível 01' })).toBeTruthy()
    expect(screen.getByText('30/100 XP · falta 70')).toBeTruthy()
  })

  it('keeps the XP explanation behind the "?" disclosure', async () => {
    renderApp('/', progressWith([], ['sem-quiz'], { total: 30, level: 1, levelStart: 0, nextLevelAt: 100 }))

    const toggle = await screen.findByRole('button', { name: 'O que é XP?' })
    const explanation = screen.getByText(/Faltam 70 XP para o Nível 2/)
    expect(toggle.getAttribute('aria-expanded')).toBe('false')
    expect(toggle.getAttribute('aria-controls')).toBe(explanation.id)
    expect(explanation.hidden).toBe(true)

    fireEvent.click(toggle)

    expect(toggle.getAttribute('aria-expanded')).toBe('true')
    expect(explanation.hidden).toBe(false)
    expect(explanation.textContent?.replace(/\s+/g, ' ')).toBe(
      'Faltam 70 XP para o Nível 2. XP (pontos de experiência) mede só o seu progresso de estudo: você ganha ao concluir lições e ao melhorar sua nota nos quizzes.',
    )
  })

  async function submitQuiz(xpAwarded: number) {
    const quiz: Quiz = {
      id: 'perfeita',
      lessonId: 'perfeita',
      pass: 1,
      questions: [
        {
          id: 'q1',
          type: 'true_false',
          prompt: 'Pergunta?',
          options: [
            { id: 'true', text: 'Verdadeiro' },
            { id: 'false', text: 'Falso' },
          ],
        },
      ],
      editorial: draftEditorial(),
    }
    const result: QuizAttemptResult = {
      id: 3,
      submittedAt: '2026-11-17T00:00:00Z',
      correct: 1,
      total: 1,
      pass: 1,
      passed: true,
      lessonCompleted: true,
      xpAwarded,
      saved: true,
      results: [
        { questionId: 'q1', chosenOptionId: 'true', correctOptionId: 'true', isCorrect: true, explanation: 'Porque sim.' },
      ],
    }
    renderApp(`${lessonUrl}/perfeita/quiz`, empty, [lesson('perfeita', 'perfeita')], {
      quizzes: [quiz],
      attemptResult: result,
    })

    fireEvent.click(await screen.findByLabelText('Verdadeiro'))
    fireEvent.click(screen.getByRole('button', { name: 'Enviar respostas' }))
  }

  it('shows the 130 XP earned by a first perfect attempt', async () => {
    await submitQuiz(130)
    expect(await screen.findByText('+130 XP')).toBeTruthy()
  })

  it('shows +0 XP when an attempt does not beat the best score', async () => {
    await submitQuiz(0)
    expect(await screen.findByText(/\+0 XP/)).toBeTruthy()
  })
})
