import { cleanup, fireEvent, screen, within } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'

import type { Virtue, VirtueList } from '@/lib/api'
import { draftEditorial, lesson, progressWith, renderApp } from '@/test/renderApp'

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
  document.title = ''
})

const empty = progressWith([])

const list: VirtueList = {
  virtues: [
    { id: 'prudencia', title: 'Prudência', summary: 'Resumo da prudência.', group: 'cardeal', nature: 'doutrinaria' },
    { id: 'justica', title: 'Justiça', summary: 'Resumo da justiça.', group: 'cardeal', nature: 'doutrinaria' },
    { id: 'fe', title: 'Fé', summary: 'Resumo da fé.', group: 'teologal', nature: 'doutrinaria' },
  ],
}

const lessonHref = '/trilhas/t1/cursos/c1/modulos/m1/licoes/sem-quiz'

const prudencia: Virtue = {
  id: 'prudencia',
  title: 'Prudência',
  summary: 'Resumo da prudência.',
  group: 'cardeal',
  bodyMarkdown: `Ensino **da Igreja**.\n\n[Confissão](${lessonHref})`,
  practices: [
    { area: 'Família', example: 'Ouvir antes de decidir.' },
    { area: 'Internet', example: 'Conferir antes de repassar.' },
  ],
  opposites: { lack: 'Precipitação.', excess: 'Indecisão.' },
  purpose: 'Parar antes de responder.',
  examination: ['Decidi com pressa?', 'Pedi conselho?'],
  editorial: { nature: 'doutrinaria', references: [{ kind: 'magisterio', citation: 'CIC §1806' }], status: 'published' },
  related: [
    { kind: 'saint', id: 'sao-jose', title: 'São José', path: '/santos/sao-jose' },
    { kind: 'prayer', id: 'pai-nosso', title: 'Pai-Nosso', path: '/oracoes/pai-nosso' },
  ],
}

const fe: Virtue = {
  ...prudencia,
  id: 'fe',
  title: 'Fé',
  group: 'teologal',
  opposites: { lack: 'Descrença.' },
  editorial: draftEditorial('doutrinaria'),
  related: [],
}

function renderVirtues(path = '/virtudes', data: VirtueList = list) {
  return renderApp(path, empty, [lesson('sem-quiz', null)], { virtues: data, virtueDetails: [prudencia, fe] })
}

const titlesIn = (name: string) =>
  within(screen.getByRole('list', { name }))
    .getAllByRole('listitem')
    .map((row) => within(row).getAllByRole('link')[0].textContent)

describe('virtues page', () => {
  it('lists cardinal and theological virtues apart, in the API order', async () => {
    renderVirtues()
    const link = await screen.findByRole('link', { name: 'Prudência' })
    expect(link.getAttribute('href')).toBe('/virtudes/prudencia')
    expect(screen.getByRole('heading', { level: 1, name: 'Virtudes' })).toBeTruthy()
    expect(screen.getByRole('heading', { name: 'Cardeais' })).toBeTruthy()
    expect(screen.getByRole('heading', { name: 'Teologais' })).toBeTruthy()
    expect(titlesIn('Cardeais')).toEqual(['Prudência', 'Justiça'])
    expect(titlesIn('Teologais')).toEqual(['Fé'])
    expect(screen.getByText('Resumo da fé.')).toBeTruthy()
    expect(document.title).toBe('Virtudes · Caminhos da Fé')
  })

  it('says when there are no virtues', async () => {
    renderVirtues('/virtudes', { virtues: [] })
    expect(await screen.findByText('Nenhuma virtude ainda.')).toBeTruthy()
    expect(screen.queryByRole('heading', { name: 'Cardeais' })).toBeNull()
  })

  it('shows loading and then an error with retry', async () => {
    renderApp('/virtudes', empty, [], {
      handle: (url) => (url === '/api/v1/virtues' ? Response.json({ error: 'internal' }, { status: 500 }) : undefined),
    })
    expect(screen.getByText('Carregando as virtudes…')).toBeTruthy()
    expect(await screen.findByText('Não foi possível carregar as virtudes.')).toBeTruthy()
    expect(screen.getByRole('button', { name: 'Tentar de novo' })).toBeTruthy()
  })

  it('is reachable from the header', async () => {
    renderApp(lessonHref, empty, [lesson('sem-quiz', null)], { virtues: list })
    await screen.findByText('Corpo.')
    const link = screen.getByRole('link', { name: 'Virtudes' })
    expect(link.getAttribute('href')).toBe('/virtudes')
    fireEvent.click(link)
    expect(await screen.findByRole('heading', { level: 1, name: 'Virtudes' })).toBeTruthy()
  })
})

describe('virtue page', () => {
  it('shows the teaching first and the practical content under "Sugestões práticas"', async () => {
    renderVirtues('/virtudes/prudencia')
    const heading = await screen.findByRole('heading', { name: 'Sugestões práticas' })
    const practical = within(heading.closest('section')!)
    expect(screen.getByRole('heading', { level: 1, name: 'Prudência' })).toBeTruthy()
    for (const text of [
      'Família',
      'Ouvir antes de decidir.',
      'Conferir antes de repassar.',
      'Precipitação.',
      'Indecisão.',
      'Parar antes de responder.',
      'Decidi com pressa?',
      'Pedi conselho?',
    ]) {
      expect(practical.getByText(text)).toBeTruthy()
    }
    const teaching = screen.getByText('da Igreja')
    expect(heading.closest('section')!.contains(teaching)).toBe(false)
    expect(teaching.compareDocumentPosition(heading) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
    expect(screen.getByRole('link', { name: 'Confissão' }).getAttribute('href')).toBe(lessonHref)
    expect(document.title).toBe('Prudência · Virtudes · Caminhos da Fé')
  })

  it('shows related items and the editorial block, with a way back', async () => {
    renderVirtues('/virtudes/prudencia')
    const block = (await screen.findByRole('heading', { name: 'Para aprofundar' })).closest('section')!
    expect(within(block).getByRole('link', { name: 'São José' }).getAttribute('href')).toBe('/santos/sao-jose')
    expect(within(block).getByRole('link', { name: 'Pai-Nosso' }).getAttribute('href')).toBe('/oracoes/pai-nosso')
    expect(screen.getByText(/CIC §1806/)).toBeTruthy()
    expect(screen.getByRole('link', { name: /Voltar às virtudes/ }).getAttribute('href')).toBe('/virtudes')
  })

  it('offers no marking, favorite, report or XP', async () => {
    renderVirtues('/virtudes/prudencia')
    await screen.findByRole('heading', { name: 'Sugestões práticas' })
    const main = within(screen.getByRole('main'))
    expect(main.queryByRole('checkbox')).toBeNull()
    expect(main.queryByRole('button', { name: /favorit|marcar|concluir/i })).toBeNull()
    expect(main.queryByText(/Reportar um problema/)).toBeNull()
    expect(main.queryByText(/\bXP\b/)).toBeNull()
  })

  it('leaves out an excess the virtue does not declare', async () => {
    renderVirtues('/virtudes/fe')
    expect(await screen.findByText('Descrença.')).toBeTruthy()
    expect(screen.queryByText(/excesso/i)).toBeNull()
  })

  it('shows not found for an unknown virtue, with a way back', async () => {
    renderVirtues('/virtudes/inexistente')
    expect(await screen.findByText('Virtude não encontrada.')).toBeTruthy()
    expect(screen.getByRole('link', { name: /Voltar às virtudes/ }).getAttribute('href')).toBe('/virtudes')
  })
})
