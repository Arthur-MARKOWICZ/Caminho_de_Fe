/**
 * DocumentEditor — edita o texto de um documento do pacote, pelo formulário do
 * seu tipo ou pelo texto do arquivo.
 *
 * Props
 * - type: ItemType
 * - text: string — texto exato do arquivo.
 * - onText: (text: string) => void
 * - issues: ContentIssue[] — problemas e pendências de publicação.
 * - readOnly?: boolean
 */
import { useId, useState } from 'react'

import type { ContentIssue } from '../adminApi'
import { isFrontType, serializeDoc, tryParse, type FrontDoc, type ItemType, type YamlDoc } from './documents'
import { FrontEditor } from './FrontEditor'
import { QuizEditor } from './QuizEditor'
import { CatalogEditor, CategoriesEditor } from './StructureEditors'
import { buttonSecondary, monoClass } from './styles'

export function DocumentEditor({
  type,
  text,
  onText,
  issues,
  readOnly,
}: {
  type: ItemType
  text: string
  onText: (text: string) => void
  issues: ContentIssue[]
  readOnly?: boolean
}) {
  const [mode, setMode] = useState<'form' | 'file'>('form')
  const fileId = useId()
  const parsed = tryParse(type, text)

  const onFront = (doc: FrontDoc) => onText(serializeDoc(doc))
  const onYaml = (doc: YamlDoc) => onText(serializeDoc(doc))

  let form
  if ('error' in parsed) {
    form = (
      <div role="alert" className="type-ui space-y-2 border-l-[3px] border-foreground pl-4 text-foreground">
        <p className="font-bold">O formulário não consegue ler este texto.</p>
        <p>{parsed.error}</p>
        <p>Corrija na aba Arquivo; o formulário volta a funcionar quando o texto estiver legível.</p>
      </div>
    )
  } else if (parsed.doc.kind === 'front' && isFrontType(type)) {
    form = <FrontEditor type={type} doc={parsed.doc} onDoc={onFront} issues={issues} readOnly={readOnly} />
  } else if (parsed.doc.kind === 'yaml' && type === 'quiz') {
    form = <QuizEditor doc={parsed.doc} onDoc={onYaml} issues={issues} readOnly={readOnly} />
  } else if (parsed.doc.kind === 'yaml' && type === 'catalog') {
    form = <CatalogEditor doc={parsed.doc} onDoc={onYaml} readOnly={readOnly} />
  } else if (parsed.doc.kind === 'yaml' && type === 'library_categories') {
    form = <CategoriesEditor doc={parsed.doc} onDoc={onYaml} readOnly={readOnly} />
  }

  return (
    <div className="space-y-6">
      <div className="flex gap-2" role="group" aria-label="Como editar">
        {(['form', 'file'] as const).map((value) => (
          <button
            key={value}
            type="button"
            aria-pressed={mode === value}
            onClick={() => setMode(value)}
            className={`${buttonSecondary} aria-pressed:bg-foreground aria-pressed:text-background`}
          >
            {value === 'form' ? 'Formulário' : 'Arquivo'}
          </button>
        ))}
      </div>
      {mode === 'form' ? (
        form
      ) : (
        <div className="space-y-2">
          <label htmlFor={fileId} className="type-label block text-foreground">
            Texto do arquivo
          </label>
          <textarea
            id={fileId}
            value={text}
            readOnly={readOnly}
            rows={28}
            spellCheck={false}
            onChange={(event) => onText(event.target.value)}
            className={`${monoClass} min-h-96`}
          />
        </div>
      )}
    </div>
  )
}
