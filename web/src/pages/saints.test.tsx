import { cleanup, fireEvent, screen, within } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'

import type { Lesson, Saint, SaintList } from '@/lib/api'
import { draftEditorial, lesson, progressWith, renderApp } from '@/test/renderApp'

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
  document.title = ''
})

const empty = progressWith([])

const list: SaintList = {
  saints: [
    { id: 'santa-clara', title: 'Santa Clara', summary: 'Resumo de Clara.', nature: 'historica' },
    { id: 'santo-agostinho', title: 'Santo Agostinho', summary: 'Resumo de Agostinho.', nature: 'historica' },
    { id: 'santo-antonio', title: 'Santo Antônio', summary: 'Resumo de Antônio.', nature: 'historica' },
  ],
}

const agostinho: Saint = {
  id: 'santo-agostinho',
  title: 'Santo Agostinho',
  summary: 'Resumo de Agostinho.',
  knownFor: 'Bispo e teólogo.',
  bodyMarkdown: 'Vida **narrada** aqui.',
  epoch: 'séc. IV–V',
  tradition: 'Conta-se que **algo** aconteceu.',
  patronage: ['Teólogos'],
  works: [{ title: 'Confissões', about: 'Narra o caminho do autor até a fé.' }],
  prayer: { name: 'Oração de teste', about: 'Pede algo simples.' },
  editorial: {
    nature: 'historica',
    references: [{ kind: 'magisterio', citation: 'Doc 1' }],
    status: 'published',
  },
  related: [{ kind: 'prayer', id: 'ave-maria', title: 'Ave-Maria', path: '/oracoes/ave-maria' }],
}

const clara: Saint = {
  id: 'santa-clara',
  title: 'Santa Clara',
  summary: 'Resumo de Clara.',
  knownFor: 'Fundadora.',
  bodyMarkdown: 'Vida simples.',
  patronage: [],
  works: [],
  editorial: draftEditorial('historica'),
  related: [],
}

function renderSaints(path = '/santos', data: SaintList = list) {
  return renderApp(path, empty, [], { saints: data, saintDetails: [agostinho, clara] })
}

describe('saints page', () => {
  it('lists the saints in the API order, each with summary and link', async () => {
    renderSaints()
    const link = await screen.findByRole('link', { name: 'Santa Clara' })
    expect(link.getAttribute('href')).toBe('/santos/santa-clara')
    const rows = within(screen.getByRole('list', { name: 'Santos' })).getAllByRole('listitem')
    expect(rows.map((r) => within(r).getAllByRole('link')[0].textContent)).toEqual([
      'Santa Clara',
      'Santo Agostinho',
      'Santo Antônio',
    ])
    expect(rows[0].textContent).toContain('Resumo de Clara.')
    expect(document.title).toBe('Santos · Caminhos da Fé')
  })

  it('filters by name', async () => {
    renderSaints()
    await screen.findByRole('link', { name: 'Santa Clara' })
    fireEvent.change(screen.getByLabelText('Buscar pelo nome'), { target: { value: 'agostinho' } })
    expect(screen.getByRole('link', { name: 'Santo Agostinho' })).toBeTruthy()
    expect(screen.queryByRole('link', { name: 'Santa Clara' })).toBeNull()
  })

  it('filters ignoring accents and case', async () => {
    renderSaints()
    await screen.findByRole('link', { name: 'Santa Clara' })
    fireEvent.change(screen.getByLabelText('Buscar pelo nome'), { target: { value: 'ANTONIO' } })
    expect(screen.getByRole('link', { name: 'Santo Antônio' })).toBeTruthy()
    expect(screen.queryByRole('link', { name: 'Santo Agostinho' })).toBeNull()
  })

  it('says no saint was found when the filter matches none', async () => {
    renderSaints()
    await screen.findByRole('link', { name: 'Santa Clara' })
    fireEvent.change(screen.getByLabelText('Buscar pelo nome'), { target: { value: 'zzz' } })
    expect(screen.getByText('Nenhum santo encontrado.')).toBeTruthy()
    expect(screen.queryByRole('list', { name: 'Santos' })).toBeNull()
  })

  it('says when there are no saints', async () => {
    renderSaints('/santos', { saints: [] })
    expect(await screen.findByText('Nenhum santo ainda.')).toBeTruthy()
  })

  it('is reachable from the header of a lesson screen', async () => {
    renderApp('/trilhas/t1/cursos/c1/modulos/m1/licoes/sem-quiz', empty, [lesson('sem-quiz', null)], {
      saints: list,
    })
    await screen.findByText('Corpo.')
    const link = screen.getByRole('link', { name: 'Santos' })
    expect(link.getAttribute('href')).toBe('/santos')
    fireEvent.click(link)
    expect(await screen.findByRole('heading', { level: 1, name: 'Santos' })).toBeTruthy()
  })
})

describe('saint page', () => {
  it('shows title, epoch, known-for, patronage and the life', async () => {
    renderSaints()
    fireEvent.click(await screen.findByRole('link', { name: 'Santo Agostinho' }))
    expect(await screen.findByRole('heading', { level: 1, name: 'Santo Agostinho' })).toBeTruthy()
    expect(screen.getByText('séc. IV–V')).toBeTruthy()
    expect(screen.getByText('Bispo e teólogo.')).toBeTruthy()
    expect(screen.getByText('Teólogos')).toBeTruthy()
    expect(screen.getByText('narrada').tagName).toBe('STRONG')
    expect(screen.getByRole('link', { name: /Voltar aos santos/ }).getAttribute('href')).toBe('/santos')
    expect(document.title).toBe('Santo Agostinho · Santos · Caminhos da Fé')
    expect(screen.queryByRole('button', { name: /Favoritar|favorito/i })).toBeNull()
    expect(screen.queryByText(/Reportar um problema/)).toBeNull()
  })

  it('shows the tradition apart from the life', async () => {
    renderSaints('/santos/santo-agostinho')
    const tradition = (await screen.findByRole('heading', { name: 'Segundo a tradição' })).closest('section')!
    const life = screen.getByRole('heading', { name: 'Vida' }).closest('section')!
    expect(within(tradition).getByText('algo')).toBeTruthy()
    expect(life.contains(tradition)).toBe(false)
    expect(within(life).queryByText('algo')).toBeNull()
  })

  it('shows works with what they are about, and the prayer described', async () => {
    renderSaints('/santos/santo-agostinho')
    const works = (await screen.findByRole('heading', { name: 'Obras' })).closest('section')!
    expect(within(works).getByText('Confissões')).toBeTruthy()
    expect(within(works).getByText('Narra o caminho do autor até a fé.')).toBeTruthy()
    const prayer = screen.getByRole('heading', { name: 'Oração associada' }).closest('section')!
    expect(within(prayer).getByText('Oração de teste')).toBeTruthy()
    expect(within(prayer).getByText('Pede algo simples.')).toBeTruthy()
  })

  it('leaves no empty heading for missing optional parts', async () => {
    renderSaints('/santos/santa-clara')
    await screen.findByText('Vida simples.')
    for (const name of ['Segundo a tradição', 'Obras', 'Oração associada', 'Patrono de']) {
      expect(screen.queryByRole('heading', { name })).toBeNull()
    }
    expect(screen.queryByText('Para aprofundar')).toBeNull()
  })

  it('shows nature, references and a related prayer', async () => {
    renderSaints('/santos/santo-agostinho')
    await screen.findByText('Bispo e teólogo.')
    expect(screen.getByText('Histórica')).toBeTruthy()
    expect(screen.getByText(/Doc 1/)).toBeTruthy()
    const block = screen.getByRole('heading', { name: 'Para aprofundar' }).closest('section')!
    expect(within(block).getByText('Oração')).toBeTruthy()
    expect(within(block).getByRole('link', { name: 'Ave-Maria' }).getAttribute('href')).toBe('/oracoes/ave-maria')
  })

  it('shows not found for an unknown saint, with a way back', async () => {
    renderSaints('/santos/nao-existe')
    expect(await screen.findByText('Santo não encontrado.')).toBeTruthy()
    expect(screen.getByRole('link', { name: /Voltar aos santos/ }).getAttribute('href')).toBe('/santos')
  })
})

describe('related and search with saints', () => {
  it('links a lesson related saint to /santos/<id>', async () => {
    const withSaint: Lesson = {
      ...lesson('sem-quiz', null),
      related: [{ kind: 'saint', id: 'santa-clara', title: 'Santa Clara', path: '/santos/santa-clara' }],
    }
    renderApp('/trilhas/t1/cursos/c1/modulos/m1/licoes/sem-quiz', empty, [withSaint])
    const block = (await screen.findByRole('heading', { name: 'Para aprofundar' })).closest('section')!
    expect(within(block).getByText('Santo')).toBeTruthy()
    expect(within(block).getByRole('link', { name: 'Santa Clara' }).getAttribute('href')).toBe('/santos/santa-clara')
  })

  it('shows a saint search result with its label and link', async () => {
    renderApp('/busca?q=agostinho', empty, [], {
      handle: (url) =>
        url.startsWith('/api/v1/search')
          ? Response.json({
              total: 1,
              results: [{ kind: 'saint', id: 'santo-agostinho', title: 'Santo Agostinho', snippet: 'Resumo.', path: '/santos/santo-agostinho' }],
            })
          : undefined,
    })
    const row = (await screen.findByRole('link', { name: 'Santo Agostinho' })).closest('li')!
    expect(row.textContent).toContain('Santo')
    expect(within(row).getByRole('link').getAttribute('href')).toBe('/santos/santo-agostinho')
  })
})
