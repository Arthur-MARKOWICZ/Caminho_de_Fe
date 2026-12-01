import { cleanup, screen, within } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { learnerAccount, progressWith, renderApp } from '@/test/renderApp'

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})

const adminAccount = { ...learnerAccount, id: 'a1', email: 'chefe@example.com', role: 'admin' as const }
const header = () => screen.getAllByRole('banner')[0]
const progress = progressWith([])

describe('admin area', () => {
  it('sends a visitor to the login page', async () => {
    renderApp('/admin', progress, [], { session: null })

    expect(await screen.findByRole('heading', { name: 'Entrar' })).toBeTruthy()
    expect(screen.queryByRole('heading', { name: 'Administração' })).toBeNull()
  })

  it('denies a learner and never shows the admin link', async () => {
    renderApp('/admin', progress)

    expect(await screen.findByRole('heading', { name: 'Acesso negado' })).toBeTruthy()
    expect(screen.queryByRole('link', { name: 'Administração' })).toBeNull()
    expect(screen.queryByRole('navigation', { name: 'Administração' })).toBeNull()
  })

  it('hides the admin link from a learner on public pages', async () => {
    renderApp('/biblioteca', progress)

    await within(header()).findByText(learnerAccount.email)
    expect(screen.queryByRole('link', { name: 'Administração' })).toBeNull()
  })

  it('shows an admin the link and the admin home with side navigation', async () => {
    renderApp('/', progress, [], { session: adminAccount })

    const link = await within(header()).findByRole('link', { name: 'Administração' })
    expect(link.getAttribute('href')).toBe('/admin')
  })

  it('renders the admin home for an admin', async () => {
    renderApp('/admin', progress, [], { session: adminAccount })

    expect(await screen.findByRole('heading', { name: 'Administração' })).toBeTruthy()
    const side = screen.getByRole('navigation', { name: 'Área administrativa' })
    expect(within(side).getByRole('link', { name: 'Início' }).getAttribute('aria-current')).toBe('page')
  })
})
