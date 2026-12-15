import { cleanup, fireEvent, screen, within } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'

import type { Lesson, Prayer, PrayerList } from '@/lib/api'
import { draftEditorial, lesson, progressWith, renderApp } from '@/test/renderApp'

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
  document.title = ''
})

const empty = progressWith([])

const list: PrayerList = {
  prayers: [
    { id: 'ave-maria', title: 'Ave-Maria', summary: 'Resumo da Ave-Maria.', nature: 'doutrinaria' },
    { id: 'salve-rainha', title: 'Salve Rainha', summary: 'Resumo da Salve Rainha.', nature: 'interpretativa' },
  ],
}

const aveMaria: Prayer = {
  id: 'ave-maria',
  title: 'Ave-Maria',
  summary: 'Resumo da Ave-Maria.',
  bodyMarkdown: 'Primeiro verso,\nsegundo verso,\nterceiro verso.',
  origin: 'Origem **registrada** no Catecismo.',
  latin: 'Ave, Maria,\ngratia plena.',
  editorial: {
    nature: 'doutrinaria',
    references: [{ kind: 'biblia', citation: 'Lc 1,28' }],
    status: 'published',
  },
  related: [{ kind: 'prayer', id: 'salve-rainha', title: 'Salve Rainha', path: '/oracoes/salve-rainha' }],
}

const salve: Prayer = {
  id: 'salve-rainha',
  title: 'Salve Rainha',
  summary: 'Resumo da Salve Rainha.',
  bodyMarkdown: 'Verso único.',
  editorial: draftEditorial('interpretativa'),
  related: [],
}

function renderPrayers(path = '/oracoes', data: PrayerList = list) {
  return renderApp(path, empty, [], { prayers: data, prayerDetails: [aveMaria, salve] })
}

describe('prayers page', () => {
  it('lists the prayers in the API order, each with summary, nature and link', async () => {
    renderPrayers()
    const link = await screen.findByRole('link', { name: 'Ave-Maria' })
    expect(link.getAttribute('href')).toBe('/oracoes/ave-maria')
    const rows = within(screen.getByRole('list', { name: 'Orações' })).getAllByRole('listitem')
    expect(rows.map((r) => within(r).getAllByRole('link')[0].textContent)).toEqual(['Ave-Maria', 'Salve Rainha'])
    expect(rows[0].textContent).toContain('Resumo da Ave-Maria.')
    expect(rows[0].textContent).toContain('Doutrinária')
    expect(document.title).toBe('Orações · Caminhos da Fé')
  })

  it('says when there are no prayers', async () => {
    renderPrayers('/oracoes', { prayers: [] })
    expect(await screen.findByText('Nenhuma oração ainda.')).toBeTruthy()
  })

  it('is reachable from the header of a lesson screen', async () => {
    renderApp('/trilhas/t1/cursos/c1/modulos/m1/licoes/sem-quiz', empty, [lesson('sem-quiz', null)], {
      prayers: list,
    })
    await screen.findByText('Corpo.')
    const link = screen.getByRole('link', { name: 'Orações' })
    expect(link.getAttribute('href')).toBe('/oracoes')
    fireEvent.click(link)
    expect(await screen.findByRole('heading', { level: 1, name: 'Orações' })).toBeTruthy()
  })
})

describe('prayer page', () => {
  it('opens a prayer from the list with the verses on separate lines', async () => {
    renderPrayers()
    fireEvent.click(await screen.findByRole('link', { name: 'Ave-Maria' }))

    expect(await screen.findByRole('heading', { level: 1, name: 'Ave-Maria' })).toBeTruthy()
    const body = screen.getByText(/Primeiro verso/)
    expect(body.textContent).toBe('Primeiro verso,\nsegundo verso,\nterceiro verso.')
    expect(body.closest('.lesson-body')?.className).toContain('whitespace-pre-line')
    expect(screen.getByRole('link', { name: /Voltar às orações/ }).getAttribute('href')).toBe('/oracoes')
    expect(document.title).toBe('Ave-Maria · Orações · Caminhos da Fé')
    expect(screen.queryByRole('button', { name: /Favoritar|favorito/i })).toBeNull()
    expect(screen.queryByText(/Reportar um problema/)).toBeNull()
  })

  it('shows the Latin text marked as Latin and the origin when present', async () => {
    renderPrayers('/oracoes/ave-maria')
    const latinHeading = await screen.findByRole('heading', { name: 'Em latim' })
    const latin = latinHeading.closest('section')!.querySelector('[lang="la"]')!
    expect(latin.textContent).toBe('Ave, Maria,\ngratia plena.')
    expect(latin.className).toContain('whitespace-pre-line')
    const origin = screen.getByRole('heading', { name: 'Origem' }).closest('section')!
    expect(within(origin).getByText('registrada').tagName).toBe('STRONG')
  })

  it('shows neither block, nor an empty heading, when the prayer has none', async () => {
    renderPrayers('/oracoes/salve-rainha')
    await screen.findByText('Verso único.')
    expect(screen.queryByRole('heading', { name: 'Em latim' })).toBeNull()
    expect(screen.queryByRole('heading', { name: 'Origem' })).toBeNull()
    expect(document.querySelector('[lang="la"]')).toBeNull()
    expect(screen.queryByText('Para aprofundar')).toBeNull()
  })

  it('shows nature, references and the related block with a related prayer', async () => {
    renderPrayers('/oracoes/ave-maria')
    await screen.findByText(/Primeiro verso/)
    expect(screen.getByText('Doutrinária')).toBeTruthy()
    expect(screen.getByText(/Lc 1,28/)).toBeTruthy()
    const block = screen.getByRole('heading', { name: 'Para aprofundar' }).closest('section')!
    expect(within(block).getByText('Oração')).toBeTruthy()
    expect(within(block).getByRole('link', { name: 'Salve Rainha' }).getAttribute('href')).toBe('/oracoes/salve-rainha')
  })

  it('shows not found for an unknown prayer, with a way back', async () => {
    renderPrayers('/oracoes/nao-existe')
    expect(await screen.findByText('Oração não encontrada.')).toBeTruthy()
    expect(screen.getByRole('link', { name: /Voltar às orações/ }).getAttribute('href')).toBe('/oracoes')
  })
})

describe('related and search with prayers', () => {
  it('links a lesson related prayer to /oracoes/<id>', async () => {
    const withPrayer: Lesson = {
      ...lesson('sem-quiz', null),
      related: [{ kind: 'prayer', id: 'pai-nosso', title: 'Pai-Nosso', path: '/oracoes/pai-nosso' }],
    }
    renderApp('/trilhas/t1/cursos/c1/modulos/m1/licoes/sem-quiz', empty, [withPrayer])
    const block = (await screen.findByRole('heading', { name: 'Para aprofundar' })).closest('section')!
    expect(within(block).getByText('Oração')).toBeTruthy()
    expect(within(block).getByRole('link', { name: 'Pai-Nosso' }).getAttribute('href')).toBe('/oracoes/pai-nosso')
  })

  it('shows a prayer search result with its label and link', async () => {
    renderApp('/busca?q=salve', empty, [], {
      handle: (url) =>
        url.startsWith('/api/v1/search')
          ? Response.json({
              total: 1,
              results: [{ kind: 'prayer', id: 'salve-rainha', title: 'Salve Rainha', snippet: 'Resumo.', path: '/oracoes/salve-rainha' }],
            })
          : undefined,
    })
    const row = (await screen.findByRole('link', { name: 'Salve Rainha' })).closest('li')!
    expect(row.textContent).toContain('Oração')
    expect(within(row).getByRole('link').getAttribute('href')).toBe('/oracoes/salve-rainha')
  })
})
