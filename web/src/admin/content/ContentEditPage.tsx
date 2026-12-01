/**
 * ContentEditPage — um documento do pacote (`/admin/conteudo/editar?path=…`):
 * editar (formulário ou arquivo), revisar e publicar, e histórico.
 *
 * O caminho do documento vem em `?path=` e a aba em `?aba=` (editar, revisao,
 * historico). Um caminho sem item ainda abre o modelo de um documento novo.
 */
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'
import { Link, useNavigate, useSearchParams } from 'react-router'

import { ErrorState } from '@/components/ErrorState'
import { NotFound } from '@/components/NotFound'
import { Skeleton } from '@/components/Skeleton'
import { useDocumentTitle } from '@/hooks/useDocumentTitle'

import {
  AdminError,
  fetchContentItem,
  saveContentItem,
  submitContentItem,
  type ContentItem,
} from '../adminApi'
import { templateFor, typeFromPath, typeLabels, type ItemType } from './documents'
import { DocumentEditor } from './DocumentEditor'
import { HistoryPanel } from './HistoryPanel'
import { IssueList, Problem } from './Problem'
import { ReviewPanel, type Done } from './ReviewPanel'
import { buttonPrimary, buttonSecondary, dateTimeFormat } from './styles'
import { StateTag } from './ui'

type Aba = 'editar' | 'revisao' | 'historico'

const abas: { key: Aba; label: string }[] = [
  { key: 'editar', label: 'Editar' },
  { key: 'revisao', label: 'Revisão e publicação' },
  { key: 'historico', label: 'Histórico' },
]

const today = () => new Date().toISOString().slice(0, 10)

export default function ContentEditPage() {
  const [params] = useSearchParams()
  const path = params.get('path') ?? ''
  const type = typeFromPath(path)
  const [reloadKey, setReloadKey] = useState(0)

  const query = useQuery({
    queryKey: ['admin', 'content', 'item', path],
    queryFn: () => fetchContentItem(path),
    enabled: type !== null,
    retry: false,
  })

  useDocumentTitle(path, 'Conteúdo')

  if (type === null) {
    return <NotFound />
  }
  if (query.isPending) {
    return <Skeleton label="Carregando documento…" variant="article" />
  }
  const missing = query.error instanceof AdminError && query.error.status === 404
  if (query.isError && !missing) {
    return <ErrorState error={query.error} onRetry={() => void query.refetch()} />
  }

  const item: ContentItem = query.data ?? { path, type, state: 'draft', issues: [] }

  async function reload() {
    await query.refetch()
    setReloadKey((k) => k + 1)
  }

  return <Workspace key={reloadKey} item={item} isNew={missing && !query.data} type={type} onReload={reload} />
}

function Workspace({
  item,
  isNew,
  type,
  onReload,
}: {
  item: ContentItem
  isNew: boolean
  type: ItemType
  onReload: () => Promise<void>
}) {
  const queryClient = useQueryClient()
  const navigate = useNavigate()
  const [params] = useSearchParams()
  const aba = abas.find((a) => a.key === params.get('aba'))?.key ?? 'editar'

  const baseBody = (item.open ?? item.published)?.body
  const [text, setText] = useState(() => baseBody ?? templateFor(type, item.path, today()))
  const [problem, setProblem] = useState<unknown>(null)
  const [done, setDone] = useState<Done | null>(null)
  const [reloading, setReloading] = useState(false)

  const dirty = isNew || text !== baseBody
  const inReview = item.state === 'in_review'
  const refresh = () => queryClient.invalidateQueries({ queryKey: ['admin', 'content'] })

  const save = useMutation({
    mutationFn: () => saveContentItem(item.path, text, item.latestVersionId),
    onMutate: () => {
      setProblem(null)
      setDone(null)
    },
    onSuccess: async () => {
      await refresh()
      setDone({ message: 'Rascunho salvo. Nada foi publicado.' })
    },
    onError: setProblem,
  })

  const submit = useMutation({
    mutationFn: () => submitContentItem(item.path),
    onMutate: () => {
      setProblem(null)
      setDone(null)
    },
    onSuccess: async () => {
      await refresh()
      setDone({ message: 'Enviado para revisão. Agora ele aparece na fila.' })
    },
    onError: setProblem,
  })

  async function reloadNewest() {
    setReloading(true)
    try {
      await onReload()
    } finally {
      setReloading(false)
    }
  }

  const canSubmit = item.state === 'draft' && !dirty && !isNew
  const note = item.state === 'draft' ? item.open?.note : undefined

  return (
    <article className="space-y-8">
      <header className="space-y-4">
        <Link to="/admin/conteudo" className="type-ui inline-flex min-h-11 items-center font-bold text-foreground hover:underline">
          <span aria-hidden="true">←&nbsp;</span>Conteúdo
        </Link>
        <h1 className="type-title break-all text-foreground">{item.path}</h1>
        <p className="type-ui flex flex-wrap items-center gap-3 text-muted-foreground">
          <span>{typeLabels[type]}</span>
          <StateTag state={isNew ? 'draft' : item.state} />
          {isNew ? <span>Documento novo, ainda não salvo.</span> : null}
          {item.open ? (
            <span>
              Atualizado em {dateTimeFormat.format(new Date(item.open.createdAt))}
              {item.open.authorId ? ` por ${item.open.authorId.slice(0, 8)}` : ''}
              {item.open.channel ? ` (${item.open.channel})` : ''}
            </span>
          ) : null}
        </p>
      </header>

      <nav aria-label="Seções do documento" className="flex flex-wrap gap-x-6 border-b border-border">
        {abas.map((a) => (
          <Link
            key={a.key}
            to={`/admin/conteudo/editar?${new URLSearchParams({ path: item.path, aba: a.key }).toString()}`}
            aria-current={a.key === aba ? 'page' : undefined}
            className="type-ui inline-flex min-h-11 items-center border-b-[3px] border-transparent text-muted-foreground hover:text-foreground aria-[current=page]:border-primary aria-[current=page]:text-foreground"
          >
            {a.label}
          </Link>
        ))}
      </nav>

      <Problem error={problem} yourText={text} onReload={() => void reloadNewest()} reloading={reloading} />

      {done ? (
        <div role="status" className="type-ui space-y-2 border-l-[3px] border-primary pl-4 text-foreground">
          <p className="font-bold">{done.message}</p>
          {done.warnings?.map((w) => (
            <p key={w.code}>{w.message}</p>
          ))}
        </div>
      ) : null}

      {aba === 'editar' ? (
        <div className="space-y-8">
          {note ? (
            <section aria-label="Nota da devolução" className="space-y-1 border-2 border-foreground p-4">
              <h2 className="type-label text-foreground">Nota de quem devolveu</h2>
              <p className="type-body text-body">{note}</p>
            </section>
          ) : null}
          {inReview ? (
            <p className="type-ui border-l-[3px] border-foreground pl-4 text-foreground">
              Este documento está em revisão e não pode ser editado. Na aba Revisão e publicação, devolva-o com uma nota para voltar a editar.
            </p>
          ) : null}

          <IssueList issues={item.issues} title="Pendências para publicar" />

          <DocumentEditor type={type} text={text} onText={setText} issues={item.issues} readOnly={inReview} />

          {!inReview ? (
            <div className="bottom-0 -mx-1 md:sticky flex flex-wrap items-center gap-3 border-t-2 border-rule bg-background px-1 py-4">
              <button type="button" className={buttonPrimary} disabled={save.isPending || !dirty} onClick={() => save.mutate()}>
                Salvar rascunho
              </button>
              <button type="button" className={buttonSecondary} disabled={!canSubmit || submit.isPending} onClick={() => submit.mutate()}>
                Enviar para revisão
              </button>
              <p className="type-ui text-muted-foreground" aria-live="polite">
                {dirty ? 'Há alterações não salvas.' : item.state === 'draft' ? 'Tudo salvo.' : 'Editar cria um novo rascunho.'}
              </p>
            </div>
          ) : null}
        </div>
      ) : aba === 'revisao' ? (
        <ReviewPanel
          item={item}
          onError={setProblem}
          onDone={(result) => {
            setDone(result)
          }}
        />
      ) : (
        <HistoryPanel
          item={item}
          onError={setProblem}
          onRestored={(result) => {
            setText(result.version.body ?? text)
            setDone({ message: 'Versão restaurada como rascunho. Nada foi publicado.' })
            void navigate(`/admin/conteudo/editar?${new URLSearchParams({ path: item.path, aba: 'editar' }).toString()}`)
          }}
        />
      )}
    </article>
  )
}
