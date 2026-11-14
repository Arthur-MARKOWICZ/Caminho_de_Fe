import { describe, expect, it } from 'vitest'

import {
  firstLessonLocation,
  needsReview,
  quizPath,
  quizStateLabel,
  reviewLessonSet,
} from '@/lib/catalog'
import { catalog, progressWith, quizProgress } from '@/test/renderApp'

describe('review helpers', () => {
  it('marks failed and passed-with-errors quizzes for review, not perfect ones', () => {
    const progress = progressWith([
      quizProgress('reprovada', 'failed', 0, 2),
      quizProgress('com-erros', 'passed_with_errors', 2, 3),
      quizProgress('perfeita', 'perfect', 3, 3),
    ])

    expect(reviewLessonSet(progress)).toEqual(
      new Set(['reprovada', 'com-erros']),
    )
    expect(needsReview(progress.quizzes[2])).toBe(false)
  })

  it('has no lesson to review without attempts', () => {
    expect(reviewLessonSet(progressWith([])).size).toBe(0)
  })

  it('labels each quiz state', () => {
    expect(quizStateLabel(quizProgress('a', 'failed', 0, 1))).toBe('Reprovado')
    expect(quizStateLabel(quizProgress('a', 'passed_with_errors', 2, 3))).toBe(
      'Aprovado com erros',
    )
    expect(quizStateLabel(quizProgress('a', 'perfect', 3, 3))).toBe(
      'Acertou tudo',
    )
  })

  it('finds the first catalog path of a lesson and builds its quiz path', () => {
    const location = firstLessonLocation(catalog, 'perfeita')
    expect(location).toEqual({
      trailId: 't1',
      courseId: 'c1',
      moduleId: 'm1',
      lessonId: 'perfeita',
      title: 'Lição perfeita',
    })
    expect(firstLessonLocation(catalog, 'fora-do-catalogo')).toBeUndefined()
    expect(quizPath('t1', 'c1', 'm1', 'perfeita')).toBe(
      '/trilhas/t1/cursos/c1/modulos/m1/licoes/perfeita/quiz',
    )
  })
})
