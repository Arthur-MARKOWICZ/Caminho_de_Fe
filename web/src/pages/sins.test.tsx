import { cleanup, fireEvent, screen, within } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'

import type { Sin, SinList } from '@/lib/api'
import { draftEditorial, lesson, progressWith, renderApp } from '@/test/renderApp'

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
  document.title = ''
})

const empty = progressWith([])
const penance = '/trilhas/sacramentos/cursos/os-sete-sacramentos/modulos/cura/licoes/penitencia-e-reconciliacao'

const list: SinList = {
  sins: [
    { id: 'soberba', title: 'Soberba', summary: 'Resumo da soberba.', nature: 'doutrinaria' },
    { id: 'avareza', title: 'Avareza', summary: 'Resumo da avareza.', nature: 'doutrinaria' },
    { id: 'inveja', title: 'Inveja', summary: 'Resumo da inveja.', nature: 'doutrinaria' },
  ],
}

const inveja: Sin = {
  id: 'inveja',
  title: 'Inveja',
  summary: 'Resumo da inveja.',
  bodyMarkdown: `Explicação **da inveja**. [Penitência e Reconciliação](${penance})`,
  temptation: 'Sentir a tentação não é pecar.',
  virtue: { name: 'Caridade', about: 'Alegrar-se com o bem do outro.' },
  dailyLife: ['Comparar-se sem parar.'],
  steps: ['Agradecer pelo bem alheio.'],
  examination: ['Desejei o mal de alguém?'],
  editorial: draftEditorial('doutrinaria'),
  related: [{ kind: 'prayer', id: 'ato-de-contricao', title: 'Ato de Contrição', path: '/oracoes/ato-de-contricao' }],
}

function renderSins(path = '/pecados-capitais', data: SinList = list) {
  return renderApp(path, empty, [], {
    handle: (url) => {
      if (url === '/api/v1/sins') return Response.json(data)
      if (url === '/api/v1/sins/inveja') return Response.json(inveja)
      if (url.startsWith('/api/v1/sins/')) return Response.json({ error: 'sin_not_found' }, { status: 404 })
      return undefined
    },
  })
}

describe('capital sins pages', () => {
  it('lists the sins in the API order with summary and link', async () => {
    renderSins()
    await screen.findByRole('link', { name: 'Soberba' })
    const rows = within(screen.getByRole('list', { name: 'Pecados capitais' })).getAllByRole('listitem')
    expect(rows.map((r) => within(r).getAllByRole('link')[0].textContent)).toEqual(['Soberba', 'Avareza', 'Inveja'])
    expect(rows[2].textContent).toContain('Resumo da inveja.')
    expect(within(rows[2]).getByRole('link').getAttribute('href')).toBe('/pecados-capitais/inveja')
    expect(document.title).toBe('Pecados capitais · Caminhos da Fé')
  })

  it('says when there are no sins', async () => {
    renderSins('/pecados-capitais', { sins: [] })
    expect(await screen.findByText('Nenhum pecado capital ainda.')).toBeTruthy()
  })

  it('is reachable from the header', async () => {
    renderApp('/trilhas/t1/cursos/c1/modulos/m1/licoes/sem-quiz', empty, [lesson('sem-quiz', null)])
    await screen.findByText('Corpo.')
    expect(screen.getByRole('link', { name: 'Pecados capitais' }).getAttribute('href')).toBe('/pecados-capitais')
  })

  it('opens a sin from the list and shows every part, without tracking controls', async () => {
    renderSins()
    fireEvent.click(await screen.findByRole('link', { name: 'Inveja' }))
    expect(await screen.findByRole('heading', { level: 1, name: 'Inveja' })).toBeTruthy()
    expect(screen.getByText('da inveja').tagName).toBe('STRONG')
    expect(screen.getByText('Caridade')).toBeTruthy()
    expect(screen.getByText('Alegrar-se com o bem do outro.')).toBeTruthy()
    expect(screen.getByRole('link', { name: 'Penitência e Reconciliação' }).getAttribute('href')).toBe(penance)
    const block = screen.getByRole('heading', { name: 'Para aprofundar' }).closest('section')!
    expect(within(block).getByRole('link', { name: 'Ato de Contrição' }).getAttribute('href')).toBe('/oracoes/ato-de-contricao')
    expect(document.title).toBe('Inveja · Pecados capitais · Caminhos da Fé')
    expect(screen.queryByRole('checkbox')).toBeNull()
    expect(screen.queryByRole('button', { name: /favorit/i })).toBeNull()
    expect(screen.queryByText(/Reportar um problema/)).toBeNull()
  })

  it('labels the suggestions and shows the temptation note before the questions', async () => {
    renderSins('/pecados-capitais/inveja')
    const suggestions = (await screen.findByRole('heading', { name: 'Sugestões práticas' })).closest('section')!
    for (const name of ['No dia a dia', 'Como combater', 'Exame de consciência']) {
      expect(within(suggestions).getByRole('heading', { name })).toBeTruthy()
    }
    for (const text of ['Comparar-se sem parar.', 'Agradecer pelo bem alheio.', 'Desejei o mal de alguém?']) {
      expect(within(suggestions).getByText(text)).toBeTruthy()
    }
    const note = screen.getByText('Sentir a tentação não é pecar.')
    const question = screen.getByText('Desejei o mal de alguém?')
    expect(note.compareDocumentPosition(question) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
    expect(suggestions.contains(note)).toBe(false)
  })

  it('shows not found for an unknown sin, with a way back', async () => {
    renderSins('/pecados-capitais/nao-existe')
    expect(await screen.findByText('Pecado capital não encontrado.')).toBeTruthy()
    expect(screen.getByRole('link', { name: /Voltar aos pecados capitais/ }).getAttribute('href')).toBe('/pecados-capitais')
  })

  it('shows a sin search result with its label and link', async () => {
    renderApp('/busca?q=inveja', empty, [], {
      handle: (url) =>
        url.startsWith('/api/v1/search')
          ? Response.json({ total: 1, results: [{ kind: 'sin', id: 'inveja', title: 'Inveja', snippet: 'Resumo.', path: '/pecados-capitais/inveja' }] })
          : undefined,
    })
    const row = (await screen.findByRole('link', { name: 'Inveja' })).closest('li')!
    expect(row.textContent).toContain('Pecado capital')
    expect(within(row).getByRole('link').getAttribute('href')).toBe('/pecados-capitais/inveja')
  })
})
