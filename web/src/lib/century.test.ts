import { describe, expect, it } from 'vitest'

import {
  centuryAnchor,
  centuryLabel,
  centuryNumeral,
  centuryOf,
  groupByCentury,
  toRoman,
} from '@/lib/century'

describe('century', () => {
  it('places the boundary years in the right century', () => {
    expect(centuryOf(100)).toEqual({ number: 1, beforeChrist: false })
    expect(centuryOf(101)).toEqual({ number: 2, beforeChrist: false })
    expect(centuryOf(1)).toEqual({ number: 1, beforeChrist: false })
    expect(centuryOf(-1)).toEqual({ number: 1, beforeChrist: true })
    expect(centuryOf(-100)).toEqual({ number: 1, beforeChrist: true })
    expect(centuryOf(-101)).toEqual({ number: 2, beforeChrist: true })
  })

  it('labels centuries with roman numerals', () => {
    expect(centuryLabel(centuryOf(313))).toBe('Século IV')
    expect(centuryLabel(centuryOf(850))).toBe('Século IX')
    expect(centuryLabel(centuryOf(1378))).toBe('Século XIV')
    expect(centuryLabel(centuryOf(2026))).toBe('Século XXI')
    expect(centuryLabel(centuryOf(-4))).toBe('Século I a.C.')
  })

  it('converts numbers to roman numerals', () => {
    expect(toRoman(4)).toBe('IV')
    expect(toRoman(9)).toBe('IX')
    expect(toRoman(14)).toBe('XIV')
    expect(toRoman(21)).toBe('XXI')
  })

  it('names each century for the index strip and its anchor', () => {
    expect(centuryNumeral(centuryOf(1215))).toBe('XIII')
    expect(centuryNumeral(centuryOf(-4))).toBe('I a.C.')
    expect(centuryAnchor(centuryOf(313))).toBe('seculo-iv')
    expect(centuryAnchor(centuryOf(-4))).toBe('seculo-i-ac')
  })

  it('groups consecutive events by century without reordering', () => {
    const groups = groupByCentury([{ year: -4 }, { year: 313 }, { year: 325 }, { year: 1054 }])
    expect(groups.map((g) => [g.key, g.events.length])).toEqual([
      ['-1', 1],
      ['4', 2],
      ['11', 1],
    ])
  })
})
