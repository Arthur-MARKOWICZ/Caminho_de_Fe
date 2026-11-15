import { describe, expect, it } from 'vitest'

import { markdownText, matches, normalize } from '@/lib/search'

describe('search', () => {
  it('ignores accents', () => {
    expect(matches('espirito', 'Pomba do Espírito')).toBe(true)
    expect(normalize('Ação Diácono')).toBe('acao diacono')
  })

  it('ignores letter case', () => {
    expect(matches('CRUZ', 'cruz latina')).toBe(true)
    expect(matches('eucaristia', 'EUCARISTIA')).toBe(true)
  })

  it('accepts everything for an empty or blank query', () => {
    expect(matches('', 'qualquer')).toBe(true)
    expect(matches('   ', 'qualquer')).toBe(true)
  })

  it('looks across several fields', () => {
    expect(matches('paz', 'Pomba', 'Ave da paz.')).toBe(true)
    expect(matches('pomba paz', 'Pomba', 'Ave da paz.')).toBe(true)
    expect(matches('alva', 'Pomba', 'Ave da paz.')).toBe(false)
  })

  it('searches Markdown as text, not link targets or marks', () => {
    const md = 'Ver o [Catecismo](https://www.vatican.va/cic) e **Eucaristia**. ![Cálice](calice.png)'
    expect(markdownText(md)).toBe('Ver o Catecismo e Eucaristia. Cálice')
    expect(matches('vatican', markdownText(md))).toBe(false)
    expect(matches('catecismo', markdownText(md))).toBe(true)
    expect(matches('calice', markdownText(md))).toBe(true)
  })
})
