import { cleanup, fireEvent, screen, waitFor, within } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'

import type { AgentToken } from '@/admin/adminApi'
import { learnerAccount, progressWith, renderApp } from '@/test/renderApp'

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
  localStorage.clear()
})

const admin = { ...learnerAccount, id: 'a1', email: 'chefe@example.com', role: 'admin' as const }
const progress = progressWith([])
const json = (body: unknown, status = 200) =>
  new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } })

const PLAIN = 'cdf_segredo-que-so-aparece-uma-vez'

function tokensApi() {
  let tokens: AgentToken[] = []
  const calls: string[] = []
  const handle = (url: string, init?: RequestInit) => {
    if (!url.startsWith('/api/v1/admin/tokens')) return undefined
    const method = init?.method ?? 'GET'
    calls.push(`${method} ${url}`)
    const id = url.split('/')[5]
    if (method === 'POST') {
      const body = JSON.parse(String(init?.body)) as { name: string; expiresInDays: number }
      if (!body.name) return json({ error: 'invalid_token' }, 400)
      const item: AgentToken = {
        id: 't1', name: body.name, prefix: 'cdf_segr', scope: 'content_draft', status: 'active',
        createdAt: '2026-12-03T10:00:00Z', expiresAt: '2027-03-03T10:00:00Z',
      }
      tokens = [item]
      return json({ token: PLAIN, item }, 201)
    }
    if (method === 'PATCH') {
      const body = JSON.parse(String(init?.body)) as { name: string }
      tokens = tokens.map((t) => (t.id === id ? { ...t, name: body.name } : t))
      return json(tokens[0])
    }
    if (method === 'DELETE') {
      tokens = tokens.map((t) => (t.id === id ? { ...t, status: 'revoked', revokedAt: '2026-12-03T11:00:00Z' } : t))
      return new Response(null, { status: 204 })
    }
    return json({ items: tokens })
  }
  return { calls, handle }
}

describe('admin tokens screen', () => {
  it('shows the token once with a warning and never again after closing it', async () => {
    const api = tokensApi()
    renderApp('/admin/tokens', progress, [], { session: admin, handle: api.handle })
    await screen.findByText('Você ainda não criou tokens.')

    fireEvent.change(screen.getByLabelText('Nome do token'), { target: { value: 'Claude no notebook' } })
    fireEvent.click(screen.getByRole('button', { name: 'Criar token' }))

    expect((await screen.findByTestId('new-token')).textContent).toBe(PLAIN)
    expect(screen.getByText(/não será mostrado de novo/)).toBeTruthy()
    expect(api.calls).toContain('POST /api/v1/admin/tokens')
    // A lista (que vem da API) traz só o prefixo.
    expect(await screen.findByRole('cell', { name: 'Ativo' })).toBeTruthy()
    expect(screen.getByText('cdf_segr…')).toBeTruthy()

    fireEvent.click(screen.getByRole('button', { name: 'Fechar aviso' }))
    expect(screen.queryByTestId('new-token')).toBeNull()
    expect(document.body.textContent).not.toContain(PLAIN)
    // Nem em localStorage, nem na URL.
    expect(JSON.stringify({ ...localStorage })).not.toContain(PLAIN)
    expect(window.location.href).not.toContain('cdf_')
  })

  it('renames and revokes (with confirmation) and the list shows it revoked', async () => {
    const api = tokensApi()
    renderApp('/admin/tokens', progress, [], { session: admin, handle: api.handle })
    await screen.findByText('Você ainda não criou tokens.')
    fireEvent.change(screen.getByLabelText('Nome do token'), { target: { value: 'a' } })
    fireEvent.click(screen.getByRole('button', { name: 'Criar token' }))
    await screen.findByRole('button', { name: 'Renomear a' })

    fireEvent.click(screen.getByRole('button', { name: 'Renomear a' }))
    fireEvent.change(screen.getByLabelText('Novo nome do token a'), { target: { value: 'b' } })
    fireEvent.click(screen.getByRole('button', { name: 'Salvar nome' }))
    expect(await screen.findByRole('button', { name: 'Revogar b' })).toBeTruthy()
    expect(api.calls).toContain('PATCH /api/v1/admin/tokens/t1')

    fireEvent.click(screen.getByRole('button', { name: 'Revogar b' }))
    expect(api.calls.some((c) => c.startsWith('DELETE'))).toBe(false) // pede confirmação
    fireEvent.click(screen.getByRole('button', { name: 'Confirmar revogação de b' }))
    await waitFor(() => expect(within(screen.getByRole('table')).getByText('Revogado')).toBeTruthy())
    expect(screen.queryByRole('button', { name: 'Revogar b' })).toBeNull()
  })

  it('reports an invalid name from the API', async () => {
    renderApp('/admin/tokens', progress, [], { session: admin, handle: tokensApi().handle })
    await screen.findByText('Você ainda não criou tokens.')
    fireEvent.click(screen.getByRole('button', { name: 'Criar token' }))
    expect((await screen.findByRole('alert')).textContent).toMatch(/1 a 80 caracteres/)
  })
})
