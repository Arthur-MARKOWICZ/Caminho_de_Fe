/**
 * QuizEditor — formulário de quiz: metadados editoriais, nota de aprovação e
 * perguntas (múltipla escolha ou verdadeiro/falso) com explicação.
 *
 * Props
 * - doc: YamlDoc — o quiz lido do arquivo.
 * - onDoc: (doc: YamlDoc) => void
 * - issues: ContentIssue[]
 * - readOnly?: boolean
 */
import type { ContentIssue } from '../adminApi'
import { list, record, str, type Data, type YamlDoc } from './documents'
import { EditorialFields } from './EditorialFields'
import type { YamlValue } from './miniYaml'
import { buttonSecondary, issuesFor } from './styles'
import { IssueNotes, SelectField, TextField } from './ui'

const typeOptions = [
  { value: 'multiple_choice', label: 'Múltipla escolha' },
  { value: 'true_false', label: 'Verdadeiro ou falso' },
]

export function QuizEditor({
  doc,
  onDoc,
  issues,
  readOnly,
}: {
  doc: YamlDoc
  onDoc: (doc: YamlDoc) => void
  issues: ContentIssue[]
  readOnly?: boolean
}) {
  const data = record(doc.data)
  const questions = list(data.questions)

  const setData = (next: Data) => onDoc({ ...doc, data: next })
  const setQuestions = (next: YamlValue[]) => setData({ ...data, questions: next })

  function patchQuestion(index: number, patch: Data) {
    setQuestions(questions.map((q, i) => (i === index ? { ...record(q), ...patch } : q)))
  }

  function changeType(index: number, type: string) {
    const current = record(questions[index])
    if (type === 'true_false') {
      const { options: _options, ...rest } = current
      patchQuestionReplace(index, { ...rest, type, answer: true })
    } else {
      patchQuestionReplace(index, {
        ...current,
        type,
        options: [
          { id: 'a', text: '' },
          { id: 'b', text: '' },
        ],
        answer: 'a',
      })
    }
  }

  function patchQuestionReplace(index: number, next: Data) {
    setQuestions(questions.map((q, i) => (i === index ? next : q)))
  }

  function setOptions(index: number, options: YamlValue[]) {
    const current = record(questions[index])
    const ids = options.map((o) => str(record(o).id))
    patchQuestion(index, { options, answer: ids.includes(str(current.answer)) ? current.answer : (ids[0] ?? '') })
  }

  return (
    <div className="space-y-8">
      <fieldset disabled={readOnly} className="m-0 grid min-w-0 gap-6 border-0 p-0 md:grid-cols-2">
        <legend className="sr-only">Dados do quiz</legend>
        <TextField
          label="Identificador (id)"
          value={str(data.id)}
          onChange={() => undefined}
          readOnly
          hint="Igual ao nome do arquivo; não muda."
          issues={issuesFor(issues, 'id')}
        />
        <TextField
          label="Acertos para ser aprovado"
          type="number"
          value={str(data.pass)}
          onChange={(value) => setData({ ...data, pass: Number(value) || 0 })}
          issues={issuesFor(issues, 'pass')}
        />
      </fieldset>

      <EditorialFields data={data} onData={setData} issues={issues} readOnly={readOnly} />

      <fieldset disabled={readOnly} className="m-0 min-w-0 space-y-6 border-0 border-t-2 border-rule p-0 pt-6">
        <legend className="sr-only">Perguntas ({questions.length})</legend>
        <p aria-hidden="true" className="type-section text-foreground">
          Perguntas ({questions.length})
        </p>
        <IssueNotes issues={issuesFor(issues, 'questions')} />
        <ol className="space-y-8">
          {questions.map((raw, index) => {
            const q = record(raw)
            const options = list(q.options)
            const isTrueFalse = q.type === 'true_false'
            const n = index + 1
            return (
              <li key={index} className="space-y-4 border-t border-border pt-6">
                <h3 className="type-label text-foreground">Pergunta {n}</h3>
                <div className="grid gap-4 md:grid-cols-2">
                  <TextField
                    label={`Id da pergunta ${n}`}
                    value={str(q.id)}
                    onChange={(value) => patchQuestion(index, { id: value })}
                  />
                  <SelectField
                    label={`Tipo da pergunta ${n}`}
                    value={str(q.type) || 'multiple_choice'}
                    options={typeOptions}
                    onChange={(value) => changeType(index, value)}
                  />
                </div>
                <TextField
                  label={`Enunciado ${n}`}
                  multiline
                  value={str(q.prompt)}
                  onChange={(value) => patchQuestion(index, { prompt: value })}
                />
                {isTrueFalse ? (
                  <SelectField
                    label={`Resposta correta ${n}`}
                    value={q.answer === false ? 'false' : 'true'}
                    options={[
                      { value: 'true', label: 'Verdadeiro' },
                      { value: 'false', label: 'Falso' },
                    ]}
                    onChange={(value) => patchQuestion(index, { answer: value === 'true' })}
                  />
                ) : (
                  <div className="space-y-3">
                    <p className="type-label text-foreground">Alternativas da pergunta {n}</p>
                    <ul className="space-y-3">
                      {options.map((opt, oi) => (
                        <li key={oi} className="grid gap-3 md:grid-cols-[6rem_1fr_auto] md:items-end">
                          <TextField
                            label={`Id da alternativa ${oi + 1} (pergunta ${n})`}
                            value={str(record(opt).id)}
                            onChange={(value) =>
                              setOptions(
                                index,
                                options.map((o, i) => (i === oi ? { ...record(o), id: value } : o)),
                              )
                            }
                          />
                          <TextField
                            label={`Texto da alternativa ${oi + 1} (pergunta ${n})`}
                            value={str(record(opt).text)}
                            onChange={(value) =>
                              setOptions(
                                index,
                                options.map((o, i) => (i === oi ? { ...record(o), text: value } : o)),
                              )
                            }
                          />
                          <button
                            type="button"
                            className={buttonSecondary}
                            disabled={options.length <= 2}
                            onClick={() =>
                              setOptions(
                                index,
                                options.filter((_, i) => i !== oi),
                              )
                            }
                          >
                            Remover alternativa {oi + 1}
                          </button>
                        </li>
                      ))}
                    </ul>
                    <button
                      type="button"
                      className={buttonSecondary}
                      onClick={() =>
                        setOptions(index, [...options, { id: String.fromCharCode(97 + options.length), text: '' }])
                      }
                    >
                      Adicionar alternativa à pergunta {n}
                    </button>
                    <SelectField
                      label={`Resposta correta ${n}`}
                      value={str(q.answer)}
                      options={options.map((o) => ({
                        value: str(record(o).id),
                        label: `${str(record(o).id)} — ${str(record(o).text) || '(sem texto)'}`,
                      }))}
                      onChange={(value) => patchQuestion(index, { answer: value })}
                    />
                  </div>
                )}
                <TextField
                  label={`Explicação ${n}`}
                  multiline
                  value={str(q.explanation)}
                  onChange={(value) => patchQuestion(index, { explanation: value })}
                />
                <button
                  type="button"
                  className={buttonSecondary}
                  onClick={() => setQuestions(questions.filter((_, i) => i !== index))}
                >
                  Remover pergunta {n}
                </button>
              </li>
            )
          })}
        </ol>
        <button
          type="button"
          className={buttonSecondary}
          onClick={() =>
            setQuestions([
              ...questions,
              {
                id: `pergunta-${questions.length + 1}`,
                type: 'multiple_choice',
                prompt: '',
                options: [
                  { id: 'a', text: '' },
                  { id: 'b', text: '' },
                ],
                answer: 'a',
                explanation: '',
              },
            ])
          }
        >
          Adicionar pergunta
        </button>
      </fieldset>
    </div>
  )
}
