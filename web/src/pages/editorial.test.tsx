import { cleanup, screen, within } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'

import type { Editorial, LibraryEntry, Quiz, TimelineEvent } from '@/lib/api'
import { draftEditorial, lesson, progressWith, renderApp } from '@/test/renderApp'

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})

const empty = progressWith([])
const lessonPath = '/trilhas/t1/cursos/c1/modulos/m1/licoes'

const published: Editorial = {
  nature: 'historica',
  references: [
    { kind: 'biblia', citation: 'Mt 28,19' },
    { kind: 'catecismo', citation: '§1213', url: 'https://www.vatican.va/cic' },
  ],
  editor: 'Equipe editorial',
  theme: 'Sacramentos',
  publishedOn: '2026-05-01',
  lastReviewedOn: '2026-06-10',
  status: 'published',
}

function editorialRegion() {
  return screen.getByRole('region', { name: 'Informações editoriais' })
}

describe('editorial block on detail screens', () => {
  it('shows nature, dates and grouped references on a lesson', async () => {
    renderApp(`${lessonPath}/sem-quiz`, empty, [
      { ...lesson('sem-quiz', null), editorial: published },
    ])
    await screen.findByText('Corpo.')
    // The nature is a tag above the title; dates and sources close the article.
    const article = screen.getByRole('article')
    expect(within(article).getByText('Histórica')).toBeTruthy()
    const region = editorialRegion()
    expect(within(region).getByText('01/05/2026')).toBeTruthy()
    expect(within(region).getByText('10/06/2026')).toBeTruthy()
    expect(within(region).getByRole('heading', { name: 'Fontes' })).toBeTruthy()
    const groups = within(region)
      .getAllByText(/^(Catecismo|Bíblia)$/)
      .map((el) => el.textContent)
    expect(groups).toEqual(['Catecismo', 'Bíblia'])
    expect(screen.getByRole('link', { name: '2 fontes' }).getAttribute('href')).toBe('#fontes')
  })

  it('does not show the draft status', async () => {
    renderApp(`${lessonPath}/sem-quiz`, empty, [lesson('sem-quiz', null)])
    await screen.findByText('Corpo.')
    expect(within(screen.getByRole('article')).getByText('Interpretativa')).toBeTruthy()
    expect(screen.queryByText(/rascunho|draft/i)).toBeNull()
    // Without sources or dates there is nothing to close the article with.
    expect(screen.queryByRole('region', { name: 'Informações editoriais' })).toBeNull()
  })

  it('shows the nature on a library entry', async () => {
    const entry: LibraryEntry = {
      id: 'cruz',
      title: 'Cruz',
      categoryId: 'simbolos',
      summary: 'Sinal.',
      bodyMarkdown: 'Texto da cruz.',
      editorial: draftEditorial('doutrinaria'),
      related: [],
    }
    renderApp('/biblioteca/cruz', empty, [], { libraryEntries: [entry] })
    await screen.findByText('Texto da cruz.')
    expect(within(screen.getByRole('article')).getByText('Doutrinária')).toBeTruthy()
  })

  it('shows only the nature on a timeline event without revision data', async () => {
    const event: TimelineEvent = {
      id: 'niceia',
      title: 'Niceia',
      summary: 'Concílio.',
      year: 325,
      approximate: false,
      dateLabel: '325',
      bodyMarkdown: 'Explicação.',
      editorial: draftEditorial('historica'),
      related: [],
    }
    renderApp('/linha-do-tempo/niceia', empty, [], { timelineEvents: [event] })
    await screen.findByText('Explicação.')
    expect(within(screen.getByRole('article')).getByText('Histórica')).toBeTruthy()
    expect(screen.queryByText(/Publicado em|Revisado em|Fontes|fontes/)).toBeNull()
  })

  it('shows the nature on the quiz screen', async () => {
    const quiz: Quiz = {
      id: 'com-erros',
      lessonId: 'com-erros',
      pass: 1,
      questions: [{ id: 'q1', type: 'true_false', prompt: 'Pergunta?', options: [] }],
      editorial: draftEditorial('interpretativa'),
    }
    renderApp(`${lessonPath}/com-erros/quiz`, empty, [lesson('com-erros', 'com-erros')], {
      quizzes: [quiz],
    })
    expect(await screen.findByText('Interpretativa')).toBeTruthy()
    expect(screen.queryByRole('region', { name: 'Informações editoriais' })).toBeNull()
  })
})
