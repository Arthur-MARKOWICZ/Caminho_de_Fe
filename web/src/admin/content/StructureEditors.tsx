/**
 * Editores do catálogo (trilhas, cursos, módulos e ids das lições) e das
 * categorias da biblioteca.
 *
 * CatalogEditor / CategoriesEditor
 * - doc: YamlDoc — o arquivo lido.
 * - onDoc: (doc: YamlDoc) => void
 * - readOnly?: boolean
 */
import { list, record, str, type Data, type YamlDoc } from './documents'
import type { YamlValue } from './miniYaml'
import { buttonQuiet, buttonSecondary } from './styles'
import { TextField } from './ui'

type Props = { doc: YamlDoc; onDoc: (doc: YamlDoc) => void; readOnly?: boolean }

const levels = [
  { label: 'Trilha', child: 'courses', childLabel: 'Cursos' },
  { label: 'Curso', child: 'modules', childLabel: 'Módulos' },
  { label: 'Módulo', child: 'lessons', childLabel: 'Lições' },
] as const

function Level({
  level,
  items,
  onItems,
  trail,
}: {
  level: number
  items: YamlValue[]
  onItems: (items: YamlValue[]) => void
  trail: string
}) {
  const def = levels[level]
  const set = (index: number, next: Data) => onItems(items.map((it, i) => (i === index ? next : it)))
  return (
    <div className="space-y-4">
      <ul className="space-y-6">
        {items.map((raw, index) => {
          const item = record(raw)
          const name = `${def.label} ${trail}${index + 1}`
          const children = list(item[def.child])
          return (
            <li key={index} className="space-y-4 border-l-2 border-rule pl-4">
              <div className="grid gap-3 md:grid-cols-[1fr_2fr_auto] md:items-end">
                <TextField label={`Id (${name})`} value={str(item.id)} onChange={(v) => set(index, { ...item, id: v })} />
                <TextField
                  label={`Título (${name})`}
                  value={str(item.title)}
                  onChange={(v) => set(index, { ...item, title: v })}
                />
                <button type="button" className={buttonSecondary} onClick={() => onItems(items.filter((_, i) => i !== index))}>
                  Remover {name}
                </button>
              </div>
              <div className="space-y-3">
                <h4 className="type-label text-foreground">
                  {def.childLabel} de {name}
                </h4>
                {level < 2 ? (
                  <Level
                    level={level + 1}
                    items={children}
                    trail={`${trail}${index + 1}.`}
                    onItems={(next) => set(index, { ...item, [def.child]: next })}
                  />
                ) : (
                  <LessonIds
                    name={name}
                    ids={children}
                    onIds={(next) => set(index, { ...item, lessons: next })}
                  />
                )}
              </div>
            </li>
          )
        })}
      </ul>
      <button
        type="button"
        className={buttonSecondary}
        onClick={() => onItems([...items, level < 2 ? { id: '', title: '', [def.child]: [] } : { id: '', title: '', lessons: [] }])}
      >
        Adicionar {def.label.toLowerCase()}
      </button>
    </div>
  )
}

function LessonIds({ name, ids, onIds }: { name: string; ids: YamlValue[]; onIds: (ids: YamlValue[]) => void }) {
  return (
    <div className="space-y-3">
      <ol className="space-y-2">
        {ids.map((id, index) => (
          <li key={index} className="grid gap-3 md:grid-cols-[1fr_auto] md:items-end">
            <TextField
              label={`Lição ${index + 1} (${name})`}
              value={str(id)}
              onChange={(v) => onIds(ids.map((x, i) => (i === index ? v : x)))}
            />
            <button type="button" className={buttonQuiet} onClick={() => onIds(ids.filter((_, i) => i !== index))}>
              Remover lição {index + 1} ({name})
            </button>
          </li>
        ))}
      </ol>
      <button type="button" className={buttonSecondary} onClick={() => onIds([...ids, ''])}>
        Adicionar lição a {name}
      </button>
    </div>
  )
}

export function CatalogEditor({ doc, onDoc, readOnly }: Props) {
  const data = record(doc.data)
  return (
    <fieldset disabled={readOnly} className="m-0 min-w-0 space-y-4 border-0 p-0">
      <legend className="sr-only">Trilhas, cursos, módulos e lições</legend>
      <p aria-hidden="true" className="type-section text-foreground">Trilhas, cursos, módulos e lições</p>
      <p className="type-ui text-muted-foreground">
        As lições são ligadas pelo id do arquivo em <code>lessons/</code>. Um id que não existe impede a publicação.
      </p>
      <Level level={0} trail="" items={list(data.trails)} onItems={(trails) => onDoc({ ...doc, data: { ...data, trails } })} />
    </fieldset>
  )
}

export function CategoriesEditor({ doc, onDoc, readOnly }: Props) {
  const items = list(doc.data)
  const set = (next: YamlValue[]) => onDoc({ ...doc, data: next })
  return (
    <fieldset disabled={readOnly} className="m-0 min-w-0 space-y-4 border-0 p-0">
      <legend className="sr-only">Categorias da biblioteca</legend>
      <p aria-hidden="true" className="type-section text-foreground">Categorias da biblioteca</p>
      <ul className="space-y-4">
        {items.map((raw, index) => {
          const item = record(raw)
          return (
            <li key={index} className="grid gap-3 md:grid-cols-[1fr_2fr_auto] md:items-end">
              <TextField
                label={`Id da categoria ${index + 1}`}
                value={str(item.id)}
                onChange={(v) => set(items.map((x, i) => (i === index ? { ...item, id: v } : x)))}
              />
              <TextField
                label={`Título da categoria ${index + 1}`}
                value={str(item.title)}
                onChange={(v) => set(items.map((x, i) => (i === index ? { ...item, title: v } : x)))}
              />
              <button type="button" className={buttonSecondary} onClick={() => set(items.filter((_, i) => i !== index))}>
                Remover categoria {index + 1}
              </button>
            </li>
          )
        })}
      </ul>
      <button type="button" className={buttonSecondary} onClick={() => set([...items, { id: '', title: '' }])}>
        Adicionar categoria
      </button>
    </fieldset>
  )
}
