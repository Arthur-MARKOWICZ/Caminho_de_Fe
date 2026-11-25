import { describe, expect, it } from 'vitest'

import type { Catalog, CatalogLesson } from '@/lib/api'
import {
  breadcrumbsFor,
  continueTarget,
  courseLinkPath,
  firstLessonLocation,
  nextLesson,
  needsReview,
  quizPath,
  quizStateLabel,
  reviewLessonSet,
  trailHasSingleCourse,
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

const item = (id: string, title: string): CatalogLesson => ({
  id,
  title,
  readingMinutes: 5,
  hasQuiz: false,
})

// Two trails: t1 has one course named like the trail, with an empty module
// between two filled ones; t2 has two courses.
const multi: Catalog = {
  trails: [
    {
      id: 't1',
      title: 'História da Igreja',
      courses: [
        {
          id: 'c1',
          title: 'História da Igreja',
          modules: [
            {
              id: 'm1',
              title: 'Origens',
              lessons: [
                item('a', 'Lição A'),
                item('b', 'Lição B'),
              ],
            },
            { id: 'vazio', title: 'Vazio', lessons: [] },
            {
              id: 'm3',
              title: 'Idade Média',
              lessons: [
                item('c', 'Lição C'),
                item('d', 'Lição D'),
              ],
            },
          ],
        },
      ],
    },
    {
      id: 't2',
      title: 'Sacramentos',
      courses: [
        {
          id: 'c2',
          title: 'Iniciação',
          modules: [{ id: 'm4', title: 'Batismo', lessons: [item('e', 'Lição E')] }],
        },
        {
          id: 'c3',
          title: 'Cura',
          modules: [{ id: 'm5', title: 'Penitência', lessons: [item('f', 'Lição F')] }],
        },
      ],
    },
  ],
}

const at = (lessonId: string) => {
  const found = firstLessonLocation(multi, lessonId)!
  return {
    trailId: found.trailId,
    courseId: found.courseId,
    moduleId: found.moduleId,
    lessonId: found.lessonId,
  }
}

describe('nextLesson', () => {
  it('starts at the first lesson of an untouched module', () => {
    expect(nextLesson(multi, progressWith([]), { trailId: 't1', moduleId: 'm1' })?.lessonId).toBe('a')
  })

  it('picks the first incomplete lesson of a partly done module, in catalog order', () => {
    expect(nextLesson(multi, progressWith([], ['a']), at('a'))?.lessonId).toBe('b')
    // An earlier lesson left behind comes first.
    expect(nextLesson(multi, progressWith([], ['b']), at('b'))?.lessonId).toBe('a')
  })

  it('moves to the following module, skipping empty ones, when the module is done', () => {
    expect(nextLesson(multi, progressWith([], ['a', 'b']), at('b'))).toEqual({
      ...at('c'),
      title: 'Lição C',
    })
    expect(nextLesson(multi, progressWith([], []), { trailId: 't1', moduleId: 'vazio' })?.lessonId).toBe('c')
  })

  it('wraps around to earlier modules of the same trail', () => {
    expect(nextLesson(multi, progressWith([], ['c', 'd']), at('c'))?.lessonId).toBe('a')
  })

  it('crosses into the next course of the same trail but not into another trail', () => {
    expect(nextLesson(multi, progressWith([], ['e']), at('e'))?.lessonId).toBe('f')
    expect(nextLesson(multi, progressWith([], ['e', 'f']), at('e'))).toBeUndefined()
  })

  it('returns nothing for a complete trail', () => {
    const done = progressWith([], ['a', 'b', 'c', 'd'])
    expect(nextLesson(multi, done, { trailId: 't1' })).toBeUndefined()
  })

  it('scans the whole trail from a trail or course scope', () => {
    expect(nextLesson(multi, progressWith([], ['a']), { trailId: 't1' })?.lessonId).toBe('b')
    expect(nextLesson(multi, progressWith([]), { trailId: 't2', courseId: 'c3' })?.lessonId).toBe('f')
  })

  it('returns nothing for a scope the catalog does not list', () => {
    expect(nextLesson(multi, progressWith([]), { trailId: 'x' })).toBeUndefined()
    expect(nextLesson(multi, progressWith([]), { trailId: 't1', moduleId: 'x' })).toBeUndefined()
  })
})

describe('continueTarget', () => {
  const withLast = (lessonId: string | null, completed: string[]) => ({
    ...progressWith([], completed),
    lastActivity: lessonId ? at(lessonId) : null,
  })

  it('has nothing to suggest without a last activity', () => {
    expect(continueTarget(multi, withLast(null, []))).toBeUndefined()
  })

  it('continues the last lesson while it is not complete', () => {
    expect(continueTarget(multi, withLast('b', ['a']))).toEqual({
      kind: 'continue',
      lesson: { ...at('b'), title: 'Lição B' },
    })
  })

  it('suggests the next lesson once the last one is complete', () => {
    expect(continueTarget(multi, withLast('b', ['a', 'b']))).toEqual({
      kind: 'next',
      lesson: { ...at('c'), title: 'Lição C' },
    })
  })

  it('comes back to an earlier lesson of the same trail', () => {
    expect(continueTarget(multi, withLast('c', ['c', 'd']))).toEqual({
      kind: 'next',
      lesson: { ...at('a'), title: 'Lição A' },
    })
  })

  it('suggests the next trail when the trail is finished', () => {
    expect(continueTarget(multi, withLast('d', ['a', 'b', 'c', 'd']))).toEqual({
      kind: 'next',
      lesson: { ...at('e'), title: 'Lição E' },
    })
  })

  it('has nothing to suggest when everything is complete', () => {
    expect(continueTarget(multi, withLast('f', ['a', 'b', 'c', 'd', 'e', 'f']))).toBeUndefined()
  })

  it('falls back to the first open lesson when the last activity is gone', () => {
    const progress = {
      ...progressWith([]),
      lastActivity: { trailId: 't1', courseId: 'c1', moduleId: 'm1', lessonId: 'sumiu' },
    }
    expect(continueTarget(multi, progress)).toEqual({
      kind: 'next',
      lesson: { ...at('a'), title: 'Lição A' },
    })
  })

  it('prefers a trail not started, then the following trails before the earlier ones', () => {
    const single = (id: string, lessons: string[]) => ({
      id,
      title: `Trilha ${id}`,
      courses: [
        {
          id: `c-${id}`,
          title: `Curso ${id}`,
          modules: [
            {
              id: `m-${id}`,
              title: `Módulo ${id}`,
              lessons: lessons.map((lesson) => item(lesson, `Lição ${lesson}`)),
            },
          ],
        },
      ],
    })
    const three: Catalog = {
      trails: [single('t1', ['p', 'q']), single('t2', ['r']), single('t3', ['s', 't'])],
    }
    const lastAt = (lessonId: string) => firstLessonLocation(three, lessonId)!
    const progress = (completed: string[]) => {
      const { title: _title, ...last } = lastAt('r')
      return { ...progressWith([], completed), lastActivity: last }
    }

    // t1 started, t2 (last activity) complete, t3 not started: t3 wins.
    expect(continueTarget(three, progress(['p', 'r']))).toEqual({
      kind: 'next',
      lesson: lastAt('s'),
    })
    // t3 also started and open: the following trail (t3) comes before t1.
    expect(continueTarget(three, progress(['p', 'r', 's']))).toEqual({
      kind: 'next',
      lesson: lastAt('t'),
    })
  })
})

describe('single course trails', () => {
  it('detects a single course and links its course to the trail page', () => {
    const [t1, t2] = multi.trails
    expect(trailHasSingleCourse(t1)).toBe(true)
    expect(trailHasSingleCourse(t2)).toBe(false)
    expect(courseLinkPath(t1, 'c1')).toBe('/trilhas/t1')
    expect(courseLinkPath(t2, 'c3')).toBe('/trilhas/t2/cursos/c3')
  })
})

describe('breadcrumbsFor', () => {
  const labels = (crumbs: { label: string }[]) => crumbs.map((crumb) => crumb.label)

  it('omits a course named like its trail', () => {
    const crumbs = breadcrumbsFor(multi, { ...at('d'), quiz: false })
    expect(labels(crumbs)).toEqual(['Início', 'História da Igreja', 'Idade Média', 'Lição 02'])
    expect(crumbs.map((crumb) => crumb.href)).toEqual([
      '/',
      '/trilhas/t1',
      '/trilhas/t1/cursos/c1/modulos/m3',
      '/trilhas/t1/cursos/c1/modulos/m3/licoes/d',
    ])
  })

  it('keeps the course when the trail has several courses', () => {
    expect(labels(breadcrumbsFor(multi, at('f')))).toEqual([
      'Início',
      'Sacramentos',
      'Cura',
      'Penitência',
      'Lição 01',
    ])
  })

  it('keeps a same-named course when it is the current page', () => {
    expect(labels(breadcrumbsFor(multi, { trailId: 't1', courseId: 'c1' }))).toEqual([
      'Início',
      'História da Igreja',
      'História da Igreja',
    ])
  })

  it('links a single course with another name to the trail page', () => {
    const renamed: Catalog = {
      trails: [{ ...multi.trails[0], courses: [{ ...multi.trails[0].courses[0], title: 'Outro nome' }] }],
    }
    const crumbs = breadcrumbsFor(renamed, at('a'))
    expect(crumbs[2]).toEqual({ label: 'Outro nome', href: '/trilhas/t1' })
  })

  it('adds the quiz after the lesson', () => {
    const crumbs = breadcrumbsFor(multi, { ...at('a'), quiz: true })
    expect(crumbs.at(-1)).toEqual({
      label: 'Quiz',
      href: '/trilhas/t1/cursos/c1/modulos/m1/licoes/a/quiz',
    })
  })

  it('stops at the last level the catalog lists', () => {
    expect(labels(breadcrumbsFor(multi, { trailId: 'x' }))).toEqual(['Início'])
    expect(labels(breadcrumbsFor(multi, { trailId: 't1' }))).toEqual(['Início', 'História da Igreja'])
    expect(
      labels(breadcrumbsFor(multi, { trailId: 't1', courseId: 'c1', moduleId: 'm1', lessonId: 'x' })),
    ).toEqual(['Início', 'História da Igreja', 'Origens'])
  })
})
