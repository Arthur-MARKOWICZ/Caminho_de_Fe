import { act, cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import { MemoryRouter } from 'react-router'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { Breadcrumbs } from '@/components/Breadcrumbs'
import { ErrorState } from '@/components/ErrorState'
import { HttpError } from '@/lib/api'
import { NatureBadge } from '@/components/NatureBadge'
import { NumberedList } from '@/components/NumberedList'
import { SegmentedProgress } from '@/components/SegmentedProgress'
import { Skeleton } from '@/components/Skeleton'
import { ThemeToggle } from '@/components/ThemeToggle'
import { documentTitle } from '@/hooks/useDocumentTitle'
import { THEME_STORAGE_KEY } from '@/lib/theme'
import { progressWith, quizProgress, renderApp } from '@/test/renderApp'

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
  document.title = ''
  document.documentElement.classList.remove('dark')
  window.localStorage.clear()
  document.body.style.overflow = ''
})

const toRow = (link: HTMLElement) => link.closest('li') as HTMLElement

describe('mobile menu', () => {
  const reviewProgress = progressWith([quizProgress('com-erros', 'passed_with_errors', 2, 3)])

  it('opens full screen with the numbered destinations and the review count', async () => {
    renderApp('/biblioteca', reviewProgress)
    const toggle = screen.getByRole('button', { name: 'Abrir menu' })
    expect(toggle.getAttribute('aria-expanded')).toBe('false')
    expect(toggle.getAttribute('aria-controls')).toBe('menu-principal')
    expect(document.getElementById('menu-principal')).toBeNull()

    fireEvent.click(toggle)

    const menu = screen.getByRole('dialog', { name: 'Menu principal' })
    expect(menu.id).toBe('menu-principal')
    expect(toggle.getAttribute('aria-expanded')).toBe('true')
    expect(toggle.getAttribute('aria-label')).toBe('Fechar menu')
    const links = within(within(menu).getByRole('navigation')).getAllByRole('link')
    expect(links.map((link) => link.textContent?.slice(0, 2))).toEqual(['01', '02', '03', '04', '05', '06', '07', '08', '09', '10', '11'])
    expect(document.activeElement).toBe(links[0])
    expect(document.body.style.overflow).toBe('hidden')

    const current = within(menu).getByRole('link', { name: 'Biblioteca' })
    expect(current.getAttribute('aria-current')).toBe('page')
    expect(await within(menu).findByText('1 lição')).toBeTruthy()
    expect(toRow(within(menu).getByText('1 lição')).textContent).toContain('Para revisar')
  })

  it('closes on Escape and gives focus back to the toggle', async () => {
    renderApp('/biblioteca', reviewProgress)
    const toggle = screen.getByRole('button', { name: 'Abrir menu' })
    fireEvent.click(toggle)

    fireEvent.keyDown(screen.getByRole('dialog'), { key: 'Escape' })

    expect(screen.queryByRole('dialog')).toBeNull()
    expect(toggle.getAttribute('aria-expanded')).toBe('false')
    expect(document.body.style.overflow).toBe('')
    await waitFor(() => expect(document.activeElement).toBe(toggle))
  })

  it('keeps Tab inside the menu', () => {
    renderApp('/biblioteca', reviewProgress)
    fireEvent.click(screen.getByRole('button', { name: 'Abrir menu' }))
    const menu = screen.getByRole('dialog')
    const theme = within(menu).getByRole('button', { name: /tema/ })
    theme.focus()

    fireEvent.keyDown(menu, { key: 'Tab' })
    expect(menu.contains(document.activeElement)).toBe(true)
    expect(document.activeElement?.textContent).toContain('Caminhos')

    fireEvent.keyDown(menu, { key: 'Tab', shiftKey: true })
    expect(document.activeElement).toBe(theme)
  })

  it('gives focus back to the toggle when the current page is chosen', async () => {
    renderApp('/biblioteca', progressWith([]))
    await screen.findByRole('heading', { level: 1 })
    const toggle = screen.getByRole('button', { name: 'Abrir menu' })
    fireEvent.click(toggle)

    fireEvent.click(within(screen.getByRole('dialog')).getByRole('link', { name: 'Biblioteca' }))

    expect(screen.queryByRole('dialog')).toBeNull()
    await waitFor(() => expect(document.activeElement).toBe(toggle))
  })

  it('closes when a destination is chosen and focuses the new page', async () => {
    renderApp('/biblioteca', progressWith([]))
    fireEvent.click(screen.getByRole('button', { name: 'Abrir menu' }))

    fireEvent.click(within(screen.getByRole('dialog')).getByRole('link', { name: 'Para revisar' }))

    expect(screen.queryByRole('dialog')).toBeNull()
    const heading = await screen.findByRole('heading', { level: 1 })
    await waitFor(() => expect(document.activeElement).toBe(heading))
  })
})

describe('site shell', () => {
  it('starts with a skip link to the main content', () => {
    renderApp('/', progressWith([]))
    const skip = screen.getAllByRole('link')[0]
    expect(skip.textContent).toBe('Pular para o conteúdo')
    expect(skip.getAttribute('href')).toBe('#conteudo')

    fireEvent.click(skip)
    expect(document.activeElement?.id).toBe('conteudo')
  })

  it('marks the current destination in the desktop header', async () => {
    renderApp('/glossario', progressWith([]))
    const nav = screen.getByRole('navigation', { name: 'Principal' })
    expect(within(nav).getByRole('link', { name: 'Glossário' }).getAttribute('aria-current')).toBe('page')
    expect(within(nav).getByRole('link', { name: 'Início' }).getAttribute('aria-current')).toBeNull()
  })

  it('does not move focus on the first load', async () => {
    renderApp('/revisar', progressWith([]))
    await screen.findByRole('heading', { level: 1 })
    expect(document.activeElement).toBe(document.body)
  })

  it('shows a 404 page for unknown routes', () => {
    renderApp('/nao-existe', progressWith([]))
    expect(screen.getByText('404')).toBeTruthy()
    expect(screen.getByRole('heading', { level: 1, name: 'Esta página não existe.' })).toBeTruthy()
    expect(screen.getByRole('link', { name: 'Voltar ao início →' }).getAttribute('href')).toBe('/')
    expect(document.title).toBe('Página não encontrada · Caminhos da Fé')
  })
})

describe('theme toggle', () => {
  it('switches the dark class and remembers the choice', () => {
    render(<ThemeToggle />)
    const button = screen.getByRole('button', { name: 'Mudar para o tema escuro' })

    fireEvent.click(button)

    expect(document.documentElement.classList.contains('dark')).toBe(true)
    expect(window.localStorage.getItem(THEME_STORAGE_KEY)).toBe('dark')
    expect(button.getAttribute('aria-label')).toBe('Mudar para o tema claro')
  })

  it('keeps every toggle in sync', () => {
    render(
      <>
        <ThemeToggle />
        <ThemeToggle showLabel />
      </>,
    )
    act(() => {
      fireEvent.click(screen.getAllByRole('button', { name: 'Mudar para o tema escuro' })[0])
    })
    expect(screen.getAllByRole('button', { name: 'Mudar para o tema claro' })).toHaveLength(2)
  })
})

describe('document title', () => {
  it('joins the present parts with the site name', () => {
    expect(documentTitle('Quiz: Idade Média', undefined, 'História da Igreja')).toBe(
      'Quiz: Idade Média · História da Igreja · Caminhos da Fé',
    )
    expect(documentTitle()).toBe('Caminhos da Fé')
  })
})

describe('Breadcrumbs', () => {
  it('links every level but the current one', () => {
    render(
      <MemoryRouter>
        <Breadcrumbs
          items={[
            { label: 'Início', href: '/' },
            { label: 'História da Igreja', href: '/trilhas/t1' },
            { label: 'Lição 03', href: '/trilhas/t1/x' },
          ]}
        />
      </MemoryRouter>,
    )
    const nav = screen.getByRole('navigation', { name: 'Você está em' })
    expect(within(nav).getAllByRole('listitem')).toHaveLength(3)
    expect(within(nav).getAllByRole('link').map((link) => link.getAttribute('href'))).toEqual(['/', '/trilhas/t1'])
    expect(within(nav).getByText('Lição 03').getAttribute('aria-current')).toBe('page')
  })
})

describe('NumberedList', () => {
  it('numbers rows, links the whole row by its title and marks states with text', () => {
    render(
      <MemoryRouter>
        <NumberedList
          items={[
            { key: 'a', title: 'Introdução', href: '/a', progress: { completed: 10, total: 10 } },
            { key: 'b', title: 'História', href: '/b', progress: { completed: 5, total: 13 }, status: 'current' },
            { key: 'c', title: 'Sacramentos', description: 'Visão geral', aside: '9 min' },
          ]}
        />
      </MemoryRouter>,
    )
    const rows = screen.getAllByRole('listitem')
    expect(rows.map((row) => row.textContent)).toEqual([
      '01Introdução10/10 ✓Concluído',
      '02História5/13 →Você está aqui',
      '03SacramentosVisão geral9 min',
    ])
    expect(screen.getByRole('link', { name: 'História' }).getAttribute('href')).toBe('/b')
    expect(screen.getAllByRole('progressbar')).toHaveLength(2)
    expect(screen.getByRole('heading', { name: 'Sacramentos', level: 2 })).toBeTruthy()
  })
})

describe('SegmentedProgress', () => {
  it('draws one segment per item and says the count', () => {
    const { container } = render(<SegmentedProgress total={4} completed={2} current={2} size="quiz" />)
    const bar = screen.getByRole('progressbar')
    expect(bar.getAttribute('aria-valuetext')).toBe('2 de 4')
    expect(
      Array.from(container.querySelectorAll('[data-state]')).map((el) => el.getAttribute('data-state')),
    ).toEqual(['done', 'done', 'current', 'empty'])
  })
})

describe('global states', () => {
  it('shows the nature with a glyph and its label', () => {
    render(<NatureBadge nature="historica" />)
    expect(screen.getByText('Histórica').parentElement?.textContent).toBe('▲Histórica')
  })

  it('announces loading to screen readers', () => {
    render(<Skeleton label="Carregando o quiz…" />)
    const region = screen.getByRole('status')
    expect(region.getAttribute('aria-busy')).toBe('true')
    expect(region.textContent).toBe('Carregando o quiz…')
  })

  it('offers to retry after an error', () => {
    let retried = 0
    render(<ErrorState onRetry={() => retried++} />)
    expect(screen.getByRole('alert').textContent).toContain('✕ Não foi possível carregar.')
    fireEvent.click(screen.getByRole('button', { name: 'Tentar de novo' }))
    expect(retried).toBe(1)
  })
})

describe('ErrorState messages', () => {
  it('words each failure kind', () => {
    const cases: [unknown, string][] = [
      [new HttpError(429, 'x'), 'Muitas tentativas'],
      [new HttpError(500, 'x'), 'servidor'],
      [new TypeError('Failed to fetch'), 'conexão'],
    ]
    for (const [error, text] of cases) {
      const { unmount } = render(<ErrorState error={error} />)
      expect(screen.getByRole('alert').textContent).toContain(text)
      unmount()
    }
  })
})
