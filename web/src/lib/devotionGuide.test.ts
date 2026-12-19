import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'

import { describe, expect, it } from 'vitest'

import { parseDoc, list, record, str } from '@/admin/content/documents'
import type { Devotion, DevotionStep } from '@/lib/api'

import { flattenDevotion, groupOfWeekday } from '@/lib/devotionGuide'
import { example } from '@/test/devotionExample'

describe('flattenDevotion', () => {
  const positions = flattenDevotion(example, example.groups[0])

  it('expands repetitions and repeats the decade per mystery', () => {
    expect(positions.map((p) => p.label)).toEqual([
      'Abertura, Pai-Nosso',
      'Abertura, Ave-Maria 1 de 3',
      'Abertura, Ave-Maria 2 de 3',
      'Abertura, Ave-Maria 3 de 3',
      'Dezena 1 de 2, Instrução',
      'Dezena 1 de 2, Ave-Maria 1 de 2',
      'Dezena 1 de 2, Ave-Maria 2 de 2',
      'Dezena 1 de 2, Glória',
      'Dezena 2 de 2, Instrução',
      'Dezena 2 de 2, Ave-Maria 1 de 2',
      'Dezena 2 de 2, Ave-Maria 2 de 2',
      'Dezena 2 de 2, Glória',
      'Encerramento, Salve Rainha',
    ])
  })

  it('carries the mystery only in the decade positions', () => {
    expect(positions.map((p) => p.mystery?.title)).toEqual([
      undefined, undefined, undefined, undefined,
      'M1', 'M1', 'M1', 'M1', 'M2', 'M2', 'M2', 'M2',
      undefined,
    ])
  })

  it('has no decade without a group', () => {
    expect(flattenDevotion(example).map((p) => p.section)).toEqual([
      'opening', 'opening', 'opening', 'opening', 'closing',
    ])
  })

  it('counts opening + decades + closing for five mysteries', () => {
    const five = { ...example.groups[0], mysteries: Array.from({ length: 5 }, (_, i) => ({ title: `M${i}`, reference: 'r' })) }
    expect(flattenDevotion(example, five)).toHaveLength(4 + 5 * 4 + 1)
  })
})

describe('groupOfWeekday', () => {
  it('finds the group of each weekday and none for the rest', () => {
    const found = [0, 1, 2, 3, 4, 5, 6].map((d) => groupOfWeekday(example.groups, d)?.id)
    expect(found).toEqual([undefined, 'g1', undefined, undefined, 'g2', undefined, 'g1'])
  })
})

describe('the real Rosary', () => {
  // content/devotions/terco.md read through the admin parser, with a stub text for each prayer.
  // vitest runs from web/
  const data = (() => {
    const doc = parseDoc('devotion', readFileSync(resolve(process.cwd(), '../content/devotions/terco.md'), 'utf8'))
    if (doc.kind !== 'front') throw new Error('terco.md is not a front matter document')
    return doc.data
  })()
  const steps = (key: string): DevotionStep[] =>
    list(data[key]).map((raw) => {
      const step = record(raw)
      return step.oracao
        ? { prayer: { id: str(step.oracao), title: str(step.oracao), bodyMarkdown: '' }, times: Number(step.vezes ?? 1) }
        : { instruction: str(step.instrucao), times: 1 }
    })
  const rosary: Devotion = {
    ...example,
    opening: steps('abertura'),
    decade: steps('dezena'),
    closing: steps('encerramento'),
    groups: list(data.grupos).map((raw) => {
      const g = record(raw)
      return {
        id: str(g.id),
        name: str(g.nome),
        weekdays: list(g.dias).map(Number),
        mysteries: list(g.misterios).map((m) => ({ title: str(record(m).titulo), reference: str(record(m).referencia) })),
      }
    }),
  }

  it('has 74 positions in every group: opening 7 + 5 decades x 13 + closing 2', () => {
    expect(rosary.groups.map((g) => g.id)).toEqual(['gozosos', 'luminosos', 'dolorosos', 'gloriosos'])
    for (const group of rosary.groups) {
      expect(flattenDevotion(rosary, group), group.id).toHaveLength(7 + 5 * 13 + 2)
    }
    expect([0, 1, 2, 3, 4, 5, 6].map((d) => groupOfWeekday(rosary.groups, d)?.id)).toEqual([
      'gloriosos', 'gozosos', 'dolorosos', 'gloriosos', 'luminosos', 'dolorosos', 'gozosos',
    ])
  })
})
