import { cleanup, fireEvent, screen, waitFor, within } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'

import type { Quiz, QuizAttemptResult } from '@/lib/api'
import { draftEditorial, lesson, learnerAccount, progressWith, renderApp } from '@/test/renderApp'

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})

const noQuizUrl = '/trilhas/t1/cursos/c1/modulos/m1/licoes/sem-quiz'
const quizUrl = '/trilhas/t1/cursos/c1/modulos/m1/licoes/perfeita/quiz'
const invite = /Entre para salvar seu progresso e ganhar XP/

function requested(): string[] {
  return vi.mocked(fetch).mock.calls.map(([url]) => String(url))
}

const header = () => screen.getAllByRole('banner')[0]

describe('session in the header', () => {
  it('offers sign in and sign up to a visitor, and never asks for progress', async () => {
    renderApp('/biblioteca', progressWith([]), [], { session: null })

    expect(await within(header()).findByRole('link', { name: 'Entrar' })).toBeTruthy()
    expect(within(header()).getByRole('link', { name: 'Criar conta' })).toBeTruthy()
    expect(within(header()).queryByRole('button', { name: 'Sair' })).toBeNull()
    await waitFor(() => expect(requested()).toContain('/api/v1/auth/me'))
    expect(requested()).not.toContain('/api/v1/progress')
  })

  it('shows the account email and a sign out button when signed in', async () => {
    renderApp('/biblioteca', progressWith([]))

    expect(await within(header()).findByText(learnerAccount.email)).toBeTruthy()
    expect(within(header()).getByRole('button', { name: 'Sair' })).toBeTruthy()
    expect(within(header()).queryByRole('link', { name: 'Entrar' })).toBeNull()
  })

  it('signs out and goes back to the visitor header', async () => {
    renderApp('/biblioteca', progressWith([]))
    fireEvent.click(await within(header()).findByRole('button', { name: 'Sair' }))

    expect(await within(header()).findByRole('link', { name: 'Entrar' })).toBeTruthy()
    expect(requested()).toContain('/api/v1/auth/logout')
  })
})

describe('visitor without a session', () => {
  it('sees an invitation in place of "Marcar como concluída" and does not record activity', async () => {
    renderApp(noQuizUrl, progressWith([]), [lesson('sem-quiz', null)], { session: null })

    expect(await screen.findByText(invite)).toBeTruthy()
    expect(screen.queryByRole('button', { name: 'Marcar como concluída' })).toBeNull()
    const link = within(screen.getByRole('main')).getByRole('link', { name: 'Entrar' })
    expect(link.getAttribute('href')).toBe('/entrar')
    expect(requested()).not.toContain('/api/v1/activity')
    expect(requested()).not.toContain('/api/v1/favorites')
  })

  it('sees an invitation in place of the favorite toggle', async () => {
    renderApp(noQuizUrl, progressWith([]), [lesson('sem-quiz', null)], { session: null })
    await screen.findByText(invite)

    expect(screen.queryByRole('button', { name: /Favoritar/ })).toBeNull()
    expect(screen.getByRole('link', { name: /Entre para favoritar/ })).toBeTruthy()
  })

  it('sees an invitation in place of level and XP on the home page', async () => {
    renderApp('/', progressWith([]), [], { session: null })

    expect(await screen.findByText(invite)).toBeTruthy()
    expect(screen.queryByText('Nível')).toBeNull()
    expect(screen.queryByText(/para revisar/)).toBeNull()
  })

  it('sees an invitation on the favorites and review pages', async () => {
    renderApp('/favoritos', progressWith([]), [], { session: null })
    expect(await screen.findByText(/Entre para guardar seus favoritos/)).toBeTruthy()
    cleanup()

    renderApp('/revisar', progressWith([]), [], { session: null })
    expect(await screen.findByText(/Entre para acompanhar o que revisar/)).toBeTruthy()
  })
})

describe('quiz result', () => {
  const quiz: Quiz = {
    id: 'perfeita',
    lessonId: 'perfeita',
    pass: 1,
    questions: [
      {
        id: 'q1',
        type: 'multiple_choice',
        prompt: 'Primeira pergunta?',
        options: [
          { id: 'a', text: 'Opção um' },
          { id: 'b', text: 'Opção dois' },
        ],
      },
    ],
    editorial: draftEditorial(),
  }
  const result = (saved: boolean): QuizAttemptResult => ({
    id: saved ? 1 : 0,
    submittedAt: '2026-11-17T00:00:00Z',
    correct: 1,
    total: 1,
    pass: 1,
    passed: true,
    lessonCompleted: saved,
    xpAwarded: saved ? 97 : 0,
    saved,
    results: [
      { questionId: 'q1', chosenOptionId: 'a', correctOptionId: 'a', isCorrect: true, explanation: 'Explicação.' },
    ],
  })

  async function answer() {
    fireEvent.click(await screen.findByLabelText('Opção um'))
    fireEvent.click(screen.getByRole('button', { name: 'Enviar respostas' }))
  }

  it('asks the visitor to sign in when the attempt came back unsaved', async () => {
    renderApp(quizUrl, progressWith([]), [lesson('perfeita', 'perfeita')], {
      session: null,
      quizzes: [quiz],
      attemptResult: result(false),
    })
    await answer()

    expect(await screen.findByText(invite)).toBeTruthy()
    expect(within(screen.getByRole('main')).getByRole('link', { name: 'Entrar' }).getAttribute('href')).toBe('/entrar')
    expect(screen.queryByText(/Suas tentativas/)).toBeNull()
  })

  it('does not ask a signed-in learner to sign in', async () => {
    renderApp(quizUrl, progressWith([]), [lesson('perfeita', 'perfeita')], {
      quizzes: [quiz],
      attemptResult: result(true),
    })
    await answer()

    expect(await screen.findByRole('heading', { name: /lição concluída/ })).toBeTruthy()
    expect(screen.queryByText(invite)).toBeNull()
    expect(screen.getByText(/Suas tentativas/)).toBeTruthy()
  })
})

describe('sign in and sign up screens', () => {
  it('signs in, returns home and shows the account in the header', async () => {
    renderApp('/entrar', progressWith([]), [], { session: null })
    fireEvent.change(await screen.findByLabelText('E-mail'), { target: { value: 'ana@example.com' } })
    fireEvent.change(screen.getByLabelText('Senha'), { target: { value: 'uma senha longa' } })
    fireEvent.click(screen.getByRole('button', { name: 'Entrar' }))

    expect(await within(header()).findByText('ana@example.com')).toBeTruthy()
    expect(await screen.findByRole('heading', { name: 'Início' })).toBeTruthy()
  })

  it('shows one message for a wrong e-mail or password', async () => {
    renderApp('/entrar', progressWith([]), [], { session: null })
    fireEvent.change(await screen.findByLabelText('E-mail'), { target: { value: 'errada@example.com' } })
    fireEvent.change(screen.getByLabelText('Senha'), { target: { value: 'uma senha longa' } })
    fireEvent.click(screen.getByRole('button', { name: 'Entrar' }))

    expect((await screen.findByRole('alert')).textContent).toContain('E-mail ou senha incorretos')
  })

  it('signs up with at least 10 characters and refuses shorter passwords without calling the API', async () => {
    renderApp('/criar-conta', progressWith([]), [], { session: null })
    fireEvent.change(await screen.findByLabelText('E-mail'), { target: { value: 'ana@example.com' } })
    fireEvent.change(screen.getByLabelText('Senha'), { target: { value: 'curta' } })
    fireEvent.click(screen.getByRole('button', { name: 'Criar conta' }))

    expect((await screen.findByRole('alert')).textContent).toContain('pelo menos 10 caracteres')
    expect(requested()).not.toContain('/api/v1/auth/register')

    fireEvent.change(screen.getByLabelText('Senha'), { target: { value: 'dez caracteres ok' } })
    fireEvent.click(screen.getByRole('button', { name: 'Criar conta' }))

    expect(await within(header()).findByText('ana@example.com')).toBeTruthy()
  })
})
