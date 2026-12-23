/// <reference types="node" />
import { readdirSync, readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { describe, expect, it } from 'vitest'

import { parseDoc, serializeDoc, templateFor, typeFromPath, type ItemType } from './documents'
import { parseYaml, stringifyYaml, YamlError } from './miniYaml'

describe('miniYaml', () => {
  it('reads maps, lists, quoted text, numbers and booleans', () => {
    const { data } = parseYaml(
      ['a: 1', 'b: "x: y"', "c: 'it''s'", 'd: true', 'e: []', 'f:', '  - tipo: biblia', '    citacao: Mt 28,19', '  - outro', 'g: 2026-11-19 # data'].join('\n'),
    )
    expect(data).toEqual({
      a: 1,
      b: 'x: y',
      c: "it's",
      d: true,
      e: [],
      f: [{ tipo: 'biblia', citacao: 'Mt 28,19' }, 'outro'],
      g: '2026-11-19',
    })
  })

  it('quotes strings that would read back as something else', () => {
    const data = { a: '30', b: 'true', c: 'x: y', d: '', e: '- item', f: 'texto simples', g: 'Mt 28,19' }
    const text = stringifyYaml(data)
    expect(text).toContain('a: "30"')
    expect(text).toContain('f: texto simples')
    expect(parseYaml(text).data).toEqual(data)
  })

  it('refuses block scalars so the form falls back to the file tab', () => {
    expect(() => parseYaml('texto: |\n  linhas')).toThrow(YamlError)
  })
})

describe('documents', () => {
  it('deduces the item type from the path', () => {
    expect(typeFromPath('lessons/a-biblia.md')).toBe('lesson')
    expect(typeFromPath('library/simbolos/alfa-e-omega.md')).toBe('library')
    expect(typeFromPath('prayers/ave-maria.md')).toBe('prayer')
    expect(typeFromPath('prayers/sub/ave-maria.md')).toBeNull()
    expect(typeFromPath('saints/santa-clara.md')).toBe('saint')
    expect(typeFromPath('saints/sub/a.md')).toBeNull()
    expect(typeFromPath('devotions/terco.md')).toBe('devotion')
    expect(typeFromPath('virtues/prudencia.md')).toBe('virtue')
    expect(typeFromPath('sins/inveja.md')).toBe('sin')
    expect(typeFromPath('sins/sub/a.md')).toBeNull()
    expect(typeFromPath('library/categorias.yaml')).toBe('library_categories')
    expect(typeFromPath('catalog.yaml')).toBe('catalog')
    expect(typeFromPath('lessons/x.txt')).toBeNull()
  })

  it('reads and writes back every file of the real package without losing data', () => {
    // The real package lives outside web/, so it is read with node:fs.
    const root = `${resolve(process.cwd(), '../content')}/` // vitest runs from web/
    const files = readdirSync(root, { recursive: true, encoding: 'utf8' }).filter((f) => /\.(md|yaml)$/.test(f))
    expect(files.length).toBeGreaterThan(50)
    for (const file of files) {
      const type = typeFromPath(file) as ItemType
      expect(type, file).not.toBeNull()
      const text = readFileSync(root + file, 'utf8')
      const doc = parseDoc(type, text)
      const written = serializeDoc(doc)
      expect(parseDoc(type, written), file).toEqual(doc)
    }
  })

  it('builds a template that the forms can read', () => {
    for (const [type, path] of [
      ['lesson', 'lessons/nova.md'],
      ['quiz', 'quizzes/nova.yaml'],
      ['glossary', 'glossary/nova.md'],
      ['timeline', 'timeline/nova.md'],
      ['library', 'library/simbolos/nova.md'],
      ['prayer', 'prayers/nova.md'],
      ['saint', 'saints/nova.md'],
      ['sin', 'sins/nova.md'],
      ['devotion', 'devotions/nova.md'],
    ] as const) {
      const text = templateFor(type, path, '2026-11-29')
      expect(parseDoc(type, text), path).toBeTruthy()
    }
  })
})
