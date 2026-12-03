import { cleanup, screen, within } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { progressWith, renderApp } from '@/test/renderApp'

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
  document.title = ''
})

describe('privacy page', () => {
  it('is reachable without signing in and states retention and metrics', () => {
    renderApp('/privacidade', progressWith([]), [], { session: null })
    expect(screen.getByRole('heading', { level: 1, name: 'Privacidade' })).toBeTruthy()
    expect(document.title).toBe('Privacidade · Caminhos da Fé')
    expect(screen.getAllByText(/12 meses/).length).toBeGreaterThanOrEqual(2)
    expect(screen.getByText(/Visitantes sem conta não são medidos/)).toBeTruthy()
  })

  it('is linked from the footer of any page', () => {
    renderApp('/biblioteca', progressWith([]), [], { session: null })
    const link = within(screen.getByRole('navigation', { name: 'Rodapé' })).getByRole('link', { name: 'Privacidade' })
    expect(link.getAttribute('href')).toBe('/privacidade')
  })
})
