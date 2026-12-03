import { cleanup, fireEvent, screen, waitFor, within } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'

import type { Glossary, Library, LibraryEntry } from '@/lib/api'
import { draftEditorial, lesson, progressWith, renderApp } from '@/test/renderApp'

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})

const library: Library = {
  categories: [
    { id: 'simbolos', title: 'Símbolos' },
    { id: 'liturgia', title: 'Liturgia e objetos' },
  ],
  entries: [
    {
      id: 'cruz',
      title: 'Cruz',
      categoryId: 'simbolos',
      summary: 'Sinal central.',
      nature: 'doutrinaria',
    },
    {
      id: 'pomba',
      title: 'Pomba do Espírito',
      categoryId: 'simbolos',
      summary: 'Ave da paz.',
      nature: 'interpretativa',
    },
    { id: 'alva', title: 'Alva', categoryId: 'liturgia', summary: 'Veste branca.', nature: 'historica' },
  ],
}

const entries: LibraryEntry[] = [
  {
    id: 'cruz',
    title: 'Cruz',
    categoryId: 'simbolos',
    summary: 'Sinal central.',
    bodyMarkdown: '## Significado\n\nTexto da **cruz**.',
    editorial: draftEditorial('doutrinaria'),
    related: [],
  },
]

const glossary: Glossary = {
  terms: [
    {
      id: 'diacono',
      term: 'Diácono',
      definitionMarkdown: 'Ministro ordenado.',
      editorial: draftEditorial('doutrinaria'),
    },
    {
      id: 'eucaristia',
      term: 'Eucaristia',
      definitionMarkdown: 'Sacramento.',
      editorial: {
        nature: 'doutrinaria',
        references: [{ kind: 'catecismo', citation: '§1322' }],
        status: 'draft',
      },
    },
  ],
}

const empty = progressWith([])

function renderLibrary(path = '/biblioteca') {
  return renderApp(path, empty, [], { library, libraryEntries: entries, glossary })
}

describe('library page', () => {
  it('filters by category and lists all again', async () => {
    renderLibrary()
    await screen.findByText('Cruz')

    fireEvent.click(screen.getByRole('button', { name: 'Liturgia e objetos' }))
    expect(screen.queryByText('Cruz')).toBeNull()
    expect(screen.getByText('Alva')).toBeTruthy()
    expect(
      screen.getByRole('button', { name: 'Liturgia e objetos' }).getAttribute('aria-pressed'),
    ).toBe('true')

    fireEvent.click(screen.getByRole('button', { name: 'Todas' }))
    expect(screen.getByText('Cruz')).toBeTruthy()
    expect(screen.getByText('Alva')).toBeTruthy()
  })

  it('finds an accented title with an unaccented query', async () => {
    renderLibrary()
    await screen.findByText('Cruz')

    fireEvent.change(screen.getByLabelText('Buscar na biblioteca'), {
      target: { value: 'espirito' },
    })
    expect(screen.getByText('Pomba do Espírito')).toBeTruthy()
    expect(screen.queryByText('Cruz')).toBeNull()
  })

  it('combines the category filter with the search', async () => {
    renderLibrary()
    await screen.findByText('Cruz')

    fireEvent.click(screen.getByRole('button', { name: 'Liturgia e objetos' }))
    fireEvent.change(screen.getByLabelText('Buscar na biblioteca'), {
      target: { value: 'a' },
    })
    expect(screen.getByText('Alva')).toBeTruthy()
    expect(screen.queryByText('Pomba do Espírito')).toBeNull()
    expect(
      screen.getByRole('button', { name: 'Liturgia e objetos' }).getAttribute('aria-pressed'),
    ).toBe('true')
  })

  it('says when nothing matches', async () => {
    renderLibrary()
    await screen.findByText('Cruz')

    fireEvent.change(screen.getByLabelText('Buscar na biblioteca'), {
      target: { value: 'zzz' },
    })
    expect(screen.getByText('Nada encontrado.')).toBeTruthy()
  })

  it('tags every row with its editorial nature, with or without a category filter', async () => {
    renderLibrary()
    const row = (title: string) => screen.getByRole('link', { name: title }).closest('li')!
    await screen.findByText('Cruz')
    expect(within(row('Cruz')).getByText('Doutrinária')).toBeTruthy()
    expect(within(row('Pomba do Espírito')).getByText('Interpretativa')).toBeTruthy()
    expect(within(row('Alva')).getByText('Histórica')).toBeTruthy()

    fireEvent.click(screen.getByRole('button', { name: 'Liturgia e objetos' }))
    expect(within(row('Alva')).getByText('Histórica')).toBeTruthy()
  })

  it('outlines the whole row on keyboard focus and keeps the filter on the way back', async () => {
    renderLibrary('/biblioteca?categoria=simbolos&q=paz')
    const link = await screen.findByRole('link', { name: 'Pomba do Espírito' })
    expect(link.getAttribute('href')).toBe('/biblioteca/pomba')
    expect(link.closest('li')!.className).toContain('has-[a:focus-visible]:outline-2')

    fireEvent.click(link)
    const back = await screen.findByRole('link', { name: /Voltar à biblioteca/ })
    expect(back.getAttribute('href')).toBe('/biblioteca?categoria=simbolos&q=paz')

    fireEvent.click(back)
    expect(await screen.findByText('Pomba do Espírito')).toBeTruthy()
    expect(screen.queryByText('Cruz')).toBeNull()
    expect(
      screen.getByRole('button', { name: 'Símbolos' }).getAttribute('aria-pressed'),
    ).toBe('true')
    expect((screen.getByLabelText('Buscar na biblioteca') as HTMLInputElement).value).toBe('paz')
  })

  it('restores the filter from the query string', async () => {
    renderLibrary('/biblioteca?categoria=simbolos&q=paz')
    await screen.findByText('Pomba do Espírito')
    expect(screen.queryByText('Cruz')).toBeNull()
    expect(screen.queryByText('Alva')).toBeNull()
  })
})

describe('library entry page', () => {
  it('opens an entry from the list with category and rendered body', async () => {
    renderLibrary()
    fireEvent.click(await screen.findByText('Cruz'))

    expect(await screen.findByRole('heading', { name: 'Significado' })).toBeTruthy()
    expect(screen.getByText('cruz').tagName).toBe('STRONG')
    expect(await screen.findByText('Símbolos')).toBeTruthy()
    expect(screen.getByRole('link', { name: /Voltar à biblioteca/ })).toBeTruthy()
  })

  it('shows not found for an unknown entry', async () => {
    renderLibrary('/biblioteca/inexistente')
    expect(await screen.findByText('Entrada não encontrada.')).toBeTruthy()
  })
})

describe('glossary page', () => {
  it('lists terms and narrows with an unaccented search', async () => {
    renderLibrary('/glossario')
    await screen.findByText('Eucaristia')
    expect(screen.getByText('Diácono')).toBeTruthy()

    fireEvent.change(screen.getByLabelText('Buscar no glossário'), {
      target: { value: 'diacono' },
    })
    expect(screen.getByText('Diácono')).toBeTruthy()
    expect(screen.getByText('Ministro ordenado.')).toBeTruthy()
    expect(screen.queryByText('Eucaristia')).toBeNull()
  })
})

describe('glossary editorial', () => {
  it('shows the nature label next to each term', async () => {
    renderLibrary('/glossario')
    await screen.findByText('Diácono')
    expect(screen.getAllByText('Doutrinária')).toHaveLength(2)
  })

  it('shows each term compact and expands the full entry in place', async () => {
    renderLibrary('/glossario')
    const toggle = await screen.findByRole('button', { name: 'Eucaristia' })
    expect(toggle.getAttribute('aria-expanded')).toBe('false')
    expect(screen.getByText('Sacramento.')).toBeTruthy()
    expect(screen.queryByText('§1322')).toBeNull()
    expect(screen.queryByRole('button', { name: /^Favoritar:?\s*Eucaristia$/ })).toBeNull()

    fireEvent.click(toggle)
    expect(toggle.getAttribute('aria-expanded')).toBe('true')
    const entry = document.getElementById('eucaristia')!
    expect(within(entry).getByText('§1322')).toBeTruthy()
    expect(within(entry).getByRole('button', { name: /^Favoritar:?\s*Eucaristia$/ })).toBeTruthy()

    fireEvent.click(toggle)
    expect(toggle.getAttribute('aria-expanded')).toBe('false')
    expect(screen.queryByText('§1322')).toBeNull()
  })

  it('opens the term named in the URL hash', async () => {
    renderLibrary('/glossario#eucaristia')
    const toggle = await screen.findByRole('button', { name: 'Eucaristia' })
    expect(toggle.getAttribute('aria-expanded')).toBe('true')
    expect(screen.getByRole('button', { name: 'Diácono' }).getAttribute('aria-expanded')).toBe(
      'false',
    )
  })
})

describe('glossary term address', () => {
  it('opens and focuses the term named in the path', async () => {
    renderLibrary('/glossario/eucaristia')
    const toggle = await screen.findByRole('button', { name: 'Eucaristia' })
    expect(toggle.getAttribute('aria-expanded')).toBe('true')
    await waitFor(() => expect(document.activeElement?.id).toBe('eucaristia'))
    expect(screen.getByRole('button', { name: 'Diácono' }).getAttribute('aria-expanded')).toBe(
      'false',
    )
  })

  it('shows the not-found screen for an unknown term', async () => {
    renderLibrary('/glossario/nao-existe')
    expect(await screen.findByText('Esta página não existe.')).toBeTruthy()
  })
})

describe('glossary A–Z index', () => {
  it('links only the letters that have terms and follows the search', async () => {
    renderLibrary('/glossario')
    await screen.findByText('Diácono')
    const index = screen.getByRole('navigation', { name: 'Índice alfabético' })
    const letters = () => within(index).getAllByRole('link').map((a) => a.textContent)
    expect(letters()).toEqual(['D', 'E'])
    expect(within(index).getByRole('link', { name: 'D' }).getAttribute('href')).toBe('#letra-d')
    expect(document.getElementById('letra-d')).toBeTruthy()
    // Letters without terms stay visible but are not links nor focusable.
    expect(within(index).getByText('A').closest('a')).toBeNull()

    fireEvent.change(screen.getByLabelText('Buscar no glossário'), {
      target: { value: 'sacramento' },
    })
    expect(letters()).toEqual(['E'])
  })
})

describe('header', () => {
  it('links to library and glossary from a lesson screen', async () => {
    renderApp('/trilhas/t1/cursos/c1/modulos/m1/licoes/sem-quiz', empty, [
      lesson('sem-quiz', null),
    ])
    await screen.findByText('Corpo.')
    expect(screen.getByRole('link', { name: 'Biblioteca' }).getAttribute('href')).toBe('/biblioteca')
    expect(screen.getByRole('link', { name: 'Glossário' }).getAttribute('href')).toBe('/glossario')
  })
})
