import { fireEvent, render, screen } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { ErrorBoundary } from '@/components/ErrorBoundary'

let broken = true
function Child() {
  if (broken) {
    throw new Error('boom')
  }
  return <p>ok</p>
}

function ChunkChild(): never {
  throw new TypeError('Failed to fetch dynamically imported module: /x.js')
}

describe('ErrorBoundary', () => {
  const reload = vi.fn()

  beforeEach(() => {
    broken = true
    reload.mockClear()
    sessionStorage.clear()
    vi.spyOn(console, 'error').mockImplementation(() => {})
    vi.stubGlobal('location', { ...window.location, reload })
  })
  afterEach(() => {
    vi.unstubAllGlobals()
    vi.restoreAllMocks()
  })

  it('shows the error state and recovers on retry', () => {
    render(
      <ErrorBoundary>
        <Child />
      </ErrorBoundary>,
    )
    expect(screen.getByRole('alert')).toBeTruthy()
    broken = false
    fireEvent.click(screen.getByRole('button', { name: 'Tentar de novo' }))
    expect(screen.getByText('ok')).toBeTruthy()
    expect(reload).not.toHaveBeenCalled()
  })

  it('reloads once on a chunk error, then shows the error', () => {
    const tree = (
      <ErrorBoundary>
        <ChunkChild />
      </ErrorBoundary>
    )
    render(tree)
    expect(reload).toHaveBeenCalledTimes(1)
    render(tree)
    expect(reload).toHaveBeenCalledTimes(1)
    expect(screen.getAllByRole('button', { name: 'Tentar de novo' }).length).toBe(2)
  })
})
