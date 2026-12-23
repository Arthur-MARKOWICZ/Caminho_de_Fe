/**
 * FrontEditor — formulário dos documentos em Markdown com frontmatter: lição,
 * glossário, biblioteca, linha do tempo, oração, santo, devoção, virtude e pecado capital. A lição e a oração têm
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
import {
  getPath,
  list,
  previewEditorial,
  readingMinutes,
  record,
  setPath,
  str,
  type Data,
  type FrontDoc,
  type ItemType,
} from './documents'
import { DevotionStructure } from './DevotionStructure'
import { EditorialFields } from './EditorialFields'
import { buttonQuiet, buttonSecondary, issuesFor, monoClass } from './styles'
import { FieldFrame, IssueNotes, TextField } from './ui'

type FieldDef = {
  key: string
  label: string
  hint?: string
  kind?: 'text' | 'multiline' | 'number' | 'boolean' | 'lines' | 'pairs'
  optional?: boolean
  rows?: number
  pair?: PairDef
}

// PairDef names the two keys of each row of a 'pairs' field and its labels.
type PairDef = {
  keys: [string, string]
  labels: [(n: number) => string, (n: number) => string]
  add: string
  remove: string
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
  devotion: [
    { key: 'title', label: 'Título' },
    { key: 'resumo', label: 'Resumo', kind: 'multiline' },
  ],
  sin: [
    { key: 'title', label: 'Título' },
    { key: 'ordem', label: 'Ordem', hint: 'Posição na ordem tradicional (CIC §1866).', kind: 'number' },
    { key: 'resumo', label: 'Resumo', kind: 'multiline' },
    { key: 'tentacao', label: 'Nota sobre a tentação', hint: 'Por que sentir a tentação não é pecar.', kind: 'multiline' },
    { key: 'virtude.nome', label: 'Virtude oposta: nome' },
    { key: 'virtude.sobre', label: 'Virtude oposta: o que é', kind: 'multiline' },
    { key: 'cotidiano', label: 'No dia a dia', hint: 'Sugestão prática; um exemplo por linha.', kind: 'lines', rows: 5 },
    { key: 'passos', label: 'Como combater', hint: 'Sugestão prática; um passo por linha.', kind: 'lines', rows: 5 },
    { key: 'exame', label: 'Exame de consciência', hint: 'Sugestão prática; uma pergunta por linha.', kind: 'lines', rows: 5 },
    {
      key: 'relacionados',
      label: 'Relacionados',
      hint: 'Um por linha, como tipo:id (glossary, library, timeline, prayer ou saint).',
      kind: 'lines',
      optional: true,
      rows: 4,
    },
  ],
  saint: [
    { key: 'title', label: 'Título' },
    { key: 'resumo', label: 'Resumo', hint: 'Só história, sem lenda.', kind: 'multiline' },
    { key: 'conhecidoPor', label: 'Conhecido por', kind: 'multiline' },
    { key: 'epoca', label: 'Época', hint: 'Texto livre, por exemplo "séc. IV–V". Deixe vazio se não houver.', optional: true },
    {
      key: 'patronato',
      label: 'Patronato',
      hint: 'Um item por linha.',
      kind: 'lines',
      optional: true,
      rows: 4,
    },
    {
      key: 'tradicao',
      label: 'Segundo a tradição (Markdown)',
      hint: 'Lendas e tradições piedosas, à parte da vida. Deixe vazio se não houver.',
      kind: 'multiline',
      optional: true,
      rows: 5,
    },
    {
      key: 'obras',
      label: 'Obras',
      hint: 'Só o título e sobre o que é, em palavras do projeto; nunca o texto da obra.',
      kind: 'pairs',
      optional: true,
      pair: {
        keys: ['titulo', 'sobre'],
        labels: [(n) => `Título da obra ${n}`, (n) => `Sobre a obra ${n}`],
        add: 'Adicionar obra',
        remove: 'Remover obra',
      },
    },
    { key: 'oracao.nome', label: 'Oração associada: nome', optional: true },
    {
      key: 'oracao.sobre',
      label: 'Oração associada: o que é',
      hint: 'Em palavras do projeto; nunca o texto da oração. Preencha junto com o nome.',
      kind: 'multiline',
      optional: true,
    },
  ],
  virtue: [
    { key: 'title', label: 'Título' },
    { key: 'resumo', label: 'Resumo', kind: 'multiline' },
    { key: 'grupo', label: 'Grupo', hint: 'cardeal ou teologal.' },
    { key: 'ordem', label: 'Ordem', kind: 'number' },
    {
      key: 'praticas',
      label: 'Práticas',
      hint: 'Sugestões do dia a dia, à parte do ensino da Igreja.',
      kind: 'pairs',
      pair: {
        keys: ['area', 'exemplo'],
        labels: [(n) => `Área da prática ${n}`, (n) => `Exemplo da prática ${n}`],
        add: 'Adicionar prática',
        remove: 'Remover prática',
      },
    },
    { key: 'opostos.falta', label: 'Oposto por falta', kind: 'multiline', optional: true },
    { key: 'opostos.excesso', label: 'Oposto por excesso', kind: 'multiline', optional: true },
    { key: 'proposito', label: 'Propósito da semana', kind: 'multiline' },
    { key: 'exame', label: 'Exame de consciência', hint: 'Uma pergunta por linha.', kind: 'lines', rows: 6 },
    {
      key: 'relacionados',
      label: 'Relacionados',
      hint: 'Um por linha, como tipo:id (glossary, library, timeline, prayer ou saint).',
      kind: 'lines',
      optional: true,
      rows: 4,
    },
  ],
}

// LinesField edits a list of short texts, one per line. It keeps the typed
// text locally so a trailing line break is not lost while typing.
function LinesField({ def, data, onData, issues }: { def: FieldDef; data: Data; onData: (next: Data) => void; issues: ContentIssue[] }) {
  const [text, setText] = useState(() => list(data[def.key]).map(str).join('\n'))
  return (
    <TextField
      label={def.label}
      hint={def.hint}
      multiline
      rows={def.rows}
      value={text}
      onChange={(value) => {
        setText(value)
        const items = value.split('\n').map((line) => line.trim()).filter(Boolean)
        onData(setPath(data, def.key, items.length > 0 ? items : undefined))
      }}
      issues={issues}
      className="md:col-span-2"
    />
  )
}

// PairsField edits a list of two-text rows (works of a saint, practices of a
// virtue) with add and remove buttons.
function PairsField({ def, data, onData, issues }: { def: FieldDef; data: Data; onData: (next: Data) => void; issues: ContentIssue[] }) {
  const rows = list(data[def.key]).map((row) => record(row))
  function commit(next: Data[]) {
    onData(setPath(data, def.key, next.length > 0 ? next : undefined))
  }
  const { keys, labels, add, remove } = def.pair!
  const [first, second] = keys
  function edit(index: number, field: string, value: string) {
    commit(rows.map((row, i) => (i === index ? { ...row, [field]: value } : row)))
  }
  return (
    <fieldset className="m-0 min-w-0 space-y-4 border-0 p-0 md:col-span-2">
      <legend className="type-label block text-foreground">{def.label}</legend>
      {def.hint ? <p className="type-ui text-muted-foreground">{def.hint}</p> : null}
      {rows.map((row, index) => (
        <div key={index} className="space-y-3 border-l-[3px] border-foreground pl-4">
          <TextField label={labels[0](index + 1)} value={str(row[first])} onChange={(value) => edit(index, first, value)} />
          <TextField label={labels[1](index + 1)} value={str(row[second])} multiline onChange={(value) => edit(index, second, value)} />
          <button type="button" className={buttonQuiet} onClick={() => commit(rows.filter((_, i) => i !== index))}>
            {remove} {index + 1}
          </button>
        </div>
      ))}
      <button type="button" className={buttonSecondary} onClick={() => commit([...rows, { [first]: '', [second]: '' }])}>
        {add}
      </button>
      <IssueNotes issues={issues} />
    </fieldset>
  )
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
    if (def.kind === 'number') {
      setData(setPath(data, def.key, value === '' || Number.isNaN(Number(value)) ? undefined : Number(value)))
    } else {
      setData(setPath(data, def.key, value === '' && def.optional ? undefined : value))
    }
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
            def.kind === 'lines' ? (
              <LinesField key={def.key} def={def} data={data} onData={setData} issues={issuesFor(issues, def.key)} />
            ) : def.kind === 'pairs' ? (
              <PairsField key={def.key} def={def} data={data} onData={setData} issues={issuesFor(issues, def.key)} />
            ) : def.kind === 'boolean' ? (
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
                value={str(getPath(data, def.key))}
                onChange={(value) => setField(def, value)}
                // the API names the whole map (`opostos`, `virtude`) when a part of it is missing
                issues={issuesFor(issues, def.key, def.key === 'opostos.falta' ? 'opostos' : def.key.startsWith('virtude.') ? 'virtude' : def.key)}
                className={def.kind === 'multiline' ? 'md:col-span-2' : undefined}
              />
            ),
          )}
        </div>
      </fieldset>

      {type === 'devotion' ? (
        <fieldset disabled={readOnly} className="m-0 min-w-0 border-0 p-0">
          <legend className="sr-only">Passos e grupos de mistérios</legend>
          <DevotionStructure data={data} onData={setData} issues={issues} />
        </fieldset>
      ) : null}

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
