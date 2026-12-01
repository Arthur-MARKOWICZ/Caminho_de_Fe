// miniYaml — leitor e escritor do subconjunto de YAML usado pelo pacote de
// conteúdo (mapas, listas, textos simples ou entre aspas, números e booleanos).
//
// Existe para os formulários do CMS lerem e gravarem o mesmo texto do arquivo
// sem uma dependência a mais no chunk admin. O que não é suportado (texto em
// bloco `|`/`>`, listas e mapas em linha não vazios, âncoras, texto simples em
// várias linhas) lança YamlError; nesse caso o formulário manda o admin para a
// aba "Arquivo", que edita o texto inteiro sem passar por aqui.
// Comentários no início do arquivo são preservados (`header`); os do meio não.

export type YamlValue = string | number | boolean | null | YamlValue[] | { [key: string]: YamlValue }

export class YamlError extends Error {
  constructor(message: string, line?: number) {
    super(line ? `linha ${line}: ${message}` : message)
    this.name = 'YamlError'
  }
}

type Token = { indent: number; text: string; no: number }

function tokenize(source: string): { header: string; tokens: Token[] } {
  const headerLines: string[] = []
  const tokens: Token[] = []
  let started = false
  source.split('\n').forEach((raw, index) => {
    const line = raw.replace(/\r$/, '')
    const trimmed = line.trimStart()
    const isBlank = trimmed === '' || trimmed.startsWith('#')
    if (isBlank) {
      if (!started) {
        headerLines.push(line)
      }
      return
    }
    started = true
    const indentText = line.slice(0, line.length - trimmed.length)
    if (indentText.includes('\t')) {
      throw new YamlError('use espaços, não tabulação, na indentação', index + 1)
    }
    tokens.push({ indent: indentText.length, text: trimmed.trimEnd(), no: index + 1 })
  })
  return { header: headerLines.length ? `${headerLines.join('\n')}\n` : '', tokens }
}

// stripComment removes a trailing ` # comment` from a plain value.
function stripComment(value: string): string {
  const at = value.search(/\s#/)
  return (at >= 0 ? value.slice(0, at) : value).trimEnd()
}

function plainScalar(text: string): YamlValue {
  if (text === 'true') return true
  if (text === 'false') return false
  if (text === 'null' || text === '~') return null
  if (/^-?(0|[1-9]\d{0,14})$/.test(text)) return Number(text)
  return text
}

function parseScalar(value: string, no: number): YamlValue {
  if (value === '') return null
  const first = value[0]
  if (first === '"') {
    let end = 1
    while (end < value.length && value[end] !== '"') {
      end += value[end] === '\\' ? 2 : 1
    }
    if (end >= value.length) throw new YamlError('texto entre aspas sem fechamento', no)
    const rest = value.slice(end + 1).trim()
    if (rest !== '' && !rest.startsWith('#')) throw new YamlError('texto depois das aspas', no)
    try {
      return JSON.parse(value.slice(0, end + 1)) as string
    } catch {
      throw new YamlError('sequência de escape não suportada', no)
    }
  }
  if (first === "'") {
    let out = ''
    let i = 1
    for (; i < value.length; i++) {
      if (value[i] === "'") {
        if (value[i + 1] === "'") {
          out += "'"
          i++
          continue
        }
        break
      }
      out += value[i]
    }
    if (i >= value.length) throw new YamlError('texto entre aspas sem fechamento', no)
    const rest = value.slice(i + 1).trim()
    if (rest !== '' && !rest.startsWith('#')) throw new YamlError('texto depois das aspas', no)
    return out
  }
  if (first === '|' || first === '>') {
    throw new YamlError('texto em bloco (| ou >) não é suportado pelo formulário', no)
  }
  if ('[{&*!%@`'.includes(first)) {
    const plain = stripComment(value)
    if (plain === '[]') return []
    if (plain === '{}') return {}
    throw new YamlError('este formato de YAML não é suportado pelo formulário', no)
  }
  return plainScalar(stripComment(value))
}

// splitKey splits `chave: valor` (or `chave:`); null when it is not an entry.
function splitKey(text: string): { key: string; rest: string } | null {
  if (text.startsWith('"') || text.startsWith("'") || text.startsWith('[') || text.startsWith('{')) {
    return null
  }
  const at = text.search(/:(\s|$)/)
  if (at <= 0) return null
  return { key: text.slice(0, at).trim(), rest: text.slice(at + 1).trim() }
}

const isSeqItem = (token: Token) => token.text === '-' || token.text.startsWith('- ')

class Reader {
  private pos = 0
  private readonly tokens: Token[]

  constructor(tokens: Token[]) {
    this.tokens = tokens
  }

  done(): boolean {
    return this.pos >= this.tokens.length
  }

  parse(): YamlValue {
    if (this.done()) return {}
    const value = this.block(this.tokens[0].indent)
    if (!this.done()) {
      throw new YamlError('indentação inesperada', this.tokens[this.pos].no)
    }
    return value
  }

  private block(indent: number): YamlValue {
    return isSeqItem(this.tokens[this.pos]) ? this.seq(indent) : this.map(indent)
  }

  private child(parentIndent: number): YamlValue {
    const next = this.tokens[this.pos]
    if (next && next.indent > parentIndent) {
      return this.block(next.indent)
    }
    if (next && next.indent === parentIndent && isSeqItem(next)) {
      return this.seq(parentIndent)
    }
    return null
  }

  private map(indent: number): YamlValue {
    const out: { [key: string]: YamlValue } = {}
    while (!this.done()) {
      const token = this.tokens[this.pos]
      if (token.indent < indent) break
      if (token.indent > indent) throw new YamlError('indentação inesperada', token.no)
      if (isSeqItem(token)) break
      const entry = splitKey(token.text)
      if (!entry) throw new YamlError('esperava "chave: valor"', token.no)
      if (entry.key in out) throw new YamlError(`chave repetida "${entry.key}"`, token.no)
      this.pos++
      const rest = stripComment(entry.rest)
      out[entry.key] = rest === '' ? this.child(indent) : parseScalar(entry.rest, token.no)
    }
    return out
  }

  private seq(indent: number): YamlValue {
    const out: YamlValue[] = []
    while (!this.done()) {
      const token = this.tokens[this.pos]
      if (token.indent !== indent || !isSeqItem(token)) break
      const rest = token.text.slice(1).trimStart()
      const offset = token.text.length - rest.length
      if (rest === '' || rest.startsWith('#')) {
        this.pos++
        out.push(this.child(indent))
      } else if (splitKey(rest)) {
        // `- chave: valor`: the entry is the first of a map aligned after the dash.
        this.tokens[this.pos] = { indent: indent + offset, text: rest, no: token.no }
        out.push(this.map(indent + offset))
      } else {
        this.pos++
        out.push(parseScalar(rest, token.no))
      }
    }
    return out
  }
}

export type YamlDocument = { header: string; data: YamlValue }

// parseYaml reads the text; `header` keeps the leading comment lines.
export function parseYaml(source: string): YamlDocument {
  const { header, tokens } = tokenize(source)
  return { header, data: new Reader(tokens).parse() }
}

function stringifyScalar(value: YamlValue): string {
  if (value === null) return 'null'
  if (typeof value === 'number' || typeof value === 'boolean') return String(value)
  const text = value as string
  const needsQuotes =
    text === '' ||
    text !== text.trim() ||
    text.includes('\n') ||
    /^[[\]{},#&*!|>'"%@`]/.test(text) ||
    /^[-?:](\s|$)/.test(text) ||
    /:(\s|$)/.test(text) ||
    /\s#/.test(text) ||
    typeof plainScalar(text) !== 'string'
  return needsQuotes ? JSON.stringify(text) : text
}

const isContainer = (value: YamlValue): value is YamlValue[] | { [key: string]: YamlValue } =>
  typeof value === 'object' && value !== null

function emptyForm(value: YamlValue): string | null {
  if (Array.isArray(value) && value.length === 0) return '[]'
  if (isContainer(value) && !Array.isArray(value) && Object.keys(value).length === 0) return '{}'
  return null
}

function emit(value: YamlValue[] | { [key: string]: YamlValue }, indent: number, lines: string[]) {
  const pad = ' '.repeat(indent)
  if (Array.isArray(value)) {
    for (const item of value) {
      const empty = emptyForm(item)
      if (!isContainer(item) || empty) {
        lines.push(`${pad}- ${empty ?? stringifyScalar(item)}`)
      } else if (Array.isArray(item)) {
        throw new YamlError('lista dentro de lista não é suportada')
      } else {
        const sub: string[] = []
        emit(item, indent + 2, sub)
        sub[0] = `${pad}- ${sub[0].slice(indent + 2)}`
        lines.push(...sub)
      }
    }
    return
  }
  for (const [key, item] of Object.entries(value)) {
    if (item === undefined) continue
    const empty = emptyForm(item)
    if (!isContainer(item) || empty) {
      lines.push(`${pad}${stringifyScalar(key)}: ${empty ?? stringifyScalar(item)}`)
    } else {
      lines.push(`${pad}${stringifyScalar(key)}:`)
      emit(item, indent + 2, lines)
    }
  }
}

// stringifyYaml writes a map or list in the same style as the package files
// (two-space indentation, lists indented under their key).
export function stringifyYaml(data: YamlValue): string {
  if (!isContainer(data)) {
    return `${stringifyScalar(data)}\n`
  }
  const lines: string[] = []
  emit(data, 0, lines)
  return lines.length ? `${lines.join('\n')}\n` : ''
}
