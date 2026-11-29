import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { act, cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import { useEffect } from 'react'
import { MemoryRouter, useLocation, useNavigate, type NavigateFunction } from 'react-router'
import { afterEach, describe, expect, it, vi } from 'vitest'

import App from '@/App'
import type { Quiz, QuizAttemptResult } from '@/lib/api'
import { draftEditorial, lesson, progressWith, renderApp } from '@/test/renderApp'

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})

const quizUrl = '/trilhas/t1/cursos/c1/modulos/m1/licoes/perfeita/quiz'

const quiz: Quiz = {
  id: 'perfeita',
  lessonId: 'perfeita',
  pass: 2,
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
    {
      id: 'q2',
      type: 'true_false',
      prompt: 'Segunda pergunta?',
      options: [
        { id: 'true', text: 'Verdadeiro' },
        { id: 'false', text: 'Falso' },
      ],
    },
    {
      id: 'q3',
      type: 'multiple_choice',
      prompt: 'Terceira pergunta?',
      options: [
        { id: 'x', text: 'Resposta X' },
        { id: 'y', text: 'Resposta Y' },
      ],
    },
  ],
  editorial: draftEditorial('historica'),
}

function attemptResult(correct: number, passed: boolean): QuizAttemptResult {
  return {
    id: 1,
    submittedAt: '2026-11-17T00:00:00Z',
    correct,
    total: 3,
    pass: 2,
    passed,
    lessonCompleted: passed,
    xpAwarded: passed ? 97 : 0,
    saved: true,
    results: [
      { questionId: 'q1', chosenOptionId: 'a', correctOptionId: 'a', isCorrect: true, explanation: 'Explicação um.' },
      { questionId: 'q2', chosenOptionId: 'true', correctOptionId: 'true', isCorrect: correct >= 2, explanation: 'Explicação dois.' },
      { questionId: 'q3', chosenOptionId: 'x', correctOptionId: 'y', isCorrect: false, explanation: 'Explicação três.' },
    ],
  }
}

function postedBodies(): unknown[] {
  return vi
    .mocked(fetch)
    .mock.calls.filter(([, init]) => init?.method === 'POST')
    .map(([, init]) => JSON.parse(String(init?.body)))
}

function prompt(): string | null {
  return screen.getByRole('group').querySelector('h2')?.textContent ?? null
}

async function answerAll() {
  fireEvent.click(await screen.findByLabelText('Opção um'))
  fireEvent.click(screen.getByRole('button', { name: 'Próxima' }))
  fireEvent.click(await screen.findByLabelText('Verdadeiro'))
  fireEvent.click(screen.getByRole('button', { name: 'Próxima' }))
  fireEvent.click(await screen.findByLabelText('Resposta X'))
  fireEvent.click(screen.getByRole('button', { name: 'Enviar respostas' }))
}

function renderQuiz(
  path = quizUrl,
  result: QuizAttemptResult = attemptResult(2, true),
  completed: string[] = [],
) {
  renderApp(path, progressWith([], completed), [lesson('perfeita', 'perfeita')], {
    quizzes: [quiz],
    attemptResult: result,
  })
}

// renderQuizWithHistory opens `path` with "/" behind it in the history and
// returns a probe that reads the current URL and walks the history.
function renderQuizWithHistory(path: string, result: QuizAttemptResult = attemptResult(2, true)) {
  // renderApp stubs fetch with the fixtures; its own tree is dropped.
  renderQuiz(path, result)
  cleanup()

  const probe: { search: string; pathname: string; navigate?: NavigateFunction } = {
    search: '',
    pathname: '',
  }
  // The probe records the location on commit: router updates may render
  // in a transition first, and only a committed location is on screen.
  function LocationProbe() {
    const location = useLocation()
    const navigate = useNavigate()
    useEffect(() => {
      probe.search = location.search
      probe.pathname = location.pathname
      probe.navigate = navigate
    }, [location, navigate])
    return null
  }
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  render(
    <QueryClientProvider client={queryClient}>
      <MemoryRouter initialEntries={['/', path]} initialIndex={1}>
        <LocationProbe />
        <App />
      </MemoryRouter>
    </QueryClientProvider>,
  )
  return {
    probe,
    back: () => act(() => void probe.navigate!(-1)),
  }
}

describe('quiz in steps', () => {
  it('shows one question at a time with header, counter and progress', async () => {
    renderQuiz()
    expect(await screen.findByText('Primeira pergunta?')).toBeTruthy()
    expect(screen.queryByText('Segunda pergunta?')).toBeNull()
    expect(screen.getByRole('heading', { level: 1 }).textContent).toBe('Quiz · perfeita')
    expect(screen.getByText(/1 \/ 3/)).toBeTruthy()
    expect(screen.getByRole('progressbar', { name: 'Progresso do quiz' })).toBeTruthy()
    expect(screen.getByText('Histórica')).toBeTruthy()
    expect(screen.queryByRole('region', { name: 'Informações editoriais' })).toBeNull()
    await waitFor(() => expect(document.title).toBe('Quiz: perfeita · Caminhos da Fé'))
  })

  it('disables Próxima until answered and keeps answers when going back', async () => {
    renderQuiz()
    await screen.findByText('Primeira pergunta?')
    const nextButton = screen.getByRole('button', { name: 'Próxima' }) as HTMLButtonElement
    expect(nextButton.disabled).toBe(true)
    expect(screen.queryByRole('button', { name: 'Anterior' })).toBeNull()

    fireEvent.click(screen.getByLabelText('Opção dois'))
    expect(nextButton.disabled).toBe(false)
    fireEvent.click(nextButton)

    expect(await screen.findByText('Segunda pergunta?')).toBeTruthy()
    expect(screen.getByText(/2 \/ 3/)).toBeTruthy()
    expect(document.activeElement?.textContent).toBe('Segunda pergunta?')

    fireEvent.click(screen.getByRole('button', { name: 'Anterior' }))
    expect(await screen.findByText('Primeira pergunta?')).toBeTruthy()
    expect((screen.getByLabelText('Opção dois') as HTMLInputElement).checked).toBe(true)
  })

  it('opens the question named by ?q and falls back to the first on an invalid one', async () => {
    renderQuiz(`${quizUrl}?q=abc`)
    await screen.findByText('Primeira pergunta?')
    cleanup()
    vi.unstubAllGlobals()

    renderQuiz(`${quizUrl}?q=9`)
    await screen.findByText('Primeira pergunta?')
    cleanup()
    vi.unstubAllGlobals()

    // An unanswered question cannot be skipped through the URL.
    renderQuiz(`${quizUrl}?q=3`)
    await screen.findByText('Primeira pergunta?')
    expect(prompt()).toBe('Primeira pergunta?')
  })

  it('rewrites an invalid ?q to the question shown', async () => {
    for (const q of ['abc', '9']) {
      const { probe } = renderQuizWithHistory(`${quizUrl}?q=${q}`)
      await screen.findByText('Primeira pergunta?')
      await waitFor(() => expect(probe.search).toBe('?q=1'))
      cleanup()
      vi.unstubAllGlobals()
    }
  })

  it('fixes ?q past the first unanswered question without skipping ahead on answer', async () => {
    const { probe, back } = renderQuizWithHistory(`${quizUrl}?q=3`)
    await screen.findByText('Primeira pergunta?')
    await waitFor(() => expect(probe.search).toBe('?q=1'))

    // Answering the first question does not jump to the second on its own.
    fireEvent.click(screen.getByLabelText('Opção um'))
    expect(prompt()).toBe('Primeira pergunta?')
    expect(probe.search).toBe('?q=1')

    fireEvent.click(screen.getByRole('button', { name: 'Próxima' }))
    expect(await screen.findByText('Segunda pergunta?')).toBeTruthy()
    expect(probe.search).toBe('?q=2')

    // The rewrite replaced the entry, so going back stays in the quiz.
    back()
    expect(await screen.findByText('Primeira pergunta?')).toBeTruthy()
    expect(probe.search).toBe('?q=1')
    expect(probe.pathname).toBe(quizUrl)
  })

  it('keeps browser back between questions answered in order', async () => {
    const { probe, back } = renderQuizWithHistory(quizUrl)
    fireEvent.click(await screen.findByLabelText('Opção um'))
    fireEvent.click(screen.getByRole('button', { name: 'Próxima' }))
    fireEvent.click(await screen.findByLabelText('Verdadeiro'))
    fireEvent.click(screen.getByRole('button', { name: 'Próxima' }))
    expect(await screen.findByText('Terceira pergunta?')).toBeTruthy()
    expect(probe.search).toBe('?q=3')

    back()
    expect(await screen.findByText('Segunda pergunta?')).toBeTruthy()
    expect(probe.search).toBe('?q=2')
  })

  it('sends every answer in a single attempt', async () => {
    renderQuiz()
    await answerAll()
    await screen.findByText('Aprovado · lição concluída')
    expect(postedBodies()).toEqual([
      {
        answers: [
          { questionId: 'q1', optionId: 'a' },
          { questionId: 'q2', optionId: 'true' },
          { questionId: 'q3', optionId: 'x' },
        ],
      },
    ])
  })
})

describe('quiz not found', () => {
  it('names the tab after the missing page for an unknown lesson', async () => {
    renderQuiz('/trilhas/t1/cursos/c1/modulos/m1/licoes/nao-existe/quiz')
    expect(
      await screen.findByRole('heading', { level: 1, name: 'Esta página não existe.' }),
    ).toBeTruthy()
    await waitFor(() => expect(document.title).toBe('Página não encontrada · Caminhos da Fé'))
  })
})

describe('quiz result', () => {
  it('shows score, XP, marks and the next lesson when passed, focusing the result', async () => {
    renderQuiz()
    await answerAll()

    const heading = await screen.findByRole('heading', { level: 1, name: /Aprovado · lição concluída/ })
    await waitFor(() => expect(document.activeElement).toBe(heading))
    expect(screen.getByText('2/3')).toBeTruthy()
    expect(screen.getByText('+97 XP')).toBeTruthy()
    expect(screen.getByText('Ela fica marcada para revisar até você acertar tudo.')).toBeTruthy()
    expect(screen.getByText('Você acertou 2 de 3. Aprovado.').getAttribute('aria-live')).toBe('polite')

    expect(screen.getAllByText('Correta')).toHaveLength(2)
    expect(screen.getAllByText('Incorreta')).toHaveLength(1)
    expect(screen.getByText('Resposta correta: B · Resposta Y')).toBeTruthy()

    // Next lesson: first lesson of the module not completed, never this one.
    const next = screen.getByRole('link', { name: 'Próxima lição: Lição com erros' })
    expect(next.getAttribute('href')).toBe('/trilhas/t1/cursos/c1/modulos/m1/licoes/com-erros')
    expect(screen.getByRole('button', { name: 'Refazer quiz' })).toBeTruthy()
    expect(screen.getByText('Suas tentativas').closest('details')?.open).toBe(false)
  })

  it('offers going back to the trail when there is no next lesson', async () => {
    renderQuiz(quizUrl, attemptResult(3, true), ['com-erros', 'sem-quiz'])
    await answerAll()
    const back = await screen.findByRole('link', { name: 'Voltar à trilha' })
    expect(back.getAttribute('href')).toBe('/trilhas/t1')
    expect(screen.queryByRole('link', { name: /Próxima lição/ })).toBeNull()
  })

  it('offers retrying and rereading the lesson when failed', async () => {
    renderQuiz(quizUrl, attemptResult(1, false))
    await answerAll()

    const heading = await screen.findByRole('heading', { level: 1, name: /Ainda não foi desta vez/ })
    await waitFor(() => expect(document.activeElement).toBe(heading))
    expect(screen.getByText('1/3')).toBeTruthy()
    expect(screen.getByText(/\+0 XP/)).toBeTruthy()
    expect(screen.getByText('Você acertou 1 de 3. Ainda não foi desta vez.')).toBeTruthy()
    const reread = screen.getByRole('link', { name: 'Reler a lição' })
    expect(reread.getAttribute('href')).toBe('/trilhas/t1/cursos/c1/modulos/m1/licoes/perfeita')
    expect(screen.queryByRole('link', { name: /Próxima lição/ })).toBeNull()

    fireEvent.click(screen.getByRole('button', { name: 'Refazer quiz' }))
    expect(await screen.findByText('Primeira pergunta?')).toBeTruthy()
    expect((screen.getByLabelText('Opção um') as HTMLInputElement).checked).toBe(false)
    expect(within(screen.getByRole('group')).getAllByRole('radio')).toHaveLength(2)
  })

  it('retries in place, so the URL and the question shown never diverge', async () => {
    const { probe, back } = renderQuizWithHistory(quizUrl, attemptResult(1, false))
    await answerAll()
    fireEvent.click(await screen.findByRole('button', { name: 'Refazer quiz' }))
    expect(await screen.findByText('Primeira pergunta?')).toBeTruthy()
    expect(probe.search).toBe('?q=1')

    // Older entries (?q=2) are corrected to the question actually shown.
    back()
    expect(await screen.findByText('Primeira pergunta?')).toBeTruthy()
    await waitFor(() => expect(probe.search).toBe('?q=1'))
    expect(prompt()).toBe('Primeira pergunta?')
  })
})
