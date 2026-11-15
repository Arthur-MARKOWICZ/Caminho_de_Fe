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
