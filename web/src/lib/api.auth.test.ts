import { afterEach, describe, expect, it, vi } from 'vitest'

import { fetchProgress, loginLearner, onAuthRequired } from '@/lib/api'

afterEach(() => vi.unstubAllGlobals())

function stubFetch(status: number, body: unknown) {
  vi.stubGlobal(
    'fetch',
    vi.fn(async () => new Response(JSON.stringify(body), { status })),
  )
}

describe('401 auth_required', () => {
  it('notifies the listener once and still fails the call', async () => {
    stubFetch(401, { error: 'auth_required' })
    const listener = vi.fn()
    const off = onAuthRequired(listener)

    await expect(fetchProgress()).rejects.toMatchObject({ status: 401 })

    expect(listener).toHaveBeenCalledTimes(1)
    off()
  })

  it('ignores other errors and stops after unsubscribing', async () => {
    const listener = vi.fn()
    const off = onAuthRequired(listener)

    stubFetch(500, { error: 'internal_error' })
    await expect(fetchProgress()).rejects.toMatchObject({ status: 500 })
    off()
    stubFetch(401, { error: 'auth_required' })
    await expect(fetchProgress()).rejects.toMatchObject({ status: 401 })

    expect(listener).not.toHaveBeenCalled()
  })

  it('does not treat a wrong password as a lost session', async () => {
    stubFetch(401, { error: 'invalid_credentials' })
    const listener = vi.fn()
    const off = onAuthRequired(listener)

    await expect(loginLearner({ email: 'a@b.c', password: 'x' })).rejects.toMatchObject({
      code: 'invalid_credentials',
    })

    expect(listener).not.toHaveBeenCalled()
    off()
  })
})
