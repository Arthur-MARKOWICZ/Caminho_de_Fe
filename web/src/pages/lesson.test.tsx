import { cleanup, fireEvent, screen, waitFor, within } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'

import type { Lesson, Quiz } from '@/lib/api'
import { draftEditorial, lesson, progressWith, renderApp } from '@/test/renderApp'

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})

const lessonUrl = '/trilhas/t1/cursos/c1/modulos/m1/licoes'

const article: Lesson = {
  id: 'perfeita',
  title: 'Lição perfeita',
  readingMinutes: 9,
  quizId: null,
  related: [],
  editorial: {
    ...draftEditorial('historica'),
    references: [{ kind: 'biblia', citation: 'Mt 28,19' }],
  },
  bodyMarkdown: [
    '#   lição  PERFEITA ',
    '',
    'Abertura da lição.',
    '',
    '## Os mosteiros',
    '',
    'Texto um.',
    '',
    '## As catedrais',
    '',
    'Texto dois.',
    '',
    '## Para guardar',
    '',
    '- Ponto um.',
    '- Ponto dois.',
  ].join('\n'),
}

describe('lesson article', () => {
  it('shows the title once, as the only h1, and sets the page title', async () => {
    renderApp(`${lessonUrl}/perfeita`, progressWith([]), [article])
    await screen.findByText('Abertura da lição.')
    const headings = screen.getAllByRole('heading', { level: 1 })
    expect(headings.map((h) => h.textContent)).toEqual(['Lição perfeita'])
    expect(document.title).toBe('Lição perfeita · Trilha · Caminhos da Fé')
  })

  it('keeps a leading heading that differs from the title', async () => {
    renderApp(`${lessonUrl}/perfeita`, progressWith([]), [
      { ...article, bodyMarkdown: '# Outro título\n\nTexto.' },
    ])
    await screen.findByText('Texto.')
    expect(screen.getAllByRole('heading', { level: 1 })).toHaveLength(2)
  })

  it('shows one row of tags: nature, minutes and an anchor to the sources', async () => {
    renderApp(`${lessonUrl}/perfeita`, progressWith([]), [article])
    await screen.findByText('Abertura da lição.')
    expect(screen.getByText('Histórica')).toBeTruthy()
    expect(screen.getByText('9 min')).toBeTruthy()
    const anchor = screen.getByRole('link', { name: '1 fonte' })
    fireEvent.click(anchor)
    expect(document.activeElement).toBe(screen.getByRole('heading', { name: 'Fontes' }))
  })

  it('numbers the sections and turns "Para guardar" into a summary block', async () => {
    renderApp(`${lessonUrl}/perfeita`, progressWith([]), [article])
    await screen.findByText('Abertura da lição.')
    expect(screen.getByText('Abertura da lição.').className).toContain('lesson-lead')
    const sections = screen.getAllByRole('heading', { level: 2 }).slice(0, 2)
    expect(sections.map((h) => h.textContent)).toEqual(['01Os mosteiros', '02As catedrais'])

    const summaryHeading = screen.getByRole('heading', { name: 'Para guardar' })
    expect(summaryHeading.textContent).toBe('Para guardar')
    const summary = summaryHeading.closest('section')!
    expect(summary.className).toContain('lesson-summary')
    expect(within(summary).getByText('Ponto dois.')).toBeTruthy()
  })

  it('shows breadcrumbs and a module summary with the current lesson', async () => {
    renderApp(`${lessonUrl}/perfeita`, progressWith([], ['com-erros']), [article])
    await screen.findByText('Abertura da lição.')

    const crumbs = screen.getByRole('navigation', { name: 'Você está em' })
    expect(within(crumbs).getByText('Lição 02').getAttribute('aria-current')).toBe('page')

    const toc = screen.getByRole('navigation', { name: 'Sumário do módulo' })
    const current = within(toc).getByRole('link', { current: 'page' })
    expect(current.textContent).toContain('Lição perfeita')
    expect(current.textContent).toContain('→')
    for (const link of within(toc).getAllByRole('link')) {
      if (link !== current) expect(link.textContent).not.toContain('→')
    }
    expect(within(toc).getByRole('link', { name: /Lição com erros/ }).textContent).toContain('✓')

    const strip = within(toc).getByRole('button', { name: /Módulo · 2\/3/ })
    expect(strip.getAttribute('aria-expanded')).toBe('false')
    fireEvent.click(strip)
    expect(strip.getAttribute('aria-expanded')).toBe('true')
  })

  it('links to the previous and next lessons of the trail', async () => {
    renderApp(`${lessonUrl}/perfeita`, progressWith([]), [article])
    await screen.findByText('Abertura da lição.')
    const pager = screen.getByRole('navigation', { name: 'Lição anterior e próxima' })
    expect(
      within(pager).getByRole('link', { name: /Lição anterior/ }).getAttribute('href'),
    ).toBe(`${lessonUrl}/com-erros`)
    expect(within(pager).getByRole('link', { name: /Próxima lição/ }).getAttribute('href')).toBe(
      `${lessonUrl}/sem-quiz`,
    )
  })

  it('names the quiz action with its question count when the quiz loads', async () => {
    const quiz: Quiz = {
      id: 'com-erros',
      lessonId: 'com-erros',
      pass: 1,
      questions: [
        { id: 'q1', type: 'true_false', prompt: 'Um?', options: [] },
        { id: 'q2', type: 'true_false', prompt: 'Dois?', options: [] },
      ],
      editorial: draftEditorial(),
    }
    renderApp(`${lessonUrl}/com-erros`, progressWith([]), [lesson('com-erros', 'com-erros')], {
      quizzes: [quiz],
    })
    expect(await screen.findByRole('link', { name: 'Fazer o quiz (2 perguntas)' })).toBeTruthy()
    expect(screen.getByText(/A lição é concluída quando você é aprovado no quiz/)).toBeTruthy()
  })

  it('falls back to "Fazer o quiz" when the question count is unknown', async () => {
    renderApp(`${lessonUrl}/com-erros`, progressWith([]), [lesson('com-erros', 'com-erros')])
    await screen.findByText('Corpo.')
    await waitFor(() => expect(screen.getByRole('link', { name: 'Fazer o quiz' })).toBeTruthy())
  })

  it('says when the lesson is not listed', async () => {
    renderApp(`${lessonUrl}/inexistente`, progressWith([]))
    expect(await screen.findByRole('heading', { name: 'Lição não encontrada.' })).toBeTruthy()
  })
})
