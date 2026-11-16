import { cleanup, fireEvent, screen, within } from '@testing-library/react'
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
    { id: 'cruz', title: 'Cruz', categoryId: 'simbolos', summary: 'Sinal central.' },
    { id: 'pomba', title: 'Pomba do Espírito', categoryId: 'simbolos', summary: 'Ave da paz.' },
    { id: 'alva', title: 'Alva', categoryId: 'liturgia', summary: 'Veste branca.' },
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

  it('keeps references collapsed until expanded', async () => {
    renderLibrary('/glossario')
    const citation = await screen.findByText('§1322')
    const details = citation.closest('details') as HTMLDetailsElement
    expect(details.open).toBe(false)
    fireEvent.click(within(details).getByText('Referências'))
    expect(details.open).toBe(true)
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
