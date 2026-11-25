// normalize lowercases and strips diacritics so that "espirito" matches "Espírito".
export function normalize(text: string): string {
  return text.normalize('NFD').replace(/\p{M}/gu, '').toLowerCase()
}

// matches reports whether every word of the query appears in at least one field.
// An empty query matches everything.
export function matches(query: string, ...fields: string[]): boolean {
  const words = normalize(query).split(/\s+/).filter(Boolean)
  if (words.length === 0) {
    return true
  }
  const haystack = fields.map(normalize).join('\n')
  return words.every((word) => haystack.includes(word))
}

// markdownText drops Markdown syntax so a search does not match link targets,
// image paths, or formatting marks: "[Catecismo](https://…)" becomes "Catecismo".
export function markdownText(markdown: string): string {
  return markdown
    .replace(/!\[([^\]]*)\]\([^)]*\)/g, '$1')
    .replace(/\[([^\]]*)\]\([^)]*\)/g, '$1')
    .replace(/<[^>]+>/g, ' ')
    .replace(/[*_`#>~]/g, '')
}

// firstSentence is the opening sentence of a Markdown text, as plain text:
// the first paragraph cut at the first ".", "!" or "?" followed by a new
// sentence (a capital letter). "c. 4 a.C." or "§1322." never cut the text.
export function firstSentence(markdown: string): string {
  const paragraph = markdownText(markdown).trim().split(/\n\s*\n/)[0] ?? ''
  const flat = paragraph.replace(/\s+/g, ' ').trim()
  const end = flat.search(/[.!?…](?=\s+["“(«]?\p{Lu})/u)
  return end === -1 ? flat : flat.slice(0, end + 1)
}

// initialLetter is the index letter of a word: its first letter without
// accents, in upper case ("Ágape" → "A"). Anything else falls under "#".
export function initialLetter(word: string): string {
  const letter = normalize(word.trim()).charAt(0).toUpperCase()
  return /^[A-Z]$/.test(letter) ? letter : '#'
}
