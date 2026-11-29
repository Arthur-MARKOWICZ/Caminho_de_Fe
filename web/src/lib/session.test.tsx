import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { act, cleanup, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { fetchProgress } from '@/lib/api'
import { SessionSync, sessionKey, useSession } from '@/lib/session'

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})

function Probe() {
  return <p>{useSession().status}</p>
}

describe('session state', () => {
  it('clears the session and learner data when any call answers 401 auth_required', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(async (url: string) =>
        url === '/api/v1/auth/me'
          ? new Response(JSON.stringify({ id: 'u1', email: 'a@b.c', role: 'learner' }), { status: 200 })
          : new Response(JSON.stringify({ error: 'auth_required' }), { status: 401 }),
      ),
    )
    const client = new QueryClient()
    client.setQueryData(['progress'], { stale: true })
    render(
      <QueryClientProvider client={client}>
        <SessionSync />
        <Probe />
      </QueryClientProvider>,
    )
    expect(await screen.findByText('authenticated')).toBeTruthy()

    await act(async () => {
      await fetchProgress().catch(() => undefined)
    })

    expect(await screen.findByText('anonymous')).toBeTruthy()
    expect(client.getQueryData(sessionKey)).toBeNull()
    expect(client.getQueryData(['progress'])).toBeUndefined()
  })
})
