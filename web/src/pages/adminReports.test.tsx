import { cleanup, fireEvent, screen, waitFor, within } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'

import type { AdminReport } from '@/admin/adminApi'
import { learnerAccount, progressWith, renderApp } from '@/test/renderApp'

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})

const admin = { ...learnerAccount, id: 'a1', email: 'chefe@example.com', role: 'admin' as const }
const progress = progressWith([])
const json = (body: unknown, status = 200) =>
  new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } })

function report(id: number, over: Partial<AdminReport> = {}): AdminReport {
  return {
    id, createdAt: '2026-01-02T10:00:00Z', kind: 'lesson', itemId: 'a-biblia', problem: 'typo',
    body: `Texto do reporte ${id}`, state: 'open', note: '', ...over,
  }
}

function reportsApi(opts: { failState?: boolean } = {}) {
  let reports = [report(2, { kind: 'glossary', itemId: 'graca' }), report(1)]
  const calls: string[] = []
  const handle = (url: string, init?: RequestInit) => {
    if (!url.startsWith('/api/v1/admin/reports')) return undefined
    const method = init?.method ?? 'GET'
    calls.push(`${method} ${url}`)
    const u = new URL(url, 'http://x')
    if (method === 'POST') {
      if (opts.failState) return json({ error: 'internal_error' }, 500)
      const id = Number(u.pathname.split('/')[5])
      const body = JSON.parse(String(init?.body)) as { state: AdminReport['state']; note: string }
      reports = reports.map((r) => (r.id === id ? { ...r, state: body.state, note: body.note } : r))
      return json(reports.find((r) => r.id === id))
    }
    const state = u.searchParams.get('state')
    const kind = u.searchParams.get('kind')
    const items = reports.filter((r) => (!state || r.state === state) && (!kind || r.kind === kind))
    return json({ items, page: 1, pageSize: 25, total: items.length })
  }
  return { calls, handle }
}

describe('admin reports screen', () => {
  it('lists reports with state and links to the reported item', async () => {
    renderApp('/admin/reportes', progress, [], { session: admin, handle: reportsApi().handle })

    expect(await screen.findByText('Texto do reporte 1')).toBeTruthy()
    expect(screen.getByText('Texto do reporte 2')).toBeTruthy()
    // Glossário tem página pública; lição só o editor.
    expect(screen.getByRole('link', { name: /Ver página.*graca/ }).getAttribute('href')).toBe('/glossario/graca')
    expect(screen.getByRole('link', { name: /Abrir no editor a-biblia/ }).getAttribute('href')).toBe(
      '/admin/conteudo/editar?path=lessons%2Fa-biblia.md',
    )
  })

  it('resolves with a note and the list reflects it without reloading', async () => {
    const api = reportsApi()
    renderApp('/admin/reportes', progress, [], { session: admin, handle: api.handle })
    await screen.findByText('Texto do reporte 1')

    fireEvent.change(screen.getByLabelText(/Nota.*reporte 1/), { target: { value: 'Corrigido na lição' } })
    fireEvent.click(screen.getByRole('button', { name: 'Resolver reporte 1' }))

    expect(await screen.findByText('Nota: Corrigido na lição')).toBeTruthy()
    expect(screen.getByRole('button', { name: 'Reabrir reporte 1' })).toBeTruthy()
    expect(api.calls).toContain('POST /api/v1/admin/reports/1/state')
  })

  it('filters by state and by type through the API', async () => {
    const api = reportsApi()
    renderApp('/admin/reportes', progress, [], { session: admin, handle: api.handle })
    await screen.findByText('Texto do reporte 1')

    fireEvent.change(screen.getByLabelText('Estado'), { target: { value: 'open' } })
    fireEvent.change(screen.getByLabelText('Tipo de conteúdo'), { target: { value: 'glossary' } })

    await waitFor(() => expect(api.calls.some((c) => c.includes('state=open') && c.includes('kind=glossary'))).toBe(true))
    expect(await screen.findByText('Texto do reporte 2')).toBeTruthy()
    expect(screen.queryByText('Texto do reporte 1')).toBeNull()
    expect(api.calls.some((c) => c.includes('state=open') && c.includes('kind=glossary'))).toBe(true)
  })

  it('shows the error and keeps the previous state when the change fails', async () => {
    renderApp('/admin/reportes', progress, [], { session: admin, handle: reportsApi({ failState: true }).handle })
    await screen.findByText('Texto do reporte 1')

    fireEvent.click(screen.getByRole('button', { name: 'Descartar reporte 1' }))

    expect((await screen.findByRole('alert')).textContent).toMatch(/estado anterior foi mantido/)
    const item = screen.getByText('Texto do reporte 1').closest('li') as HTMLElement
    expect(within(item).getByText(/Aberto/)).toBeTruthy()
  })
})
