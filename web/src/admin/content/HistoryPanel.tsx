/**
 * HistoryPanel — histórico de versões de um item: comparar duas versões e
 * restaurar uma como rascunho (restaurar nunca publica).
 *
 * Props
 * - item: ContentItem
 * - onError: (error: unknown) => void
 * - onRestored: (result: SaveContentResult) => void — chamado depois de restaurar com sucesso.
 */
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'

import { ErrorState } from '@/components/ErrorState'
import { Skeleton } from '@/components/Skeleton'

import { compareContent, fetchContentHistory, restoreContent, type ContentItem, type SaveContentResult } from '../adminApi'
import { DiffView } from './DiffView'
import { buttonSecondary, dateTimeFormat } from './styles'
import { SelectField, StateTag } from './ui'

export function HistoryPanel({
  item,
  onError,
  onRestored,
}: {
  item: ContentItem
  onError: (error: unknown) => void
  onRestored: (result: SaveContentResult) => void
}) {
  const queryClient = useQueryClient()
  const history = useQuery({
    queryKey: ['admin', 'content', 'history', item.path, item.latestVersionId],
    queryFn: () => fetchContentHistory(item.path),
  })
  const [from, setFrom] = useState('')
  const [to, setTo] = useState('')
  const [pair, setPair] = useState<[number, number] | null>(null)

  const versions = history.data ?? []
  const defaultTo = versions[0]?.id
  const defaultFrom = versions[1]?.id
  const fromId = from || String(defaultFrom ?? '')
  const toId = to || String(defaultTo ?? '')

  const comparison = useQuery({
    queryKey: ['admin', 'content', 'compare', item.path, pair?.[0], pair?.[1]],
    queryFn: () => compareContent(item.path, pair?.[0] ?? 0, pair?.[1] ?? 0),
    enabled: pair !== null,
  })

  const restore = useMutation({
    mutationFn: (versionId: number) => restoreContent(item.path, versionId, item.latestVersionId ?? 0),
    onMutate: () => onError(null),
    onSuccess: async (result) => {
      await queryClient.invalidateQueries({ queryKey: ['admin', 'content'] })
      onRestored(result)
    },
    onError,
  })

  if (history.isPending) {
    return <Skeleton label="Carregando histórico…" variant="list" />
  }
  if (history.isError) {
    return <ErrorState title="Não foi possível carregar o histórico." error={history.error} onRetry={() => void history.refetch()} />
  }

  const options = versions.map((v) => ({
    value: String(v.id),
    label: `Versão ${v.id} · ${dateTimeFormat.format(new Date(v.createdAt))}`,
  }))
  const canRestore = item.state !== 'in_review'

  return (
    <section className="space-y-8">
      <h2 className="type-title text-foreground">Histórico</h2>
      {versions.length === 0 ? (
        <p className="type-body text-body">Este documento ainda não tem versões.</p>
      ) : (
        <>
          <ol className="border-t-2 border-rule">
            {versions.map((v) => (
              <li key={v.id} className="grid gap-3 border-b border-border py-4 md:grid-cols-[1fr_auto] md:items-center">
                <div className="space-y-1">
                  <p className="type-ui flex flex-wrap items-center gap-3 font-bold text-foreground">
                    Versão {v.id}
                    <StateTag state={v.state} />
                    {v.id === item.latestVersionId ? <span className="type-label text-muted-foreground">mais recente</span> : null}
                  </p>
                  <p className="type-ui text-muted-foreground">
                    {dateTimeFormat.format(new Date(v.createdAt))} ·{' '}
                    {v.authorId ? `${v.authorId.slice(0, 8)} (${v.channel ?? 'sessão'})` : `importada (${v.origin})`}
                  </p>
                  {v.note ? <p className="type-ui text-foreground">Nota: {v.note}</p> : null}
                </div>
                <button
                  type="button"
                  className={buttonSecondary}
                  disabled={!canRestore || restore.isPending}
                  aria-label={`Restaurar a versão ${v.id} como rascunho`}
                  onClick={() => restore.mutate(v.id)}
                >
                  Restaurar como rascunho
                </button>
              </li>
            ))}
          </ol>
          {!canRestore ? (
            <p className="type-ui text-muted-foreground">
              Devolva o item em revisão para poder restaurar uma versão como rascunho.
            </p>
          ) : null}

          {versions.length > 1 ? (
            <div className="space-y-4">
              <h3 className="type-section text-foreground">Comparar versões</h3>
              <div className="flex flex-wrap items-end gap-4">
                <SelectField label="De" value={fromId} options={options} onChange={setFrom} className="min-w-64" />
                <SelectField label="Para" value={toId} options={options} onChange={setTo} className="min-w-64" />
                <button
                  type="button"
                  className={buttonSecondary}
                  disabled={fromId === '' || toId === ''}
                  onClick={() => setPair([Number(fromId), Number(toId)])}
                >
                  Comparar
                </button>
              </div>
              {pair ? (
                comparison.isPending ? (
                  <Skeleton label="Comparando…" variant="list" rows={2} />
                ) : comparison.isError ? (
                  <ErrorState title="Não foi possível comparar." error={comparison.error} onRetry={() => void comparison.refetch()} />
                ) : (
                  <DiffView
                    lines={comparison.data.lines}
                    changed={comparison.data.changed}
                    label={`Diferenças da versão ${pair[0]} para a ${pair[1]}`}
                  />
                )
              ) : null}
            </div>
          ) : null}
        </>
      )}
    </section>
  )
}
