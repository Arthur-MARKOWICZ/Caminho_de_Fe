import { cleanup, fireEvent, screen, within } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'

import type { Timeline, TimelineEvent } from '@/lib/api'
import { draftEditorial, lesson, progressWith, renderApp } from '@/test/renderApp'

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})

const timeline: Timeline = {
  events: [
    { id: 'nascimento', title: 'Evento -4', summary: 'Resumo -4.', year: -4, approximate: true, dateLabel: 'c. 4 a.C.' },
    { id: 'edito-de-milao', title: 'Edito de Milão', summary: 'Resumo 313.', year: 313, approximate: false, dateLabel: '313' },
    { id: 'niceia', title: 'Evento 325', summary: 'Resumo 325.', year: 325, approximate: false, dateLabel: '325' },
    { id: 'cisma', title: 'Evento 1054', summary: 'Resumo 1054.', year: 1054, approximate: false, dateLabel: '1054' },
  ],
}

const events: TimelineEvent[] = [
  {
    ...timeline.events[1],
    bodyMarkdown: '## Contexto\n\nTexto do **evento**.',
    editorial: draftEditorial('historica'),
    related: [],
  },
]

const empty = progressWith([])

function renderTimeline(path = '/linha-do-tempo', data: Timeline = timeline) {
  return renderApp(path, empty, [], { timeline: data, timelineEvents: events })
}

describe('timeline page', () => {
  it('groups events under their century in order', async () => {
    renderTimeline()
    await screen.findByText('Edito de Milão')

    const headings = screen.getAllByRole('heading', { level: 2 }).map((h) => h.textContent)
    expect(headings).toEqual(['Século I a.C.', 'Século IV', 'Século XI'])

    const fourth = screen.getByRole('heading', { name: 'Século IV' }).closest('section')!
    expect(within(fourth).getByText('Edito de Milão')).toBeTruthy()
    expect(within(fourth).getByText('Evento 325')).toBeTruthy()
    expect(within(fourth).queryByText('Evento 1054')).toBeNull()
    expect(screen.getByText('c. 4 a.C.')).toBeTruthy()
  })

  it('gives each century an anchor and a link in the century strip', async () => {
    renderTimeline()
    await screen.findByText('Edito de Milão')

    const strip = screen.getByRole('navigation', { name: 'Séculos' })
    const links = within(strip).getAllByRole('link')
    expect(links.map((a) => a.textContent)).toEqual(['Século I a.C.', 'Século IV', 'Século XI'])
    expect(links.map((a) => a.getAttribute('href'))).toEqual([
      '#seculo-i-ac',
      '#seculo-iv',
      '#seculo-xi',
    ])
    expect(document.getElementById('seculo-iv')?.textContent).toContain('Edito de Milão')

    // The first century starts as the visible one; choosing another moves the mark.
    expect(links[0].getAttribute('aria-current')).toBe('true')
    fireEvent.click(links[2])
    expect(links[2].getAttribute('aria-current')).toBe('true')
    expect(links[0].getAttribute('aria-current')).toBeNull()
  })

  it('links each event to its page', async () => {
    renderTimeline()
    const link = await screen.findByRole('link', { name: 'Edito de Milão' })
    expect(link.getAttribute('href')).toBe('/linha-do-tempo/edito-de-milao')
  })

  it('says when there are no events', async () => {
    renderTimeline('/linha-do-tempo', { events: [] })
    expect(await screen.findByText('Nenhum acontecimento ainda.')).toBeTruthy()
  })
})

describe('timeline event page', () => {
  it('opens an event from the list with date and rendered explanation', async () => {
    renderTimeline()
    fireEvent.click(await screen.findByText('Edito de Milão'))

    expect(await screen.findByRole('heading', { name: 'Contexto' })).toBeTruthy()
    expect(screen.getByText('evento').tagName).toBe('STRONG')
    expect(screen.getByText('313')).toBeTruthy()
    expect(screen.getByRole('link', { name: /Voltar à linha do tempo/ }).getAttribute('href')).toBe(
      '/linha-do-tempo',
    )
  })

  it('shows not found for an unknown event', async () => {
    renderTimeline('/linha-do-tempo/inexistente')
    expect(await screen.findByText('Acontecimento não encontrado.')).toBeTruthy()
  })
})

describe('header', () => {
  it('links to the timeline from a lesson screen', async () => {
    renderApp('/trilhas/t1/cursos/c1/modulos/m1/licoes/sem-quiz', empty, [
      lesson('sem-quiz', null),
    ])
    await screen.findByText('Corpo.')
    expect(screen.getByRole('link', { name: 'Linha do tempo' }).getAttribute('href')).toBe(
      '/linha-do-tempo',
    )
  })
})

describe('load failures', () => {
  it('shows the server-failure message after retries when the API answers 500', async () => {
    renderApp('/linha-do-tempo', empty, [], {
      handle: (url) => (url === '/api/v1/timeline' ? new Response('{}', { status: 500 }) : undefined),
    })
    // Default test client has retry: false, so the error is immediate.
    expect(await screen.findByText(/O servidor teve um problema/)).toBeTruthy()
    expect(screen.getByRole('button', { name: 'Tentar de novo' })).toBeTruthy()
  })

  it('keeps the header and clears the error when navigating away from a throwing route', async () => {
    renderApp('/linha-do-tempo', empty, [], { timeline: { events: null as never } })
    expect(await screen.findByText('Algo deu errado.', { exact: false })).toBeTruthy()
    fireEvent.click(screen.getAllByRole('link', { name: 'Glossário' })[0])
    expect(await screen.findByRole('heading', { name: 'Glossário' })).toBeTruthy()
    expect(screen.queryByText('Algo deu errado.', { exact: false })).toBeNull()
  })
})
