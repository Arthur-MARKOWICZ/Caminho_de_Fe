import { cleanup, fireEvent, screen, waitFor, within } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'

import type { SearchResults } from '@/lib/api'
import { progressWith, renderApp } from '@/test/renderApp'

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
  document.title = ''
})

const found: SearchResults = {
  total: 3,
  results: [
    { kind: 'glossary', id: 'diacono', title: 'Diácono', snippet: 'Ministro ordenado.', path: '/glossario/diacono' },
    { kind: 'lesson', id: 'a', title: 'Lição A', snippet: 'Texto do Espírito.', path: '/trilhas/t1/cursos/c1/modulos/m1/licoes/a' },
  ],
}

function renderSearch(path: string, handle?: (url: string) => Response | undefined) {
  const searches: string[] = []
  renderApp(path, progressWith([]), [], {
    handle: (url) => {
      if (url.startsWith('/api/v1/search')) {
        searches.push(url)
        return handle?.(url) ?? Response.json(found)
      }
    },
  })
  return searches
}

describe('search page', () => {
  it('lists results with kind, title, snippet and link, and the total notice', async () => {
    const searches = renderSearch('/busca?q=espirito')
    const list = await screen.findByRole('list', { name: 'Resultados' })
    expect(searches).toEqual(['/api/v1/search?q=espirito'])
    const rows = within(list).getAllByRole('listitem')
    expect(rows).toHaveLength(2)
    expect(rows[0].textContent).toContain('Glossário')
    expect(rows[0].textContent).toContain('Ministro ordenado.')
    expect(within(rows[0]).getByRole('link', { name: 'Diácono' }).getAttribute('href')).toBe('/glossario/diacono')
    expect(screen.getByRole('status').textContent).toBe('3 resultados; mostrando os 2 primeiros.')
    expect(document.title).toBe('Busca: espirito · Caminhos da Fé')
  })

  it('says nothing was found', async () => {
    renderSearch('/busca?q=zzz', () => Response.json({ results: [], total: 0 }))
    expect(await screen.findByText(/Nada encontrado/)).toBeTruthy()
  })

  it('shows the length hint for a short term without calling the API', () => {
    const searches = renderSearch('/busca?q=a')
    expect(screen.getByText(/ao menos 2 caracteres/)).toBeTruthy()
    expect(screen.queryByRole('alert')).toBeNull()
    expect(searches).toEqual([])
  })

  it('shows the shared error state on failure', async () => {
    renderSearch('/busca?q=graca', () => Response.json({ error: 'internal_error' }, { status: 500 }))
    expect(await screen.findByRole('alert')).toBeTruthy()
    expect(screen.getByRole('button', { name: 'Tentar de novo' })).toBeTruthy()
  })
})

describe('header search', () => {
  it('Enter in the header field opens /busca?q= and keeps the term in the field', async () => {
    const searches = renderSearch('/biblioteca')
    const form = screen.getAllByRole('search')[0]
    const input = within(form).getByLabelText('Buscar no site') as HTMLInputElement
    fireEvent.change(input, { target: { value: 'espírito' } })
    fireEvent.submit(form)

    await screen.findByRole('list', { name: 'Resultados' })
    expect(searches).toEqual([`/api/v1/search?q=${encodeURIComponent('espírito')}`])
    await waitFor(() =>
      expect((screen.getAllByRole('search')[0].querySelector('input') as HTMLInputElement).value).toBe('espírito'),
    )
  })

  it('is reachable by Tab (a plain search input with a label) in the mobile menu too', () => {
    renderSearch('/biblioteca')
    fireEvent.click(screen.getByRole('button', { name: 'Abrir menu' }))
    const menu = screen.getByRole('dialog', { name: 'Menu principal' })
    const input = within(menu).getByLabelText('Buscar no site') as HTMLInputElement
    expect(within(menu).getByRole('search')).toBeTruthy()
    expect(input.tabIndex).toBe(0)
    expect(input.disabled).toBe(false)
  })
})
