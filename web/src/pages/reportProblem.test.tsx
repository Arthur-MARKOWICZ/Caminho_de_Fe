import { cleanup, fireEvent, screen, waitFor } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'

import type { Quiz, QuizAttemptResult } from '@/lib/api'
import { draftEditorial, lesson, progressWith, renderApp } from '@/test/renderApp'

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})

const empty = progressWith([])

const content = {
  libraryEntries: [
    {
      id: 'cruz',
      title: 'Cruz',
      categoryId: 'simbolos',
      summary: 'Sinal.',
      bodyMarkdown: 'Texto.',
      editorial: draftEditorial('doutrinaria'),
      related: [],
    },
  ],
  glossary: {
    terms: [
      { id: 'diacono', term: 'Diácono', definitionMarkdown: 'Ministro.', editorial: draftEditorial('doutrinaria') },
    ],
  },
  timelineEvents: [
    {
      id: 'niceia',
      title: 'Niceia',
      summary: 'Concílio.',
      year: 325,
      approximate: false,
      dateLabel: '325',
      bodyMarkdown: 'Texto.',
      editorial: draftEditorial('historica'),
      related: [],
    },
  ],
}

// sendReport opens the report dialog on the page, fills it and returns the posted body.
async function sendReport(path: string, extra: Parameters<typeof renderApp>[3] = {}) {
  let posted: unknown
  renderApp(path, empty, [lesson('sem-quiz', null)], {
    ...content,
    ...extra,
    handle: (url, init) => {
      if (url === '/api/v1/reports') {
        posted = JSON.parse(String(init?.body))
        return new Response(null, { status: 201 })
      }
    },
  })
  fireEvent.click(await screen.findByRole('button', { name: /Reportar um problema/ }))
  fireEvent.change(screen.getByLabelText('O que está errado?'), { target: { value: 'Erro.' } })
  fireEvent.click(screen.getByRole('button', { name: 'Enviar reporte' }))
  await waitFor(() => expect(posted).toBeDefined())
  return posted
}

const sent = (kind: string, id: string) => ({ kind, id, problem: 'typo', body: 'Erro.' })

describe('report a problem entry points', () => {
  it('reports a lesson', async () => {
    expect(await sendReport('/trilhas/t1/cursos/c1/modulos/m1/licoes/sem-quiz')).toMatchObject(
      sent('lesson', 'sem-quiz'),
    )
  })

  it('reports a library entry', async () => {
    expect(await sendReport('/biblioteca/cruz')).toMatchObject(sent('library', 'cruz'))
  })

  it('reports a glossary term', async () => {
    expect(await sendReport('/glossario/diacono')).toMatchObject(sent('glossary', 'diacono'))
  })

  it('reports a timeline event', async () => {
    expect(await sendReport('/linha-do-tempo/niceia')).toMatchObject(sent('timeline', 'niceia'))
  })

  it('reports a quiz from its result', async () => {
    const quiz: Quiz = {
      id: 'sem-quiz',
      lessonId: 'sem-quiz',
      pass: 1,
      questions: [
        {
          id: 'q1',
          type: 'multiple_choice',
          prompt: 'Pergunta?',
          options: [{ id: 'a', text: 'Opção um' }, { id: 'b', text: 'Opção dois' }],
        },
      ],
      editorial: draftEditorial('historica'),
    }
    const attemptResult: QuizAttemptResult = {
      id: 1,
      submittedAt: '2026-11-17T00:00:00Z',
      correct: 1,
      total: 1,
      pass: 1,
      passed: true,
      lessonCompleted: true,
      xpAwarded: 10,
      saved: true,
      results: [{ questionId: 'q1', chosenOptionId: 'a', correctOptionId: 'a', isCorrect: true, explanation: 'Ok.' }],
    }
    let posted: unknown
    renderApp('/trilhas/t1/cursos/c1/modulos/m1/licoes/sem-quiz/quiz', empty, [lesson('sem-quiz', 'sem-quiz')], {
      quizzes: [quiz],
      attemptResult,
      handle: (url, init) => {
        if (url === '/api/v1/reports') {
          posted = JSON.parse(String(init?.body))
          return new Response(null, { status: 201 })
        }
      },
    })
    fireEvent.click(await screen.findByLabelText('Opção um'))
    fireEvent.click(screen.getByRole('button', { name: 'Enviar respostas' }))
    fireEvent.click(await screen.findByRole('button', { name: /Reportar um problema/ }))
    fireEvent.change(screen.getByLabelText('O que está errado?'), { target: { value: 'Erro.' } })
    fireEvent.click(screen.getByRole('button', { name: 'Enviar reporte' }))
    await waitFor(() => expect(posted).toMatchObject(sent('quiz', 'sem-quiz')))
  })
})
