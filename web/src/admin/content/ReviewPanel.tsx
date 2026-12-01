/**
 * ReviewPanel — revisão e publicação de um item: diff entre o rascunho em
 * revisão e a versão publicada, publicar, devolver com nota e despublicar.
 *
 * Props
 * - item: ContentItem — o item carregado.
 * - onError: (error: unknown) => void — erro de uma ação (mostrado pela página).
 * - onDone: (result: { message: string; warnings?: ContentWarning[] }) => void
 */
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'

import { ErrorState } from '@/components/ErrorState'
import { Skeleton } from '@/components/Skeleton'

import {
  compareContent,
  publishContentItem,
  returnContentItem,
  unpublishContentItem,
  type ContentItem,
  type ContentWarning,
} from '../adminApi'
import { DiffView } from './DiffView'
import { IssueList } from './Problem'
import { buttonPrimary, buttonSecondary, dateTimeFormat } from './styles'
import { StateTag } from './ui'

export type Done = { message: string; warnings?: ContentWarning[] }

export function ReviewPanel({
  item,
  onError,
  onDone,
}: {
  item: ContentItem
  onError: (error: unknown) => void
  onDone: (done: Done) => void
}) {
  const queryClient = useQueryClient()
  const [returning, setReturning] = useState(false)
  const [note, setNote] = useState('')
  const [noteError, setNoteError] = useState(false)
  const [confirmUnpublish, setConfirmUnpublish] = useState(false)
  const open = item.open
  const published = item.published
  const inReview = item.state === 'in_review' && open !== undefined

  const refresh = () => queryClient.invalidateQueries({ queryKey: ['admin', 'content'] })

  const diff = useQuery({
    queryKey: ['admin', 'content', 'compare', item.path, published?.id, open?.id],
    queryFn: () => compareContent(item.path, published?.id ?? 0, open?.id ?? 0),
    enabled: inReview && published !== undefined,
  })

  const publish = useMutation({
    mutationFn: () => publishContentItem(item.path),
    onMutate: () => onError(null),
    onSuccess: async (result) => {
      await refresh()
      onDone({ message: 'Publicado. O conteúdo já está no ar para os aprendizes.', warnings: result.warnings })
    },
    onError,
  })

  const giveBack = useMutation({
    mutationFn: () => returnContentItem(item.path, note.trim()),
    onMutate: () => onError(null),
    onSuccess: async () => {
      await refresh()
      setNote('')
      setReturning(false)
      onDone({ message: 'Devolvido como rascunho, com a sua nota.' })
    },
    onError,
  })

  const unpublish = useMutation({
    mutationFn: () => unpublishContentItem(item.path),
    onMutate: () => onError(null),
    onSuccess: async (result) => {
      await refresh()
      setConfirmUnpublish(false)
      onDone({ message: 'Despublicado. O conteúdo saiu do ar.', warnings: result.warnings })
    },
    onError,
  })

  function onReturn() {
    if (note.trim() === '') {
      setNoteError(true)
      return
    }
    setNoteError(false)
    giveBack.mutate()
  }

  if (!inReview) {
    return (
      <section className="space-y-6">
        <h2 className="type-title text-foreground">Revisão e publicação</h2>
        <p className="type-body max-w-[640px] text-body">
          Nada em revisão neste documento. Para publicar, salve o rascunho e envie-o para revisão na aba Editar.
        </p>
        {item.state === 'published' ? (
          <div className="space-y-3 border-t-2 border-rule pt-6">
            <p className="type-ui text-foreground">
              Publicado{published ? ` na versão ${published.id}, de ${dateTimeFormat.format(new Date(published.createdAt))}` : ''}.
            </p>
            {confirmUnpublish ? (
              <div role="group" aria-label="Confirmar despublicação" className="space-y-3">
                <p className="type-ui text-foreground">O documento sai do ar para os aprendizes. Confirmar?</p>
                <div className="flex flex-wrap gap-3">
                  <button type="button" className={buttonPrimary} disabled={unpublish.isPending} onClick={() => unpublish.mutate()}>
                    Confirmar despublicação
                  </button>
                  <button type="button" className={buttonSecondary} onClick={() => setConfirmUnpublish(false)}>
                    Cancelar
                  </button>
                </div>
              </div>
            ) : (
              <button type="button" className={buttonSecondary} onClick={() => setConfirmUnpublish(true)}>
                Despublicar
              </button>
            )}
          </div>
        ) : null}
      </section>
    )
  }

  const addedOnly = open.body ? open.body.split('\n').map((text) => ({ op: 'added' as const, text })) : []

  return (
    <section className="space-y-8">
      <header className="space-y-3">
        <h2 className="type-title text-foreground">Revisão e publicação</h2>
        <p className="type-ui flex flex-wrap items-center gap-3 text-muted-foreground">
          <StateTag state="in_review" />
          Enviado em {dateTimeFormat.format(new Date(open.createdAt))}
          {open.authorId ? ` por ${open.authorId.slice(0, 8)}` : ''}
          {open.channel ? ` (canal: ${open.channel})` : ''}
        </p>
      </header>

      <div className="space-y-3">
        <h3 className="type-section text-foreground">
          {published ? 'O que muda em relação à versão publicada' : 'Documento novo (nada publicado ainda)'}
        </h3>
        {published ? (
          diff.isPending ? (
            <Skeleton label="Carregando diferenças…" variant="list" rows={2} />
          ) : diff.isError ? (
            <ErrorState title="Não foi possível carregar as diferenças." error={diff.error} onRetry={() => void diff.refetch()} />
          ) : (
            <DiffView lines={diff.data.lines} changed={diff.data.changed} label="Diferenças do rascunho" />
          )
        ) : (
          <DiffView lines={addedOnly} label="Texto do documento novo" />
        )}
      </div>

      <IssueList issues={item.issues} title="Pendências para publicar" />

      <div className="space-y-6 border-t-2 border-rule pt-6">
        <div className="flex flex-wrap gap-3">
          <button type="button" className={buttonPrimary} disabled={publish.isPending} onClick={() => publish.mutate()}>
            Publicar
          </button>
          <button type="button" className={buttonSecondary} aria-expanded={returning} onClick={() => setReturning((v) => !v)}>
            Devolver com nota
          </button>
        </div>
        {returning ? (
          <div className="max-w-[640px] space-y-3">
            <label htmlFor="return-note" className="type-label block text-foreground">
              Nota para quem vai editar
            </label>
            <textarea
              id="return-note"
              rows={4}
              value={note}
              aria-invalid={noteError}
              aria-describedby={noteError ? 'return-note-error' : undefined}
              onChange={(event) => setNote(event.target.value)}
              className="type-ui block w-full border-[1.5px] border-foreground bg-background p-3 text-foreground"
            />
            {noteError ? (
              <p id="return-note-error" role="alert" className="type-ui text-foreground">
                <span aria-hidden="true">✕ </span>Escreva uma nota explicando o motivo da devolução.
              </p>
            ) : null}
            <button type="button" className={buttonSecondary} disabled={giveBack.isPending} onClick={onReturn}>
              Devolver
            </button>
          </div>
        ) : null}
      </div>
    </section>
  )
}
