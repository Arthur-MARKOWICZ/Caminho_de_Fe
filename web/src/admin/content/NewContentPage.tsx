/**
 * NewContentPage — novo documento (`/admin/conteudo/novo`): escolhe o tipo e o
 * id e abre o editor com um modelo; nada é gravado até salvar o rascunho.
 */
import { useId, useState, type FormEvent } from 'react'
import { useNavigate } from 'react-router'

import { useDocumentTitle } from '@/hooks/useDocumentTitle'

import { editPath, isValidId, pathFor, typeLabels, type ItemType } from './documents'
import { buttonPrimary } from './styles'
import { SelectField, TextField } from './ui'

const creatable: ItemType[] = ['lesson', 'quiz', 'glossary', 'library', 'timeline', 'prayer', 'saint', 'devotion', 'virtue', 'sin']

export default function NewContentPage() {
  useDocumentTitle('Novo documento', 'Administração')
  const navigate = useNavigate()
  const [type, setType] = useState<ItemType>('lesson')
  const [id, setId] = useState('')
  const [category, setCategory] = useState('')
  const [error, setError] = useState('')
  const errorId = useId()

  function onSubmit(event: FormEvent) {
    event.preventDefault()
    if (!isValidId(id)) {
      setError('Use só letras minúsculas sem acento, números e hífens (ex.: a-biblia).')
      return
    }
    if (type === 'library' && !isValidId(category)) {
      setError('Informe o id da categoria da biblioteca (ex.: simbolos).')
      return
    }
    setError('')
    void navigate(editPath(pathFor(type, id, category)))
  }

  return (
    <section className="max-w-[640px] space-y-8">
      <h1 className="type-headline text-foreground">Novo documento</h1>
      <form onSubmit={onSubmit} className="space-y-6" aria-describedby={error ? errorId : undefined}>
        <SelectField
          label="Tipo"
          value={type}
          options={creatable.map((value) => ({ value, label: typeLabels[value] }))}
          onChange={(value) => setType(value as ItemType)}
        />
        {type === 'library' ? (
          <TextField label="Categoria (id)" value={category} onChange={setCategory} hint="A pasta da entrada em library/." />
        ) : null}
        <TextField
          label="Identificador (id)"
          value={id}
          onChange={setId}
          hint="Vira o nome do arquivo e não muda depois."
        />
        {error ? (
          <p id={errorId} role="alert" className="type-ui text-foreground">
            <span aria-hidden="true">✕ </span>
            {error}
          </p>
        ) : null}
        <button type="submit" className={buttonPrimary}>
          Criar e abrir o editor
        </button>
      </form>
    </section>
  )
}
