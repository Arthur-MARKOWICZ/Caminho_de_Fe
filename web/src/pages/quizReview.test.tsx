import { cleanup, screen, within } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'

import {
  lesson,
  progressWith,
  quizProgress,
  renderApp,
} from '@/test/renderApp'

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})

const reviewProgress = progressWith(
  [
    quizProgress('com-erros', 'passed_with_errors', 2, 3),
    quizProgress('perfeita', 'perfect', 3, 3),
  ],
  ['com-erros', 'perfeita'],
)

function lessonCard(title: string): HTMLElement {
  const link = screen.getByText(title).closest('a')
  if (!link) {
    throw new Error(`no link for ${title}`)
  }
  return link
}

describe('module lesson list', () => {
  it('shows completed and review marks on a passed-with-errors lesson', async () => {
    renderApp('/trilhas/t1/cursos/c1/modulos/m1', reviewProgress)

    await screen.findByText('Lição com erros')
    const card = lessonCard('Lição com erros')
    expect(within(card).getByText('Concluída')).toBeTruthy()
    expect(within(card).getByText('Revisar')).toBeTruthy()
  })

  it('does not mark a perfect lesson or a lesson without attempts for review', async () => {
    renderApp('/trilhas/t1/cursos/c1/modulos/m1', reviewProgress)
    await screen.findByText('Lição perfeita')

    const perfect = lessonCard('Lição perfeita')
    expect(within(perfect).getByText('Concluída')).toBeTruthy()
    expect(within(perfect).queryByText('Revisar')).toBeNull()

    const noQuiz = lessonCard('Lição sem quiz')
    expect(within(noQuiz).queryByText('Concluída')).toBeNull()
    expect(within(noQuiz).queryByText('Revisar')).toBeNull()
  })
})

describe('lesson screen', () => {
  it('offers the quiz instead of manual completion and marks review', async () => {
    renderApp(
      '/trilhas/t1/cursos/c1/modulos/m1/licoes/com-erros',
      reviewProgress,
      [lesson('com-erros', 'com-erros')],
    )

    const quizLink = await screen.findByRole('link', { name: 'Refazer quiz' })
    expect(quizLink.getAttribute('href')).toBe(
      '/trilhas/t1/cursos/c1/modulos/m1/licoes/com-erros/quiz',
    )
    expect(screen.queryByRole('button', { name: /concluída/i })).toBeNull()
    expect(screen.getByText(/Melhor resultado: 2\/3 \(Aprovado com erros\)/)).toBeTruthy()
    expect(screen.getByText(/Revisar: refaça o quiz/)).toBeTruthy()
  })

  it('keeps the manual complete control on a lesson without quiz', async () => {
    renderApp(
      '/trilhas/t1/cursos/c1/modulos/m1/licoes/sem-quiz',
      reviewProgress,
      [lesson('sem-quiz', null)],
    )

    expect(
      await screen.findByRole('button', { name: 'Marcar como concluída' }),
    ).toBeTruthy()
    expect(screen.queryByRole('link', { name: /quiz/i })).toBeNull()
  })
})

describe('review page', () => {
  it('lists failed and passed-with-errors lessons with state, best score and quiz link', async () => {
    renderApp(
      '/revisar',
      progressWith([
        quizProgress('com-erros', 'passed_with_errors', 2, 3),
        quizProgress('sem-quiz', 'failed', 0, 2),
        quizProgress('perfeita', 'perfect', 3, 3),
      ]),
    )

    expect(await screen.findByText('Lição com erros')).toBeTruthy()
    expect(screen.getByText(/Aprovado com erros · melhor resultado 2\/3/)).toBeTruthy()
    expect(screen.getByText(/Reprovado · melhor resultado 0\/2/)).toBeTruthy()
    expect(screen.queryByText('Lição perfeita')).toBeNull()

    const links = screen.getAllByRole('link', { name: 'Refazer quiz' })
    expect(links.map((link) => link.getAttribute('href'))).toEqual([
      '/trilhas/t1/cursos/c1/modulos/m1/licoes/com-erros/quiz',
      '/trilhas/t1/cursos/c1/modulos/m1/licoes/sem-quiz/quiz',
    ])
  })

  it('says there is nothing to review when no quiz needs it', async () => {
    renderApp(
      '/revisar',
      progressWith([quizProgress('perfeita', 'perfect', 3, 3)]),
    )

    expect(await screen.findByText('Nada para revisar.')).toBeTruthy()
  })

  it('is reachable from the header on every screen', async () => {
    renderApp('/trilhas/t1/cursos/c1/modulos/m1', reviewProgress)

    const link = await screen.findByRole('link', { name: 'Para revisar' })
    expect(link.getAttribute('href')).toBe('/revisar')
  })
})
