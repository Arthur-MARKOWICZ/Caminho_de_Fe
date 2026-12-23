// documents — o item do CMS continua sendo o documento do pacote: este módulo
// lê e monta o mesmo texto (frontmatter + Markdown, ou YAML) que os
// formulários editam.
import type { Editorial, Reference } from '@/lib/api'

import { parseYaml, stringifyYaml, YamlError, type YamlValue } from './miniYaml'

export type ItemType = 'catalog' | 'lesson' | 'quiz' | 'glossary' | 'timeline' | 'library' | 'library_categories' | 'prayer' | 'saint' | 'devotion' | 'virtue' | 'sin'

export const typeLabels: Record<ItemType, string> = {
  lesson: 'Lição',
  quiz: 'Quiz',
  glossary: 'Glossário',
  library: 'Biblioteca',
  timeline: 'Linha do tempo',
  catalog: 'Catálogo',
  library_categories: 'Categorias da biblioteca',
  prayer: 'Oração',
  saint: 'Santo',
  devotion: 'Devoção',
  virtue: 'Virtude',
  sin: 'Pecado capital',
}

export type Data = { [key: string]: YamlValue }

// FrontDoc: Markdown com frontmatter (lição, glossário, biblioteca, linha do tempo, oração).
export type FrontDoc = { kind: 'front'; data: Data; lead: string; body: string }
// YamlDoc: arquivo YAML (quiz, catálogo, categorias da biblioteca).
export type YamlDoc = { kind: 'yaml'; data: YamlValue; header: string }
export type Doc = FrontDoc | YamlDoc

const frontTypes: ItemType[] = ['lesson', 'glossary', 'library', 'timeline', 'prayer', 'saint', 'devotion', 'virtue', 'sin']

export const isFrontType = (type: ItemType) => frontTypes.includes(type)

// typeFromPath deduces the item type from the document path, like the API.
export function typeFromPath(path: string): ItemType | null {
  if (path === 'catalog.yaml') return 'catalog'
  if (path === 'library/categorias.yaml') return 'library_categories'
  if (/^lessons\/[^/]+\.md$/.test(path)) return 'lesson'
  if (/^quizzes\/[^/]+\.yaml$/.test(path)) return 'quiz'
  if (/^glossary\/[^/]+\.md$/.test(path)) return 'glossary'
  if (/^timeline\/[^/]+\.md$/.test(path)) return 'timeline'
  if (/^library\/[^/]+\/[^/]+\.md$/.test(path)) return 'library'
  if (/^prayers\/[^/]+\.md$/.test(path)) return 'prayer'
  if (/^saints\/[^/]+\.md$/.test(path)) return 'saint'
  if (/^devotions\/[^/]+\.md$/.test(path)) return 'devotion'
  if (/^virtues\/[^/]+\.md$/.test(path)) return 'virtue'
  if (/^sins\/[^/]+\.md$/.test(path)) return 'sin'
  return null
}

export function idFromPath(path: string): string {
  return (path.split('/').pop() ?? '').replace(/\.(md|yaml)$/, '')
}

const idPattern = /^[a-z0-9]+(-[a-z0-9]+)*$/

export const isValidId = (id: string) => idPattern.test(id)

// pathFor builds the path of a new document; category is only for library entries.
export function pathFor(type: ItemType, id: string, category = ''): string {
  switch (type) {
    case 'lesson':
      return `lessons/${id}.md`
    case 'quiz':
      return `quizzes/${id}.yaml`
    case 'glossary':
      return `glossary/${id}.md`
    case 'timeline':
      return `timeline/${id}.md`
    case 'library':
      return `library/${category}/${id}.md`
    case 'prayer':
      return `prayers/${id}.md`
    case 'saint':
      return `saints/${id}.md`
    case 'devotion':
      return `devotions/${id}.md`
    case 'virtue':
      return `virtues/${id}.md`
    case 'sin':
      return `sins/${id}.md`
    case 'catalog':
      return 'catalog.yaml'
    case 'library_categories':
      return 'library/categorias.yaml'
  }
}

const FRONT_FENCE = /^---\n([\s\S]*?)\n---[ \t]*(?=\n|$)/

export function parseDoc(type: ItemType, text: string): Doc {
  const source = text.replace(/\r\n/g, '\n')
  if (isFrontType(type)) {
    const match = FRONT_FENCE.exec(source)
    if (!match) {
      throw new YamlError('o arquivo precisa começar com o frontmatter entre linhas "---"')
    }
    const { data } = parseYaml(match[1])
    if (typeof data !== 'object' || data === null || Array.isArray(data)) {
      throw new YamlError('o frontmatter precisa ser um mapa de chaves')
    }
    const rest = source.slice(match[0].length)
    const lead = /^\n*/.exec(rest)?.[0] ?? ''
    return { kind: 'front', data, lead, body: rest.slice(lead.length) }
  }
  const { header, data } = parseYaml(source)
  return { kind: 'yaml', data, header }
}

export function serializeDoc(doc: Doc): string {
  if (doc.kind === 'front') {
    const lead = doc.lead || (doc.body ? '\n\n' : '')
    return `---\n${stringifyYaml(doc.data)}---${lead}${doc.body}`
  }
  return `${doc.header}${stringifyYaml(doc.data)}`
}

// tryParse never throws: the forms show the message and point to the file tab.
export function tryParse(type: ItemType, text: string): { doc: Doc } | { error: string } {
  try {
    return { doc: parseDoc(type, text) }
  } catch (error) {
    return { error: error instanceof Error ? error.message : 'não foi possível ler o arquivo' }
  }
}

export const str = (value: YamlValue | undefined): string => (typeof value === 'string' ? value : value == null ? '' : String(value))

export const list = (value: YamlValue | undefined): YamlValue[] => (Array.isArray(value) ? value : [])

// getPath/setPath read and write a value at a dotted key ("oracao.nome") in the
// front matter; setPath drops the nested map when it becomes empty.
export function getPath(data: Data, key: string): YamlValue | undefined {
  const [head, tail] = key.split('.')
  return tail === undefined ? data[head] : record(data[head])[tail]
}

export function setPath(data: Data, key: string, value: YamlValue | undefined): Data {
  const next = { ...data }
  const [head, tail] = key.split('.')
  if (tail === undefined) {
    if (value === undefined) delete next[head]
    else next[head] = value
    return next
  }
  const inner = { ...record(data[head]) }
  if (value === undefined) delete inner[tail]
  else inner[tail] = value
  if (Object.keys(inner).length === 0) delete next[head]
  else next[head] = inner
  return next
}

export const record = (value: YamlValue | undefined): Data =>
  typeof value === 'object' && value !== null && !Array.isArray(value) ? value : {}

// templateFor is the starting text of a new document at `path`.
export function templateFor(type: ItemType, path: string, today: string): string {
  const id = idFromPath(path)
  const editorial: Data = {
    natureza: 'doutrinaria',
    classificacaoTematica: '',
    referencias: [],
    dataPublicacao: today,
    dataUltimaRevisao: today,
  }
  const front = (data: Data, body: string) => serializeDoc({ kind: 'front', data, lead: '\n\n', body })
  switch (type) {
    case 'lesson':
      return front({ id, title: '', ...editorial }, `# \n\n`)
    case 'glossary':
      return front({ id, termo: '', ...editorial }, '')
    case 'timeline':
      return front({ id, title: '', ano: 0, aproximado: false, resumo: '', ...editorial }, '')
    case 'library':
      return front({ id, title: '', categoria: path.split('/')[1] ?? '', resumo: '', ...editorial }, '')
    case 'prayer':
      return front({ id, title: '', resumo: '', ...editorial }, '')
    case 'saint':
      return front({ id, title: '', resumo: '', conhecidoPor: '', ...editorial, natureza: 'historica' }, '')
    case 'devotion':
      return front({ id, title: '', resumo: '', abertura: [{ oracao: '' }], ...editorial, natureza: 'interpretativa' }, '')
    case 'virtue':
      return front({ id, title: '', resumo: '', grupo: 'cardeal', ordem: 1, ...editorial }, '')
    case 'sin':
      return front({ id, title: '', ordem: 0, resumo: '', tentacao: '', ...editorial }, '')
    case 'quiz':
      return serializeDoc({
        kind: 'yaml',
        header: '',
        data: {
          id,
          ...editorial,
          pass: 1,
          questions: [
            {
              id: 'pergunta-1',
              type: 'multiple_choice',
              prompt: '',
              options: [
                { id: 'a', text: '' },
                { id: 'b', text: '' },
              ],
              answer: 'a',
              explanation: '',
            },
          ],
        },
      })
    case 'catalog':
      return serializeDoc({ kind: 'yaml', header: '', data: { trails: [] } })
    case 'library_categories':
      return serializeDoc({ kind: 'yaml', header: '', data: [] })
  }
}

// readingMinutes mirrors the API (words ÷ 200, rounded up, at least 1) so the
// preview shows the same tag as the public lesson page.
export function readingMinutes(bodyMarkdown: string): number {
  const text = bodyMarkdown.replace(/!?\[([^\]]*)\]\([^)]*\)/g, '$1').replace(/<[^>\s]+>/g, ' ')
  let words = 0
  for (const line of text.split('\n')) {
    const cleaned = line.replace(/^\s*((#{1,6}|[-*+]|\d+[.)]|>)\s+)+/, '')
    for (const token of cleaned.split(/\s+/)) {
      if (/[\p{L}\p{N}]/u.test(token)) words++
    }
  }
  return Math.max(Math.ceil(words / 200), 1)
}

// previewEditorial builds the public Editorial from the frontmatter, for the preview.
export function previewEditorial(data: Data): Editorial {
  const references: Reference[] = list(data.referencias)
    .map((ref) => {
      const item = record(ref)
      return {
        kind: (str(item.tipo) || 'outra') as Reference['kind'],
        citation: str(item.citacao),
        url: str(item.url) || undefined,
      }
    })
    .filter((ref) => ref.citation !== '')
  return {
    nature: (str(data.natureza) || 'doutrinaria') as Editorial['nature'],
    references,
    editor: str(data.responsavelEditorial) || undefined,
    theme: str(data.classificacaoTematica) || undefined,
    publishedOn: str(data.dataPublicacao) || undefined,
    lastReviewedOn: str(data.dataUltimaRevisao) || undefined,
    status: 'draft',
  }
}


export function editPath(path: string): string {
  return `/admin/conteudo/editar?${new URLSearchParams({ path }).toString()}`
}

// oldestFirst orders the review queue by when the draft was sent.
export function oldestFirst<T extends { updatedAt: string }>(items: T[]): T[] {
  return [...items].sort((x, y) => Date.parse(x.updatedAt) - Date.parse(y.updatedAt))
}
