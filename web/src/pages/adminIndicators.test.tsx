import { cleanup, screen, within } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { learnerAccount, progressWith, renderApp } from '@/test/renderApp'

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})

const admin = { ...learnerAccount, id: 'a1', email: 'chefe@example.com', role: 'admin' as const }
const progress = progressWith([])
const json = (body: unknown, status = 200) =>
  new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } })

function metricsApi(data: { active: unknown; completion: unknown; quiz: unknown }, status = 200) {
  return (url: string) => {
    if (!url.startsWith('/api/v1/admin/metrics/')) return undefined
    if (status !== 200) return json({ error: 'internal_error' }, status)
    if (url.includes('/active')) return json(data.active)
    if (url.includes('/completion')) return json(data.completion)
    return json(data.quiz)
  }
}

describe('admin indicators screen', () => {
  it('shows the three aggregates, masked counts included, and no rate when omitted', async () => {
    renderApp('/admin/indicadores', progress, [], {
      session: admin,
      handle: metricsApi({
        active: [{ day: '2026-12-03', active: 12 }, { day: '2026-12-02', active: '<5' }],
        completion: [{ trail: 'esboco', started: 10, completed: 4, rate: 0.4, lessons: [{ lesson: 'l1', completed: '<5' }] }],
        quiz: [{ quiz: 'qz', question: 'q1', answers: '<5' }],
      }),
    })

    const active = await screen.findByRole('table', { name: 'Aprendizes ativos por dia' })
    expect(within(active).getByText('12')).toBeTruthy()
    expect(within(active).getByText('<5')).toBeTruthy()
    const completion = await screen.findByRole('table', { name: 'Conclusão por trilha' })
    expect(within(completion).getByText('40%')).toBeTruthy()
    expect(within(completion).getByText(/l1: <5 conclusões/)).toBeTruthy()
    const quiz = await screen.findByRole('table', { name: 'Erro por questão de quiz' })
    expect(within(quiz).getAllByText('<5').length).toBe(1)
    expect(within(quiz).getByText('—')).toBeTruthy() // sem fração quando há menos de 5 respostas
  })

  it('says there is no data on an empty database, without error', async () => {
    renderApp('/admin/indicadores', progress, [], { session: admin, handle: metricsApi({ active: [], completion: [], quiz: [] }) })

    expect(await screen.findAllByText('Ainda não há dados.')).toHaveLength(3)
    expect(screen.queryByRole('alert')).toBeNull()
  })

  it('shows an error state with retry when the API fails', async () => {
    renderApp('/admin/indicadores', progress, [], { session: admin, handle: metricsApi({ active: [], completion: [], quiz: [] }, 500) })
    expect((await screen.findAllByRole('alert')).length).toBeGreaterThan(0)
  })
})
