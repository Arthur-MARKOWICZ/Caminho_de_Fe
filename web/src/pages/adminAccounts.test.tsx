import { cleanup, fireEvent, screen, waitFor, within } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'

import type { AdminAccount, AuditEntry } from '@/lib/api'
import { learnerAccount, progressWith, renderApp } from '@/test/renderApp'

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})

const self = { ...learnerAccount, id: 'a1', email: 'chefe@example.com', role: 'admin' as const }
const progress = progressWith([])

const json = (body: unknown, status = 200) =>
  new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } })

function account(id: string, email: string, role: AdminAccount['role'] = 'learner'): AdminAccount {
  return { id, email, role, createdAt: '2026-01-02T10:00:00Z' }
}

const accounts = [account('a1', 'chefe@example.com', 'admin'), account('u1', 'ana@example.com'), account('u2', 'bia@example.com')]

// adminApi simulates the admin routes and records every call.
function adminApi(opts: { fail?: Record<string, number>; failCode?: string } = {}) {
  const calls: string[] = []
  const handle = (url: string, init?: RequestInit) => {
    if (!url.startsWith('/api/v1/admin/')) {
      return undefined
    }
    const method = init?.method ?? 'GET'
    calls.push(`${method} ${url}`)
    const u = new URL(url, 'http://x')
    if (u.pathname === '/api/v1/admin/accounts') {
      const q = u.searchParams.get('q') ?? ''
      const items = accounts.filter((a) => a.email.includes(q))
      return json({ items, page: 1, pageSize: 25, total: items.length })
    }
    if (u.pathname.startsWith('/api/v1/admin/accounts/')) {
      const status = opts.fail?.[method]
      if (status) {
        return json({ error: opts.failCode ?? 'last_admin' }, status)
      }
      return method === 'DELETE' || u.pathname.endsWith('revoke-sessions')
        ? new Response(null, { status: 204 })
        : json({ ...accounts[1], role: u.pathname.endsWith('promote') ? 'admin' : 'learner' })
    }
    if (u.pathname === '/api/v1/admin/audit') {
      const action = u.searchParams.get('action')
      const all: AuditEntry[] = [
        { id: 2, accountId: 'a1', channel: 'session', action: 'account.delete', targetType: 'account', targetId: 'u9', summary: 'Conta excluída', createdAt: '2026-02-01T10:00:00Z' },
        { id: 1, accountId: 'a1', channel: 'session', action: 'account.promote', targetType: 'account', targetId: 'u1', summary: 'Conta promovida', createdAt: '2026-01-01T10:00:00Z' },
      ]
      const items = action ? all.filter((e) => e.action === action) : all
      return json({ items, page: 1, pageSize: 25, total: items.length })
    }
    return undefined
  }
  return { calls, handle }
}

describe('admin accounts screen', () => {
  it('lists accounts without learning data and searches by email', async () => {
    const api = adminApi()
    renderApp('/admin/contas', progress, [], { session: self, handle: api.handle })

    expect(await screen.findByText('ana@example.com')).toBeTruthy()
    expect(screen.getAllByRole('columnheader').map((h) => h.textContent)).toEqual([
      'E-mail', 'Papel', 'Cadastro', 'Último acesso', 'Ações',
    ])
    expect(within(screen.getByRole('table')).queryByText(/progresso|favorito|XP/i)).toBeNull()

    fireEvent.change(screen.getByLabelText('Buscar por e-mail'), { target: { value: 'ana' } })
    fireEvent.click(screen.getByRole('button', { name: 'Buscar' }))

    await waitFor(() => {
      const table = screen.getByRole('table')
      expect(within(table).queryByText('bia@example.com')).toBeNull()
      expect(within(table).getByText('ana@example.com')).toBeTruthy()
    })
    expect(api.calls.some((c) => c.includes('q=ana'))).toBe(true)
  })

  it('promotes without confirmation and reports it', async () => {
    const api = adminApi()
    renderApp('/admin/contas', progress, [], { session: self, handle: api.handle })

    fireEvent.click(await screen.findByRole('button', { name: 'Promover ana@example.com' }))

    expect(await screen.findByText('Conta ana@example.com promovida a administradora.')).toBeTruthy()
    expect(api.calls).toContain('POST /api/v1/admin/accounts/u1/promote')
  })

  it('asks for confirmation before deleting, and cancel does nothing', async () => {
    const api = adminApi()
    renderApp('/admin/contas', progress, [], { session: self, handle: api.handle })

    fireEvent.click(await screen.findByRole('button', { name: 'Excluir bia@example.com' }))
    expect(api.calls.some((c) => c.startsWith('DELETE'))).toBe(false)
    fireEvent.click(screen.getByRole('button', { name: 'Cancelar' }))
    expect(api.calls.some((c) => c.startsWith('DELETE'))).toBe(false)

    fireEvent.click(screen.getByRole('button', { name: 'Excluir bia@example.com' }))
    fireEvent.click(screen.getByRole('button', { name: 'Confirmar exclusão de bia@example.com' }))

    expect(await screen.findByText('Conta bia@example.com excluída.')).toBeTruthy()
    expect(api.calls).toContain('DELETE /api/v1/admin/accounts/u2')
  })

  it('does not offer demote or delete on the own account', async () => {
    renderApp('/admin/contas', progress, [], { session: self, handle: adminApi().handle })

    const row = await screen.findByRole('row', { name: /chefe@example.com/ })
    expect(within(row).queryByRole('button', { name: /Rebaixar/ })).toBeNull()
    expect(within(row).queryByRole('button', { name: /Excluir/ })).toBeNull()
    expect(within(row).getByRole('button', { name: /Revogar sessões/ })).toBeTruthy()
  })

  it('explains an API refusal', async () => {
    const api = adminApi({ fail: { POST: 409 }, failCode: 'last_admin' })
    renderApp('/admin/contas', progress, [], { session: self, handle: api.handle })

    fireEvent.click(await screen.findByRole('button', { name: 'Promover ana@example.com' }))

    expect((await screen.findByRole('alert')).textContent).toContain('última conta administradora')
  })
})

describe('admin audit screen', () => {
  it('lists records newest first and filters by action', async () => {
    const api = adminApi()
    renderApp('/admin/auditoria', progress, [], { session: self, handle: api.handle })

    await screen.findByRole('table')
    const rows = screen.getAllByRole('row').slice(1)
    expect(within(rows[0]).getByText('Excluir conta')).toBeTruthy()
    expect(within(rows[1]).getByText('Promover conta')).toBeTruthy()

    fireEvent.change(screen.getByLabelText('Ação'), { target: { value: 'account.promote' } })

    await waitFor(() => {
      const table = screen.getByRole('table')
      expect(within(table).queryByText('Excluir conta')).toBeNull()
      expect(within(table).getByText('Promover conta')).toBeTruthy()
    })
    expect(api.calls.some((c) => c.includes('action=account.promote'))).toBe(true)
  })

  it('links the sections from the side navigation', async () => {
    renderApp('/admin', progress, [], { session: self, handle: adminApi().handle })

    const side = await screen.findByRole('navigation', { name: 'Área administrativa' })
    expect(within(side).getByRole('link', { name: 'Contas' }).getAttribute('href')).toBe('/admin/contas')
    expect(within(side).getByRole('link', { name: 'Auditoria' }).getAttribute('href')).toBe('/admin/auditoria')
  })
})
