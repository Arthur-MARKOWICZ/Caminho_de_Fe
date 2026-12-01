import type { ContentIssue } from '../adminApi'

export const inputClass =
  'type-ui block min-h-12 w-full border-[1.5px] border-foreground bg-background px-3 py-3 text-foreground [&[readonly]]:border-border [&[readonly]]:text-muted-foreground'

export const monoClass = `${inputClass} font-mono text-[0.875rem] leading-relaxed`

export const buttonPrimary =
  'type-ui inline-flex min-h-12 items-center justify-center bg-primary px-5 py-3 font-extrabold text-primary-foreground hover:bg-primary-hover disabled:cursor-not-allowed disabled:opacity-50'

export const buttonSecondary =
  'type-ui inline-flex min-h-11 items-center justify-center border-[1.5px] border-foreground px-4 py-2 font-bold text-foreground hover:bg-foreground hover:text-background disabled:cursor-not-allowed disabled:opacity-40 disabled:hover:bg-transparent disabled:hover:text-foreground'

export const buttonQuiet =
  'type-ui inline-flex min-h-11 items-center justify-center px-2 font-bold text-foreground underline decoration-1 underline-offset-4 hover:decoration-2 disabled:cursor-not-allowed disabled:opacity-40'

// issuesFor picks the issues of a document field (`referencias` also matches
// `referencias[0]`).
export function issuesFor(issues: ContentIssue[], ...fields: string[]): ContentIssue[] {
  return issues.filter((issue) => fields.some((f) => issue.field === f || issue.field?.startsWith(`${f}[`)))
}


export const stateLabels: Record<string, string> = {
  draft: 'Rascunho',
  in_review: 'Em revisão',
  published: 'Publicado',
  unpublished: 'Despublicado',
  superseded: 'Anterior',
}

export const dateTimeFormat = new Intl.DateTimeFormat('pt-BR', { dateStyle: 'short', timeStyle: 'short' })

