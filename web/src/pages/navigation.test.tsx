import { cleanup, screen, waitFor, within } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'

import type { Progress } from '@/lib/api'
import { catalog, progressWith, quizProgress, renderApp } from '@/test/renderApp'

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
  document.title = ''
})

const moduleUrl = '/trilhas/t1/cursos/c1/modulos/m1'

function withActivity(progress: Progress, lessonId: string): Progress {
  return {
    ...progress,
    lastActivity: { trailId: 't1', courseId: 'c1', moduleId: 'm1', lessonId },
  }
}

function row(title: string): HTMLElement {
  const item = screen.getByText(title).closest('li')
  if (!item) {
    throw new Error(`no row for ${title}`)
  }
  return item
}

describe('home continue block', () => {
  it('welcomes a first visit and points to trail 01', async () => {
    renderApp('/', progressWith([]))

    expect(await screen.findByText(/Comece pela trilha 01/)).toBeTruthy()
    expect(screen.queryByText('Continuar')).toBeNull()
    expect(document.title).toBe('Início · Caminhos da Fé')
    expect(screen.getAllByRole('heading', { level: 1 })).toHaveLength(1)
  })

  it('resumes the last activity while it is not complete', async () => {
    renderApp('/', withActivity(progressWith([]), 'perfeita'))

    expect(await screen.findByText('Continuar')).toBeTruthy()
    expect(screen.getByRole('heading', { level: 2, name: 'Lição perfeita' })).toBeTruthy()
    expect(screen.getByText('Lição 2/3')).toBeTruthy()
    const link = screen.getByRole('link', { name: /^Retomar/ })
    expect(link.getAttribute('href')).toBe(`${moduleUrl}/licoes/perfeita`)
  })

  it('suggests the next lesson once the last activity is complete', async () => {
    renderApp('/', withActivity(progressWith([], ['com-erros', 'perfeita']), 'perfeita'))

    expect(await screen.findByText('Próxima lição')).toBeTruthy()
    expect(screen.getByRole('heading', { level: 2, name: 'Lição sem quiz' })).toBeTruthy()
    const link = screen.getByRole('link', { name: /^Começar/ })
    expect(link.getAttribute('href')).toBe(`${moduleUrl}/licoes/sem-quiz`)
  })

  it('hides the block when everything is done', async () => {
    renderApp('/', withActivity(progressWith([], ['com-erros', 'perfeita', 'sem-quiz']), 'sem-quiz'))

    expect(await screen.findByText('Trilhas')).toBeTruthy()
    expect(screen.queryByText(/Comece pela trilha 01/)).toBeNull()
    expect(screen.queryByText('Próxima lição')).toBeNull()
    expect(screen.queryByText('Continuar')).toBeNull()
  })

  it('suggests an earlier open lesson of the trail', async () => {
    renderApp('/', withActivity(progressWith([], ['perfeita', 'sem-quiz']), 'sem-quiz'))

    expect(await screen.findByText('Próxima lição')).toBeTruthy()
    expect(screen.getByRole('heading', { level: 2, name: 'Lição com erros' })).toBeTruthy()
  })

  it('shows the review notice only when there is something to review', async () => {
    renderApp('/', progressWith([quizProgress('com-erros', 'passed_with_errors', 2, 3)], ['com-erros']))

    expect(await screen.findByText('1 lição para revisar')).toBeTruthy()
    expect(screen.getByText(/Lição com erros \(\s*2\/3\)/)).toBeTruthy()
    expect(screen.getByRole('link', { name: 'Revisar' }).getAttribute('href')).toBe('/revisar')
    cleanup()

    renderApp('/', progressWith([quizProgress('perfeita', 'perfect', 3, 3)], ['perfeita']))
    await screen.findByText(/Comece pela trilha 01/)
    expect(screen.queryByText(/para revisar ·/)).toBeNull()
    expect(screen.queryByRole('link', { name: 'Revisar' })).toBeNull()
  })

  it('lists trails with progress and marks the trail of the last activity', async () => {
    renderApp('/', withActivity(progressWith([], ['perfeita']), 'perfeita'))

    const trail = await screen.findByRole('link', { name: 'Trilha' })
    expect(trail.getAttribute('href')).toBe('/trilhas/t1')
    const item = trail.closest('li') as HTMLElement
    expect(item.getAttribute('data-status')).toBe('current')
    expect(within(item).getByText('1/3')).toBeTruthy()
    expect(within(item).getByRole('progressbar').getAttribute('aria-valuetext')).toBe('1 de 3')
  })
})

describe('trail page', () => {
  it('shows the modules of a single-course trail directly, with breadcrumbs', async () => {
    renderApp('/trilhas/t1', withActivity(progressWith([], ['perfeita']), 'perfeita'))

    expect(await screen.findByRole('heading', { level: 1, name: 'Trilha' })).toBeTruthy()
    const mod = screen.getByRole('link', { name: 'Módulo' })
    expect(mod.getAttribute('href')).toBe(moduleUrl)
    expect(within(row('Módulo')).getByText('3 lições · você está aqui')).toBeTruthy()
    expect(screen.queryByRole('link', { name: 'Curso' })).toBeNull()

    const crumbs = screen.getByRole('navigation', { name: 'Você está em' })
    expect(within(crumbs).getByText('Trilha').getAttribute('aria-current')).toBe('page')
    await waitFor(() => expect(document.title).toBe('Trilha · Caminhos da Fé'))
  })

  it('keeps the course route working', async () => {
    renderApp('/trilhas/t1/cursos/c1', progressWith([]))

    expect(await screen.findByRole('heading', { level: 1, name: 'Curso' })).toBeTruthy()
    expect(screen.getByRole('link', { name: 'Módulo' }).getAttribute('href')).toBe(moduleUrl)
  })

  it('titles a course named like its trail apart from the trail page', async () => {
    const course = catalog.trails[0].courses[0]
    const original = course.title
    course.title = 'Trilha'
    try {
      renderApp('/trilhas/t1/cursos/c1', progressWith([]))

      await screen.findByRole('heading', { level: 1, name: 'Trilha' })
      await waitFor(() => expect(document.title).toBe('Trilha · Curso · Caminhos da Fé'))
    } finally {
      course.title = original
    }
  })
})

describe('not found', () => {
  it.each([
    ['/trilhas/x', 'Trilha não encontrada'],
    ['/trilhas/t1/cursos/x', 'Curso não encontrado'],
    ['/trilhas/t1/cursos/c1/modulos/x', 'Módulo não encontrado'],
  ])('shows the 404 state for %s', async (path, title) => {
    renderApp(path, progressWith([]))

    expect(
      await screen.findByRole('heading', { level: 1, name: 'Esta página não existe.' }),
    ).toBeTruthy()
    expect(screen.getByRole('link', { name: /Voltar ao início/ }).getAttribute('href')).toBe('/')
    await waitFor(() => expect(document.title).toBe(`${title} · Caminhos da Fé`))
  })
})

describe('module page', () => {
  it('summarizes the module and highlights the next lesson', async () => {
    renderApp(moduleUrl, progressWith([quizProgress('com-erros', 'passed_with_errors', 2, 3)], ['com-erros']))

    expect(await screen.findByRole('heading', { level: 1, name: 'Módulo' })).toBeTruthy()
    expect(screen.getByText('3 lições · 1 concluída · ~3 min')).toBeTruthy()

    const next = row('Lição perfeita')
    expect(next.getAttribute('data-status')).toBe('current')
    expect(within(next).getByText('Próxima · com quiz')).toBeTruthy()
    expect(within(next).getByText('Próxima lição')).toBeTruthy()
    expect(within(row('Lição sem quiz')).queryByText('com quiz')).toBeNull()

    const start = screen.getByRole('link', { name: 'Começar lição 02' })
    expect(start.getAttribute('href')).toBe(`${moduleUrl}/licoes/perfeita`)

    const crumbs = screen.getByRole('navigation', { name: 'Você está em' })
    expect(within(crumbs).getAllByRole('link').map((link) => link.textContent)).toEqual([
      'Início',
      'Trilha',
      'Curso',
    ])
    await waitFor(() => expect(document.title).toBe('Módulo · Trilha · Caminhos da Fé'))
  })

  it('resumes the next lesson when it is the last activity', async () => {
    renderApp(moduleUrl, withActivity(progressWith([]), 'com-erros'))

    const resume = await screen.findByRole('link', { name: 'Retomar lição 01' })
    expect(resume.getAttribute('href')).toBe(`${moduleUrl}/licoes/com-erros`)
  })
})
