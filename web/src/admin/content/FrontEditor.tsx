/**
 * FrontEditor — formulário dos documentos em Markdown com frontmatter: lição,
 * glossário, biblioteca, linha do tempo e oração. A lição e a oração têm
 * pré-visualização feita pelo mesmo componente da página pública
 * (LessonArticle, PrayerArticle).
 *
 * Props
 * - type: 'lesson' | 'glossary' | 'library' | 'timeline' | 'prayer'
 * - doc: FrontDoc — documento lido do texto do arquivo.
 * - onDoc: (doc: FrontDoc) => void
 * - issues: ContentIssue[]
 * - readOnly?: boolean
 */
import { useId, useState } from 'react'

import { LessonArticle } from '@/components/LessonArticle'
import { PrayerArticle } from '@/components/PrayerArticle'

import type { ContentIssue } from '../adminApi'
import { previewEditorial, readingMinutes, str, type Data, type FrontDoc, type ItemType } from './documents'
import { EditorialFields } from './EditorialFields'
import { buttonSecondary, issuesFor, monoClass } from './styles'
import { FieldFrame, IssueNotes, TextField } from './ui'

type FieldDef = {
  key: string
  label: string
  hint?: string
  kind?: 'text' | 'multiline' | 'number' | 'boolean'
  optional?: boolean
  rows?: number
}

const fieldsByType: Record<string, FieldDef[]> = {
  lesson: [
    { key: 'title', label: 'Título' },
    {
      key: 'quiz',
      label: 'Quiz (id)',
      hint: 'Id do quiz da lição; deixe vazio se ela não tem quiz.',
      optional: true,
    },
  ],
  glossary: [{ key: 'termo', label: 'Termo' }],
  library: [
    { key: 'title', label: 'Título' },
    { key: 'categoria', label: 'Categoria (id)' },
    { key: 'resumo', label: 'Resumo', kind: 'multiline' },
  ],
  timeline: [
    { key: 'title', label: 'Título' },
    { key: 'ano', label: 'Ano (negativo para a.C.)', kind: 'number' },
    { key: 'aproximado', label: 'Data aproximada', kind: 'boolean' },
    { key: 'resumo', label: 'Resumo', kind: 'multiline' },
  ],
  prayer: [
    { key: 'title', label: 'Título' },
    { key: 'resumo', label: 'Resumo', kind: 'multiline' },
    {
      key: 'origem',
      label: 'Origem (Markdown)',
      hint: 'Só com fonte aprovada; deixe vazio se não houver.',
      kind: 'multiline',
      optional: true,
      rows: 5,
    },
    {
      key: 'latim',
      label: 'Texto em latim',
      hint: 'Só com fonte verificada; um verso por linha. Deixe vazio se não houver.',
      kind: 'multiline',
      optional: true,
      rows: 8,
    },
  ],
}

export function FrontEditor({
  type,
  doc,
  onDoc,
  issues,
  readOnly,
}: {
  type: ItemType
  doc: FrontDoc
  onDoc: (doc: FrontDoc) => void
  issues: ContentIssue[]
  readOnly?: boolean
}) {
  const [view, setView] = useState<'write' | 'preview'>('write')
  const checkId = useId()
  const bodyId = useId()
  const data = doc.data
  const hasPreview = type === 'lesson' || type === 'prayer'

  function setData(next: Data) {
    onDoc({ ...doc, data: next })
  }

  function setField(def: FieldDef, value: string | boolean) {
    const next = { ...data }
    if (def.kind === 'number') {
      if (value === '' || Number.isNaN(Number(value))) {
        delete next[def.key]
      } else {
        next[def.key] = Number(value)
      }
    } else if (value === '' && def.optional) {
      delete next[def.key]
    } else {
      next[def.key] = value
    }
    setData(next)
  }

  return (
    <div className="space-y-8">
      <fieldset disabled={readOnly} className="m-0 min-w-0 space-y-6 border-0 p-0">
        <legend className="sr-only">Dados do documento</legend>
        <div className="grid gap-6 md:grid-cols-2">
          <TextField
            label="Identificador (id)"
            value={str(data.id)}
            onChange={() => undefined}
            readOnly
            hint="Igual ao nome do arquivo; não muda."
            issues={issuesFor(issues, 'id')}
          />
          {(fieldsByType[type] ?? []).map((def) =>
            def.kind === 'boolean' ? (
              <FieldFrame key={def.key} label={def.label} htmlFor={checkId}>
                <label className="type-ui flex min-h-12 items-center gap-3 text-foreground">
                  <input
                    id={checkId}
                    type="checkbox"
                    checked={data[def.key] === true}
                    onChange={(event) => setField(def, event.target.checked)}
                    className="size-5 accent-primary"
                  />
                  Sim, é aproximada
                </label>
              </FieldFrame>
            ) : (
              <TextField
                key={def.key}
                label={def.label}
                hint={def.hint}
                type={def.kind === 'number' ? 'number' : 'text'}
                multiline={def.kind === 'multiline'}
                rows={def.rows}
                value={str(data[def.key])}
                onChange={(value) => setField(def, value)}
                issues={issuesFor(issues, def.key)}
                className={def.kind === 'multiline' ? 'md:col-span-2' : undefined}
              />
            ),
          )}
        </div>
      </fieldset>

      <EditorialFields data={data} onData={setData} issues={issues} readOnly={readOnly} />

      <section className="space-y-4 border-t-2 border-rule pt-6" aria-label="Texto">
        <div className="flex flex-wrap items-end justify-between gap-4">
          <label htmlFor={bodyId} className="type-section text-foreground">
            Texto em Markdown
          </label>
          {hasPreview ? (
            <div className="flex gap-2" role="group" aria-label="Modo do texto">
              <button
                type="button"
                aria-pressed={view === 'write'}
                onClick={() => setView('write')}
                className={`${buttonSecondary} aria-pressed:bg-foreground aria-pressed:text-background`}
              >
                Escrever
              </button>
              <button
                type="button"
                aria-pressed={view === 'preview'}
                onClick={() => setView('preview')}
                className={`${buttonSecondary} aria-pressed:bg-foreground aria-pressed:text-background`}
              >
                Pré-visualizar
              </button>
            </div>
          ) : null}
        </div>
        {hasPreview && view === 'preview' ? (
          <div
            aria-label={`Pré-visualização d${type === 'prayer' ? 'a oração' : 'a lição'}`}
            role="region"
            className="border-[1.5px] border-border p-4 md:p-8"
          >
            {type === 'prayer' ? (
              <PrayerArticle
                title={str(data.title)}
                bodyMarkdown={doc.body}
                latin={str(data.latim)}
                origin={str(data.origem)}
                editorial={previewEditorial(data)}
              />
            ) : (
              <LessonArticle
                title={str(data.title)}
                bodyMarkdown={doc.body}
                editorial={previewEditorial(data)}
                meta={[`${readingMinutes(doc.body)} min`]}
              />
            )}
          </div>
        ) : (
          <textarea
            id={bodyId}
            value={doc.body}
            readOnly={readOnly}
            rows={22}
            onChange={(event) => onDoc({ ...doc, body: event.target.value })}
            className={`${monoClass} min-h-72`}
          />
        )}
        <IssueNotes issues={issuesFor(issues, 'body', 'corpo')} />
      </section>
    </div>
  )
}
