/**
 * EditorialFields — metadados editoriais de um documento (natureza, tema,
 * datas, responsável e referências), com as pendências de publicação ao lado
 * de cada campo.
 *
 * Props
 * - data: Data — mapa do frontmatter/YAML do documento.
 * - onData: (data: Data) => void
 * - issues: ContentIssue[] — problemas e pendências devolvidos pela API.
 * - readOnly?: boolean
 */
import { useId } from 'react'

import { natureLabels, referenceKindLabels, referenceKindOrder } from '@/lib/editorial'

import type { ContentIssue } from '../adminApi'
import { list, record, str, type Data } from './documents'
import type { YamlValue } from './miniYaml'
import { buttonSecondary, issuesFor } from './styles'
import { IssueNotes, SelectField, TextField } from './ui'

const natureOptions = Object.entries(natureLabels).map(([value, label]) => ({ value, label }))
const kindOptions = referenceKindOrder.map((value) => ({ value, label: referenceKindLabels[value] }))

export function EditorialFields({
  data,
  onData,
  issues,
  readOnly,
}: {
  data: Data
  onData: (data: Data) => void
  issues: ContentIssue[]
  readOnly?: boolean
}) {
  const refs = list(data.referencias)
  const refsLabel = useId()

  function set(key: string, value: string) {
    const next = { ...data }
    if (value === '' && key === 'responsavelEditorial') {
      delete next[key]
    } else {
      next[key] = value
    }
    onData(next)
  }

  function setRefs(next: YamlValue[]) {
    onData({ ...data, referencias: next })
  }

  function setRef(index: number, key: string, value: string) {
    const current = { ...record(refs[index]) }
    if (value === '' && key === 'url') {
      delete current.url
    } else {
      current[key] = value
    }
    setRefs(refs.map((item, i) => (i === index ? current : item)))
  }

  return (
    <fieldset disabled={readOnly} className="m-0 min-w-0 space-y-6 border-0 border-t-2 border-rule p-0 pt-6">
      <legend className="sr-only">Metadados editoriais</legend>
      <p aria-hidden="true" className="type-section text-foreground">
        Metadados editoriais
      </p>
      <div className="grid gap-6 md:grid-cols-2">
        <SelectField
          label="Natureza"
          value={str(data.natureza) || 'doutrinaria'}
          options={natureOptions}
          onChange={(value) => set('natureza', value)}
          issues={issuesFor(issues, 'natureza')}
        />
        <TextField
          label="Classificação temática"
          value={str(data.classificacaoTematica)}
          onChange={(value) => set('classificacaoTematica', value)}
          issues={issuesFor(issues, 'classificacaoTematica')}
        />
        <TextField
          label="Data de publicação"
          type="date"
          value={str(data.dataPublicacao)}
          onChange={(value) => set('dataPublicacao', value)}
          issues={issuesFor(issues, 'dataPublicacao')}
        />
        <TextField
          label="Data da última revisão"
          type="date"
          value={str(data.dataUltimaRevisao)}
          onChange={(value) => set('dataUltimaRevisao', value)}
          issues={issuesFor(issues, 'dataUltimaRevisao')}
        />
        <TextField
          label="Responsável editorial (opcional)"
          value={str(data.responsavelEditorial)}
          onChange={(value) => set('responsavelEditorial', value)}
          className="md:col-span-2"
        />
      </div>

      <div className="space-y-4" role="group" aria-labelledby={refsLabel}>
        <h3 id={refsLabel} className="type-label text-foreground">
          Referências ({refs.length})
        </h3>
        <IssueNotes issues={issuesFor(issues, 'referencias')} />
        <ul className="space-y-4">
          {refs.map((ref, index) => {
            const item = record(ref)
            return (
              <li key={index} className="grid gap-3 border-t border-border pt-4 xl:grid-cols-[10rem_1fr_1fr_auto] xl:items-end">
                <SelectField
                  label={`Tipo da referência ${index + 1}`}
                  value={str(item.tipo) || 'catecismo'}
                  options={kindOptions}
                  onChange={(value) => setRef(index, 'tipo', value)}
                />
                <TextField
                  label={`Citação ${index + 1}`}
                  value={str(item.citacao)}
                  onChange={(value) => setRef(index, 'citacao', value)}
                />
                <TextField
                  label={`Endereço (URL) ${index + 1}`}
                  value={str(item.url)}
                  onChange={(value) => setRef(index, 'url', value)}
                />
                <button
                  type="button"
                  className={buttonSecondary}
                  onClick={() => setRefs(refs.filter((_, i) => i !== index))}
                >
                  Remover referência {index + 1}
                </button>
              </li>
            )
          })}
        </ul>
        <button
          type="button"
          className={buttonSecondary}
          onClick={() => setRefs([...refs, { tipo: 'catecismo', citacao: '' }])}
        >
          Adicionar referência
        </button>
      </div>
    </fieldset>
  )
}

