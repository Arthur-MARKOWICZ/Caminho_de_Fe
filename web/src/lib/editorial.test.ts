import { describe, expect, it } from 'vitest'

import type { Reference } from '@/lib/api'
import { formatEditorialDate, groupReferences } from '@/lib/editorial'

describe('editorial', () => {
  it('groups references in source hierarchy order, keeping package order', () => {
    const refs: Reference[] = [
      { kind: 'outra', citation: 'O1' },
      { kind: 'biblia', citation: 'Mt 28,19' },
      { kind: 'catecismo', citation: '§1213' },
      { kind: 'biblia', citation: 'Jo 3,5' },
      { kind: 'magisterio', citation: 'M1' },
      { kind: 'concilio', citation: 'LG 11' },
    ]
    const groups = groupReferences(refs)
    expect(groups.map((g) => g.kind)).toEqual([
      'catecismo',
      'biblia',
      'concilio',
      'magisterio',
      'outra',
    ])
    expect(groups[1].references.map((r) => r.citation)).toEqual(['Mt 28,19', 'Jo 3,5'])
    expect(groups[0].label).toBe('Catecismo')
  })

  it('leaves out empty groups', () => {
    expect(groupReferences([{ kind: 'biblia', citation: 'Mt 1,1' }]).map((g) => g.kind)).toEqual([
      'biblia',
    ])
    expect(groupReferences([])).toEqual([])
  })

  it('formats dates as DD/MM/AAAA', () => {
    expect(formatEditorialDate('2026-05-01')).toBe('01/05/2026')
  })
})
