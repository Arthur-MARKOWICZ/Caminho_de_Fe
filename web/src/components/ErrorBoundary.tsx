import { Component, type ErrorInfo, type ReactNode } from 'react'

import { ErrorState } from '@/components/ErrorState'

const CHUNK_ERROR =
  /Failed to fetch dynamically imported module|error loading dynamically imported module|Importing a module script failed/
const RELOAD_KEY = 'chunk-reload-at'
const RELOAD_GUARD_MS = 10_000

// Reload at most once per 10 s so a truly missing asset ends in the error state.
function reloadForStaleChunk(error: Error): boolean {
  if (!CHUNK_ERROR.test(error.message)) {
    return false
  }
  const last = Number(sessionStorage.getItem(RELOAD_KEY) ?? 0)
  if (Date.now() - last <= RELOAD_GUARD_MS) {
    return false
  }
  sessionStorage.setItem(RELOAD_KEY, String(Date.now()))
  location.reload()
  return true
}

export class ErrorBoundary extends Component<{ children: ReactNode }, { error: Error | null }> {
  state: { error: Error | null } = { error: null }

  static getDerivedStateFromError(error: Error) {
    return { error }
  }

  componentDidCatch(error: Error, info: ErrorInfo) {
    console.error(error, info.componentStack)
    reloadForStaleChunk(error)
  }

  render() {
    if (this.state.error) {
      return (
        <ErrorState
          title="Algo deu errado."
          onRetry={() => this.setState({ error: null })}
        >
          <p>Não foi possível exibir esta tela. Tente de novo.</p>
        </ErrorState>
      )
    }
    return this.props.children
  }
}
