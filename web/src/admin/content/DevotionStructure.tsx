/**
 * DevotionStructure — editor dos passos (abertura, dezena, encerramento) e dos
 * grupos de mistérios de uma devoção. Cada passo é uma oração do pacote (lista
 * escolhida entre as orações, com repetições) ou uma instrução.
 *
 * Props
 * - data / onData: o frontmatter e sua troca
 * - issues: pendências do documento (por campo: abertura, dezena, grupos…)
 */
import { useQuery } from '@tanstack/react-query'
import { useState } from 'react'

import { fetchPrayers } from '@/lib/api'

import type { ContentIssue } from '../adminApi'
import { list, record, str, type Data } from './documents'
import type { YamlValue } from './miniYaml'
import { buttonQuiet, buttonSecondary, issuesFor } from './styles'
import { IssueNotes, SelectField, TextField } from './ui'

type Props = { data: Data; onData: (next: Data) => void; issues: ContentIssue[] }

const stepLists = [
  { key: 'abertura', label: 'Abertura' },
  { key: 'dezena', label: 'Dezena (repetida a cada mistério)' },
  { key: 'encerramento', label: 'Encerramento' },
] as const

function setKey(data: Data, key: string, value: YamlValue[]): Data {
  const next = { ...data }
  if (value.length > 0) next[key] = value
  else delete next[key]
  return next
}

function StepsField({ data, onData, issues, field, label }: Props & { field: string; label: string }) {
  const prayers = useQuery({ queryKey: ['prayers'], queryFn: fetchPrayers })
  const steps = list(data[field]).map((row) => record(row))
  const commit = (next: Data[]) => onData(setKey(data, field, next))
  const edit = (index: number, step: Data) => commit(steps.map((row, i) => (i === index ? step : row)))
  const known = new Set((prayers.data?.prayers ?? []).map((p) => p.id))

  return (
    <fieldset className="m-0 min-w-0 space-y-4 border-0 p-0 md:col-span-2">
      <legend className="type-label block text-foreground">{label}</legend>
      {steps.map((step, index) => {
        const isPrayer = step.instrucao === undefined
        const name = `${label.split(' ')[0]} ${index + 1}`
        const prayerId = str(step.oracao)
        const options = [{ value: '', label: 'Escolha uma oração' }, ...(prayers.data?.prayers ?? []).map((p) => ({ value: p.id, label: p.title }))]
        // A prayer the package does not have stays visible so it can be fixed.
        if (prayerId !== '' && !known.has(prayerId)) options.push({ value: prayerId, label: `${prayerId} (não encontrada)` })
        return (
          <div key={index} className="space-y-3 border-l-[3px] border-foreground pl-4">
            <SelectField
              label={`Tipo do passo (${name})`}
              value={isPrayer ? 'oracao' : 'instrucao'}
              options={[
                { value: 'oracao', label: 'Oração' },
                { value: 'instrucao', label: 'Instrução' },
              ]}
              onChange={(kind) => edit(index, kind === 'oracao' ? { oracao: '' } : { instrucao: '' })}
            />
            {isPrayer ? (
              <>
                <SelectField label={`Oração (${name})`} value={prayerId} options={options} onChange={(oracao) => edit(index, { ...step, oracao })} />
                <TextField
                  label={`Vezes (${name})`}
                  type="number"
                  value={step.vezes === undefined ? '' : str(step.vezes)}
                  hint="Deixe vazio para uma vez."
                  onChange={(v) => {
                    const { vezes: _drop, ...rest } = step
                    edit(index, v === '' || Number.isNaN(Number(v)) ? rest : { ...rest, vezes: Number(v) })
                  }}
                />
              </>
            ) : (
              <TextField label={`Instrução (${name})`} multiline value={str(step.instrucao)} onChange={(instrucao) => edit(index, { instrucao })} />
            )}
            <button type="button" className={buttonQuiet} onClick={() => commit(steps.filter((_, i) => i !== index))}>
              Remover passo {name}
            </button>
          </div>
        )
      })}
      <button type="button" className={buttonSecondary} onClick={() => commit([...steps, { oracao: '' }])}>
        Adicionar passo a {label.split(' ')[0].toLowerCase()}
      </button>
      <IssueNotes issues={issuesFor(issues, field)} />
    </fieldset>
  )
}

// DaysField keeps the typed text (so "1," survives while typing) and sends the
// parsed weekdays up on every change; the file keeps the block-list form.
function DaysField({ label, days, onDays }: { label: string; days: number[]; onDays: (days: number[]) => void }) {
  const [text, setText] = useState(() => days.join(', '))
  return (
    <TextField
      label={label}
      value={text}
      onChange={(v) => {
        setText(v)
        onDays(
          v
            .split(',')
            .map((d) => d.trim())
            .filter((d) => d !== '' && !Number.isNaN(Number(d)))
            .map(Number),
        )
      }}
    />
  )
}

function GroupsField({ data, onData, issues }: Props) {
  const groups = list(data.grupos).map((row) => record(row))
  const commit = (next: Data[]) => onData(setKey(data, 'grupos', next))
  const edit = (index: number, group: Data) => commit(groups.map((row, i) => (i === index ? group : row)))

  return (
    <fieldset className="m-0 min-w-0 space-y-4 border-0 p-0 md:col-span-2">
      <legend className="type-label block text-foreground">Grupos de mistérios</legend>
      <p className="type-ui text-muted-foreground">
        Dias da semana de 0 (domingo) a 6 (sábado), separados por vírgula; um dia não pode estar em dois grupos. Cada mistério tem só o título e a referência bíblica; nunca o texto da passagem.
      </p>
      {groups.map((group, g) => {
        const mysteries = list(group.misterios).map((row) => record(row))
        const name = `grupo ${g + 1}`
        const setMysteries = (next: Data[]) => edit(g, { ...group, misterios: next })
        const editMystery = (m: number, field: string, value: string) =>
          setMysteries(mysteries.map((row, i) => (i === m ? { ...row, [field]: value } : row)))
        return (
          <div key={g} className="space-y-4 border-l-[3px] border-foreground pl-4">
            <TextField label={`Id do ${name}`} value={str(group.id)} onChange={(id) => edit(g, { ...group, id })} />
            <TextField label={`Nome do ${name}`} value={str(group.nome)} onChange={(nome) => edit(g, { ...group, nome })} />
            <DaysField label={`Dias do ${name}`} days={list(group.dias).map(Number)} onDays={(dias) => edit(g, { ...group, dias })} />
            {mysteries.map((mystery, m) => (
              <div key={m} className="space-y-3 border-l-2 border-rule pl-4">
                <TextField label={`Título do mistério ${m + 1} (${name})`} value={str(mystery.titulo)} onChange={(v) => editMystery(m, 'titulo', v)} />
                <TextField label={`Referência do mistério ${m + 1} (${name})`} value={str(mystery.referencia)} onChange={(v) => editMystery(m, 'referencia', v)} />
                <button type="button" className={buttonQuiet} onClick={() => setMysteries(mysteries.filter((_, i) => i !== m))}>
                  Remover mistério {m + 1} ({name})
                </button>
              </div>
            ))}
            <div className="flex flex-wrap gap-3">
              <button type="button" className={buttonSecondary} onClick={() => setMysteries([...mysteries, { titulo: '', referencia: '' }])}>
                Adicionar mistério ao {name}
              </button>
              <button type="button" className={buttonQuiet} onClick={() => commit(groups.filter((_, i) => i !== g))}>
                Remover {name}
              </button>
            </div>
          </div>
        )
      })}
      <button type="button" className={buttonSecondary} onClick={() => commit([...groups, { id: '', nome: '', dias: [], misterios: [] }])}>
        Adicionar grupo
      </button>
      <IssueNotes issues={issuesFor(issues, 'grupos')} />
    </fieldset>
  )
}

export function DevotionStructure(props: Props) {
  return (
    <div className="space-y-8">
      {stepLists.map((def) => (
        <StepsField key={def.key} {...props} field={def.key} label={def.label} />
      ))}
      <GroupsField {...props} />
    </div>
  )
}
