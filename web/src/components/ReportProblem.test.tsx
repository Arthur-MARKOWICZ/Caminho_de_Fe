import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { ReportProblem } from '@/components/ReportProblem'

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})

function setup(status: number) {
  const fetchMock = vi.fn(async () => new Response(null, { status }))
  vi.stubGlobal('fetch', fetchMock)
  render(
    <QueryClientProvider client={new QueryClient({ defaultOptions: { mutations: { retry: false } } })}>
      <ReportProblem kind="lesson" id="a-fe" />
    </QueryClientProvider>,
  )
  fireEvent.click(screen.getByRole('button', { name: 'Reportar um problema' }))
  return fetchMock
}

describe('ReportProblem', () => {
  it('opens a labelled dialog with the privacy notice and sends the report', async () => {
    const fetchMock = setup(201)
    const dialog = screen.getByRole('dialog', { name: 'Reportar um problema' })
    expect(dialog.textContent).toContain('só o autor o vê')

    fireEvent.change(screen.getByLabelText('Tipo do problema'), { target: { value: 'doctrinal' } })
    fireEvent.change(screen.getByLabelText('O que está errado?'), { target: { value: ' Erro aqui ' } })
    fireEvent.change(screen.getByLabelText(/E-mail/), { target: { value: 'ana@example.com' } })
    fireEvent.click(screen.getByRole('button', { name: 'Enviar reporte' }))

    await waitFor(() => expect(screen.getByRole('status').textContent).toContain('Reporte enviado'))
    expect(screen.queryByRole('dialog')).toBeNull()
    const [url, init] = fetchMock.mock.calls[0] as unknown as [string, RequestInit]
    expect(url).toBe('/api/v1/reports')
    expect(JSON.parse(String(init.body))).toEqual({
      kind: 'lesson',
      id: 'a-fe',
      problem: 'doctrinal',
      body: 'Erro aqui',
      email: 'ana@example.com',
    })
  })

  it('keeps the dialog and the typed text when the send fails', async () => {
    setup(429)
    fireEvent.change(screen.getByLabelText('O que está errado?'), { target: { value: 'Meu texto' } })
    fireEvent.click(screen.getByRole('button', { name: 'Enviar reporte' }))

    const alert = await screen.findByRole('alert')
    expect(alert.textContent).toContain('Muitas tentativas')
    expect(screen.getByRole('dialog')).toBeTruthy()
    expect((screen.getByLabelText('O que está errado?') as HTMLTextAreaElement).value).toBe('Meu texto')
  })

  it('is keyboard operable: native controls, Cancel closes', () => {
    setup(201)
    // Native form controls and buttons are tabbable; no custom key handling to break.
    expect(screen.getByLabelText('O que está errado?').tagName).toBe('TEXTAREA')
    fireEvent.click(screen.getByRole('button', { name: 'Cancelar' }))
    expect(screen.queryByRole('dialog')).toBeNull()
  })
})
