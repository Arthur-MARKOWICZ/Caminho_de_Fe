import { cleanup, screen, within } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'

import type { Lesson, LibraryEntry, TimelineEvent } from '@/lib/api'
import { draftEditorial, lesson, progressWith, renderApp } from '@/test/renderApp'

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})

const related = [
  { kind: 'timeline', id: 'concilio-de-trento', title: 'Concílio de Trento', path: '/linha-do-tempo/concilio-de-trento' },
  { kind: 'glossary', id: 'eucaristia', title: 'Eucaristia', path: '/glossario/eucaristia' },
] as const

const entry = (items: LibraryEntry['related']): LibraryEntry => ({
  id: 'cruz', title: 'Cruz', categoryId: 'simbolos', summary: 'Sinal.', bodyMarkdown: 'Texto da cruz.',
  editorial: draftEditorial(), related: items,
})
const event = (items: TimelineEvent['related']): TimelineEvent => ({
  id: 'niceia', title: 'Niceia', summary: 'Concílio.', year: 325, approximate: false, dateLabel: '325',
  bodyMarkdown: 'Explicação.', editorial: draftEditorial('historica'), related: items,
})

describe('Para aprofundar block', () => {
  it('lists the items in order on the lesson page', async () => {
    const withRelated: Lesson = { ...lesson('sem-quiz', null), related: [...related] }
    renderApp('/trilhas/t1/cursos/c1/modulos/m1/licoes/sem-quiz', progressWith([]), [withRelated])
    const block = (await screen.findByRole('heading', { name: 'Para aprofundar' })).closest('section')!
    const links = within(block).getAllByRole('link')
    expect(links.map((a) => a.textContent)).toEqual(['Concílio de Trento', 'Eucaristia'])
    expect(links[1].getAttribute('href')).toBe('/glossario/eucaristia')
  })

  it('shows the block on library entry and event pages, and hides it when empty', async () => {
    renderApp('/biblioteca/cruz', progressWith([]), [], { libraryEntries: [entry([...related])] })
    await screen.findByRole('heading', { name: 'Para aprofundar' })
    cleanup()
    renderApp('/linha-do-tempo/niceia', progressWith([]), [], { timelineEvents: [event([...related])] })
    await screen.findByRole('heading', { name: 'Para aprofundar' })
    cleanup()
    renderApp('/linha-do-tempo/niceia', progressWith([]), [], { timelineEvents: [event([])] })
    await screen.findByText('Explicação.')
    expect(screen.queryByText('Para aprofundar')).toBeNull()
  })
})
