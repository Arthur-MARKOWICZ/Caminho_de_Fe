// Peças de formulário do CMS: estilos de botão e campo do DESIGN.md (zero raio,
// fio de tinta, sinal só na ação principal) e as notas de pendência por campo.
import { useId, type ReactNode } from 'react'

import { cn } from '@/lib/utils'

import type { ContentIssue } from '../adminApi'
import { inputClass, monoClass, stateLabels } from './styles'

// IssueNotes shows what is missing for a field, next to the field.
export function IssueNotes({ issues }: { issues: ContentIssue[] }) {
  if (issues.length === 0) {
    return null
  }
  return (
    <ul className="space-y-1">
      {issues.map((issue, index) => (
        <li key={`${issue.code}-${index}`} className="type-ui border-l-[3px] border-foreground pl-3 text-foreground">
          <span className="font-bold">Pendência: </span>
          {issue.message}
        </li>
      ))}
    </ul>
  )
}

type FieldFrameProps = {
  label: string
  htmlFor: string
  hint?: string
  issues?: ContentIssue[]
  className?: string
  children: ReactNode
}

export function FieldFrame({ label, htmlFor, hint, issues = [], className, children }: FieldFrameProps) {
  return (
    <div className={cn('space-y-2', className)}>
      <label htmlFor={htmlFor} className="type-label block text-foreground">
        {label}
      </label>
      {hint ? <p className="type-ui text-muted-foreground">{hint}</p> : null}
      {children}
      <IssueNotes issues={issues} />
    </div>
  )
}

type TextFieldProps = {
  label: string
  value: string
  onChange: (value: string) => void
  hint?: string
  issues?: ContentIssue[]
  type?: 'text' | 'date' | 'number'
  readOnly?: boolean
  multiline?: boolean
  rows?: number
  mono?: boolean
  className?: string
}

export function TextField({
  label,
  value,
  onChange,
  hint,
  issues,
  type = 'text',
  readOnly,
  multiline,
  rows = 3,
  mono,
  className,
}: TextFieldProps) {
  const id = useId()
  const cls = mono ? monoClass : inputClass
  return (
    <FieldFrame label={label} htmlFor={id} hint={hint} issues={issues} className={className}>
      {multiline ? (
        <textarea
          id={id}
          value={value}
          rows={rows}
          readOnly={readOnly}
          onChange={(event) => onChange(event.target.value)}
          className={cn(cls, 'min-h-0')}
        />
      ) : (
        <input
          id={id}
          type={type}
          value={value}
          readOnly={readOnly}
          autoComplete="off"
          onChange={(event) => onChange(event.target.value)}
          className={cls}
        />
      )}
    </FieldFrame>
  )
}

export function SelectField({
  label,
  value,
  options,
  onChange,
  issues,
  disabled,
  className,
}: {
  label: string
  value: string
  options: { value: string; label: string }[]
  onChange: (value: string) => void
  issues?: ContentIssue[]
  disabled?: boolean
  className?: string
}) {
  const id = useId()
  return (
    <FieldFrame label={label} htmlFor={id} issues={issues} className={className}>
      <select
        id={id}
        value={value}
        disabled={disabled}
        onChange={(event) => onChange(event.target.value)}
        className={inputClass}
      >
        {options.map((option) => (
          <option key={option.value} value={option.value}>
            {option.label}
          </option>
        ))}
      </select>
    </FieldFrame>
  )
}

// StateTag: the item state as a text tag (never color alone).
export function StateTag({ state }: { state: string }) {
  const strong = state === 'in_review'
  return (
    <span
      className={cn(
        'type-label inline-flex items-center border-[1.5px] px-2 py-[3px]',
        strong ? 'border-foreground bg-foreground text-background' : 'border-border text-foreground',
      )}
    >
      {stateLabels[state] ?? state}
    </span>
  )
}
